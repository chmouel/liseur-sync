package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/transcript"
)

const (
	KindAlign     = "align"
	KindGenerate  = "generate"
	KindTranslate = "translate"

	StateQueued   = "queued"
	StateRunning  = "running"
	StatePausing  = "pausing"
	StatePaused   = "paused"
	StateDone     = "done"
	StateFailed   = "failed"
	StateMismatch = "mismatch"
)

var (
	ErrNotFound     = errors.New("unknown or expired job")
	ErrInvalidState = errors.New("invalid job state")

	uploadDirRe = regexp.MustCompile(`^upload-[0-9a-f]{32}$`)
	jobDirRe    = regexp.MustCompile(`^job-[0-9a-f]{32}$`)
)

// IsActive reports whether a job state is queued, running, or pausing.
func IsActive(state string) bool {
	return state == StateQueued || state == StateRunning || state == StatePausing
}

// LocalInputs stores validated local filesystem paths for Unix socket jobs.
type LocalInputs struct {
	EPUB    string        `json:"epub"`
	M4B     string        `json:"m4b,omitempty"`
	Tracks  []string      `json:"tracks,omitempty"`
	Version []FileVersion `json:"version"`
}

// Job is the persistent job record stored in <job-dir>/job.json.
type Job struct {
	TranslationOptions *generate.TranslationOptions  `json:"translation_options,omitempty"`
	Translation        *generate.TranslationProgress `json:"translation,omitempty"`
	Kind               string                        `json:"kind"`
	Options            *generate.Options             `json:"options,omitempty"`
	Generation         *generate.Progress            `json:"generation,omitempty"`
	ID                 string                        `json:"id"`
	Language           *string                       `json:"language"`
	EPUBSHA256         string                        `json:"epub_sha256"`
	CreatedAt          float64                       `json:"created_at"`
	State              string                        `json:"state"`
	SavedMS            int64                         `json:"saved_ms"`
	DurationMS         int64                         `json:"duration_ms"`
	ExpiresAt          *float64                      `json:"expires_at"`
	Error              *string                       `json:"error"`
	UpdatedAt          *float64                      `json:"updated_at"`
	QueuedAt           *float64                      `json:"queued_at"`
	StartedAt          *float64                      `json:"started_at"`
	Alignment          *alignment.Summary            `json:"alignment"`
	Local              *LocalInputs                  `json:"local,omitempty"`
	DedupKey           string                        `json:"dedup_key,omitempty"`
}

// Snapshot is the public JSON view of a Job matching openapi.yaml.
type Snapshot struct {
	Translation     *generate.TranslationProgress `json:"translation,omitempty"`
	Kind            string                        `json:"kind"`
	ResultType      string                        `json:"result_type"`
	Generation      *generate.Progress            `json:"generation,omitempty"`
	ID              string                        `json:"id"`
	State           string                        `json:"state"`
	Stage           *string                       `json:"stage"`
	Language        *string                       `json:"language"`
	EPUBSHA256      string                        `json:"epub_sha256"`
	CreatedAt       float64                       `json:"created_at"`
	UpdatedAt       *float64                      `json:"updated_at"`
	QueuedAt        *float64                      `json:"queued_at"`
	StartedAt       *float64                      `json:"started_at"`
	ExpiresAt       *float64                      `json:"expires_at"`
	QueuePosition   *int                          `json:"queue_position"`
	SavedMS         int64                         `json:"saved_ms"`
	DurationMS      int64                         `json:"duration_ms"`
	ProgressPercent *float64                      `json:"progress_percent"`
	SpeedX          *float64                      `json:"speed_x"`
	ETASeconds      *int                          `json:"eta_seconds"`
	WaitReason      *string                       `json:"wait_reason"`
	Alignment       *alignment.Summary            `json:"alignment"`
	ErrorCode       *string                       `json:"error_code"`
	Error           *string                       `json:"error"`
	Links           map[string]string             `json:"links"`
}

