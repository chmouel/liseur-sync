package alignment

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

// ErrMismatch is returned when the audio and EPUB do not match reliably enough to publish.
var ErrMismatch = errors.New("book mismatch")

// MismatchError wraps ErrMismatch with a human-readable explanation.
type MismatchError struct {
	Reason string
}

func (e *MismatchError) Error() string { return e.Reason }
func (e *MismatchError) Unwrap() error { return ErrMismatch }

// AlignedWord is a single canonical EPUB word with absolute timestamps and confidence.
type AlignedWord struct {
	StartOffset int
	EndOffset   int
	StartMS     int64
	EndMS       int64
	Confidence  float64
}

// AlignedPassage is a canonical EPUB passage ready for .narrate v1 serialization.
type AlignedPassage struct {
	Href        string     `json:"href"`
	StartOffset int        `json:"start_offset"`
	EndOffset   int        `json:"end_offset"`
	Text        string     `json:"text"`
	StartMS     int64      `json:"start_ms"`
	EndMS       int64      `json:"end_ms"`
	Match       float64    `json:"match"`
	Words       [][4]int64 `json:"words"`
}

// Summary holds the v1 header alignment quality metrics.
type Summary struct {
	Passages        int     `json:"passages"`
	MatchedText     float64 `json:"matched_text"`
	MatchedSpeech   float64 `json:"matched_speech"`
	PassageCoverage float64 `json:"passage_coverage"`
}

// PassageEvidence records the candidate before publication filtering.
// Only entries without a rejection reason are included in playback.
type PassageEvidence struct {
	Href             string  `json:"href"`
	StartOffset      int     `json:"start_offset"`
	EndOffset        int     `json:"end_offset"`
	StartMS          int64   `json:"start_ms"`
	EndMS            int64   `json:"end_ms"`
	WordCoverage     float64 `json:"word_coverage"`
	GreedySimilarity float64 `json:"greedy_similarity"`
	AcousticSupport  float64 `json:"acoustic_support"`
	Reason           string  `json:"reason,omitempty"`
}

type AudioGap struct {
	StartMS      int64 `json:"start_ms"`
	EndMS        int64 `json:"end_ms"`
	DecodedChars int   `json:"decoded_chars"`
}

// Result retains the evidence even when coverage is too low to publish.
type Result struct {
	Passages []AlignedPassage  `json:"-"`
	Summary  Summary           `json:"summary"`
	Evidence []PassageEvidence `json:"passages"`
	Gaps     []AudioGap        `json:"unmapped_audio"`
}

// CheckSample verifies whether a single greedy-decoded sample string contains enough
// unique book n-gram hits to indicate a matching book pair.
func CheckSample(idx *NGramIndex, greedyText string) bool {
	if idx == nil || len(greedyText) < idx.N {
		return false
	}
	return idx.CountUniqueHits(greedyText) >= 5
}

const minAcousticChars = 10

