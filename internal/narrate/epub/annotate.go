package epub

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

// Annotator inserts id'd spans into an XHTML chapter at canonical UTF-16
// offsets of ChapterText, editing the original bytes in place.
type Annotator struct {
	raw       []byte
	text      string
	u16       []int // UTF-16 start offset of each canonical rune
	runes     []canonRune
	elems     []element
	texts     []int // parent element of each text node
	flowOpens []int // ascending openStart of flow elements
	headEnd   int   // byte offset of </head>, or -1
	prefix    string
	ids       map[string]bool
	inserts   []insertion
	wrapped   [][2]int // committed byte ranges, for overlap checks
	counters  map[byte]int
	blockIDs  map[int]string
	xmlValid  bool
}

type canonRune struct {
	start, end         int // raw byte range, -1 for inserted separators
	startNode, endNode int // text node of the first and last source rune
}

type element struct {
	name                 string
	parent               int
	depth                int
	openStart, openEnd   int
	closeStart, closeEnd int // -1 when never explicitly closed
	block                bool
	flow                 bool // not phrasing content: a span must not contain it
	foreign              bool // svg or math (or descended from them): no markup inside
	hasID                bool
	id                   string
	selfClosing          bool
}

type insertion struct {
	at    int
	order int // closes before anchors before opens at equal offsets
	text  string
}

// Text returns the canonical chapter text the annotator maps.
func (a *Annotator) Text() string { return a.text }

// NewAnnotator maps raw XHTML back to its canonical text. It fails when
// the reconstruction differs from ChapterText, so callers never guess.
func NewAnnotator(raw []byte) (*Annotator, error) {
	want, err := ChapterText(raw)
	if err != nil {
		return nil, err
	}
	a := &Annotator{
		raw:      raw,
		headEnd:  -1,
		ids:      map[string]bool{},
		counters: map[byte]int{},
		blockIDs: map[int]string{},
		xmlValid: wellFormed(raw),
	}
	if err := a.scan(); err != nil {
		return nil, err
	}
	if a.text != want {
		return nil, errors.New("chapter markup cannot be mapped to its text")
	}
	a.prefix = "lt-"
	for n := 1; a.prefixUsed(); n++ {
		a.prefix = fmt.Sprintf("lt%d-", n)
	}
	return a, nil
}

func (a *Annotator) prefixUsed() bool {
	for id := range a.ids {
		if strings.HasPrefix(id, a.prefix) {
			return true
		}
	}
	return false
}

type drune struct {
	r          rune
	start, end int
	node       int
}

func (a *Annotator) scan() error {
	z := html.NewTokenizer(bytes.NewReader(a.raw))
	var stack []int // open element indices
	skipDepth := 0  // number of open skipped elements
	var buf []drune
	var blocks [][]canonRune
	var blockText []string

	flush := func() {
		if skipDepth > 0 {
			return
		}
		text, runes := canonicalBlock(buf)
		buf = buf[:0]
		if text != "" {
			blocks = append(blocks, runes)
			blockText = append(blockText, text)
		}
	}
	pos := 0
	skipped := make([]bool, 0, 64)
	pop := func() {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		wasSkipped := skipped[len(skipped)-1]
		skipped = skipped[:len(skipped)-1]
		if wasSkipped {
			skipDepth--
		} else if a.elems[i].block {
			flush()
		}
	}
	for {
		tt := z.Next()
		rawTok := z.Raw()
		start, end := pos, pos+len(rawTok)
		pos = end
		switch tt {
		case html.ErrorToken:
			if !errors.Is(z.Err(), io.EOF) {
				return z.Err()
			}
			if pos != len(a.raw) {
				return errors.New("tokenizer did not consume the whole chapter")
			}
			for len(stack) > 0 {
				pop()
			}
			flush()
			a.text = strings.Join(blockText, "\n")
			off := 0
			for bi, runes := range blocks {
				if bi > 0 {
					a.runes = append(a.runes, canonRune{start: -1, end: -1, startNode: -1, endNode: -1})
				}
				a.runes = append(a.runes, runes...)
			}
			for _, r := range a.text {
				a.u16 = append(a.u16, off)
				off += utf16.RuneLen(r)
			}
			a.u16 = append(a.u16, off)
			if len(a.u16)-1 != len(a.runes) {
				return errors.New("canonical text mapping mismatch")
			}
			return nil
		case html.TextToken:
			if skipDepth > 0 {
				continue
			}
			parent := -1
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			node := len(a.texts)
			a.texts = append(a.texts, parent)
			dec := decodeText(rawTok, start, node)
			if string(runesOf(dec)) != string(z.Text()) {
				return errors.New("unsupported character reference in chapter text")
			}
			buf = append(buf, dec...)
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			tag := string(name)
			el := element{name: tag, openStart: start, openEnd: end, closeStart: -1, closeEnd: -1, parent: -1}
			if len(stack) > 0 {
				el.parent = stack[len(stack)-1]
				el.depth = a.elems[el.parent].depth + 1
			}
			skip := skipDepth > 0
			switch tag {
			case "script", "style", "head", "template":
				skip = true
			}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				key, val := string(k), string(v)
				if key == "id" {
					el.id, el.hasID = val, true
					a.ids[val] = true
				}
				if key == "hidden" || (key == "aria-hidden" && val == "true") {
					skip = true
				}
				if key == "epub:type" {
					for _, f := range strings.Fields(val) {
						if f == "noteref" || f == "footnote" || f == "endnote" {
							skip = true
						}
					}
				}
			}
			el.block = isBlock(tag)
			el.flow = el.block || isFlow(tag) || tag == "svg" || tag == "math"
			el.foreign = tag == "svg" || tag == "math" || (el.parent >= 0 && a.elems[el.parent].foreign)
			idx := len(a.elems)
			if el.flow {
				a.flowOpens = append(a.flowOpens, start)
			}
			a.elems = append(a.elems, el)
			if !skip && el.block {
				flush()
			}
			stack = append(stack, idx)
			skipped = append(skipped, skip)
			if skip {
				skipDepth++
			}
			if tt == html.SelfClosingTagToken || isVoid(tag) {
				a.elems[idx].selfClosing = true
				pop()
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if tag == "head" && a.headEnd < 0 {
				a.headEnd = start
			}
			found := -1
			for i := len(stack) - 1; i >= 0; i-- {
				if a.elems[stack[i]].name == tag {
					found = i
					break
				}
			}
			if found < 0 {
				continue
			}
			for len(stack) > found+1 {
				pop()
			}
			a.elems[stack[found]].closeStart = start
			a.elems[stack[found]].closeEnd = end
			pop()
		}
	}
}

