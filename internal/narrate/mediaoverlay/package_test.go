package mediaoverlay

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/transcript"
)

const testOPF = `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="bookid">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:identifier id="bookid">urn:isbn:9780000000000</dc:identifier>
<dc:title>Test</dc:title>
<dc:language>fr</dc:language>
<meta property="dcterms:modified">2020-01-01T00:00:00Z</meta>
%LAYOUT%</metadata>
<manifest>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
<item id="c1" href="Text/ch%201.xhtml" media-type="application/xhtml+xml"%MO%/>
<item id="c2" href="Text/ch2.xhtml" media-type="application/xhtml+xml"></item>
</manifest>
<spine><itemref idref="c1"/><itemref idref="c2"/></spine>
</package>`

type fixture struct {
	version, layout, mediaOverlay, itemrefProps string
	encrypted, signed, noModified, prefixed     bool
	dirEntries                                  bool   // calibre-style deflated directory entries
	audio                                       string // "" (mp3 + vorbis tracks), "m4b" or "opus"
}

var opfTagRe = regexp.MustCompile(`<(/?)(package|metadata|meta|manifest|item|spine|itemref)\b`)

func writeEPUB(t *testing.T, p string, fx fixture) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string, method uint16) {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, content); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", "application/epub+zip", zip.Store)
	if fx.dirEntries {
		// zip.Writer refuses payload for directory names, so these are
		// renamed to META-INF/ and OEBPS/ in the finished bytes below.
		for _, dir := range []string{"META-INF\x00", "OEBPS\x00"} {
			// An empty deflate stream, as calibre writes for directories.
			w, err := zw.CreateRaw(&zip.FileHeader{Name: dir, Method: zip.Deflate, CompressedSize64: 2})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte{3, 0}); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("META-INF/container.xml", `<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, zip.Deflate)
	if fx.encrypted {
		add("META-INF/encryption.xml", `<encryption/>`, zip.Deflate)
	}
	if fx.signed {
		add("META-INF/signatures.xml", `<signatures/>`, zip.Deflate)
	}
	opf := strings.NewReplacer("%LAYOUT%", fx.layout, "%MO%", fx.mediaOverlay).Replace(testOPF)
	if fx.version != "" {
		opf = strings.Replace(opf, `version="3.0"`, `version="`+fx.version+`"`, 1)
	}
	if fx.noModified {
		opf = strings.Replace(opf, `<meta property="dcterms:modified">2020-01-01T00:00:00Z</meta>`, "", 1)
	}
	if fx.itemrefProps != "" {
		opf = strings.Replace(opf, `<itemref idref="c1"/>`, `<itemref idref="c1" properties="`+fx.itemrefProps+`"/>`, 1)
	}
	if fx.prefixed {
		opf = opfTagRe.ReplaceAllString(opf, "<${1}opf:$2")
		opf = strings.Replace(opf, `xmlns="http://www.idpf.org/2007/opf"`, `xmlns:opf="http://www.idpf.org/2007/opf"`, 1)
	}
	add("OEBPS/content.opf", opf, zip.Deflate)
	add("OEBPS/nav.xhtml", `<?xml version="1.0" encoding="utf-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>nav</title></head><body><nav xmlns:epub="http://www.idpf.org/2007/ops" epub:type="toc"><ol><li><a href="Text/ch%201.xhtml">Un</a></li><li><a href="Text/ch2.xhtml">Deux</a></li></ol></nav></body></html>`, zip.Deflate)
	add("OEBPS/Text/ch 1.xhtml", `<?xml version="1.0" encoding="utf-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>1</title></head><body><p>Un deux. Trois.</p></body></html>`, zip.Deflate)
	add("OEBPS/Text/ch2.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><head><title>2</title></head><body><p>Quatre cinq.</p></body></html>`, zip.Deflate)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	data := bytes.ReplaceAll(buf.Bytes(), []byte("META-INF\x00"), []byte("META-INF/"))
	data = bytes.ReplaceAll(data, []byte("OEBPS\x00"), []byte("OEBPS/"))
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func genAudio(t *testing.T, p string, args ...string) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	cmd := append([]string{"-v", "error", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=4"}, args...)
	if !slices.Contains(args, "-t") {
		cmd = append(cmd, "-t", "2")
	}
	if out, err := exec.Command("ffmpeg", append(cmd, p)...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v: %s", err, out)
	}
}

// setup writes an EPUB, a two-track recording (MP3 copied, Vorbis
// re-encoded) and a matching transcript.
func setup(t *testing.T, fx fixture) Inputs {
	t.Helper()
	dir := t.TempDir()
	in := Inputs{EPUBPath: filepath.Join(dir, "book.epub"), TranscriptPath: filepath.Join(dir, "book.narrate"), TempDir: dir}
	writeEPUB(t, in.EPUBPath, fx)
	switch fx.audio {
	case "m4b":
		single := filepath.Join(dir, "book.m4b")
		genAudio(t, single, "-t", "4", "-c:a", "aac", "-f", "mp4")
		in.Audio = audio.Source{Single: single}
	case "opus":
		t1, t2 := filepath.Join(dir, "track-0001.opus"), filepath.Join(dir, "track-0002.opus")
		genAudio(t, t1, "-c:a", "libopus")
		genAudio(t, t2, "-c:a", "libopus")
		in.Audio = audio.Source{Tracks: []string{t1, t2}}
	default:
		t1, t2 := filepath.Join(dir, "track-0001.mp3"), filepath.Join(dir, "track-0002.ogg")
		genAudio(t, t1)
		genAudio(t, t2, "-c:a", "libvorbis")
		in.Audio = audio.Source{Tracks: []string{t1, t2}}
	}
	meta, err := audio.Describe(context.Background(), in.Audio)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := fileSHA256(in.EPUBPath)
	if err != nil {
		t.Fatal(err)
	}
	b := int64(2000)
	if len(meta.Chapters) > 0 {
		b = meta.Chapters[0].EndMS
	}
	passages := []alignment.AlignedPassage{
		{Href: "OEBPS/Text/ch 1.xhtml", StartOffset: 0, EndOffset: 8, StartMS: 200, EndMS: 900,
			Words: [][4]int64{{0, 2, 200, 500}, {3, 8, 600, 900}}},
		{Href: "OEBPS/Text/ch 1.xhtml", StartOffset: 9, EndOffset: 15, StartMS: b - 300, EndMS: b + 300,
			Words: [][4]int64{{9, 15, b - 300, b + 300}}}, // crosses the track boundary
		{Href: "OEBPS/Text/ch2.xhtml", StartOffset: 0, EndOffset: 12, StartMS: b + 1000, EndMS: b + 1600,
			Words: [][4]int64{{0, 6, b + 1000, b + 1300}, {7, 12, b + 1400, b + 1600}}},
	}
	hdr := transcript.Header{AudioSHA256: meta.AudioSHA256, EPUBSHA256: sum, DurationMS: meta.DurationMS, Chapters: meta.Chapters}
	chunks := []transcript.ChunkLine{{StartMS: 0, EndMS: meta.DurationMS}}
	if err := transcript.Publish(hdr, chunks, passages, in.TranscriptPath); err != nil {
		t.Fatal(err)
	}
	return in
}

func readZip(t *testing.T, raw []byte) (*zip.Reader, map[string]string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(b)
	}
	return zr, files
}

func TestBuildNarratedEPUB(t *testing.T) {
	in := setup(t, fixture{})
	var out bytes.Buffer
	res, err := Build(context.Background(), in, &out)
	if err != nil {
		t.Fatal(err)
	}
	if p := os.Getenv("MO_DUMP"); p != "" {
		_ = os.WriteFile(p, out.Bytes(), 0o644)
	}
	zr, files := readZip(t, out.Bytes())
	if zr.File[0].Name != "mimetype" || zr.File[0].Method != zip.Store || len(zr.File[0].Extra) != 0 {
		t.Fatal("mimetype must be the first stored entry")
	}
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "OEBPS/liseur-overlay/audio-") && f.Method != zip.Store {
			t.Errorf("%s is recompressed", f.Name)
		}
	}
	if _, ok := files["OEBPS/liseur-overlay/audio-001.mp3"]; !ok {
		t.Fatalf("mp3 not copied: %v", keys(files))
	}
	if _, ok := files["OEBPS/liseur-overlay/audio-002.m4a"]; !ok {
		t.Fatalf("vorbis not re-encoded: %v", keys(files))
	}

	opf := files["OEBPS/content.opf"]
	for _, want := range []string{
		`href="Text/ch%201.xhtml" media-type="application/xhtml+xml" media-overlay="lt-mo-smil-0001"/>`,
		`href="Text/ch2.xhtml" media-type="application/xhtml+xml" media-overlay="lt-mo-smil-0002">`,
		`<item id="lt-mo-smil-0001" href="liseur-overlay/0001.smil" media-type="application/smil+xml"/>`,
		`href="liseur-overlay/audio-002.m4a" media-type="audio/mp4"/>`,
		`<meta property="media:active-class">-epub-media-overlay-active</meta>`,
		`<meta property="media:duration" refines="#lt-mo-smil-0001">`,
	} {
		if !strings.Contains(opf, want) {
			t.Errorf("OPF lacks %q:\n%s", want, opf)
		}
	}
	if strings.Contains(opf, "urn:isbn:9780000000000") || strings.Contains(opf, "2020-01-01T00:00:00Z") {
		t.Errorf("identifier or modified date not updated:\n%s", opf)
	}
	if strings.Contains(opf, `id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav" media-overlay`) {
		t.Error("non-narrated nav got an overlay")
	}

	smil := files["OEBPS/liseur-overlay/0001.smil"]
	if !strings.Contains(smil, `<text src="../Text/ch%201.xhtml#lt-g1"/><audio src="audio-001.mp3" clipBegin="0.000s" clipEnd="0.200s"/>`) {
		t.Errorf("intro gap missing:\n%s", smil)
	}
	// The word crossing the track boundary is split across both files.
	split := regexp.MustCompile(`#lt-w3"/><audio src="audio-001\.mp3"[^\n]*\n<par[^>]*><text src="[^"]*#lt-w3"/><audio src="audio-002\.m4a" clipBegin="0\.000s" clipEnd="0\.300s"/>`)
	if !split.MatchString(smil) {
		t.Errorf("boundary split missing:\n%s", smil)
	}
	ch1 := files["OEBPS/Text/ch 1.xhtml"]
	if !strings.Contains(ch1, `<span id="lt-w1">Un</span> <span id="lt-w2">deux.</span>`) ||
		!strings.Contains(ch1, `href="../liseur-overlay/overlay.css"/></head>`) {
		t.Errorf("chapter not annotated:\n%s", ch1)
	}
	if res.WordPars != 5 || res.Cues == 0 || len(res.Warnings) != 0 {
		t.Fatalf("result %+v", res)
	}
}

// copied reports whether the packaged audio entry is byte-identical to src.
func copied(t *testing.T, files map[string]string, name, src string) bool {
	t.Helper()
	want, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	return files[name] == string(want)
}

func TestBuildAudioVariantsAndPackageForms(t *testing.T) {
	t.Run("m4b-prefixed-no-modified", func(t *testing.T) {
		in := setup(t, fixture{audio: "m4b", prefixed: true, noModified: true})
		var out bytes.Buffer
		if _, err := Build(context.Background(), in, &out); err != nil {
			t.Fatal(err)
		}
		_, files := readZip(t, out.Bytes())
		if !copied(t, files, "OEBPS/liseur-overlay/audio-001.m4a", in.Audio.Single) {
			t.Fatal("m4b not copied byte for byte")
		}
		opf := files["OEBPS/content.opf"]
		for _, want := range []string{
			`<opf:item id="lt-mo-smil-0001"`,
			`<opf:meta property="media:active-class">`,
			`<opf:meta property="dcterms:modified">`,
		} {
			if !strings.Contains(opf, want) {
				t.Errorf("OPF lacks %q:\n%s", want, opf)
			}
		}
		if strings.Contains(opf, "<item ") || strings.Contains(opf, "<meta ") {
			t.Errorf("unprefixed element inserted:\n%s", opf)
		}
	})
	t.Run("directory-entries", func(t *testing.T) {
		in := setup(t, fixture{dirEntries: true})
		var out bytes.Buffer
		if _, err := Build(context.Background(), in, &out); err != nil {
			t.Fatal(err)
		}
		_, files := readZip(t, out.Bytes())
		if _, ok := files["OEBPS/liseur-overlay/0001.smil"]; !ok {
			t.Fatalf("no overlay written: %v", keys(files))
		}
	})
	t.Run("opus", func(t *testing.T) {
		in := setup(t, fixture{audio: "opus"})
		var out bytes.Buffer
		if _, err := Build(context.Background(), in, &out); err != nil {
			t.Fatal(err)
		}
		_, files := readZip(t, out.Bytes())
		if !copied(t, files, "OEBPS/liseur-overlay/audio-002.opus", in.Audio.Tracks[1]) {
			t.Fatal("opus not copied byte for byte")
		}
		if !strings.Contains(files["OEBPS/content.opf"], `media-type="audio/ogg; codecs=opus"`) {
			t.Fatal("opus media type missing")
		}
	})
}

func TestBuildRejections(t *testing.T) {
	cases := map[string]fixture{
		"epub2":        {version: "2.0"},
		"fixed-layout": {layout: `<meta property="rendition:layout">pre-paginated</meta>`},
		"overlay":      {mediaOverlay: ` media-overlay="old"`},
		"encrypted":    {encrypted: true},
		"signed":       {signed: true},
		"fixed-spine":  {itemrefProps: "rendition:layout-pre-paginated"},
	}
	for name, fx := range cases {
		t.Run(name, func(t *testing.T) {
			in := setup(t, fx)
			if _, err := Build(context.Background(), in, io.Discard); !errors.Is(err, ErrUnsupported) {
				t.Fatalf("err = %v", err)
			}
		})
	}
	t.Run("changed-audio", func(t *testing.T) {
		in := setup(t, fixture{})
		genAudio(t, in.Audio.Tracks[0], "-af", "volume=0.5")
		if _, err := Build(context.Background(), in, io.Discard); !errors.Is(err, ErrInputsChanged) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("changed-epub", func(t *testing.T) {
		in := setup(t, fixture{})
		writeEPUB(t, in.EPUBPath, fixture{layout: `<meta property="x">y</meta>`})
		if _, err := Build(context.Background(), in, io.Discard); !errors.Is(err, ErrInputsChanged) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRelPath(t *testing.T) {
	for _, c := range [][3]string{
		{"OEBPS/liseur-overlay", "OEBPS/Text/a b.xhtml", "../Text/a%20b.xhtml"},
		{"", "OEBPS/x.smil", "OEBPS/x.smil"},
		{"OEBPS", "OEBPS/liseur-overlay/a:b.css", "liseur-overlay/a%3Ab.css"},
		{"OEBPS/Text", "OEBPS/Text/c.xhtml", "c.xhtml"},
	} {
		if got := relPath(c[0], c[1]); got != c[2] {
			t.Errorf("relPath(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
