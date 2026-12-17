package audiomap

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strings"
	"unicode/utf16"

	"github.com/chmouel/liseur-sync/internal/epub"
	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

type passage struct {
	Words  [][]int64 `json:"words"`
	Href   string    `json:"href"`
	Text   string    `json:"text"`
	Start  *int      `json:"start_offset"`
	End    int       `json:"end_offset"`
	Begin  *int64    `json:"start_ms"`
	Finish int64     `json:"end_ms"`
	Match  float64   `json:"match"`
}

// ReadTranscript verifies the sidecar against the current edition. Remote
// recordings have no accessible file digest, so the caller pins the link.
func ReadTranscript(ctx context.Context, r io.Reader, pub *epub.Publication, edition, recording string, duration float64, trackDurations ...float64) (Mapping, error) {
	var h struct {
		Format    string
		Version   int
		EPUB      string `json:"epub_sha256"`
		Audio     string `json:"audio_sha256"`
		Duration  int64  `json:"duration_ms"`
		Alignment struct{ Passages int }
		Chapters  []struct {
			Start int64 `json:"start_ms"`
		}
	}
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, 4<<20)
	if !lines.Scan() && lines.Err() != nil {
		return Mapping{}, lines.Err()
	}
	if json.Unmarshal(lines.Bytes(), &h) != nil || h.Format != "liseur-transcribe" || h.Version != 1 || h.Alignment.Passages < 1 {
		return Mapping{}, errors.New("expected a liseur-transcribe v1 file")
	}
	if edition == "" || h.EPUB != edition {
		return Mapping{}, errors.New("the transcript belongs to a different EPUB")
	}
	if _, err := hex.DecodeString(h.Audio); err != nil || len(h.Audio) != 64 || recording != "" && h.Audio != recording || h.Duration <= 0 || !finite(duration) || duration <= 0 {
		return Mapping{}, errors.New("the transcript does not match this recording")
	}
	// Encoder padding differs between the container and the decoded
	// timeline. Check each file independently before adopting the worker's
	// starts and final end, so small discrepancies cannot accumulate.
	if len(trackDurations) > 1 {
		if len(h.Chapters) != len(trackDurations) {
			return Mapping{}, errors.New("the transcript has a different number of tracks")
		}
		for i, d := range trackDurations {
			end := h.Duration
			if i+1 < len(h.Chapters) {
				end = h.Chapters[i+1].Start
			}
			start := h.Chapters[i].Start
			if !finite(d) || d <= 0 || (i == 0 && start != 0) || start < 0 || end <= start || end > h.Duration || math.Abs(float64(end-start)/1000-d) > 1 {
				return Mapping{}, errors.New("the transcript does not match the recording tracks")
			}
		}
		duration = float64(h.Duration) / 1000
	} else if math.Abs(float64(h.Duration)/1000-duration) > 1 {
		return Mapping{}, errors.New("the transcript does not match this recording")
	}
	m := Mapping{Normalization: 1, Duration: duration, Resources: readingOrderSpans(pub.Index(ctx, 100000).Positions), Transcribed: true}
	for _, ch := range h.Chapters {
		m.TrackStarts = append(m.TrackStarts, ch.Start)
	}
	resources := map[string]Resource{}
	for _, res := range m.Resources {
		path, err := url.PathUnescape(res.Href)
		if err != nil {
			return Mapping{}, err
		}
		resources[path] = res
	}
	var chapter string
	var text []uint16
	var cursor int64
	remaining := 32 << 20
	for lines.Scan() {
		var c struct {
			Start    *int64 `json:"start_ms"`
			End      int64  `json:"end_ms"`
			Passages []passage
		}
		if json.Unmarshal(lines.Bytes(), &c) != nil || c.Start == nil || *c.Start != cursor || c.End <= cursor || c.End > h.Duration+1000 {
			return Mapping{}, errors.New("invalid transcript chunk sequence")
		}
		cursor = c.End
		for _, p := range c.Passages {
			res, ok := resources[p.Href]
			if !ok || p.Href == "" || p.Begin == nil || *p.Begin < *c.Start || *p.Begin >= c.End || p.Finish <= *p.Begin || p.Finish > h.Duration+1000 || p.Match < 0.55 || p.Match > 1 || len(m.Segments) >= 100000 {
				return Mapping{}, errors.New("invalid transcript passage")
			}
			if chapter != p.Href {
				if chapter != "" && res.Start < resources[chapter].End {
					return Mapping{}, errors.New("transcript chapters out of order")
				}
				chapter = p.Href
				f, size, err := pub.OpenResource(chapter)
				if err != nil {
					return Mapping{}, err
				}
				if size > 8<<20 || size > int64(remaining) {
					f.Close()
					return Mapping{}, errors.New("transcript chapter too large")
				}
				remaining -= int(size)
				raw, err := io.ReadAll(io.LimitReader(f, size+1))
				f.Close()
				if err != nil || int64(len(raw)) != size {
					return Mapping{}, errors.New("cannot read transcript chapter")
				}
				normalized, err := alignmentText(string(raw))
				if err != nil {
					return Mapping{}, err
				}
				text = utf16.Encode([]rune(normalized))
			}
			boundary := func(i int64) bool {
				return i == int64(len(text)) || text[i] < 0xdc00 || text[i] > 0xdfff
			}
			if p.Start == nil || *p.Start < 0 || p.End <= *p.Start || p.End > len(text) || !boundary(int64(*p.Start)) || !boundary(int64(p.End)) || string(utf16.Decode(text[*p.Start:p.End])) != p.Text {
				return Mapping{}, fmt.Errorf("passage %d does not match the EPUB", len(m.Segments)+1)
			}
			pos := func(offset int) float64 { return res.Start + (res.End-res.Start)*float64(offset)/float64(len(text)) }
			seg := Segment{Href: res.Href, Quote: p.Text, AudioStart: float64(*p.Begin) / 1000, AudioEnd: min(duration, float64(p.Finish)/1000), BookStart: pos(*p.Start), BookEnd: pos(p.End)}
			seg.StartOffset, seg.EndOffset = *p.Start, p.End
			offset, at := int64(*p.Start), *p.Begin
			for _, word := range p.Words {
				if len(word) != 4 || word[0] < offset || word[1] <= word[0] || word[1] > int64(p.End) ||
					word[2] < at || word[3] <= word[2] || word[3] > p.Finish ||
					!boundary(word[0]) || !boundary(word[1]) {
					return Mapping{}, errors.New("invalid transcript word")
				}
				if word[3] <= int64(math.Round(seg.AudioEnd*1000)) {
					seg.Words = append(seg.Words, [4]int64(word))
				}
				offset, at = word[1], word[3]
			}
			if int64(math.Round(seg.AudioEnd*1000)) <= *p.Begin || seg.BookEnd <= seg.BookStart {
				return Mapping{}, errors.New("empty transcript interval")
			}
			if n := len(m.Segments); n > 0 {
				prev := m.Segments[n-1]
				if prev.AudioEnd > seg.AudioStart || prev.BookEnd > seg.BookStart {
					return Mapping{}, errors.New("overlapping transcript passages")
				}
			}
			m.Segments = append(m.Segments, seg)
		}
	}
	if lines.Err() != nil {
		return Mapping{}, lines.Err()
	}
	if len(m.Segments) != h.Alignment.Passages || cursor < h.Duration-1000 {
		return Mapping{}, errors.New("incomplete or oversized transcript")
	}
	return m, nil
}

// Match liseur-transcribe's NFC blocks before applying UTF-16 offsets.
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
			case "p", "li", "div", "h1", "h2", "h3", "h4", "h5", "h6", "br", "section", "article", "blockquote", "pre", "dt", "dd", "td", "th", "figcaption":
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
