package epub

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"

	catalog "github.com/chmouel/liseur-sync/internal/epub"
	"golang.org/x/net/html"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/unicode/norm"
)

const (
	MaxChapterBytes = 8 << 20  // 8 MiB per XHTML resource
	MaxTotalBytes   = 32 << 20 // 32 MiB total text input
	MaxBookWords    = 600000
)

// Chapter holds the canonical normalized text of a single EPUB spine document.
type Chapter struct {
	Href string
	Text string
}

// Passage is a natural sentence or line segment inside a Chapter with UTF-16 offsets.
type Passage struct {
	Index       int
	ChapterIdx  int
	Href        string
	StartOffset int // UTF-16 code units within Chapter.Text
	EndOffset   int // UTF-16 code units within Chapter.Text (exclusive)
	Text        string
	FirstWord   int // index into Book.Words
	LastWord    int // exclusive index into Book.Words
}

// Word is a single whitespace-delimited printed word within a Passage.
type Word struct {
	Index       int
	ChapterIdx  int
	PassageIdx  int
	Href        string
	StartOffset int // UTF-16 code units within Chapter.Text
	EndOffset   int // UTF-16 code units within Chapter.Text (exclusive)
	Text        string
	Norm        string // normalized characters in the selected vocabulary
	FirstChar   int    // index into Book.NormChars
	LastChar    int    // exclusive index into Book.NormChars
}

// NormChar maps a single model-vocabulary character back to its canonical EPUB Word/Passage.
type NormChar struct {
	Rune       rune
	WordIdx    int
	PassageIdx int
	ChapterIdx int
}

// Book is the parsed, dual-representation EPUB ready for CTC forced alignment.
type Book struct {
	Digest    string
	Language  string // 2-3 letter lowercase code or ""
	Chapters  []Chapter
	Passages  []Passage
	Words     []Word
	NormChars []NormChar
	NormText  string // concatenated NormChar runes
}

// Validate checks that path is a valid EPUB archive with mimetype and an identifiable OPF package.
func Validate(filePath string) error {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return fmt.Errorf("invalid EPUB archive: %w", err)
	}
	defer func() { _ = zr.Close() }()
	arch := newArchive(&zr.Reader)
	f := arch.findExact("mimetype")
	if f == nil || f.UncompressedSize64 != 20 {
		return errors.New("invalid EPUB mimetype")
	}
	raw, err := arch.read(f)
	if err != nil || string(raw) != "application/epub+zip" {
		return errors.New("invalid EPUB mimetype")
	}
	if _, err := arch.findPackage(); err != nil {
		return err
	}
	return nil
}

// ReadBook parses an EPUB file in OPF spine order, extracting canonical text,
// UTF-16 passage/word offsets, and model-normalized characters.
func ReadBook(filePath string) (*Book, error) {
	digest, err := fileSHA256(filePath)
	if err != nil {
		return nil, err
	}
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid or damaged EPUB archive: %w", err)
	}
	defer func() { _ = zr.Close() }()

	arch := newArchive(&zr.Reader)
	opfName, err := arch.findPackage()
	if err != nil {
		return nil, err
	}
	opfRaw, err := arch.readXML(opfName)
	if err != nil {
		return nil, fmt.Errorf("read OPF %q: %w", opfName, err)
	}

	pkg, err := parseOPF(opfRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid EPUB package %q: %w", opfName, err)
	}

	lang := strings.ToLower(strings.SplitN(strings.TrimSpace(pkg.Language), "-", 2)[0])
	if !validLangRe.MatchString(lang) {
		lang = ""
	}

	var chapters []Chapter
	hasText := false
	for _, resolved := range spineDocuments(arch, pkg, opfName) {
		raw, err := arch.readByName(resolved)
		if err != nil {
			return nil, err
		}
		text, err := ChapterText(raw)
		if err != nil {
			return nil, fmt.Errorf("parse chapter %q: %w", resolved, err)
		}
		if text != "" {
			hasText = true
		}
		chapters = append(chapters, Chapter{Href: resolved, Text: text})
	}
	if !hasText {
		return nil, errors.New("EPUB has no readable chapters")
	}

	return BuildBook(digest, lang, chapters)
}

