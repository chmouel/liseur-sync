//go:build unix

// Package webui_test exercises the books UI against the real content
// package rather than against fakes. It lives outside the package
// because the API server imports this one, and a page that claims a
// book can be downloaded is only worth anything if the bytes behind it
// came off a real folder the way a scan puts them there.
package webui_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/api"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/webui"
)

type booksFixture struct {
	ts     *httptest.Server
	st     store.Store
	cache  *content.Cache
	rec    *content.Reconciler
	api    *api.Server
	ui     *webui.Server
	cfg    config.Config
	cookie *http.Cookie
	// folder is the id of the watched folder, and root is where it is on
	// disk. Every book in these tests is a file written under root and
	// then reconciled, because that is the only way a book gets into the
	// catalog now (ADR-0017).
	folder string
	root   string
}

func newBooksFixture(t *testing.T, tune ...func(*webui.Server)) *booksFixture {
	t.Helper()
	dir := t.TempDir()
	st := webui.NewTestStore(t)
	cacheDir := filepath.Join(dir, "cache")
	if err := os.Mkdir(cacheDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cache, err := content.OpenCache(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cache.Close() })

	hash, _ := auth.HashPassword("hunter2hunter")
	for _, u := range []store.User{
		{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()},
		{ID: "u2", Name: "bob", Argon2Hash: hash, CreatedAt: time.Now()},
	} {
		if err := st.CreateUser(t.Context(), u); err != nil {
			t.Fatal(err)
		}
	}

	root := filepath.Join(dir, "books")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	folder := store.Folder{
		ID: "folder-web", Name: "Alice's Books", RootPath: root,
		Kind: store.FolderPlain, CreatedAt: time.Now().UTC(),
	}
	if err := st.CreateFolder(t.Context(), folder); err != nil {
		t.Fatal(err)
	}
	for _, userID := range []string{"u1", "u2"} {
		if err := st.AssignUserFolder(t.Context(), userID, folder.ID); err != nil {
			t.Fatal(err)
		}
	}

	cfg := config.Default()
	cfg.InsecureHTTP = true
	reconciler := content.NewReconciler(st, content.ScanLimits{},
		cfg.EPUBLimits(), nil)
	ingester := content.NewIngester(reconciler)
	apiSrv := &api.Server{
		St: st, Auth: auth.NewService(st), Cfg: cfg,
		LoginLimiter: auth.NewRateLimiter(100, time.Minute),
		OPDSLimiter:  auth.NewRateLimiter(100, time.Minute),
		Files:        content.NewFiles(st), Covers: cache,
		Ingest: ingester, Removal: ingester,
	}
	ui := &webui.Server{
		St: st, Auth: auth.NewService(st), Cfg: cfg, SmartShelfMatcher: apiSrv,
		LoginLimiter: auth.NewRateLimiter(100, time.Minute),
		Downloads:    apiSrv, Covers: apiSrv, Uploads: apiSrv,
		Deletes: apiSrv,
	}
	for _, fn := range tune {
		fn(ui)
	}
	mux := http.NewServeMux()
	ui.Mount(mux, func(h http.Handler) http.Handler { return h })
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)

	f := &booksFixture{
		ts: ts, st: st, cache: cache, api: apiSrv, ui: ui, cfg: cfg,
		folder: folder.ID, root: root,
		rec: reconciler,
	}
	f.cookie = f.login(t, "alice")
	return f
}

