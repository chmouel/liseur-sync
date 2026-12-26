package alignment

import (
	"errors"
	"math"
	"slices"

	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
)

// ErrImpossibleAlignment indicates that the emission frames cannot produce the target CTC token sequence.
var ErrImpossibleAlignment = errors.New("impossible CTC alignment")

// TokenSpan is the aligned frame interval and acoustic score for one target token.
type TokenSpan struct {
	TokenID     int
	StartFrame  int     // inclusive frame index within the emissions slice
	EndFrame    int     // exclusive frame index within the emissions slice
	MeanLogProb float64 // mean frame log-probability across [StartFrame, EndFrame)
}

// ViterbiAlign computes the most likely monotonic CTC forced alignment of tokens
// against acoustic log-probabilities em (with blank token ID blankID).
//
// It implements standard interleaved blank/label states, stay/advance/skip-blank
// transitions, proper handling of repeated consecutive characters (requiring an
// intervening blank), rolling score buffers, and compact 1-byte-per-cell backtracking.
func ViterbiAlign(em *ctc.Emissions, tokens []int, blankID int) ([]TokenSpan, float64, error) {
	if em == nil || em.Frames == 0 || len(tokens) == 0 {
		return nil, 0, ErrImpossibleAlignment
	}
	T := em.Frames
	L := len(tokens)

	// Minimum frames required by CTC: each token needs 1 frame, plus 1 blank frame
	// between every pair of identical consecutive tokens.
	minFrames := L
	for i := 1; i < L; i++ {
		if tokens[i] == tokens[i-1] {
			minFrames++
		}
	}
	if T < minFrames {
		return nil, 0, ErrImpossibleAlignment
	}

	// Extended state sequence S of length U = 2*L + 1:
	//   even u = 2*k   -> blankID
	//   odd  u = 2*k+1 -> tokens[k]
	U := 2*L + 1
	states := make([]int, U)
	for i := 0; i < U; i++ {
		if i%2 == 0 {
			states[i] = blankID
		} else {
			states[i] = tokens[i/2]
		}
	}

	// Precompute skip-blank permission: state u can be reached from u-2 iff u >= 3,
	// u is odd (a label state), and states[u] != states[u-2].
	canSkip := make([]bool, U)
	for u := 3; u < U; u += 2 {
		if states[u] != states[u-2] {
			canSkip[u] = true
		}
	}

	negInf := float32(math.Inf(-1))
	prev := make([]float32, U)
	curr := make([]float32, U)
	for i := range prev {
		prev[i] = negInf
	}

	// Compact backtracking storage: 0 = stay (u), 1 = advance (u-1), 2 = skip-blank (u-2).
	// For bounded regions (~2000 chars, ~6000 frames), T*U <= 25M bytes (~25 MB).
	// If larger, use banded DP around the diagonal.
	const maxFullCells = 30_000_000
	useBand := int64(T)*int64(U) > maxFullCells
	bandHalf := U
	if useBand {
		bandHalf = max(600, U/5)
	}

	// Initialization at t = 0.
	row0 := em.Row(0)
	// At an outer edge, allow waiting through unrelated speech at half
	// the likelihood of the strongest class. A clear label still wins.
	edgeScore := func(row []float32) float32 {
		return max(row[blankID], slices.Max(row)-math.Ln2)
	}
	prev[0] = edgeScore(row0)
	if U > 1 {
		prev[1] = row0[states[1]]
	}

	var back []uint8
	var bandStarts []int
	var bandWidth int
	if !useBand {
		back = make([]uint8, T*U)
	} else {
		bandWidth = min(U, 2*bandHalf+1)
		back = make([]uint8, T*bandWidth)
		bandStarts = make([]int, T)
	}

	for t := 1; t < T; t++ {
		row := em.Row(t)
		uStart := 0
		uEnd := U
		if useBand {
			center := int(int64(t) * int64(U) / int64(T))
			uStart = max(0, center-bandHalf)
			uEnd = min(U, uStart+bandWidth)
			if uEnd-uStart < bandWidth {
				uStart = max(0, uEnd-bandWidth)
			}
			bandStarts[t] = uStart
		}

		for i := range curr {
			curr[i] = negInf
		}

		backRowOff := t * U
		if useBand {
			backRowOff = t * bandWidth
		}

		for u := uStart; u < uEnd; u++ {
			best := prev[u]
			move := uint8(0)

			if u > 0 && prev[u-1] > best {
				best = prev[u-1]
				move = 1
			}
			if canSkip[u] && prev[u-2] > best {
				best = prev[u-2]
				move = 2
			}
			if math.IsInf(float64(best), -1) {
				continue
			}
			score := row[states[u]]
			if u == 0 || u == U-1 {
				score = edgeScore(row)
			}
			curr[u] = best + score
			if !useBand {
				back[backRowOff+u] = move
			} else {
				back[backRowOff+(u-uStart)] = move
			}
		}

		prev, curr = curr, prev
	}

	// Terminal state at t = T-1: best of final blank (U-1) or final label (U-2).
	endState := U - 1
	bestScore := prev[U-1]
	if U >= 2 && prev[U-2] > bestScore {
		bestScore = prev[U-2]
		endState = U - 2
	}
	if math.IsInf(float64(bestScore), -1) || math.IsNaN(float64(bestScore)) {
		return nil, 0, ErrImpossibleAlignment
	}

	// Backtrack from t = T-1 down to t = 0.
	path := make([]int, T)
	u := endState
	for t := T - 1; t >= 0; t-- {
		path[t] = u
		if t == 0 {
			break
		}
		var move uint8
		if !useBand {
			move = back[t*U+u]
		} else {
			off := u - bandStarts[t]
			if off < 0 || off >= bandWidth {
				return nil, 0, ErrImpossibleAlignment
			}
			move = back[t*bandWidth+off]
		}
		u -= int(move)
		if u < 0 {
			return nil, 0, ErrImpossibleAlignment
		}
	}

	// Extract start/end frame and mean acoustic log-prob for each target token k (state 2*k+1).
	spans := make([]TokenSpan, L)
	for k := range spans {
		spans[k] = TokenSpan{
			TokenID:    tokens[k],
			StartFrame: -1,
			EndFrame:   -1,
		}
	}
	sumLP := make([]float64, L)
	cntLP := make([]int, L)

	for t, st := range path {
		if st%2 == 1 {
			k := st / 2
			if spans[k].StartFrame == -1 {
				spans[k].StartFrame = t
			}
			spans[k].EndFrame = t + 1
			sumLP[k] += float64(em.At(t, states[st]))
			cntLP[k]++
		}
	}

	for k := range spans {
		if spans[k].StartFrame == -1 {
			return nil, 0, ErrImpossibleAlignment
		}
		spans[k].MeanLogProb = sumLP[k] / float64(cntLP[k])
	}

	return spans, float64(bestScore) / float64(T), nil
}