// spineDocuments returns the archive paths of the linear XHTML spine
// documents, in reading order, as used for Chapter.Href.
func spineDocuments(arch *epubArchive, pkg *opfPackage, opfName string) []string {
	baseDir := path.Dir(strings.ReplaceAll(opfName, "\\", "/"))
	if baseDir == "." {
		baseDir = ""
	}
	seen := make(map[string]bool)
	var out []string
	for _, ref := range pkg.Spine {
		if strings.EqualFold(ref.Linear, "no") {
			continue
		}
		item, ok := pkg.Manifest[ref.IDRef]
		if !ok {
			continue
		}
		hrefRaw := strings.ReplaceAll(strings.TrimSpace(item.Href), "\\", "/")
		u, err := url.Parse(hrefRaw)
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
			continue
		}
		media := strings.ToLower(strings.TrimSpace(strings.SplitN(item.MediaType, ";", 2)[0]))
		lowerPath := strings.ToLower(u.Path)
		if media != "application/xhtml+xml" && media != "text/html" &&
			!strings.HasSuffix(lowerPath, ".html") &&
			!strings.HasSuffix(lowerPath, ".htm") &&
			!strings.HasSuffix(lowerPath, ".xhtml") {
			continue
		}
		resolved := arch.resolveHref(baseDir, u.Path)
		if resolved == "" || seen[resolved] {
			continue
		}
		seen[resolved] = true
		out = append(out, resolved)
	}
	return out
}

// resolveHref resolves a manifest href path relative to the OPF directory
// to an archive entry name, or "" when absent.
func (a *epubArchive) resolveHref(baseDir, hrefPath string) string {
	unescaped, err := url.PathUnescape(hrefPath)
	if err != nil {
		unescaped = hrefPath
	}
	joined := path.Clean(path.Join(baseDir, strings.ReplaceAll(unescaped, "\\", "/")))
	return a.resolve(strings.TrimLeft(joined, "/"))
}

// BuildBook constructs a Book (passages, words, UTF-16 offsets, normalized char stream)
// from already-extracted chapters using the default ASCII normalizer.
// Call NormalizeWith(vocab.NormalizeWord) once the target language vocabulary is loaded.
func BuildBook(digest, lang string, chapters []Chapter) (*Book, error) {
	book := &Book{
		Digest:   digest,
		Language: lang,
		Chapters: chapters,
	}
	if err := book.NormalizeWith(NormalizeForModel); err != nil {
		return nil, err
	}
	return book, nil
}

// NormalizeWith rebuilds Passages, Words, NormChars, and NormText using normalizeWord
// (typically vocab.NormalizeWord for the selected QuartzNet language model).
func (book *Book) NormalizeWith(normalizeWord func(string) string) error {
	if normalizeWord == nil {
		normalizeWord = NormalizeForModel
	}
	book.Passages = book.Passages[:0]
	book.Words = book.Words[:0]
	book.NormChars = book.NormChars[:0]

	var normBuf strings.Builder
	for chIdx, ch := range book.Chapters {
		spans := SplitPassages(ch.Text)
		for _, sp := range spans {
			firstWord := len(book.Words)
			pIdx := len(book.Passages)

			// Split canonical passage quote by single spaces to locate printed words.
			offset := sp.StartOffset
			parts := strings.Split(sp.Text, " ")
			for _, part := range parts {
				partLen := utf16Len(part)
				end := offset + partLen
				normWord := normalizeWord(part)
				if normWord != "" {
					if len(book.Words) >= MaxBookWords {
						return errors.New("EPUB exceeds 600,000 tokens")
					}
					wIdx := len(book.Words)
					firstChar := len(book.NormChars)
					for _, r := range normWord {
						book.NormChars = append(book.NormChars, NormChar{
							Rune:       r,
							WordIdx:    wIdx,
							PassageIdx: pIdx,
							ChapterIdx: chIdx,
						})
						normBuf.WriteRune(r)
					}
					book.Words = append(book.Words, Word{
						Index:       wIdx,
						ChapterIdx:  chIdx,
						PassageIdx:  pIdx,
						Href:        ch.Href,
						StartOffset: offset,
						EndOffset:   end,
						Text:        part,
						Norm:        normWord,
						FirstChar:   firstChar,
						LastChar:    len(book.NormChars),
					})
				}
				offset = end + 1 // +1 for the single ASCII space separator
			}

			if len(book.Words) > firstWord {
				book.Passages = append(book.Passages, Passage{
					Index:       pIdx,
					ChapterIdx:  chIdx,
					Href:        ch.Href,
					StartOffset: sp.StartOffset,
					EndOffset:   sp.EndOffset,
					Text:        sp.Text,
					FirstWord:   firstWord,
					LastWord:    len(book.Words),
				})
			}
		}
	}

	book.NormText = normBuf.String()
	return nil
}

// PassageSpan is a canonical quote and its UTF-16 code-unit interval inside a chapter.
type PassageSpan struct {
	StartOffset int
	EndOffset   int
	Text        string
}

