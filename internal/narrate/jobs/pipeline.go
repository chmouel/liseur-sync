package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/transcript"
)

// EmissionEngine is the acoustic CTC emission backend (*ctc.Emitter in production).
type EmissionEngine interface {
	EmitPCM16(pcm []byte, startMS, endMS int64) (*ctc.Emissions, error)
	Vocab() *ctc.Vocab
	Info() ctc.ModelInfo
}

// EngineProvider resolves and loads the QuartzNet model for a given language.
type EngineProvider interface {
	Acquire(ctx context.Context, lang string) (EmissionEngine, error)
}

// StaticProvider wraps a single fixed EmissionEngine (primarily for unit tests).
type StaticProvider struct {
	Engine EmissionEngine
}

func (p StaticProvider) Acquire(_ context.Context, _ string) (EmissionEngine, error) {
	return p.Engine, nil
}

// ResolveLanguage applies the required precedence:
//  1. Explicit language supplied in the job request
//  2. EPUB language metadata
//  3. Configured server default
func ResolveLanguage(requestLang *string, epubLang string, defaultLang *string) string {
	if requestLang != nil {
		if c := ctc.NormalizeLanguage(*requestLang); c != "" {
			return c
		}
	}
	if c := ctc.NormalizeLanguage(epubLang); c != "" {
		return c
	}
	if defaultLang != nil {
		if c := ctc.NormalizeLanguage(*defaultLang); c != "" {
			return c
		}
	}
	return ""
}

// ProgressReporter receives pipeline stage and audio progress updates.
type ProgressReporter interface {
	OnStage(stage string, durationMS int64)
	OnProgress(savedMS, durationMS int64, speedX *float64)
}

// PipelineConfig controls a single alignment job run.
type PipelineConfig struct {
	EPUBPath         string
	EPUBSHA256       string
	Audio            audio.Source
	RecordingVersion []FileVersion
	Language         *string
	DefaultLanguage  *string
	ChunkSeconds     int
	OutputPath       string
	EmissionsDir     string
	Engine           EmissionEngine
	Provider         EngineProvider
	Gate             *CPUGate
	Progress         ProgressReporter
}

// FileVersion captures stat identity to detect local file replacement during processing.
type FileVersion struct {
	Dev     uint64 `json:"dev"`
	Ino     uint64 `json:"ino"`
	Size    int64  `json:"size"`
	MtimeNS int64  `json:"mtime_ns"`
}

