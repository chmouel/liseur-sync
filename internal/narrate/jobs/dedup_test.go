package jobs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDuplicateDuringPause(t *testing.T) {
	m := NewManager(Config{DataDir: t.TempDir()})
	original := &Job{ID: NewHexID(), DedupKey: "book", State: StatePausing}
	m.jobs[original.ID] = original

	replacement, err := m.Enqueue(NewHexID(), t.TempDir(), nil, "", "book", nil)
	if err != nil || replacement.State != StateQueued || replacement.ID == original.ID {
		t.Fatalf("expected a new queued job, got %+v err=%v", replacement, err)
	}
	original.State = StatePaused
	again, err := m.Enqueue(NewHexID(), t.TempDir(), nil, "", "book", nil)
	if err != nil || again.ID != replacement.ID || original.State != StatePaused {
		t.Fatalf("expected queued job %s, got %+v err=%v", replacement.ID, again, err)
	}
}

func TestDuplicateAfterRestartWithBlockedMetadataWrite(t *testing.T) {
	cfg := Config{DataDir: t.TempDir()}
	m := NewManager(cfg)
	id := NewHexID()
	if _, err := m.Enqueue(id, t.TempDir(), nil, "", "book", nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(m.JobDir(id), "job.tmp"), 0o700); err != nil {
		t.Fatal(err)
	}

	restarted := NewManager(cfg)
	if err := restarted.restore(); err != nil {
		t.Fatal(err)
	}
	snap, err := restarted.Enqueue(NewHexID(), t.TempDir(), nil, "", "book", nil)
	if err != nil || snap.ID != id || snap.QueuePosition == nil {
		t.Fatalf("expected restored job %s in queue, got %+v err=%v", id, snap, err)
	}
}

func TestDuplicateResumeRetriesAfterWriteFailure(t *testing.T) {
	m := NewManager(Config{DataDir: t.TempDir()})
	id := NewHexID()
	if _, err := m.Enqueue(id, t.TempDir(), nil, "", "book", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Pause(id); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(m.JobDir(id), "job.tmp")
	if err := os.Mkdir(blocker, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Enqueue(NewHexID(), t.TempDir(), nil, "", "book", nil); err == nil {
		t.Fatal("expected resume to fail")
	}
	if snap, err := m.Get(id); err != nil || snap.State != StatePaused {
		t.Fatalf("expected job to remain paused, got %+v err=%v", snap, err)
	}
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	snap, err := m.Enqueue(NewHexID(), t.TempDir(), nil, "", "book", nil)
	if err != nil || snap.ID != id || snap.State != StateQueued || snap.QueuePosition == nil {
		t.Fatalf("expected retry to queue job %s, got %+v err=%v", id, snap, err)
	}
}