// SplitPassages splits canonical chapter text without changing its UTF-16 offsets.
func SplitPassages(text string) []PassageSpan {
	var out []PassageSpan
	offset := 0
	for line := range strings.SplitSeq(text, "\n") {
		runes := []rune(line)
		start := 0
		emit := func(end int) {
			part := string(runes[start:end])
			quote := strings.TrimSpace(part)
			if quote != "" {
				pos := offset + utf16Len(part[:strings.Index(part, quote)])
				out = append(out, PassageSpan{StartOffset: pos, EndOffset: pos + utf16Len(quote), Text: quote})
			}
			offset += utf16Len(part)
			start = end
		}
		for i := 0; i < len(runes); i++ {
			if !isSentencePunct(runes[i]) {
				continue
			}
			j := i + 1
			for j < len(runes) && isSentencePunct(runes[j]) {
				j++
			}
			// Full-width and script-specific terminators need no following space.
			unspaced := strings.ContainsRune("。！？؟։", runes[j-1])
			for j < len(runes) && isClosingQuote(runes[j]) {
				j++
			}
			// A spaced » can close a French quote or open a German one.
			if j+1 < len(runes) && unicode.IsSpace(runes[j]) && runes[j+1] == '»' &&
				(j+2 == len(runes) || unicode.IsSpace(runes[j+2])) {
				j += 2
			}
			if unspaced || j == len(runes) || unicode.IsSpace(runes[j]) {
				emit(j)
			}
			i = j - 1
		}
		if start < len(runes) {
			emit(len(runes))
		}
		offset++ // newline
	}
	return out
}

func isSentencePunct(r rune) bool {
	return strings.ContainsRune(".!?…。！？؟։", r)
}

func isClosingQuote(r rune) bool {
	return r == '"' || unicode.Is(unicode.Pf, r) || unicode.Is(unicode.Pe, r)
}

func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

var (
	validLangRe = regexp.MustCompile(`^[a-z]{2,3}$`)
	xmlEncRe    = regexp.MustCompile(`(?i)^\s*<\?xml\s+[^?]*?encoding\s*=\s*["']([\w.-]+)`)
	entityDecRe = regexp.MustCompile(`(?i)<!ENTITY\b`)
)

// ChapterText extracts canonical visible text from XHTML/HTML bytes, matching
// liseur-sync/internal/audiomap/transcript.go's alignmentText verbatim.
func ChapterText(data []byte) (string, error) {
	if entityDecRe.Match(data) {
		return "", errors.New("XML entity declarations are forbidden")
	}
	text := decodeBytes(data)
	doc, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return "", err
	}
	var blocks []string
	var buf strings.Builder
	flush := func() {
		if s := strings.Join(strings.Fields(norm.NFC.String(buf.String())), " "); s != "" {
			blocks = append(blocks, s)
		}
		buf.Reset()
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			buf.WriteString(n.Data)
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head", "template":
				return
			}
			for _, a := range n.Attr {
				if a.Key == "hidden" || (a.Key == "aria-hidden" && a.Val == "true") {
					return
				}
				if a.Key == "epub:type" {
					for _, v := range strings.Fields(a.Val) {
						if v == "noteref" || v == "footnote" || v == "endnote" {
							return
						}
					}
				}
			}
			if isBlock(n.Data) {
				flush()
				defer flush()
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	flush()
	return strings.Join(blocks, "\n"), nil
}

func decodeBytes(data []byte) string {
	if m := xmlEncRe.FindSubmatch(data); len(m) == 2 {
		encName := strings.TrimSpace(string(m[1]))
		if !strings.EqualFold(encName, "utf-8") && !strings.EqualFold(encName, "utf8") {
			if enc, err := ianaindex.IANA.Encoding(encName); err == nil && enc != nil {
				if decoded, err := enc.NewDecoder().Bytes(data); err == nil {
					return string(decoded)
				}
			}
		}
	}
	return string(data)
}

type epubArchive struct {
	zr        *zip.Reader
	byName    map[string]*zip.File
	aliases   map[string]string
	remaining int64
}

func newArchive(zr *zip.Reader) *epubArchive {
	a := &epubArchive{
		zr:        zr,
		byName:    make(map[string]*zip.File, len(zr.File)),
		aliases:   make(map[string]string, len(zr.File)),
		remaining: MaxTotalBytes,
	}
	for _, f := range zr.File {
		a.byName[f.Name] = f
		k := archiveKey(f.Name)
		if _, exists := a.aliases[k]; exists {
			a.aliases[k] = "" // ambiguous
		} else {
			a.aliases[k] = f.Name
		}
	}
	return a
}