// Config configures the persistent job manager.
type Config struct {
	Disabled     bool
	Verbose      bool
	DataDir      string
	Language     *string
	ChunkSeconds int
	CPULimit     int
	Retention    time.Duration
	Engine       EmissionEngine
	Provider     EngineProvider
	OpenAI       generate.Client
}

// Manager owns the FIFO queue, single worker, persistent job metadata, and change notifications.
type Manager struct {
	cfg      Config
	dataDir  string
	retire   func()
	instance string

	mu       sync.Mutex
	jobs     map[string]*Job
	queue    []string
	stopping bool
	running  bool

	// Active worker runtime state (protected by mu).
	activeJobID  string
	activeStage  string
	activeSpeed  *float64
	activeReason string
	activeCancel context.CancelFunc

	// Narrated EPUB exports in progress, by job ID (protected by mu).
	exports map[string]*exportRun

	// Broadcast channel closed and replaced on every state change.
	changedCh chan struct{}

	lockFile *os.File
	wg       sync.WaitGroup
	stopCtx  context.Context
	stopFn   context.CancelFunc
}

// NewManager creates a Manager. Call Start to acquire the data-dir lock, restore jobs, and launch the worker.
func NewManager(cfg Config) *Manager {
	if cfg.ChunkSeconds < 10 || cfg.ChunkSeconds > 300 {
		cfg.ChunkSeconds = 30
	}
	if cfg.Retention <= 0 {
		cfg.Retention = 24 * time.Hour
	}
	return &Manager{
		cfg:       cfg,
		dataDir:   cfg.DataDir,
		instance:  NewHexID(),
		jobs:      make(map[string]*Job),
		exports:   make(map[string]*exportRun),
		changedCh: make(chan struct{}),
	}
}

// NewHexID returns a random 32-character lowercase hexadecimal ID.
func NewHexID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// InstanceID returns this server instance's unique hex identifier.
func (m *Manager) InstanceID() string {
	return m.instance
}

// RetentionSeconds returns the configured job retention in whole seconds.
func (m *Manager) RetentionSeconds() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int(m.cfg.Retention.Seconds())
}

// DefaultLanguage returns the server default language hint (may be nil).
func (m *Manager) DefaultLanguage() *string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Language
}

// DataDir returns the job storage directory.
func (m *Manager) DataDir() string {
	return m.dataDir
}

// JobDir returns the directory for a given job ID.
func (m *Manager) JobDir(id string) string {
	return filepath.Join(m.dataDir, "job-"+id)
}

func resultType(kind string) string {
	if kind == KindTranslate {
		return "epub"
	}
	if kind == KindGenerate {
		return "m4b"
	}
	return "narrate"
}

func (m *Manager) ResultPath(id, kind string) string {
	if kind == KindTranslate {
		return filepath.Join(m.JobDir(id), "translated.epub")
	}
	return filepath.Join(m.JobDir(id), "book."+resultType(kind))
}

// Reconfigure leaves the running job on its original settings. Only the
// worker can hold an old model open, and it runs one job at a time.
func (m *Manager) Reconfigure(cfg Config, releaseOld func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg = cfg
	if releaseOld != nil {
		if m.activeJobID != "" && m.retire == nil {
			m.retire = releaseOld
		} else {
			releaseOld()
		}
	}
	m.notifyLocked()
}

// Start locks the data directory, restores persisted jobs, cleans up expired ones,
// and starts the background worker and reaper goroutines.
func (m *Manager) Start(ctx context.Context) error {
	if err := os.MkdirAll(m.dataDir, 0o700); err != nil {
		return err
	}
	lockPath := filepath.Join(m.dataDir, ".lock")
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lf.Close()
		return fmt.Errorf("data dir %s is already locked by another server: %w", m.dataDir, err)
	}
	m.lockFile = lf

	if err := m.restore(); err != nil {
		_ = m.lockFile.Close()
		return err
	}
	m.Cleanup()

	m.stopCtx, m.stopFn = context.WithCancel(ctx)
	m.mu.Lock()
	m.running = true
	m.mu.Unlock()

	m.wg.Add(2)
	go m.workerLoop()
	go m.reaperLoop()
	return nil
}

