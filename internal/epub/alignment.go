package epub

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

type Sentence struct {
	Href   string `json:"href"`
	Start  int    `json:"start_offset"`
	End    int    `json:"end_offset"`
	Text   string `json:"text"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type SentenceManifest struct {
	Sentences []Sentence
	Digest    string
}

var errAlignmentSize = errors.New("unsupported book size for alignment")

func (p *Publication) Sentences(ctx context.Context) (SentenceManifest, error) {
	var m SentenceManifest
	if len(p.Manifest.ReadingOrder) > 4096 {
		return m, errAlignmentSize
	}
	remaining := 16 << 20
	for _, link := range p.Manifest.ReadingOrder {
		href, err := publicationPath(link.Href.String())
		if err != nil {
			return m, err
		}
		if link.Size > 8<<20 {
			return m, errAlignmentSize
		}
		data, err := p.Resource(ctx, href)
		if err != nil {
			return m, err
		}
		text, err := alignmentText(string(data))
		if err != nil {
			return m, err
		}
		remaining -= len(text)
		if remaining < 0 {
			return m, errAlignmentSize
		}
		if err = m.appendResource(href, text); err != nil {
			return m, err
		}
	}
	if len(m.Sentences) == 0 {
		return m, errors.New("empty publication")
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	for _, s := range m.Sentences {
		if err := enc.Encode(s); err != nil {
			return m, err
		}
	}
	m.Digest = fmt.Sprintf("%x", h.Sum(nil))
	return m, nil
}

func alignmentText(raw string) (string, error) {
	doc, e := html.Parse(strings.NewReader(raw))
	if e != nil {
		return "", e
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
				if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" {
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
			switch n.Data {
			case "p", "li", "div", "h1", "h2", "h3", "h4", "h5", "h6", "br":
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

func units(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func (m *SentenceManifest) appendResource(href, text string) error {
	pos, offset := 0, 0
	for block := range strings.SplitSeq(text, "\n") {
		state := -1
		for block != "" {
			var sentence string
			sentence, block, state = uniseg.FirstSentenceInString(block, state)
			for sentence != "" {
				n := min(len(sentence), 4096)
				if n < len(sentence) {
					for !utf8.RuneStart(sentence[n]) {
						n--
					}
					if space := strings.LastIndexByte(sentence[:n], ' '); space > 0 {
						n = space + 1
					}
				}
				raw := sentence[:n]
				sentence = sentence[n:]
				quote := strings.TrimSpace(raw)
				if quote != "" {
					if len(m.Sentences) >= 250000 {
						return errAlignmentSize
					}
					left := pos + strings.Index(raw, quote)
					right := left + len(quote)
					before := text[max(0, left-192):left]
					after := text[right:min(len(text), right+192)]
					b, a := []rune(before), []rune(after)
					start := offset + left - pos
					m.Sentences = append(m.Sentences, Sentence{href, start, start + units(quote), quote, string(b[max(0, len(b)-48):]), string(a[:min(48, len(a))])})
				}
				pos += n
				offset += units(raw)
			}
		}
		pos++
		offset++
	}
	return nil
}
