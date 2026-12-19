package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/transcribe"
)

func TestForgedTranscribeSaveIsAudited(t *testing.T) {
	ts, cookie, path, _ := transcribeAdminWithFile(t, transcribeAdminFile)
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	code, _ := postForm(t, ts, cookie, "/ui/admin/transcribe", transcribeForm("forged-token", nil))
	if code != http.StatusForbidden || !strings.Contains(logs.String(), `"action":"transcribe.save"`) || !strings.Contains(logs.String(), errForgedCSRF.Error()) || strings.Contains(logs.String(), "forged-token") {
		t.Fatal("expected audited CSRF refusal")
	}
	fileUnchanged(t, path, transcribeAdminFile)
}

func TestTranscribeAdminSettings(t *testing.T) {
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pair" {
			http.NotFound(w, r) // a server that predates pairing
			return
		}
		if r.URL.Path != "/healthz" {
			t.Error("unexpected request", r.URL)
		}
		fmt.Fprint(w, `{"service":"liseur-transcribe","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok","queued":3}`)
	}))
	defer peer.Close()
	var calls atomic.Int32
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer down.Close()
	urls := down.URL + "/, " + peer.URL + "/"
	ts, cookie, path, csrf := transcribeAdminWithFile(t, transcribeAdminFile)
	_, body := page(t, ts, cookie, "/ui/settings?section=admin&view=transcribe")
	if strings.Contains(body, `name="admin_password"`) {
		t.Fatal("transcription settings require a second password")
	}
	if !strings.Contains(body, "Test connection") {
		t.Fatal("missing connection test")
	}
	form := transcribeForm(csrf, map[string]string{"enabled": "on", "url": urls, "paths": "/media => /books", "action": "test"})
	code, body := postForm(t, ts, cookie, "/ui/admin/transcribe", form)
	if code != 200 || calls.Load() != 1 || !strings.Contains(body, "3 queued") {
		t.Fatalf("connection test %d: %.500s", code, body)
	}
	fileUnchanged(t, path, transcribeAdminFile)
	form["action"] = []string{"save"}
	code, body = postForm(t, ts, cookie, "/ui/admin/transcribe", form)
	if code != 200 || !strings.Contains(body, "Transcription settings saved") {
		t.Fatalf("save %d: %.500s", code, body)
	}
	c, err := config.Load(path)
	if err != nil || c.Transcribe.URL != urls || c.Transcribe.MappingText() != "/media => /books" {
		t.Fatal("wrong settings", err)
	}
	_, body = page(t, ts, cookie, "/ui/settings?section=admin&view=transcribe")
	if !strings.Contains(body, `type="text" name="url" value="`+urls+`"`) {
		t.Fatal("the admin form must accept and redisplay comma-separated URLs")
	}
	calls.Store(0)
	c.Transcribe.URL = peer.URL + ", " + down.URL
	selected, err := transcribe.Discover(t.Context(), c.Transcribe, nil)
	if err != nil || selected.URL != peer.URL || calls.Load() != 0 {
		t.Fatalf("discovery should stop at the first healthy server: %v, %v", selected.URL, err)
	}
	srv := Server{Cfg: c}
	if !srv.transcribeEndpoint(peer.URL) || !srv.transcribeEndpoint(down.URL) || srv.transcribeEndpoint("http://unlisted") {
		t.Fatal("restart must resume jobs only on configured servers")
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
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Errorf("job on secondary was sent to primary: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"service":"liseur-transcribe","api_version":1,"instance_id":"primary","transfers":["upload"],"status":"ok"}`)
	}))
	defer primary.Close()
	s.Cfg.Transcribe.URL = primary.URL + ", " + peer.URL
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

func TestTranscriptActions(t *testing.T) {
	for _, provider := range []string{"local", "audiobookshelf"} {
		var out strings.Builder
		if err := transcriptPanel("/ui/", "csrf", "book", provider, "generation", 0, true, generationView{Enabled: true}).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		generation, menu, ok := strings.Cut(out.String(), `<details class="bookmenu">`)
		if !ok || !strings.Contains(generation, `class="btn primary" type="submit">Generate transcript`) || strings.Contains(generation, "<details") || !strings.Contains(menu, `aria-label="More transcript actions"`) || !strings.Contains(menu, `data-transcript-upload="`+provider+`"`) {
			t.Fatalf("expected visible generation and upload in the menu: %s", out.String())
		}
	}
}

