package jobs_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
)

type countingEngine struct {
	vocab         *ctc.Vocab
	modelID       string
	sha           string
	text          string
	speechStartMS int64
	delay         time.Duration
	calls         atomic.Int32
}

func (e *countingEngine) Vocab() *ctc.Vocab { return e.vocab }
func (e *countingEngine) Info() ctc.ModelInfo {
	return ctc.ModelInfo{
		ID:            e.modelID,
		SHA256:        e.sha,
		SampleRate:    16000,
		StrideSamples: 320,
		VocabSize:     e.vocab.Size(),
	}
}

func (e *countingEngine) EmitPCM16(pcm []byte, startMS, endMS int64) (*ctc.Emissions, error) {
	e.calls.Add(1)
	if e.delay > 0 {
		time.Sleep(e.delay)
	}
	frames := max(10, int((endMS-startMS)/20))
	V := e.vocab.Size()
	data := make([]float32, frames*V)
	// Slice e.text proportionally to [startMS, endMS) over total 25000ms.
	totalMS := int64(25000)
	c0 := int((startMS - e.speechStartMS) * int64(len(e.text)) / totalMS)
	c1 := int((endMS - e.speechStartMS) * int64(len(e.text)) / totalMS)
	c0 = max(0, min(c0, len(e.text)))
	c1 = max(c0, min(c1, len(e.text)))
	sub := e.text[c0:c1]

	var seq []int
	prev := -1
	for _, r := range sub {
		id, ok := e.vocab.CharID(r)
		if !ok {
			continue
		}
		if id == prev {
			seq = append(seq, e.vocab.BlankID)
		}
		seq = append(seq, id)
		prev = id
	}
	for t := 0; t < frames; t++ {
		target := e.vocab.BlankID
		if len(seq) > 0 && t >= 2 && t < frames-2 {
			idx := (t - 2) * len(seq) / max(1, frames-4)
			if idx >= len(seq) {
				idx = len(seq) - 1
			}
			target = seq[idx]
		}
		for c := 0; c < V; c++ {
			if c == target {
				data[t*V+c] = 8.0
			} else {
				data[t*V+c] = -2.0
			}
		}
	}
	ctc.LogSoftmaxInPlace(data, frames, V)
	return &ctc.Emissions{
		StartMS:       startMS,
		EndMS:         endMS,
		SampleRate:    16000,
		StrideSamples: 320,
		Frames:        frames,
		Vocab:         V,
		Data:          data,
	}, nil
}