// AlignBook runs coarse localisation, anchor discovery, region partitioning,
// CTC Viterbi forced alignment, word/passage assembly, and quality validation.
//
// chunks must be ordered, contiguous emission chunks covering the recording.
func AlignBook(book *epub.Book, chunks []*ctc.Emissions, vocab *ctc.Vocab, audioDurationMS int64) (*Result, error) {
	if book == nil || len(book.NormChars) == 0 || len(book.Passages) == 0 {
		return nil, &MismatchError{Reason: "Too little EPUB text to verify the recording"}
	}
	res := &Result{Evidence: make([]PassageEvidence, len(book.Passages))}
	for i, p := range book.Passages {
		res.Evidence[i] = PassageEvidence{Href: p.Href, StartOffset: p.StartOffset, EndOffset: p.EndOffset, Reason: "unmapped"}
	}
	if len(chunks) == 0 {
		return res, &MismatchError{Reason: "No acoustic emissions to align"}
	}

	idx := BuildNGramIndex(book.NormText, 0)
	greedy := GreedyPointsFromChunks(chunks, vocab)
	if len(greedy) == 0 {
		return res, &MismatchError{Reason: "Recording contains no recognizable speech"}
	}

	anchors := FindAnchors(idx, greedy)
	if len(anchors) == 0 {
		res.Gaps, _ = speechCoverage(nil, greedy, audioDurationMS)
		return res, &MismatchError{Reason: "EPUB/audio mismatch: no reliable shared anchors found"}
	}

	anchors = passageAnchors(book, anchors, idx.N)
	regions := BuildRegions(book, anchors, audioDurationMS, 2000)
	if len(regions) == 0 {
		res.Gaps, _ = speechCoverage(nil, greedy, audioDurationMS)
		return res, &MismatchError{Reason: "EPUB/audio mismatch: could not form alignment regions"}
	}

	// Align each bounded region using CTC Viterbi.
	const maxGapMS = 5000
	type wordTiming struct {
		startMS     int64
		endMS       int64
		supported   int
		aligned     bool
		internalGap bool
	}
	wordTimings := make([]wordTiming, len(book.Words))
	// Compare a label with the uniform baseline for this model. The number
	// of output classes ranges from a few dozen to several thousand.
	uniformLogProb := -math.Log(float64(vocab.Size()))

	for _, reg := range splitAtPassageEdges(book, regions, anchors, greedy, idx.N) {
		if reg.EndChar <= reg.StartChar || reg.EndMS <= reg.StartMS {
			continue
		}
		sliced := sliceEmissions(chunks, reg.StartMS, reg.EndMS)
		if sliced == nil || sliced.em.Frames == 0 {
			continue
		}
		regEm := sliced.em
		charCount := reg.EndChar - reg.StartChar
		tokens := make([]int, 0, charCount+charCount/4)
		charMap := make([]int, 0, charCount+charCount/4) // maps token pos -> book.NormChars index (-1 for space)
		prevWordIdx := -1
		for ci := reg.StartChar; ci < reg.EndChar; ci++ {
			nc := book.NormChars[ci]
			if vocab.SpaceID >= 0 && prevWordIdx != -1 && nc.WordIdx != prevWordIdx {
				tokens = append(tokens, vocab.SpaceID)
				charMap = append(charMap, -1)
			}
			if id, ok := vocab.CharID(nc.Rune); ok {
				tokens = append(tokens, id)
				charMap = append(charMap, ci)
				prevWordIdx = nc.WordIdx
			}
		}
		if len(tokens) == 0 {
			continue
		}

		spans, _, err := ViterbiAlign(regEm, tokens, vocab.BlankID)
		if err != nil && vocab.SpaceID >= 0 {
			// Fallback without inserted spaces if the region's frame count is tight.
			tokens = tokens[:0]
			charMap = charMap[:0]
			for ci := reg.StartChar; ci < reg.EndChar; ci++ {
				if id, ok := vocab.CharID(book.NormChars[ci].Rune); ok {
					tokens = append(tokens, id)
					charMap = append(charMap, ci)
				}
			}
			spans, _, err = ViterbiAlign(regEm, tokens, vocab.BlankID)
		}
		if err != nil {
			// Region couldn't align cleanly (e.g. skipped text or too few frames): leave unmapped.
			continue
		}

		// Only reconsider an unanchored ending before a separately located
		// passage. Never move the cut or drop text covered by an anchor.
		next := sort.Search(len(anchors), func(i int) bool { return anchors[i].BookChar >= reg.EndChar })
		if next < len(anchors) && charMap[len(spans)-1] == reg.EndChar-1 &&
			snapToPassageStart(book, anchors[next].BookChar) == reg.EndChar {
			anchoredEnd := reg.StartChar
			if next > 0 {
				anchoredEnd = max(anchoredEnd, anchors[next-1].BookChar+idx.N)
			}
			spans = retryWeakEnding(book, anchoredEnd, regEm, tokens, charMap, spans, vocab.BlankID, uniformLogProb)
			lastChar := charMap[len(spans)-1]
			if vocab.SpaceID >= 0 && snapToWordStart(book, lastChar) >= anchoredEnd {
				boundFinalWord(sliced, tokens[:len(spans)], spans, greedy, vocab)
			}
		}

		// Aggregate character spans into word timings.
		type accum struct {
			firstFrame  int
			lastFrame   int
			supported   int
			count       int
			internalGap bool
		}
		byWord := make(map[int]*accum)
		for ti, sp := range spans {
			if charMap[ti] < 0 {
				continue
			}
			wIdx := book.NormChars[charMap[ti]].WordIdx
			a, ok := byWord[wIdx]
			if !ok {
				a = &accum{firstFrame: sp.StartFrame}
				byWord[wIdx] = a
			} else if sliced.frameStartsMS[sp.StartFrame]-sliced.frameEndsMS[a.lastFrame-1] > maxGapMS {
				a.internalGap = true
			}
			a.lastFrame = sp.EndFrame
			a.count++
			if sp.MeanLogProb > uniformLogProb {
				a.supported++
			}
		}

		for wIdx, a := range byWord {
			w := book.Words[wIdx]
			// Require all characters of the word to have been aligned in this region.
			if a.count != (w.LastChar - w.FirstChar) {
				continue
			}
			sMS := sliced.frameStartsMS[a.firstFrame]
			eMS := sliced.frameEndsMS[a.lastFrame-1]
			if eMS <= sMS {
				eMS = sMS + 1
			}
			// A whitespace-delimited token may cover an entire sentence.
			if eMS-sMS > 5000 && !strings.ContainsFunc(w.Norm, func(r rune) bool {
				return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
			}) {
				continue
			}
			wordTimings[wIdx] = wordTiming{
				startMS:     sMS,
				endMS:       eMS,
				supported:   a.supported,
				aligned:     true,
				internalGap: a.internalGap,
			}
		}
	}

	// Build passages in strict EPUB reading order and validate each passage
	// independently against greedy decoding agreement + acoustic sanity.
	var passages []AlignedPassage
	matchedBookWords := 0
	coveredBookWords := 0
	var lastEndMS int64

	for i, p := range book.Passages {
		ev := &res.Evidence[i]
		totalWords := p.LastWord - p.FirstWord
		if totalWords <= 0 {
			continue
		}
		var pWords [][4]int64
		var supported, characters int
		var lastWordEnd int64
		var internalGap bool

		for wIdx := p.FirstWord; wIdx < p.LastWord; wIdx++ {
			wt := wordTimings[wIdx]
			if !wt.aligned {
				continue
			}
			// Only count the part of each word inside the recording and after the previous word.
			sMS := max(wt.startMS, lastWordEnd)
			eMS := min(wt.endMS, audioDurationMS)
			if eMS <= sMS {
				continue
			}
			w := book.Words[wIdx]
			pWords = append(pWords, [4]int64{
				int64(w.StartOffset),
				int64(w.EndOffset),
				sMS,
				eMS,
			})
			lastWordEnd = eMS
			internalGap = internalGap || wt.internalGap
			supported += wt.supported
			characters += w.LastChar - w.FirstChar
		}

		if len(pWords) == 0 {
			continue
		}
		pStartMS, pEndMS := pWords[0][2], lastWordEnd
		ev.StartMS, ev.EndMS = pStartMS, pEndMS
		ev.WordCoverage = float64(len(pWords)) / float64(totalWords)
		ev.AcousticSupport = float64(supported) / float64(characters)
		margin := min(int64(200), max(int64(40), (pEndMS-pStartMS)/4))
		greedySlice := greedyCharsInWindow(greedy, pStartMS-margin, pEndMS+margin)
		ev.GreedySimilarity = charSimilarity(passageNormText(book, p), greedySlice)

		// Keep the v1 match field, but do not let forced coverage override
		// weak acoustic evidence on a passage long enough to judge.
		matchScore := 0.5*ev.WordCoverage + 0.5*ev.GreedySimilarity
		switch {
		case pStartMS < lastEndMS:
			ev.Reason = "overlap"
		case internalGap || hasExcessiveGap(pWords, maxGapMS):
			ev.Reason = "internal_gap"
		case characters >= minAcousticChars && ev.AcousticSupport < 0.5:
			ev.Reason = "weak_acoustic_support"
		case ev.GreedySimilarity < 0.35 || matchScore < 0.55:
			ev.Reason = "insufficient_agreement"
		default:
			ev.Reason = ""
		}
		if ev.Reason != "" {
			continue
		}

		passages = append(passages, AlignedPassage{
			Href:        p.Href,
			StartOffset: p.StartOffset,
			EndOffset:   p.EndOffset,
			Text:        p.Text,
			StartMS:     pStartMS,
			EndMS:       pEndMS,
			Match:       math.Round(matchScore*10000) / 10000,
			Words:       pWords,
		})
		lastEndMS = pEndMS
		matchedBookWords += len(pWords)
		coveredBookWords += totalWords
	}

	res.Passages = passages
	var speechRatio float64
	res.Gaps, speechRatio = speechCoverage(passages, greedy, audioDurationMS)
	textRatio := float64(matchedBookWords) / float64(len(book.Words))
	passageCov := float64(coveredBookWords) / float64(len(book.Words))
	res.Summary = Summary{
		Passages:        len(passages),
		MatchedText:     math.Round(textRatio*10000) / 10000,
		MatchedSpeech:   math.Round(speechRatio*10000) / 10000,
		PassageCoverage: math.Round(passageCov*10000) / 10000,
	}
	if len(passages) == 0 {
		return res, &MismatchError{Reason: "EPUB/audio mismatch: no verifiable passages aligned"}
	}
	if textRatio < 0.35 || speechRatio < 0.35 {
		return res, &MismatchError{
			Reason: fmt.Sprintf("EPUB/audio mismatch: %.1f%% of text and %.1f%% of speech matched", textRatio*100, speechRatio*100),
		}
	}
	return res, nil
}