func TestRecordingMenuRegenerateTranscript(t *testing.T) {
	renderABS := func(transcribed, missing bool, state store.AudiobookLinkState, job generationView) string {
		t.Helper()
		var out strings.Builder
		v := BookAudiobookshelfView{
			BookID:     "book",
			Generation: job,
			Item: &audiobookshelf.ItemView{
				AudioMissing: missing,
				Link: &store.AudiobookLink{
					ItemID:     "abs-1",
					Generation: "g1",
					State:      state,
				},
				Mapping: audiobookshelf.Mapping{Transcribed: transcribed},
			},
		}
		if err := bookAudiobookshelfPanel("/ui/", "csrf", v).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		_, after, ok := strings.Cut(out.String(), `aria-label="More recording actions"`)
		if !ok {
			t.Fatalf("missing recording actions menu: %s", out.String())
		}
		menu, _, _ := strings.Cut(after, `</details>`)
		return menu
	}

	menu := renderABS(true, false, store.AudiobookLinkActive, generationView{Enabled: true})
	for _, want := range []string{
		`action="/ui/books/book/generate"`,
		`name="provider" value="audiobookshelf"`,
		`name="generation" value="g1"`,
		`name="source" value="auto"`,
		`>Regenerate transcript</button>`,
	} {
		if !strings.Contains(menu, want) {
			t.Fatalf("audiobookshelf menu missing %q: %s", want, menu)
		}
	}

	if m := renderABS(false, false, store.AudiobookLinkActive, generationView{Enabled: true}); !strings.Contains(m, `>Generate transcript</button>`) {
		t.Fatalf("expected Generate transcript when none attached: %s", m)
	}
	for _, m := range []string{
		renderABS(true, false, store.AudiobookLinkActive, generationView{Enabled: false}),
		renderABS(true, false, store.AudiobookLinkActive, generationView{Enabled: true, Running: true}),
		renderABS(true, true, store.AudiobookLinkActive, generationView{Enabled: true}),
		renderABS(true, false, store.AudiobookLinkSuspended, generationView{Enabled: true}),
	} {
		if strings.Contains(m, `/generate`) {
			t.Fatalf("unexpected generate action in menu: %s", m)
		}
	}

	renderLocal := func(passages int, canMap bool, job generationView) string {
		t.Helper()
		var out strings.Builder
		b := BookView{
			ID: "book",
			Audio: &BookAudioView{
				Title:              "Local book",
				Playable:           true,
				CanMap:             canMap,
				TranscriptPassages: passages,
				Generation:         job,
			},
		}
		if err := bookLocalAudioPanel("/ui/", "csrf", b).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}

	localHTML := renderLocal(42, true, generationView{Enabled: true})
	_, after, ok := strings.Cut(localHTML, `aria-label="More recording actions"`)
	if !ok {
		t.Fatalf("missing local recording actions menu: %s", localHTML)
	}
	localMenu, _, _ := strings.Cut(after, `</details>`)
	for _, want := range []string{
		`action="/ui/books/book/generate"`,
		`name="provider" value="local"`,
		`>Regenerate transcript</button>`,
	} {
		if !strings.Contains(localMenu, want) {
			t.Fatalf("local menu missing %q: %s", want, localMenu)
		}
	}
	if h := renderLocal(0, true, generationView{Enabled: true}); !strings.Contains(h, `>Generate transcript</button>`) {
		t.Fatalf("expected Generate transcript in local menu: %s", h)
	}
	for _, h := range []string{
		renderLocal(42, false, generationView{Enabled: true}),
		renderLocal(42, true, generationView{Enabled: false}),
		renderLocal(42, true, generationView{Enabled: true, Running: true}),
	} {
		if strings.Contains(h, `aria-label="More recording actions"`) {
			t.Fatalf("unexpected local recording actions menu: %s", h)
		}
	}
}