// Stop gracefully stops the worker (finishing the current chunk), waits for goroutines,
// and releases the data directory lock.
func (m *Manager) Stop() {
	m.mu.Lock()
	m.stopping = true
	if m.activeCancel != nil {
		m.activeCancel()
	}
	m.notifyLocked()
	m.mu.Unlock()

	if m.stopFn != nil {
		m.stopFn()
	}
	m.wg.Wait()

	m.mu.Lock()
	m.running = false
	m.mu.Unlock()

	if m.lockFile != nil {
		_ = syscall.Flock(int(m.lockFile.Fd()), syscall.LOCK_UN)
		_ = m.lockFile.Close()
		m.lockFile = nil
	}
}

// Health returns (ready, busy, queued).
func (m *Manager) Health() (bool, bool, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ready := !m.stopping && m.running
	busy := m.activeJobID != ""
	return ready, busy, len(m.queue)
}

// Stopping reports whether the manager is shutting down.
func (m *Manager) Stopping() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopping
}

// Changed returns a channel that is closed on the next job state change.
func (m *Manager) Changed() <-chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.changedCh
}

func (m *Manager) notifyLocked() {
	close(m.changedCh)
	m.changedCh = make(chan struct{})
}

// Enqueue promotes a prepared staging directory into a live queued job.
// When dedupKey matches a queued, running, or paused job, the staging directory
// is discarded and that job is returned instead (a paused one is resumed).
func (m *Manager) Enqueue(id string, stagingDir string, language *string, epubSHA256, dedupKey string, local *LocalInputs) (Snapshot, error) {
	return m.enqueue(stagingDir, &Job{
		ID: id, Kind: KindAlign, Language: language,
		EPUBSHA256: epubSHA256, DedupKey: dedupKey,
		Local: local,
	})
}

func (m *Manager) EnqueueGeneration(id, stagingDir, epubSHA256, dedupKey string, opts generate.Options) (Snapshot, error) {
	var language *string
	if opts.Language != "" {
		language = &opts.Language
	}
	return m.enqueue(stagingDir, &Job{
		ID: id, Kind: KindGenerate, Language: language,
		EPUBSHA256: epubSHA256, DedupKey: dedupKey,
		Options:    &opts,
		Generation: &generate.Progress{Preview: opts.Preview},
	})
}

func (m *Manager) EnqueueTranslation(id, stagingDir, epubSHA256, dedupKey string, opts generate.TranslationOptions) (Snapshot, error) {
	return m.enqueue(stagingDir, &Job{
		ID: id, Kind: KindTranslate, Language: &opts.Language,
		EPUBSHA256: epubSHA256, DedupKey: dedupKey,
		TranslationOptions: &opts,
		Translation:        &generate.TranslationProgress{Preview: opts.Preview, Quality: opts.Quality},
	})
}

func (m *Manager) enqueue(stagingDir string, job *Job) (Snapshot, error) {
	id := job.ID
	m.mu.Lock()
	if snap, ok, err := m.reuseDuplicateLocked(job.DedupKey); ok || err != nil {
		m.mu.Unlock()
		if ok {
			_ = os.RemoveAll(stagingDir)
		}
		return snap, err
	}
	defer m.mu.Unlock()

	if m.stopping || len(m.queue) >= 64 || m.jobs[id] != nil {
		return Snapshot{}, ErrInvalidState
	}
	now := float64(time.Now().UnixNano()) / 1e9
	job.CreatedAt = now
	job.UpdatedAt = &now
	job.QueuedAt = &now
	job.State = StateQueued
	if err := writeJobFile(stagingDir, job); err != nil {
		return Snapshot{}, err
	}
	targetDir := m.JobDir(id)
	if err := os.Rename(stagingDir, targetDir); err != nil {
		return Snapshot{}, err
	}

	m.jobs[id] = job
	m.queue = append(m.queue, id)
	m.notifyLocked()
	source := "upload"
	if job.Local != nil {
		source = "local"
	}
	slog.Info("job queued", "job", id, "source", source, "queue_depth", len(m.queue))
	return m.snapshotLocked(job), nil
}

