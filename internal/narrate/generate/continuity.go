package generate

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func pauseMS(prev, next clip) int {
	if prev.chapter != next.chapter {
		return 2000
	}
	if prev.sceneMS > 0 || next.sceneMS > 0 {
		return 0
	}
	end := strings.TrimRight(strings.TrimSpace(prev.text), "»”’\"'）)]」』")
	last, _ := utf8.DecodeLastRuneInString(end)
	switch {
	case last == '…' || strings.HasSuffix(end, "..."):
		return 650
	case last == '—' || last == '–':
		return 80
	case prev.paragraph != next.paragraph:
		if prev.speaker != "narrator" && next.speaker != "narrator" && prev.speaker != next.speaker {
			return 160
		}
		return 320
	case strings.ContainsRune(".!?。！？", last):
		return 220
	case prev.speaker != next.speaker || strings.ContainsRune(",;:，；：", last):
		return 120
	default:
		return 60
	}
}

func direction(prev, part clip) string {
	var cue string
	switch part.delivery {
	case "calm", "tense", "brisk", "somber", "warm", "hushed":
		cue = " Keep the scene's delivery " + part.delivery + "."
	}
	switch {
	case prev.chapter != part.chapter:
		return cue + " Begin a new chapter."
	case prev.sceneMS > 0:
		return cue + " Begin a new scene."
	case prev.speaker != part.speaker:
		return cue + " Join the ongoing dialogue naturally without a fresh introduction."
	case prev.paragraph == part.paragraph && pauseMS(prev, part) < 220:
		return cue + " Continue mid-sentence without restarting the cadence."
	default:
		return cue + " Continue the narration with consistent voice and pacing."
	}
}

const activityThreshold = 16
const noiseFloor = 8

type measurements struct {
	lead, tail        int // quiet bytes retained at the edges
	longGap, mismatch bool
	level, pace       float64
}

type take struct {
	pcm []byte
	measurements
}

var errTranscript = errors.New("provider speech transcript differs substantially from the passage")

// Tokens with no speakable number content that providers may add or drop
// between number words ("one hundred and eighty", « vingt-et-un »).
var skipTokens = map[string]bool{"and": true, "et": true, "point": true, "virgule": true}

// Additive number words in English and French, by decimal position. A unit
// may not repeat inside one number ("one two" is two numbers, "twenty three"
// is one), so ones and tens track whether the running number filled them.
// "vingt" is a group below: it takes twenty on its own, but multiplies a
// small unit in front of it ("quatre-vingts" is 4×20).
var onesUnits = map[string]uint64{
	"zero": 0, "oh": 0, "zéro": 0,
	"one": 1, "un": 1, "une": 1,
	"two": 2, "deux": 2,
	"three": 3, "trois": 3,
	"four": 4, "quatre": 4,
	"five": 5, "cinq": 5,
	"six":   6,
	"seven": 7, "sept": 7,
	"eight": 8, "huit": 8,
	"nine": 9, "neuf": 9,
}

var teenUnits = map[string]uint64{
	"ten": 10, "dix": 10,
	"eleven": 11, "onze": 11,
	"twelve": 12, "douze": 12,
	"thirteen": 13, "treize": 13,
	"fourteen": 14, "quatorze": 14,
	"fifteen": 15, "quinze": 15,
	"sixteen": 16, "seize": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19,
}

var tensUnits = map[string]uint64{
	"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50,
	"sixty": 60, "soixante": 60,
	"seventy": 70, "septante": 70,
	"eighty": 80, "huitante": 80,
	"ninety": 90, "nonante": 90,
}