func TestManualRecordingFolder(t *testing.T) {
	root := t.TempDir()
	mount := filepath.Join(t.TempDir(), "shared")
	if err := os.Symlink(root, mount); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: config.Default()}
	target := transcriptTarget{remote: &store.AudiobookLink{}, admin: true}
	for _, disc := range []string{"CD1", "CD2"} {
		if err := os.Mkdir(filepath.Join(root, disc), 0700); err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(disc, "01.mp3")
		if err := os.WriteFile(filepath.Join(root, name), []byte(disc), 0600); err != nil {
			t.Fatal(err)
		}
		var file audiobookshelf.AudioFile
		file.Metadata.Path = filepath.Join("/abs/book", name)
		file.Metadata.Size = 3
		target.item.AudioFiles = append(target.item.AudioFiles, file)
	}
	files := target.item.AudioFiles
	if !matchesTrackFolder(mount, "", files) {
		t.Fatal("matching multi-disc folder hidden")
	}
	tracks, err := s.recording(t.Context(), target, "file", mount)
	if err != nil || len(tracks) != 2 || tracks[0].Path != filepath.Join(mount, "CD1/01.mp3") || tracks[1].Path != filepath.Join(mount, "CD2/01.mp3") {
		t.Fatalf("wrong disc paths: %v, %v", tracks, err)
	}
	files[1].Metadata.Size = 4
	if matchesTrackFolder(root, "", files) {
		t.Fatal("offered folder with wrong track size")
	}
	files[1].Metadata.Path = "/abs/book/CD2/01.m4a"
	if trackPaths(files) != nil {
		t.Fatal("accepted mixed unsupported tracks")
	}
	target.item.AudioFiles = files[:1]
	files[0].Metadata.Path = "/abs/book/a.m4b"
	if err := os.WriteFile(filepath.Join(root, "a.m4b"), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.recording(t.Context(), target, "file", mount+"//a.m4b"); err != nil {
		t.Fatal(err)
	}
	target.admin = false
	if _, err := s.recording(t.Context(), target, "file", mount+"/a.m4b"); err == nil {
		t.Fatal("opened an unmapped file for a reader")
	}
}

func TestLocalRecordingUsesCatalogOrderAndSnapshot(t *testing.T) {
	ctx := t.Context()
	s := Server{St: NewTestStore(t)}
	root := t.TempDir()
	if err := s.St.CreateFolder(ctx, store.Folder{ID: "audio", Name: "Audio", RootPath: root, Kind: store.FolderPlain}); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "album"), 0700); err != nil {
		t.Fatal(err)
	}
	var files []store.AudiobookTrack
	names := []string{"2.MP3", "10.ogg", "11.opus"}
	for _, name := range names {
		file := filepath.Join(root, "album", name)
		if err := os.WriteFile(file, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, store.AudiobookTrack{Name: name, Size: info.Size(), MTime: info.ModTime()})
	}
	manifest, _ := json.Marshal(files)
	target := transcriptTarget{audio: store.CatalogAudiobook{FolderID: "audio", RelativePath: "album", TracksJSON: manifest}}
	tracks, err := s.recording(t.Context(), target, "", "")
	if err != nil || len(tracks) != len(names) {
		t.Fatalf("tracks: %d %v", len(tracks), err)
	}
	for i, track := range tracks {
		f, err := track.Open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil || string(data) != names[i] || track.Path != filepath.Join(root, "album", names[i]) || track.Ext != strings.ToLower(filepath.Ext(names[i])) {
			t.Fatalf("track %d = %q, %v", i, data, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "album", names[1]), []byte("replaced"), 0600); err != nil {
		t.Fatal(err)
	}
	if f, err := tracks[1].Open(ctx); err == nil {
		f.Close()
		t.Fatal("opened a changed track")
	}
}

// transcribeAdminFile is a deployment the transcription page can edit.
const transcribeAdminFile = `insecure_http = true

[content]
cache_dir = "covers"
`

func transcribeAdminWithFile(t *testing.T, body string) (*httptest.Server, *http.Cookie, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "liseur-sync.toml")
	if body != "" {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ts, st := testServerCfg(t, nil, func(s *Server) {
		s.ConfigPath = path
	})
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, ts)
	_, page := page(t, ts, cookie, "/ui/settings?section=admin&view=transcribe")
	return ts, cookie, path, extractCSRF(t, page)
}

func transcribeForm(csrf string, fields map[string]string) map[string][]string {
	form := map[string][]string{"csrf": {csrf}}
	for k, v := range fields {
		form[k] = []string{v}
	}
	return form
}

func fileUnchanged(t *testing.T, path, before string) {
	t.Helper()
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != before {
		t.Fatalf("the file changed:\n%s", after)
	}
}
