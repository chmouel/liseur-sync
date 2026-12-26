package mediaoverlay

import (
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

func chapter(t *testing.T, href, body string) Chapter {
	t.Helper()
	raw := []byte(`<html><head><title>t</title></head><body>` + body + `</body></html>`)
	ann, err := epub.NewAnnotator(raw)
	if err != nil {
		t.Fatal(err)
	}
	return Chapter{Href: href, Text: ann.Text(), Ann: ann}
}

func passage(href string, start, end int, words ...[4]int64) alignment.AlignedPassage {
	return alignment.AlignedPassage{Href: href, StartOffset: start, EndOffset: end,
		StartMS: words[0][2], EndMS: words[len(words)-1][3], Words: words}
}

func TestScheduleWordsGapsAndJoins(t *testing.T) {
	// "Un deux trois. Quatre."
	ch := chapter(t, "c1.xhtml", `<p>Un deux trois. Quatre.</p>`)
	ch2 := chapter(t, "c2.xhtml", `<p>Fin.</p>`)
	passages := []alignment.AlignedPassage{
		passage("c1.xhtml", 0, 14,
			[4]int64{0, 2, 1000, 1300},   // intro music before
			[4]int64{3, 7, 1400, 1700},   // 100 ms joins
			[4]int64{8, 14, 2200, 2600}), // 500 ms gap
		passage("c1.xhtml", 15, 22, [4]int64{15, 22, 2700, 3000}),
		passage("c2.xhtml", 0, 4, [4]int64{0, 4, 4000, 4500}),
	}
	pars, rep, err := Schedule([]Chapter{ch, ch2}, passages, 6000)
	if err != nil {
		t.Fatal(err)
	}
	want := []Par{
		{"c1.xhtml", "lt-g1", 0, 1000},
		{"c1.xhtml", "lt-w1", 1000, 1400},
		{"c1.xhtml", "lt-w2", 1400, 1700},
		{"c1.xhtml", "lt-g2", 1700, 2200},
		{"c1.xhtml", "lt-w3", 2200, 2700},
		{"c1.xhtml", "lt-w4", 2700, 3000},
		{"c2.xhtml", "lt-g1", 3000, 4000},
		{"c2.xhtml", "lt-w1", 4000, 4500},
		{"c2.xhtml", "lt-g2", 4500, 6000},
	}
	if len(pars) != len(want) {
		t.Fatalf("pars %+v", pars)
	}
	for i := range want {
		if pars[i] != want[i] {
			t.Errorf("par %d = %+v, want %+v", i, pars[i], want[i])
		}
	}
	if rep.WordPars != 5 || rep.Words != 5 || rep.PassageFallbacks != 0 || rep.UnalignedMS != 1000+500+1000+1500 {
		t.Fatalf("report %+v", rep)
	}
	out, err := ch.Ann.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `<p><span id="lt-g1"></span><span id="lt-w1">Un</span> <span id="lt-w2">deux</span><span id="lt-g2"></span> `) {
		t.Fatalf("markup %s", out)
	}
}

func TestScheduleUnalignedWordBlocksJoin(t *testing.T) {
	ch := chapter(t, "c.xhtml", `<p>Un deux trois.</p>`)
	// "deux" was not aligned: the 100 ms gap must not stretch "Un" over it.
	passages := []alignment.AlignedPassage{passage("c.xhtml", 0, 14,
		[4]int64{0, 2, 0, 300}, [4]int64{8, 14, 400, 800})}
	pars, _, err := Schedule([]Chapter{ch}, passages, 800)
	if err != nil {
		t.Fatal(err)
	}
	if len(pars) != 3 || pars[0].EndMS != 300 || pars[1].Fragment != "lt-g1" {
		t.Fatalf("pars %+v", pars)
	}
}

