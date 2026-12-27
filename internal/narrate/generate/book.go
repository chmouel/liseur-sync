package generate

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode/utf16"

	catalog "github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
	"golang.org/x/net/html"
)

type book struct {
	Title         string           `xml:"-"`
	Author        string           `xml:"-"`
	Language      string           `xml:"-"`
	Description   string           `xml:"-"`
	PublishedDate string           `xml:"-"`
	Subjects      []string         `xml:"-"`
	Series        []catalog.Series `xml:"-"`
	Titles        []string         `xml:"metadata>title"`
	Authors       []string         `xml:"metadata>creator"`
	Languages     []string         `xml:"metadata>language"`
	Meta          []struct {
		Name    string `xml:"name,attr"`
		Content string `xml:"content,attr"`
	} `xml:"metadata>meta"`
	Items []struct {
		ID         string `xml:"id,attr"`
		Href       string `xml:"href,attr"`
		Properties string `xml:"properties,attr"`
		MediaType  string `xml:"media-type,attr"`
	} `xml:"manifest>item"`
	titles     []string
	paragraphs []paragraph
	cover      []byte
}

type paragraph struct {
	ID              int    `json:"id"`
	Text            string `json:"text"`
	chapter, offset int
	href            string
}

func readBook(ctx context.Context, file string, preview bool) (*book, error) {
	a, err := epub.OpenArchive(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = a.Close() }()
	raw, err := a.ReadXML(a.OPF)
	if err != nil {
		return nil, err
	}
	var b book
	if err := xml.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	// Keep the basic credits for OPFs without namespaces or beyond catalog limits.
	metadata, _ := catalog.ParseMetadataDocument(ctx, raw, catalog.DefaultLimits())
	b.Title = metadata.Title
	if b.Title == "" {
		b.Title = firstNonempty(b.Titles)
	}
	b.Language = firstNonempty(b.Languages)
	b.PublishedDate = metadata.PublishedDate
	b.Subjects = metadata.Subjects
	b.Series = metadata.Series
	if metadata.Description != "" {
		b.Description, _ = epub.ChapterText([]byte(metadata.Description))
	}
	var authors []string
	for _, c := range metadata.Contributors {
		if c.Role == "author" {
			authors = append(authors, c.Name)
		}
	}
	if len(metadata.Contributors) == 0 {
		for _, author := range b.Authors {
			if author = strings.TrimSpace(author); author != "" {
				authors = append(authors, author)
			}
		}
	}
	b.Author = strings.Join(authors, ", ")
	spine, err := a.Spine()
	if err != nil {
		return nil, err
	}
	var coverID, cover, nav, ncx string
	for _, m := range b.Meta {
		if m.Name == "cover" {
			coverID = m.Content
		}
	}
	for _, item := range b.Items {
		props := strings.Fields(item.Properties)
		switch {
		case slices.Contains(props, "nav"):
			nav = a.ResolveHref(item.Href)
		case item.MediaType == "application/x-dtbncx+xml":
			ncx = a.ResolveHref(item.Href)
		case slices.Contains(props, "cover-image") || (coverID != "" && item.ID == coverID):
			cover = a.ResolveHref(item.Href)
		}
	}
	if nav == "" {
		nav = ncx
	}
	titles := navigation(a, nav)
	remaining := epub.MaxBookWords
	remainingRunes := 2500
	if preview {
		remaining = 500
	}
	for _, href := range spine {
		raw, err := a.Read(href)
		if err != nil {
			return nil, err
		}
		text, err := epub.ChapterText(raw)
		if err != nil {
			return nil, err
		}
		if text == "" {
			continue
		}
		title := titles[href]
		if title == "" {
			title = heading(raw)
		}
		if title == "" {
			title = fmt.Sprintf("Chapter %d", len(b.titles)+1)
		}
		b.titles = append(b.titles, title)
		offset := 0
		for line := range strings.SplitSeq(text, "\n") {
			if preview {
				if remaining <= 0 || remainingRunes <= 0 {
					break
				}
				runes := []rune(line)
				if len(runes) > remainingRunes {
					line = string(runes[:remainingRunes])
				}
			}
			words := len(strings.Fields(line))
			if words == 0 {
				continue
			}
			if words > remaining {
				if !preview {
					return nil, errors.New("EPUB exceeds word limit")
				}
				line = strings.Join(strings.SplitN(line, " ", remaining+1)[:remaining], " ")
				words = remaining
			}
			b.paragraphs = append(b.paragraphs, paragraph{len(b.paragraphs) + 1, line, len(b.titles), offset, href})
			offset += utf16Length(line) + 1
			remaining -= words
			if preview {
				remainingRunes -= len([]rune(line))
			}
			if preview && (remaining <= 0 || remainingRunes <= 0) {
				break
			}
		}
		if preview && (remaining <= 0 || remainingRunes <= 0) {
			break
		}
	}
	if len(b.paragraphs) == 0 {
		return nil, errors.New("EPUB has no readable chapters")
	}
	if cover != "" {
		b.cover, _ = a.Read(cover)
	}
	return &b, nil
}

func firstNonempty(values []string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func utf16Length(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func nodeText(n *html.Node) string {
	var s strings.Builder
	for child := range n.Descendants() {
		if child.Type == html.TextNode {
			s.WriteString(child.Data)
		}
	}
	return strings.Join(strings.Fields(s.String()), " ")
}

func heading(raw []byte) string {
	doc, _ := html.Parse(bytes.NewReader(raw))
	if doc == nil {
		return ""
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' {
			return nodeText(n)
		}
	}
	return ""
}

// A spine document may have several links to subsections. Use its first title.
func navigation(a *epub.Archive, file string) map[string]string {
	if file == "" {
		return nil
	}
	raw, err := a.ReadXML(file)
	if err != nil {
		return nil
	}
	titles := map[string]string{}
	doc, _ := html.Parse(bytes.NewReader(raw))
	if doc == nil {
		return nil
	}
	var label string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "navlabel":
			label = nodeText(n)
			continue
		case "a":
			label = nodeText(n)
		case "content":
		default:
			continue
		}
		for _, attr := range n.Attr {
			if attr.Key != "href" && attr.Key != "src" {
				continue
			}
			u, err := url.Parse(attr.Val)
			if err != nil || u.IsAbs() {
				continue
			}
			href := a.Resolve(path.Join(path.Dir(file), u.Path))
			if href != "" && titles[href] == "" {
				titles[href] = label
			}
		}
	}
	return titles
}
