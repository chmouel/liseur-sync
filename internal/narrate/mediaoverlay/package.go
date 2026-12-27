package mediaoverlay

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/transcript"
)

var (
	// ErrUnsupported marks EPUBs this exporter refuses to modify.
	ErrUnsupported = errors.New("unsupported EPUB")
	// ErrInputsChanged means the EPUB or recording no longer match the transcript.
	ErrInputsChanged = errors.New("job inputs no longer match the transcript")
)

const (
	// ActiveClass is the class readers apply to the element being narrated.
	ActiveClass = "-epub-media-overlay-active"

	// Liseur refuses overlays beyond these totals.
	liseurMaxCues           = 150_000
	liseurMaxReferenceChars = 16 << 20

	// transcodeToleranceMS bounds the duration drift accepted after re-encoding.
	transcodeToleranceMS = 50
)

// Inputs are the original job files and its completed transcript.
type Inputs struct {
	EPUBPath       string
	Audio          audio.Source
	TranscriptPath string
	TempDir        string // scratch space for transcoded audio
}

// Result describes a finished export.
type Result struct {
	Report
	Cues     int
	Warnings []string
}

type audioResource struct {
	name, src, mediaType string
	startMS, endMS       int64 // span on the recording clock
	transcoded           bool
}

// Build writes a narrated EPUB 3 to w. The original files are only read.
func Build(ctx context.Context, in Inputs, w io.Writer) (Result, error) {
	var res Result
	hdr, passages, err := transcript.Read(in.TranscriptPath)
	if err != nil {
		return res, err
	}
	epubSum, err := fileSHA256(in.EPUBPath)
	if err != nil {
		return res, err
	}
	if epubSum != hdr.EPUBSHA256 {
		return res, fmt.Errorf("%w: EPUB differs", ErrInputsChanged)
	}
	meta, err := audio.Describe(ctx, in.Audio)
	if err != nil {
		return res, err
	}
	if meta.AudioSHA256 != hdr.AudioSHA256 || meta.DurationMS != hdr.DurationMS {
		return res, fmt.Errorf("%w: recording differs", ErrInputsChanged)
	}

	arch, err := epub.OpenArchive(in.EPUBPath)
	if err != nil {
		return res, err
	}
	defer func() { _ = arch.Close() }()
	doc, err := checkPackage(arch)
	if err != nil {
		return res, err
	}
	spine, err := arch.Spine()
	if err != nil {
		return res, err
	}
	chapters := make([]Chapter, 0, len(spine))
	for _, href := range spine {
		raw, err := arch.Read(href)
		if err != nil {
			return res, err
		}
		ann, err := epub.NewAnnotator(raw)
		if err != nil {
			text, _ := epub.ChapterText(raw)
			chapters = append(chapters, Chapter{Href: href, Text: text})
			continue
		}
		chapters = append(chapters, Chapter{Href: href, Text: ann.Text(), Ann: ann})
	}
	pars, rep, err := Schedule(chapters, passages, hdr.DurationMS)
	if err != nil {
		return res, err
	}
	res.Report = rep

	base := path.Dir(arch.OPF)
	if base == "." {
		base = ""
	}
	dir := resourceDir(arch, base)
	cssPath := path.Join(dir, "overlay.css")

	// Annotate narrated chapters; a chapter whose rewrite fails keeps its
	// original markup and is narrated at document level.
	byHref := map[string][]int{}
	var order []string
	for i, p := range pars {
		if _, ok := byHref[p.Href]; !ok {
			order = append(order, p.Href)
		}
		byHref[p.Href] = append(byHref[p.Href], i)
	}
	replaced := map[string][]byte{}
	unmapped := 0
	for _, ch := range chapters {
		idx, ok := byHref[ch.Href]
		if !ok {
			continue
		}
		if ch.Ann == nil {
			unmapped++
			continue
		}
		ch.Ann.AddStylesheet(relPath(path.Dir(ch.Href), cssPath))
		out, err := ch.Ann.Bytes()
		if err != nil {
			unmapped++
			res.WordPars -= rep.wordParsByChapter[ch.Href]
			for _, i := range idx {
				pars[i].Fragment = ""
			}
			continue
		}
		if missing := missingFragments(out, pars, idx); missing != "" {
			return res, fmt.Errorf("chapter %q lacks generated fragment %q", ch.Href, missing)
		}
		replaced[ch.Href] = out
	}
	if unmapped > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d chapter(s) narrated without highlighting: markup could not be mapped", unmapped))
	}
	if rep.DroppedPassages > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d passage(s) out of playback order were not highlighted", rep.DroppedPassages))
	}

	tracks, err := prepareAudio(ctx, in, meta, dir)
	if err != nil {
		return res, err
	}
	defer removeTranscoded(tracks)

	smils := make(map[string][]byte, len(order))
	smilIDs := make(map[string]string, len(order))
	smilPaths := make(map[string]string, len(order))
	var refChars int
	for n, href := range order {
		var sb strings.Builder
		var durMS int64
		textRef := relPath(dir, href)
		sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
			`<smil xmlns="http://www.w3.org/ns/SMIL" xmlns:epub="http://www.idpf.org/2007/ops" version="3.0">` + "\n" +
			`<body>` + "\n" + `<seq epub:textref="` + xmlEscape(textRef) + `">` + "\n")
		for _, i := range byHref[href] {
			p := pars[i]
			src := textRef
			if p.Fragment != "" {
				src += "#" + url.PathEscape(p.Fragment)
			}
			for _, t := range tracks {
				b, e := max(p.BeginMS, t.startMS), min(p.EndMS, t.endMS)
				if e <= b {
					continue
				}
				res.Cues++
				durMS += e - b
				refChars += len(href) + len(p.Fragment) + len(t.name)
				fmt.Fprintf(&sb, `<par id="par%d"><text src="%s"/><audio src="%s" clipBegin="%s" clipEnd="%s"/></par>`+"\n",
					res.Cues, xmlEscape(src), xmlEscape(relPath(dir, t.name)), clipTime(b-t.startMS), clipTime(e-t.startMS))
			}
		}
		sb.WriteString("</seq>\n</body>\n</smil>\n")
		smilPaths[href] = path.Join(dir, fmt.Sprintf("%04d.smil", n+1))
		smilIDs[href] = doc.newID(fmt.Sprintf("lt-mo-smil-%04d", n+1))
		smils[href] = []byte(sb.String())
		doc.insert(doc.metadataEnd, doc.meta(`property="media:duration" refines="#`+smilIDs[href]+`"`, clockValue(durMS)))
	}
	if res.Cues > liseurMaxCues {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d cues exceed what Liseur can play (at most %d)", res.Cues, liseurMaxCues))
	}
	if refChars > liseurMaxReferenceChars {
		res.Warnings = append(res.Warnings, "overlay references exceed what Liseur can play")
	}

	// Associate each narrated chapter's manifest item with its overlay.
	associated := map[string]bool{}
	for _, it := range doc.items {
		href := arch.ResolveHref(it.href)
		if id, ok := smilIDs[href]; ok && !associated[href] {
			doc.addAttr(it.tagStart, it.tagEnd, "media-overlay", id)
			associated[href] = true
		}
	}
	for _, href := range order {
		if !associated[href] {
			return res, fmt.Errorf("narrated chapter %q has no manifest item", href)
		}
	}
	var manifest strings.Builder
	for _, href := range order {
		fmt.Fprintf(&manifest, `<%sitem id="%s" href="%s" media-type="application/smil+xml"/>`+"\n",
			doc.itemPrefix, smilIDs[href], xmlEscape(relPath(base, smilPaths[href])))
	}
	for i, t := range tracks {
		fmt.Fprintf(&manifest, `<%sitem id="%s" href="%s" media-type="%s"/>`+"\n",
			doc.itemPrefix, doc.newID(fmt.Sprintf("lt-mo-audio-%03d", i+1)), xmlEscape(relPath(base, t.name)), t.mediaType)
	}
	fmt.Fprintf(&manifest, `<%sitem id="%s" href="%s" media-type="text/css"/>`+"\n",
		doc.itemPrefix, doc.newID("lt-mo-css"), xmlEscape(relPath(base, cssPath)))
	doc.insert(doc.manifestEnd, manifest.String())

	doc.insert(doc.metadataEnd, doc.meta(`property="media:duration"`, clockValue(hdr.DurationMS))+
		doc.meta(`property="media:active-class"`, ActiveClass))
	modified := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	if doc.modified[0] >= 0 {
		doc.replace(doc.modified, modified)
	} else {
		doc.insert(doc.metadataEnd, doc.meta(`property="dcterms:modified"`, modified))
	}
	if doc.identifier[0] >= 0 {
		doc.replace(doc.identifier, narratedIdentifier(hdr.EPUBSHA256, hdr.AudioSHA256))
	}
	replaced[arch.OPF] = doc.bytes()

	return res, arch.Write(w, replaced, func(zw *zip.Writer) error {
		if err := epub.WriteEntry(zw, cssPath, zip.Deflate, strings.NewReader(overlayCSS)); err != nil {
			return err
		}
		for _, href := range order {
			if err := epub.WriteEntry(zw, smilPaths[href], zip.Deflate, strings.NewReader(string(smils[href]))); err != nil {
				return err
			}
		}
		for _, t := range tracks {
			f, err := os.Open(t.src)
			if err != nil {
				return err
			}
			err = epub.WriteEntry(zw, t.name, zip.Store, f)
			f.Close()
			if err != nil {
				return err
			}
		}
		return nil
	})
}

