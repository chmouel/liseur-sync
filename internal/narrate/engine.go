package narrate

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
)

type Engine struct {
	*jobs.Manager
	Media             bool
	mu                sync.RWMutex
	settings          config.NarrateConfig
	provider          jobs.EngineProvider
	dir               string
	transport         http.RoundTripper
	limits            epub.Limits
	MaxBook, MaxAudio int64
	closeModels       func()
	slots             chan struct{}
}

func Start(ctx context.Context, c config.Config, dir string, transport http.RoundTripper) (*Engine, error) {
	_, ff := exec.LookPath("ffmpeg")
	_, probe := exec.LookPath("ffprobe")
	e := &Engine{Media: ff == nil && probe == nil, dir: dir, transport: transport, settings: c.Narrate,
		limits: c.EPUBLimits(), MaxBook: c.Content.MaxUploadBytes, MaxAudio: c.Content.MaxAudiobookUploadBytes, slots: make(chan struct{}, 2)}
	if e.settings.Enabled && e.Media {
		e.provider, e.closeModels = acoustic(e.settings, dir)
	}
	e.Manager = jobs.NewManager(e.jobConfig())
	if err := e.Start(ctx); err != nil {
		if e.closeModels != nil {
			e.closeModels()
		}
		return nil, err
	}
	return e, nil
}

func (e *Engine) jobConfig() jobs.Config {
	n := e.settings
	return jobs.Config{
		Disabled: !n.Enabled, Verbose: n.Verbose, DataDir: filepath.Join(e.dir, "jobs"),
		Language: &n.Language, ChunkSeconds: n.ChunkSeconds, CPULimit: n.CPULimit, Retention: n.Retention.Duration(),
		Provider: e.provider,
		OpenAI: generate.Client{
			Transport: e.transport, Text: n.TextProvider(), Audio: n.AudioProvider(),
			TextAPI: n.TextAPI, Instruction: n.Instruction,
		},
	}
}

func (e *Engine) Configure(n config.NarrateConfig) {
	e.mu.Lock()
	defer e.mu.Unlock()
	old := e.settings
	var release func()
	if e.Media && (old.Enabled != n.Enabled || old.Threads != n.Threads || old.AllowDownload != n.AllowDownload || old.ModelDir != n.ModelDir) {
		release = e.closeModels
		e.provider, e.closeModels = nil, nil
		if n.Enabled {
			e.provider, e.closeModels = acoustic(n, e.dir)
		}
	}
	e.settings = n
	e.Reconfigure(e.jobConfig(), release)
}

func (e *Engine) Settings() config.NarrateConfig {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.settings
}

func (e *Engine) CanGenerate() bool {
	n := e.Settings()
	return n.Enabled && n.TextProvider().APIKey != ""
}

func (e *Engine) CanSpeak() bool {
	n := e.Settings()
	return e.Media && n.Enabled && n.AudioProvider().APIKey != "" && n.TextProvider().APIKey != ""
}

func (e *Engine) CanAlign() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.provider != nil
}

func (e *Engine) Close() {
	if e != nil {
		e.Stop()
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.closeModels != nil {
			e.closeModels()
			e.provider, e.closeModels = nil, nil
		}
	}
}

func (e *Engine) Server() Server {
	if e == nil {
		return Server{}
	}
	return Server{Backend: e, URL: "embedded"}
}

func (e *Engine) HasSpace(need int64) bool {
	var stat syscall.Statfs_t
	return syscall.Statfs(e.DataDir(), &stat) == nil && int64(stat.Bavail)*int64(stat.Bsize)-(1<<30) >= need //nolint:unconvert // Bsize varies by platform.
}

type Input struct {
	ExpectedSHA string
	BeforeQueue func() error
	Managed     bool
	ID          string
	Book        io.Reader
	Tracks      []Track
	Translation *generate.TranslationOptions
	Speech      *generate.Options
	Language    *string
}