func isBlock(tag string) bool {
	switch tag {
	case "p", "li", "div", "h1", "h2", "h3", "h4", "h5", "h6", "br",
		"section", "article", "blockquote", "pre", "dt", "dd", "td", "th", "figcaption":
		return true
	}
	return false
}

// isFlow lists common elements outside phrasing content besides isBlock.
func isFlow(tag string) bool {
	switch tag {
	case "address", "aside", "caption", "colgroup", "details", "dialog", "dl", "fieldset",
		"figure", "footer", "form", "header", "hgroup", "hr", "main", "menu", "nav", "ol",
		"summary", "table", "tbody", "tfoot", "thead", "tr", "ul", "body", "html":
		return true
	}
	return false
}

func isVoid(tag string) bool {
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr":
		return true
	}
	return false
}

func runesOf(d []drune) []rune {
	out := make([]rune, len(d))
	for i, r := range d {
		out[i] = r.r
	}
	return out
}

// decodeText decodes a raw text token, keeping each rune's raw byte range.
func decodeText(raw []byte, base, node int) []drune {
	var out []drune
	for i := 0; i < len(raw); {
		switch raw[i] {
		case '&':
			j := i + 1
			for j < len(raw) && j-i < 40 && (isAlnum(raw[j]) || raw[j] == '#') {
				j++
			}
			if j < len(raw) && raw[j] == ';' {
				ent := string(raw[i : j+1])
				if dec := html.UnescapeString(ent); dec != ent {
					for _, r := range dec {
						out = append(out, drune{r: r, start: base + i, end: base + j + 1, node: node})
					}
					i = j + 1
					continue
				}
			}
			out = append(out, drune{r: '&', start: base + i, end: base + i + 1, node: node})
			i++
		case '\r':
			n := 1
			if i+1 < len(raw) && raw[i+1] == '\n' {
				n = 2
			}
			out = append(out, drune{r: '\n', start: base + i, end: base + i + n, node: node})
			i += n
		case 0:
			out = append(out, drune{r: '\ufffd', start: base + i, end: base + i + 1, node: node})
			i++
		default:
			r, n := utf8.DecodeRune(raw[i:])
			out = append(out, drune{r: r, start: base + i, end: base + i + n, node: node})
			i += n
		}
	}
	return out
}

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// canonicalBlock mirrors ChapterText's flush: NFC, then whitespace collapse.
func canonicalBlock(buf []drune) (string, []canonRune) {
	if len(buf) == 0 {
		return "", nil
	}
	var sb strings.Builder
	byteRune := make([]int, 0, len(buf)*2) // byte offset -> rune index in buf
	for i, d := range buf {
		n, _ := sb.WriteRune(d.r)
		for range n {
			byteRune = append(byteRune, i)
		}
	}
	s := sb.String()
	type nr struct {
		r rune
		c canonRune
	}
	var normed []nr
	var it norm.Iter
	it.InitString(norm.NFC, s)
	for !it.Done() {
		from := it.Pos()
		seg := it.Next()
		to := it.Pos()
		first, last := buf[byteRune[from]], buf[byteRune[to-1]]
		if string(seg) == s[from:to] {
			for k := from; k < to; {
				d := buf[byteRune[k]]
				normed = append(normed, nr{d.r, canonRune{d.start, d.end, d.node, d.node}})
				k += utf8.RuneLen(d.r)
			}
			continue
		}
		c := canonRune{first.start, last.end, first.node, last.node}
		for _, r := range string(seg) {
			normed = append(normed, nr{r, c})
		}
	}
	var text strings.Builder
	var runes []canonRune
	inField := false
	for _, n := range normed {
		if unicode.IsSpace(n.r) {
			inField = false
			continue
		}
		if !inField && len(runes) > 0 {
			text.WriteByte(' ')
			runes = append(runes, canonRune{start: -1, end: -1, startNode: -1, endNode: -1})
		}
		inField = true
		text.WriteRune(n.r)
		runes = append(runes, n.c)
	}
	return text.String(), runes
}

