//go:build unix

package webui_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/chmouel/liseur-sync/internal/api"
	"github.com/chmouel/liseur-sync/internal/narrate"
	export "github.com/chmouel/liseur-sync/internal/narrate/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/narratetest"
)

func TestBookLanguages(t *testing.T) {
	f := newBooksFixture(t)
	ctx := t.Context()
	id := f.addBook(t, "sample", browserTestEPUB(t))
	b, err := f.st.CatalogBookByID(ctx, "u1", id)
	if err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"one","transfers":["upload"],"multilingual":true}`)
		case "/pair":
			fmt.Fprint(w, `{"token":"test"}`)
		case "/jobs/translate":
			requests.Add(1)
			if r.URL.Query().Get("language") != "fr" || r.URL.Query().Get("quality") != "fast" {
				t.Error("wrong language or quality")
			}
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(202)
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef"}`)
		default:
			fmt.Fprint(w, `{"state":"running","progress_percent":35}`)
		}
	}))
	defer peer.Close()
	f.api.StartTranslations(ctx, t.TempDir())
	f.api.Narration = narratetest.Server(peer.URL)
	base := "/ui/books/" + id
	path := base + "/languages"
	_, page := f.get(t, base, f.cookie)
	if !strings.Contains(page, "Add languages") || !strings.Contains(page, "translation provider receives the full book text") || !strings.Contains(page, "shares its translations and queue") {
		t.Fatal("missing translation controls")
	}
	first, rest, ok := strings.Cut(page, `name="language" value="af"`)
	if !ok || !strings.Contains(rest, `name="language" value="pt-BR"`) {
		t.Fatal("missing alphabetical language choices")
	}
	for _, code := range []string{"fr", "es", "de", "it", "pt-PT"} {
		option := `name="language" value="` + code + `"`
		if !strings.Contains(first, option) || strings.Count(page, option) != 1 {
			t.Errorf("expected %s once before the alphabetical list", code)
		}
	}
	form := url.Values{"operation": {"add"}, "quality": {"fast"}, "source": {b.ContentSHA256}, "language": {"fr", "es"}}
	post := func(want int) {
		t.Helper()
		if got := f.postForm(t, path, f.cookie, form).StatusCode; got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}
	post(403)
	form.Set("csrf", csrfFrom(t, page))
	post(400)
	form.Set("consent", "yes")
	form.Set("operation", "start")
	post(400)
	form.Set("operation", "add")
	if requests.Load() != 0 {
		t.Fatal("book submitted without consent")
	}
	post(303)
	if requests.Load() != 1 {
		t.Fatal("expected only the first paid job")
	}
	_, page = f.get(t, base, f.cookie)
	if !strings.Contains(page, "Queued French") || !strings.Contains(page, "Spanish · Fast") || !strings.Contains(page, "Cancel translation") {
		t.Fatal("missing queue or progress")
	}
	e, _, err := f.api.BookEdition(ctx, "u1", id, false)
	if err != nil {
		t.Fatal(err)
	}
	_, progress := f.get(t, path+"?version="+e.Version, f.cookie)
	if !strings.Contains(progress, `hx-trigger="every 3s"`) || !strings.Contains(progress, "hx-swap-oob") || strings.Contains(progress, "<form") {
		t.Fatal("progress refresh would replace form")
	}
	cancel := url.Values{"operation": {"cancel"}, "csrf": form["csrf"], "job": {"obsolete"}}
	if resp := f.postForm(t, path, f.cookie, cancel); resp.StatusCode != http.StatusSeeOther || !strings.Contains(resp.Header.Get("Location"), "problem=") {
		t.Fatalf("stale cancellation should return to the book with a notice, got %d", resp.StatusCode)
	}
	bob := f.readerCookie(t)
	_, page = f.get(t, base, bob)
	if !strings.Contains(page, "Queued French") || !strings.Contains(page, "Spanish · Fast") || !strings.Contains(page, "Cancel translation") {
		t.Fatal("second reader cannot see shared progress or queue")
	}
	if resp := f.postForm(t, path, bob, form); resp.StatusCode != 403 {
		t.Fatalf("another reader's CSRF token: %d", resp.StatusCode)
	}
	form.Set("csrf", csrfFrom(t, page))
	form.Set("version", e.Version)
	if resp := f.postForm(t, path, bob, form); !strings.Contains(resp.Header.Get("Location"), "problem=") || requests.Load() != 1 {
		t.Fatal("duplicate language should not start a second paid job")
	}
	form.Set("language", "de")
	if resp := f.postForm(t, path, bob, form); resp.StatusCode != 303 || requests.Load() != 1 {
		t.Fatal("second reader could not queue a language")
	}
	_, page = f.get(t, base, f.cookie)
	if !strings.Contains(page, "German · Fast") {
		t.Fatal("first reader cannot see second reader's addition")
	}
	cancel.Set("job", e.Job)
	if resp := f.postForm(t, path, f.cookie, cancel); resp.StatusCode != 303 {
		t.Fatalf("reader cancellation: %d", resp.StatusCode)
	}
	_, page = f.get(t, base, bob)
	if !strings.Contains(page, "Cancelling French") {
		t.Fatal("second reader cannot see cancellation")
	}
	form.Set("csrf", cancel.Get("csrf"))
	if err := f.st.UnassignUserFolder(ctx, "u1", f.folder); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, path + "/download"} {
		if resp, _ := f.get(t, p, f.cookie); resp.StatusCode != 404 {
			t.Fatalf("%s without access: %d", p, resp.StatusCode)
		}
	}
	post(404)
}