const overlayCSS = "." + ActiveClass + " { background-color: rgba(255, 210, 80, 0.45); border-radius: 0.15em; }\n"

func checkPackage(arch *epub.Archive) (*opfDoc, error) {
	for _, name := range []string{"META-INF/encryption.xml", "META-INF/signatures.xml"} {
		if arch.Resolve(name) != "" {
			return nil, fmt.Errorf("%w: encrypted or signed publications are not supported", ErrUnsupported)
		}
	}
	raw, err := arch.ReadXML(arch.OPF)
	if err != nil {
		return nil, err
	}
	doc, err := parseOPFDoc(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid EPUB package: %w", err)
	}
	if !strings.HasPrefix(doc.version, "3") {
		return nil, fmt.Errorf("%w: EPUB %s; only EPUB 3 can carry media overlays", ErrUnsupported, doc.version)
	}
	if doc.fixedLayout {
		return nil, fmt.Errorf("%w: fixed-layout books are not supported", ErrUnsupported)
	}
	for _, it := range doc.items {
		if it.mediaOverlay {
			return nil, fmt.Errorf("%w: the book already has media overlays", ErrUnsupported)
		}
	}
	return doc, nil
}

// prepareAudio maps each recording file to an EPUB audio resource, copying
// core media types and re-encoding the rest to AAC.
func prepareAudio(ctx context.Context, in Inputs, meta audio.Metadata, dir string) (out []audioResource, err error) {
	paths := in.Audio.Paths()
	spans := [][2]int64{{0, meta.DurationMS}}
	if in.Audio.IsTracks() {
		spans = spans[:0]
		for _, c := range meta.Chapters {
			spans = append(spans, [2]int64{c.StartMS, c.EndMS})
		}
	}
	if len(spans) != len(paths) {
		return nil, errors.New("recording tracks do not match their boundaries")
	}
	defer func() {
		if err != nil {
			removeTranscoded(out)
		}
	}()
	for i, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return out, err
		}
		codec, err := audio.Codec(ctx, abs)
		if err != nil {
			return out, err
		}
		r := audioResource{src: abs, startMS: spans[i][0], endMS: spans[i][1]}
		ext := strings.ToLower(filepath.Ext(abs))
		switch {
		case codec == "aac" && (ext == ".m4b" || ext == ".m4a" || ext == ".mp4"):
			r.mediaType, ext = "audio/mp4", ".m4a"
		case codec == "mp3" && ext == ".mp3":
			r.mediaType = "audio/mpeg"
		case codec == "opus" && (ext == ".opus" || ext == ".ogg"):
			r.mediaType, ext = "audio/ogg; codecs=opus", ".opus"
		default:
			if r.src, err = transcode(ctx, abs, in.TempDir, r.endMS-r.startMS); err != nil {
				return out, err
			}
			r.transcoded, r.mediaType, ext = true, "audio/mp4", ".m4a"
		}
		r.name = path.Join(dir, fmt.Sprintf("audio-%03d%s", i+1, ext))
		out = append(out, r)
	}
	return out, nil
}