// runeAt returns the canonical rune index starting at a UTF-16 offset.
func (a *Annotator) runeAt(off int) (int, bool) {
	i := sort.SearchInts(a.u16, off)
	return i, i < len(a.u16) && a.u16[i] == off
}

// byteRange resolves a canonical UTF-16 span to a balanced raw byte range.
func (a *Annotator) byteRange(start, end int) (int, int, bool) {
	i, ok1 := a.runeAt(start)
	j, ok2 := a.runeAt(end)
	if !ok1 || !ok2 || i >= j || j > len(a.runes) {
		return 0, 0, false
	}
	first, last := a.runes[i], a.runes[j-1]
	if first.start < 0 || last.end < 0 {
		return 0, 0, false
	}
	s, e := first.start, last.end
	ps, pe := a.texts[first.startNode], a.texts[last.endNode]
	if ps < 0 || pe < 0 || a.elems[ps].foreign || a.elems[pe].foreign {
		return 0, 0, false
	}
	if first.startNode == last.endNode {
		return s, e, true
	}
	for ps != pe {
		ds, de := a.depth(ps), a.depth(pe)
		if ds >= de {
			el := a.elems[ps]
			if el.flow || el.openEnd != s || el.closeStart < 0 {
				return 0, 0, false
			}
			s, ps = el.openStart, el.parent
		}
		if de >= ds {
			el := a.elems[pe]
			if el.flow || el.closeStart != e {
				return 0, 0, false
			}
			e, pe = el.closeEnd, el.parent
		}
	}
	// A span must not contain sectioning or block content.
	if k := sort.SearchInts(a.flowOpens, s); k < len(a.flowOpens) && a.flowOpens[k] < e {
		return 0, 0, false
	}
	return s, e, true
}

func (a *Annotator) depth(el int) int {
	if el < 0 {
		return -1
	}
	return a.elems[el].depth
}

func (a *Annotator) overlaps(s, e int) bool {
	for _, w := range a.wrapped {
		if s < w[1] && w[0] < e {
			return true
		}
	}
	return false
}

// CanWrap reports whether the canonical span can be wrapped in one span.
func (a *Annotator) CanWrap(start, end int) bool {
	s, e, ok := a.byteRange(start, end)
	return ok && !a.overlaps(s, e)
}

// Wrap surrounds a canonical span with <span id> and returns the id.
// kind is a single letter used in the generated id.
func (a *Annotator) Wrap(start, end int, kind byte) (string, bool) {
	s, e, ok := a.byteRange(start, end)
	if !ok || a.overlaps(s, e) {
		return "", false
	}
	id := a.newID(kind)
	a.wrapped = append(a.wrapped, [2]int{s, e})
	a.inserts = append(a.inserts,
		insertion{at: s, order: 2, text: `<span id="` + id + `">`},
		insertion{at: e, order: 0, text: `</span>`})
	return id, true
}

