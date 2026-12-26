package ctc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

// Emissions stores per-frame log-probabilities over the CTC vocabulary.
// Data is laid out in row-major order: frame t, class c is at Data[t*Vocab + c].
type Emissions struct {
	StartMS       int64
	EndMS         int64
	SampleRate    int
	StrideSamples int
	Frames        int
	Vocab         int
	Data          []float32
}

// FrameDurationMS returns the duration of one emission frame in milliseconds.
func (e *Emissions) FrameDurationMS() float64 {
	if e.SampleRate <= 0 || e.StrideSamples <= 0 {
		return 20.0
	}
	return float64(e.StrideSamples) * 1000.0 / float64(e.SampleRate)
}

// FrameStartMS returns the absolute start time in milliseconds of frame index f.
func (e *Emissions) FrameStartMS(f int) int64 {
	return e.StartMS + int64(math.Round(float64(f)*e.FrameDurationMS()))
}

// FrameEndMS returns the absolute end time in milliseconds of frame index f (exclusive).
func (e *Emissions) FrameEndMS(f int) int64 {
	return e.StartMS + int64(math.Round(float64(f+1)*e.FrameDurationMS()))
}

// At returns the log-probability at frame t, class c.
func (e *Emissions) At(t, c int) float32 {
	return e.Data[t*e.Vocab+c]
}

// Row returns the slice of log-probabilities for frame t.
func (e *Emissions) Row(t int) []float32 {
	off := t * e.Vocab
	return e.Data[off : off+e.Vocab]
}

// LogSoftmaxInPlace converts raw logits [frames * vocab] into log-probabilities in place.
func LogSoftmaxInPlace(logits []float32, frames, vocab int) {
	for t := 0; t < frames; t++ {
		row := logits[t*vocab : (t+1)*vocab]
		maxVal := row[0]
		for _, v := range row[1:] {
			if v > maxVal {
				maxVal = v
			}
		}
		var sum float64
		for _, v := range row {
			sum += math.Exp(float64(v - maxVal))
		}
		logSum := float64(maxVal) + math.Log(sum)
		for i, v := range row {
			row[i] = float32(float64(v) - logSum)
		}
	}
}

// GreedyChar is a decoded non-space character span from greedy CTC decoding.
type GreedyChar struct {
	Rune       rune
	StartFrame int
	EndFrame   int // exclusive
	StartMS    int64
	EndMS      int64
	Confidence float64
}