// If the final word straddles a pause, Viterbi may have borrowed its
// last letters from extra narration. Check for the same ending immediately
// before the pause and require a complete path for the word there.
func boundFinalWord(s *slicedEmissions, tokens []int, spans []TokenSpan, greedy []GreedyPoint, vocab *ctc.Vocab) {
	n := len(tokens)
	first := n - 1
	for first > 0 && tokens[first-1] != vocab.SpaceID {
		first--
	}
	if first == 0 || n-first < 3 {
		return
	}
	start := spans[first].StartFrame
	end := s.frameEndsMS[spans[n-1].EndFrame-1]
	hi := sort.Search(len(greedy), func(i int) bool { return greedy[i].TimeMS >= end })
	if hi == len(greedy) || greedy[hi].TimeMS >= s.em.EndMS {
		return // no extra speech in this region
	}
	lo := sort.Search(hi, func(i int) bool { return greedy[i].TimeMS >= s.frameStartsMS[start] })
	for i := lo + 2; i < hi; i++ {
		last := greedy[i-1]
		if last.EndMS > s.frameStartsMS[spans[n-2].StartFrame] {
			break
		}
		pace := (last.TimeMS - greedy[lo].TimeMS) / int64(i-lo-1)
		if (i-lo)*2 < n-first || greedy[i].TimeMS-last.EndMS <= 2*pace {
			continue
		}
		if string(greedy[i-2].Rune) != vocab.IDToToken[tokens[n-2]] || string(last.Rune) != vocab.IDToToken[tokens[n-1]] {
			continue
		}
		stop := sort.Search(len(s.frameStartsMS), func(n int) bool { return s.frameStartsMS[n] >= last.EndMS })
		em := *s.em
		em.Frames = stop - start
		em.Data = em.Data[start*em.Vocab : stop*em.Vocab]
		word, _, err := ViterbiAlign(&em, tokens[first:], vocab.BlankID)
		if err != nil || word[len(word)-1].EndFrame != em.Frames {
			return
		}
		for k, sp := range word {
			sp.StartFrame += start
			sp.EndFrame += start
			spans[first+k] = sp
		}
		return
	}
}

