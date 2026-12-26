//go:build cgo

package ctc

import (
	"context"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPreprocessQuartzNetShortAndNormalInputs(t *testing.T) {
	// Normal input: 1000 samples -> 1000 + 512 = 1512
	pcm := make([]byte, 2000)
	pcm[0], pcm[1] = 0x00, 0x40 // 16384 -> 0.5
	out := PreprocessQuartzNet(pcm)
	if len(out) != 1000+2*QuartzNetReflectPad {
		t.Fatalf("len=%d, want %d", len(out), 1000+2*QuartzNetReflectPad)
	}

	// Short input (< 256 samples): must not panic and must produce N + 512.
	short := make([]byte, 20) // 10 samples
	outShort := PreprocessQuartzNet(short)
	if len(outShort) != 10+2*QuartzNetReflectPad {
		t.Fatalf("short len=%d, want %d", len(outShort), 10+2*QuartzNetReflectPad)
	}

	// 1-sample input: must not panic.
	one := []byte{0x00, 0x20}
	outOne := PreprocessQuartzNet(one)
	if len(outOne) != 1+2*QuartzNetReflectPad {
		t.Fatalf("one len=%d, want %d", len(outOne), 1+2*QuartzNetReflectPad)
	}
}

func TestNormalizeWordPreservesVocabAccents(t *testing.T) {
	fr := DefaultFrenchVocab()
	if got := fr.NormalizeWord("L’éclair"); got != "l'éclair" {
		t.Fatalf("FR NormalizeWord = %q, want l'éclair", got)
	}
	if got := fr.NormalizeWord("cœur"); got != "coeur" {
		t.Fatalf("FR NormalizeWord(cœur) = %q, want coeur", got)
	}
	en := DefaultEnglishVocab()
	if got := en.NormalizeWord("Café"); got != "cafe" {
		t.Fatalf("EN NormalizeWord(Café) = %q, want cafe", got)
	}
}

func TestRealQuartzNetInferenceFourLanguages(t *testing.T) {
	if _, err := exec.LookPath("espeak-ng"); err != nil {
		t.Skip("espeak-ng not installed")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	cacheDir := filepath.Join(home, ".cache", "liseur-narrate")
	mgr := &ModelManager{
		CacheDir:      cacheDir,
		Threads:       2,
		AllowDownload: true,
	}
	defer func() { _ = mgr.Close() }()

	cases := []struct {
		lang      string
		voice     string
		wantClass int
		wantBlank int
		sentence  string
		wantSub   string
	}{
		{"fr", "fr", 43, 42, "Bonjour tout le monde, il fait beau à Paris.", "monde"},
		{"en", "en", 29, 28, "The rain had stopped and the sky was clear.", "rain"},
		{"it", "it", 39, 38, "Il sole splendeva sopra le colline verdi.", "sole"},
		{"es", "es", 36, 35, "El sol brillaba sobre las colinas verdes.", "sol"},
	}

	for _, tc := range cases {
		t.Run(tc.lang, func(t *testing.T) {
			emitter, err := mgr.Acquire(context.Background(), tc.lang)
			if err != nil {
				t.Fatalf("Acquire(%s): %v", tc.lang, err)
			}
			info := emitter.Info()
			if info.VocabSize != tc.wantClass || info.BlankID != tc.wantBlank {
				t.Fatalf("%s: got classes=%d blank=%d, want classes=%d blank=%d",
					tc.lang, info.VocabSize, info.BlankID, tc.wantClass, tc.wantBlank)
			}
			if info.InputNames[0] != "signal" || info.OutputNames[0] != "logprobs" {
				t.Fatalf("%s: unexpected tensor names in=%v out=%v", tc.lang, info.InputNames, info.OutputNames)
			}

			wav := filepath.Join(t.TempDir(), tc.lang+".wav")
			if out, err := exec.Command("espeak-ng", "-v", tc.voice, "-w", wav, tc.sentence).CombinedOutput(); err != nil {
				t.Fatalf("espeak-ng: %v: %s", err, out)
			}
			pcm, err := exec.Command("ffmpeg", "-v", "error", "-i", wav, "-ac", "1", "-ar", "16000", "-f", "s16le", "-").Output()
			if err != nil {
				t.Fatalf("ffmpeg: %v", err)
			}
			durMS := int64(len(pcm)) / 2 * 1000 / 16000
			t0 := time.Now()
			em, err := emitter.EmitPCM16(pcm, 0, durMS)
			elapsed := time.Since(t0)
			if err != nil {
				t.Fatalf("EmitPCM16: %v", err)
			}

			// Verify output is already valid log-probabilities (sum(exp(row)) ≈ 1.0).
			var probSum float64
			for _, lp := range em.Row(0) {
				probSum += math.Exp(float64(lp))
			}
			if math.Abs(probSum-1.0) > 1e-3 {
				t.Fatalf("%s: output row 0 is not normalized logprobs (sum=%f)", tc.lang, probSum)
			}

			decoded := GreedyDecodeString(em, emitter.Vocab())
			words := GreedyDecodeWords(em, emitter.Vocab(), 8)
			rtf := elapsed.Seconds() / (float64(durMS) / 1000.0)
			t.Logf("%s: classes=%d blank=%d audio=%dms frames=%d frame_ms=%.2f elapsed=%v rtf=%.4f (%.1fx) words=%d decoded=%q",
				tc.lang, info.VocabSize, info.BlankID, durMS, em.Frames, em.FrameDurationMS(),
				elapsed, rtf, 1.0/rtf, len(words), decoded)
			if !strings.Contains(decoded, tc.wantSub) {
				t.Fatalf("%s: expected greedy decode %q to contain %q", tc.lang, decoded, tc.wantSub)
			}
		})
	}
}