// reuseDuplicateLocked returns the queued, running, or paused job matching
// dedupKey, resuming it if paused.
func (m *Manager) reuseDuplicateLocked(dedupKey string) (Snapshot, bool, error) {
	if dedupKey == "" {
		return Snapshot{}, false, nil
	}
	var match *Job
	for _, existing := range m.jobs {
		if existing.DedupKey != dedupKey {
			continue
		}
		if existing.State == StateQueued || existing.State == StateRunning {
			match = existing
			break
		}
		// A replacement may already be queued if submitted during a pause.
		if existing.State == StatePaused {
			match = existing
		}
	}
	if match == nil {
		return Snapshot{}, false, nil
	}
	if match.State == StatePaused {
		if err := m.resumeLocked(match); err != nil {
			return Snapshot{}, false, err
		}
	}
	slog.Info("duplicate job submission", "job", match.ID, "state", match.State)
	return m.snapshotLocked(match), true, nil
}

// Get returns the current snapshot of job id.
func (m *Manager) Get(id string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	return m.snapshotLocked(job), nil
}

// Pause pauses a queued job immediately or transitions a running job to pausing.
func (m *Manager) Pause(id string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	switch job.State {
	case StateRunning:
		if err := m.saveLocked(job, StatePausing); err != nil {
			return Snapshot{}, err
		}
		if m.activeCancel != nil {
			m.activeCancel()
		}
	case StateQueued:
		if err := m.saveLocked(job, StatePaused); err != nil {
			return Snapshot{}, err
		}
	default:
		return Snapshot{}, fmt.Errorf("%w: cannot pause a %s job", ErrInvalidState, job.State)
	}
	return m.snapshotLocked(job), nil
}

// Resume re-queues a paused or failed job at the back of the FIFO queue.
func (m *Manager) Resume(id string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	if job.State != StatePaused && job.State != StateFailed {
		return Snapshot{}, fmt.Errorf("%w: cannot resume a %s job", ErrInvalidState, job.State)
	}
	if err := m.resumeLocked(job); err != nil {
		return Snapshot{}, err
	}
	return m.snapshotLocked(job), nil
}

func (m *Manager) resumeLocked(job *Job) error {
	next := *job
	if err := m.saveLocked(&next, StateQueued); err != nil {
		return err
	}
	*job = next
	return nil
}

// Delete removes a finished, paused, failed, or mismatched job and its directory.
func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	job, ok := m.jobs[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotFound
	}
	if IsActive(job.State) {
		m.mu.Unlock()
		return fmt.Errorf("%w: job is still active", ErrInvalidState)
	}
	delete(m.jobs, id)
	exporting := m.cancelExportLocked(id)
	m.notifyLocked()
	m.mu.Unlock()
	if exporting != nil {
		<-exporting
	}
	return os.RemoveAll(m.JobDir(id))
}

// Cleanup deletes expired jobs whose expires_at <= now.
func (m *Manager) Cleanup() {
	now := float64(time.Now().UnixNano()) / 1e9
	m.mu.Lock()
	var expired []string
	var exporting []<-chan struct{}
	for id, job := range m.jobs {
		if job.ExpiresAt != nil && *job.ExpiresAt <= now && !IsActive(job.State) {
			expired = append(expired, id)
			delete(m.jobs, id)
			if done := m.cancelExportLocked(id); done != nil {
				exporting = append(exporting, done)
			}
		}
	}
	if len(expired) > 0 {
		m.notifyLocked()
	}
	m.mu.Unlock()

	for _, done := range exporting {
		<-done
	}
	for _, id := range expired {
		_ = os.RemoveAll(m.JobDir(id))
	}
}

// ExpireNow is a test helper to force-expire a job immediately.
func (m *Manager) ExpireNow(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job, ok := m.jobs[id]; ok {
		past := float64(time.Now().Add(-time.Second).UnixNano()) / 1e9
		job.ExpiresAt = &past
	}
}