func TestSmartShelfWebBrowseUsesLiveMatchesAndTemporaryFilters(t *testing.T) {
	f := newBooksFixture(t, func(s *webui.Server) { s.SmartShelves = true })
	bookWithMetadata(t, f, "dragon-one")
	bookWithMetadata(t, f, "dragon-two")
	definition := smartshelf.Definition{
		Version: smartshelf.Version,
		Filter: smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{{
			Field: smartshelf.FieldTitle, Operator: smartshelf.Contains,
			Value: json.RawMessage(`"Title of dragon-"`),
		}}},
		Sort: smartshelf.SortOrder{Field: smartshelf.FieldTitle, Direction: "ascending"},
	}
	encoded, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	if count, matches, err := f.api.MatchSmartShelf(t.Context(), "u1", definition, 0, 30); err != nil || count != 2 || len(matches) != 2 {
		t.Fatalf("shared matcher returned count=%d matches=%d err=%v", count, len(matches), err)
	}
	shelf, err := f.st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "live-shelf", Name: "Live shelf", Icon: "book", Definition: string(encoded),
	}, 0)
	if err != nil {
		t.Fatal(err)
	}

	resp, page := f.get(t, "/ui/smart-shelves/"+shelf.ID, f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "2 books") ||
		!strings.Contains(page, "A Series") || !strings.Contains(page, `id="group-series-toggle"`) {
		t.Fatalf("browse did not show live matches: status=%d page=%s", resp.StatusCode, page)
	}

	temporary := url.Values{
		"sort_field": {"title"}, "sort_direction": {"descending"},
		"filter_field": {"title"}, "filter_operator": {"contains"}, "filter_value": {"dragon-one"},
	}
	resp, page = f.get(t, "/ui/smart-shelves/"+shelf.ID+"?"+temporary.Encode(), f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "1 book") ||
		!strings.Contains(page, "Title of dragon-one") || strings.Contains(page, "Title of dragon-two") {
		t.Fatalf("temporary filter was not applied: status=%d page=%s", resp.StatusCode, page)
	}
	unchanged, err := f.st.SmartShelf(t.Context(), "u1", shelf.ID)
	if err != nil || unchanged.Definition != string(encoded) {
		t.Fatalf("temporary view changed saved definition: shelf=%+v err=%v", unchanged, err)
	}
	resp, page = f.get(t, "/ui/smart-shelves/"+shelf.ID+"?sort_field=unknown", f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "Temporary filter or sorting is invalid.") {
		t.Fatalf("invalid temporary sort was not reported in the browse page: status=%d", resp.StatusCode)
	}

	if err := f.st.UnassignUserFolder(t.Context(), "u2", f.folder); err != nil {
		t.Fatal(err)
	}
	bob := f.readerCookie(t)
	if resp, _ := f.get(t, "/ui/smart-shelves/"+shelf.ID, bob); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("another account opened Alice's shelf: status=%d", resp.StatusCode)
	}
	bobShelf, err := f.st.SaveSmartShelf(t.Context(), "u2", store.SmartShelf{
		ID: "bob-shelf", Name: "Bob shelf", Icon: "book", Definition: string(encoded),
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	resp, page = f.get(t, "/ui/smart-shelves/"+bobShelf.ID, bob)
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "0 books") ||
		strings.Contains(page, "Title of dragon-one") || strings.Contains(page, "Title of dragon-two") {
		t.Fatalf("browse exposed books outside Bob's folder grants: status=%d page=%s", resp.StatusCode, page)
	}

	_, editor := f.get(t, "/ui/smart-shelves/"+shelf.ID+"/edit", f.cookie)
	csrf := csrfFrom(t, editor)
	listForm := url.Values{"csrf": {csrf}, "view": {"list"}, "back": {"smart-shelves/" + shelf.ID}}
	listRequest, err := http.NewRequest(http.MethodPost, f.ts.URL+"/ui/preferences", strings.NewReader(listForm.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	listRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	listRequest.AddCookie(f.cookie)
	listResponse, err := noRedirectClient().Do(listRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer listResponse.Body.Close()
	var listCookie *http.Cookie
	for _, cookie := range listResponse.Cookies() {
		if cookie.Name == "liseur_ui" {
			listCookie = cookie
		}
	}
	if listResponse.StatusCode != http.StatusSeeOther || listCookie == nil {
		t.Fatalf("switching to list view: status=%d cookies=%v", listResponse.StatusCode, listResponse.Cookies())
	}
	sortRequest, err := http.NewRequest(http.MethodGet,
		f.ts.URL+"/ui/smart-shelves/"+shelf.ID+"?sort_field=title&sort_direction=descending", nil)
	if err != nil {
		t.Fatal(err)
	}
	sortRequest.AddCookie(f.cookie)
	sortRequest.AddCookie(listCookie)
	sortResponse, err := noRedirectClient().Do(sortRequest)
	if err != nil {
		t.Fatal(err)
	}
	sorted, err := io.ReadAll(sortResponse.Body)
	sortResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	firstTitle := strings.Index(string(sorted), "Title of dragon-two")
	secondTitle := strings.Index(string(sorted), "Title of dragon-one")
	if sortResponse.StatusCode != http.StatusOK || firstTitle < 0 || secondTitle < firstTitle {
		t.Fatalf("temporary sort was not applied: status=%d", sortResponse.StatusCode)
	}
	previewForm := url.Values{
		"csrf": {csrf}, "name": {shelf.Name}, "icon": {shelf.Icon}, "revision": {"1"},
		"current_definition": {string(encoded)}, "sort_field": {"title"},
		"sort_direction": {"ascending"}, "action": {"preview"},
	}
	request, err := http.NewRequest(http.MethodPost, f.ts.URL+"/ui/smart-shelves/"+shelf.ID, strings.NewReader(previewForm.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(f.cookie)
	resp, err = noRedirectClient().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	preview, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview status=%d", resp.StatusCode)
	}
	if !strings.Contains(string(preview), "Matching books") || !strings.Contains(string(preview), ">2 books<") {
		t.Fatalf("preview count missing: %s", preview)
	}
	unchanged, err = f.st.SmartShelf(t.Context(), "u1", shelf.ID)
	if err != nil || unchanged.Revision != 1 || unchanged.Definition != string(encoded) {
		t.Fatalf("preview changed saved shelf: shelf=%+v err=%v", unchanged, err)
	}
}

func TestSmartShelfWebBrowsePaginatesMatchingBooks(t *testing.T) {
	f := newBooksFixture(t, func(s *webui.Server) { s.SmartShelves = true })
	for i := range 31 {
		name := fmt.Sprintf("page-%02d", i)
		f.observe(t, store.ObservedBook{
			RelativePath: name + ".epub", MTime: time.Now().UTC(),
			OriginalFilename: name + ".epub", MediaType: "application/epub+zip",
			Title: "Title of " + name, Series: []store.ObservedSeries{{Name: "Pagination Series"}},
		})
	}
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"contains","value":"Title of page-"}]},"sort":{"field":"title","direction":"ascending"}}`
	shelf, err := f.st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "page-shelf", Name: "Paged shelf", Icon: "book", Definition: definition,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	resp, first := f.get(t, "/ui/smart-shelves/"+shelf.ID, f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(first, "31 books") ||
		!strings.Contains(first, "Next page") {
		t.Fatalf("first page did not expose exact count and next link: status=%d", resp.StatusCode)
	}
	resp, last := f.get(t, "/ui/smart-shelves/"+shelf.ID+"?offset=30", f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(last, "31 books") ||
		!strings.Contains(last, "Previous page") || !strings.Contains(last, "Title of page-30") ||
		strings.Contains(last, "Title of page-00") {
		t.Fatalf("last page did not contain its matching slice: status=%d", resp.StatusCode)
	}
}

// addBook writes a publication into the watched folder and runs the pass
// that puts it in the catalog, then returns the book id the store minted
// for it. This is the only way books arrive now: there is no upload.
func (f *booksFixture) addBook(t *testing.T, name string, body []byte) string {
	t.Helper()
	relative := name + ".epub"
	if err := os.WriteFile(filepath.Join(f.root, relative), body, 0o644); err != nil {
		t.Fatal(err)
	}
	f.reconcile(t)
	return f.bookAt(t, relative)
}

// observe states one book to the catalog without a file behind it, for
// the tests that care what a page does with metadata rather than with
// bytes. complete is false, which is the store's word for "this pass has
// no opinion about what it did not see" — so seeding one book does not
// declare every other one missing.
func (f *booksFixture) observe(t *testing.T, obs store.ObservedBook) string {
	t.Helper()
	if _, err := f.st.ReconcileFolder(t.Context(), f.folder,
		[]store.ObservedBook{obs}, false, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	return f.bookAt(t, obs.RelativePath)
}

// bookWithMetadata catalogues a book carrying the metadata a pass reads
// out of a file, without needing a file that really holds it.
func bookWithMetadata(t *testing.T, f *booksFixture, name string) string {
	t.Helper()
	return f.observe(t, store.ObservedBook{
		RelativePath: name + ".epub", SizeBytes: 4096, MTime: time.Now().UTC(),
		ContentSHA256:    strings.Repeat(name[:1], 64),
		OriginalFilename: name + ".epub", MediaType: "application/epub+zip",
		Title:         "Title of " + name,
		Description:   "A book about " + name + ".",
		Publisher:     "A Publisher",
		PublishedDate: "1979",
		Tags:          []string{"fiction"},
		Series:        []store.ObservedSeries{{Name: "A Series"}},
		Contributors: []store.ObservedContributor{
			{Name: "Ann Author", Role: store.ContributorRoleAuthor, Position: 1},
		},
	})
}

// reconcile runs one pass over the fixture's folder, exactly as the
// watcher does.
func (f *booksFixture) reconcile(t *testing.T) {
	t.Helper()
	folder, err := f.st.FolderByID(t.Context(), "", f.folder)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.rec.Reconcile(t.Context(), folder); err != nil {
		t.Fatal(err)
	}
}

// bookAt finds the catalogued book for one relative path. A path is the
// identity of a book in a plain folder, so this is a lookup rather than
// a guess.
func (f *booksFixture) bookAt(t *testing.T, relative string) string {
	t.Helper()
	books, err := f.st.ListCatalogBooks(t.Context(), "", f.folder, nil, 200)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range books {
		if b.RelativePath == relative {
			return b.ID
		}
	}
	t.Fatalf("no catalogued book at %q", relative)
	return ""
}

// uiWithoutCovers is the same UI on the same data with content storage
// switched off, which is a supported configuration rather than an error.
func (f *booksFixture) uiWithoutCovers() *webui.Server {
	return &webui.Server{
		St: f.st, Auth: auth.NewService(f.st), Cfg: f.cfg,
		LoginLimiter: auth.NewRateLimiter(100, time.Minute),
	}
}

func (f *booksFixture) login(t *testing.T, user string) *http.Cookie {
	t.Helper()
	return f.loginTo(t, f.ts, user)
}

// loginTo signs in against a specific server, so a test can exercise a
// second instance over the same database.
func (f *booksFixture) loginTo(
	t *testing.T, server *httptest.Server, user string,
) *http.Cookie {
	t.Helper()
	resp, err := noRedirectClient().PostForm(server.URL+"/ui/login", url.Values{
		"username": {user}, "password": {"hunter2hunter"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	for _, c := range resp.Cookies() {
		if strings.Contains(c.Name, "session") {
			return c
		}
	}
	t.Fatalf("no session cookie for %s", user)
	return nil
}

// readerCookie signs in the second account, which the fixture explicitly
// grants access to its folder.
func (f *booksFixture) readerCookie(t *testing.T) *http.Cookie {
	t.Helper()
	return f.login(t, "bob")
}

func noRedirectClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func (f *booksFixture) get(t *testing.T, path string, cookie *http.Cookie) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, f.ts.URL+path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func csrfFrom(t *testing.T, html string) string {
	t.Helper()
	const marker = `name="csrf" value="`
	i := strings.Index(html, marker)
	if i < 0 {
		t.Fatal("no csrf field in page")
	}
	rest := html[i+len(marker):]
	return rest[:strings.Index(rest, `"`)]
}