// transcode re-encodes src to AAC and checks it keeps the recording clock.
func transcode(ctx context.Context, src, tempDir string, wantMS int64) (string, error) {
	tmp, err := os.CreateTemp(tempDir, "overlay-audio-*.m4a")
	if err != nil {
		return "", err
	}
	tmp.Close()
	dst := tmp.Name()
	err = audio.TranscodeAAC(ctx, src, dst)
	var got int64
	if err == nil {
		got, err = audio.Duration(ctx, dst)
	}
	if err == nil && (got-wantMS > transcodeToleranceMS || wantMS-got > transcodeToleranceMS) {
		err = fmt.Errorf("re-encoded %s drifted by %d ms", filepath.Base(src), got-wantMS)
	}
	if err != nil {
		_ = os.Remove(dst)
		return "", err
	}
	return dst, nil
}

func removeTranscoded(rs []audioResource) {
	for _, r := range rs {
		if r.transcoded {
			_ = os.Remove(r.src)
		}
	}
}

// resourceDir picks a directory next to the package document that holds
// no existing entry.
func resourceDir(arch *epub.Archive, base string) string {
	for n := 1; ; n++ {
		name := "liseur-overlay"
		if n > 1 {
			name = fmt.Sprintf("liseur-overlay-%d", n)
		}
		dir := path.Join(base, name)
		taken := false
		for _, f := range arch.Files() {
			if strings.HasPrefix(strings.ToLower(f.Name), strings.ToLower(dir)+"/") {
				taken = true
				break
			}
		}
		if !taken {
			return dir
		}
	}
}

