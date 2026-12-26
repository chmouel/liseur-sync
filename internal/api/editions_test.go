//go:build linux

package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"github.com/chmouel/liseur-sync/internal/narrate/narratetest"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestSharedEditionJob(t *testing.T) {
	f := newFolderFixture(t)
	id, digest := f.publishAs(t, "sample", "Birds", nil)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"one","transfers":["upload"],"multilingual":true}`)
		case "/pair":
			fmt.Fprint(w, `{"token":"test"}`)
		case "/jobs/translate":
			if r.URL.Query().Get("output") != "multilingual" {
				t.Error("wrong submission")
			}
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(202)
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer peer.Close()
	f.srv.Narration = narratetest.Server(peer.URL)
	f.srv.StartTranslations(t.Context(), t.TempDir())
	path := "/v1/books/" + id + "/translations"
	url := f.ts.URL + path
	input := map[string]string{"source": digest, "language": "fr"}
	if code, status := getJSON(t, url, f.token); code != 200 || status["available"] != false {
		t.Fatalf("read-only status: %d %v", code, status)
	}
	if code, _ := post(t, url, f.token, input); code != 403 {
		t.Fatalf("read-only token: %d", code)
	}
	f.token = f.mintToken(t, f.user.ID, store.ScopeLibraryRead, store.ScopeLibraryManage)
	if err := f.st.SetUserAdmin(t.Context(), f.other.ID, true); err != nil {
		t.Fatal(err)
	}
	adminToken := f.mintToken(t, f.other.ID, store.ScopeAdmin)
	if code, status := getJSON(t, url, adminToken); code != 200 || status["available"] != true {
		t.Fatalf("admin scope: %d %v", code, status)
	}
	if code, status := getJSON(t, url, f.token); code != 200 || status["available"] != true {
		t.Fatalf("status %d %v", code, status)
	}
	code, job := post(t, url, f.token, input)
	if code != 202 {
		t.Fatalf("submit %d %v", code, job)
	}
	if code, _ := post(t, url, f.token, input); code != 409 {
		t.Fatalf("duplicate %d", code)
	}
	if _, status := getJSON(t, url, adminToken); status["job"] != job["job"] || status["target"] != "fr" {
		t.Fatal("second reader cannot see the running job")
	}
	if code, _ := post(t, url, adminToken, input); code != 409 {
		t.Fatalf("second reader started duplicate job: %d", code)
	}
	if code, _ := requestJSON(t, "DELETE", url+"/jobs/"+job["job"].(string), adminToken, nil); code != 202 {
		t.Fatalf("shared cancellation: %d", code)
	}
	if _, status := getJSON(t, url, f.token); status["state"] != "cancelling" {
		t.Fatal("cancellation was not shared")
	}
}

func TestEditionRecoveryAndDownload(t *testing.T) {
	f := newFolderFixture(t)
	id, digest := f.publishAs(t, "sample", "Birds", nil)
	var result bytes.Buffer
	z := zip.NewWriter(&result)
	add := func(name, body string) {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" xmlns:r="http://www.idpf.org/2013/rendition"><rootfiles><rootfile full-path="en.opf" media-type="application/oebps-package+xml" r:language="en"/><rootfile full-path="fr.opf" media-type="application/oebps-package+xml" r:language="fr"/></rootfiles><links><link rel="mapping" href="liseur-renditions.xhtml" media-type="application/xhtml+xml"/></links></container>`)
	for _, lang := range []string{"en", "fr"} {
		add(lang+".opf", `<package xmlns="http://www.idpf.org/2007/opf"><manifest><item href="`+lang+`.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest></package>`)
		add(lang+".xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav/></body></html>`)
	}
	add("liseur-renditions.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav/></body></html>`)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/result"):
			w.Write(result.Bytes())
		case r.URL.Path == "/healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"one","transfers":["upload"],"multilingual":true}`)
		case r.URL.Path == "/pair":
			fmt.Fprint(w, `{"token":"test"}`)
		case r.URL.Path == "/jobs/translate":
			file, _, err := r.FormFile("epub")
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = file.Close() }()
			data, _ := io.ReadAll(file)
			if !bytes.Equal(data, result.Bytes()) || r.URL.Query().Get("language") != "es" {
				t.Error("wrong queued input")
			}
			w.WriteHeader(202)
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef"}`)
		default:
			fmt.Fprint(w, `{"state":"done"}`)
		}
	}))
	defer peer.Close()
	f.srv.Narration = narratetest.Server(peer.URL)
	dir := t.TempDir()
	e := edition{User: f.user.ID, Book: id, Edition: narrate.Edition{Source: digest, Target: "fr", Job: "0123456789abcdef0123456789abcdef"}, Server: peer.URL}
	f.srv.translations = &translationStore{dir: dir}
	if err := f.srv.translations.save(e); err != nil {
		t.Fatal(err)
	}
	queueSpanish := narrate.EditionChange{Action: "add", Source: digest, Languages: []string{"es"}, Quality: "fast"}
	if _, code, err := f.srv.ChangeEdition(t.Context(), f.other.ID, id, queueSpanish); code != 202 || err != nil {
		t.Fatalf("add to shared queue: %d %v", code, err)
	}
	f.srv.StartTranslations(t.Context(), dir)
	path := "/v1/books/" + id + "/translations/download"
	deadline := time.Now().Add(10 * time.Second)
	for {
		resp, body := f.get(t, path, f.token)
		if err := f.srv.translations.load(&e); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode == 200 && e.Job != "" && e.Target == "es" && len(e.Pending) == 0 {
			if !bytes.Equal(body, result.Bytes()) || resp.Header.Get("ETag") != fmt.Sprintf(`"%x"`, sha256.Sum256(body)) {
				t.Fatal("wrong edition")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("job did not recover")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if e.User != f.other.ID {
		t.Fatal("queued language lost its requester")
	}
	other := f.mintToken(t, f.other.ID, store.ScopeLibraryRead)
	if resp, body := f.get(t, path, other); resp.StatusCode != 200 || !bytes.Equal(body, result.Bytes()) {
		t.Fatal("second reader did not receive the completed edition")
	}
	if err := f.st.UnassignUserFolder(t.Context(), f.other.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	if resp, _ := f.get(t, path, other); resp.StatusCode != 404 {
		t.Fatal("reader retained access after folder was revoked")
	}
	if err := f.srv.translations.load(&e); err != nil {
		t.Fatal(err)
	}
	b, err := f.st.CatalogBookByID(t.Context(), f.user.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	source, err := f.srv.translationSource(t.Context(), b, e)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	data, _ := io.ReadAll(source)
	if !bytes.Equal(data, result.Bytes()) {
		t.Fatal("next language lost previous edition")
	}
	e.Target = "es"
	e.Job = "0123456789abcdef0123456789abcdef"
	if err := f.srv.importTranslation(t.Context(), b, narratetest.Server(peer.URL), &e); err != errBadTranslation {
		t.Fatal("wrong language accepted")
	}
}

func TestEditionQueueRecovery(t *testing.T) {
	f := newFolderFixture(t)
	id, digest := f.publishAs(t, "queue", "Birds", nil)
	user := f.user.ID
	var stopped atomic.Bool
	submitted := make(chan string, 4)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"one","transfers":["upload"],"multilingual":true}`)
		case "/pair":
			fmt.Fprint(w, `{"token":"test"}`)
		case "/jobs/translate":
			_, _ = io.Copy(io.Discard, r.Body)
			submitted <- r.URL.Query().Get("language") + "/" + r.URL.Query().Get("quality")
			w.WriteHeader(202)
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef"}`)
		default:
			if stopped.Load() {
				fmt.Fprint(w, `{"state":"paused"}`)
			} else {
				fmt.Fprint(w, `{"state":"running","progress_percent":42}`)
			}
		}
	}))
	defer peer.Close()
	f.srv.Narration = narratetest.Server(peer.URL)
	dir := t.TempDir()
	e := edition{User: user, Book: id, Edition: narrate.Edition{Source: digest}}
	f.srv.translations = &translationStore{dir: dir}
	change := narrate.EditionChange{Action: "add", Source: digest, Quality: "fast", Languages: []string{"fr", "FR"}}
	if code, _ := f.srv.editQueue(t.Context(), user, &e, change); code != 409 {
		t.Fatalf("duplicate language: %d", code)
	}
	change.Languages = []string{"fr", "de", "it"}
	if _, err := f.srv.editQueue(t.Context(), user, &e, change); err != nil {
		t.Fatal(err)
	}
	// An interrupted submission needs a decision, even with no known job id.
	f.srv.StartTranslations(t.Context(), dir)
	load := func() {
		t.Helper()
		if err := f.srv.translations.load(&e); err != nil {
			t.Fatal(err)
		}
	}
	load()
	if e.State != "failed" || e.Target != "fr" || len(e.Pending) != 2 || len(submitted) != 0 {
		t.Fatalf("unexpected recovery: %+v", e)
	}
	apply := func(action string, langs ...string) {
		t.Helper()
		c := narrate.EditionChange{Job: e.Job, Action: action, Languages: langs, Quality: "standard", Source: digest, Version: e.Version}
		if _, _, err := f.srv.ChangeEdition(t.Context(), user, id, c); err != nil {
			t.Fatal(err)
		}
		load()
	}
	apply("remove", "de")
	apply("skip")
	if len(submitted) != 1 || <-submitted != "it/fast" || len(e.Pending) > 0 {
		t.Fatalf("wrong next job %+v", e)
	}
	apply("add", "es", "pt")
	if len(submitted) != 0 || len(e.Pending) != 2 {
		t.Fatal("concurrent job started")
	}
	if _, code, _ := f.srv.ChangeEdition(t.Context(), user, id, change); code != 409 {
		t.Errorf("stale form: %d", code)
	}
	f.srv.pollTranslation(e)
	load()
	if e.Progress == nil || *e.Progress != 42 || len(e.Pending) != 2 {
		t.Fatalf("lost queue on progress: %+v", e)
	}

	apply("cancel")
	stopped.Store(true)
	f.srv.pollTranslation(e)
	load()
	if e.State != "cancelled" || len(e.Pending) != 2 || len(submitted) > 0 {
		t.Fatal("cancellation advanced the queue")
	}
	apply("retry", "it")
	if len(submitted) != 1 || <-submitted != "it/standard" {
		t.Fatal("retry used the wrong settings")
	}
	f.srv.pollTranslation(e)
	load()
	if e.State != "failed" || len(e.Pending) != 2 {
		t.Fatal("failure lost queued jobs")
	}
	apply("clear")
	if e.State != "" || len(e.Pending) != 0 || len(submitted) != 0 {
		t.Fatal("clear resumed work")
	}

	// A reader disabled between reservation and submission cannot incur a charge.
	change.Version = e.Version
	if _, err := f.srv.editQueue(t.Context(), user, &e, change); err != nil {
		t.Fatal(err)
	}
	if err := f.st.SetUserDisabled(t.Context(), user, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.srv.submitEdition(e); err == nil || len(submitted) != 0 {
		t.Fatal("submitted a translation for a disabled reader")
	}
}