// postForm posts a urlencoded form the way the page's buttons do.
func (f *booksFixture) postForm(
	t *testing.T, path string, cookie *http.Cookie, form url.Values,
) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, f.ts.URL+path,
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

// TestBooksUIServesABook is the browser half of the MVP: a file appears
// in a watched folder, a pass catalogues it, and the page it gets is a
// page you can download the same bytes from.
func TestBooksUIServesABook(t *testing.T) {
	f := newBooksFixture(t)
	body := []byte(strings.Repeat("web-epub", 50))
	bookID := f.addBook(t, "moby", body)

	resp, html := f.get(t, "/ui/library?folder="+f.folder, f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("library: %d", resp.StatusCode)
	}
	if !strings.Contains(html, bookID) {
		t.Fatalf("the book is not on the shelf:\n%s", html)
	}

	resp, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("book page: %d", resp.StatusCode)
	}
	if !strings.Contains(page, "moby.epub") {
		t.Errorf("the book page does not name its file:\n%s", page)
	}
	// Nothing on this page changes anything: the folder is somebody
	// else's and this server only reads it.
	for _, gone := range []string{"/metadata", "/delete", "/restore", "/accept"} {
		if strings.Contains(page, gone) {
			t.Errorf("book page still offers %q", gone)
		}
	}

	resp, download := f.get(t, "/ui/books/"+bookID+"/download", f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download: %d", resp.StatusCode)
	}
	if download != string(body) {
		t.Error("the download is not the bytes that were put in the folder")
	}
}

