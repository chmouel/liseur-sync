package transcript

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
)

// Header is the first JSON line of a .narrate v1 file.
type Header struct {
	Format       string             `json:"format"`
	Version      int                `json:"version"`
	AudioSHA256  string             `json:"audio_sha256"`
	Chapters     []audio.Chapter    `json:"chapters"`
	DurationMS   int64              `json:"duration_ms"`
	EPUBSHA256   string             `json:"epub_sha256"`
	Language     *string            `json:"language"`
	Engines      []string           `json:"engines"`
	ChunkSeconds int                `json:"chunk_seconds"`
	Alignment    *alignment.Summary `json:"alignment,omitempty"`
}

// ChunkLine is one subsequent JSON line in a .narrate v1 file.
type ChunkLine struct {
	StartMS  int64                      `json:"start_ms"`
	EndMS    int64                      `json:"end_ms"`
	Engine   string                     `json:"engine"`
	Words    []ctc.GreedyWord           `json:"words"`
	Passages []alignment.AlignedPassage `json:"passages"`
}

// Publish atomically writes a complete .narrate v1 JSONL file to outputPath.
// Passages are attached to the chunk whose [StartMS, EndMS) contains passage.StartMS.
func Publish(header Header, chunks []ChunkLine, passages []alignment.AlignedPassage, outputPath string) error {
	header.Format = "liseur-narrate"
	header.Version = 1
	if header.Chapters == nil {
		header.Chapters = []audio.Chapter{}
	}
	if header.Engines == nil {
		header.Engines = []string{}
	}

	dir := filepath.Dir(outputPath)
	tmp, err := os.CreateTemp(dir, ".narrate-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp transcript: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	bw := bufio.NewWriterSize(tmp, 256*1024)
	if err := writeJSONLine(bw, header); err != nil {
		return err
	}

	pIdx := 0
	for i := range chunks {
		ch := chunks[i]
		if ch.Words == nil {
			ch.Words = []ctc.GreedyWord{}
		}
		isLast := i == len(chunks)-1
		var attached []alignment.AlignedPassage
		for pIdx < len(passages) && (isLast || passages[pIdx].StartMS < ch.EndMS) {
			p := passages[pIdx]
			if p.StartMS >= ch.StartMS {
				if p.Words == nil {
					p.Words = [][4]int64{}
				}
				attached = append(attached, p)
			}
			pIdx++
		}
		if attached == nil {
			attached = []alignment.AlignedPassage{}
		}
		ch.Passages = attached
		if err := writeJSONLine(bw, ch); err != nil {
			return err
		}
	}

	if err := bw.Flush(); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, outputPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// ReadHeader reads only the first JSON line (Header) from a .narrate file.
func ReadHeader(path string) (Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return Header{}, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 4<<20)
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return Header{}, err
		}
		return Header{}, fmt.Errorf("empty transcript file")
	}
	var h Header
	if err := json.Unmarshal(sc.Bytes(), &h); err != nil {
		return Header{}, err
	}
	return h, nil
}

// Read returns the header and every aligned passage of a .narrate file,
// in file order.
func Read(path string) (Header, []alignment.AlignedPassage, error) {
	f, err := os.Open(path)
	if err != nil {
		return Header{}, nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(bufio.NewReaderSize(f, 256*1024))
	var h Header
	if err := dec.Decode(&h); err != nil {
		return Header{}, nil, fmt.Errorf("read transcript header: %w", err)
	}
	if h.Format != "liseur-narrate" || h.Version != 1 {
		return Header{}, nil, fmt.Errorf("unsupported transcript format %q v%d", h.Format, h.Version)
	}
	var passages []alignment.AlignedPassage
	for {
		var ch struct {
			Passages []alignment.AlignedPassage `json:"passages"`
		}
		err := dec.Decode(&ch)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Header{}, nil, fmt.Errorf("read transcript chunk: %w", err)
		}
		passages = append(passages, ch.Passages...)
	}
	return h, passages, nil
}

func writeJSONLine(w *bufio.Writer, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	return w.WriteByte('\n')
}