type editionFixture struct {
	*api.Server
	edition narrate.Edition
}

func (f editionFixture) BookEdition(context.Context, string, string, bool) (narrate.Edition, bool, error) {
	return f.edition, true, nil
}

func TestBookMenuDownloadsAvailableEdition(t *testing.T) {
	f := newBooksFixture(t)
	id := f.addBook(t, "sample", browserTestEPUB(t))
	path := "/ui/books/" + id
	for _, tc := range []struct {
		edition narrate.Edition
		target  string
	}{
		{narrate.Edition{Job: "pending"}, "/download"},
		{narrate.Edition{Revision: "saved", Languages: []string{"en", "fr"}}, "/languages/download"},
	} {
		f.ui.Downloads = editionFixture{f.api, tc.edition}
		_, page := f.get(t, path, f.cookie)
		_, menu, _ := strings.Cut(page, `<details class="bookmenu">`)
		menu, _, _ = strings.Cut(menu, "</details>")
		want := `href="../books/` + id + tc.target + `"`
		if strings.Count(menu, "/download") != 1 || !strings.Contains(menu, want+`>Download</a>`) {
			t.Errorf("expected a single Download action for %s, got %s", tc.target, menu)
		}
		_, refresh := f.getFragment(t, path+"/languages?version=previous", f.cookie)
		if !strings.Contains(refresh, `id="edition-download" `+want+` hx-swap-oob="true">Download</a>`) {
			t.Errorf("language refresh did not update Download to %s", tc.target)
		}
	}
}

func TestEditionConversionNotice(t *testing.T) {
	f := newBooksFixture(t)
	older := f.addBook(t, "older", browserTestEPUBVersion(t, "2.0"))
	newer := f.addBook(t, "newer", browserTestEPUB(t))
	for _, tc := range []struct {
		book    string
		edition narrate.Edition
		want    bool
	}{
		{older, narrate.Edition{}, true},
		{older, narrate.Edition{State: "failed", Target: "fr"}, true},
		{older, narrate.Edition{Revision: "saved", Languages: []string{"en", "fr"}}, false},
		{newer, narrate.Edition{}, false},
	} {
		f.ui.Downloads = editionFixture{f.api, tc.edition}
		_, page := f.get(t, "/ui/books/"+tc.book, f.cookie)
		if got := strings.Contains(page, "convert a copy to EPUB 3"); got != tc.want {
			t.Errorf("conversion notice for %+v: got %t", tc, got)
		}
	}
}