// TestBookReadingStatusCanBeToggled verifies the manual control writes an
// explicit status act beside the position stream other clients sync, and
// that marking unread still resets the position (ADR-0066).
func TestBookReadingStatusCanBeToggled(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "toggle", []byte(strings.Repeat("web-epub", 50)))

	reading := func(workID string) store.WorkReading {
		t.Helper()
		reads, err := f.st.WorkReadings(t.Context(), "u1", []string{workID})
		if err != nil {
			t.Fatal(err)
		}
		return reads[workID]
	}

	resp, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, `value="read"`) || !strings.Contains(page, ">Unread<") {
		t.Fatalf("new book should offer mark read: status=%d page=%s", resp.StatusCode, page)
	}
	resp = f.postForm(t, "/ui/books/"+bookID+"/reading-status", f.cookie, url.Values{
		"csrf": {csrfFrom(t, page)}, "status": {"read"},
	})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("mark read: got %d", resp.StatusCode)
	}

	link, err := f.st.UserBookWork(t.Context(), "u1", bookID)
	if err != nil {
		t.Fatal(err)
	}
	if got := reading(link.WorkID); got.Choice != store.ReadingStatusFinished || got.HasPosition {
		t.Fatalf("mark read wrote %+v, want a finished act and no position", got)
	}
	if ops, err := f.st.Positions(t.Context(), "u1", link.WorkID, 1); err != nil || len(ops) != 0 {
		t.Fatalf("mark read moved the position: ops=%+v err=%v", ops, err)
	}
	_, page = f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(page, `value="unread"`) || !strings.Contains(page, ">Finished<") {
		t.Fatalf("read book should offer mark unread: %s", page)
	}

	resp = f.postForm(t, "/ui/books/"+bookID+"/reading-status", f.cookie, url.Values{
		"csrf": {csrfFrom(t, page)}, "status": {"unread"},
	})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("mark unread: got %d", resp.StatusCode)
	}
	if got := reading(link.WorkID); got.Choice != store.ReadingStatusUnread ||
		!got.HasPosition || got.Progression != 0 {
		t.Fatalf("mark unread wrote %+v, want an unread act and a reset position", got)
	}
	if ops, err := f.st.Positions(t.Context(), "u1", link.WorkID, 1); err != nil || len(ops) != 1 || ops[0].Progression != 0 {
		t.Fatalf("mark unread reset: ops=%+v err=%v", ops, err)
	}
	_, page = f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(page, `value="read"`) || !strings.Contains(page, ">Unread<") {
		t.Fatalf("unread book should offer mark read: %s", page)
	}
}

