package audiobookshelf

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestRunnerWarnsOnceForRepeatedMalformedSession(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	f.link(t)
	f.service.Cfg.PollInterval = 10_000_000
	now := time.Now().UnixMilli()
	f.sessions = []Session{{ID: "voice-" + testKey, LibraryItemID: "item",
		StartedAt: now - 247550, UpdatedAt: now, TimeListening: 307.826}}
	var buf bytes.Buffer
	runner := &Runner{Service: f.service, Log: slog.New(slog.NewTextHandler(&buf, nil))}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	var first *time.Time
	for ctx.Err() == nil {
		if at := runner.Status().LastSuccess; at != nil {
			if first != nil && at.After(*first) {
				break
			}
			first = at
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if first == nil || !runner.Status().LastSuccess.After(*first) || runner.Status().LastReport.Malformed != 1 {
		t.Fatalf("expected repeated rejection: %+v", runner.Status())
	}
	logs := buf.String()
	if strings.Count(logs, "skipped malformed records") != 1 || strings.Contains(logs, testKey) ||
		!strings.Contains(logs, "item_id=item") || !strings.Contains(logs, "listening time 307.826s exceeds session span 247.550s plus 60s") {
		t.Fatalf("unexpected warnings: %s", logs)
	}
}

func TestRunnerRetriesAndStopsOnCancellation(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	f.service.Cfg.Account = "absent"
	f.service.Cfg.PollInterval = 10000000
	runner := &Runner{Service: f.service, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for runner.Status().Consecutive < 2 {
		select {
		case <-deadline.C:
			t.Fatal("runner did not retry")
		case <-tick.C:
		}
	}
	status := runner.Status()
	if !status.Enabled || status.LastError == "" || status.Errors < 2 {
		t.Fatalf("failure status: %+v", status)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("runner blocked shutdown")
	}
}

func TestUIMutationWaitCanBeCancelled(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	if err := f.service.lock(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer f.service.unlock()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := f.service.Link(ctx, f.user.ID, "item", f.bookID); err != context.Canceled {
		t.Fatalf("cancelled mutation: %v", err)
	}
}

func TestRunnerKeepsPollingAfterBookError(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	f.service.Cfg.PollInterval = 10000000
	f.service.loadBook = func(context.Context, store.CatalogBook) ([]BookChapter, []Resource, error) {
		return nil, nil, errors.New("invalid navigation document root")
	}
	runner := &Runner{Service: f.service, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	for runner.Status().Errors < 2 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	status := runner.Status()
	if status.Errors < 2 || status.Consecutive != 0 || status.LastReport.FirstFailedItem != "item" || status.LastError == "" || status.LastSuccess == nil {
		t.Fatalf("book error affected the whole pass: %+v", status)
	}
}

func TestRunnerReplacesLiveCredentials(t *testing.T) {
	requests := make(chan string, 2)
	peer := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests <- r.Header.Get("Authorization")
		<-r.Context().Done()
	}))
	defer peer.Close()
	cfg := config.AudiobookshelfConfig{BaseURL: peer.URL}
	runner := &Runner{Service: NewService(nil, cfg)}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	cfg.Enabled = true
	for _, key := range []string{"first", "second"} {
		cfg.APIKey = key
		runner.Configure(cfg)
		select {
		case header := <-requests:
			if header != "Bearer "+key {
				t.Fatal("poll used stale key")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("save did not wake the poller")
		}
	}
	cfg.Enabled = false
	runner.Configure(cfg)
	if runner.Current().Cfg.Enabled || runner.Status().Enabled {
		t.Fatal("poller still enabled")
	}
}
