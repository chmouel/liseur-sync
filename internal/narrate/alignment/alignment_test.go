package alignment

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

// makeSyntheticEmissions creates deterministic CTC log-probabilities where each
// rune in text occupies framesPerChar frames, separated by 1 blank frame between
// repeated characters (and optionally leading/trailing blanks).
func makeSyntheticEmissions(vocab *ctc.Vocab, text string, leadBlanks, framesPerChar, trailBlanks int, startMS int64) *ctc.Emissions {
	var seq []int
	for i := 0; i < leadBlanks; i++ {
		seq = append(seq, vocab.BlankID)
	}
	prev := -1
	for _, r := range text {
		id, ok := vocab.CharID(r)
		if !ok {
			continue
		}
		if id == prev {
			seq = append(seq, vocab.BlankID)
		}
		for f := 0; f < framesPerChar; f++ {
			seq = append(seq, id)
		}
		prev = id
	}
	for i := 0; i < trailBlanks; i++ {
		seq = append(seq, vocab.BlankID)
	}

	V := vocab.Size()
	T := len(seq)
	data := make([]float32, T*V)
	for t, target := range seq {
		for c := 0; c < V; c++ {
			if c == target {
				data[t*V+c] = 8.0
			} else {
				data[t*V+c] = -2.0
			}
		}
	}
	ctc.LogSoftmaxInPlace(data, T, V)
	endMS := startMS + int64(T)*20
	return &ctc.Emissions{
		StartMS:       startMS,
		EndMS:         endMS,
		SampleRate:    16000,
		StrideSamples: 320,
		Frames:        T,
		Vocab:         V,
		Data:          data,
	}
}

func TestViterbiRepeatedCharsAndBlanks(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	// "bookkeeper" has repeated o, k, e!
	word := "bookkeeper"
	em := makeSyntheticEmissions(vocab, word, 3, 2, 3, 0)
	var tokens []int
	for _, r := range word {
		id, _ := vocab.CharID(r)
		tokens = append(tokens, id)
	}

	spans, score, err := ViterbiAlign(em, tokens, vocab.BlankID)
	if err != nil {
		t.Fatalf("ViterbiAlign failed: %v", err)
	}
	if len(spans) != len(tokens) {
		t.Fatalf("got %d spans, want %d", len(spans), len(tokens))
	}
	if math.IsNaN(score) || score < -1.0 {
		t.Fatalf("unexpected low score: %f", score)
	}
	// Verify strictly monotonic and that repeated characters have at least 1 blank frame between them.
	for i := 1; i < len(spans); i++ {
		if spans[i].StartFrame < spans[i-1].EndFrame {
			t.Fatalf("overlapping spans at %d: %+v vs %+v", i, spans[i-1], spans[i])
		}
		if tokens[i] == tokens[i-1] && spans[i].StartFrame == spans[i-1].EndFrame {
			t.Fatalf("repeated char %d had no intervening blank frame: %+v vs %+v", i, spans[i-1], spans[i])
		}
	}
}

func TestViterbiImpossibleAlignment(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	// "aaa" requires at least 5 frames (a, blank, a, blank, a); give it only 4 frames.
	em := makeSyntheticEmissions(vocab, "ab", 0, 2, 0, 0) // 4 frames
	aID, _ := vocab.CharID('a')
	_, _, err := ViterbiAlign(em, []int{aID, aID, aID}, vocab.BlankID)
	if !errors.Is(err, ErrImpossibleAlignment) {
		t.Fatalf("got err %v, want ErrImpossibleAlignment", err)
	}
}

