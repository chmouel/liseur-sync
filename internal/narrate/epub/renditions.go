package epub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"strings"

	"golang.org/x/text/language"
)

const mapping = "liseur-renditions.xhtml"

type rendition struct {
	Package  string `xml:"full-path,attr"`
	Language string `xml:"http://www.idpf.org/2013/rendition language,attr"`
}

// Sibling documents keep relative URLs to shared styles, images and fonts valid.
func sibling(name, lang string) string {
	return path.Join(path.Dir(name), "liseur-"+lang+"-"+path.Base(name))
}

func (b *Translation) multilingual(a *Archive, target string) error {
	raw, err := a.ReadXML("META-INF/container.xml")
	if err != nil {
		return err
	}
	var c struct {
		Roots []rendition `xml:"rootfiles>rootfile"`
		Links []struct {
			Href string `xml:"href,attr"`
		} `xml:"links>link"`
	}
	if xml.Unmarshal(raw, &c) != nil || len(c.Roots) == 0 || c.Roots[0].Package != a.OPF || len(c.Roots) >= 32 {
		return errors.New("unsupported EPUB container")
	}
	if b.upgrade != nil && len(c.Roots) != 1 {
		return errors.New("cannot upgrade a multi-package EPUB 2")
	}
	if len(c.Roots) > 1 {
		if len(c.Links) != 1 || c.Links[0].Href != mapping || a.Resolve(mapping) == "" {
			return errors.New("unsupported rendition mapping")
		}
	} else if len(c.Links) > 0 || a.Resolve(mapping) != "" {
		return errors.New("container links or mapping already present")
	}
	c.Roots[0].Language = b.Language
	for i, r := range c.Roots {
		tag, err := language.Parse(r.Language)
		if err != nil || tag == language.Und || (i > 0 && (r.Package != sibling(a.OPF, tag.String()) || a.Resolve(r.Package) == "")) {
			return errors.New("invalid rendition or missing source language")
		}
		if strings.EqualFold(tag.String(), target) {
			return errors.New("language already present")
		}
		c.Roots[i].Language = tag.String()
	}
	for _, doc := range b.docs {
		if a.Resolve(sibling(doc.name, target)) != "" {
			return errors.New("rendition path already exists")
		}
	}
	b.renditions = append(c.Roots, rendition{sibling(a.OPF, target), target})
	return nil
}

func renditionID(name xml.Name) bool {
	return name.Local == "id" && (name.Space == "" || name.Space == "http://www.w3.org/XML/1998/namespace")
}

// Keep the first target of each fragment link. Remove unusable IDs before
// adding block anchors so both renditions get the same collision-free IDs.
func cleanRenditionIDs(raw []byte, used map[string]bool) ([]byte, error) {
	scan := xml.NewDecoder(bytes.NewReader(raw))
	scan.Entity = xml.HTMLEntity
	var out bytes.Buffer
	prev := 0
	for {
		start := int(scan.InputOffset())
		tok, err := scan.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		var attrs [][]int
		for i, attr := range el.Attr {
			if !renditionID(attr.Name) {
				continue
			}
			if strings.TrimSpace(attr.Value) != "" && !used[attr.Value] {
				used[attr.Value] = true
				continue
			}
			if attrs == nil {
				tag := raw[start:scan.InputOffset()]
				attrs = attribute.FindAllSubmatchIndex(tag, -1)
				if len(attrs) != len(el.Attr) {
					return nil, errors.New("invalid XHTML attributes")
				}
				// encoding/xml also accepts adjacent attributes. Reject gaps
				// rather than cutting an apparent ID out of a quoted value.
				pos := bytes.IndexAny(tag, " \t\n\r")
				for _, match := range attrs {
					if pos < 0 || len(bytes.TrimSpace(tag[pos:match[0]])) != 0 {
						return nil, errors.New("invalid XHTML attributes")
					}
					pos = match[1]
				}
			}
			out.Write(raw[prev : start+attrs[i][0]])
			prev = start + attrs[i][1]
		}
	}
	if prev == 0 {
		return raw, nil
	}
	out.Write(raw[prev:])
	return out.Bytes(), nil
}

