package epub

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func u16(s string) int { return len(utf16.Encode([]rune(s))) }

// wordSpans returns the canonical UTF-16 spans of each space-separated word.
func wordSpans(text string) [][2]int {
	var out [][2]int
	off := 0
	for line := range strings.SplitSeq(text, "\n") {
		for w := range strings.SplitSeq(line, " ") {
			n := u16(w)
			if n > 0 {
				out = append(out, [2]int{off, off + n})
			}
			off += n + 1
		}
	}
	return out
}

func annotateAll(t *testing.T, raw string) (string, []string, *Annotator) {
	t.Helper()
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatalf("NewAnnotator: %v", err)
	}
	var ids []string
	for _, sp := range wordSpans(a.Text()) {
		id, ok := a.Wrap(sp[0], sp[1], 'w')
		if !ok {
			ids = append(ids, "")
			continue
		}
		ids = append(ids, id)
	}
	out, err := a.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	return string(out), ids, a
}

func TestAnnotateWrapsEveryWordExactly(t *testing.T) {
	raw := `<?xml version="1.0" encoding="utf-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><title>T</title></head><body>
<p class="x">« Non, non ! » dit-il. Non, non&#160;!</p>
<p>Caf&eacute; <em>très</em> l&#x2019;été 😀 aujourd’hui.<span epub:type="noteref"><a href="#n1">1</a></span></p>
<aside epub:type="footnote" id="n1"><p>Note</p></aside>
<p dir="rtl">مرحبا بالعالم</p>
<p>漢字かな。次の文</p>
</body></html>`
	out, ids, a := annotateAll(t, raw)
	want := "« Non, non ! » dit-il. Non, non !\nCafé très l’été 😀 aujourd’hui.\nمرحبا بالعالم\n漢字かな。次の文"
	if a.Text() != want {
		t.Fatalf("text %q", a.Text())
	}
	for i, id := range ids {
		if id == "" {
			t.Fatalf("word %d not wrapped", i)
		}
	}
	for _, frag := range []string{
		`<span id="lt-w2">Non,</span> <span id="lt-w3">non</span>`,
		`<span id="lt-w8">non</span>&#160;<span id="lt-w9">!</span>`,
		`<span id="lt-w10">Caf&eacute;</span>`,
		`<em><span id="lt-w11">très</span></em>`,
		`<span id="lt-w13">😀</span>`,
		`<a href="#n1">1</a></span>`,
	} {
		if !strings.Contains(out, frag) {
			t.Errorf("missing %q in\n%s", frag, out)
		}
	}
	// Repeated identical words get distinct fragments at their own positions.
	if strings.Index(out, `id="lt-w2"`) > strings.Index(out, `id="lt-w7"`) {
		t.Fatal("repeated words out of order")
	}
}

func TestAnnotateWidensAcrossInlineMarkup(t *testing.T) {
	raw := `<html><head></head><body><p><span class="dropcap">L</span>orem <b>ip</b>sum <i>do</i>l<i>or</i> s<b>it</b> amet</p></body></html>`
	out, ids, _ := annotateAll(t, raw)
	if !strings.Contains(out, `<span id="lt-w1"><span class="dropcap">L</span>orem</span>`) {
		t.Fatalf("drop cap not widened:\n%s", out)
	}
	if !strings.Contains(out, `<span id="lt-w2"><b>ip</b>sum</span>`) {
		t.Fatalf("leading inline not widened:\n%s", out)
	}
	if !strings.Contains(out, `<span id="lt-w3"><i>do</i>l<i>or</i></span>`) {
		t.Fatalf("split word not wrapped:\n%s", out)
	}
	if !strings.Contains(out, `<span id="lt-w4">s<b>it</b></span>`) {
		t.Fatalf("trailing inline not widened:\n%s", out)
	}
	if len(ids) != 5 {
		t.Fatalf("ids %v", ids)
	}
}

func TestAnnotateRefusesUnbalancedWords(t *testing.T) {
	// "barbaz" starts inside <i> after other text: no balanced wrap exists.
	raw := `<html><body><p><i>foo bar</i>baz end</p></body></html>`
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	spans := wordSpans(a.Text())
	if a.CanWrap(spans[1][0], spans[1][1]) {
		t.Fatal("expected unbalanced word to be refused")
	}
	id, ok := a.Block(spans[1][0])
	if !ok || id != "lt-b1" {
		t.Fatalf("block id %q %v", id, ok)
	}
	out, err := a.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `<p id="lt-b1">`) {
		t.Fatalf("block id not added: %s", out)
	}
}

func TestAnnotateDecomposedUnicode(t *testing.T) {
	// "e" + combining acute is NFC-composed in the canonical text.
	raw := "<html><body><p>Cafe\u0301 noir</p></body></html>"
	out, ids, a := annotateAll(t, raw)
	if a.Text() != "Café noir" || ids[0] == "" {
		t.Fatalf("text %q ids %v", a.Text(), ids)
	}
	if !strings.Contains(out, "<span id=\"lt-w1\">Cafe\u0301</span>") {
		t.Fatalf("got %s", out)
	}
}