func (m *Manager) restore() error {
	entries, err := os.ReadDir(m.dataDir)
	if err != nil {
		return err
	}
	var restored []*Job
	for _, entry := range entries {
		name := entry.Name()
		full := filepath.Join(m.dataDir, name)
		info, err := os.Lstat(full)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			continue
		}
		if uploadDirRe.MatchString(name) {
			_ = os.RemoveAll(full)
			continue
		}
		if !jobDirRe.MatchString(name) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(full, "job.json"))
		if err != nil {
			continue
		}
		var job Job
		if err := json.Unmarshal(raw, &job); err != nil {
			continue
		}
		if m.JobDir(job.ID) != full {
			continue
		}
		if job.Kind == "" {
			job.Kind = KindAlign
		}
		if job.Kind == KindGenerate && (job.Options == nil || job.Generation == nil) {
			continue
		}
		if job.Kind == KindTranslate && (job.TranslationOptions == nil || job.Translation == nil) {
			continue
		}
		m.jobs[job.ID] = &job
		restored = append(restored, &job)
	}

	sort.Slice(restored, func(i, j int) bool {
		qi := restored[i].CreatedAt
		if restored[i].QueuedAt != nil {
			qi = *restored[i].QueuedAt
		}
		qj := restored[j].CreatedAt
		if restored[j].QueuedAt != nil {
			qj = *restored[j].QueuedAt
		}
		return qi < qj
	})

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, job := range restored {
		if IsActive(job.State) {
			if _, err := os.Stat(m.ResultPath(job.ID, job.Kind)); err == nil {
				_ = m.saveLocked(job, StateDone)
			} else if _, err := os.Stat(filepath.Join(m.JobDir(job.ID), "managed")); job.State == StatePausing || !errors.Is(err, os.ErrNotExist) {
				_ = m.saveLocked(job, StatePaused)
			} else {
				// Both queued and running records already persist the intent to run.
				job.State = StateQueued
				m.queue = append(m.queue, job.ID)
			}
		} else if job.State == StatePaused && job.ExpiresAt != nil {
			// Older versions gave paused jobs an expiry.
			job.ExpiresAt = nil
			_ = writeJobFile(m.JobDir(job.ID), job)
		}
	}
	return nil
}

func (m *Manager) saveLocked(job *Job, newState string) error {
	if job.State == StateQueued {
		m.removeFromQueueLocked(job.ID)
	}
	now := float64(time.Now().UnixNano()) / 1e9
	job.UpdatedAt = &now
	if newState == StateRunning && job.StartedAt == nil {
		job.StartedAt = &now
	}
	if newState == StateDone && job.Kind == KindAlign {
		if hdr, err := transcript.ReadHeader(m.ResultPath(job.ID, job.Kind)); err == nil {
			job.Alignment = hdr.Alignment
			job.DurationMS = hdr.DurationMS
			if job.SavedMS == 0 {
				job.SavedMS = hdr.DurationMS
			}
		}
	}
	if newState == StateQueued && !IsActive(job.State) {
		job.QueuedAt = &now
	}
	job.State = newState
	if newState == StateQueued {
		job.Error = nil
	}
	if IsActive(newState) || newState == StatePaused {
		job.ExpiresAt = nil
	} else {
		exp := now + m.cfg.Retention.Seconds()
		job.ExpiresAt = &exp
	}
	if err := writeJobFile(m.JobDir(job.ID), job); err != nil {
		return err
	}
	if newState == StateQueued {
		m.queue = append(m.queue, job.ID)
	}
	m.notifyLocked()
	return nil
}

func (m *Manager) removeFromQueueLocked(id string) {
	for i, qid := range m.queue {
		if qid == id {
			m.queue = append(m.queue[:i], m.queue[i+1:]...)
			return
		}
	}
}