func TestSchedulePassageFallback(t *testing.T) {
	// "barbaz" cannot be wrapped alone, so the passage is narrated whole.
	ch := chapter(t, "c.xhtml", `<p><i>foo bar</i>baz.</p><p>Next.</p>`)
	unmapped := Chapter{Href: "u.xhtml", Text: "Autre."}
	passages := []alignment.AlignedPassage{
		passage("c.xhtml", 0, 11, [4]int64{0, 3, 0, 400}, [4]int64{4, 11, 500, 900}),
		passage("c.xhtml", 12, 17, [4]int64{12, 17, 900, 1200}),
		passage("u.xhtml", 0, 6, [4]int64{0, 6, 1200, 1500}),
	}
	pars, rep, err := Schedule([]Chapter{ch, unmapped}, passages, 1500)
	if err != nil {
		t.Fatal(err)
	}
	want := []Par{
		{"c.xhtml", "lt-p1", 0, 900},
		{"c.xhtml", "lt-w1", 900, 1200},
		{"u.xhtml", "", 1200, 1500},
	}
	if len(pars) != len(want) {
		t.Fatalf("pars %+v", pars)
	}
	for i := range want {
		if pars[i] != want[i] {
			t.Errorf("par %d = %+v, want %+v", i, pars[i], want[i])
		}
	}
	if rep.PassageFallbacks != 2 || rep.WordPars != 1 {
		t.Fatalf("report %+v", rep)
	}
}

func TestScheduleDropsOutOfOrderPassage(t *testing.T) {
	ch := chapter(t, "c.xhtml", `<p>Un. Deux. Trois.</p>`)
	passages := []alignment.AlignedPassage{
		passage("c.xhtml", 0, 3, [4]int64{0, 3, 0, 500}),
		passage("c.xhtml", 4, 9, [4]int64{4, 9, 2000, 2500}),
		passage("c.xhtml", 10, 16, [4]int64{10, 16, 1000, 1500}),
	}
	pars, rep, err := Schedule([]Chapter{ch}, passages, 3000)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DroppedPassages != 1 {
		t.Fatalf("report %+v", rep)
	}
	var total int64
	for _, p := range pars {
		total += p.EndMS - p.BeginMS
	}
	if total != 3000 {
		t.Fatalf("coverage %d", total)
	}
}

func TestScheduleBlockFallbackAndRejectedTimings(t *testing.T) {
	// "Foo barbaz." starts inside <i> after other text: neither its words
	// nor the passage can be wrapped, so the paragraph is targeted.
	ch := chapter(t, "c.xhtml", `<p><i>Intro. Foo bar</i>baz.</p>`)
	next := chapter(t, "d.xhtml", `<p>Suite.</p>`)
	passages := []alignment.AlignedPassage{
		passage("c.xhtml", 0, 6, [4]int64{0, 6, 0, 500}),
		passage("c.xhtml", 7, 18, [4]int64{7, 10, 500, 800}, [4]int64{11, 18, 800, 1000}),
		passage("d.xhtml", 0, 6, [4]int64{0, 6, 1100, 1100}), // zero-length word
		passage("d.xhtml", 0, 6, [4]int64{0, 6, 1200, 1400}),
	}
	pars, rep, err := Schedule([]Chapter{ch, next}, passages, 1400)
	if err != nil {
		t.Fatal(err)
	}
	want := []Par{
		{"c.xhtml", "lt-w1", 0, 500},
		{"c.xhtml", "lt-b1", 500, 1000},
		{"d.xhtml", "lt-g1", 1000, 1200}, // ≤250 ms but across chapters: not joined
		{"d.xhtml", "lt-w1", 1200, 1400},
	}
	if len(pars) != len(want) {
		t.Fatalf("pars %+v", pars)
	}
	for i := range want {
		if pars[i] != want[i] {
			t.Errorf("par %d = %+v, want %+v", i, pars[i], want[i])
		}
	}
	if rep.DroppedPassages != 1 || rep.PassageFallbacks != 1 {
		t.Fatalf("report %+v", rep)
	}
}