func TestAnnotateAnchorsPrefixAndStylesheet(t *testing.T) {
	raw := `<html><head><title>x</title></head><body><p id="lt-w1">Un deux.</p><p>Trois.</p></body></html>`
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	spans := wordSpans(a.Text())
	w, _ := a.Wrap(spans[0][0], spans[0][1], 'w')
	if w != "lt1-w1" {
		t.Fatalf("prefix collision not avoided: %q", w)
	}
	g0, _ := a.Anchor(0)
	g1, _ := a.Anchor(spans[1][1])
	b, _ := a.Block(spans[0][0])
	if b != "lt-w1" {
		t.Fatalf("existing block id not reused: %q", b)
	}
	a.AddStylesheet("../o v.css")
	out, err := a.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, frag := range []string{
		`<span id="` + g0 + `"></span><span id="lt1-w1">Un</span>`,
		`deux.<span id="` + g1 + `"></span></p>`,
		`href="../o v.css"/></head>`,
	} {
		if !strings.Contains(s, frag) {
			t.Errorf("missing %q in %s", frag, s)
		}
	}
}

func TestAnnotateBOMChapterAnchorsInsideBody(t *testing.T) {
	// The BOM is outside every element; anchors must not be placed before it.
	raw := "\xef\xbb\xbf<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<html xmlns=\"http://www.w3.org/1999/xhtml\"><head></head><body><p>Hello world.</p></body></html>"
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if a.Text() != "\ufeff\nHello world." {
		t.Fatalf("text %q", a.Text())
	}
	id, ok := a.Anchor(0)
	if !ok {
		t.Fatal("anchor at 0 refused")
	}
	out, err := a.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.HasPrefix(s, "\xef\xbb\xbf<?xml") {
		t.Fatalf("markup inserted before the XML declaration:\n%s", s)
	}
	if !strings.Contains(s, `<p><span id="`+id+`"></span>Hello`) {
		t.Fatalf("anchor not placed inside <body>:\n%s", s)
	}
}

func TestAnnotateForeignContentRejected(t *testing.T) {
	raw := `<html><body><p>alpha <svg viewBox="0 0 10 10"><text>beta</text></svg> gamma</p></body></html>`
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if a.Text() != "alpha beta gamma" {
		t.Fatalf("text %q", a.Text())
	}
	spans := wordSpans(a.Text())
	beta := spans[1]
	if _, ok := a.Wrap(beta[0], beta[1], 'w'); ok {
		t.Fatal("wrap inside svg accepted")
	}
	if a.CanWrap(spans[0][0], spans[2][1]) {
		t.Fatal("span widened across svg accepted")
	}
	if _, ok := a.Anchor(beta[1]); ok {
		t.Fatal("anchor inside svg accepted")
	}
	if _, ok := a.Block(beta[0]); ok {
		t.Fatal("block inside svg accepted")
	}
	gamma := spans[2]
	if _, ok := a.Wrap(gamma[0], gamma[1], 'w'); !ok {
		t.Fatal("wrap outside svg refused")
	}
}

func TestAnnotateRejectsUnmappableMarkup(t *testing.T) {
	// A legacy entity without semicolon decodes differently from the raw scan.
	if _, err := NewAnnotator([]byte(`<html><body><p>a &amp b</p></body></html>`)); err == nil {
		t.Fatal("expected mapping error")
	}
}

func TestAnnotateAnchorsOutsideWidenedWords(t *testing.T) {
	raw := `<html><body><p><span class="d">L</span>orem s<b>it</b></p></body></html>`
	for _, wrapFirst := range []bool{true, false} {
		a, err := NewAnnotator([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		spans := wordSpans(a.Text())
		wrap := func() {
			for _, sp := range spans {
				if _, ok := a.Wrap(sp[0], sp[1], 'w'); !ok {
					t.Fatal("wrap failed")
				}
			}
		}
		if wrapFirst {
			wrap()
		}
		a.Anchor(0)
		a.Anchor(spans[1][1])
		if !wrapFirst {
			wrap()
		}
		out, err := a.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		want := `<p><span id="lt-g1"></span><span id="lt-w1"><span class="d">L</span>orem</span> <span id="lt-w2">s<b>it</b></span><span id="lt-g2"></span></p>`
		if !strings.Contains(string(out), want) {
			t.Fatalf("wrapFirst=%v got %s", wrapFirst, out)
		}
	}
}

func TestAnnotateRefusesOverlapAndBlockContent(t *testing.T) {
	raw := `<html><body><div>foo<p>bar</p>baz</div><p>un deux</p></body></html>`
	a, err := NewAnnotator([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if a.Text() != "foo\nbar\nbaz\nun deux" {
		t.Fatalf("text %q", a.Text())
	}
	// "foo" .. "baz" spans a nested <p>: wrapping it would put a block in a span.
	if a.CanWrap(0, u16("foo\nbar\nbaz")) {
		t.Fatal("expected block content to be refused")
	}
	un := u16("foo\nbar\nbaz\n")
	if _, ok := a.Wrap(un, un+2, 'w'); !ok {
		t.Fatal("wrap failed")
	}
	if a.CanWrap(un, un+len("un deux")) {
		t.Fatal("expected overlapping wrap to be refused")
	}
}

func TestAnnotateEmptyIDAndSkippedContent(t *testing.T) {
	raw := "<html><body><p id=\"\">Un\r\n<span hidden=\"\">caché</span>deux <i aria-hidden=\"true\">x</i>trois</p></body></html>"
	out, ids, a := annotateAll(t, raw)
	if a.Text() != "Un deux trois" {
		t.Fatalf("text %q", a.Text())
	}
	if !strings.Contains(out, "<span id=\"lt-w1\">Un</span>\r\n<span hidden=\"\">caché</span><span id=\"lt-w2\">deux</span>") || ids[2] == "" {
		t.Fatalf("got %s", out)
	}
	a2, _ := NewAnnotator([]byte(raw))
	if _, ok := a2.Block(0); ok {
		t.Fatal("empty id attribute must not get a second id")
	}
}
