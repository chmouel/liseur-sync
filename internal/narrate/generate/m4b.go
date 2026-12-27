package generate

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/narrate/audio"
)

// Measure the assembled mono PCM, including silence, before the single AAC encode.
const bytesPerMS = 24000 * 2 / 1000

var errInvalidWAV = errors.New("invalid or empty WAV clip")

// OpenAI can stream WAV with both lengths set to 0xffffffff. Once the
// response is complete, fill them in so FFmpeg can check the final packet.
func finalizeWAV(wav []byte) {
	if !bytes.HasPrefix(wav, []byte("RIFF\xff\xff\xff\xffWAVE")) {
		return
	}
	for pos := 12; pos+8 <= len(wav); {
		size := binary.LittleEndian.Uint32(wav[pos+4:])
		if string(wav[pos:pos+4]) == "data" {
			if size == 0xffffffff {
				binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
				binary.LittleEndian.PutUint32(wav[pos+4:], uint32(len(wav)-pos-8))
			}
			return
		}
		if size > uint32(len(wav)-pos-8) {
			return
		}
		pos += 8 + int(size) + int(size%2) // RIFF chunks are word-aligned.
	}
}

func decode(ctx context.Context, wav []byte) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-xerror", "-f", "wav", "-i", "pipe:0", "-map", "0:a:0", "-ac", "1", "-ar", "24000", "-f", "s16le", "-")
	cmd.Stdin = bytes.NewReader(wav)
	pcm, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil && !errors.As(err, new(*exec.ExitError)) {
		return nil, err
	}
	if err != nil || len(pcm) == 0 {
		return nil, errInvalidWAV
	}
	return pcm, nil
}

func packageBook(ctx context.Context, dir string, b *book, ends []int64) error {
	var meta strings.Builder
	escape := strings.NewReplacer("\\", "\\\\", ";", "\\;", "#", "\\#", "=", "\\=", "\r", " ", "\n", "\\\n")
	meta.WriteString(";FFMETADATA1\n")
	tag := func(key, value string) {
		if value = strings.TrimSpace(value); value != "" {
			// FFmpeg continues a line even after a doubled trailing backslash.
			// Terminate its C string before the newline in that case.
			if strings.HasSuffix(value, "\\") {
				value += "\x00"
			}
			fmt.Fprintf(&meta, "%s=%s\n", key, escape.Replace(value))
		}
	}
	tag("title", b.Title)
	tag("album", b.Title)
	tag("artist", b.Author)
	tag("album_artist", b.Author)
	tag("description", b.Description)
	tag("synopsis", b.Description)
	tag("date", b.PublishedDate)
	tag("genre", strings.Join(b.Subjects, ", "))
	var groups []string
	for _, series := range b.Series {
		group := series.Name
		if series.Position != nil {
			group += " #" + strconv.FormatFloat(*series.Position, 'f', -1, 64)
		}
		groups = append(groups, group)
	}
	tag("grouping", strings.Join(groups, ", "))
	tag("comment", "AI-generated audiobook narration.")
	var start int64
	for i, title := range b.titles {
		end := ends[i] / bytesPerMS
		if end <= start {
			return fmt.Errorf("empty chapter %d", i+1)
		}
		fmt.Fprintf(&meta, "[CHAPTER]\nTIMEBASE=1/1000\nSTART=%d\nEND=%d\n", start, end)
		tag("title", title)
		start = end
	}
	if err := os.WriteFile(filepath.Join(dir, "chapters.txt"), []byte(meta.String()), 0600); err != nil {
		return err
	}
	args := []string{"-nostdin", "-v", "error", "-xerror", "-y", "-f", "s16le", "-ar", "24000", "-ac", "1", "-i", "book.pcm", "-f", "ffmetadata", "-i", "chapters.txt"}
	if _, format, err := image.DecodeConfig(bytes.NewReader(b.cover)); err == nil && (format == "jpeg" || format == "png") {
		if err := os.WriteFile(filepath.Join(dir, "cover."+format), b.cover, 0600); err != nil {
			return err
		}
		args = append(args, "-f", "image2", "-i", "cover."+format, "-map", "2:v", "-c:v", "copy", "-disposition:v", "attached_pic")
	}
	args = append(args, "-map", "0:a", "-map_metadata", "1", "-map_chapters", "1", "-c:a", "aac", "-b:a", "64k", "-f", "mp4", "partial.m4b")
	tmp := filepath.Join(dir, "partial.m4b")
	defer func(path string) { _ = os.Remove(path) }(tmp)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("encode M4B: %w", err)
	}
	src := audio.Source{Single: tmp}
	info, err := audio.Describe(ctx, src)
	if err != nil {
		return err
	}
	if len(info.Chapters) != len(b.titles) || info.DurationMS < start-50 || info.DurationMS > start+50 {
		return errors.New("unexpected M4B duration or chapter count")
	}
	for i, ch := range info.Chapters {
		if ch.Title != b.titles[i] {
			return fmt.Errorf("unexpected M4B chapter %d", i+1)
		}
	}
	sample, err := audio.DecodeWindow(ctx, src, 0, 500, info.Chapters)
	if err != nil {
		return err
	}
	if len(sample.PCM) == 0 {
		return errors.New("empty M4B audio")
	}
	return os.Rename(tmp, filepath.Join(dir, "book.m4b"))
}
