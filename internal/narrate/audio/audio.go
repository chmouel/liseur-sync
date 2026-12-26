package audio

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	SampleRate = 16000
	BytesPerMS = SampleRate * 2 / 1000 // 32 bytes per millisecond for 16kHz mono s16le
)

// TrackFormats maps allowed multi-track file extensions to FFmpeg demuxer names.
var TrackFormats = map[string]string{
	".mp3":  "mp3",
	".ogg":  "ogg",
	".opus": "ogg",
}

// Chapter represents an audio chapter or track boundary in absolute milliseconds.
type Chapter struct {
	Title   string `json:"title"`
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
}

// Metadata describes a probed single-file or multi-track recording.
type Metadata struct {
	AudioSHA256 string
	DurationMS  int64
	Chapters    []Chapter
}

// Source represents either a single M4B recording or an ordered list of audio tracks.
type Source struct {
	Single string
	Tracks []string
}

// IsTracks reports whether this source is a multi-track recording.
func (s Source) IsTracks() bool {
	return len(s.Tracks) > 0
}

// Paths returns all underlying file paths in playback order.
func (s Source) Paths() []string {
	if s.IsTracks() {
		return s.Tracks
	}
	if s.Single == "" {
		return nil
	}
	return []string{s.Single}
}

// Chunk is a decoded mono 16kHz s16le PCM audio slice spanning [StartMS, EndMS).
type Chunk struct {
	StartMS int64
	EndMS   int64
	PCM     []byte
}

func inputOptions(filePath string) []string {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".m4b" {
		return []string{"-f", "mov", "-protocol_whitelist", "file"}
	}
	if fmtName, ok := TrackFormats[ext]; ok {
		return []string{"-f", fmtName, "-protocol_whitelist", "file"}
	}
	return nil
}

type ffprobeOutput struct {
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
	Chapters []struct {
		StartTime string            `json:"start_time"`
		EndTime   string            `json:"end_time"`
		Tags      map[string]string `json:"tags"`
	} `json:"chapters"`
}

func probe(ctx context.Context, filePath string) (*ffprobeOutput, error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}
	args := []string{"-v", "error"}
	args = append(args, inputOptions(abs)...)
	args = append(args,
		"-show_entries", "format=duration:chapter=start_time,end_time:chapter_tags=title",
		"-of", "json",
		abs,
	)
	out, err := exec.CommandContext(ctx, "ffprobe", args...).Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("ffprobe %s: %w", filepath.Base(abs), err)
	}
	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return nil, fmt.Errorf("parse ffprobe json: %w", err)
	}
	return &parsed, nil
}