// A forced, unspoken ending can displace the preceding passage even when
// the next passage has a reliable start. Retry once inside the same cuts.
func retryWeakEnding(book *epub.Book, anchoredEnd int, em *ctc.Emissions, tokens, charMap []int, spans []TokenSpan, blankID int, baseline float64) []TokenSpan {
	end := charMap[len(spans)-1] + 1
	last := book.NormChars[end-1].PassageIdx
	if last == 0 {
		return spans
	}
	start := book.Words[book.Passages[last].FirstWord].FirstChar
	prev := book.Words[book.Passages[last-1].FirstWord].FirstChar
	if prev < charMap[0] || start < anchoredEnd || start-prev < minAcousticChars || end-start < minAcousticChars {
		return spans
	}

	// Count supported characters in the original coordinates. Skipping
	// tokens cannot improve the count simply by reducing the denominator.
	support := func(path []TokenSpan) (prefix, neighbour, ending int) {
		for i, sp := range path {
			if sp.MeanLogProb <= baseline || charMap[i] < 0 {
				continue
			}
			switch {
			case charMap[i] >= start:
				ending++
			case charMap[i] >= prev:
				neighbour++
			default:
				prefix++
			}
		}
		return
	}
	before, weak, tail := support(spans)
	if weak*2 >= start-prev || tail*2 >= end-start {
		return spans
	}
	cut := len(tokens)
	for cut > 0 && (charMap[cut-1] < 0 || charMap[cut-1] >= start) {
		cut--
	}
	retry, _, err := ViterbiAlign(em, tokens[:cut], blankID)
	if err != nil {
		return spans
	}
	after, recovered, _ := support(retry)
	if after >= before && recovered*2 >= start-prev && recovered > weak+tail {
		return retry
	}
	return spans
}

