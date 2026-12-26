//go:build unix

package webui_test

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

type speechTransport string

func (wav speechTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	if r.Header.Get("Authorization") != "Bearer test-worker" {
		return nil, fmt.Errorf("wrong provider key")
	}
	body := fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"audio":{"data":%q}}}],"usage":{"completion_tokens":9,"completion_tokens_details":{"audio_tokens":3}}}`, wav)
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestProductionRemoteAudiobook(t *testing.T) {
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " unavailable")
		}
	}
	path := filepath.Join(t.TempDir(), "clip.wav")
	if err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc=r=24000:cl=mono", "-t", "1", path).Run(); err != nil {
		t.Fatal(err)
	}
	wav, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	peer := newBooksFixture(t)
	if err = peer.st.SetUserAdmin(ctx, "u1", true); err != nil {
		t.Fatal(err)
	}
	secret, _, err := peer.api.Auth.MintToken(ctx, "u1", "worker", store.ScopeSet{store.ScopeNarrateGenerate}, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := &peer.api.Cfg.Narrate
	n.AcceptIncoming, n.OpenAIKey = true, "test-worker"
	worker, err := narrate.Start(ctx, peer.api.Cfg, t.TempDir(), speechTransport(base64.StdEncoding.EncodeToString(wav)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(worker.Close)
	peer.api.Narration = worker.Server()
	if err = peer.api.StartWorker(ctx); err != nil {
		t.Fatal(err)
	}
	// Lose the response after acceptance. The primary must recover by
	// request ID without resubmitting the paid work.
	var submissions atomic.Int32
	routes := peer.api.Routes()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/narrate/jobs/generate" && r.Method == "POST" {
			submissions.Add(1)
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, r)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		routes.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	f := newBooksFixture(t)
	if err = f.st.SetFolderUploads(ctx, f.folder, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	id := f.addBook(t, "sample", browserTestEPUB(t))
	b, err := f.st.CatalogBookByID(ctx, "u1", id)
	if err != nil {
		t.Fatal(err)
	}
	n = &f.ui.Cfg.Narrate
	var probes atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/narrate/capabilities" || r.Header.Get("Authorization") != "Bearer first" {
			t.Error("wrong credential or work sent to unavailable worker")
		}
		probes.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(first.Close)
	n.Workers = []config.NarrateWorker{{URL: first.URL, Token: "first"}, {URL: server.URL, Token: secret}}
	primary, err := narrate.Start(ctx, f.ui.Cfg, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(primary.Close)
	f.ui.Narration = primary.Server()
	if err = f.ui.StartNarrate(ctx, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	bob := f.login(t, "bob")
	page := "/ui/books/" + id
	_, html := f.get(t, page, f.cookie)
	if !strings.Contains(html, "Record full book") || strings.Contains(html, secret) {
		t.Fatal("missing or unsafe generation form")
	}
	csrf := csrfFrom(t, html)
	endpoint := page + "/production"
	form := url.Values{"source": {b.ContentSHA256}, "kind": {"generate"}, "single_voice": {"on"}, "language": {"en"}}
	if got := f.postForm(t, endpoint, f.cookie, form); got.StatusCode != 403 {
		t.Fatal(got.Status)
	}
	form.Set("csrf", csrf)
	if got := f.postForm(t, endpoint, f.cookie, form); got.StatusCode != 303 {
		t.Fatal(got.Status)
	}
	deadline := time.Now().Add(25 * time.Second)
	for {
		_, html = f.get(t, endpoint, f.cookie)
		if strings.Contains(html, "Download") {
			break
		}
		if time.Now().After(deadline) || strings.Contains(html, "failed") || strings.Contains(html, "interrupted") {
			t.Fatalf("generation: %s", html)
		}
		time.Sleep(100 * time.Millisecond)
	}
	match := regexp.MustCompile(`name="job" value="([a-f0-9]{32})"`).FindStringSubmatch(html)
	if match == nil || !strings.Contains(html, "Attach to book") {
		t.Fatal(html)
	}
	if submissions.Load() != 1 || probes.Load() != 1 {
		t.Fatalf("unexpected worker selection: %d probes, %d submissions", probes.Load(), submissions.Load())
	}
	result := endpoint + "/" + match[1]
	if got, body := f.get(t, result, bob); got.StatusCode != 404 {
		t.Fatalf("other reader: %d %d bytes", got.StatusCode, len(body))
	}
	if _, body := f.get(t, endpoint, bob); strings.Contains(body, match[1]) {
		t.Fatal("other reader sees job")
	}
	got, recording := f.get(t, result, f.cookie)
	if got.StatusCode != 200 || !strings.Contains(recording, "ftyp") {
		t.Fatal(got.Status)
	}
	audio := filepath.Join(f.root, "sample.m4b")
	if _, err = os.Stat(audio); !os.IsNotExist(err) {
		t.Fatal("automatic attachment")
	}
	attach := url.Values{"action": {"attach"}, "job": {match[1]}, "csrf": {csrf}}
	resp := f.postForm(t, endpoint, f.cookie, attach)
	data, err := os.ReadFile(audio)
	if resp.StatusCode != 303 || err != nil || string(data) != recording {
		t.Fatalf("attach: %s %s %v", resp.Status, resp.Header.Get("Location"), err)
	}
}