// TestResumingABookIsOfferedTheWithdrawal: the pages that can resume a
// book are told when the newest act on it is an explicit unread, so the
// reader resumes by sending an `automatic` act beside the position
// (ADR-0066). A book the reader never chose anything about is told
// nothing, and neither is one marked read.
func TestResumingABookIsOfferedTheWithdrawal(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "resume", []byte(strings.Repeat("web-epub", 50)))
	seedAudiobook(t, f, bookID, true)

	carried := func(path string) bool {
		t.Helper()
		resp, page := f.get(t, path, f.cookie)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", path, resp.StatusCode)
		}
		return strings.Contains(page, `data-reading-choice="unread"`)
	}
	if carried("/ui/books/" + bookID + "/read") {
		t.Fatal("a reader who chose nothing was told to withdraw a choice")
	}
	if carried("/ui/books/" + bookID) {
		t.Fatal("an audiobook with no choice was told to withdraw one")
	}

	mark := func(status string) {
		t.Helper()
		_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
		resp := f.postForm(t, "/ui/books/"+bookID+"/reading-status", f.cookie, url.Values{
			"csrf": {csrfFrom(t, page)}, "status": {status},
		})
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("mark %s: %d", status, resp.StatusCode)
		}
	}

	mark("read")
	for _, path := range []string{"/ui/books/" + bookID + "/read", "/ui/books/" + bookID} {
		if carried(path) {
			t.Fatalf("%s told a finished book to withdraw its choice", path)
		}
	}

	mark("unread")
	if !carried("/ui/books/" + bookID + "/read") {
		t.Fatal("the reader was not told the book is unread")
	}
	if !carried("/ui/books/" + bookID) {
		t.Fatal("the audiobook player was not told the book is unread")
	}
}

// TestBookPageIsANotFoundForAnUnknownID: an id that is not a book is a
// 404, not a blank page and not a 500.
func TestBookPageIsANotFoundForAnUnknownID(t *testing.T) {
	f := newBooksFixture(t)
	resp, _ := f.get(t, "/ui/books/no-such-book", f.cookie)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown book: %d, want 404", resp.StatusCode)
	}
}

// TestBooksUIAllowsTheSameFolderForTwoAssignedAccounts checks that grants
// are many-to-many rather than folder ownership.
func TestBooksUIAllowsTheSameFolderForTwoAssignedAccounts(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "shared", []byte(strings.Repeat("shared-bytes", 40)))

	bob := f.login(t, "bob")
	resp, html := f.get(t, "/ui/library?folder="+f.folder, bob)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bob's library: %d", resp.StatusCode)
	}
	if !strings.Contains(html, bookID) {
		t.Fatalf("bob cannot see the shared catalog:\n%s", html)
	}
	resp, _ = f.get(t, "/ui/books/"+bookID, bob)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bob's book page: %d", resp.StatusCode)
	}
	resp, _ = f.get(t, "/ui/books/"+bookID+"/download", bob)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bob's download: %d", resp.StatusCode)
	}
}

