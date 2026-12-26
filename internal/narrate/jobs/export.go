package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/chmouel/liseur-sync/internal/narrate/mediaoverlay"
)

var (
	// ErrLocalExport refuses exporting a local-file job over TCP.
	ErrLocalExport = errors.New("local-file jobs can only be exported over the Unix socket")
	// ErrNoSpace means the data disk cannot hold the export.
	ErrNoSpace = errors.New("not enough free disk space for the export")
	// ErrStopping refuses new exports during shutdown.
	ErrStopping = errors.New("server is stopping")
)

// ExportOptions controls a narrated EPUB export request.
type ExportOptions struct {
	AllowLocal bool
	// HasSpace reports whether the data disk can take need more bytes.
	HasSpace func(need int64) bool
}

type exportRun struct {
	done   chan struct{}
	cancel context.CancelFunc
	res    mediaoverlay.Result
	err    error
}

// NarratedPath returns the path to a job's narrated EPUB export.
func (m *Manager) NarratedPath(id string) string {
	return filepath.Join(m.JobDir(id), "book-narrated.epub")
}

func (m *Manager) exportReportPath(id string) string {
	return filepath.Join(m.JobDir(id), "overlay.json")
}

// Export returns the narrated EPUB report for a finished job, building the
// file at NarratedPath on first use. Concurrent callers share one build,
// and a finished export is reused for the job's lifetime.
func (m *Manager) Export(ctx context.Context, id string, opts ExportOptions) (mediaoverlay.Result, error) {
	m.mu.Lock()
	job, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return mediaoverlay.Result{}, ErrNotFound
	}
	if job.State != StateDone || job.Kind != KindAlign {
		m.mu.Unlock()
		return mediaoverlay.Result{}, fmt.Errorf("%w: job is %s", ErrInvalidState, job.State)
	}
	if job.Local != nil && !opts.AllowLocal {
		m.mu.Unlock()
		return mediaoverlay.Result{}, ErrLocalExport
	}
	run, ok := m.exports[id]
	if !ok {
		if m.stopping || !m.running || m.stopCtx.Err() != nil {
			m.mu.Unlock()
			return mediaoverlay.Result{}, ErrStopping
		}
		if res, err := m.cachedExport(id); err == nil {
			m.mu.Unlock()
			return res, nil
		}
		jobCopy := *job
		if opts.HasSpace != nil && !opts.HasSpace(m.exportEstimate(&jobCopy)) {
			m.mu.Unlock()
			return mediaoverlay.Result{}, ErrNoSpace
		}
		rctx, cancel := context.WithCancel(m.stopCtx)
		run = &exportRun{done: make(chan struct{}), cancel: cancel}
		m.exports[id] = run
		m.wg.Add(1)
		go m.runExport(rctx, &jobCopy, run)
	}
	m.mu.Unlock()
	select {
	case <-run.done:
	case <-ctx.Done():
		return mediaoverlay.Result{}, ctx.Err()
	}
	if run.err != nil {
		m.mu.Lock()
		_, exists := m.jobs[id]
		stopping := m.stopping
		m.mu.Unlock()
		if !exists {
			return mediaoverlay.Result{}, ErrNotFound
		}
		if stopping || m.stopCtx.Err() != nil {
			return mediaoverlay.Result{}, ErrStopping
		}
	}
	return run.res, run.err
}

func (m *Manager) cachedExport(id string) (mediaoverlay.Result, error) {
	var res mediaoverlay.Result
	if _, err := os.Stat(m.NarratedPath(id)); err != nil {
		return res, err
	}
	raw, err := os.ReadFile(m.exportReportPath(id))
	if err != nil {
		return res, err
	}
	return res, json.Unmarshal(raw, &res)
}

// exportEstimate is the size of the inputs copied into the export.
func (m *Manager) exportEstimate(job *Job) int64 {
	epubPath, src, _ := m.jobInputs(job)
	var total int64
	for _, p := range append([]string{epubPath}, src.Paths()...) {
		if st, err := os.Stat(p); err == nil {
			total += st.Size()
		}
	}
	return total
}

func (m *Manager) runExport(ctx context.Context, job *Job, run *exportRun) {
	defer m.wg.Done()
	run.res, run.err = m.buildExport(ctx, job)
	if run.err != nil && ctx.Err() == nil {
		slog.Warn("narrated EPUB export failed", "job", job.ID, "error", run.err)
	}
	m.mu.Lock()
	if m.exports[job.ID] == run {
		delete(m.exports, job.ID)
	}
	m.mu.Unlock()
	run.cancel()
	close(run.done)
}

func (m *Manager) buildExport(ctx context.Context, job *Job) (mediaoverlay.Result, error) {
	dir := m.JobDir(job.ID)
	epubPath, src, versions := m.jobInputs(job)
	if err := verifyFileVersions(src.Paths(), versions); err != nil {
		return mediaoverlay.Result{}, fmt.Errorf("%w: %v", mediaoverlay.ErrInputsChanged, err)
	}
	if _, err := os.Stat(epubPath); err != nil {
		return mediaoverlay.Result{}, fmt.Errorf("%w: %v", mediaoverlay.ErrInputsChanged, err)
	}
	tmp, err := os.CreateTemp(dir, ".narrated-*.tmp")
	if err != nil {
		return mediaoverlay.Result{}, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	res, err := mediaoverlay.Build(ctx, mediaoverlay.Inputs{
		EPUBPath:       epubPath,
		Audio:          src,
		TranscriptPath: m.ResultPath(job.ID, job.Kind),
		TempDir:        dir,
	}, tmp)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = writeJSONAtomic(m.exportReportPath(job.ID), res)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), m.NarratedPath(job.ID))
	}
	if err != nil {
		return mediaoverlay.Result{}, err
	}
	slog.Info("narrated EPUB exported", "job", job.ID, "cues", res.Cues, "word_pars", res.WordPars, "words", res.Words)
	return res, nil
}

// cancelExportLocked cancels a job's in-flight export and returns a channel
// closed once it has stopped writing to the job directory.
func (m *Manager) cancelExportLocked(id string) <-chan struct{} {
	if run, ok := m.exports[id]; ok {
		run.cancel()
		return run.done
	}
	return nil
}
