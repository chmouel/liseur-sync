// Package mediaoverlay builds EPUB 3 Media Overlays from a completed
// .narrate alignment and the original EPUB and recording.
package mediaoverlay

import (
	"errors"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf16"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

// MaxJoinGapMS is the longest silence folded into the preceding word's clip.
const MaxJoinGapMS = 250

// Chapter is a spine document that may receive narration.
// Ann is nil when its markup cannot be mapped to the transcript offsets.
type Chapter struct {
	Href string // archive path, as in AlignedPassage.Href
	Text string // canonical ChapterText
	Ann  *epub.Annotator
}

// Par is one synchronized text/audio pair on the recording clock.
// An empty Fragment targets the whole document.
type Par struct {
	Href     string
	Fragment string
	BeginMS  int64
	EndMS    int64
}

// Report summarizes how much of the alignment reached word level.
type Report struct {
	Words            int   // aligned transcript words
	WordPars         int   // words narrated individually
	Passages         int   // accepted transcript passages
	PassageFallbacks int   // passages narrated as a whole
	DroppedPassages  int   // passages that broke playback order
	UnalignedMS      int64 // audio played without highlighting

	// wordParsByChapter records word pars per chapter so a chapter whose
	// rewrite is discarded no longer counts as narrated word by word.
	wordParsByChapter map[string]int
}

type item struct {
	Par
	chapter    int
	start, end int // canonical UTF-16 offsets
}

// Schedule turns aligned passages into pars covering [0, durationMS)
// exactly once, in spine order. Only genuine word and passage timings are
// used; audio between them targets empty anchors.
func Schedule(chapters []Chapter, passages []alignment.AlignedPassage, durationMS int64) ([]Par, Report, error) {
	var rep Report
	index := make(map[string]int, len(chapters))
	for i, ch := range chapters {
		index[ch.Href] = i
	}
	type placed struct {
		p       alignment.AlignedPassage
		chapter int
	}
	var ordered []placed
	for _, p := range passages {
		rep.Passages++
		rep.Words += len(p.Words)
		ci, ok := index[p.Href]
		if !ok || len(p.Words) == 0 {
			rep.DroppedPassages++
			continue
		}
		ordered = append(ordered, placed{p, ci})
	}
	slices.SortStableFunc(ordered, func(a, b placed) int {
		if a.chapter != b.chapter {
			return a.chapter - b.chapter
		}
		return a.p.StartOffset - b.p.StartOffset
	})

	var items []item
	var last int64
	for _, pl := range ordered {
		p := pl.p
		if !consistent(p, last, durationMS) {
			rep.DroppedPassages++
			continue
		}
		last = p.Words[len(p.Words)-1][3]
		ch := chapters[pl.chapter]
		if ch.Ann != nil && allWrappable(ch.Ann, p.Words) {
			for _, w := range p.Words {
				id, _ := ch.Ann.Wrap(int(w[0]), int(w[1]), 'w')
				items = append(items, item{Par{ch.Href, id, w[2], w[3]}, pl.chapter, int(w[0]), int(w[1])})
			}
			rep.WordPars += len(p.Words)
			if rep.wordParsByChapter == nil {
				rep.wordParsByChapter = map[string]int{}
			}
			rep.wordParsByChapter[ch.Href] += len(p.Words)
			continue
		}
		rep.PassageFallbacks++
		var id string
		if ch.Ann != nil {
			var ok bool
			if id, ok = ch.Ann.Wrap(p.StartOffset, p.EndOffset, 'p'); !ok {
				id, _ = ch.Ann.Block(p.StartOffset)
			}
		}
		items = append(items, item{Par{ch.Href, id, p.Words[0][2], last}, pl.chapter, p.StartOffset, p.EndOffset})
	}
	if len(items) == 0 {
		return nil, rep, errors.New("no aligned passage can be narrated")
	}

	spoken := make([][]int32, len(chapters))
	spokenBetween := func(chapter, from, to int) bool {
		if spoken[chapter] == nil {
			spoken[chapter] = spokenCounts(chapters[chapter].Text)
		}
		c := spoken[chapter]
		return to > from && (to >= len(c) || c[to] != c[from])
	}
	var pars []Par
	gap := func(begin, end int64, chapter, off int) {
		ch := chapters[chapter]
		var id string
		if ch.Ann != nil {
			id, _ = ch.Ann.Anchor(off)
		}
		pars = append(pars, Par{ch.Href, id, begin, end})
		rep.UnalignedMS += end - begin
	}
	var cur int64
	for i, it := range items {
		if it.BeginMS > cur {
			switch {
			case i == 0 || items[i-1].chapter != it.chapter:
				gap(cur, it.BeginMS, it.chapter, 0)
			case it.BeginMS-cur <= MaxJoinGapMS && !spokenBetween(it.chapter, items[i-1].end, it.start):
				pars[len(pars)-1].EndMS = it.BeginMS
			default:
				gap(cur, it.BeginMS, it.chapter, items[i-1].end)
			}
		}
		pars = append(pars, it.Par)
		cur = it.EndMS
	}
	if cur < durationMS {
		tail := items[len(items)-1]
		gap(cur, durationMS, tail.chapter, tail.end)
	}
	if err := checkCoverage(pars, durationMS); err != nil {
		return nil, rep, err
	}
	return pars, rep, nil
}

// consistent reports whether a passage's words play in order after last
// and within the recording.
func consistent(p alignment.AlignedPassage, last, durationMS int64) bool {
	if p.StartOffset < 0 {
		return false
	}
	prevOff := int64(p.StartOffset)
	for _, w := range p.Words {
		if w[2] < last || w[3] <= w[2] || w[3] > durationMS || w[0] < prevOff || w[1] <= w[0] || w[1] > int64(p.EndOffset) {
			return false
		}
		last, prevOff = w[3], w[1]
	}
	return true
}

func allWrappable(ann *epub.Annotator, words [][4]int64) bool {
	for _, w := range words {
		if !ann.CanWrap(int(w[0]), int(w[1])) {
			return false
		}
	}
	return true
}

// spokenCounts returns, per UTF-16 offset, how many letters or digits
// precede it, so unaligned text between two offsets is a subtraction.
func spokenCounts(text string) []int32 {
	counts := make([]int32, 1, len(text)+1)
	for _, r := range text {
		n := counts[len(counts)-1]
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			n++
		}
		for range utf16.RuneLen(r) {
			counts = append(counts, n)
		}
	}
	return counts
}

func checkCoverage(pars []Par, durationMS int64) error {
	var cur int64
	for _, p := range pars {
		if p.BeginMS != cur || p.EndMS <= p.BeginMS {
			return fmt.Errorf("narration schedule is not continuous at %d ms", cur)
		}
		cur = p.EndMS
	}
	if cur != durationMS {
		return fmt.Errorf("narration schedule ends at %d ms, recording at %d ms", cur, durationMS)
	}
	return nil
}
