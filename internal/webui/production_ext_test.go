//go:build unix

package webui_test

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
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
	if err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=24000", "-t", "0.1", path).Run(); err != nil {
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

type translationRequests struct {
	sent    chan string
	release chan struct{}
}

func (requests translationRequests) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	var body struct{ Model string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	select {
	case requests.sent <- r.Header.Get("Authorization") + " " + body.Model:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	select {
	case <-requests.release:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return &http.Response{StatusCode: 400, Body: http.NoBody}, nil
}

func translationEPUB(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, file := range [][2]string{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="package.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"package.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:language>en</dc:language></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><head><title></title></head><body><p>First paragraph.</p><p>Second paragraph.</p></body></html>`},
	} {
		part, err := w.CreateHeader(&zip.FileHeader{Name: file[0], Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, file[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestProductionLiveSettings(t *testing.T) {
	f := newBooksFixture(t)
	ctx := t.Context()
	if err := f.st.SetUserAdmin(ctx, "u1", true); err != nil {
		t.Fatal(err)
	}
	id := f.addBook(t, "sample", translationEPUB(t))
	f.ui.ConfigPath = filepath.Join(t.TempDir(), "sync.toml")
	requests := translationRequests{make(chan string), make(chan struct{})}
	engine, err := narrate.Start(ctx, f.ui.Cfg, t.TempDir(), requests)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(engine.Close)
	f.api.Narration = engine.Server()
	f.ui.Narration = engine.Server()
	f.api.StartTranslations(ctx, t.TempDir())
	if err := f.ui.StartNarrate(ctx, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	path := "/ui/books/" + id
	_, html := f.get(t, path, f.cookie)
	csrf := csrfFrom(t, html)
	save := func(view string, fields url.Values) {
		t.Helper()
		fields.Set("csrf", csrf)
		fields.Set("view", view)
		if code := f.postForm(t, "/ui/admin/narrate", f.cookie, fields).StatusCode; code != 303 && code != 200 {
			t.Fatalf("admin save returned %d", code)
		}
	}
	check := func(translation, speech bool) {
		t.Helper()
		_, html := f.get(t, path, f.cookie)
		if strings.Contains(html, "Translate preview") != translation || strings.Contains(html, "Record preview") != speech || strings.Contains(html, "Add languages") != translation {
			t.Fatalf("book controls did not reflect live settings, expected translation=%v speech=%v", translation, speech)
		}
	}
	check(false, false)
	for _, view := range []string{"translation", "audiobooks"} {
		save(view, url.Values{"openai_key": {"test-" + view}, "text_model": {"model-" + view}})
		check(true, engine.Media)
		if view == "translation" {
			e, _, err := f.api.BookEdition(ctx, "u1", id, true)
			if err != nil {
				t.Fatal(err)
			}
			_, _, err = f.api.ChangeEdition(ctx, "u1", id, narrate.EditionChange{Action: "add", Languages: []string{"fr"}, Quality: "fast", Source: e.Source})
			if err != nil {
				t.Fatal(err)
			}
		} else if _, err := engine.Translate(ctx, bytes.NewReader(translationEPUB(t)), "fr", "fast"); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-requests.sent:
			if got != "Bearer test-"+view+" model-"+view {
				t.Fatal("provider received stale credentials or model")
			}
			if view == "translation" {
				_, html := f.get(t, path, f.cookie)
				if !strings.Contains(html, "0/2 paragraphs") {
					t.Fatal("missing initial paragraph count")
				}
			}
			requests.release <- struct{}{}
		case <-time.After(5 * time.Second):
			t.Fatal("translation did not reach provider")
		}
	}
	save("translation", url.Values{"clear_openai_key": {"on"}})
	check(false, false)
	save("audiobooks", url.Values{"worker_url": {"https://worker.example"}, "worker_token": {"fixture"}, "worker_priority": {"1"}})
	check(false, true)
	save("narrate", url.Values{})
	check(false, false)
	save("narrate", url.Values{"enabled": {"on"}})
	check(false, true)
}