// RunPipeline executes the full CTC forced alignment pipeline with checkpointing,
// early mismatch detection, pause/cancellation support, and .narrate v1 publishing.
func RunPipeline(ctx context.Context, cfg PipelineConfig) (*alignment.Summary, int64, error) {
	jobStarted := time.Now()
	if cfg.ChunkSeconds < 10 || cfg.ChunkSeconds > 300 {
		cfg.ChunkSeconds = 30
	}
	if err := verifyFileVersions(cfg.Audio.Paths(), cfg.RecordingVersion); err != nil {
		return nil, 0, err
	}

	reportStage := func(stage string, dur int64) {
		slog.Debug("job stage", "stage", stage, "duration_ms", dur)
		if cfg.Progress != nil {
			cfg.Progress.OnStage(stage, dur)
		}
	}
	reportProgress := func(saved, dur int64, speed *float64) {
		if cfg.Progress != nil {
			cfg.Progress.OnProgress(saved, dur, speed)
		}
	}

	reportStage("preparing", 0)
	book, err := epub.ReadBook(cfg.EPUBPath)
	if err != nil {
		return nil, 0, fmt.Errorf("read epub: %w", err)
	}
	if cfg.EPUBSHA256 != "" && book.Digest != cfg.EPUBSHA256 {
		return nil, 0, errors.New("EPUB changed since upload")
	}

	meta, err := audio.Describe(ctx, cfg.Audio)
	if err != nil {
		return nil, 0, fmt.Errorf("probe audio: %w", err)
	}
	if meta.DurationMS <= 0 {
		return nil, 0, errors.New("recording contains no audio")
	}

	resolvedLang := ResolveLanguage(cfg.Language, book.Language, cfg.DefaultLanguage)
	engine := cfg.Engine
	if engine == nil {
		if cfg.Provider == nil {
			return nil, meta.DurationMS, errors.New("no CTC engine provider configured")
		}
		reportStage("preparing", meta.DurationMS)
		engine, err = cfg.Provider.Acquire(ctx, resolvedLang)
		if err != nil {
			return nil, meta.DurationMS, fmt.Errorf("prepare model (%s): %w", resolvedLang, err)
		}
	}

	if err := book.NormalizeWith(engine.Vocab().NormalizeWord); err != nil {
		return nil, meta.DurationMS, fmt.Errorf("normalize epub for model vocab: %w", err)
	}

	modelInfo := engine.Info()
	vocab := engine.Vocab()
	key := CheckpointKey{
		ModelID:              modelInfo.ID,
		ModelSHA256:          modelInfo.SHA256,
		AudioSHA256:          meta.AudioSHA256,
		SampleRate:           modelInfo.SampleRate,
		StrideSamples:        modelInfo.StrideSamples,
		ChunkSeconds:         cfg.ChunkSeconds,
		PreprocessingVersion: preprocessingVersion,
	}

	manifest, err := LoadCheckpoint(cfg.EmissionsDir, key)
	if err != nil {
		return nil, 0, fmt.Errorf("load checkpoint: %w", err)
	}
	hasCheckpoint := manifest != nil && len(manifest.Chunks) > 0
	if !hasCheckpoint {
		// Remove any stale/incompatible emissions directory before starting fresh.
		_ = os.RemoveAll(cfg.EmissionsDir)
		manifest = &CheckpointManifest{Key: key}
	}

	trimFinishedReplay := func() {
		if ctx.Err() == nil {
			if err := trimReplay(cfg.EmissionsDir, maxReplayBytes); err != nil {
				slog.Warn("trim replay data", "error", err)
			}
		}
	}

	saveReport := func(res *alignment.Result, cause error) error {
		report := struct {
			*alignment.Result
			AudioSHA256 string `json:"audio_sha256"`
			EPUBSHA256  string `json:"epub_sha256"`
			Reason      string `json:"reason,omitempty"`
		}{Result: res, AudioSHA256: meta.AudioSHA256, EPUBSHA256: book.Digest}
		if cause != nil {
			report.Reason = cause.Error()
		}
		return writeJSONAtomic(filepath.Join(filepath.Dir(cfg.OutputPath), "alignment.json"), report)
	}

	// Reusing the recording does not establish that a new EPUB matches it.
	if meta.DurationMS >= 600_000 && manifest.ValidatedEPUB != book.Digest {
		reportStage("checking", meta.DurationMS)
		if err := checkPair(ctx, cfg, meta, book, engine, manifest.Chunks); err != nil {
			if errors.Is(err, alignment.ErrMismatch) {
				if reportErr := saveReport(nil, err); reportErr != nil {
					return nil, meta.DurationMS, fmt.Errorf("save alignment report: %w", reportErr)
				}
				trimFinishedReplay()
			}
			return nil, meta.DurationMS, err
		}
		manifest.ValidatedEPUB = book.Digest
		if hasCheckpoint {
			if err := SaveCheckpoint(cfg.EmissionsDir, manifest); err != nil {
				return nil, meta.DurationMS, fmt.Errorf("save checkpoint: %w", err)
			}
		}
	}

	var startMS int64
	if len(manifest.Chunks) > 0 {
		startMS = manifest.Chunks[len(manifest.Chunks)-1].EndMS
	}

	reportStage("transcribing", meta.DurationMS)
	reportProgress(startMS, meta.DurationMS, nil)

	runStarted := time.Now()
	nextMilestone := 25
	if meta.DurationMS > 0 && startMS > 0 {
		startPct := int(startMS * 100 / meta.DurationMS)
		for nextMilestone <= startPct && nextMilestone < 100 {
			nextMilestone += 25
		}
	}
	if startMS < meta.DurationMS {
		err = audio.DecodeChunks(ctx, cfg.Audio, startMS, cfg.ChunkSeconds, meta.Chapters, func(ch audio.Chunk) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if cfg.Gate != nil {
				if err := cfg.Gate.Wait(ctx); err != nil {
					return err
				}
			}

			chunkStarted := time.Now()
			em, err := engine.EmitPCM16(ch.PCM, ch.StartMS, ch.EndMS)
			if err != nil {
				return fmt.Errorf("emit chunk [%d,%d): %w", ch.StartMS, ch.EndMS, err)
			}
			chunkElapsed := time.Since(chunkStarted)

			idx := len(manifest.Chunks)
			fileName := ChunkFilename(idx)
			if err := os.MkdirAll(cfg.EmissionsDir, 0o700); err != nil {
				return err
			}
			if err := ctc.WriteEmissions(filepath.Join(cfg.EmissionsDir, fileName), em); err != nil {
				return fmt.Errorf("save emission chunk %d: %w", idx, err)
			}

			greedyWords := ctc.GreedyDecodeWords(em, vocab, 8)
			manifest.Chunks = append(manifest.Chunks, ChunkMeta{
				Index:   idx,
				StartMS: ch.StartMS,
				EndMS:   ch.EndMS,
				File:    fileName,
				Words:   greedyWords,
			})
			if err := SaveCheckpoint(cfg.EmissionsDir, manifest); err != nil {
				return fmt.Errorf("save checkpoint: %w", err)
			}

			elapsed := time.Since(runStarted).Seconds()
			var speed *float64
			var speedVal float64
			if elapsed > 0.05 && ch.EndMS > startMS {
				s := float64(ch.EndMS-startMS) / 1000.0 / elapsed
				speed = &s
				speedVal = s
			}
			pct := 0.0
			if meta.DurationMS > 0 {
				pct = float64(ch.EndMS) * 100.0 / float64(meta.DurationMS)
				if pct > 100 {
					pct = 100
				}
			}
			slog.Debug("chunk progress",
				"chunk", idx,
				"progress_pct", fmt.Sprintf("%.1f%%", pct),
				"saved_ms", ch.EndMS,
				"duration_ms", meta.DurationMS,
				"chunk_time", chunkElapsed.Round(time.Millisecond),
				"elapsed", time.Since(jobStarted).Round(time.Millisecond),
				"speed_x", fmt.Sprintf("%.1f", speedVal),
				"words", len(greedyWords),
			)
			for nextMilestone < 100 && int(pct) >= nextMilestone {
				slog.Info("transcription progress",
					"progress_pct", fmt.Sprintf("%d%%", nextMilestone),
					"elapsed", time.Since(jobStarted).Round(time.Millisecond),
					"speed_x", fmt.Sprintf("%.1f", speedVal),
				)
				nextMilestone += 25
			}
			reportProgress(ch.EndMS, meta.DurationMS, speed)
			return nil
		})
		if err != nil {
			return nil, meta.DurationMS, err
		}
	}

	if ctx.Err() != nil {
		return nil, meta.DurationMS, ctx.Err()
	}
	if len(manifest.Chunks) == 0 {
		return nil, meta.DurationMS, errors.New("recording contains no audio")
	}

	reportStage("aligning", meta.DurationMS)
	emissions := make([]*ctc.Emissions, 0, len(manifest.Chunks))
	chunkLines := make([]transcript.ChunkLine, 0, len(manifest.Chunks))
	for _, cm := range manifest.Chunks {
		em, err := ctc.ReadEmissions(filepath.Join(cfg.EmissionsDir, cm.File))
		if err != nil {
			return nil, meta.DurationMS, fmt.Errorf("read emission chunk %d: %w", cm.Index, err)
		}
		emissions = append(emissions, em)
		chunkLines = append(chunkLines, transcript.ChunkLine{
			StartMS: cm.StartMS,
			EndMS:   cm.EndMS,
			Engine:  modelInfo.ID,
			Words:   cm.Words,
		})
	}

	res, err := alignment.AlignBook(book, emissions, vocab, meta.DurationMS)
	if reportErr := saveReport(res, err); reportErr != nil {
		return nil, meta.DurationMS, fmt.Errorf("save alignment report: %w", reportErr)
	}
	if err != nil {
		if errors.Is(err, alignment.ErrMismatch) {
			trimFinishedReplay()
		}
		return nil, meta.DurationMS, err
	}

	if err := verifyFileVersions(cfg.Audio.Paths(), cfg.RecordingVersion); err != nil {
		return nil, meta.DurationMS, err
	}

	hdrLang := cfg.Language
	if hdrLang == nil && resolvedLang != "" {
		l := resolvedLang
		hdrLang = &l
	}
	hdr := transcript.Header{
		AudioSHA256:  meta.AudioSHA256,
		Chapters:     meta.Chapters,
		DurationMS:   meta.DurationMS,
		EPUBSHA256:   book.Digest,
		Language:     hdrLang,
		Engines:      []string{modelInfo.ID},
		ChunkSeconds: cfg.ChunkSeconds,
		Alignment:    &res.Summary,
	}
	if err := transcript.Publish(hdr, chunkLines, res.Passages, cfg.OutputPath); err != nil {
		return nil, meta.DurationMS, fmt.Errorf("publish transcript: %w", err)
	}
	trimFinishedReplay()
	totalElapsed := time.Since(jobStarted)
	totalSpeed := 0.0
	if totalElapsed > 0 {
		totalSpeed = float64(meta.DurationMS) / 1000.0 / totalElapsed.Seconds()
	}
	slog.Info("job completed",
		"duration_ms", meta.DurationMS,
		"elapsed", totalElapsed.Round(time.Millisecond),
		"speed_x", fmt.Sprintf("%.1f", totalSpeed),
		"passages", res.Summary.Passages,
		"passage_coverage", fmt.Sprintf("%.1f%%", res.Summary.PassageCoverage*100),
	)

	return &res.Summary, meta.DurationMS, nil
}