func TestAlignBookWithIntroAndOutroAndFrenchAccents(t *testing.T) {
	vocab := ctc.DefaultFrenchVocab()
	first := "🌱 Le soleil éclairait déjà les collines."
	last := "Le ciel était bleu quand nous sommes partis."
	book, err := epub.BuildBook("abc123", "fr", []epub.Chapter{
		{Href: "ch1.xhtml", Text: first + "\n" + last},
	})
	if err != nil {
		t.Fatalf("BuildBook: %v", err)
	}
	if err := book.NormalizeWith(vocab.NormalizeWord); err != nil {
		t.Fatalf("NormalizeWith: %v", err)
	}

	// Simulate publisher intro + book text + narrator outro!
	spoken := "editionsgallimardpresente" + book.NormText + "findelalecturemerci"
	em := makeSyntheticEmissions(vocab, spoken, 10, 3, 10, 0)

	res, err := AlignBook(book, []*ctc.Emissions{em}, vocab, em.EndMS)
	if err != nil {
		t.Fatalf("AlignBook failed: %v", err)
	}
	if len(res.Passages) != 2 {
		t.Fatalf("got %d passages, want 2", len(res.Passages))
	}
	if res.Passages[0].Text != first || res.Passages[1].Text != last {
		t.Fatalf("passages text mismatch: %+v", res.Passages)
	}
	if res.Passages[0].StartMS <= 500 {
		t.Fatalf("expected passage 0 to start after intro, got %d ms", res.Passages[0].StartMS)
	}
	if res.Passages[1].EndMS <= res.Passages[0].EndMS {
		t.Fatalf("non-monotonic passages: %d vs %d", res.Passages[0].EndMS, res.Passages[1].EndMS)
	}
	if res.Summary.PassageCoverage != 1.0 {
		t.Fatalf("coverage = %v, want 1.0", res.Summary.PassageCoverage)
	}
}