func TestBooksUIHidesDirectURLsWithoutAFolderGrant(t *testing.T) {
	f := newBooksFixture(t)
	bookID := bookWithMetadata(t, f, "private")
	if err := f.st.UnassignUserFolder(t.Context(), "u2", f.folder); err != nil {
		t.Fatal(err)
	}
	if err := f.st.SetUserAdmin(t.Context(), "u2", true); err != nil {
		t.Fatal(err)
	}
	bob := f.login(t, "bob")

	resp, page := f.get(t, "/ui/library?folder="+f.folder, bob)
	if resp.StatusCode != http.StatusNotFound || strings.Contains(page, bookID) {
		t.Fatalf("hidden library = %d, contains book = %v, want 404", resp.StatusCode, strings.Contains(page, bookID))
	}
	resp, page = f.get(t, "/ui/entities/contributors", bob)
	if resp.StatusCode != http.StatusOK || strings.Contains(page, "Ann Author") {
		t.Fatalf("hidden contributor leaked: status=%d page=%s", resp.StatusCode, page)
	}

	for _, path := range []string{
		"/ui/folders/" + f.folder + "/search?q=private",
		"/ui/books/" + bookID,
		"/ui/books/" + bookID + "/download",
		"/ui/books/" + bookID + "/cover",
		"/ui/books/" + bookID + "/read",
		"/ui/books/" + bookID + "/collections",
	} {
		resp, _ := f.get(t, path, bob)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
	_, emptyLibrary := f.get(t, "/ui/library", bob)
	csrf := csrfFrom(t, emptyLibrary)
	for path, form := range map[string]url.Values{
		"/ui/books/" + bookID + "/reading-status": {
			"csrf": {csrf}, "status": {"read"},
		},
		"/ui/books/" + bookID + "/series": {
			"csrf": {csrf}, "name": {"Leaked Series"},
		},
		"/ui/books/" + bookID + "/collections": {
			"csrf": {csrf}, "new": {"Leaked Collection"},
		},
		"/ui/books/" + bookID + "/destroy": {
			"csrf": {csrf},
		},
	} {
		if resp := f.postForm(t, path, bob, form); resp.StatusCode != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

// TestBooksUIRequiresASession: every books route is behind the session,
// so an unauthenticated request is sent to the login page rather than
// being answered.
func TestBooksUIRequiresASession(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "private", []byte(strings.Repeat("bytes", 40)))
	for _, path := range []string{
		"/ui/library",
		"/ui/books/" + bookID,
		"/ui/books/" + bookID + "/download",
		"/ui/books/" + bookID + "/cover",
		"/ui/books/" + bookID + "/collections",
		"/ui/folders/" + f.folder + "/search",
		"/ui/entities/series",
	} {
		resp, _ := f.get(t, path, nil)
		if resp.StatusCode != http.StatusSeeOther {
			t.Errorf("%s: %d, want a redirect to login", path, resp.StatusCode)
		}
	}
}

// TestBooksUIDropsAMissingBooksDownload: a file that leaves the folder
// keeps its row — everybody's reading positions hang off it — but the
// page stops offering bytes it no longer has.
func TestBooksUIDropsAMissingBooksDownload(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "vanishing", []byte(strings.Repeat("gone-soon", 40)))
	// A second book that stays: a pass that sees nothing at all is
	// indistinguishable from an unmounted disk, so the store declines to
	// conclude anything from an empty folder.
	f.addBook(t, "staying", []byte(strings.Repeat("still-here", 40)))

	if err := os.Remove(filepath.Join(f.root, "vanishing.epub")); err != nil {
		t.Fatal(err)
	}
	f.reconcile(t)

	book, err := f.st.CatalogBookByID(t.Context(), "", bookID)
	if err != nil {
		t.Fatal(err)
	}
	if book.Status != store.BookMissing {
		t.Fatalf("status = %q, want missing", book.Status)
	}
	_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(page, "File missing") || strings.Contains(page, "data-offline-book") {
		t.Error("expected a missing-file notice without an offline action")
	}
	if strings.Contains(page, `books/`+bookID+`/download"`) {
		t.Errorf("a missing book still offers a download:\n%s", page)
	}
	if strings.Contains(page, `books/`+bookID+`/read"`) {
		t.Errorf("a missing book still offers a reader:\n%s", page)
	}
}

// TestBooksGridAndListViews covers the revamp's browse shapes (ADR-0011):
// a grid of covers by default, the old table on request, and the same
// books either way.
func TestBooksGridAndListViews(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))

	_, html := f.get(t, "/ui/library?folder="+f.folder, f.cookie)
	csrf := csrfFrom(t, html)
	if !strings.Contains(html, `class="grid"`) || !strings.Contains(html, `class="bookcard"`) {
		t.Fatal("default browse view is not a grid of cards")
	}
	// A shelf cover is drawn wider than a thumbnail, which is a third
	// of the full size, so the grid asks for the full render.
	if !strings.Contains(html, "/cover?size=full") {
		t.Error("grid does not ask for the full cover")
	}
	if !strings.Contains(html, bookID) {
		t.Error("the book is missing from the grid")
	}

	// Switching to the list is a form post like every other mutation,
	// and it comes back to the folder that was being looked at.
	resp := f.postForm(t, "/ui/preferences", f.cookie, url.Values{
		"csrf": {csrf}, "view": {"list"},
		"back": {"library?folder=" + f.folder},
	})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("view toggle: want 303, got %d", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "library?folder="+f.folder {
		t.Errorf("view toggle returned to %q", loc)
	}
	var pref *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "liseur_ui" {
			pref = c
		}
	}
	if pref == nil {
		t.Fatal("view toggle set no preference cookie")
	}

	req, _ := http.NewRequest("GET", f.ts.URL+"/ui/library?folder="+f.folder, nil)
	req.AddCookie(f.cookie)
	req.AddCookie(pref)
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	list := string(body)
	if strings.Contains(list, `class="bookcard"`) {
		t.Error("list view still rendered cards")
	}
	if !strings.Contains(list, "<table>") || !strings.Contains(list, bookID) {
		t.Error("list view lost the table or the book")
	}
}