func TestRetryFailedTranslation(t *testing.T) {
	for _, tc := range []struct {
		name, quality, wantJob   string
		resumeStatus             int
		wantResumes, wantSubmits int32
	}{
		{"cached work", "literary", "old", 200, 1, 0},
		{"expired work", "literary", "new", 404, 1, 1},
		{"changed quality", "fast", "new", 200, 0, 1},
		{"lost resume response", "literary", "", 0, 1, 0},
		{"already resumed", "literary", "old", 0, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFolderFixture(t)
			id, digest := f.publishAs(t, "retry", "Birds", nil)
			user := f.user.ID
			var resumes, submits atomic.Int32
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/jobs/old":
					if resumes.Load() > 0 && tc.wantJob == "old" {
						fmt.Fprint(w, `{"state":"running"}`)
					} else {
						fmt.Fprint(w, `{"state":"failed"}`)
					}
				case "/jobs/old/resume":
					resumes.Add(1)
					if tc.resumeStatus == 0 {
						panic(http.ErrAbortHandler)
					}
					w.WriteHeader(tc.resumeStatus)
				case "/jobs/translate":
					submits.Add(1)
					fmt.Fprint(w, `{"id":"new"}`)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			defer peer.Close()
			f.srv.Narration = narratetest.Server(peer.URL)
			dir := t.TempDir()
			f.srv.StartTranslations(t.Context(), dir)
			e := edition{
				User: user, Book: id, Server: peer.URL,
				Edition: narrate.Edition{Source: digest, Job: "old", Target: "fr", Quality: "literary", State: "running"},
				Pending: []queuedTranslation{{Translation: narrate.Translation{Language: "de", Quality: "fast"}, User: user}},
			}
			if err := f.srv.translations.save(e); err != nil {
				t.Fatal(err)
			}
			if !f.srv.pollTranslation(e) {
				t.Fatal("failed job still being polled")
			}
			f.srv.StartTranslations(t.Context(), dir)
			if err := f.srv.translations.load(&e); err != nil {
				t.Fatal(err)
			}
			if e.Job != "" || e.State != "failed" {
				t.Fatalf("unexpected failed state: %+v", e)
			}
			if err := f.st.SetUserDisabled(t.Context(), user, true, time.Now()); err != nil {
				t.Fatal(err)
			}
			retry := narrate.EditionChange{Action: "retry", Source: digest, Version: e.Version, Quality: tc.quality, Languages: []string{"fr"}}
			if _, code, _ := f.srv.ChangeEdition(t.Context(), user, id, retry); code != 404 || resumes.Load() != 0 || submits.Load() != 0 {
				t.Fatal("disabled reader could retry")
			}
			job, code, err := f.srv.ChangeEdition(t.Context(), f.other.ID, id, retry)
			if err := f.srv.translations.load(&e); err != nil {
				t.Fatal(err)
			}
			if len(e.Pending) != 1 || e.Pending[0].Language != "de" {
				t.Fatalf("retry changed pending languages: %+v", e.Pending)
			}
			if e.User != f.other.ID || resumes.Load() != tc.wantResumes || submits.Load() != tc.wantSubmits {
				t.Fatalf("resumes %d, submissions %d, edition %+v", resumes.Load(), submits.Load(), e)
			}
			if tc.wantJob == "" {
				if err == nil || code != 502 || e.State != "failed" || e.ResumeJob != "old" {
					t.Fatalf("lost resume response: %v, edition %+v", err, e)
				}
			} else if err != nil || job != tc.wantJob || e.Job != job || e.State != "queued" || e.ResumeJob != "" {
				t.Fatalf("retry job %q: %v, edition %+v", job, err, e)
			}
		})
	}
}
