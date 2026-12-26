package audio

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDecodeM4BFollowsPlaybackTimestamps(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}

	// Compress the timestamps so counting decoded AAC samples alone
	// would run past the end of the recording by more than a second.
	src := Source{Single: filepath.Join(t.TempDir(), "drift.m4b")}
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=duration=14",
		"-af", "asetpts=PTS*0.9", "-c:a", "aac", "-f", "mp4", src.Single).CombinedOutput(); err != nil {
		t.Fatalf("generate M4B: %v: %s", err, out)
	}
	meta, err := Describe(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range []int64{0, 5000} {
		end := start
		err := DecodeChunks(t.Context(), src, start, 5, meta.Chapters, func(c Chunk) error {
			if c.StartMS != end || c.EndMS <= end {
				t.Fatalf("unexpected chunk [%d,%d) after %d", c.StartMS, c.EndMS, end)
			}
			end = c.EndMS
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if delta := end - meta.DurationMS; delta < -150 || delta > 150 {
			t.Errorf("from %d ms: decoded end %d ms, playback end %d ms", start, end, meta.DurationMS)
		}
	}
}

func TestDecodeM4BPreservesToneDuringDriftCorrection(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	// At 0.1% drift, FFmpeg's 100 ms hard correction would erase this tone.
	src := Source{Single: filepath.Join(t.TempDir(), "tone.m4b")}
	const tone = "aevalsrc='if(between(t,100.02,100.075),0.5*sin(2*PI*440*t),0)':s=44100:d=105"
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", tone,
		"-af", "asetpts=PTS*0.999", "-c:a", "aac", "-f", "mp4", src.Single).CombinedOutput(); err != nil {
		t.Fatalf("generate M4B: %v: %s", err, out)
	}

	// The tone plays at 99.920–99.975 seconds on the compressed timeline.
	// Verify both bounded DecodeWindow (input seek) and full DecodeChunks from 0
	// (continuous 100s drift compensation) preserve the tone.
	countLoud := func(pcm []byte) int {
		var loud int
		for i := 0; i+1 < len(pcm); i += 2 {
			sample := int16(binary.LittleEndian.Uint16(pcm[i:]))
			if sample > 1000 || sample < -1000 {
				loud++
			}
		}
		return loud
	}

	chunk, err := DecodeWindow(t.Context(), src, 99920, 55, nil)
	if err != nil {
		t.Fatal(err)
	}
	if loud := countLoud(chunk.PCM); loud < 40*SampleRate/1000 {
		t.Errorf("DecodeWindow: expected at least 40 ms of tone, got %d loud samples", loud)
	}

	var streamLoud int
	err = DecodeChunks(t.Context(), src, 0, 30, nil, func(c Chunk) error {
		if c.EndMS <= 99900 || c.StartMS >= 100000 {
			return nil
		}
		lo := max(int64(99920), c.StartMS)
		hi := min(int64(99975), c.EndMS)
		if hi > lo {
			b0 := int(lo-c.StartMS) * BytesPerMS
			b1 := min(len(c.PCM), int(hi-c.StartMS)*BytesPerMS)
			if b1 > b0 {
				streamLoud += countLoud(c.PCM[b0:b1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if streamLoud < 40*SampleRate/1000 {
		t.Errorf("DecodeChunks: expected at least 40 ms of tone after 100s drift, got %d loud samples", streamLoud)
	}
}

func TestContextCancelReturnsContextCanceled(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}

	src := Source{Single: filepath.Join(t.TempDir(), "long.m4b")}
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=duration=30",
		"-c:a", "aac", "-f", "mp4", src.Single).CombinedOutput(); err != nil {
		t.Fatalf("generate M4B: %v: %s", err, out)
	}

	// Pre-canceled context in Describe (probe) must return context.Canceled.
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Describe(canceledCtx, src); !errors.Is(err, context.Canceled) {
		t.Fatalf("Describe with canceled ctx: got %v, want context.Canceled", err)
	}

	// Canceling DecodeChunks mid-stream must return context.Canceled (not *exec.ExitError).
	decodeCtx, cancelDecode := context.WithCancel(t.Context())
	err := DecodeChunks(decodeCtx, src, 0, 5, nil, func(c Chunk) error {
		cancelDecode()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("DecodeChunks after cancel: got %v, want context.Canceled", err)
	}
}

func TestDescribeAndDecodeMultiTrack(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not installed")
	}

	dir := t.TempDir()
	p1 := filepath.Join(dir, "01.mp3")
	p2 := filepath.Join(dir, "02.ogg")
	for _, p := range []string{p1, p2} {
		if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=2", p).CombinedOutput(); err != nil {
			t.Fatalf("ffmpeg generate %s: %v: %s", p, err, out)
		}
	}

	ctx := context.Background()
	src := Source{Tracks: []string{p1, p2}}
	meta, err := Describe(ctx, src)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if len(meta.Chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(meta.Chapters))
	}
	if meta.Chapters[0].StartMS != 0 || meta.Chapters[0].EndMS != meta.Chapters[1].StartMS {
		t.Fatalf("non-contiguous chapters: %+v", meta.Chapters)
	}
	if meta.Chapters[1].EndMS != meta.DurationMS {
		t.Fatalf("last chapter end %d != duration %d", meta.Chapters[1].EndMS, meta.DurationMS)
	}

	// Verify multi-track digest is SHA-256 of concatenated raw 32-byte track digests.
	s1, _ := fileSHA256Bytes(p1)
	s2, _ := fileSHA256Bytes(p2)
	h := sha256.New()
	h.Write(s1)
	h.Write(s2)
	wantDigest := hex.EncodeToString(h.Sum(nil))
	if meta.AudioSHA256 != wantDigest {
		t.Fatalf("digest %s != %s", meta.AudioSHA256, wantDigest)
	}

	var decoded []Chunk
	err = DecodeChunks(ctx, src, 0, 30, meta.Chapters, func(c Chunk) error {
		decoded = append(decoded, c)
		return nil
	})
	if err != nil {
		t.Fatalf("DecodeChunks: %v", err)
	}
	if len(decoded) != 2 {
		t.Fatalf("got %d chunks, want 2", len(decoded))
	}
	if decoded[0].StartMS != 0 || decoded[0].EndMS != decoded[1].StartMS || decoded[1].EndMS != meta.DurationMS {
		t.Fatalf("unexpected chunk timeline: [%d,%d), [%d,%d), dur=%d",
			decoded[0].StartMS, decoded[0].EndMS, decoded[1].StartMS, decoded[1].EndMS, meta.DurationMS)
	}
}