func (e *Engine) Stage(ctx context.Context, input Input) (jobs.Snapshot, error) {
	var zero jobs.Snapshot
	if !jobs.IsValidJobID(input.ID) || input.Book == nil {
		return zero, errors.New("invalid narration input")
	}
	select {
	case e.slots <- struct{}{}:
		defer func() { <-e.slots }()
	default:
		return zero, errors.New("narration uploads busy")
	}
	dir := filepath.Join(e.DataDir(), "upload-"+input.ID)
	if err := os.Mkdir(dir, 0700); err != nil {
		return zero, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if input.Managed {
		if err := os.WriteFile(filepath.Join(dir, "managed"), nil, 0600); err != nil {
			return zero, err
		}
	}
	h := sha256.New()
	save := func(name string, r io.Reader, limit int64) (int64, error) {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		buf := make([]byte, 128<<10)
		var size int64
		for {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			n, readErr := r.Read(buf)
			if n > 0 {
				size += int64(n)
				if size > limit || !e.HasSpace(int64(n)) {
					return 0, errors.New("narration input exceeds size or disk limit")
				}
				if _, err = f.Write(buf[:n]); err != nil {
					return 0, err
				}
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return 0, readErr
			}
		}
		if name == "book.epub" {
			if _, err = epub.Validate(ctx, f, size, e.limits); err != nil {
				return 0, errors.New("invalid narration EPUB")
			}
		}
		return size, f.Sync()
	}
	if _, err := save("book.epub", io.TeeReader(input.Book, h), e.MaxBook); err != nil {
		return zero, err
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	if input.ExpectedSHA != "" && input.ExpectedSHA != digest {
		return zero, errors.New("source EPUB changed")
	}
	id := input.ID
	if tr := input.Translation; tr != nil {
		if !e.CanGenerate() {
			return zero, errors.New("translation unavailable")
		}
		if err := tr.Validate(); err != nil {
			return zero, err
		}
		if input.BeforeQueue != nil {
			if err := input.BeforeQueue(); err != nil {
				return zero, err
			}
		}
		return e.EnqueueTranslation(id, dir, digest, "", *tr)
	}
	if opts := input.Speech; opts != nil {
		if !e.CanSpeak() {
			return zero, errors.New("speech unavailable")
		}
		if err := opts.Validate(); err != nil {
			return zero, err
		}
		if input.BeforeQueue != nil {
			if err := input.BeforeQueue(); err != nil {
				return zero, err
			}
		}
		return e.EnqueueGeneration(id, dir, digest, "", *opts)
	}
	if !e.CanAlign() || len(input.Tracks) == 0 || len(input.Tracks) > MaxTracks {
		return zero, errors.New("alignment unavailable or invalid track count")
	}
	remaining := e.MaxAudio
	for i, t := range input.Tracks {
		name := fmt.Sprintf("track-%04d%s", i, t.Ext)
		if len(input.Tracks) == 1 && t.Ext == ".m4b" {
			name = "book.m4b"
		} else if !jobs.TrackExtensionAllowed(t.Ext) {
			return zero, errors.New("unsupported track")
		}
		r, err := t.Open(ctx)
		if err != nil {
			return zero, err
		}
		size, err := save(name, r, remaining)
		_ = r.Close()
		if err != nil {
			return zero, err
		}
		remaining -= size
	}
	if input.BeforeQueue != nil {
		if err := input.BeforeQueue(); err != nil {
			return zero, err
		}
	}
	return e.Enqueue(id, dir, input.Language, digest, "", nil)
}

func (e *Engine) Submit(ctx context.Context, b *os.File, a io.Reader) (Job, error) {
	return e.SubmitTracks(ctx, b, []Track{{Ext: ".m4b", Open: func(context.Context) (io.ReadCloser, error) { return io.NopCloser(a), nil }}})
}
func (e *Engine) SubmitTracks(ctx context.Context, b *os.File, t []Track) (Job, error) {
	j, err := e.Stage(ctx, Input{ID: jobs.NewHexID(), Book: b, Tracks: t})
	return Job{ID: j.ID, State: j.State}, err
}
func (e *Engine) Translate(ctx context.Context, b io.Reader, lang, quality string) (Job, error) {
	j, err := e.Stage(ctx, Input{ID: jobs.NewHexID(), Book: b, Translation: &generate.TranslationOptions{Language: lang, Quality: quality, Output: "multilingual"}})
	return Job{ID: j.ID, State: j.State}, err
}
func (e *Engine) Status(_ context.Context, id string) (Job, error) {
	j, err := e.Get(id)
	v := Job{ID: j.ID, State: j.State, Progress: j.ProgressPercent, ETA: j.ETASeconds}
	if j.QueuePosition != nil {
		v.Position = *j.QueuePosition
	}
	if j.Stage != nil {
		v.Stage = *j.Stage
	}
	if j.ExpiresAt != nil {
		v.ExpiresAt = *j.ExpiresAt
	}
	if j.WaitReason != nil {
		v.WaitReason = *j.WaitReason
	}
	return v, err
}
func (e *Engine) Control(_ context.Context, id, action string) error {
	switch action {
	case "pause":
		_, err := e.Pause(id)
		return err
	case "resume":
		_, err := e.Resume(id)
		return err
	}
	return jobs.ErrInvalidState
}
func (e *Engine) Result(_ context.Context, id string) (io.ReadCloser, error) {
	j, err := e.Get(id)
	if err != nil {
		return nil, err
	}
	if j.State != jobs.StateDone {
		return nil, jobs.ErrInvalidState
	}
	return os.Open(e.ResultPath(id, j.Kind))
}
func (e *Engine) Delete(_ context.Context, id string) error { return e.Manager.Delete(id) }