func (m *Manager) snapshotLocked(job *Job) Snapshot {
	base := "/jobs/" + job.ID
	links := map[string]string{
		"status": base,
		"events": base + "/events",
		"result": base + "/result",
	}
	switch job.State {
	case StateQueued, StateRunning:
		links["pause"] = base + "/pause"
	case StatePaused, StateFailed:
		links["resume"] = base + "/resume"
	}

	var percent *float64
	if job.State == StateDone {
		p := 100.0
		percent = &p
	} else if tr := job.Translation; tr != nil && tr.Paragraphs > 0 {
		p := math.Round(float64(tr.Completed)*10000/float64(tr.Paragraphs)) / 100
		percent = &p
	} else if g := job.Generation; g != nil && g.Clips > 0 {
		p := math.Round(float64(g.Completed)*10000/float64(g.Clips)) / 100
		percent = &p
	} else if job.DurationMS > 0 {
		p := math.Min(100.0, math.Round(float64(job.SavedMS)*10000.0/float64(job.DurationMS))/100.0)
		percent = &p
	}

	var stage, waitReason *string
	var speed *float64
	var eta *int
	if m.activeJobID == job.ID {
		if m.activeStage != "" {
			s := m.activeStage
			stage = &s
		}
		if m.activeReason != "" {
			r := m.activeReason
			waitReason = &r
		}
		if m.activeSpeed != nil && *m.activeSpeed > 0 && waitReason == nil && job.State == StateRunning {
			sp := math.Round(*m.activeSpeed*100) / 100
			speed = &sp
			remSec := float64(max(int64(0), job.DurationMS-job.SavedMS)) / 1000.0
			e := int(math.Round(remSec / *m.activeSpeed))
			eta = &e
		}
	}

	var qPos *int
	if job.State == StateQueued {
		for i, qid := range m.queue {
			if qid == job.ID {
				pos := i + 1
				qPos = &pos
				break
			}
		}
	}

	var errCode *string
	switch job.State {
	case StateMismatch:
		c := "book_mismatch"
		errCode = &c
	case StateFailed:
		c := "processing_failed"
		errCode = &c
	}

	return Snapshot{
		Kind:            job.Kind,
		ResultType:      resultType(job.Kind),
		Generation:      job.Generation,
		Translation:     job.Translation,
		ID:              job.ID,
		State:           job.State,
		Stage:           stage,
		Language:        job.Language,
		EPUBSHA256:      job.EPUBSHA256,
		CreatedAt:       job.CreatedAt,
		UpdatedAt:       job.UpdatedAt,
		QueuedAt:        job.QueuedAt,
		StartedAt:       job.StartedAt,
		ExpiresAt:       job.ExpiresAt,
		QueuePosition:   qPos,
		SavedMS:         job.SavedMS,
		DurationMS:      job.DurationMS,
		ProgressPercent: percent,
		SpeedX:          speed,
		ETASeconds:      eta,
		WaitReason:      waitReason,
		Alignment:       job.Alignment,
		ErrorCode:       errCode,
		Error:           job.Error,
		Links:           links,
	}
}

func (m *Manager) reaperLoop() {
	defer m.wg.Done()
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCtx.Done():
			return
		case <-ticker.C:
			m.Cleanup()
		}
	}
}

func (m *Manager) workerLoop() {
	defer m.wg.Done()
	for {
		m.mu.Lock()
		for !m.stopping && (m.cfg.Disabled || len(m.queue) == 0) {
			ch := m.changedCh
			m.mu.Unlock()
			select {
			case <-m.stopCtx.Done():
				return
			case <-ch:
			}
			m.mu.Lock()
		}
		if m.stopping {
			m.mu.Unlock()
			return
		}
		jobID := m.queue[0]
		m.queue = m.queue[1:]
		job, ok := m.jobs[jobID]
		if !ok || job.State != StateQueued {
			m.mu.Unlock()
			continue
		}

		jobCtx, cancel := context.WithCancel(m.stopCtx)
		m.activeJobID = job.ID
		m.activeStage = "preparing"
		m.activeSpeed = nil
		m.activeReason = ""
		m.activeCancel = cancel
		_ = m.saveLocked(job, StateRunning)
		cfg := m.cfg
		m.mu.Unlock()

		m.runJob(jobCtx, job, cfg)
		cancel()

		m.mu.Lock()
		if m.retire != nil {
			m.retire()
			m.retire = nil
		}
		m.activeJobID = ""
		m.activeStage = ""
		m.activeSpeed = nil
		m.activeReason = ""
		m.activeCancel = nil
		m.notifyLocked()
		m.mu.Unlock()
	}
}