func checkPair(ctx context.Context, cfg PipelineConfig, meta audio.Metadata, book *epub.Book, engine EmissionEngine, cached []ChunkMeta) error {
	idx := alignment.BuildNGramIndex(book.NormText, 0)
	var lastErr error
	for _, pct := range []int64{50, 20, 80} {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if cfg.Gate != nil {
			if err := cfg.Gate.Wait(ctx); err != nil {
				return err
			}
		}
		startMS := meta.DurationMS * pct / 100
		endMS := startMS + 30_000
		if len(cached) > 0 && cached[len(cached)-1].EndMS >= endMS {
			sample, err := cachedSample(cfg.EmissionsDir, cached, engine.Vocab(), startMS, endMS)
			if err != nil {
				lastErr = err
				continue
			}
			if alignment.CheckSample(idx, sample) {
				return nil
			}
			continue
		}
		win, err := audio.DecodeWindow(ctx, cfg.Audio, startMS, 30_000, meta.Chapters)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			lastErr = err
			continue
		}
		if len(win.PCM) == 0 {
			continue
		}
		em, err := engine.EmitPCM16(win.PCM, win.StartMS, win.EndMS)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			lastErr = err
			continue
		}
		greedy := ctc.GreedyDecodeString(em, engine.Vocab())
		if alignment.CheckSample(idx, greedy) {
			return nil
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if lastErr != nil {
		return lastErr
	}
	return &alignment.MismatchError{
		Reason: "EPUB/audio mismatch: no reliable shared phrases in three audio samples",
	}
}

func cachedSample(dir string, cached []ChunkMeta, vocab *ctc.Vocab, startMS, endMS int64) (string, error) {
	var sample strings.Builder
	for _, chunk := range cached {
		if chunk.StartMS >= endMS {
			break
		}
		if chunk.EndMS <= startMS {
			continue
		}
		// A single decoded word can span the whole window in unspaced text.
		if slices.ContainsFunc(chunk.Words, func(w ctc.GreedyWord) bool {
			return w.StartMS < startMS && w.EndMS > startMS || w.StartMS < endMS && w.EndMS > endMS
		}) {
			em, err := ctc.ReadEmissions(filepath.Join(dir, chunk.File))
			if err != nil {
				return "", fmt.Errorf("read emission chunk %d: %w", chunk.Index, err)
			}
			for _, ch := range ctc.GreedyDecodeChars(em, vocab) {
				if ch.StartMS >= startMS && ch.StartMS < endMS {
					sample.WriteRune(ch.Rune)
				}
			}
			continue
		}
		for _, word := range chunk.Words {
			if word.StartMS >= startMS && word.EndMS <= endMS {
				sample.WriteString(word.Text)
			}
		}
	}
	return sample.String(), nil
}