// Anchor inserts an empty span at a canonical offset (a word boundary or
// the chapter start) and returns its id. It is placed outside any inline
// element or wrapped span that starts or ends at that position.
func (a *Annotator) Anchor(off int) (string, bool) {
	i, ok := a.runeAt(off)
	if !ok || len(a.runes) == 0 {
		return "", false
	}
	var at int
	if i == 0 {
		// A leading text node outside any element (e.g. a UTF-8 BOM before
		// the XML declaration) cannot carry markup; advance to the first
		// canonical rune inside an element.
		for i < len(a.runes) {
			sn := a.runes[i].startNode
			if sn >= 0 {
				if p := a.texts[sn]; p >= 0 && !a.elems[p].foreign {
					break
				}
			}
			i++
		}
		if i == len(a.runes) {
			return "", false
		}
		at = a.runes[i].start
		for el := a.texts[a.runes[i].startNode]; el >= 0 && !a.elems[el].flow && a.elems[el].openEnd == at; el = a.elems[el].parent {
			at = a.elems[el].openStart
		}
		for _, w := range a.wrapped {
			if at > w[0] && at < w[1] {
				at = w[0]
			}
		}
	} else {
		prev := a.runes[i-1]
		if prev.end < 0 {
			return "", false
		}
		if pe := a.texts[prev.endNode]; pe < 0 || a.elems[pe].foreign {
			return "", false
		}
		at = prev.end
		for el := a.texts[prev.endNode]; el >= 0 && !a.elems[el].flow && a.elems[el].closeStart == at; el = a.elems[el].parent {
			at = a.elems[el].closeEnd
		}
		for _, w := range a.wrapped {
			if at > w[0] && at < w[1] {
				at = w[1]
			}
		}
	}
	id := a.newID('g')
	a.inserts = append(a.inserts, insertion{at: at, order: 1, text: `<span id="` + id + `"></span>`})
	return id, true
}

// Block returns the id of the block element holding a canonical offset,
// adding one when it has none.
func (a *Annotator) Block(off int) (string, bool) {
	i, ok := a.runeAt(off)
	if !ok || i >= len(a.runes) || a.runes[i].start < 0 {
		return "", false
	}
	el := a.texts[a.runes[i].startNode]
	if el < 0 || a.elems[el].foreign {
		return "", false
	}
	for el >= 0 && !a.elems[el].block {
		el = a.elems[el].parent
	}
	if el < 0 {
		return "", false
	}
	if a.elems[el].hasID {
		return a.elems[el].id, a.elems[el].id != ""
	}
	if id, ok := a.blockIDs[el]; ok {
		return id, true
	}
	e := a.elems[el]
	at := e.openEnd - 1
	if e.selfClosing || a.raw[at-1] == '/' {
		return "", false
	}
	id := a.newID('b')
	a.blockIDs[el] = id
	a.inserts = append(a.inserts, insertion{at: at, order: 1, text: ` id="` + id + `"`})
	return id, true
}

// AddStylesheet links a stylesheet from the document head.
func (a *Annotator) AddStylesheet(href string) bool {
	if a.headEnd < 0 {
		return false
	}
	a.inserts = append(a.inserts, insertion{at: a.headEnd, order: 1,
		text: `<link rel="stylesheet" type="text/css" href="` + html.EscapeString(href) + `"/>`})
	return true
}

func (a *Annotator) newID(kind byte) string {
	a.counters[kind]++
	return fmt.Sprintf("%s%c%d", a.prefix, kind, a.counters[kind])
}

// Bytes applies the insertions and verifies the visible text is unchanged.
func (a *Annotator) Bytes() ([]byte, error) {
	ins := slices.Clone(a.inserts)
	sort.SliceStable(ins, func(i, j int) bool {
		if ins[i].at != ins[j].at {
			return ins[i].at < ins[j].at
		}
		return ins[i].order < ins[j].order
	})
	var out bytes.Buffer
	out.Grow(len(a.raw) + len(ins)*24)
	prev := 0
	for _, in := range ins {
		out.Write(a.raw[prev:in.at])
		out.WriteString(in.text)
		prev = in.at
	}
	out.Write(a.raw[prev:])
	res := out.Bytes()
	got, err := ChapterText(res)
	if err != nil {
		return nil, err
	}
	if got != a.text {
		return nil, errors.New("annotated chapter text changed")
	}
	if a.xmlValid && !wellFormed(res) {
		return nil, errors.New("annotated chapter is not well-formed")
	}
	return res, nil
}

func wellFormed(raw []byte) bool {
	d := xml.NewDecoder(bytes.NewReader(raw))
	d.Entity = xml.HTMLEntity
	depth, roots := 0, 0
	seenElement := false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return depth == 0 && roots == 1
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
			seenElement = true
		case xml.EndElement:
			depth--
		case xml.ProcInst:
			if t.Target == "xml" && seenElement {
				return false
			}
		}
	}
}
