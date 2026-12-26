package narrate

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func TestWorkerCredentialBinding(t *testing.T) {
	dst := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("contacted another worker") }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL, http.StatusTemporaryRedirect)
	}))
	defer src.Close()
	c := config.NarrateConfig{Workers: []config.NarrateWorker{{URL: src.URL, Token: "key"}}}
	worker := workerIdentity(c.Workers[0])
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerUnavailable) {
		t.Fatal(err)
	}
	c.Workers[0].URL = dst.URL
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerChanged) {
		t.Fatal(err)
	}
	c.Workers[0].URL = src.URL
	c.Workers[0].Token = "new"
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerChanged) {
		t.Fatal(err)
	}
}

func TestFirstReadyWorker(t *testing.T) {
	c := config.Default().Narrate
	for _, tc := range []struct{ name, reply string }{
		{"missing-key", `{"worker":true,"generate":false}`},
		{"script", `{"worker":false,"generate":true}`},
		{"ready", `{"worker":true,"generate":true}`},
		{"spare", `{"worker":true,"generate":true}`},
	} {
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tc.name == "spare" || r.Header.Get("Authorization") != "Bearer "+tc.name || r.Method != "GET" || r.URL.Path != "/sync/v1/narrate/capabilities" {
				t.Errorf("unexpected probe to %s", tc.name)
			}
			_, _ = w.Write([]byte(tc.reply))
		}))
		t.Cleanup(peer.Close)
		c.Workers = append(c.Workers, config.NarrateWorker{URL: peer.URL + "/sync/", Token: tc.name})
	}
	got, err := FirstReady(t.Context(), c)
	if err != nil || got != workerIdentity(c.Workers[2]) {
		t.Fatal("wrong worker", err)
	}
	c.Workers[0], c.Workers[2] = c.Workers[2], c.Workers[0]
	if err := got.Ready(t.Context(), c); err != nil {
		t.Fatal("reordering displaced an existing job", err)
	}
	c.Workers = c.Workers[1:3]
	if _, err := FirstReady(t.Context(), c); !errors.Is(err, ErrWorkerUnavailable) {
		t.Fatal("used unavailable worker", err)
	}
}

func TestWorkerPriorityAfterTimeout(t *testing.T) {
	var ready atomic.Bool
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte(`{"worker":true,"generate":true}`))
	}))
	defer primary.Close()
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"worker":true,"generate":true}`))
	}))
	defer backup.Close()
	c := config.NarrateConfig{Workers: []config.NarrateWorker{{URL: primary.URL, Token: "first"}, {URL: backup.URL, Token: "second"}}}
	first, err := FirstReady(t.Context(), c)
	if err != nil || first.Base != backup.URL {
		t.Fatal("did not skip stalled worker", err)
	}
	ready.Store(true)
	next, err := FirstReady(t.Context(), c)
	if err != nil || next.Base != primary.URL {
		t.Fatal("did not return to first worker", err)
	}
}