// jobInputs resolves a job's EPUB, recording, and local file versions.
func (m *Manager) jobInputs(job *Job) (string, audio.Source, []FileVersion) {
	if job.Local != nil {
		if len(job.Local.Tracks) > 0 {
			return job.Local.EPUB, audio.Source{Tracks: job.Local.Tracks}, job.Local.Version
		}
		return job.Local.EPUB, audio.Source{Single: job.Local.M4B}, job.Local.Version
	}
	dir := m.JobDir(job.ID)
	m4bPath := filepath.Join(dir, "book.m4b")
	if _, err := os.Stat(m4bPath); err == nil {
		return filepath.Join(dir, "book.epub"), audio.Source{Single: m4bPath}, nil
	}
	tracks, _ := filepath.Glob(filepath.Join(dir, "track-*"))
	sort.Strings(tracks)
	return filepath.Join(dir, "book.epub"), audio.Source{Tracks: tracks}, nil
}

func (m *Manager) runAlignment(ctx context.Context, job *Job, cfg Config) error {
	dir := m.JobDir(job.ID)
	epubPath, src, versions := m.jobInputs(job)

	gate := NewCPUGate(cfg.CPULimit, func(reason string) {
		m.mu.Lock()
		if m.activeJobID == job.ID {
			m.activeReason = reason
			m.notifyLocked()
		}
		m.mu.Unlock()
	})

	prog := &jobProgress{mgr: m, job: job}
	_, _, err := RunPipeline(ctx, PipelineConfig{
		EPUBPath:         epubPath,
		EPUBSHA256:       job.EPUBSHA256,
		Audio:            src,
		RecordingVersion: versions,
		Language:         job.Language,
		DefaultLanguage:  cfg.Language,
		ChunkSeconds:     cfg.ChunkSeconds,
		OutputPath:       m.ResultPath(job.ID, job.Kind),
		EmissionsDir:     filepath.Join(dir, "emissions"),
		Engine:           cfg.Engine,
		Provider:         cfg.Provider,
		Gate:             gate,
		Progress:         prog,
	})

	return err
}

func (m *Manager) runGeneration(ctx context.Context, job *Job, cfg Config) error {
	var fallback string
	if cfg.Language != nil {
		fallback = *cfg.Language
	}
	dir := m.JobDir(job.ID)
	return cfg.OpenAI.Run(ctx, dir, *job.Options, fallback, job.Generation.Usage, func(stage, lang string, p generate.Progress) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.stageLocked(stage)
		job.Language = &lang
		job.Generation = &p
		now := float64(time.Now().UnixNano()) / 1e9
		job.UpdatedAt = &now
		m.notifyLocked()
		return writeJobFile(dir, job)
	})
}

func (m *Manager) runJob(ctx context.Context, job *Job, cfg Config) {
	slog.Info("job started", "job", job.ID, "kind", job.Kind)
	var err error
	switch job.Kind {
	case KindTranslate:
		dir := m.JobDir(job.ID)
		err = cfg.OpenAI.Translate(ctx, dir, m.ResultPath(job.ID, job.Kind), *job.TranslationOptions, job.Translation.Usage, func(stage string, p generate.TranslationProgress) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.stageLocked(stage)
			job.Translation = &p
			now := float64(time.Now().UnixNano()) / 1e9
			job.UpdatedAt = &now
			m.notifyLocked()
			return writeJobFile(dir, job)
		})
	case KindGenerate:
		err = m.runGeneration(ctx, job, cfg)
	default:
		err = m.runAlignment(ctx, job, cfg)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil {
		if err := m.saveLocked(job, StateDone); err == nil {
			slog.Info("job finished", "job", job.ID, "kind", job.Kind)
		}
		return
	}
	if errors.Is(err, alignment.ErrMismatch) {
		msg := err.Error()
		job.Error = &msg
		slog.Warn("job mismatch", "job", job.ID, "reason", msg)
		_ = m.saveLocked(job, StateMismatch)
		return
	}
	if errors.Is(err, context.Canceled) {
		if job.State == StatePausing {
			slog.Info("job paused", "job", job.ID, "saved_ms", job.SavedMS)
			_ = m.saveLocked(job, StatePaused)
		} else {
			// Server shutting down: keep as running so next startup re-queues it.
			_ = m.saveLocked(job, StateRunning)
		}
		return
	}
	slog.Error("job failed", "job", job.ID, "err", err)
	msg := "Unable to process book. Check the files and server logs."
	if job.Kind == KindGenerate || job.Kind == KindTranslate {
		msg = err.Error()
	}
	job.Error = &msg
	_ = m.saveLocked(job, StateFailed)
}