// TestBooksHTMXFragmentIsOnlyTheCards pins the endless-scroll contract:
// htmx gets cards and a sentinel, never a second copy of the shell.
func TestBooksHTMXFragmentIsOnlyTheCards(t *testing.T) {
	f := newBooksFixture(t)
	f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))

	req, _ := http.NewRequest("GET", f.ts.URL+"/ui/library?folder="+f.folder, nil)
	req.AddCookie(f.cookie)
	req.Header.Set("HX-Request", "true")
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	frag := string(body)
	if !strings.Contains(frag, `class="bookcard"`) {
		t.Fatal("fragment has no cards")
	}
	for _, shell := range []string{"<html", `class="rail"`, `class="topbar"`, "<table>"} {
		if strings.Contains(frag, shell) {
			t.Errorf("fragment contains %q, so htmx would append the whole page", shell)
		}
	}
}

// TestReadingCardOffersToCarryOnReading is the shelf's whole point: a
// book that is being read and that this server holds an EPUB of must be
// one click from where the reader left off. The cover is that click, the
// numbers behind it are a sublink away, and a work whose file this
// server does not hold offers no Read at all rather than a link that
// leads to an error page.
func TestReadingCardOffersToCarryOnReading(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "novel", []byte(strings.Repeat("web-epub", 50)))

	now := time.Now().UTC()
	if _, err := f.st.ResolveCatalogBookWork(t.Context(), "u1", bookID,
		store.Work{ID: "w-read", UserID: "u1", Title: "novel", CreatedAt: now},
		nil, nil, true, now); err != nil {
		t.Fatal(err)
	}
	// A second work with no catalog book at all: progress synced from a
	// device holding a file this server never saw.
	if err := f.st.CreateWork(t.Context(),
		store.Work{ID: "w-elsewhere", UserID: "u1", Title: "Elsewhere", CreatedAt: now},
		nil, []store.Identifier{{Kind: "sha256", Value: "beef"}}); err != nil {
		t.Fatal(err)
	}

	resp, page := f.get(t, "/ui/library", f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reading page: %d", resp.StatusCode)
	}
	for _, want := range []string{
		`href="books/` + bookID + `/read"`,
		`href="works/w-read"`,
		`href="works/w-read#sessions"`,
		`href="books/` + bookID + `"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("reading card is missing %s:\n%s", want, page)
		}
	}
	// The cover itself is the click that opens the book — and it says
	// which of the two things it will do, since a book that has been
	// started is resumed and one that has not is opened at the front.
	if !strings.Contains(page, `href="books/`+bookID+`/read" title="Read novel"><img`) {
		t.Errorf("the cover does not open the book:\n%s", page)
	}
	// The unmapped work keeps its own page as the only destination.
	if strings.Contains(page, `w-elsewhere/read`) {
		t.Error("a work with no file here was offered a reader")
	}

	// The work page is where the numbers live, and it says how to get
	// back into the book rather than only reporting on it.
	_, work := f.get(t, "/ui/works/w-read", f.cookie)
	for _, want := range []string{`id="sessions"`, `id="stats"`,
		`href="../books/` + bookID + `/read"`} {
		if !strings.Contains(work, want) {
			t.Errorf("work page is missing %s:\n%s", want, work)
		}
	}
}

// TestReadingCardHidesReadWithoutAFile pins the other half: a work
// mapped to a book whose file this server cannot open any more must not
// offer to open it, and must not offer a cover either. It becomes a
// text tile, the same as a work this server never held a file for.
func TestReadingCardHidesReadWithoutAFile(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "vanished", []byte(strings.Repeat("web-epub", 50)))
	f.addBook(t, "staying", []byte(strings.Repeat("still-here", 40)))
	now := time.Now().UTC()
	if _, err := f.st.ResolveCatalogBookWork(t.Context(), "u1", bookID,
		store.Work{ID: "w-empty", UserID: "u1", Title: "Vanished", CreatedAt: now},
		nil, nil, true, now); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.root, "vanished.epub")); err != nil {
		t.Fatal(err)
	}
	f.reconcile(t)

	_, page := f.get(t, "/ui/library?filter=all", f.cookie)
	if strings.Contains(page, `books/`+bookID+`/read`) {
		t.Errorf("offered to read a book whose file is gone:\n%s", page)
	}
	// The reading history survives the file: the work is still on the
	// shelf and still reachable.
	if !strings.Contains(page, `href="works/w-empty"`) {
		t.Errorf("the work is not linked at all:\n%s", page)
	}
	// No cover, because the cover route answers 410 for a book that is
	// not here and an <img> at a 410 is a broken tile, not information.
	if strings.Contains(page, `books/`+bookID+`/cover`) {
		t.Errorf("offered a cover for a book whose file is gone:\n%s", page)
	}
	// The book itself is gone from the catalog listing, which is the
	// half of the page that says what you can read from this server.
	if strings.Contains(page, `href="books/`+bookID+`"`) {
		t.Errorf("listed a book whose file is gone:\n%s", page)
	}
}

func TestBookPageReadingActivity(t *testing.T) {
	f := newBooksFixture(t)
	now := time.Now().UTC()
	sb := seedStatusBook(t, f, now, "reading", 0.5)
	path := "/ui/books/" + sb.book
	_, page := f.get(t, path, f.cookie)
	if !strings.Contains(page, "Continue reading") || strings.Contains(page, "book-activity") {
		t.Fatal("a position without sessions should only offer to resume")
	}
	if err := f.st.AppendSessions(t.Context(), "u1", []store.Session{{
		SessionID: "reading", WorkID: sb.work, DeviceID: "reader",
		StartedAt: now.Add(-15 * time.Minute), EndedAt: now, EndProg: 0.25,
		Origin: store.OriginNative,
	}}); err != nil {
		t.Fatal(err)
	}
	_, page = f.get(t, path, f.cookie)
	for _, want := range []string{"15 min", "Sittings</dt><dd>1", "Last read", "30 min", `href="../works/` + sb.work + `#sessions"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing reading activity %q", want)
		}
	}
	_, other := f.get(t, path, f.readerCookie(t))
	if strings.Contains(other, sb.work) || strings.Contains(other, "Reading log") {
		t.Fatal("reading log leaked to a different reader")
	}
	statusOn(t, f, sb.work, "paused", store.ReadingStatusPaused, 0, now)
	_, page = f.get(t, path, f.cookie)
	if !strings.Contains(page, "Continue reading") || !strings.Contains(page, "50%") || strings.Contains(page, "Remaining") {
		t.Fatal("a paused book should keep its position and resume action without an estimate")
	}
	statusOn(t, f, sb.work, "finished", store.ReadingStatusFinished, 0, now)
	_, page = f.get(t, path, f.cookie)
	if !strings.Contains(page, "15 min") || strings.Contains(page, "Remaining") || strings.Contains(page, "Continue reading") {
		t.Fatal("a finished book should show history without an estimate or a resume prompt")
	}
}

