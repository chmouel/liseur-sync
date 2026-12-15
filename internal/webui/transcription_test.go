package webui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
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