// GreedyWord is a word decoded from greedy CTC output (split on ▁ space tokens or silence gaps).
type GreedyWord struct {
	Text       string  `json:"text"`
	StartMS    int64   `json:"start_ms"`
	EndMS      int64   `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}

// GreedyDecodeChars performs standard CTC greedy decoding (argmax per frame,
// collapse consecutive duplicates, drop blank, special, and word-space tokens).
func GreedyDecodeChars(em *Emissions, vocab *Vocab) []GreedyChar {
	if em == nil || em.Frames == 0 || vocab == nil {
		return nil
	}
	var out []GreedyChar
	prevID := -1
	for t := 0; t < em.Frames; t++ {
		row := em.Row(t)
		bestID := 0
		bestLP := row[0]
		for c := 1; c < len(row); c++ {
			if row[c] > bestLP {
				bestLP = row[c]
				bestID = c
			}
		}
		if bestID == prevID {
			if len(out) > 0 && !vocab.IsSpecial(bestID) && !vocab.IsSpace(bestID) {
				last := &out[len(out)-1]
				if last.EndFrame == t {
					last.EndFrame = t + 1
					last.EndMS = em.FrameEndMS(t)
					p := math.Exp(float64(bestLP))
					if p > last.Confidence {
						last.Confidence = p
					}
				}
			}
			continue
		}
		prevID = bestID
		if vocab.IsSpecial(bestID) || vocab.IsSpace(bestID) {
			continue
		}
		r := []rune(vocab.IDToToken[bestID])[0]
		out = append(out, GreedyChar{
			Rune:       r,
			StartFrame: t,
			EndFrame:   t + 1,
			StartMS:    em.FrameStartMS(t),
			EndMS:      em.FrameEndMS(t),
			Confidence: math.Exp(float64(bestLP)),
		})
	}
	return out
}

// GreedyDecodeString returns the concatenated non-space character string from greedy CTC decoding.
func GreedyDecodeString(em *Emissions, vocab *Vocab) string {
	chars := GreedyDecodeChars(em, vocab)
	runes := make([]rune, len(chars))
	for i, c := range chars {
		runes[i] = c.Rune
	}
	return string(runes)
}

// GreedyDecodeWords decodes word tokens using QuartzNet's explicit ▁ space token
// (as well as silence gaps >= gapFrames).
func GreedyDecodeWords(em *Emissions, vocab *Vocab, gapFrames int) []GreedyWord {
	if em == nil || em.Frames == 0 || vocab == nil {
		return nil
	}
	if gapFrames < 1 {
		gapFrames = 8
	}
	var words []GreedyWord
	var buf []rune
	var startMS, endMS int64
	lastCharFrame := -1
	var confSum float64
	confCount := 0
	prevID := -1

	flush := func() {
		if len(buf) == 0 {
			return
		}
		end := endMS
		if end <= startMS {
			end = startMS + 1
		}
		words = append(words, GreedyWord{
			Text:       string(buf),
			StartMS:    startMS,
			EndMS:      end,
			Confidence: math.Round((confSum/float64(confCount))*1000) / 1000,
		})
		buf = buf[:0]
		confSum = 0
		confCount = 0
	}

	for t := 0; t < em.Frames; t++ {
		row := em.Row(t)
		bestID := 0
		bestLP := row[0]
		for c := 1; c < len(row); c++ {
			if row[c] > bestLP {
				bestLP = row[c]
				bestID = c
			}
		}
		if bestID == prevID {
			if len(buf) > 0 && !vocab.IsSpecial(bestID) && !vocab.IsSpace(bestID) {
				endMS = em.FrameEndMS(t)
				lastCharFrame = t
			}
			continue
		}
		prevID = bestID
		if vocab.IsSpace(bestID) {
			flush()
			continue
		}
		if vocab.IsSpecial(bestID) {
			continue
		}
		if len(buf) > 0 && lastCharFrame >= 0 && t-lastCharFrame >= gapFrames {
			flush()
		}
		if len(buf) == 0 {
			startMS = em.FrameStartMS(t)
		}
		r := []rune(vocab.IDToToken[bestID])[0]
		buf = append(buf, r)
		endMS = em.FrameEndMS(t)
		lastCharFrame = t
		confSum += math.Exp(float64(bestLP))
		confCount++
	}
	flush()
	return words
}

const emissionMagic = "LTEM0001"

// WriteEmissions writes an Emissions chunk to a binary file atomically via a temp file.
func WriteEmissions(path string, em *Emissions) error {
	if em == nil {
		return errors.New("nil emissions")
	}
	if len(em.Data) != em.Frames*em.Vocab {
		return fmt.Errorf("emissions data length %d != frames*vocab (%d*%d)", len(em.Data), em.Frames, em.Vocab)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if f != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write([]byte(emissionMagic)); err != nil {
		return err
	}
	hdr := struct {
		StartMS       int64
		EndMS         int64
		SampleRate    int32
		StrideSamples int32
		Frames        int32
		Vocab         int32
	}{
		StartMS:       em.StartMS,
		EndMS:         em.EndMS,
		SampleRate:    int32(em.SampleRate),
		StrideSamples: int32(em.StrideSamples),
		Frames:        int32(em.Frames),
		Vocab:         int32(em.Vocab),
	}
	if err := binary.Write(f, binary.LittleEndian, &hdr); err != nil {
		return err
	}
	if len(em.Data) > 0 {
		raw := make([]byte, len(em.Data)*4)
		for i, v := range em.Data {
			binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
		}
		if _, err := f.Write(raw); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	f = nil
	return os.Rename(tmp, path)
}

// ReadEmissions reads an Emissions chunk from disk.
func ReadEmissions(path string) (*Emissions, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	magic := make([]byte, len(emissionMagic))
	if _, err := io.ReadFull(f, magic); err != nil {
		return nil, err
	}
	if string(magic) != emissionMagic {
		return nil, fmt.Errorf("invalid emissions magic %q", string(magic))
	}
	var hdr struct {
		StartMS       int64
		EndMS         int64
		SampleRate    int32
		StrideSamples int32
		Frames        int32
		Vocab         int32
	}
	if err := binary.Read(f, binary.LittleEndian, &hdr); err != nil {
		return nil, err
	}
	if hdr.Frames < 0 || hdr.Vocab <= 0 || hdr.SampleRate <= 0 || hdr.StrideSamples <= 0 {
		return nil, fmt.Errorf("corrupt emissions header")
	}
	n := int(hdr.Frames) * int(hdr.Vocab)
	raw := make([]byte, n*4)
	if _, err := io.ReadFull(f, raw); err != nil {
		return nil, err
	}
	data := make([]float32, n)
	for i := range data {
		data[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return &Emissions{
		StartMS:       hdr.StartMS,
		EndMS:         hdr.EndMS,
		SampleRate:    int(hdr.SampleRate),
		StrideSamples: int(hdr.StrideSamples),
		Frames:        int(hdr.Frames),
		Vocab:         int(hdr.Vocab),
		Data:          data,
	}, nil
}