func TestBookPageCredits(t *testing.T) {
	f := newBooksFixture(t)
	volume := 2.0
	id := f.observe(t, store.ObservedBook{
		RelativePath: "story.epub", SizeBytes: 4096, MTime: time.Now().UTC(),
		ContentSHA256: strings.Repeat("a", 64), OriginalFilename: "story.epub",
		MediaType: "application/epub+zip", Title: "Story", Languages: []string{"fr"},
		PublishedDate: "2014-05-25T00:00:00Z",
		Series:        []store.ObservedSeries{{Name: "Stories", Position: &volume}},
		Contributors: []store.ObservedContributor{
			{Name: "Ann Author", Role: store.ContributorRoleAuthor, Position: 1},
			{Name: "Sam Editor", Role: "editor", Position: 2},
		},
	})
	_, page := f.get(t, "/ui/books/"+id, f.cookie)
	hero, info, ok := strings.Cut(page, "<h2>Book information</h2>")
	if !ok || !strings.Contains(hero, "Stories #2") || !strings.Contains(hero, ">Ann Author</a>") || strings.Contains(hero, "Sam Editor") {
		t.Fatal("expected series and linked author above the metadata")
	}
	for _, want := range []string{"25 May 2014", "French", "story.epub", "Sam Editor"} {
		if !strings.Contains(info, want) {
			t.Errorf("missing book information %q", want)
		}
	}
}
