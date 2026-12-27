package epub

import (
	"bytes"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Translation keeps the original markup locally. The model sees only numbered
// paragraphs with markers between text runs, never tags or link destinations.
type Translation struct {
	renditions   []rendition
	upgrade      *epub2Upgrade
	linear       map[string]bool
	Language     string
	Paragraphs   []TextBlock
	docs         []translationDoc
	words        int
	identifierID string
	edition      string
}

type TextBlock struct {
	ID       int    `json:"id"`
	Text     string `json:"text"`
	Document int    `json:"-"`
}

type translationDoc struct {
	name  string
	raw   []byte
	edits []textEdit
}

type textEdit struct {
	start, end int
	id         int // zero for fixed metadata edits
	part       int
	value      string
}

var marker = regexp.MustCompile(`⟦[0-9]+⟧`)

// Parts checks the exact marker sequence before mapping a translation back
// onto the original text runs.
func (b TextBlock) Parts(translated string) ([]string, error) {
	if strings.TrimSpace(marker.ReplaceAllString(translated, "")) == "" ||
		!slices.Equal(marker.FindAllString(b.Text, -1), marker.FindAllString(translated, -1)) {
		return nil, fmt.Errorf("missing text or incorrect inline markers in paragraph %d", b.ID)
	}
	return marker.Split(translated, -1), nil
}

type translationPackage struct {
	Version string `xml:"version,attr"`
	Meta    []struct {
		Name     string `xml:"name,attr"`
		Content  string `xml:"content,attr"`
		Property string `xml:"property,attr"`
	} `xml:"metadata>meta"`
	Identifiers []struct {
		ID    string `xml:"id,attr"`
		Value string `xml:",chardata"`
	} `xml:"metadata>identifier"`
	Identifier string `xml:"unique-identifier,attr"`
	Language   string `xml:"metadata>language"`
	Items      []struct {
		ID      string `xml:"id,attr"`
		Href    string `xml:"href,attr"`
		Media   string `xml:"media-type,attr"`
		Overlay string `xml:"media-overlay,attr"`
	} `xml:"manifest>item"`
	Spine struct {
		TOC  string `xml:"toc,attr"`
		Refs []struct {
			ID     string `xml:"idref,attr"`
			Linear string `xml:"linear,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

func (a *Archive) PrepareTranslation(target string, multilingual bool) (*Translation, error) {
	if target == "" || strings.ContainsAny(target, "\"'&<>") {
		return nil, errors.New("invalid translation language")
	}
	if a.Resolve("META-INF/encryption.xml") != "" || a.Resolve("META-INF/signatures.xml") != "" {
		return nil, errors.New("cannot translate encrypted or signed EPUBs")
	}
	raw, err := a.ReadXML(a.OPF)
	if err != nil {
		return nil, err
	}
	var pkg translationPackage
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Entity = xml.HTMLEntity
	if dec.Decode(&pkg) != nil {
		return nil, errors.New("invalid EPUB package")
	}
	// Readers use the publication identifier to keep editions separate.
	var uuid [16]byte
	rand.Read(uuid[:])
	uuid[6] = uuid[6]&0x0f | 0x40
	uuid[8] = uuid[8]&0x3f | 0x80
	book := &Translation{Language: strings.TrimSpace(pkg.Language), identifierID: pkg.Identifier,
		edition: fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", uuid[:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:])}
	names := map[string]string{}
	var others []string
	ncx := map[string]bool{}
	for _, it := range pkg.Items {
		if it.Overlay != "" {
			return nil, errors.New("cannot translate EPUBs with media overlays")
		}
		href := a.ResolveHref(it.Href)
		ext := strings.ToLower(it.Href)
		isNCX := it.Media == "application/x-dtbncx+xml" || strings.HasSuffix(ext, ".ncx")
		if !isNCX && it.Media != "application/xhtml+xml" && it.Media != "text/html" && !strings.HasSuffix(ext, ".xhtml") && !strings.HasSuffix(ext, ".html") && !strings.HasSuffix(ext, ".htm") {
			continue
		}
		if href == "" {
			return nil, errors.New("missing EPUB text document")
		}
		names[it.ID] = href
		ncx[href] = isNCX
		others = append(others, href)
	}
	var order []string
	book.linear = map[string]bool{}
	for _, ref := range pkg.Spine.Refs {
		if name := names[ref.ID]; name != "" {
			order = append(order, name)
			if ref.Linear != "no" {
				book.linear[name] = true
			}
		}
	}
	if len(order) == 0 {
		return nil, errors.New("EPUB has no text chapters")
	}
	if multilingual && pkg.Version != "2.0" && !strings.HasPrefix(pkg.Version, "3.") {
		return nil, errors.New("multilingual export requires EPUB 2 or 3")
	}
	if multilingual && pkg.Version == "2.0" {
		book.upgrade, raw, err = a.prepareUpgrade(pkg, raw, target)
		if err != nil {
			return nil, err
		}
	}
	if err := book.scan(a.OPF, raw, "opf", target); err != nil {
		return nil, err
	}
	seen := map[string]bool{a.OPF: true}
	before := len(book.Paragraphs)
	for i, name := range append(order, others...) {
		if i == len(order) && len(book.Paragraphs) == before {
			return nil, errors.New("EPUB has no readable chapters")
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		raw, err := a.ReadXML(name)
		if err != nil {
			return nil, err
		}
		kind := "xhtml"
		if ncx[name] {
			kind = "ncx"
		}
		if book.upgrade != nil && kind == "xhtml" {
			raw, err = upgradeXHTML(raw)
			if err != nil {
				return nil, err
			}
		}
		if err := book.scan(name, raw, kind, target); err != nil {
			return nil, err
		}
	}
	if multilingual {
		if err := book.multilingual(a, target); err != nil {
			return nil, err
		}
	}
	return book, nil
}

// Match complete attributes so a quoted title containing "lang=" is untouched.
var attribute = regexp.MustCompile(`\s([^\s=]+)\s*=\s*("[^"]*"|'[^']*')`)

func (b *Translation) scan(name string, raw []byte, kind, target string) error {
	doc := translationDoc{name: name, raw: raw}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Entity = xml.HTMLEntity
	var stack []string
	var text strings.Builder
	skip, part := 0, 0

	flush := func() {
		if part > 0 {
			b.Paragraphs = append(b.Paragraphs, TextBlock{len(b.Paragraphs) + 1, text.String(), len(b.docs)})
			text.Reset()
			part = 0
		}
	}
	for {
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("invalid EPUB XML, expected UTF-8 XHTML")
		}
		end := int(dec.InputOffset())
		switch t := tok.(type) {
		case xml.StartElement:
			tag := t.Name.Local
			if len(stack) > 1024 {
				return errors.New("EPUB markup is too deeply nested")
			}
			stack = append(stack, tag)
			if skip > 0 {
				continue
			}
			if isBlock(tag) || isFlow(tag) || kind != "xhtml" || tag == "title" {
				flush()
			}
			switch tag {
			case "script", "style", "code", "kbd", "samp", "math", "svg", "rt", "rp", "audio", "video":
				skip = len(stack)
			}
			ncxUID := false
			for _, attr := range t.Attr {
				if kind == "opf" && tag == "identifier" && attr.Name.Local == "id" && attr.Value != "" && attr.Value == b.identifierID {
					stack[len(stack)-1] = "publication-id"
				}
				if kind == "ncx" && tag == "meta" && attr.Name.Local == "name" && attr.Value == "dtb:uid" {
					ncxUID = true
				}
				if attr.Name.Local == "translate" && attr.Value == "no" {
					skip = len(stack)
				}
				if attr.Name.Local == "property" && attr.Value == "dcterms:modified" {
					stack[len(stack)-1] = "modified"
				}
			}
			if skip > 0 {
				continue
			}
			for _, idx := range attribute.FindAllSubmatchIndex(raw[start:end], -1) {
				key := string(raw[start+idx[2] : start+idx[3]])
				if key == "content" && ncxUID {
					doc.edits = append(doc.edits, textEdit{start: start + idx[4] + 1, end: start + idx[5] - 1, value: b.edition})
				}
				if key == "lang" || key == "xml:lang" {
					doc.edits = append(doc.edits, textEdit{start: start + idx[4] + 1, end: start + idx[5] - 1, value: target})
				}
			}
		case xml.EndElement:
			if skip == len(stack) {
				skip = 0
			}
			stack = stack[:len(stack)-1]
			if skip > 0 {
				continue
			}
			tag := t.Name.Local
			if isBlock(tag) || isFlow(tag) || kind != "xhtml" || tag == "title" {
				flush()
			}
			if kind == "opf" && tag == "metadata" && b.Language == "" && start < end {
				doc.edits = append(doc.edits, textEdit{start: start, end: start, value: `<dc:language xmlns:dc="http://purl.org/dc/elements/1.1/">` + target + "</dc:language>"})
			}
		case xml.CharData:
			if skip > 0 || len(stack) == 0 {
				continue
			}
			tag := stack[len(stack)-1]
			switch kind {
			case "opf":
				switch tag {
				case "publication-id":
					doc.edits = append(doc.edits, textEdit{start: start, end: end, value: b.edition})
					continue
				case "language":
					doc.edits = append(doc.edits, textEdit{start: start, end: end, value: target})
					continue
				case "modified":
					doc.edits = append(doc.edits, textEdit{start: start, end: end, value: time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)})
					continue
				case "title", "description", "subject":
				default:
					continue
				}
			case "ncx":
				if tag != "text" || slices.Contains(stack, "docAuthor") {
					continue
				}
			}
			s := string(t)
			if strings.TrimSpace(s) == "" {
				continue
			}
			if marker.MatchString(s) {
				return errors.New("EPUB text conflicts with translation markers")
			}
			for range strings.FieldsSeq(s) {
				b.words++
			}
			if b.words > MaxBookWords || len(b.Paragraphs) >= MaxBookWords || part >= 4096 {
				return errors.New("EPUB exceeds translation limits")
			}
			if part > 0 {
				text.WriteString("⟦" + strconv.Itoa(part) + "⟧")
			}
			text.WriteString(s)
			part++
			doc.edits = append(doc.edits, textEdit{start: start, end: end, id: len(b.Paragraphs) + 1, part: part - 1})
		}
	}
	flush()
	b.docs = append(b.docs, doc)
	return nil
}

func (b *Translation) Write(a *Archive, w io.Writer, translated []string) error {
	if len(translated) != len(b.Paragraphs) {
		return errors.New("incomplete EPUB translation")
	}
	replaced := map[string][]byte{}
	for _, doc := range b.docs {
		var out bytes.Buffer
		var parts []string
		prev := 0
		for _, e := range doc.edits {
			out.Write(doc.raw[prev:e.start])
			if e.id == 0 {
				out.WriteString(e.value)
			} else {
				if e.part == 0 {
					var err error
					parts, err = b.Paragraphs[e.id-1].Parts(translated[e.id-1])
					if err != nil {
						return err
					}
				}
				if err := xml.EscapeText(&out, []byte(parts[e.part])); err != nil {
					return err
				}
			}
			prev = e.end
		}
		out.Write(doc.raw[prev:])
		replaced[doc.name] = out.Bytes()
	}
	if len(b.renditions) > 0 {
		return b.writeRenditions(a, w, replaced)
	}
	return a.Write(w, replaced, nil)
}
