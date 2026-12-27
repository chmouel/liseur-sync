package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/chmouel/liseur-sync/internal/narrate/narratetest"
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
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestForgedNarrateSaveIsAudited(t *testing.T) {
	ts, cookie, path, _ := narrateAdminWithFile(t, narrateAdminFile)
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	code, _ := postForm(t, ts, cookie, "/ui/admin/narrate", narrateForm("forged-token", nil))
	if code != http.StatusForbidden || !strings.Contains(logs.String(), `"action":"narrate.save"`) || !strings.Contains(logs.String(), errForgedCSRF.Error()) || strings.Contains(logs.String(), "forged-token") {
		t.Fatal("expected audited CSRF refusal")
	}
	fileUnchanged(t, path, narrateAdminFile)
}

func TestNarrateAdminEnableSwitch(t *testing.T) {
	ts, cookie, path, csrf := narrateAdminWithFile(t, narrateAdminFile)
	for _, enabled := range []bool{false, true} {
		form := narrateForm(csrf, map[string]string{"view": "narrate"})
		if enabled {
			form["enabled"] = []string{"on"}
		}
		code, _ := postForm(t, ts, cookie, "/ui/admin/narrate", form)
		c, err := config.Load(path)
		if code != http.StatusOK || err != nil || c.Narrate.Enabled != enabled {
			t.Fatalf("enable narration %t: HTTP %d, enabled %t, %v", enabled, code, c.Narrate.Enabled, err)
		}
	}
}

func TestNarrateAdminSettings(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "env-private")
	ts, cookie, path, csrf := narrateAdminWithFile(t, narrateAdminFile)
	form := narrateForm(csrf, map[string]string{"view": "audiobooks", "openai_key": "ignored", "worker_url": "https://worker", "worker_token": "worker-private", "worker_priority": "10"})
	code, body := postForm(t, ts, cookie, "/ui/admin/narrate", form)
	if code != 200 || !strings.Contains(body, "Audiobooks settings saved") || strings.Contains(body, "worker-private") || strings.Contains(body, "env-private") {
		t.Fatal("save or masking failed")
	}
	c, err := config.ReadNarrate(path)
	if err != nil || !c.Enabled || !c.AllowDownload || c.OpenAIKey != "" || len(c.Workers) != 1 || c.Workers[0].Token != "worker-private" {
		t.Fatal("incorrect disk settings", err)
	}
	form["worker_url"] = []string{"https://other"}
	form["worker_token"] = []string{""}
	form["action"] = []string{"test"}
	_, body = postForm(t, ts, cookie, "/ui/admin/narrate", form)
	if !strings.Contains(body, "new worker token") {
		t.Fatal("changed URL did not require a new token")
	}
}