func bilingualBook(t *testing.T, f *booksFixture) string {
	t.Helper()
	raw := translationEPUB(t)
	id := f.addBook(t, "bilingual", raw)
	a, err := export.OpenArchive(filepath.Join(f.root, "bilingual.epub"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	book, err := a.PrepareTranslation("fr", true)
	if err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if err := book.Write(a, &data, []string{"Bonjour.", "Au revoir."}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(f.cache.Root(), "translations")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("%x", sha256.Sum256(raw))
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(id+"\x00"+source)))
	info := fmt.Sprintf(`{"book":%q,"source":%q,"revision":"test","languages":["en","fr"],"state":"done"}`, id, source)
	if err := os.WriteFile(filepath.Join(dir, key+".json"), []byte(info), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, key+"-test.epub"), data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestBookReadingLanguage(t *testing.T) {
	f := newBooksFixture(t)
	id := bilingualBook(t, f)
	f.api.StartTranslations(t.Context(), filepath.Join(f.cache.Root(), "translations"))
	base := "/ui/books/" + id
	path := base + "/languages"
	_, page := f.get(t, base, f.cookie)
	if !strings.Contains(page, `class="reading-language"`) || !strings.Contains(page, `value="en" selected`) {
		t.Fatal("missing reading language picker or original selection")
	}
	form := url.Values{"operation": {"read"}, "language": {"fr"}}
	if got := f.postForm(t, path, f.cookie, form).StatusCode; got != http.StatusForbidden {
		t.Fatalf("change without CSRF token returned %d", got)
	}
	form.Set("csrf", csrfFrom(t, page))
	resp := f.postForm(t, path, f.cookie, form)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "../"+id {
		t.Fatalf("expected redirect back to book, got %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	_, alice := f.get(t, base, f.cookie)
	_, bob := f.get(t, base, f.readerCookie(t))
	if !strings.Contains(alice, `value="fr" selected`) || !strings.Contains(bob, `value="en" selected`) {
		t.Fatal("reading language should be personal")
	}
	f.ui.Downloads = editionFixture{f.api, narrate.Edition{
		Revision: "test", Languages: []string{"en", "fr"}, Job: "active", Version: "v2", Target: "it",
	}}
	_, progress := f.get(t, path+"?version=v2", f.cookie)
	if !strings.Contains(progress, `id="edition-status-link"`) || !strings.Contains(progress, "hx-swap-oob") || strings.Contains(progress, "<form") {
		t.Fatal("polling should update the status without replacing the picker")
	}
}

func TestReaderSwitchesLanguageInARealBrowser(t *testing.T) {
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no chromium; set LISEUR_CHROME to run the browser check")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to drive the browser with")
	}
	parallelBrowser(t)
	f := newBooksFixture(t)
	id := bilingualBook(t, f)
	ts, readerHost := splitOriginServer(t, f)
	cookie := f.loginTo(t, ts, "alice")
	cmd := exec.Command(node, filepath.Join("testdata", "readerbrowser.mjs"))
	cmd.Env = append(os.Environ(),
		"SMOKE_CHROME="+chrome,
		"SMOKE_URL="+ts.URL+"/ui/books/"+id+"/read",
		"SMOKE_COOKIE="+cookie.Name+"="+cookie.Value,
		"SMOKE_HOST="+strings.TrimPrefix(ts.URL, "http://"),
		"SMOKE_MAP="+readerHost,
		"SMOKE_DETACHED=1",
		"SMOKE_LANGUAGE=1",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("switching reading languages: %v\n%s", err, out)
	}
}