func TestAlignBookCoverageExcludesBoundaryFrame(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	book, err := epub.BuildBook("boundary", "en", []epub.Chapter{
		{Href: "ch1.xhtml", Text: "read part a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	em := makeSyntheticEmissions(vocab, book.NormText, 0, 1, 0, 0)
	em.EndMS = em.FrameStartMS(em.Frames - 1) // "a" occupies only the extra boundary frame.
	res, err := AlignBook(book, []*ctc.Emissions{em}, vocab, em.EndMS)
	if err != nil {
		t.Fatal(err)
	}
	p := res.Passages[0]
	if len(p.Words) != 2 || p.Match != 0.8333 || res.Summary.MatchedText != 0.6667 {
		t.Fatalf("expected coverage for two of three words, got %+v and %+v", p, res.Summary)
	}
}

func TestAlignBookRejectsMismatch(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	book, err := epub.BuildBook("abc123", "en", []epub.Chapter{
		{Href: "ch1.xhtml", Text: "The rain had stopped and the sky was clear above the hills."},
	})
	if err != nil {
		t.Fatal(err)
	}
	unrelated := "completelydifferentstoryaboutabluewhaleinthedarkocean"
	em := makeSyntheticEmissions(vocab, unrelated, 5, 3, 5, 0)

	_, err = AlignBook(book, []*ctc.Emissions{em}, vocab, em.EndMS)
	if !errors.Is(err, ErrMismatch) {
		t.Fatalf("expected ErrMismatch, got %v", err)
	}
}

func TestAnchorDiscoveryRejectsOutliers(t *testing.T) {
	// Build a synthetic sequence of anchors with 20 good linear anchors and 3 wild outliers.
	mono := make([]Anchor, 0, 23)
	for i := 0; i < 20; i++ {
		mono = append(mono, Anchor{
			TimeMS:   int64(i * 5000), // 5s intervals
			BookChar: i * 70,          // 14 chars/sec
		})
	}
	// Inject 3 outliers with huge jump or stall.
	mono = append(mono,
		Anchor{TimeMS: 105000, BookChar: 5000},
		Anchor{TimeMS: 110000, BookChar: 5010},
		Anchor{TimeMS: 115000, BookChar: 9000},
	)
	filtered := piecewiseRANSAC(mono)
	for _, a := range filtered {
		if a.BookChar >= 5000 {
			t.Fatalf("outlier anchor survived RANSAC: %+v", a)
		}
	}
	if len(filtered) < 18 {
		t.Fatalf("too many good anchors dropped: got %d", len(filtered))
	}
}

func TestSliceEmissionsAndAlignBookMultiChunkNoDrift(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	// Include a very short sentence ("No.") surrounded by continuous speech, and enough
	// text to span multiple chunks with +1 trailing QuartzNet frames and a non-20ms boundary.
	sentences := []string{
		"The morning sun rose quietly over the northern ridge while birds crossed the valley.",
		"No.",
		"She walked along the stone wall listening to the wind moving through tall pines.",
		"Every lantern along the harbor flickered before the ferry cleared the breakwater.",
		"At midnight the bell tower struck twelve and footsteps echoed down the narrow lane.",
	}
	book, err := epub.BuildBook("multichunk", "en", []epub.Chapter{
		{Href: "ch1.xhtml", Text: strings.Join(sentences, "\n")},
	})
	if err != nil {
		t.Fatalf("BuildBook: %v", err)
	}
	if err := book.NormalizeWith(vocab.NormalizeWord); err != nil {
		t.Fatalf("NormalizeWith: %v", err)
	}

	// Build a single ground-truth emission stream, then split it into 6 chunks where
	// each 20ms-aligned chunk has an extra +1 trailing boundary frame (simulating QuartzNet)
	// and chunk 2 ends on a non-20ms boundary (e.g. +15ms).
	full := makeSyntheticEmissions(vocab, book.NormText, 5, 3, 5, 0)
	V := vocab.Size()
	blankFrame := make([]float32, V)
	for c := 0; c < V; c++ {
		blankFrame[c] = -2.0
	}
	blankFrame[vocab.BlankID] = 8.0
	ctc.LogSoftmaxInPlace(blankFrame, 1, V)

	chunkCount := 6
	framesPerChunk := full.Frames / chunkCount
	var chunks []*ctc.Emissions
	curFrame := 0
	var curStartMS int64
	for ci := 0; ci < chunkCount; ci++ {
		fEnd := curFrame + framesPerChunk
		if ci == chunkCount-1 {
			fEnd = full.Frames
		}
		nFrames := fEnd - curFrame
		durMS := int64(nFrames) * 20
		// Make chunk 2 end on a non-20ms boundary (5ms earlier than its last frame end).
		if ci == 2 && durMS > 20 {
			durMS -= 5
		}
		endMS := curStartMS + durMS
		chunkData := make([]float32, 0, (nFrames+1)*V)
		chunkData = append(chunkData, full.Data[curFrame*V:fEnd*V]...)
		totalChunkFrames := nFrames
		// Append QuartzNet's +1 trailing boundary frame on 20ms-aligned chunks.
		if durMS%20 == 0 {
			chunkData = append(chunkData, blankFrame...)
			totalChunkFrames++
		}
		chunks = append(chunks, &ctc.Emissions{
			StartMS:       curStartMS,
			EndMS:         endMS,
			SampleRate:    16000,
			StrideSamples: 320,
			Frames:        totalChunkFrames,
			Vocab:         V,
			Data:          chunkData,
		})
		curFrame = fEnd
		curStartMS = endMS
	}

	// Verify sliceEmissions drops duplicate boundary frames and keeps true per-chunk timestamps.
	sliced := sliceEmissions(chunks, 0, curStartMS)
	if sliced == nil {
		t.Fatal("sliceEmissions returned nil")
	}
	if sliced.em.Frames != full.Frames+1 { // only the final chunk keeps its +1 trailing frame
		t.Fatalf("sliced frames = %d, want %d (no duplicate interior boundary frames)", sliced.em.Frames, full.Frames+1)
	}
	for i := 1; i < len(sliced.frameStartsMS); i++ {
		if sliced.frameStartsMS[i] < sliced.frameEndsMS[i-1] {
			t.Fatalf("overlapping frame timestamps at %d: prev end %d > curr start %d",
				i, sliced.frameEndsMS[i-1], sliced.frameStartsMS[i])
		}
	}
	// Check the last chunk's first frame timestamp has zero cumulative +20ms/chunk drift.
	lastChunkFirstFrameIdx := full.Frames - (full.Frames - framesPerChunk*(chunkCount-1))
	if got, want := sliced.frameStartsMS[lastChunkFirstFrameIdx], chunks[chunkCount-1].StartMS; got != want {
		t.Fatalf("last chunk start timestamp drifted: got %d ms, want %d ms", got, want)
	}

	res, err := AlignBook(book, chunks, vocab, curStartMS)
	if err != nil {
		t.Fatalf("AlignBook failed: %v", err)
	}
	if len(res.Passages) != len(sentences) {
		t.Fatalf("aligned %d passages, want %d (short sentence or boundary passage dropped)", len(res.Passages), len(sentences))
	}
	if res.Passages[1].Text != "No." {
		t.Fatalf("expected short passage 'No.' at index 1, got %q", res.Passages[1].Text)
	}
	// Final passage end must stay aligned with true last-chunk timeline (no +100ms drift).
	lastTrueEnd := chunks[len(chunks)-1].EndMS - 5*20
	if drift := res.Passages[len(res.Passages)-1].EndMS - lastTrueEnd; drift < -40 || drift > 40 {
		t.Fatalf("final passage drifted by %d ms (got %d, want ~%d)", drift, res.Passages[len(res.Passages)-1].EndMS, lastTrueEnd)
	}
}

func TestBuildRegionsOversizedWord(t *testing.T) {
	const target = 2000
	book, err := epub.BuildBook("oversized", "en", []epub.Chapter{
		{Href: "ch1.xhtml", Text: strings.Repeat("a", 10*target)},
	})
	if err != nil {
		t.Fatal(err)
	}
	var anchors []Anchor
	for c := 0; c < len(book.NormChars); c += 100 {
		anchors = append(anchors, Anchor{BookChar: c, TimeMS: int64(c * 70)})
	}
	for _, points := range [][]Anchor{anchors, anchors[:1]} {
		regions := BuildRegions(book, points, int64(len(book.NormChars)*70), target)
		end := 0
		for _, r := range regions {
			if r.StartChar != end || r.EndChar-r.StartChar > target || r.EndMS-r.StartMS > target*70+600 {
				t.Fatalf("expected contiguous, bounded regions, got %+v after char %d", r, end)
			}
			end = r.EndChar
		}
		if end != len(book.NormChars) {
			t.Fatalf("regions covered %d of %d characters", end, len(book.NormChars))
		}
	}
}

func TestBuildRegionsWordBoundariesAndSegmentBreaks(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	// Chapter 1: enough words to force multiple interior sub-regions with targetChars=120.
	var ch1Words []string
	for i := 0; i < 60; i++ {
		ch1Words = append(ch1Words, fmt.Sprintf("alpha%02d", i))
	}
	// Chapter 2: a single long unpunctuated passage after a chapter break.
	var ch2Words []string
	for i := 0; i < 40; i++ {
		ch2Words = append(ch2Words, fmt.Sprintf("beta%02d", i))
	}
	book, err := epub.BuildBook("regions", "en", []epub.Chapter{
		{Href: "ch1.xhtml", Text: strings.Join(ch1Words, " ") + "."},
		{Href: "ch2.xhtml", Text: strings.Join(ch2Words, " ")},
	})
	if err != nil {
		t.Fatalf("BuildBook: %v", err)
	}
	if err := book.NormalizeWith(vocab.NormalizeWord); err != nil {
		t.Fatalf("NormalizeWith: %v", err)
	}

	// Build dense anchors for Chapter 1 (every 3 chars, 14 chars/sec), then a 20s silence gap,
	// then anchors for Chapter 2 starting 15 chars into Chapter 2.
	ch1Len := book.Words[len(ch1Words)-1].LastChar
	var anchors []Anchor
	for c := 0; c+8 <= ch1Len; c += 3 {
		anchors = append(anchors, Anchor{
			BookChar: c,
			TimeMS:   int64(float64(c) / 14.0 * 1000.0),
		})
	}
	ch2FirstAnchorChar := ch1Len + 15
	ch2StartMS := anchors[len(anchors)-1].TimeMS + 20_000
	for c := ch2FirstAnchorChar; c+8 <= len(book.NormChars); c += 3 {
		anchors = append(anchors, Anchor{
			BookChar: c,
			TimeMS:   ch2StartMS + int64(float64(c-ch2FirstAnchorChar)/14.0*1000.0),
		})
	}
	audioDurMS := anchors[len(anchors)-1].TimeMS + 5000

	regions := BuildRegions(book, anchors, audioDurMS, 120)
	if len(regions) < 3 {
		t.Fatalf("expected >= 3 regions, got %d", len(regions))
	}

	ch2FirstWordStart := snapToWordStart(book, ch2FirstAnchorChar)
	for i, r := range regions {
		if r.EndChar <= r.StartChar || r.EndMS <= r.StartMS {
			t.Fatalf("degenerate region %d: %+v", i, r)
		}
		// Every non-zero StartChar and non-EOF EndChar must sit on a word boundary.
		if r.StartChar > 0 && r.StartChar < len(book.NormChars) {
			if got := snapToWordStart(book, r.StartChar); got != r.StartChar {
				t.Fatalf("region %d StartChar=%d splits word starting at %d", i, r.StartChar, got)
			}
		}
		if r.EndChar > 0 && r.EndChar < len(book.NormChars) {
			if got := snapToWordStart(book, r.EndChar); got != r.EndChar {
				t.Fatalf("region %d EndChar=%d splits word starting at %d", i, r.EndChar, got)
			}
		}
		if i > 0 && r.StartChar < regions[i-1].EndChar {
			t.Fatalf("overlapping regions %d and %d: %+v vs %+v", i-1, i, regions[i-1], r)
		}
	}

	// Find the last region of segment 0 (ending before ch2StartMS) and verify it didn't steal past ch2FirstWordStart.
	var seg0Last, seg1First *Region
	for i := range regions {
		if regions[i].EndMS <= ch2StartMS {
			seg0Last = &regions[i]
		} else if seg1First == nil {
			seg1First = &regions[i]
		}
	}
	if seg0Last == nil || seg1First == nil {
		t.Fatalf("expected regions on both sides of 20s break, got %+v", regions)
	}
	if seg0Last.EndChar > ch2FirstWordStart {
		t.Fatalf("segment 0 stole Chapter 2 text: EndChar=%d > ch2FirstWordStart=%d", seg0Last.EndChar, ch2FirstWordStart)
	}
	if seg1First.StartMS < seg0Last.EndMS {
		t.Fatalf("segment 1 StartMS=%d overlapped into segment 0 EndMS=%d", seg1First.StartMS, seg0Last.EndMS)
	}

	t.Run("skipped chapter discontinuity stays within time budget", func(t *testing.T) {
		var s0Words, skippedWords, s1Words []string
		for i := 0; i < 30; i++ {
			s0Words = append(s0Words, fmt.Sprintf("partone%02d", i))
		}
		for i := 0; i < 400; i++ {
			skippedWords = append(skippedWords, fmt.Sprintf("skipped%03d", i))
		}
		for i := 0; i < 30; i++ {
			s1Words = append(s1Words, fmt.Sprintf("parttwo%02d", i))
		}
		s1Words[0] = "extraordinarily"
		skipBook, err := epub.BuildBook("skip", "en", []epub.Chapter{
			{Href: "c1.xhtml", Text: strings.Join(s0Words, " ") + " " + strings.Join(skippedWords, " ") + " " + strings.Join(s1Words, " ") + "."},
		})
		if err != nil {
			t.Fatalf("BuildBook: %v", err)
		}
		if err := skipBook.NormalizeWith(vocab.NormalizeWord); err != nil {
			t.Fatalf("NormalizeWith: %v", err)
		}
		s0End := skipBook.Words[len(s0Words)-1].LastChar
		s1Start := skipBook.Words[len(s0Words)+len(skippedWords)].FirstChar

		var skipAnchors []Anchor
		for c := 0; c+8 <= s0End; c += 3 {
			skipAnchors = append(skipAnchors, Anchor{
				BookChar: c,
				TimeMS:   int64(float64(c) / 14.0 * 1000.0),
			})
		}
		s0LastA := skipAnchors[len(skipAnchors)-1]
		// 2.4s audio gap across ~4000 skipped chars triggers a skipped-chapter discontinuity.
		s1StartMS := s0LastA.TimeMS + 2400
		firstAnchor := s1Start + 12
		for c := firstAnchor; c+8 <= len(skipBook.NormChars); c += 3 {
			skipAnchors = append(skipAnchors, Anchor{
				BookChar: c,
				TimeMS:   s1StartMS + int64(float64(c-firstAnchor)/14.0*1000.0),
			})
		}
		durMS := skipAnchors[len(skipAnchors)-1].TimeMS + 3000

		regs := BuildRegions(skipBook, skipAnchors, durMS, 2000)
		if len(regs) != 2 {
			t.Fatalf("expected 2 regions across skipped chapter, got %d: %+v", len(regs), regs)
		}
		// At the maximum estimated rate of 30 chars/s, the 12-char prefix needs 400 ms.
		if regs[1].StartChar > s1Start || regs[1].StartMS > s1StartMS-400 || regs[0].EndMS > regs[1].StartMS {
			t.Fatalf("missing audio for the first word after the skip: anchor at %d ms, regions %+v", s1StartMS, regs)
		}
		if extra := regs[0].EndChar - (s0LastA.BookChar + 8); extra > 60 {
			t.Fatalf("segment 0 extrapolated %d skipped chars into tiny 2.4s gap (reg=%+v)", extra, regs[0])
		}
		if lead := s1Start - regs[1].StartChar; lead > 60 {
			t.Fatalf("segment 1 extrapolated %d skipped chars backward with minimal lead audio (reg=%+v)", lead, regs[1])
		}
		for i, r := range regs {
			if r.StartChar > 0 && r.StartChar < len(skipBook.NormChars) && snapToWordStart(skipBook, r.StartChar) != r.StartChar {
				t.Fatalf("region %d StartChar=%d splits word", i, r.StartChar)
			}
			if r.EndChar > 0 && r.EndChar < len(skipBook.NormChars) && snapToWordStart(skipBook, r.EndChar) != r.EndChar {
				t.Fatalf("region %d EndChar=%d splits word", i, r.EndChar)
			}
		}

		// Also verify when endChar sits exactly on a word boundary and 0 < timeBudget < len(nextWord).
		var tightAnchors []Anchor
		for c := 0; c+8 <= s0End; c += 3 {
			tightAnchors = append(tightAnchors, Anchor{
				BookChar: c,
				TimeMS:   int64(float64(c) / 14.0 * 1000.0),
			})
		}
		if tightAnchors[len(tightAnchors)-1].BookChar+8 != s0End {
			tightAnchors = append(tightAnchors, Anchor{
				BookChar: s0End - 8,
				TimeMS:   int64(float64(s0End-8) / 14.0 * 1000.0),
			})
		}
		tightLast := tightAnchors[len(tightAnchors)-1]
		// 0.45s gap gives ~183ms remaining (~5 chars budget at max avgRate=30, shorter than "skipped" = 7 chars).
		tightS1StartMS := tightLast.TimeMS + 450
		for c := s1Start; c+8 <= len(skipBook.NormChars); c += 3 {
			tightAnchors = append(tightAnchors, Anchor{
				BookChar: c,
				TimeMS:   tightS1StartMS + int64(float64(c-s1Start)/14.0*1000.0),
			})
		}
		tightDur := tightAnchors[len(tightAnchors)-1].TimeMS + 3000
		tightRegs := BuildRegions(skipBook, tightAnchors, tightDur, 2000)
		if len(tightRegs) != 2 {
			t.Fatalf("expected 2 regions for tight word-boundary skip, got %d: %+v", len(tightRegs), tightRegs)
		}
		if tightRegs[0].EndChar != s0End {
			t.Fatalf("tight skip region 0 EndChar = %d, want exact word boundary %d", tightRegs[0].EndChar, s0End)
		}
	})

	t.Run("interior region backs off StartMS proportionally for long snapped word", func(t *testing.T) {
		var words []string
		for i := 0; i < 20; i++ {
			words = append(words, "short")
		}
		longWordIdx := len(words)
		words = append(words, "extraordinarily") // 15 chars
		for i := 0; i < 20; i++ {
			words = append(words, "after")
		}
		b, err := epub.BuildBook("longword", "en", []epub.Chapter{
			{Href: "c1.xhtml", Text: strings.Join(words, " ") + "."},
		})
		if err != nil {
			t.Fatalf("BuildBook: %v", err)
		}
		if err := b.NormalizeWith(vocab.NormalizeWord); err != nil {
			t.Fatalf("NormalizeWith: %v", err)
		}
		lw := b.Words[longWordIdx]
		// Place anchor 0 at start, anchor 1 near the end of longWord (12 chars past FirstChar)
		// with targetChars < lw.FirstChar so anchor 1 starts interior region i=1.
		a1Char := lw.FirstChar + 12
		a1TimeMS := int64(float64(a1Char) / 10.0 * 1000.0)
		as := []Anchor{
			{BookChar: 0, TimeMS: 0},
			{BookChar: a1Char, TimeMS: a1TimeMS},
			{BookChar: len(b.NormChars) - 10, TimeMS: int64(float64(len(b.NormChars)-10) / 10.0 * 1000.0)},
		}
		regs := BuildRegions(b, as, as[2].TimeMS+2000, lw.FirstChar)
		if len(regs) < 2 {
			t.Fatalf("expected >= 2 regions, got %+v", regs)
		}
		if regs[1].StartChar != lw.FirstChar {
			t.Fatalf("expected interior region to snap to word start %d, got %d", lw.FirstChar, regs[1].StartChar)
		}
		// Snapping back 12 chars at ~10 chars/s needs ~1200ms + 300ms margin, well beyond fixed 300ms.
		if backoff := a1TimeMS - regs[1].StartMS; backoff < 1000 {
			t.Fatalf("interior region StartMS backoff was only %d ms (want >= 1000 ms for 12-char snap)", backoff)
		}
	})
}

func TestPassageAfterExtraNarrationWithNoisyOpening(t *testing.T) {
	vocab := ctc.DefaultEnglishVocab()
	const first = "The clouds had lifted and the narrow mountain road was empty."
	const last = "We walked slowly toward the old stone bridge beside the river."
	book, err := epub.BuildBook("noisy", "en", []epub.Chapter{{Href: "ch.xhtml", Text: first + "\n" + last}})
	if err != nil {
		t.Fatal(err)
	}
	// The first passage has no exact end anchor. The second
	// has a misrecognised opening after an audio-only announcement.
	a := makeSyntheticEmissions(vocab, "thecloudshadliftedandthenarrowmountainroadwasemty", 5, 3, 20, 0)
	b := makeSyntheticEmissions(vocab, "thisrecordingwasmadeinlondonforthenationallibrary", 0, 3, 20, a.EndMS)
	c := makeSyntheticEmissions(vocab, "wevalkedslowlytowardtheoldstonebridgebesidetheriver", 0, 3, 5, b.EndMS)
	res, err := AlignBook(book, []*ctc.Emissions{a, b, c}, vocab, c.EndMS)
	if err != nil {
		t.Fatalf("%v: %+v", err, res)
	}
	if len(res.Passages) != 2 || res.Passages[0].EndMS > a.EndMS || res.Passages[1].StartMS < b.EndMS-40 || res.Passages[1].StartMS > b.EndMS+40 {
		t.Fatalf("announcement displaced neighbouring passages: %+v", res.Evidence)
	}
}
