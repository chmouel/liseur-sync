package mediaoverlay

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	dcNS  = "http://purl.org/dc/elements/1.1/"
	opfNS = "http://www.idpf.org/2007/opf"
)

type opfItem struct {
	id, href, mediaType string
	mediaOverlay        bool
	tagStart, tagEnd    int
}

// opfDoc records the byte positions needed to patch a package document
// without re-serialising it.
type opfDoc struct {
	raw         []byte
	version     string
	fixedLayout bool
	metaPrefix  string // element prefix used in <metadata>, e.g. "opf:"
	itemPrefix  string // element prefix used in <manifest>
	items       []opfItem
	ids         map[string]bool
	metadataEnd int    // offset of </metadata>
	manifestEnd int    // offset of </manifest>
	uniqueID    string // package unique-identifier
	identifier  [2]int // content range of the unique dc:identifier, or -1
	modified    [2]int // content range of dcterms:modified, or -1
	edits       []edit
}

type edit struct {
	start, end int
	text       string
}

func parseOPFDoc(raw []byte) (*opfDoc, error) {
	d := &opfDoc{raw: raw, ids: map[string]bool{}, metadataEnd: -1, manifestEnd: -1,
		identifier: [2]int{-1, -1}, modified: [2]int{-1, -1}}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var metaProp, layout string
	var contentStart int
	var contentTarget *[2]int
	for {
		before := int(dec.InputOffset())
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		after := int(dec.InputOffset())
		selfClosing := bytes.HasSuffix(raw[before:after], []byte("/>"))
		switch t := tok.(type) {
		case xml.StartElement:
			id := attr(t, "id")
			if id != "" {
				d.ids[id] = true
			}
			switch {
			case t.Name.Local == "package" && t.Name.Space == opfNS:
				d.version = attr(t, "version")
				d.uniqueID = attr(t, "unique-identifier")
			case t.Name.Local == "metadata" && t.Name.Space == opfNS:
				d.metaPrefix = prefixOf(raw[before:after])
			case t.Name.Local == "manifest" && t.Name.Space == opfNS:
				d.itemPrefix = prefixOf(raw[before:after])
			case t.Name.Local == "itemref" && t.Name.Space == opfNS:
				if slices.Contains(strings.Fields(attr(t, "properties")), "rendition:layout-pre-paginated") {
					d.fixedLayout = true
				}
			case t.Name.Local == "item" && t.Name.Space == opfNS:
				d.items = append(d.items, opfItem{id: id, href: attr(t, "href"), mediaType: attr(t, "media-type"),
					mediaOverlay: attr(t, "media-overlay") != "", tagStart: before, tagEnd: after})
			case t.Name.Local == "identifier" && t.Name.Space == dcNS && id != "" && id == d.uniqueID && !selfClosing:
				contentTarget, contentStart = &d.identifier, after
			case t.Name.Local == "meta" && t.Name.Space == opfNS:
				metaProp, layout = "", ""
				if attr(t, "refines") == "" {
					metaProp = attr(t, "property")
				}
				if metaProp == "dcterms:modified" && !selfClosing {
					contentTarget, contentStart = &d.modified, after
				}
			}
		case xml.CharData:
			if metaProp == "rendition:layout" {
				layout += string(t)
			}
		case xml.EndElement:
			if contentTarget != nil && (t.Name.Local == "identifier" || t.Name.Local == "meta") {
				*contentTarget = [2]int{contentStart, before}
				contentTarget = nil
			}
			switch {
			case t.Name.Local == "meta":
				if metaProp == "rendition:layout" && strings.TrimSpace(layout) == "pre-paginated" {
					d.fixedLayout = true
				}
				metaProp = ""
			case t.Name.Local == "metadata" && t.Name.Space == opfNS:
				d.metadataEnd = before
			case t.Name.Local == "manifest" && t.Name.Space == opfNS:
				d.manifestEnd = before
			}
		}
	}
	if d.metadataEnd < 0 || d.manifestEnd < 0 {
		return nil, errors.New("package document has no metadata or manifest")
	}
	return d, nil
}

// prefixOf returns the "prefix:" of a raw start tag, or "".
func prefixOf(tag []byte) string {
	name := bytes.TrimPrefix(tag, []byte("<"))
	if i := bytes.IndexAny(name, " \t\r\n/>"); i >= 0 {
		name = name[:i]
	}
	if i := bytes.IndexByte(name, ':'); i >= 0 {
		return string(name[:i+1])
	}
	return ""
}

func attr(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local && a.Name.Space == "" {
			return a.Value
		}
	}
	return ""
}

// newID returns an id unused in the package document.
func (d *opfDoc) newID(base string) string {
	id := base
	for n := 2; d.ids[id]; n++ {
		id = base + "-" + strconv.Itoa(n)
	}
	d.ids[id] = true
	return id
}

func (d *opfDoc) insert(at int, text string)    { d.edits = append(d.edits, edit{at, at, text}) }
func (d *opfDoc) replace(r [2]int, text string) { d.edits = append(d.edits, edit{r[0], r[1], text}) }

// addAttr adds an attribute to the start tag spanning [start, end).
func (d *opfDoc) addAttr(start, end int, name, value string) {
	at := end - 1
	if bytes.HasSuffix(d.raw[start:end], []byte("/>")) {
		at = end - 2
	}
	d.insert(at, " "+name+`="`+xmlEscape(value)+`"`)
}

// meta renders a metadata <meta> element with the document's prefix.
func (d *opfDoc) meta(attrs, value string) string {
	return "<" + d.metaPrefix + "meta " + attrs + ">" + xmlEscape(value) + "</" + d.metaPrefix + "meta>\n"
}

func (d *opfDoc) bytes() []byte {
	edits := slices.Clone(d.edits)
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var out bytes.Buffer
	prev := 0
	for _, e := range edits {
		out.Write(d.raw[prev:e.start])
		out.WriteString(e.text)
		prev = e.end
	}
	out.Write(d.raw[prev:])
	return out.Bytes()
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