// Add identical block IDs to both copies without reserializing mixed XHTML.
// Rewrite only links to translated documents, including OPF and NCX links.
func (a *Archive) renditionDoc(raw []byte, name, lang string, linear bool, docs map[string][]byte) ([]byte, []string, error) {
	used := map[string]bool{}
	if linear {
		var err error
		raw, err = cleanRenditionIDs(raw, used)
		if err != nil {
			return nil, nil, err
		}
	}
	var out bytes.Buffer
	var ids []string
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Entity = xml.HTMLEntity
	prefix := "liseur-p"
	prev := 0
	for {
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		end := int(dec.InputOffset())
		if lang != "" {
			for _, idx := range attribute.FindAllSubmatchIndex(raw[start:end], -1) {
				key := string(raw[start+idx[2] : start+idx[3]])
				if key != "href" && key != "src" && key != "xlink:href" {
					continue
				}
				lo, hi := start+idx[4]+1, start+idx[5]-1
				u, err := url.Parse(html.UnescapeString(string(raw[lo:hi])))
				if err != nil || u.IsAbs() || u.Host != "" || u.Path == "" {
					continue
				}
				file := path.Join(path.Dir(name), u.Path)
				if docs[file] == nil && docs[a.Resolve(file)] == nil {
					continue
				}
				u.Path = sibling(u.Path, lang)
				out.Write(raw[prev:lo])
				out.WriteString(html.EscapeString(u.String()))
				prev = hi
			}
		}
		if !linear || !isBlock(el.Name.Local) || el.Name.Local == "br" {
			continue
		}
		id := ""
		for _, attr := range el.Attr {
			if renditionID(attr.Name) {
				id = attr.Value
			}
		}
		if id == "" {
			id = fmt.Sprintf("%s%d", prefix, len(ids)+1)
			for used[id] {
				id += "x"
			}
			at := end - 1
			if raw[at-1] == '/' {
				at--
			}
			out.Write(raw[prev:at])
			fmt.Fprintf(&out, ` id="%s"`, id)
			prev = at
		}
		ids = append(ids, id)
	}
	out.Write(raw[prev:])
	return out.Bytes(), ids, nil
}

func (b *Translation) writeRenditions(a *Archive, w io.Writer, translated map[string][]byte) error {
	roots := b.renditions
	target := roots[len(roots)-1].Language
	var container, m bytes.Buffer
	container.WriteString(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" xmlns:rendition="http://www.idpf.org/2013/rendition" version="1.0"><rootfiles>`)
	for _, r := range roots {
		fmt.Fprintf(&container, `<rootfile full-path="%s" rendition:language="%s" media-type="application/oebps-package+xml"/>`, html.EscapeString(r.Package), r.Language)
	}
	container.WriteString(`</rootfiles><links><link href="` + mapping + `" rel="mapping" media-type="application/xhtml+xml"/></links></container>`)
	m.WriteString(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><meta name="epub.multiple.renditions.version" content="1.0"/></head><body><nav epub:type="resource-map">`)
	replaced := map[string][]byte{"META-INF/container.xml": container.Bytes()}
	extra := map[string][]byte{}
	if u := b.upgrade; u != nil {
		translated[u.nav] = u.source
	}
	for _, doc := range b.docs {
		name := doc.name
		src, ids, err := a.renditionDoc(doc.raw, name, "", b.linear[name], translated)
		if err != nil {
			return err
		}
		dst, _, err := a.renditionDoc(translated[name], name, target, b.linear[name], translated)
		if err != nil {
			return err
		}
		if u := b.upgrade; u != nil && name == u.ncx {
			// The original NCX must match the repaired package identifier.
			for _, edit := range doc.edits {
				if u.uid != "" && edit.id == 0 && edit.value == b.edition {
					src = bytes.Join([][]byte{src[:edit.start], []byte(html.EscapeString(u.uid)), src[edit.end:]}, nil)
					break
				}
			}
			extra[u.nav] = u.source
			extra[sibling(u.nav, target)], err = navigation(dst, target)
			if err != nil {
				return err
			}
		}
		extra[sibling(name, target)] = dst
		if b.linear[name] || b.upgrade != nil {
			replaced[name] = src
		}
		if !b.linear[name] {
			continue
		}
		for _, id := range append([]string{""}, ids...) {
			m.WriteString("<ul>")
			for i, r := range roots {
				href := name
				if i > 0 {
					href = sibling(name, r.Language)
				}
				link := url.URL{Path: href, Fragment: id}
				pkg := url.URL{Path: r.Package}
				fmt.Fprintf(&m, `<li><a epub:rendition="%s" href="%s"/></li>`, html.EscapeString(pkg.String()), html.EscapeString(link.String()))
			}
			m.WriteString("</ul>")
			if m.Len() > 32<<20 {
				return errors.New("rendition map too large")
			}
		}
	}
	m.WriteString("</nav></body></html>")
	if a.Resolve(mapping) != "" {
		replaced[mapping] = m.Bytes()
	} else {
		extra[mapping] = m.Bytes()
	}
	return a.Write(w, replaced, func(z *zip.Writer) error {
		for name, data := range extra {
			if err := WriteEntry(z, name, zip.Deflate, bytes.NewReader(data)); err != nil {
				return err
			}
		}
		return nil
	})
}
