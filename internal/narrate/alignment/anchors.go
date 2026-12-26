package alignment

import (
	"math"
	"slices"
	"sort"

	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

// GreedyPoint is a single character from greedy CTC decoding with its absolute timestamp.
type GreedyPoint struct {
	Rune    rune
	TimeMS  int64
	EndMS   int64
	Frame   int
	ChunkID int
}

// Anchor links an audio timestamp to a character offset in Book.NormChars.
type Anchor struct {
	TimeMS    int64
	EndMS     int64
	BookChar  int
	GreedyIdx int
	ambiguous bool
}

// Region is a bounded audio-to-text alignment window derived from reliable anchors.
type Region struct {
	StartMS   int64
	EndMS     int64
	StartChar int // inclusive index into Book.NormChars
	EndChar   int // exclusive index into Book.NormChars
	Anchors   int // number of reliable anchors supporting this region
}

// NGramIndex indexes globally unique character n-grams in Book.NormText.
type NGramIndex struct {
	N       int
	bookLen int
	Table   map[string]int // ngram -> char offset, or -1 if non-unique
}

// BuildNGramIndex builds a unique character n-gram index over rune positions of normText.
func BuildNGramIndex(normText string, n int) *NGramIndex {
	runes := []rune(normText)
	if n <= 0 {
		n = chooseNGramSize(len(runes))
	}
	table := make(map[string]int, max(0, len(runes)-n+1))
	for i := 0; i+n <= len(runes); i++ {
		key := string(runes[i : i+n])
		if _, exists := table[key]; exists {
			table[key] = -1
		} else {
			table[key] = i
		}
	}
	return &NGramIndex{N: n, bookLen: len(runes), Table: table}
}

func chooseNGramSize(bookLen int) int {
	switch {
	case bookLen < 120:
		return 5
	case bookLen < 1000:
		return 6
	default:
		return 8
	}
}

// Lookup returns the unique book char offset for key, or (-1, false) if absent or repeated.
func (idx *NGramIndex) Lookup(key string) (int, bool) {
	pos, ok := idx.Table[key]
	if !ok || pos < 0 {
		return -1, false
	}
	return pos, true
}

// CountUniqueHits counts distinct unique book n-gram positions matched by greedyText.
func (idx *NGramIndex) CountUniqueHits(greedyText string) int {
	runes := []rune(greedyText)
	if len(runes) < idx.N {
		return 0
	}
	seen := make(map[int]struct{})
	for i := 0; i+idx.N <= len(runes); i++ {
		if pos, ok := idx.Lookup(string(runes[i : i+idx.N])); ok {
			seen[pos] = struct{}{}
		}
	}
	return len(seen)
}

// GreedyPointsFromChunks extracts a flat monotonic timeline of greedy decoded characters
// across ordered emission chunks.
func GreedyPointsFromChunks(chunks []*ctc.Emissions, vocab *ctc.Vocab) []GreedyPoint {
	var pts []GreedyPoint
	for ci, em := range chunks {
		chars := ctc.GreedyDecodeChars(em, vocab)
		for _, ch := range chars {
			pts = append(pts, GreedyPoint{
				Rune:    ch.Rune,
				TimeMS:  ch.StartMS,
				EndMS:   ch.EndMS,
				Frame:   ch.StartFrame,
				ChunkID: ci,
			})
		}
	}
	return pts
}

// FindAnchors discovers candidate unique n-gram matches between greedy CTC output
// and the EPUB, then filters outliers via monotonic LIS + piecewise RANSAC.
func FindAnchors(idx *NGramIndex, greedy []GreedyPoint) []Anchor {
	if idx == nil || len(greedy) < idx.N {
		return nil
	}
	runes := make([]rune, len(greedy))
	for i, p := range greedy {
		runes[i] = p.Rune
	}

	var raw []Anchor
	hits := make([]uint8, idx.bookLen)
	for i := 0; i+idx.N <= len(runes); i++ {
		if bookPos, ok := idx.Lookup(string(runes[i : i+idx.N])); ok {
			if hits[bookPos] < 2 {
				hits[bookPos]++
			}
			raw = append(raw, Anchor{
				TimeMS:    greedy[i].TimeMS,
				EndMS:     greedy[i+idx.N-1].EndMS,
				BookChar:  bookPos,
				GreedyIdx: i,
			})
		}
	}
	if len(raw) == 0 {
		return nil
	}

	// Step 1: Longest Increasing Subsequence on BookChar (ordered by TimeMS/GreedyIdx).
	// This immediately discards repeated trailers or spurious out-of-order hits.
	mono := monotonicChain(raw)
	for i, a := range mono {
		mono[i].ambiguous = hits[a.BookChar] > 1
	}
	if len(mono) <= 3 {
		return mono
	}

	// Step 2: Piecewise RANSAC outlier rejection to remove isolated collisions
	// that happen to be monotonic but sit far from the local narration rate.
	return piecewiseRANSAC(mono)
}

func monotonicChain(raw []Anchor) []Anchor {
	n := len(raw)
	if n == 0 {
		return nil
	}
	ends := make([]int, 0, n)   // BookChar values of LIS tails
	endIdx := make([]int, 0, n) // index into raw
	prev := make([]int, n)      // predecessor index in raw
	for i := range prev {
		prev[i] = -1
	}

	for i, a := range raw {
		k := sort.SearchInts(ends, a.BookChar)
		if k < len(ends) && ends[k] == a.BookChar {
			continue
		}
		if k > 0 {
			prev[i] = endIdx[k-1]
		}
		if k == len(ends) {
			ends = append(ends, a.BookChar)
			endIdx = append(endIdx, i)
		} else {
			ends[k] = a.BookChar
			endIdx[k] = i
		}
	}

	chain := make([]Anchor, len(endIdx))
	cur := endIdx[len(endIdx)-1]
	for i := len(chain) - 1; i >= 0; i-- {
		chain[i] = raw[cur]
		cur = prev[cur]
	}
	return chain
}

// piecewiseRANSAC applies deterministic RANSAC in sliding windows so tempo changes
// and skipped chapters are preserved while isolated false anchors are rejected.
func piecewiseRANSAC(mono []Anchor) []Anchor {
	const (
		minRateCharsPerSec = 2.0
		maxRateCharsPerSec = 45.0
		inlierTolChars     = 350.0
		windowSize         = 80
	)
	if len(mono) <= 4 {
		return mono
	}

	keep := make([]bool, len(mono))
	for start := 0; start < len(mono); start += windowSize / 2 {
		end := min(len(mono), start+windowSize)
		win := mono[start:end]
		if len(win) < 3 {
			for i := start; i < end; i++ {
				keep[i] = true
			}
			continue
		}
		bestInliers := fitWindowRANSAC(win, minRateCharsPerSec, maxRateCharsPerSec, inlierTolChars)
		for _, localIdx := range bestInliers {
			keep[start+localIdx] = true
		}
		if end == len(mono) {
			break
		}
	}

	out := make([]Anchor, 0, len(mono))
	for i, a := range mono {
		if keep[i] {
			out = append(out, a)
		}
	}
	return out
}

func fitWindowRANSAC(win []Anchor, minSlope, maxSlope, tol float64) []int {
	n := len(win)
	// Deterministic stride over pairs to avoid any randomness and bound runtime.
	step := max(1, n/24)
	var best []int

	for i := 0; i < n; i += step {
		for j := i + 1; j < n; j += step {
			dt := float64(win[j].TimeMS-win[i].TimeMS) / 1000.0
			if dt <= 0.1 {
				continue
			}
			slope := float64(win[j].BookChar-win[i].BookChar) / dt
			if slope < minSlope || slope > maxSlope {
				continue
			}
			intercept := float64(win[i].BookChar) - slope*(float64(win[i].TimeMS)/1000.0)
			var inliers []int
			for k := 0; k < n; k++ {
				pred := slope*(float64(win[k].TimeMS)/1000.0) + intercept
				if math.Abs(float64(win[k].BookChar)-pred) <= tol {
					inliers = append(inliers, k)
				}
			}
			if len(inliers) > len(best) {
				best = inliers
			}
		}
	}
	if len(best) == 0 {
		// Fallback: keep all points in this small window if no pair had dt > 0.1s.
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return all
	}
	return best
}

// BuildRegions partitions reliable anchors into bounded alignment regions targeting
// targetChars (~2,000) normalized characters per region, splitting cleanly at
// discontinuities (skipped passages or extra spoken content).
func BuildRegions(book *epub.Book, anchors []Anchor, audioDurationMS int64, targetChars int) []Region {
	if len(anchors) == 0 || len(book.NormChars) == 0 {
		return nil
	}
	if targetChars <= 0 {
		targetChars = 2000
	}

	// First split anchors into continuous segments whenever there is a large
	// mismatch between elapsed time and book character jump (e.g. skipped chapter
	// or long narrator digression).
	type segment struct {
		anchors []Anchor
	}
	var segs []segment
	segStart := 0
	for i := 1; i < len(anchors); i++ {
		dtSec := float64(anchors[i].TimeMS-anchors[i-1].TimeMS) / 1000.0
		dc := float64(anchors[i].BookChar - anchors[i-1].BookChar)
		// Expected narration is ~8-22 chars/sec. Flag a discontinuity if there's a big jump
		// with implausible rate (< 1.5 chars/s over >15s or > 50 chars/s with >400 chars jump).
		isBreak := false
		if dtSec > 15.0 && dc/dtSec < 1.5 {
			isBreak = true
		}
		if dc > 400 && (dtSec <= 0.1 || dc/dtSec > 50.0) {
			isBreak = true
		}
		if isBreak {
			segs = append(segs, segment{anchors: anchors[segStart:i]})
			segStart = i
		}
	}
	segs = append(segs, segment{anchors: anchors[segStart:]})

	// Estimate average speaking rate (chars/sec) across anchors for boundary extrapolation.
	avgRate := estimateSpeakingRate(anchors)
	const edgeMarginMS = int64(300)

	// Both sides of an interior cut must use the same boundary. A word larger
	// than a window cannot be aligned whole, so keep the anchor's position.
	regionBoundary := func(c int) int {
		start := snapToWordStart(book, c)
		if snapToWordEnd(book, c)-start > targetChars {
			return c
		}
		return start
	}

	var regions []Region
	for segIdx, seg := range segs {
		a := seg.anchors
		if len(a) == 0 {
			continue
		}
		var prevSegEndChar int
		var prevSegEndMS int64
		hasPrevSeg := segIdx > 0 && len(regions) > 0
		if hasPrevSeg {
			prevSegEndChar = regions[len(regions)-1].EndChar
			prevSegEndMS = regions[len(regions)-1].EndMS
		}
		hasNextSeg := segIdx+1 < len(segs) && len(segs[segIdx+1].anchors) > 0
		nextSegStartChar := len(book.NormChars)
		nextSegStartMS := audioDurationMS
		if hasNextSeg {
			nextA := segs[segIdx+1].anchors[0]
			nextSegStartChar = regionBoundary(nextA.BookChar)
			prefixMS := int64(math.Round(float64(nextA.BookChar-nextSegStartChar) / avgRate * 1000))
			nextSegStartMS = min(audioDurationMS, max(0, nextA.TimeMS-prefixMS))
		}

		// Partition this continuous segment into ~targetChars sub-regions.
		i := 0
		for i < len(a) {
			j := i
			for j+1 < len(a) && a[j+1].BookChar-a[i].BookChar < targetChars {
				j++
			}
			// Snap region start/end to word boundaries and extend slightly to cover
			// leading/trailing words before the first/after the last anchor in the segment.
			startChar := a[i].BookChar
			endChar := a[j].BookChar + 8 // include the n-gram itself
			startMS := a[i].TimeMS
			endMS := max(a[j].EndMS, a[j].TimeMS+int64(math.Round(8.0/avgRate*1000.0)))

			if i == 0 {
				// Extrapolate backward to cover passage/chapter start before first anchor,
				// bounded by the previous segment so breaks don't steal/overlap audio.
				minStartChar := 0
				minStartMS := int64(0)
				if hasPrevSeg {
					minStartChar = prevSegEndChar
					minStartMS = prevSegEndMS
				}
				availLead := startChar - minStartChar
				maxLeadChars := 300
				if hasPrevSeg {
					timeBudget := int(math.Floor(float64(max(0, startMS-minStartMS)) / 1000.0 * avgRate))
					maxLeadChars = min(maxLeadChars, timeBudget)
				}
				if availLead > 0 && maxLeadChars > 0 {
					leadChars := min(availLead, maxLeadChars)
					cand := startChar - leadChars
					if cand > minStartChar {
						if snapped := snapToPassageStart(book, cand); snapped >= minStartChar && (!hasPrevSeg || startChar-snapped <= maxLeadChars) {
							cand = snapped
						} else if ws := snapToWordStart(book, cand); ws >= minStartChar && (!hasPrevSeg || startChar-ws <= maxLeadChars) {
							cand = ws
						} else if we := snapToWordEnd(book, cand); we <= snapToWordStart(book, startChar) && we >= minStartChar {
							cand = we
						} else {
							cand = max(minStartChar, snapToWordStart(book, startChar))
						}
					}
					if cand < minStartChar {
						cand = minStartChar
					}
					leadChars = max(0, startChar-cand)
					leadMS := int64(math.Round(float64(leadChars)/avgRate*1000.0)) + edgeMarginMS
					startChar = cand
					startMS = max(minStartMS, startMS-leadMS)
				} else {
					snapped := max(minStartChar, snapToWordStart(book, startChar))
					leadChars := max(0, startChar-snapped)
					leadMS := int64(math.Round(float64(leadChars)/avgRate*1000.0)) + edgeMarginMS
					startChar = snapped
					startMS = max(minStartMS, startMS-leadMS)
				}
			} else {
				snapped := regionBoundary(startChar)
				leadChars := max(0, startChar-snapped)
				leadMS := int64(math.Round(float64(leadChars)/avgRate*1000.0)) + edgeMarginMS
				startChar = snapped
				startMS = max(0, startMS-leadMS)
			}

			if j == len(a)-1 {
				// Extrapolate forward to cover trailing text after last anchor,
				// bounded by the next segment so breaks don't steal opening text/audio.
				maxEndChar := nextSegStartChar
				maxEndMS := nextSegStartMS
				if endChar > maxEndChar {
					if maxEndChar > startChar {
						endChar = maxEndChar
					} else {
						endChar = min(len(book.NormChars), snapToWordEnd(book, a[j].BookChar+7))
					}
				}
				remChars := maxEndChar - endChar
				maxTrailChars := 300
				if hasNextSeg {
					timeBudget := int(math.Floor(float64(max(0, maxEndMS-endMS)) / 1000.0 * avgRate))
					maxTrailChars = min(maxTrailChars, timeBudget)
				}
				if remChars > 0 && maxTrailChars > 0 {
					trailChars := min(remChars, maxTrailChars)
					cand := endChar + trailChars
					if cand < maxEndChar {
						if snapped := snapToPassageEnd(book, cand); snapped <= maxEndChar && (!hasNextSeg || snapped-endChar <= maxTrailChars) {
							cand = snapped
						} else if ws := snapToWordStart(book, cand); ws > endChar {
							cand = ws
						} else if we := snapToWordEnd(book, endChar-1); we <= maxEndChar && we > endChar {
							cand = we
						} else {
							cand = endChar
						}
					}
					if cand > maxEndChar {
						cand = maxEndChar
					}
					trailChars = max(0, cand-endChar)
					trailMS := int64(math.Round(float64(trailChars)/avgRate*1000.0)) + edgeMarginMS
					endChar = cand
					endMS = min(maxEndMS, endMS+trailMS)
				} else {
					if endChar < maxEndChar && endChar > 0 {
						if we := snapToWordEnd(book, endChar-1); we <= maxEndChar && we > endChar {
							endChar = we
						}
					}
					endChar = min(len(book.NormChars), endChar)
					endMS = min(maxEndMS, endMS+edgeMarginMS)
				}
			} else {
				endChar = regionBoundary(a[j+1].BookChar)
				endMS = min(audioDurationMS, a[j+1].TimeMS+edgeMarginMS)
			}

			// Sparse anchors and passage extrapolation can span many windows.
			// Allow room for word snapping, but never exceed twice the target.
			for (endChar-startChar)/2 >= targetChars && endMS > startMS {
				cut := regionBoundary(startChar + targetChars)
				cutMS := startMS + (endMS-startMS)*int64(cut-startChar)/int64(endChar-startChar)
				first := i
				for i <= j && a[i].BookChar < cut {
					i++
				}
				regions = append(regions, Region{
					StartMS:   startMS,
					EndMS:     cutMS,
					StartChar: startChar,
					EndChar:   cut,
					Anchors:   i - first,
				})
				startChar, startMS = cut, cutMS
			}
			if endChar > startChar && endMS > startMS {
				regions = append(regions, Region{
					StartMS:   startMS,
					EndMS:     endMS,
					StartChar: startChar,
					EndChar:   endChar,
					Anchors:   j - i + 1,
				})
			}
			i = j + 1
		}
	}

	// Ensure regions are strictly non-overlapping in BookChar and drop degenerate regions.
	filtered := regions[:0]
	for _, r := range regions {
		if len(filtered) > 0 {
			prev := filtered[len(filtered)-1]
			if r.StartChar < prev.EndChar {
				r.StartChar = prev.EndChar
				if r.StartMS < prev.EndMS {
					targetStartMS := max(int64(0), prev.EndMS-edgeMarginMS)
					if targetStartMS > r.StartMS && targetStartMS < r.EndMS {
						r.StartMS = targetStartMS
					}
				}
			}
		}
		if r.EndChar > r.StartChar && r.EndMS > r.StartMS {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func estimateSpeakingRate(anchors []Anchor) float64 {
	if len(anchors) < 2 {
		return 14.0
	}
	dt := float64(anchors[len(anchors)-1].TimeMS-anchors[0].TimeMS) / 1000.0
	// Printed additions and omissions must not change the estimated pace
	// at the edges of an otherwise identical recording.
	dc := float64(anchors[len(anchors)-1].GreedyIdx - anchors[0].GreedyIdx)
	if dc == 0 {
		dc = float64(anchors[len(anchors)-1].BookChar - anchors[0].BookChar)
	}
	if dt <= 0.5 || dc <= 10 {
		return 14.0
	}
	r := dc / dt
	if r < 4.0 {
		return 4.0
	}
	if r > 30.0 {
		return 30.0
	}
	return r
}

func snapToWordStart(book *epub.Book, charIdx int) int {
	if charIdx <= 0 || charIdx >= len(book.NormChars) {
		return max(0, min(charIdx, len(book.NormChars)))
	}
	wIdx := book.NormChars[charIdx].WordIdx
	return book.Words[wIdx].FirstChar
}

func snapToWordEnd(book *epub.Book, charIdx int) int {
	if charIdx <= 0 || charIdx >= len(book.NormChars) {
		return max(0, min(charIdx, len(book.NormChars)))
	}
	wIdx := book.NormChars[charIdx].WordIdx
	return book.Words[wIdx].LastChar
}

func snapToPassageStart(book *epub.Book, charIdx int) int {
	if charIdx <= 0 || charIdx >= len(book.NormChars) {
		return max(0, min(charIdx, len(book.NormChars)))
	}
	pIdx := book.NormChars[charIdx].PassageIdx
	firstWord := book.Passages[pIdx].FirstWord
	return book.Words[firstWord].FirstChar
}

func snapToPassageEnd(book *epub.Book, charIdx int) int {
	if charIdx <= 0 || charIdx >= len(book.NormChars) {
		return max(0, min(charIdx, len(book.NormChars)))
	}
	pIdx := book.NormChars[charIdx].PassageIdx
	lastWord := book.Passages[pIdx].LastWord - 1
	return book.Words[lastWord].LastChar
}

// A cross-passage hit can join extra narration to the next sentence.
// Keep it for coarse localisation if either passage lacks its own hit.
func passageAnchors(book *epub.Book, anchors []Anchor, n int) []Anchor {
	passages := func(a Anchor) (int, int) {
		return book.NormChars[a.BookChar].PassageIdx, book.NormChars[a.BookChar+n-1].PassageIdx
	}
	local := make([]bool, len(book.Passages))
	for _, a := range anchors {
		first, last := passages(a)
		if !a.ambiguous && first == last {
			local[first] = true
		}
	}
	return slices.DeleteFunc(anchors, func(a Anchor) bool {
		first, last := passages(a)
		return first != last && local[first] && local[last]
	})
}

// splitAtPassageEdges protects both sides of a discontinuity. Two cuts at
// the same text offset can enclose extra audio; cuts at the same time can
// enclose unspoken text. Neither interval needs a forced path.
func splitAtPassageEdges(book *epub.Book, regions []Region, anchors []Anchor, greedy []GreedyPoint, n int) []Region {
	var out []Region
	for _, reg := range regions {
		cut := func(c int, ms int64) {
			if c < reg.StartChar || c > reg.EndChar || ms < reg.StartMS || ms > reg.EndMS {
				return
			}
			if c > reg.StartChar && ms > reg.StartMS {
				out = append(out, Region{StartChar: reg.StartChar, EndChar: c, StartMS: reg.StartMS, EndMS: ms})
			}
			reg.StartChar, reg.StartMS = c, ms
		}
		for len(anchors) > 0 && anchors[0].BookChar < reg.StartChar {
			anchors = anchors[1:]
		}
		for len(anchors) > 0 && anchors[0].BookChar < reg.EndChar {
			p := book.Passages[book.NormChars[anchors[0].BookChar].PassageIdx]
			start := book.Words[p.FirstWord].FirstChar
			end := book.Words[p.LastWord-1].LastChar
			var first, last *Anchor
			for len(anchors) > 0 && anchors[0].BookChar < min(end, reg.EndChar) {
				a := &anchors[0]
				anchors = anchors[1:]
				if a.ambiguous || a.BookChar+n > min(end, reg.EndChar) {
					continue
				}
				if first == nil {
					first = a
				}
				last = a
			}
			// Require two non-overlapping hits, unique in both streams,
			// agreeing on the approximate amount of intervening speech.
			if first == nil {
				continue
			}
			dc, dg := last.BookChar-first.BookChar, last.GreedyIdx-first.GreedyIdx
			if dc < n || dg < n || dg*2 < dc || dc*2 < dg {
				continue
			}
			// A noisy edge can still be located if the expected boundary
			// falls near a pause longer than two local character intervals.
			minPause := 2 * (last.TimeMS - first.TimeMS) / int64(dg)
			limit := min(dc, 3*n)
			if prefix := first.BookChar - start; prefix == 0 {
				cut(start, first.TimeMS)
			} else if prefix <= limit {
				expected := first.GreedyIdx - prefix
				i := nearbyPause(greedy, expected, max(2, prefix/4), minPause)
				if i > 0 && i <= first.GreedyIdx {
					cut(start, greedy[i].TimeMS-min(40, minPause/2))
				}
			}
			if suffix := end - last.BookChar - n; suffix == 0 {
				cut(end, greedy[last.GreedyIdx+n-1].EndMS)
			} else if suffix <= limit {
				expected := last.GreedyIdx + n + suffix
				i := nearbyPause(greedy, expected, max(2, suffix/4), minPause)
				if i >= last.GreedyIdx+n {
					cut(end, greedy[i-1].EndMS+min(40, minPause/2))
				}
			}
		}
		cut(reg.EndChar, reg.EndMS)
	}
	return out
}

// nearbyPause returns the index of the first character after the longest
// qualifying gap, or -1 if the timing evidence is inconclusive.
func nearbyPause(greedy []GreedyPoint, expected, radius int, minGap int64) int {
	best := -1
	for i := max(1, expected-radius); i <= min(len(greedy)-1, expected+radius); i++ {
		if gap := greedy[i].TimeMS - greedy[i-1].EndMS; gap > minGap {
			minGap, best = gap, i
		}
	}
	return best
}