func fileSHA256Bytes(filePath string) ([]byte, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// Describe probes the recording and computes its digest, duration, and chapter metadata.
// Multi-track digest matches liseur-narrate v1: SHA-256 over the ordered concatenation
// of the raw 32-byte SHA-256 digests of each track.
func Describe(ctx context.Context, src Source) (Metadata, error) {
	if src.IsTracks() {
		h := sha256.New()
		var chapters []Chapter
		var elapsed float64
		var start int64
		for _, p := range src.Tracks {
			info, err := probe(ctx, p)
			if err != nil {
				return Metadata{}, err
			}
			dur, err := strconv.ParseFloat(info.Format.Duration, 64)
			if err != nil || math.IsNaN(dur) || math.IsInf(dur, 0) {
				return Metadata{}, fmt.Errorf("invalid track duration %q", info.Format.Duration)
			}
			elapsed += dur
			sum, err := fileSHA256Bytes(p)
			if err != nil {
				return Metadata{}, err
			}
			h.Write(sum)
			end := int64(math.Round(1000 * elapsed))
			if end <= start {
				return Metadata{}, errors.New("empty audio track")
			}
			chapters = append(chapters, Chapter{Title: "", StartMS: start, EndMS: end})
			start = end
		}
		return Metadata{
			AudioSHA256: hex.EncodeToString(h.Sum(nil)),
			DurationMS:  start,
			Chapters:    chapters,
		}, nil
	}

	info, err := probe(ctx, src.Single)
	if err != nil {
		return Metadata{}, err
	}
	dur, err := strconv.ParseFloat(info.Format.Duration, 64)
	if err != nil || dur <= 0 {
		return Metadata{}, fmt.Errorf("invalid audio duration %q", info.Format.Duration)
	}
	durationMS := int64(math.Round(1000 * dur))
	chapters := make([]Chapter, 0, len(info.Chapters))
	for _, c := range info.Chapters {
		st, err1 := strconv.ParseFloat(c.StartTime, 64)
		et, err2 := strconv.ParseFloat(c.EndTime, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		sMS := max(int64(0), int64(math.Round(1000*st)))
		eMS := min(durationMS, int64(math.Round(1000*et)))
		if eMS > sMS {
			chapters = append(chapters, Chapter{
				Title:   c.Tags["title"],
				StartMS: sMS,
				EndMS:   eMS,
			})
		}
	}
	sum, err := fileSHA256Bytes(src.Single)
	if err != nil {
		return Metadata{}, err
	}
	return Metadata{
		AudioSHA256: hex.EncodeToString(sum),
		DurationMS:  durationMS,
		Chapters:    chapters,
	}, nil
}

// DecodeChunks streams mono 16kHz s16le PCM chunks starting at startMS, invoking fn for each chunk.
// It never loads the entire audiobook into memory. Returning a non-nil error from fn stops decoding.
func DecodeChunks(ctx context.Context, src Source, startMS int64, chunkSeconds int, chapters []Chapter, fn func(Chunk) error) error {
	if chunkSeconds < 1 {
		chunkSeconds = 30
	}
	if src.IsTracks() {
		if len(chapters) != len(src.Tracks) {
			return errors.New("track metadata does not match track count")
		}
		cursor := startMS
		for i, trackPath := range src.Tracks {
			offset := chapters[i].StartMS
			end := chapters[i].EndMS
			if cursor >= end {
				continue
			}
			relStart := cursor - offset
			rem := end - cursor
			var localBounds []int64
			for _, c := range chapters {
				if cursor < c.EndMS && c.EndMS <= end {
					localBounds = append(localBounds, c.EndMS-offset)
				}
			}
			err := decodeFile(ctx, trackPath, relStart, chunkSeconds, localBounds, &rem, func(c Chunk) error {
				cursor = offset + c.EndMS
				return fn(Chunk{
					StartMS: offset + c.StartMS,
					EndMS:   offset + c.EndMS,
					PCM:     c.PCM,
				})
			})
			if err != nil {
				return err
			}
			if cursor != end {
				return fmt.Errorf("decoded track %d ended at %d ms, expected %d ms", i, cursor, end)
			}
		}
		return nil
	}

	bounds := make([]int64, len(chapters))
	for i, c := range chapters {
		bounds[i] = c.EndMS
	}
	return decodeFile(ctx, src.Single, startMS, chunkSeconds, bounds, nil, fn)
}

// DecodeWindow decodes a single bounded window [startMS, startMS+durationMS) for sampling or check_pair.
func DecodeWindow(ctx context.Context, src Source, startMS, durationMS int64, chapters []Chapter) (Chunk, error) {
	if src.IsTracks() {
		var combined []byte
		curStart := startMS
		targetEnd := startMS + durationMS
		for i, trackPath := range src.Tracks {
			if i >= len(chapters) {
				break
			}
			tStart, tEnd := chapters[i].StartMS, chapters[i].EndMS
			if targetEnd <= tStart || curStart >= tEnd {
				continue
			}
			segStart := max(curStart, tStart)
			segEnd := min(targetEnd, tEnd)
			rem := segEnd - segStart
			err := decodeFile(ctx, trackPath, segStart-tStart, int((rem+999)/1000)+1, nil, &rem, func(c Chunk) error {
				combined = append(combined, c.PCM...)
				return nil
			})
			if err != nil {
				return Chunk{}, err
			}
		}
		endMS := startMS + int64(len(combined)/BytesPerMS)
		return Chunk{StartMS: startMS, EndMS: endMS, PCM: combined}, nil
	}

	var combined []byte
	rem := durationMS
	err := decodeFile(ctx, src.Single, startMS, int((durationMS+999)/1000)+1, nil, &rem, func(c Chunk) error {
		combined = append(combined, c.PCM...)
		return nil
	})
	if err != nil {
		return Chunk{}, err
	}
	endMS := startMS + int64(len(combined)/BytesPerMS)
	return Chunk{StartMS: startMS, EndMS: endMS, PCM: combined}, nil
}

func decodeFile(ctx context.Context, filePath string, startMS int64, chunkSeconds int, boundaries []int64, remainingMS *int64, fn func(Chunk) error) error {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	args := []string{"-nostdin", "-v", "error", "-xerror"}
	var filters []string
	isM4B := strings.EqualFold(filepath.Ext(abs), ".m4b")
	if isM4B {
		// Correct gradual AAC clock drift by stretching or compressing up to
		// 1000 samples per second so hard corrections don't cut out speech.
		filters = append(filters, "aresample=async=1000:first_pts=0")
	}
	var trim []string
	if remainingMS != nil {
		if isM4B {
			if startMS > 0 {
				args = append(args, "-ss", fmt.Sprintf("%.3f", float64(startMS)/1000.0))
			}
			trim = []string{"-t", fmt.Sprintf("%.3f", float64(*remainingMS)/1000.0)}
		} else {
			// Decode from the track start so MP3 preroll/encoder delay does not drift.
			filters = append(filters, "apad=pad_dur=1")
			trim = []string{
				"-ss", fmt.Sprintf("%.3f", float64(startMS)/1000.0),
				"-t", fmt.Sprintf("%.3f", float64(*remainingMS)/1000.0),
			}
		}
	} else if startMS > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", float64(startMS)/1000.0))
	}
	args = append(args, "-threads", "2")
	args = append(args, inputOptions(abs)...)
	args = append(args, "-i", abs, "-map", "0:a:0")
	if len(filters) > 0 {
		args = append(args, "-af", strings.Join(filters, ","))
	}
	args = append(args, trim...)
	args = append(args, "-ac", "1", "-ar", strconv.Itoa(SampleRate), "-f", "s16le", "-")

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("start ffmpeg: %w", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	limitMS := int64(chunkSeconds) * 1000
	curStart := startMS
	var buf []byte
	readBuf := make([]byte, 64*1024)
	eof := false

	for {
		targetMS := limitMS
		isBoundary := false
		for _, b := range boundaries {
			diff := b - curStart
			if diff >= 5000 && diff <= limitMS {
				targetMS = diff
				isBoundary = true
				break
			}
		}
		size := int(targetMS) * BytesPerMS
		want := size + BytesPerMS

		for !eof && len(buf) < want {
			n, err := stdout.Read(readBuf)
			if n > 0 {
				buf = append(buf, readBuf[:n]...)
			}
			if errors.Is(err, io.EOF) {
				eof = true
				break
			}
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return fmt.Errorf("read ffmpeg stdout: %w", err)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if len(buf) == 0 {
			break
		}
		n := min(size, len(buf))
		if len(buf) > size && !isBoundary && n >= 100*40*BytesPerMS {
			n = quietCut(buf[:size])
		}
		// Keep 2-byte sample alignment.
		n -= n % 2
		if n == 0 {
			break
		}
		endMS := curStart + int64((n+BytesPerMS-1)/BytesPerMS)
		pcm := make([]byte, n)
		copy(pcm, buf[:n])
		buf = append(buf[:0], buf[n:]...)
		if err := fn(Chunk{StartMS: curStart, EndMS: endMS, PCM: pcm}); err != nil {
			return err
		}
		curStart = endMS
	}

	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ffmpeg decode failed: %w", err)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

// quietCut finds the quietest 40ms window in the last 4 seconds of pcm, breaking ties towards the end.
func quietCut(pcm []byte) int {
	const numWindows = 100
	winBytes := 40 * BytesPerMS
	tailBytes := numWindows * winBytes
	if len(pcm) < tailBytes {
		return len(pcm)
	}
	tail := pcm[len(pcm)-tailBytes:]
	bestIdx := numWindows - 1
	bestEnergy := math.Inf(1)
	for w := numWindows - 1; w >= 0; w-- {
		seg := tail[w*winBytes : (w+1)*winBytes]
		var energy float64
		for i := 0; i < len(seg); i += 2 {
			s := float64(int16(binary.LittleEndian.Uint16(seg[i:])))
			energy += s * s
		}
		if energy < bestEnergy {
			bestEnergy = energy
			bestIdx = w
		}
	}
	fromEnd := (numWindows - 1) - bestIdx
	return len(pcm) - fromEnd*winBytes - winBytes/2
}

// Codec returns the codec name of the first audio stream.
func Codec(ctx context.Context, filePath string) (string, error) {
	args := append([]string{"-v", "error"}, inputOptions(filePath)...)
	args = append(args, "-select_streams", "a:0", "-show_entries", "stream=codec_name", "-of", "csv=p=0", filePath)
	out, err := exec.CommandContext(ctx, "ffprobe", args...).Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("ffprobe %s: %w", filepath.Base(filePath), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Duration returns a file's container duration in milliseconds.
func Duration(ctx context.Context, filePath string) (int64, error) {
	info, err := probe(ctx, filePath)
	if err != nil {
		return 0, err
	}
	dur, err := strconv.ParseFloat(info.Format.Duration, 64)
	if err != nil || dur <= 0 {
		return 0, fmt.Errorf("invalid audio duration %q", info.Format.Duration)
	}
	return int64(math.Round(1000 * dur)), nil
}

// TranscodeAAC re-encodes the first audio stream to AAC-LC in an M4A file.
func TranscodeAAC(ctx context.Context, in, out string) error {
	args := append([]string{"-nostdin", "-v", "error", "-y"}, inputOptions(in)...)
	args = append(args, "-i", in, "-map", "0:a:0", "-vn", "-c:a", "aac", "-b:a", "96k", "-f", "mp4", out)
	if msg, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ffmpeg transcode %s: %w: %s", filepath.Base(in), err, strings.TrimSpace(string(msg)))
	}
	return nil
}