func archiveKey(name string) string {
	clean := strings.TrimLeft(path.Clean(strings.ReplaceAll(name, "\\", "/")), "/")
	return strings.ToLower(norm.NFC.String(clean))
}

func (a *epubArchive) findExact(name string) *zip.File {
	return a.byName[name]
}

func (a *epubArchive) resolve(name string) string {
	if _, ok := a.byName[name]; ok {
		return name
	}
	return a.aliases[archiveKey(name)]
}

func (a *epubArchive) read(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > MaxChapterBytes {
		return nil, errors.New("EPUB text exceeds size limit")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("cannot read EPUB entry %q: %w", f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	limit := min(int64(MaxChapterBytes)+1, a.remaining+1)
	data, err := io.ReadAll(io.LimitReader(rc, limit))
	if err != nil {
		return nil, fmt.Errorf("cannot read EPUB entry %q: %w", f.Name, err)
	}
	a.remaining -= int64(len(data))
	if int64(len(data)) > MaxChapterBytes || a.remaining < 0 {
		return nil, errors.New("EPUB text exceeds size limit")
	}
	return data, nil
}

func (a *epubArchive) readByName(name string) ([]byte, error) {
	f, ok := a.byName[name]
	if !ok {
		return nil, fmt.Errorf("missing EPUB entry %q", name)
	}
	return a.read(f)
}

func (a *epubArchive) readXML(name string) ([]byte, error) {
	limit := min(int64(MaxChapterBytes), a.remaining)
	raw, err := a.readByName(name)
	if err != nil {
		return nil, err
	}
	decoded, err := catalog.DecodeXMLMetadata(raw, limit)
	if err != nil {
		return nil, err
	}
	// readByName already charged the original bytes.
	a.remaining -= max(0, int64(len(decoded)-len(raw)))
	return decoded, nil
}

func (a *epubArchive) findPackage() (string, error) {
	if container := a.resolve("META-INF/container.xml"); container != "" {
		if raw, err := a.readXML(container); err == nil {
			dec := xml.NewDecoder(bytes.NewReader(raw))
			for {
				tok, err := dec.Token()
				if err != nil {
					break
				}
				se, ok := tok.(xml.StartElement)
				if !ok || se.Name.Local != "rootfile" {
					continue
				}
				for _, attr := range se.Attr {
					if attr.Name.Local == "full-path" {
						fp := strings.TrimSpace(attr.Value)
						if opf := a.resolve(fp); opf != "" {
							return opf, nil
						}
						if unesc, err := url.PathUnescape(fp); err == nil {
							if opf := a.resolve(unesc); opf != "" {
								return opf, nil
							}
						}
					}
				}
			}
		}
	}
	var candidates []string
	for _, f := range a.zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".opf") {
			candidates = append(candidates, f.Name)
		}
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return "", errors.New("cannot identify the EPUB package document")
}

type opfItem struct {
	ID        string
	Href      string
	MediaType string
}

type opfItemRef struct {
	IDRef  string
	Linear string
}

type opfPackage struct {
	Language string
	Manifest map[string]opfItem
	Spine    []opfItemRef
}

func parseOPF(raw []byte) (*opfPackage, error) {
	pkg := &opfPackage{
		Manifest: make(map[string]opfItem),
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	inMetadata := false
	inManifest := false
	inSpine := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "metadata":
				inMetadata = true
			case "manifest":
				inManifest = true
			case "spine":
				inSpine = true
			case "language":
				if inMetadata && pkg.Language == "" {
					var val string
					if err := dec.DecodeElement(&val, &t); err == nil {
						pkg.Language = val
					}
				}
			case "item":
				if inManifest {
					var item opfItem
					for _, a := range t.Attr {
						switch a.Name.Local {
						case "id":
							item.ID = a.Value
						case "href":
							item.Href = a.Value
						case "media-type":
							item.MediaType = a.Value
						}
					}
					if item.ID != "" {
						pkg.Manifest[item.ID] = item
					}
				}
			case "itemref":
				if inSpine {
					var ref opfItemRef
					for _, a := range t.Attr {
						switch a.Name.Local {
						case "idref":
							ref.IDRef = a.Value
						case "linear":
							ref.Linear = a.Value
						}
					}
					if ref.IDRef != "" {
						pkg.Spine = append(pkg.Spine, ref)
					}
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "metadata":
				inMetadata = false
			case "manifest":
				inManifest = false
			case "spine":
				inSpine = false
			}
		}
	}
	return pkg, nil
}

func fileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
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
