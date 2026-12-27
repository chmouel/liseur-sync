package epub

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"strings"
	"time"
)

// Keep the XHTML navigation document next to the NCX so relative chapter
// links, including fragments, mean the same thing in both documents.
type epub2Upgrade struct {
	ncx, nav, uid string
	source        []byte
}

func (a *Archive) prepareUpgrade(pkg translationPackage, raw []byte, target string) (*epub2Upgrade, []byte, error) {
	for _, item := range pkg.Items {
		if item.Media != "application/x-dtbncx+xml" || (pkg.Spine.TOC != "" && item.ID != pkg.Spine.TOC) {
			continue
		}
		ncx := a.ResolveHref(item.Href)
		ref, err := url.Parse(strings.TrimSpace(item.Href))
		if ncx == "" || err != nil || ref.IsAbs() || ref.Host != "" || strings.HasPrefix(ref.Path, "/") || strings.Contains(ref.Path, "\\") {
			return nil, nil, errors.New("invalid EPUB 2 table of contents")
		}
		const filename = "liseur-nav.xhtml"
		nav := path.Join(path.Dir(ncx), filename)
		href := (&url.URL{Path: path.Join(path.Dir(ref.Path), filename)}).String()
		if a.Resolve(nav) != "" || a.Resolve(sibling(nav, target)) != "" {
			return nil, nil, errors.New("navigation path already exists")
		}
		toc, err := a.ReadXML(ncx)
		if err != nil {
			return nil, nil, err
		}
		source, err := navigation(toc, strings.TrimSpace(pkg.Language))
		if err != nil {
			return nil, nil, err
		}
		opf, err := upgradePackage(raw, pkg, href)
		u := &epub2Upgrade{ncx: ncx, nav: nav, source: source}
		for _, identifier := range pkg.Identifiers {
			if pkg.Identifier != "" && (identifier.ID == pkg.Identifier || len(pkg.Identifiers) == 1) {
				u.uid = strings.TrimSpace(identifier.Value)
			}
		}
		return u, opf, err
	}
	return nil, nil, errors.New("missing EPUB 2 table of contents")
}

func upgradeXHTML(raw []byte) ([]byte, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	for {
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return raw, nil
		case xml.Directive:
			fields := strings.Fields(string(t))
			if len(fields) >= 2 && fields[0] == "DOCTYPE" && strings.EqualFold(fields[1], "html") {
				return bytes.Join([][]byte{raw[:start], []byte("<!DOCTYPE html>"), raw[dec.InputOffset():]}, nil), nil
			}
		}
	}
}

type navPoint struct {
	Label   string `xml:"navLabel>text"`
	Content struct {
		Src string `xml:"src,attr"`
	} `xml:"content"`
	Children []navPoint `xml:"navPoint"`
}

// Build each navigation document from its own NCX so labels are translated
// only once and links already point to the right rendition.
func navigation(raw []byte, lang string) ([]byte, error) {
	var ncx struct {
		Points []navPoint `xml:"navMap>navPoint"`
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Entity = xml.HTMLEntity
	if err := dec.Decode(&ncx); err != nil || len(ncx.Points) == 0 {
		return nil, errors.New("invalid EPUB 2 table of contents")
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="%s"><head><title>Contents</title></head><body><nav epub:type="toc">`, html.EscapeString(lang))
	var list func([]navPoint) error
	list = func(points []navPoint) error {
		out.WriteString("<ol>")
		for _, p := range points {
			ref, err := url.Parse(p.Content.Src)
			if err != nil || ref.IsAbs() || ref.Host != "" || ref.Path == "" || strings.TrimSpace(p.Label) == "" {
				return errors.New("invalid EPUB 2 navigation entry")
			}
			fmt.Fprintf(&out, `<li><a href="%s">%s</a>`, html.EscapeString(p.Content.Src), html.EscapeString(p.Label))
			if len(p.Children) > 0 {
				if err := list(p.Children); err != nil {
					return err
				}
			}
			out.WriteString("</li>")
		}
		out.WriteString("</ol>")
		return nil
	}
	if err := list(ncx.Points); err != nil {
		return nil, err
	}
	out.WriteString("</nav></body></html>")
	return out.Bytes(), nil
}

// Patch before scanning so the translation uses the new identifier and
// offsets. Keep the original spine, NCX and guide for older readers.
func upgradePackage(raw []byte, pkg translationPackage, href string) ([]byte, error) {
	const ns = ` xmlns="http://www.idpf.org/2007/opf"`
	cover, modified := "", false
	for _, m := range pkg.Meta {
		if m.Name == "cover" {
			cover = m.Content
		}
		if m.Property == "dcterms:modified" {
			modified = true
		}
	}
	ids := make(map[string]bool)
	for _, item := range pkg.Items {
		ids[item.ID] = true
	}
	id := "liseur-nav"
	for n := 2; ids[id]; n++ {
		id = fmt.Sprintf("liseur-nav-%d", n)
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Entity = xml.HTMLEntity
	var out bytes.Buffer
	prev := 0
	replace := func(start, end int, value string) {
		out.Write(raw[prev:start])
		out.WriteString(value)
		prev = end
	}
	for {
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		end := int(dec.InputOffset())
		switch el := tok.(type) {
		case xml.StartElement:
			tag := raw[start:end]
			at := end - 1
			if raw[at-1] == '/' {
				at--
			}
			switch {
			case el.Name.Local == "package":
				for _, idx := range attribute.FindAllSubmatchIndex(tag, -1) {
					if string(tag[idx[2]:idx[3]]) == "version" {
						replace(start+idx[4]+1, start+idx[5]-1, "3.0")
					}
				}
			case el.Name.Space == "http://purl.org/dc/elements/1.1/":
				for _, idx := range attribute.FindAllSubmatchIndex(tag, -1) {
					key := string(tag[idx[2]:idx[3]])
					switch key {
					case "opf:role", "opf:file-as", "opf:scheme", "opf:event":
						replace(start+idx[0], start+idx[1], "")
					}
				}
				// Some EPUB 2 packages omit the id on their sole identifier.
				if el.Name.Local == "identifier" && len(pkg.Identifiers) == 1 && pkg.Identifiers[0].ID == "" && pkg.Identifier != "" {
					replace(at, at, ` id="`+html.EscapeString(pkg.Identifier)+`"`)
				}
			case el.Name.Local == "item" && cover != "":
				isCover, image := false, false
				for _, attr := range el.Attr {
					if attr.Name.Local == "id" && attr.Value == cover {
						isCover = true
					}
					if attr.Name.Local == "media-type" && strings.HasPrefix(attr.Value, "image/") {
						image = true
					}
					if attr.Name.Local == "properties" {
						isCover = false
						break
					}
				}
				if isCover && image {
					replace(at, at, ` properties="cover-image"`)
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "metadata":
				if !modified {
					replace(start, start, `<meta`+ns+` property="dcterms:modified">`+time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)+`</meta>`)
				}
			case "manifest":
				replace(start, start, `<item`+ns+` id="`+id+`" properties="nav" href="`+html.EscapeString(href)+`" media-type="application/xhtml+xml"/>`)
			}
		}
	}
	out.Write(raw[prev:])
	return out.Bytes(), nil
}