func TestNarrateAdminSharedOpenAI(t *testing.T) {
	ts, cookie, path, csrf := narrateAdminWithFile(t, narrateAdminFile)
	save := func(view string, fields map[string]string) {
		t.Helper()
		fields["view"] = view
		code, body := postForm(t, ts, cookie, "/ui/admin/narrate", narrateForm(csrf, fields))
		if code != http.StatusOK || !strings.Contains(body, "settings saved") || !strings.Contains(body, `name="view" value="`+view+`"`) || strings.Contains(body, "private-key") {
			t.Fatalf("saving %s did not return to the same page with masked credentials", view)
		}
	}
	saved := func() config.NarrateConfig {
		t.Helper()
		c, err := config.ReadNarrate(path)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	initial := saved()
	save("narrate", map[string]string{"enabled": "on", "threads": "3", "allow_download": "on", "verbose": "on"})
	save("translation", map[string]string{"openai_key": "private-key-1", "text_model": "shared", "audio_model": "ignored"})
	_, body := page(t, ts, cookie, "/ui/settings?section=admin&view=audiobooks")
	if !strings.Contains(body, `name="clear_openai_key"`) || strings.Contains(body, "private-key") || !strings.Contains(body, `name="text_model" value="shared"`) {
		t.Fatal("audiobooks did not pick up shared settings")
	}
	save("audiobooks", map[string]string{
		"accept_incoming": "on", "openai_key": "private-key-2",
		"text_model": initial.TextModel, "original_text_model": initial.TextModel,
		"worker_url": "https://worker", "worker_token": "worker-private", "worker_priority": "10",
	})
	c := saved()
	if c.OpenAIKey != "private-key-2" || c.TextModel != "shared" || c.AudioModel != initial.AudioModel || !c.Verbose || !c.Enabled || c.Threads != 3 {
		t.Fatal("stale audiobook page replaced unrelated settings")
	}
	save("translation", map[string]string{"openai_key": "", "text_model": "translated"})
	c = saved()
	if c.OpenAIKey != "private-key-2" || !c.AcceptIncoming || len(c.Workers) != 1 || c.Workers[0].Token != "worker-private" {
		t.Fatal("translation changed the worker or cleared the shared key")
	}
	save("audiobooks", map[string]string{"clear_openai_key": "on", "text_model": "new-model"})
	_, body = page(t, ts, cookie, "/ui/settings?section=admin&view=translation")
	if saved().OpenAIKey != "" || strings.Contains(body, `name="clear_openai_key"`) || !strings.Contains(body, `name="text_model" value="new-model"`) || strings.Contains(body, `name="worker_url"`) {
		t.Fatal("translation did not reflect the updated shared settings")
	}
	_, body = page(t, ts, cookie, "/ui/settings?section=admin&view=narrate")
	if strings.Contains(body, "openai_key") || strings.Contains(body, `name="worker_url"`) || !strings.Contains(body, `name="threads"`) {
		t.Fatal("wrong settings on the narration page")
	}
}

func TestNarrateAdminWorkerOrder(t *testing.T) {
	ts, cookie, path, csrf := narrateAdminWithFile(t, narrateAdminFile)
	form := narrateForm(csrf, map[string]string{"view": "audiobooks"})
	save := func(urls, tokens, priorities []string) []config.NarrateWorker {
		t.Helper()
		form["worker_url"], form["worker_token"], form["worker_priority"] = urls, tokens, priorities
		code, body := postForm(t, ts, cookie, "/ui/admin/narrate", form)
		if code != 200 || !strings.Contains(body, "Audiobooks settings saved") || strings.Contains(body, "secret-") {
			t.Fatal("worker save or masking failed")
		}
		c, err := config.ReadNarrate(path)
		if err != nil {
			t.Fatal(err)
		}
		return c.Workers
	}
	urls := []string{"https://one/", "https://two"}
	first := save(urls, []string{"secret-1", "secret-2"}, []string{"10", "20"})
	if len(first) != 2 || first[0].URL != "https://one" || first[1].Token != "secret-2" {
		t.Fatal("workers not saved")
	}
	reordered := save(urls, []string{"", ""}, []string{"30", "10"})
	if len(reordered) != 2 || reordered[0] != first[1] || reordered[1] != first[0] {
		t.Fatal("wrong credentials after reordering")
	}
	if got := save([]string{"", ""}, []string{"", ""}, []string{"10", "20"}); len(got) != 0 {
		t.Fatal("could not restore local generation")
	}
}

func TestNarrateRestart(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	deleted := make(chan struct{})
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok"}`)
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
	dir := filepath.Join(cache, "narrate")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	jobs := narrateJobs{dir: dir}
	p := pendingTranscript{Book: "b1", Provider: "local", User: "u1", ID: id, URL: peer.URL}
	if err := jobs.save(p); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: config.Default()}
	s.Narration = narratetest.Server(peer.URL)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := s.StartNarrate(ctx, cache); err != nil {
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

func TestGenerationPercent(t *testing.T) {
	for percent, want := range map[float64]string{0: "0", 0.01: "0.01", 0.47: "0.47", 0.9: "0.9", 1: "1", 1.24: "1", 12.81: "13", 100: "100"} {
		v := editionView{Edition: narrate.Edition{Progress: &percent}}
		if got := v.progress(); got != want {
			t.Errorf("%v: got %s, want %s", percent, got, want)
		}
	}
}

func TestGenerationProgress(t *testing.T) {
	percent, eta := 42.75, 3900
	for _, tc := range []struct {
		job            narrate.Job
		message, value string
	}{
		{narrate.Job{State: "queued", Position: 2}, "Narration queued · position 2", ""},
		{narrate.Job{State: "running", Stage: "transcribing", Progress: &percent, ETA: &eta}, "Transcribing audio · 1 h 5 min remaining", "43"},
		{narrate.Job{State: "running", Stage: "transcribing", Progress: &percent, WaitReason: "GPU busy"}, "Narration waiting · GPU busy", "43"},
		{narrate.Job{State: "running", Stage: "aligning", Progress: &percent}, "Aligning passages", ""},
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
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"instance_id":"test","transfers":["upload"],"status":"ok"}`)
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
	dir := filepath.Join(cache, "narrate")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: config.Default(), jobs: &narrateJobs{dir: dir, views: make(map[string]generationView)}}
	s.Narration = narratetest.Server(peer.URL)
	p := pendingTranscript{Book: "b1", Provider: "local", User: "u1", ID: id, URL: peer.URL}
	s.jobs.update(p, describeJob(narrate.Job{State: "running"}))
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
	if err := s.StartNarrate(ctx, cache); err != nil {
		t.Fatal(err)
	}
	select {
	case <-deleted:
	case <-time.After(8 * time.Second):
		t.Fatal("cancel did not pause and remove the job")
	}
	if v := s.generation("u1", p.Book, p.Provider); v.Running || v.Message != "Narration cancelled." {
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

func TestBookProductionActions(t *testing.T) {
	for _, tc := range []struct {
		name string
		book BookView
		want string
	}{
		{"unlinked shelf", BookView{Align: true, Audiobookshelf: &BookAudiobookshelfView{}}, ""},
		{"unmappable audio", BookView{Align: true, Audio: &BookAudioView{}}, ""},
		{"local audio", BookView{Align: true, Audio: &BookAudioView{CanMap: true}}, "Build narrated EPUB from local recording"},
		{"linked shelf", BookView{Align: true, Audiobookshelf: &BookAudiobookshelfView{
			Item: &audiobookshelf.ItemView{Link: &store.AudiobookLink{Generation: "g1"}},
		}}, "Build narrated EPUB from Audiobookshelf recording"},
		{"saved result", BookView{Productions: []production{{State: "done"}}}, "Download"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			if err := bookBody("/ui/", "csrf", tc.book).Render(t.Context(), &out); err != nil {
				t.Fatal(err)
			}
			_, panel, visible := strings.Cut(out.String(), `id="production"`)
			if visible != (tc.want != "") || !strings.Contains(panel, tc.want) {
				t.Fatalf("production panel visible=%t, wanted action %q", visible, tc.want)
			}
		})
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

// narrateAdminFile is a deployment the narration page can edit.
const narrateAdminFile = `insecure_http = true

[content]
cache_dir = "covers"
`

func narrateAdminWithFile(t *testing.T, body string) (*httptest.Server, *http.Cookie, string, string) {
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
	_, page := page(t, ts, cookie, "/ui/settings?section=admin&view=narrate")
	return ts, cookie, path, extractCSRF(t, page)
}

func narrateForm(csrf string, fields map[string]string) map[string][]string {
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

func TestNarrateProviderChanges(t *testing.T) {
	ts, cookie, path, csrf := narrateAdminWithFile(t, narrateAdminFile)
	save := func(fields map[string]string, want string) {
		t.Helper()
		code, body := postForm(t, ts, cookie, "/ui/admin/narrate", narrateForm(csrf, fields))
		if code != http.StatusOK || !strings.Contains(body, want) || strings.Contains(body, "secret-") {
			t.Fatalf("expected %q and masked keys on %s page", want, fields["view"])
		}
	}
	save(map[string]string{
		"view": "translation", "text_base_url": "https://text.example/v1", "text_api_key": "secret-text",
		"text_api": "chat/completions", "audio_base_url": "https://ignored", "audio_api_key": "secret-ignored",
	}, "settings saved")
	save(map[string]string{
		"view": "audiobooks", "audio_base_url": "https://audio.example/v1", "audio_api_key": "secret-audio",
		"original_text_base_url": "", "text_base_url": "", "original_text_api": "responses", "text_api": "responses",
	}, "settings saved")
	save(map[string]string{
		"view": "translation", "original_text_base_url": "https://text.example/v1", "text_base_url": "https://other.example/v1",
	}, "new API key")
	save(map[string]string{
		"view": "audiobooks", "original_text_base_url": "", "text_base_url": "", "text_api_key": "secret-stale",
	}, "provider changed")
	n, err := config.ReadNarrate(path)
	if err != nil || n.TextAPI != "chat/completions" || n.TextBaseURL != "https://text.example/v1" || n.TextAPIKey != "secret-text" ||
		n.AudioBaseURL != "https://audio.example/v1" || n.AudioAPIKey != "secret-audio" {
		t.Fatal("provider changes lost or misdirected a key", err)
	}
	save(map[string]string{"view": "translation", "clear_text_api_key": "on", "openai_key": "secret-default"}, "settings saved")
	n, err = config.ReadNarrate(path)
	if err != nil || n.TextProvider().BaseURL != config.OpenAIBaseURL || n.TextProvider().APIKey != "secret-default" || n.AudioProvider().APIKey != "secret-audio" {
		t.Fatal("clearing the text provider did not restore just its default", err)
	}
}
