package webui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/transcribe"
)

func TestTranscribeAdminSettings(t *testing.T) {
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Error("unexpected request", r.URL)
		}
		fmt.Fprint(w, `{"service":"liseur-transcribe","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok","queued":3}`)
	}))
	defer peer.Close()
	ts, cookie, path, csrf := speechToTextAdminWithFile(t, speechToTextAdminFile)
	_, body := page(t, ts, cookie, "/ui/settings?section=admin&view=transcribe")
	if !strings.Contains(body, "Test connection") {
		t.Fatal("missing connection test")
	}
	form := speechToTextForm(csrf, map[string]string{"enabled": "on", "url": peer.URL, "paths": "/media => /books", "action": "test"})
	code, body := postForm(t, ts, cookie, "/ui/admin/transcribe", form)
	if code != 200 || !strings.Contains(body, "3 queued") {
		t.Fatalf("connection test %d: %.500s", code, body)
	}
	fileUnchanged(t, path, speechToTextAdminFile)
	form["action"] = []string{"save"}
	code, body = postForm(t, ts, cookie, "/ui/admin/transcribe", form)
	if code != 200 || !strings.Contains(body, "Transcription settings saved") {
		t.Fatalf("save %d: %.500s", code, body)
	}
	c, err := config.Load(path)
	if err != nil || c.Transcribe.URL != peer.URL || c.Transcribe.MappingText() != "/media => /books" || c.SpeechToText.APIKey != "stt-secret" {
		t.Fatal("wrong settings", err)
	}
}

func TestTranscriptionRestart(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	deleted := make(chan struct{})
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /healthz":
			fmt.Fprint(w, `{"service":"liseur-transcribe","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok"}`)
		case "GET /jobs/" + id:
			fmt.Fprint(w, `{"state":"mismatch"}`)
		case "DELETE /jobs/" + id:
			w.WriteHeader(http.StatusNoContent)
			close(deleted)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer peer.Close()
	cache := t.TempDir()
	dir := filepath.Join(cache, "transcribe")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	jobs := transcriptionJobs{dir: dir}
	p := pendingTranscript{Book: "b1", Provider: "local", User: "u1", ID: id, URL: peer.URL}
	if err := jobs.save(p); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: config.Default()}
	s.Cfg.Transcribe.URL = peer.URL
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := s.StartTranscription(ctx, cache); err != nil {
		t.Fatal(err)
	}
	select {
	case <-deleted:
	case <-time.After(5 * time.Second):
		t.Fatal("did not resume and delete failed job")
	}
	if v := s.generation("u1", "b1", "local"); v.Running || !strings.Contains(v.Message, "does not match") {
		t.Fatal(v)
	}
}

func TestGenerationProgress(t *testing.T) {
	percent, eta := 42.75, 3900
	for _, tc := range []struct {
		job            transcribe.Job
		message, value string
	}{
		{transcribe.Job{State: "queued", Position: 2}, "Transcription queued · position 2", ""},
		{transcribe.Job{State: "running", Stage: "transcribing", Progress: &percent, ETA: &eta}, "Transcribing audio · 1 h 5 min remaining", "42.75"},
		{transcribe.Job{State: "running", Stage: "transcribing", Progress: &percent, WaitReason: "GPU busy"}, "Transcription waiting · GPU busy", "42.75"},
		{transcribe.Job{State: "running", Stage: "aligning", Progress: &percent}, "Aligning passages", ""},
	} {
		var out strings.Builder
		view := describeJob(tc.job)
		if err := generationStatus("/ui/", "csrf", "b1", "local", view).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		html := out.String()
		if !strings.Contains(html, tc.message) || !strings.Contains(html, "<progress") {
			t.Errorf("missing progress status: %s", html)
		}
		if tc.value == "" {
			if strings.Contains(html, "value=") {
				t.Errorf("expected indeterminate progress: %s", html)
			}
		} else if !strings.Contains(html, `value="`+tc.value+`"`) || !strings.Contains(html, tc.value+"%") {
			t.Errorf("wrong progress: %s", html)
		}
	}
}

func TestCancelTranscriptSurvivesRestart(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	var paused atomic.Bool
	deleted := make(chan struct{})
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /healthz":
			fmt.Fprint(w, `{"service":"liseur-transcribe","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok"}`)
		case "GET /jobs/" + id:
			if paused.Load() {
				fmt.Fprint(w, `{"state":"paused"}`)
			} else {
				fmt.Fprint(w, `{"state":"running"}`)
			}
		case "POST /jobs/" + id + "/pause":
			paused.Store(true)
			w.WriteHeader(http.StatusAccepted)
		case "DELETE /jobs/" + id:
			if !paused.Load() {
				t.Error("deleted an active job")
			}
			w.WriteHeader(http.StatusNoContent)
			close(deleted)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer peer.Close()
	cache := t.TempDir()
	dir := filepath.Join(cache, "transcribe")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: config.Default(), jobs: &transcriptionJobs{dir: dir, views: make(map[string]generationView)}}
	s.Cfg.Transcribe.URL = peer.URL
	p := pendingTranscript{Book: "b1", Provider: "local", User: "u1", ID: id, URL: peer.URL}
	s.jobs.update(p, describeJob(transcribe.Job{State: "running"}))
	token := s.generation("u1", p.Book, p.Provider).token()
	other := p
	other.User = "u2"
	if s.generation("u2", p.Book, p.Provider).token() != "" ||
		s.controlTranscript(t.Context(), other, token, "cancel") == nil ||
		s.controlTranscript(t.Context(), p, "stale", "cancel") == nil {
		t.Fatal("another user or stale tab could cancel a shared job")
	}
	if err := s.controlTranscript(t.Context(), p, token, "cancel"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := s.StartTranscription(ctx, cache); err != nil {
		t.Fatal(err)
	}
	select {
	case <-deleted:
	case <-time.After(8 * time.Second):
		t.Fatal("cancel did not pause and remove the job")
	}
	if v := s.generation("u1", p.Book, p.Provider); v.Running || v.Message != "Transcription cancelled." {
		t.Fatal(v)
	}
}