func (m *Manager) stageLocked(stage string) {
	if m.cfg.Verbose && m.activeStage != stage {
		slog.Info("job stage", "job", m.activeJobID, "stage", stage)
	}
	m.activeStage = stage
}

type jobProgress struct {
	mgr *Manager
	job *Job
}

func (p *jobProgress) OnStage(stage string, durationMS int64) {
	p.mgr.mu.Lock()
	defer p.mgr.mu.Unlock()
	if p.mgr.activeJobID != p.job.ID {
		return
	}
	p.mgr.stageLocked(stage)
	if durationMS > 0 {
		p.job.DurationMS = durationMS
	}
	now := float64(time.Now().UnixNano()) / 1e9
	p.job.UpdatedAt = &now
	p.mgr.notifyLocked()
}

func (p *jobProgress) OnProgress(savedMS, durationMS int64, speedX *float64) {
	p.mgr.mu.Lock()
	defer p.mgr.mu.Unlock()
	if p.mgr.activeJobID != p.job.ID {
		return
	}
	p.mgr.stageLocked("transcribing")
	p.mgr.activeSpeed = speedX
	p.job.SavedMS = savedMS
	if durationMS > 0 {
		p.job.DurationMS = durationMS
	}
	now := float64(time.Now().UnixNano()) / 1e9
	p.job.UpdatedAt = &now
	_ = writeJobFile(p.mgr.JobDir(p.job.ID), p.job)
	p.mgr.notifyLocked()
}

func writeJobFile(dir string, job *Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "job.tmp")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "job.json"))
}

// StatFileVersion returns the FileVersion for a regular non-symlink file.
func StatFileVersion(path string) (FileVersion, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return FileVersion{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return FileVersion{}, os.ErrNotExist
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return FileVersion{Size: info.Size(), MtimeNS: info.ModTime().UnixNano()}, nil
	}
	return FileVersion{
		Dev:     uint64(st.Dev), //nolint:unconvert // Dev is signed on Darwin.
		Ino:     st.Ino,
		Size:    info.Size(),
		MtimeNS: info.ModTime().UnixNano(),
	}, nil
}

func verifyFileVersions(paths []string, want []FileVersion) error {
	if len(want) == 0 {
		return nil
	}
	if len(paths) != len(want) {
		return errors.New("recording changed since submission")
	}
	for i, p := range paths {
		got, err := StatFileVersion(p)
		if err != nil || got != want[i] {
			return errors.New("recording changed since submission")
		}
	}
	return nil
}

// IsValidJobID validates a 32-char lowercase hex job ID.
func IsValidJobID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// ValidateLanguage validates a 2-3 lowercase ASCII language code.
func ValidateLanguage(lang string) bool {
	if len(lang) < 2 || len(lang) > 3 {
		return false
	}
	for i := 0; i < len(lang); i++ {
		if lang[i] < 'a' || lang[i] > 'z' {
			return false
		}
	}
	return true
}

// TrackExtensionAllowed checks whether ext (lowercase with leading dot) is an allowed track format.
func TrackExtensionAllowed(ext string) bool {
	_, ok := audio.TrackFormats[strings.ToLower(ext)]
	return ok
}
