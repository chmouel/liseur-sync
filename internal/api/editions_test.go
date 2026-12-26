//go:build linux

package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestPrivateEditionJob(t *testing.T) {
	f := newFolderFixture(t)
	id, digest := f.publishAs(t, "sample", "Birds", nil)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"one","transfers":["upload"],"multilingual":true}`)
		case "/pair":
			fmt.Fprint(w, `{"token":"test"}`)
		case "/jobs/translate":
			if r.URL.Query().Get("output") != "multilingual" || r.Header.Get("Authorization") != "Bearer test" {
				t.Error("wrong submission")
			}
			io.Copy(io.Discard, r.Body)
			w.WriteHeader(202)
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer peer.Close()
	f.srv.Cfg.Narrate = config.NarrateConfig{Enabled: true, URL: peer.URL}
	f.srv.StartTranslations(t.Context(), t.TempDir())
	path := "/v1/books/" + id + "/translations"
	url := f.ts.URL + path
	input := map[string]string{"source": digest, "language": "fr"}
	if code, _ := post(t, url, f.token, input); code != 403 {
		t.Fatalf("non-admin: %d", code)
	}
	if err := f.st.SetUserAdmin(t.Context(), f.user.ID, true); err != nil {
		t.Fatal(err)
	}
	if code, _ := post(t, url, f.token, input); code != 403 {
		t.Fatalf("read-only admin: %d", code)
	}
	f.token = f.mintToken(t, f.user.ID, store.ScopeLibraryRead, store.ScopeLibraryManage)
	adminToken := f.mintToken(t, f.user.ID, store.ScopeAdmin)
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
	other := f.mintToken(t, f.other.ID, store.ScopeLibraryRead)
	if _, status := getJSON(t, url, other); status["job"] != nil {
		t.Fatal("shared job")
	}
	if code, _ := requestJSON(t, "DELETE", url+"/jobs/"+job["job"].(string), f.token, nil); code != 202 {
		t.Fatalf("cancel %d", code)
	}
}

func TestEditionRecoveryAndDownload(t *testing.T) {
	f := newFolderFixture(t)
	id, digest := f.publishAs(t, "sample", "Birds", nil)
	if err := f.st.SetUserAdmin(t.Context(), f.user.ID, true); err != nil {
		t.Fatal(err)
	}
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
			http.NotFound(w, r)
		default:
			fmt.Fprint(w, `{"state":"done"}`)
		}
	}))
	defer peer.Close()
	f.srv.Cfg.Narrate = config.NarrateConfig{Enabled: true, URL: peer.URL}
	dir := t.TempDir()
	e := edition{User: f.user.ID, Book: id, Source: digest, Target: "fr", Job: "0123456789abcdef0123456789abcdef", Server: peer.URL}
	if err := (&translationStore{dir: dir}).save(e); err != nil {
		t.Fatal(err)
	}
	f.srv.StartTranslations(t.Context(), dir)
	path := "/v1/books/" + id + "/translations/download"
	deadline := time.Now().Add(10 * time.Second)
	for {
		resp, body := f.get(t, path, f.token)
		if resp.StatusCode == 200 {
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
	other := f.mintToken(t, f.other.ID, store.ScopeLibraryRead)
	if resp, _ := f.get(t, path, other); resp.StatusCode != 404 {
		t.Fatal("shared private edition")
	}
	if err := f.srv.translations.load(&e); err != nil {
		t.Fatal(err)
	}
	b, err := f.st.CatalogBookByID(t.Context(), e.User, id)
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
	if err := f.srv.importTranslation(t.Context(), b, narrate.Server{URL: peer.URL}, &e); err != errBadTranslation {
		t.Fatal("wrong language accepted")
	}
}