// relPath returns a percent-encoded relative URL from directory fromDir to
// the archive path target.
func relPath(fromDir, target string) string {
	split := func(p string) []string {
		if p == "" || p == "." {
			return nil
		}
		return strings.Split(p, "/")
	}
	from, to := split(fromDir), split(target)
	i := 0
	for i < len(from) && i < len(to)-1 && from[i] == to[i] {
		i++
	}
	var segs []string
	for range len(from) - i {
		segs = append(segs, "..")
	}
	for _, s := range to[i:] {
		segs = append(segs, strings.ReplaceAll(url.PathEscape(s), ":", "%3A"))
	}
	return strings.Join(segs, "/")
}

var idAttrRe = regexp.MustCompile(`\sid\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// missingFragments returns the first targeted fragment absent from markup.
func missingFragments(markup []byte, pars []Par, idx []int) string {
	ids := map[string]bool{}
	for _, m := range idAttrRe.FindAllSubmatch(markup, -1) {
		ids[html.UnescapeString(string(m[1])+string(m[2]))] = true
	}
	for _, i := range idx {
		if f := pars[i].Fragment; f != "" && !ids[f] {
			return f
		}
	}
	return ""
}

func clipTime(ms int64) string { return fmt.Sprintf("%d.%03ds", ms/1000, ms%1000) }

func clockValue(ms int64) string {
	return fmt.Sprintf("%d:%02d:%02d.%03d", ms/3_600_000, ms/60_000%60, ms/1000%60, ms%1000)
}

// narratedIdentifier derives a stable URN for the narrated edition so it
// does not collide with the original publication.
func narratedIdentifier(epubSHA, audioSHA string) string {
	sum := sha256.Sum256([]byte("liseur-narrated\x00" + epubSHA + "\x00" + audioSHA))
	b := sum[:16]
	b[6] = b[6]&0x0f | 0x80 // UUIDv8: custom
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b)
	return "urn:uuid:" + h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