func speechCoverage(passages []AlignedPassage, greedy []GreedyPoint, audioDurationMS int64) ([]AudioGap, float64) {
	var gaps []AudioGap
	// Count only decoded characters inside actual playback intervals.
	// Silence between passages carries no evidence of extra narration.
	cursor := 0
	var last int64
	unmapped := 0
	recordGap := func(end int64) {
		first := cursor
		for cursor < len(greedy) && greedy[cursor].TimeMS < end {
			cursor++
		}
		if cursor > first {
			gaps = append(gaps, AudioGap{StartMS: last, EndMS: end, DecodedChars: cursor - first})
			unmapped += cursor - first
		}
	}
	for _, p := range passages {
		recordGap(p.StartMS)
		for cursor < len(greedy) && greedy[cursor].TimeMS < p.EndMS {
			cursor++
		}
		last = p.EndMS
	}
	recordGap(audioDurationMS)

	return gaps, float64(cursor-unmapped) / float64(max(1, cursor))
}

type slicedEmissions struct {
	em            *ctc.Emissions
	frameStartsMS []int64
	frameEndsMS   []int64
}

// sliceEmissions extracts a contiguous Emissions view covering [startMS, endMS) from ordered chunks,
// preserving per-frame timestamps from each originating chunk to avoid cross-chunk stride drift.
func sliceEmissions(chunks []*ctc.Emissions, startMS, endMS int64) *slicedEmissions {
	if len(chunks) == 0 || endMS <= startMS {
		return nil
	}
	var data []float32
	var frameStartsMS []int64
	var frameEndsMS []int64
	var actualStart int64 = -1
	var actualEnd int64
	sampleRate := chunks[0].SampleRate
	stride := chunks[0].StrideSamples
	vocab := chunks[0].Vocab
	totalFrames := 0

	first := sort.Search(len(chunks), func(i int) bool { return chunks[i].EndMS > startMS })
	for idx := first; idx < len(chunks) && chunks[idx].StartMS < endMS; idx++ {
		ch := chunks[idx]
		frameMS := ch.FrameDurationMS()
		f0 := 0
		if startMS > ch.StartMS {
			f0 = int(math.Floor(float64(startMS-ch.StartMS) / frameMS))
		}
		f1 := ch.Frames
		if endMS < ch.EndMS {
			f1 = int(math.Ceil(float64(endMS-ch.StartMS) / frameMS))
		}
		f0 = max(0, min(f0, ch.Frames))
		f1 = max(f0, min(f1, ch.Frames))
		// Exclude trailing boundary frames whose start >= ch.EndMS when a
		// contiguous/overlapping subsequent chunk follows, preventing duplicate
		// boundary frames (e.g. QuartzNet's +1 trailing frame).
		hasContiguousNext := idx+1 < len(chunks) && chunks[idx+1].StartMS <= ch.EndMS
		if hasContiguousNext {
			for f1 > f0 && ch.FrameStartMS(f1-1) >= ch.EndMS {
				f1--
			}
		}
		if f1 <= f0 {
			continue
		}
		if actualStart < 0 {
			actualStart = ch.FrameStartMS(f0)
		}
		data = append(data, ch.Data[f0*vocab:f1*vocab]...)
		for f := f0; f < f1; f++ {
			fs := ch.FrameStartMS(f)
			fe := ch.FrameEndMS(f)
			if hasContiguousNext && fe > ch.EndMS && ch.EndMS > fs {
				fe = ch.EndMS
			}
			frameStartsMS = append(frameStartsMS, fs)
			frameEndsMS = append(frameEndsMS, fe)
		}
		actualEnd = frameEndsMS[len(frameEndsMS)-1]
		totalFrames += f1 - f0
	}

	if totalFrames == 0 {
		return nil
	}
	return &slicedEmissions{
		em: &ctc.Emissions{
			StartMS:       actualStart,
			EndMS:         actualEnd,
			SampleRate:    sampleRate,
			StrideSamples: stride,
			Frames:        totalFrames,
			Vocab:         vocab,
			Data:          data,
		},
		frameStartsMS: frameStartsMS,
		frameEndsMS:   frameEndsMS,
	}
}