func makeSmallEPUB(t *testing.T, path, text string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mw, _ := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	_, _ = mw.Write([]byte("application/epub+zip"))
	add := func(name, content string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	add("META-INF/container.xml", `<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="package.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	add("package.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:language>en</dc:language></metadata><manifest><item id="ch1" href="ch.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="ch1"/></spine></package>`)
	add("ch.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>`+text+`</p></body></html>`)
	_ = zw.Close()
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckpointReuseAndInvalidation(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	emDir := filepath.Join(dir, "emissions")
	key := jobs.CheckpointKey{
		ModelID:              "m1",
		ModelSHA256:          "aaa",
		AudioSHA256:          "ccc",
		SampleRate:           16000,
		StrideSamples:        320,
		ChunkSeconds:         30,
		PreprocessingVersion: 1,
	}
	em := &ctc.Emissions{
		StartMS: 0, EndMS: 1000, SampleRate: 16000, StrideSamples: 320,
		Frames: 2, Vocab: 3, Data: []float32{-1, -2, -3, -1, -2, -3},
	}
	if err := os.MkdirAll(emDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := ctc.WriteEmissions(filepath.Join(emDir, jobs.ChunkFilename(0)), em); err != nil {
		t.Fatal(err)
	}
	m := &jobs.CheckpointManifest{
		Key:    key,
		Chunks: []jobs.ChunkMeta{{Index: 0, StartMS: 0, EndMS: 1000, File: jobs.ChunkFilename(0)}},
	}
	if err := jobs.SaveCheckpoint(emDir, m); err != nil {
		t.Fatal(err)
	}

	// Matching key reloads the chunk.
	loaded, err := jobs.LoadCheckpoint(emDir, key)
	if err != nil || loaded == nil || len(loaded.Chunks) != 1 {
		t.Fatalf("expected valid checkpoint with 1 chunk, got %+v err=%v", loaded, err)
	}

	// Different model SHA invalidates the checkpoint.
	otherKey := key
	otherKey.ModelSHA256 = "different"
	invalid, err := jobs.LoadCheckpoint(emDir, otherKey)
	if err != nil || invalid != nil {
		t.Fatalf("expected nil for incompatible checkpoint, got %+v err=%v", invalid, err)
	}
}

func TestPauseRestartAndResumeFromCheckpoint(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	tmp := t.TempDir()
	dataDir := filepath.Join(tmp, "jobs")
	text := "The rain had stopped and the morning sun shone brightly over the quiet valley. A cool breeze carried the scent of pine trees along the narrow mountain road. We walked slowly toward the old stone bridge beside the river."

	// Create 25s audio split into 10s chunks (3 chunks total) so we can pause after chunk 1.
	m4bPath := filepath.Join(tmp, "book.m4b")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=25", m4bPath).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v: %s", err, out)
	}
	epubPath := filepath.Join(tmp, "book.epub")
	makeSmallEPUB(t, epubPath, text)

	eng := &countingEngine{
		vocab:   ctc.DefaultEnglishVocab(),
		modelID: "test-ctc",
		sha:     "111",
		text:    epub.NormalizeForModel(text),
		delay:   120 * time.Millisecond,
	}

	mgr := jobs.NewManager(jobs.Config{
		DataDir:      dataDir,
		ChunkSeconds: 10,
		Engine:       eng,
	})
	if err := mgr.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	id := jobs.NewHexID()
	staging := filepath.Join(dataDir, "upload-"+id)
	_ = os.MkdirAll(staging, 0o700)
	epubRaw, _ := os.ReadFile(epubPath)
	m4bRaw, _ := os.ReadFile(m4bPath)
	_ = os.WriteFile(filepath.Join(staging, "book.epub"), epubRaw, 0o600)
	_ = os.WriteFile(filepath.Join(staging, "book.m4b"), m4bRaw, 0o600)

	snap, err := mgr.Enqueue(id, staging, nil, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Wait until at least 1 chunk is saved, then pause.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		cur, _ := mgr.Get(snap.ID)
		if cur.SavedMS > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := mgr.Pause(snap.ID); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		cur, _ := mgr.Get(snap.ID)
		if cur.State == jobs.StatePaused {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	pausedSnap, _ := mgr.Get(snap.ID)
	if pausedSnap.State != jobs.StatePaused || pausedSnap.SavedMS == 0 {
		t.Fatalf("expected paused with saved_ms > 0, got %+v", pausedSnap)
	}
	if pausedSnap.ExpiresAt != nil {
		t.Fatalf("paused job must not expire, got expires_at=%v", *pausedSnap.ExpiresAt)
	}
	callsBeforeRestart := eng.calls.Load()
	mgr.Stop()

	// Simulate a paused job.json written by an older version with a past expiry.
	jobFile := filepath.Join(mgr.JobDir(snap.ID), "job.json")
	raw, err := os.ReadFile(jobFile)
	if err != nil {
		t.Fatal(err)
	}
	legacy := strings.Replace(string(raw), `"expires_at":null`, `"expires_at":1`, 1)
	if legacy == string(raw) {
		t.Fatalf("job.json has no expires_at:null: %s", raw)
	}
	if err := os.WriteFile(jobFile, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	// Restart a fresh manager on the same dataDir: paused job must remain paused.
	eng2 := &countingEngine{
		vocab:   ctc.DefaultEnglishVocab(),
		modelID: "test-ctc",
		sha:     "111",
		text:    epub.NormalizeForModel(text),
	}
	mgr2 := jobs.NewManager(jobs.Config{
		DataDir:      dataDir,
		ChunkSeconds: 10,
		Engine:       eng2,
	})
	if err := mgr2.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer mgr2.Stop()

	restored, err := mgr2.Get(snap.ID)
	if err != nil || restored.State != jobs.StatePaused {
		t.Fatalf("expected restored paused job, got %+v err=%v", restored, err)
	}
	if restored.ExpiresAt != nil {
		t.Fatalf("restored paused job kept expires_at=%v", *restored.ExpiresAt)
	}
	if _, err := mgr2.Resume(snap.ID); err != nil {
		t.Fatalf("Resume: %v", err)
	}

	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		cur, _ := mgr2.Get(snap.ID)
		if cur.State == jobs.StateDone || cur.State == jobs.StateFailed || cur.State == jobs.StateMismatch {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	doneSnap, _ := mgr2.Get(snap.ID)
	if doneSnap.State != jobs.StateDone {
		t.Fatalf("expected done after resume, got %+v", doneSnap)
	}
	// Total calls across both runs should equal total chunks (no recomputation of saved chunks).
	if callsBeforeRestart < 1 || eng2.calls.Load() >= 3 {
		t.Fatalf("expected checkpoint reuse (before=%d, after=%d)", callsBeforeRestart, eng2.calls.Load())
	}
}

func TestPipelineReplayWithDifferentEPUB(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "long.wav")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "600", path).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v: %s", err, out)
	}
	const text = "The morning sun rose quietly over the northern ridge while birds crossed the valley."
	eng := &countingEngine{vocab: ctc.DefaultEnglishVocab(), modelID: "test", text: epub.NormalizeForModel(text), speechStartMS: 300000}
	cfg := jobs.PipelineConfig{
		Engine: eng, Audio: audio.Source{Single: path}, ChunkSeconds: 25,
		EPUBPath:     filepath.Join(dir, "book.epub"),
		EmissionsDir: filepath.Join(dir, "emissions"),
		OutputPath:   filepath.Join(dir, "book.narrate"),
	}
	run := func(printed string, mismatch bool) alignment.Result {
		t.Helper()
		makeSmallEPUB(t, cfg.EPUBPath, printed)
		_, _, err := jobs.RunPipeline(t.Context(), cfg)
		if (mismatch && !errors.Is(err, alignment.ErrMismatch)) || (!mismatch && err != nil) {
			t.Fatalf("mismatch=%v, got %v", mismatch, err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "alignment.json"))
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			alignment.Result
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		if (report.Reason != "") != mismatch {
			t.Fatalf("unexpected report reason %q", report.Reason)
		}
		if mismatch && !strings.Contains(report.Reason, "three audio samples") && len(report.Evidence) == 0 {
			t.Fatalf("expected a pairing or coverage failure: %s", data)
		}
		return report.Result
	}
	// The text matches the audio sample, but most of the EPUB is unmapped.
	report := run(text+strings.Repeat(" A submarine drifted silently beneath the frozen ocean.", 20), true)
	if report.Summary.Passages != 1 || len(report.Evidence) != 21 || report.Evidence[1].Reason == "" {
		t.Fatalf("missing partial evidence: %+v", report)
	}
	if _, err := os.Stat(cfg.OutputPath); !os.IsNotExist(err) {
		t.Fatal("published low-coverage transcript")
	}
	calls := eng.calls.Load()
	report = run(text, false)
	if report.Summary.Passages != 1 || report.Evidence[0].Reason != "" {
		t.Fatalf("expected accepted passage: %+v", report)
	}
	book, err := epub.ReadBook(cfg.EPUBPath)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(cfg.EmissionsDir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest jobs.CheckpointManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.ValidatedEPUB != book.Digest {
		t.Error("replay did not persist the newly validated EPUB")
	}

	// Sparse padding exceeds the replay limit without changing the decoded frames.
	chunk := filepath.Join(cfg.EmissionsDir, jobs.ChunkFilename(0))
	if err := os.Truncate(chunk, 513<<20); err != nil {
		t.Fatal(err)
	}
	broken := cfg
	broken.OutputPath = cfg.EmissionsDir // cannot publish over a directory
	if _, _, err := jobs.RunPipeline(t.Context(), broken); err == nil || errors.Is(err, alignment.ErrMismatch) {
		t.Fatalf("expected publication failure, got %v", err)
	}
	if _, err := os.Stat(chunk); err != nil {
		t.Fatalf("resumable failure lost checkpoint: %v", err)
	}
	report = run("The gardener carefully watered the roses beside the old wooden fence.", true)
	if len(report.Evidence) != 0 {
		t.Fatal("unrelated book reached fine alignment")
	}
	if _, err := os.Stat(cfg.EmissionsDir); !os.IsNotExist(err) {
		t.Fatalf("expected terminal mismatch to remove oversized replay, got %v", err)
	}
	if eng.calls.Load() != calls {
		t.Fatalf("replayed recording required %d additional model calls", eng.calls.Load()-calls)
	}
}

type holdTranslation chan string

func (calls holdTranslation) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	select {
	case calls <- r.Header.Get("Authorization"):
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return &http.Response{StatusCode: http.StatusBadRequest, Body: http.NoBody}, nil
}

func TestReconfigureBetweenJobs(t *testing.T) {
	calls := make(holdTranslation)
	cfg := jobs.Config{DataDir: t.TempDir(), Retention: time.Hour, OpenAI: generate.Client{Transport: calls, Text: config.NarrateProvider{APIKey: "first", BaseURL: config.OpenAIBaseURL}}}
	m := jobs.NewManager(cfg)
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	for range 2 {
		dir := t.TempDir()
		makeSmallEPUB(t, filepath.Join(dir, "book.epub"), "First sentence.")
		if _, err := m.EnqueueTranslation(jobs.NewHexID(), dir, "digest", "", generate.TranslationOptions{Language: "fr", Quality: "fast"}); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(key string) {
		t.Helper()
		select {
		case got := <-calls:
			if got != "Bearer "+key {
				t.Fatal("wrong credential")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("no provider request")
		}
	}
	deadline := time.After(5 * time.Second)
	for {
		change := m.Changed()
		if _, running, _ := m.Health(); running {
			break
		}
		select {
		case <-change:
		case <-deadline:
			t.Fatal("worker never started")
		}
	}
	released := make(chan struct{})
	cfg.Disabled = true
	cfg.OpenAI.Text.APIKey = "second"
	m.Reconfigure(cfg, func() { close(released) })
	select {
	case <-released:
		t.Fatal("active provider released")
	default:
	}
	wait("first")
	select {
	case <-released:
	case <-deadline:
		t.Fatal("provider not released after job")
	}
	if _, busy, queued := m.Health(); busy || queued != 1 {
		t.Fatal("disabled worker did not leave the second job queued")
	}
	cfg.Disabled = false
	m.Reconfigure(cfg, nil)
	wait("second")
}