// Group multipliers: "three hundred" flushes 3×100 into the running total.
// With no unit in front ("cent", "mille") the implicit one applies.
var numberGroups = map[string]uint64{
	"hundred": 100, "cent": 100, "cents": 100,
	"thousand": 1000, "thousands": 1000, "mille": 1000,
	"million": 1_000_000, "millions": 1_000_000,
	"billion": 1_000_000_000, "billions": 1_000_000_000,
	"milliard": 1_000_000_000, "milliards": 1_000_000_000,
	"vingt": 20, "vingts": 20,
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// Collapse English and French number words and digit runs into a single
// canonical "#value" atom so a provider spelling "1888" out as
// "one thousand eight hundred eighty-eight" compares equal to the digits.
func canonicalNumbers(tokens []string) []string {
	// Merge adjacent digit tokens ("1", "000" from "1,000" or "1 000").
	var merged []string
	var digits strings.Builder
	flushDigits := func() {
		if digits.Len() == 0 {
			return
		}
		if n, err := strconv.ParseUint(digits.String(), 10, 64); err == nil {
			merged = append(merged, "#"+strconv.FormatUint(n, 10))
		} else {
			merged = append(merged, digits.String())
		}
		digits.Reset()
	}
	for _, t := range tokens {
		if isDigits(t) {
			digits.WriteString(t)
			continue
		}
		flushDigits()
		merged = append(merged, t)
	}
	flushDigits()

	var out []string
	var cur, total uint64
	var onesFilled, tensFilled, inRun bool
	flush := func() {
		if inRun {
			out = append(out, "#"+strconv.FormatUint(total+cur, 10))
		}
		cur, total, onesFilled, tensFilled, inRun = 0, 0, false, false, false
	}
	for _, t := range merged {
		switch {
		case strings.HasPrefix(t, "#"):
			flush()
			out = append(out, t)
		case skipTokens[t]:
		default:
			if v, ok := onesUnits[t]; ok {
				if onesFilled {
					flush()
				}
				cur += v
				onesFilled = true
			} else if v, ok := teenUnits[t]; ok {
				// "soixante-dix" is one number: a teen may extend a French
				// sixty already on the accumulator, and it leaves the ones
				// slot free for "soixante-dix-huit".
				merge := !onesFilled && (!tensFilled || total+cur >= 60)
				if !merge {
					flush()
				}
				cur += v
				onesFilled, tensFilled = true, true
				if total+cur >= 70 {
					onesFilled = false
				}
			} else if v, ok := tensUnits[t]; ok {
				if tensFilled {
					flush()
				}
				cur += v
				tensFilled = true
			} else if mult, ok := numberGroups[t]; ok {
				unit := cur
				if unit == 0 {
					unit = 1
				}
				total += unit * mult
				cur = 0
				onesFilled, tensFilled = false, false
			} else {
				flush()
				out = append(out, t)
				continue
			}
			inRun = true
		}
	}
	flush()
	return out
}

// Retry only clear omissions and repetitions. Spelling, numbers and
// punctuation can legitimately differ in a provider's transcript.
func checkTranscript(text, spoken string) (bool, error) {
	spoken = strings.TrimSpace(spoken)
	if spoken == "" {
		return false, nil
	}
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
		})
	}
	rawText, rawSpoken := words(text), words(spoken)
	mismatch := !slices.Equal(rawText, rawSpoken)
	want, got := canonicalNumbers(rawText), canonicalNumbers(rawSpoken)
	n, m := len(want), len(got)
	if slices.Equal(want, got) {
		return mismatch, nil
	}
	// A cut can fall inside a word or a passage without spaces.
	if (len(spoken)*2 < len(text) && strings.HasPrefix(strings.TrimSpace(text), spoken)) ||
		m > max(2*n, n+4) ||
		(m > 0 && m < n && (m*2 < n || n-m >= 3) && slices.Equal(want[:m], got)) ||
		(n >= 2 && m == 2*n && slices.Equal(want, got[:n]) && slices.Equal(want, got[n:])) {
		return false, errTranscript
	}
	return mismatch, nil
}

func inspect(ctx context.Context, wav []byte, rec recording) (take, error) {
	mismatch, err := checkTranscript(rec.Request.Text, rec.Transcript)
	if err != nil {
		return take{}, err
	}
	finalizeWAV(wav)
	pcm, err := decode(ctx, wav)
	if err != nil {
		return take{}, err
	}
	audio, err := measure(pcm, rec.Request.Text)
	audio.mismatch = mismatch
	return audio, err
}

func measure(pcm []byte, text string) (take, error) {
	if len(pcm) < bytesPerMS || len(pcm)%2 != 0 {
		return take{}, errInvalidWAV
	}
	first, last, longest := -1, 0, 0
	var energy, peak float64
	for pos := 0; pos < len(pcm); pos += 2 {
		sample := float64(int16(binary.LittleEndian.Uint16(pcm[pos:])))
		energy += sample * sample
		if a := math.Abs(sample); a > peak {
			peak = a
		}
		if math.Abs(sample) <= activityThreshold {
			continue
		}
		if first < 0 {
			first = pos
		} else {
			longest = max(longest, pos-last)
		}
		last = pos + 2
	}
	// Quantization noise (say, alternating -1 and +1) has nonzero energy but
	// no speakable content. Reject it like silence; a quiet take that still
	// peaks above the noise floor is left alone.
	if energy == 0 || (first < 0 && peak <= noiseFloor) {
		return take{}, errInvalidWAV
	}
	// A very quiet take has no reliable edges. Leave it intact.
	if first < 0 {
		first, last = 0, len(pcm)
	}
	const guard = 25 * bytesPerMS
	start, end := max(0, first-guard), min(len(pcm), last+guard)
	m := measurements{
		lead: first - start, tail: end - last, longGap: longest >= 2000*bytesPerMS,
		level: math.Sqrt(energy / float64((last-first)/2)),
	}
	if count := utf8.RuneCountInString(strings.TrimSpace(text)); count >= 40 {
		m.pace = float64(count) / float64(last-first)
	}
	return take{pcm[start:end], m}, nil
}

func (m measurements) warning(prev measurements) string {
	switch {
	case m.longGap:
		return "long silence inside recording"
	case m.mismatch:
		return "check speech transcript"
	case prev.level > 0 && m.level > 0 && (m.level > 4*prev.level || prev.level > 4*m.level):
		return "large change in volume"
	case prev.pace > 0 && m.pace > 0 && (m.pace > 2*prev.pace || prev.pace > 2*m.pace):
		return "large change in speaking rate"
	}
	return ""
}