func hasExcessiveGap(words [][4]int64, maxGapMS int64) bool {
	for i := 1; i < len(words); i++ {
		if words[i][2]-words[i-1][3] > maxGapMS {
			return true
		}
	}
	return false
}

func greedyCharsInWindow(greedy []GreedyPoint, startMS, endMS int64) []rune {
	i := sort.Search(len(greedy), func(k int) bool {
		return greedy[k].TimeMS >= startMS
	})
	var buf []rune
	for k := i; k < len(greedy) && greedy[k].TimeMS <= endMS; k++ {
		buf = append(buf, greedy[k].Rune)
	}
	return buf
}

func passageNormText(book *epub.Book, p epub.Passage) []rune {
	if p.FirstWord >= p.LastWord {
		return nil
	}
	c0 := book.Words[p.FirstWord].FirstChar
	c1 := book.Words[p.LastWord-1].LastChar
	out := make([]rune, c1-c0)
	for i := c0; i < c1; i++ {
		out[i-c0] = book.NormChars[i].Rune
	}
	return out
}

// charSimilarity computes normalized rune-level LCS similarity in [0, 1].
func charSimilarity(a, b []rune) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	// Cap length for very long passages to keep O(n*m) tiny.
	if len(a) > 600 {
		a = a[:600]
	}
	if len(b) > 600 {
		b = b[:600]
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		ai := a[i-1]
		for j := 1; j <= len(b); j++ {
			if ai == b[j-1] {
				curr[j] = prev[j-1] + 1
			} else if prev[j] >= curr[j-1] {
				curr[j] = prev[j]
			} else {
				curr[j] = curr[j-1]
			}
		}
		prev, curr = curr, prev
		for j := range curr {
			curr[j] = 0
		}
	}
	lcs := prev[len(b)]
	return float64(lcs) / float64(max(len(a), len(b)))
}
