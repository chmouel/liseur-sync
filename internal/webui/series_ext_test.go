//go:build unix

package webui_test

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// The series pages (ADR-0018). The store suite owns the layering; these
// tests are about what a browser can see and do: that a shelf reads in
// order, that a claim made in one account never appears in another's,
// that only an admin writes the shared layer, and that the mutations are
// CSRF-checked like every other web UI write.

// postFragment submits a form as htmx and keeps the response fragment.
func (f *booksFixture) postFragment(
	t *testing.T, path string, cookie *http.Cookie, form url.Values,
) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, f.ts.URL+path,
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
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

// getFragment fetches the dialog the way htmx does. Plain f.get is the
// reader with scripting off, and gets a whole page instead.
func (f *booksFixture) getFragment(
	t *testing.T, path string, cookie *http.Cookie,
) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, f.ts.URL+path, nil)
	req.Header.Set("HX-Request", "true")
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

// seriesBook catalogues a book already placed in a series, the way a
// Calibre folder or a subdirectory would.
func seriesBook(t *testing.T, f *booksFixture, name, series string, pos float64) string {
	t.Helper()
	return f.observe(t, store.ObservedBook{
		RelativePath: name + ".epub", SizeBytes: 4096, MTime: time.Now().UTC(),
		ContentSHA256:    strings.Repeat(name[:1], 64),
		OriginalFilename: name + ".epub", MediaType: "application/epub+zip",
		Title:  "Title of " + name,
		Series: []store.ObservedSeries{{Name: series, Position: &pos}},
	})
}

// seriesIDFor finds the catalogued series by name, since the store mints
// the id.
func seriesIDFor(t *testing.T, f *booksFixture, name string) string {
	t.Helper()
	rows, err := f.st.ListCatalogEntities(t.Context(), "u1", store.EntitySeries, "", 200)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Name == name {
			return row.ID
		}
	}
	t.Fatalf("no series named %q", name)
	return ""
}

func TestSeriesGridShowsFirstThreeCovers(t *testing.T) {
	f := newBooksFixture(t)
	fourth := seriesBook(t, f, "fourth", "Foundation", 4)
	second := seriesBook(t, f, "second", "Foundation", 2)
	first := seriesBook(t, f, "alpha", "Foundation", 1)
	third := seriesBook(t, f, "third", "Foundation", 3)
	_, html := f.get(t, "/ui/entities/series", f.cookie)
	covers := regexp.MustCompile(`src="\.\./books/([^/]+)/cover\?size=thumbnail"`).FindAllStringSubmatch(html, -1)
	if len(covers) != 3 || covers[0][1] != first || covers[1][1] != second || covers[2][1] != third || strings.Contains(html, fourth) || !strings.Contains(html, "4 books") {
		t.Fatalf("unexpected series preview: %v", covers)
	}
}

// TestSeriesShelfReadsInOrder is the page's reason to exist: the run in
// reading order, with the gap that says a volume is missing.
func TestSeriesShelfReadsInOrder(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "third", "Foundation", 3)
	seriesBook(t, f, "first", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")

	resp, html := f.get(t, "/ui/entities/series/"+id, f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("shelf: %d", resp.StatusCode)
	}
	one := strings.Index(html, "Title of first")
	three := strings.Index(html, "Title of third")
	if one < 0 || three < 0 {
		t.Fatalf("shelf is missing a volume:\n%s", html)
	}
	if one > three {
		t.Error("the shelf is not in reading order")
	}
	if got := strings.Count(html, "/cover?size=thumbnail"); got != 2 {
		t.Errorf("reading order has %d thumbnail URLs, want one per volume", got)
	}
	if got := strings.Count(html, "Mark read"); got != 2 {
		t.Errorf("reading order has %d manual read controls, want one per volume", got)
	}
	// Book two is nowhere in the library, and the shelf says so rather
	// than renumbering around it.
	if !strings.Contains(html, "Book 2 is not in the library") {
		t.Errorf("no gap notice on a shelf missing book two:\n%s", html)
	}
	// The next-up call to action points at something unread.
	if !strings.Contains(html, "Next up") {
		t.Error("no next-up on a shelf nothing has been read from")
	}
}

func TestSeriesShelfFeaturesCurrentBookAndAdvances(t *testing.T) {
	f := newBooksFixture(t)
	first := seriesBook(t, f, "first", "A Series", 1)
	current := bookWithMetadata(t, f, "current")
	id := seriesIDFor(t, f, "A Series")
	shelf := "/ui/entities/series/" + id
	now := time.Now().UTC()
	_, initial := f.get(t, shelf, f.cookie)
	f.postForm(t, "/ui/books/"+current+"/reading-status", f.cookie, url.Values{
		"csrf": {csrfFrom(t, initial)}, "status": {"reading"}, "series": {id},
	})
	link, err := f.st.UserBookWork(t.Context(), "u1", current)
	if err != nil {
		t.Fatal(err)
	}
	progressOn(t, f, link.WorkID, "current-position", 0.4, now)
	if err := f.st.AppendSessions(t.Context(), "u1", []store.Session{{
		SessionID: "reading", WorkID: link.WorkID, DeviceID: "reader", Origin: store.OriginNative,
		StartedAt: now.Add(-15 * time.Minute), EndedAt: now, EndProg: 0.4,
	}}); err != nil {
		t.Fatal(err)
	}

	_, page := f.get(t, shelf, f.cookie)
	hero, order, _ := strings.Cut(page, "<h2>Reading order</h2>")
	for _, want := range []string{
		"Continue the series", "A book about current.", "Ann Author", "A Publisher",
		"Continue reading", "15 min", "40%", "../../works/" + link.WorkID + "#sessions",
		"../../books/" + current + "/read", "../../books/" + current + "/download",
	} {
		if !strings.Contains(hero, want) {
			t.Errorf("missing %q in current book", want)
		}
	}
	if valueOfInput(t, hero, "series") != id || strings.Count(order, `name="series"`) != 2 {
		t.Fatal("reading controls must return to the shelf")
	}
	_, marked, ok := strings.Cut(order, `aria-current="step"`)
	row, _, _ := strings.Cut(marked, "</li>")
	if !ok || !strings.Contains(row, "books/"+current+"/cover") || strings.Contains(marked, `aria-current="step"`) {
		t.Error("only the featured volume should be marked as current")
	}
	_, other := f.get(t, shelf, f.login(t, "bob"))
	if strings.Contains(other, link.WorkID) || strings.Contains(other, "15 min") || !strings.Contains(other, "Next up") {
		t.Fatal("the featured book exposed another reader's activity")
	}

	for _, book := range []string{current, first} {
		resp := f.postForm(t, "/ui/books/"+book+"/reading-status", f.cookie, url.Values{
			"csrf": {csrfFrom(t, page)}, "status": {"read"}, "series": {id},
		})
		loc, err := resp.Location()
		if err != nil || loc.Path != shelf || loc.Query().Get("problem") != "" {
			t.Fatalf("status change returned to %v, want %s (err %v)", loc, shelf, err)
		}
		_, page = f.get(t, loc.RequestURI(), f.cookie)
		if book == current && !strings.Contains(page, "books/"+first+"/cover?size=full") {
			t.Fatal("the next unread volume was not featured")
		}
	}
	if strings.Contains(page, "book-hero") || !strings.Contains(page, "Reading order") {
		t.Fatal("completed shelf should show only the reading order")
	}
}

func TestSeriesShelfStatusReturn(t *testing.T) {
	f := newBooksFixture(t)
	book := bookWithMetadata(t, f, "first")
	id := seriesIDFor(t, f, "A Series")
	shelf := "/ui/entities/series/" + id
	cursor := "2000-01-01T00:00:00Z|previous"
	_, page := f.get(t, shelf+"?cursor="+url.QueryEscape(cursor), f.cookie)
	if valueOfInput(t, page, "cursor") != cursor {
		t.Fatal("reading controls lost the shelf cursor")
	}
	for _, tc := range []struct{ series, cursor, wantPath, wantCursor string }{
		{id, cursor, shelf, cursor},
		{id, "invalid", shelf, ""},
		{"//other.example", cursor, "/ui/books/" + book, ""},
	} {
		resp := f.postForm(t, "/ui/books/"+book+"/reading-status", f.cookie, url.Values{
			"csrf": {csrfFrom(t, page)}, "status": {"read"}, "series": {tc.series}, "cursor": {tc.cursor},
		})
		loc, err := resp.Location()
		if err != nil || loc.Path != tc.wantPath || loc.Query().Get("cursor") != tc.wantCursor {
			t.Errorf("return for %q and %q = %v, %v", tc.series, tc.cursor, loc, err)
		}
	}
	_, empty := f.get(t, shelf+"?cursor="+url.QueryEscape("2100-01-01T00:00:00Z|last"), f.cookie)
	if !strings.Contains(empty, "Nothing on this shelf") || strings.Contains(empty, "book-hero") {
		t.Fatal("an empty page should show the shelf controls without a featured book")
	}
}

// TestSeriesShelfIsPerReader is the tenant-isolation test for the web
// half. The catalog is shared; a claim over it is not.
func TestSeriesShelfIsPerReader(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "stray", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")
	bob := f.login(t, "bob")

	// Alice takes the book out of the series, for herself.
	_, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	csrf := csrfFrom(t, form)
	resp, _ := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("clearing the series: %d", resp.StatusCode)
	}

	_, mine := f.get(t, "/ui/entities/series/"+id, f.cookie)
	if strings.Contains(mine, "Title of stray") {
		t.Error("the book is still on the shelf of the reader who removed it")
	}
	_, theirs := f.get(t, "/ui/entities/series/"+id, bob)
	if !strings.Contains(theirs, "Title of stray") {
		t.Error("one reader's claim emptied another reader's shelf")
	}

	// And the series index: alice's now holds nothing, bob's still does.
	_, mineIndex := f.get(t, "/ui/entities/series", f.cookie)
	if strings.Contains(mineIndex, "Foundation") {
		t.Error("a series nothing claims is still listed")
	}
	_, theirIndex := f.get(t, "/ui/entities/series", bob)
	if !strings.Contains(theirIndex, "Foundation") {
		t.Error("a stranger's claim removed a series from the index")
	}
}

// TestSeriesAssignAddsAndResets walks the dialog: name a series that
// does not exist, see it, then put the book back the way the folder had
// it.
func TestSeriesAssignAddsAndResets(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)

	_, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	if !strings.Contains(form, "Foundation") {
		t.Fatalf("the dialog does not show what the folder said:\n%s", form)
	}
	if strings.Contains(form, "Restore defaults") {
		t.Error("a reset is offered when there is no claim to reset")
	}
	csrf := csrfFrom(t, form)

	resp, after := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{
			"csrf": {csrf}, "name": {"The Robot Novels"}, "position": {"2"},
		})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("assigning: %d", resp.StatusCode)
	}
	if !strings.Contains(after, "The Robot Novels #2") || !strings.Contains(after, `hx-swap-oob="true"`) ||
		strings.Contains(after, "series-assign-form") {
		t.Errorf("save should replace the header and close the editor:\n%s", after)
	}
	_, editor := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	if !strings.Contains(editor, "Restore defaults") || !strings.Contains(editor, "From folder: Foundation #1") {
		t.Errorf("no reset preview after a claim:\n%s", editor)
	}
	// The book page follows, because the claim is what the catalog now
	// resolves to for this reader.
	_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(page, "The Robot Novels") {
		t.Error("the book page does not show the claimed series")
	}

	resp, reset := f.postFragment(t, "/ui/books/"+bookID+"/series/reset",
		f.cookie, url.Values{"csrf": {csrf}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resetting: %d", resp.StatusCode)
	}
	if strings.Contains(reset, "The Robot Novels") {
		t.Error("the claim survived its own reset")
	}
	if !strings.Contains(reset, "Foundation #1") || !strings.Contains(reset, "Defaults restored") {
		t.Errorf("after a reset the dialog does not say so:\n%s", reset)
	}
}

// TestSeriesDialogURLsResolveFromTheBookPage is the regression test for
// a dialog whose links were built from its own route.
//
// The dialog is an htmx fragment served from /ui/books/{id}/series and
// /ui/books/{id}/series/reset, one and two segments deeper than the
// /ui/books/{id} page it is swapped into. A browser resolves the URLs
// inside it against that page, so rendering them at the fragment's own
// depth put one ../ too many in every one of them.
func TestSeriesDialogURLsResolveFromTheBookPage(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	page, err := url.Parse(f.ts.URL + "/ui/books/" + bookID)
	if err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{
		"/ui/books/" + bookID + "/series":       true,
		"/ui/books/" + bookID + "/series/reset": true,
	}

	// resolves states the browser's rule rather than matching a string:
	// each URL is resolved against the page the fragment lives on, and
	// has to land on a route this server answers.
	resolves := func(what, body string) map[string]bool {
		t.Helper()
		seen := map[string]bool{}
		for _, m := range seriesDialogURL.FindAllStringSubmatch(body, -1) {
			ref, err := url.Parse(m[1])
			if err != nil {
				t.Fatalf("%s: unparseable URL %q", what, m[1])
			}
			got := page.ResolveReference(ref).Path
			if !served[got] {
				t.Errorf("%s: %q resolves to %s from the book page, "+
					"which is not a route this server serves", what, m[1], got)
			}
			seen[got] = true
		}
		if len(seen) == 0 {
			t.Fatalf("%s: the dialog asks the browser for nothing:\n%s", what, body)
		}
		return seen
	}

	_, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	seen := resolves("the dialog", form)
	if !seen["/ui/books/"+bookID+"/series"] {
		t.Error("the dialog has nowhere to save to")
	}

	// After a claim the reset form is there too, so the fragment carries
	// every URL it ever renders.
	csrf := csrfFrom(t, form)
	_, after := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"The Robot Novels"}, "position": {"2"}})
	resolves("the updated header", after)
	_, editor := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	if !resolves("the reopened editor", editor)["/ui/books/"+bookID+"/series/reset"] {
		t.Error("no reset offered after a claim")
	}

	// Both the validation response and the reset resolve from the book page.
	_, bad := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"Foundation"}, "position": {"soon"}})
	resolves("the refused dialog", bad)

	_, reset := f.postFragment(t, "/ui/books/"+bookID+"/series/reset",
		f.cookie, url.Values{"csrf": {csrf}})
	resolves("the reset dialog", reset)
}

// seriesDialogURL pulls every URL the assign dialog asks a browser for:
// the htmx attributes and the plain form actions behind them.
var seriesDialogURL = regexp.MustCompile(`(?:hx-get|hx-post|action)="([^"]*)"`)

// TestSeriesAssignRefusesBadPosition keeps the reader's typing on screen
// rather than replacing the page with an error.
func TestSeriesAssignRefusesBadPosition(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	_, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	csrf := csrfFrom(t, form)

	resp, body := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"Foundation"}, "position": {"soon"}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("a position that is not a number: %d, want 400", resp.StatusCode)
	}
	if !strings.Contains(body, "Enter a book number") || !strings.Contains(body, `value="soon"`) || !strings.Contains(body, `aria-invalid="true"`) {
		t.Errorf("no complaint in the re-rendered dialog:\n%s", body)
	}
}

func TestSeriesEditorRejectsIncompleteAndDuplicateRows(t *testing.T) {
	f := newBooksFixture(t)
	id := seriesBook(t, f, "one", "Foundation", 1)
	path := "/ui/books/" + id + "/series"
	_, form := f.getFragment(t, path, f.cookie)
	csrf := csrfFrom(t, form)
	resp, body := f.postFragment(t, path, f.cookie, url.Values{
		"csrf": {csrf}, "name": {"A Saga", "a  saga", ""}, "position": {"1", "2", "3"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "already listed") ||
		!strings.Contains(body, "Enter a series name") || !strings.Contains(body, `value="3"`) {
		t.Errorf("missing row errors or draft: %s", body)
	}
	_, page := f.get(t, "/ui/books/"+id, f.cookie)
	if !strings.Contains(page, "Foundation #1") {
		t.Fatal("an invalid list changed the book")
	}
}

// TestSeriesSharedLayerNeedsAdmin: a reader states what they think, an
// administrator states what everybody sees.
func TestSeriesSharedLayerNeedsAdmin(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	_, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	csrf := csrfFrom(t, form)
	// A non-admin is not even offered the choice.
	if strings.Contains(form, `name="scope" value="shared"`) {
		t.Error("a non-admin was offered the shared layer")
	}
	// And is refused when they ask for it anyway.
	resp, body := f.postFragment(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{
			"csrf": {csrf}, "scope": {"shared"},
			"name": {"Everyone's Series"}, "position": {"1"},
		})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("a non-admin writing the shared layer: %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Only an administrator") {
		t.Errorf("no refusal in the dialog:\n%s", body)
	}

	// An admin writes it, and every other reader gets it.
	if err := f.st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	admin := f.login(t, "alice")
	_, form = f.getFragment(t, "/ui/books/"+bookID+"/series", admin)
	if !strings.Contains(form, `name="scope" value="shared"`) {
		t.Fatalf("an admin was not offered the shared layer:\n%s", form)
	}
	csrf = csrfFrom(t, form)
	resp, _ = f.postFragment(t, "/ui/books/"+bookID+"/series", admin,
		url.Values{
			"csrf": {csrf}, "scope": {"shared"},
			"name": {"Everyone's Series"}, "position": {"1"},
		})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("an admin writing the shared layer: %d", resp.StatusCode)
	}
	bob := f.login(t, "bob")
	_, page := f.get(t, "/ui/books/"+bookID, bob)
	if !strings.Contains(page, "Everyone&#39;s Series") &&
		!strings.Contains(page, "Everyone's Series") {
		t.Errorf("the shared claim did not reach another reader:\n%s", page)
	}
}

func TestSeriesRestorePreviewsSharedDefault(t *testing.T) {
	f := newBooksFixture(t)
	id := seriesBook(t, f, "one", "Foundation", 1)
	path := "/ui/books/" + id + "/series"
	if err := f.st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	admin := f.login(t, "alice")
	_, editor := f.getFragment(t, path, admin)
	csrf := csrfFrom(t, editor)
	f.postFragment(t, path, admin, url.Values{"csrf": {csrf}, "name": {"My shelf"}})
	_, header := f.postFragment(t, path, admin, url.Values{
		"csrf": {csrf}, "scope": {"shared"}, "name": {"Shared shelf"}, "position": {"2.5"},
	})
	if !strings.Contains(header, "My shelf") || !strings.Contains(header, "Shared series saved") {
		t.Errorf("sharing should leave a personal choice in effect: %s", header)
	}
	_, editor = f.getFragment(t, path, admin)
	if !strings.Contains(editor, "Shared series: Shared shelf #2.5") || strings.Contains(editor, "From folder:") {
		t.Errorf("reset should preview the shared assignment: %s", editor)
	}
	_, header = f.postFragment(t, path+"/reset", admin, url.Values{"csrf": {csrf}})
	if !strings.Contains(header, "Shared shelf #2.5") {
		t.Errorf("reset did not show the shared assignment: %s", header)
	}
	_, editor = f.getFragment(t, path, admin)
	if !strings.Contains(editor, "Restore shared defaults") || !strings.Contains(editor, "From folder: Foundation #1") ||
		strings.Contains(editor, `value="shared" checked`) {
		t.Errorf("editing a shared choice should still default to personal: %s", editor)
	}
}

func TestSeriesPickerJoinsRenamedShelf(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")
	book := seriesBook(t, f, "two", "Other books", 1)
	path := "/ui/books/" + book + "/series"
	if err := f.st.SetSeriesName(t.Context(), "u1", id, store.SeriesSourcePersonal, "My saga", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	_, form := f.getFragment(t, path, f.cookie)
	_, other := f.getFragment(t, path, f.login(t, "bob"))
	if !strings.Contains(form, "My saga") || strings.Contains(form, "Foundation") ||
		strings.Contains(other, "My saga") || !strings.Contains(other, "Foundation") {
		t.Fatal("the picker should show each reader's own series names")
	}
	_, header := f.postFragment(t, path, f.cookie, url.Values{
		"csrf": {csrfFrom(t, form)}, "name": {"My saga"}, "position": {"2"},
	})
	if !strings.Contains(header, "entities/series/"+id) || !strings.Contains(header, "My saga #2") {
		t.Errorf("choosing a renamed series should join the existing shelf: %s", header)
	}
}

func TestSeriesPositionEditKeepsRenamedShelf(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")
	path := "/ui/books/" + bookID + "/series"
	_, form := f.getFragment(t, path, f.cookie)
	csrf := csrfFrom(t, form)
	f.postFragment(t, "/ui/entities/series/"+id+"/name", f.cookie, url.Values{"csrf": {csrf}, "name": {"Saga"}})
	_, header := f.postFragment(t, path, f.cookie, url.Values{"csrf": {csrf}, "name": {"Saga"}, "position": {"1.5"}})
	if !strings.Contains(header, "entities/series/"+id) || !strings.Contains(header, "Saga #1.5") {
		t.Errorf("changing a number moved the book to another shelf: %s", header)
	}
}

// TestSeriesMutationsNeedCSRF: every web UI write is CSRF-checked, and
// these are writes.
func TestSeriesMutationsNeedCSRF(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	for _, path := range []string{
		"/ui/books/" + bookID + "/series",
		"/ui/books/" + bookID + "/series/reset",
	} {
		resp, _ := f.postFragment(t, path, f.cookie,
			url.Values{"csrf": {"wrong"}, "name": {"Nope"}})
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s without a CSRF token: %d, want 403", path, resp.StatusCode)
		}
	}
}

// TestSeriesSuggestOffersExistingNames keeps a reader joining a series
// rather than founding a near-identical second one.
func TestSeriesSuggestOffersExistingNames(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	seriesBook(t, f, "two", "Discworld", 1)

	_, html := f.get(t,
		"/ui/entities/series/suggest?q=found", f.cookie)
	if !strings.Contains(html, "Foundation") {
		t.Errorf("no suggestion for a matching prefix:\n%s", html)
	}
	if strings.Contains(html, "Discworld") {
		t.Error("a non-matching series was suggested")
	}
	// htmx sends the field's own name rather than q.
	_, html = f.get(t,
		"/ui/entities/series/suggest?name=disc", f.cookie)
	if !strings.Contains(html, "Discworld") {
		t.Errorf("the htmx spelling of the query was ignored:\n%s", html)
	}
	_, html = f.get(t, "/ui/entities/series/suggest?into_name=disc", f.cookie)
	if !strings.Contains(html, "Discworld") {
		t.Error("the merge field returned no suggestions")
	}
	// An empty query suggests nothing rather than everything.
	_, html = f.get(t, "/ui/entities/series/suggest", f.cookie)
	if strings.Contains(html, "Foundation") {
		t.Error("an empty query listed the whole folder")
	}
}

// TestSeriesFragmentsDeclareTheirType pins what the dialog and the
// typeahead say they are.
//
// A page starts with a doctype and is sniffed correctly; a fragment is
// a bare run of elements, and http.DetectContentType knows <div> but
// not <option>. The typeahead's option list was therefore served as
// text/plain, next to this UI's X-Content-Type-Options: nosniff, which
// makes the declared type the last word.
func TestSeriesFragmentsDeclareTheirType(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)

	for _, path := range []string{
		"/ui/entities/series/suggest?q=found",
		// An empty answer is a fragment too, and sniffs to text/plain
		// whatever it would have contained.
		"/ui/entities/series/suggest?q=nothingmatchesthis",
		"/ui/books/" + bookID + "/series",
	} {
		resp, _ := f.getFragment(t, path, f.cookie)
		if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type %q, want text/html; charset=utf-8", path, got)
		}
	}
}

// TestSeriesAssignWorksWithoutScripting is the other half of the
// dialog's promise.
//
// The placeholder on the book page is a plain link to the fragment
// route, so a reader with scripting off lands on it directly. Answering
// that with the bare fragment made an unstyled run of form controls the
// whole document, and posting it did the same again. A request that did
// not come from htmx gets a page: the book page with the dialog open,
// and a redirect back to it once the claim is saved.
func TestSeriesAssignWorksWithoutScripting(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)

	// Following the link gives a whole page, not a fragment.
	resp, page := f.get(t, "/ui/books/"+bookID+"/series", f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("following the link: %d", resp.StatusCode)
	}
	if !strings.Contains(page, "<!doctype html>") {
		t.Errorf("the link answered with a bare fragment:\n%s", page)
	}
	if !strings.Contains(page, `id="series-assign"`) {
		t.Error("the page does not have the dialog open")
	}
	if !strings.Contains(page, `id="series-assign-form"`) || !strings.Contains(page, "Clear a name") {
		t.Error("missing the editor or its no-script removal instructions")
	}

	// Saving redirects back to the book page rather than answering with
	// a fragment, so a reload does not save the same claim twice.
	csrf := csrfFrom(t, page)
	resp = f.postForm(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"The Robot Novels"}, "position": {"2"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("saving without scripting: %d, want 303", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	here, err := url.Parse(f.ts.URL + "/ui/books/" + bookID + "/series")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("unparseable Location %q", loc)
	}
	if got := here.ResolveReference(ref).Path; got != "/ui/books/"+bookID {
		t.Errorf("Location %q lands on %s, want the book page", loc, got)
	}

	// And the claim was really made.
	_, book := f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(book, "The Robot Novels") {
		t.Error("the book page does not show the claim saved without scripting")
	}

	// A refusal keeps the reader on a page, with the complaint on it.
	resp = f.postForm(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"Foundation"}, "position": {"soon"}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("a position that is not a number: %d, want 400", resp.StatusCode)
	}
}

// TestSeriesPagesNeedASession: the shelf and the dialog are catalog
// pages, and every catalog page is behind the session.
func TestSeriesPagesNeedASession(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "one", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")
	for _, path := range []string{
		"/ui/entities/series/" + id,
		"/ui/books/" + bookID + "/series",
		"/ui/entities/series/suggest?q=f",
	} {
		resp, _ := f.get(t, path, nil)
		if resp.StatusCode != http.StatusSeeOther {
			t.Errorf("%s without a session: %d, want a redirect to the login page",
				path, resp.StatusCode)
		}
	}
}

// The rename form (ADR-0020). The store suite owns the layering; these
// are about the page: that a reader can rename a shelf and put it back,
// that renaming for everybody takes an admin, that a collision is
// explained rather than swallowed, and that the write is CSRF-checked.

func TestSeriesRenameAndRevert(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	id := seriesIDFor(t, f, "Foundation")
	shelf := "/ui/entities/series/" + id

	_, page := f.get(t, shelf, f.cookie)
	csrf := csrfFrom(t, page)
	// A shelf nobody has renamed offers no way to put it back.
	if strings.Contains(page, `name="reset"`) {
		t.Error("an unrenamed shelf offered a revert")
	}

	resp, _ := f.postFragment(t, shelf+"/name", f.cookie,
		url.Values{"csrf": {csrf}, "name": {"The Foundation Saga"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("rename: %d, want 303", resp.StatusCode)
	}
	_, page = f.get(t, shelf, f.cookie)
	if !strings.Contains(page, "The Foundation Saga") {
		t.Fatalf("the shelf kept the scanned name:\n%s", page)
	}
	// The scanned name is still on the page, because that is what the
	// revert button promises to restore.
	if !strings.Contains(page, "Back to Foundation") {
		t.Fatalf("no revert to the scanned name:\n%s", page)
	}
	// Nobody else sees it: a rename with no scope is personal.
	bob := f.login(t, "bob")
	_, other := f.get(t, shelf, bob)
	if strings.Contains(other, "The Foundation Saga") {
		t.Errorf("a personal rename leaked to another reader:\n%s", other)
	}

	resp, _ = f.postFragment(t, shelf+"/name", f.cookie,
		url.Values{"csrf": {csrf}, "reset": {"1"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("revert: %d, want 303", resp.StatusCode)
	}
	_, page = f.get(t, shelf, f.cookie)
	if strings.Contains(page, "The Foundation Saga") {
		t.Errorf("the rename survived its own revert:\n%s", page)
	}
}

func TestSeriesRenameRefusesAnOccupiedName(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	seriesBook(t, f, "two", "Discworld", 1)
	shelf := "/ui/entities/series/" + seriesIDFor(t, f, "Foundation")

	_, page := f.get(t, shelf, f.cookie)
	resp, _ := f.postFragment(t, shelf+"/name", f.cookie,
		url.Values{"csrf": {csrfFrom(t, page)}, "name": {"Discworld"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("a colliding rename: %d, want 303", resp.StatusCode)
	}
	// The complaint travels on the redirect, so the reader lands back on
	// the shelf being told why nothing changed.
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "problem=") {
		t.Fatalf("a collision was swallowed: %q", loc)
	}
	_, page = f.get(t, shelf+"?problem=x", f.cookie)
	if strings.Contains(page, "Discworld") {
		t.Errorf("the colliding rename was applied anyway:\n%s", page)
	}
}

func TestSeriesRenameForEverybodyNeedsAdmin(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	shelf := "/ui/entities/series/" + seriesIDFor(t, f, "Foundation")

	_, page := f.get(t, shelf, f.cookie)
	if strings.Contains(page, `name="scope" value="shared"`) {
		t.Error("a non-admin was offered the shared name")
	}
	resp, _ := f.postFragment(t, shelf+"/name", f.cookie,
		url.Values{
			"csrf": {csrfFrom(t, page)}, "scope": {"shared"},
			"name": {"Everyone's Name"},
		})
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "Only+an+administrator") {
		t.Fatalf("a non-admin renamed for everybody: %q", loc)
	}

	if err := f.st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	admin := f.login(t, "alice")
	_, page = f.get(t, shelf, admin)
	if !strings.Contains(page, `name="scope" value="shared"`) {
		t.Fatalf("an admin was not offered the shared name:\n%s", page)
	}
	resp, _ = f.postFragment(t, shelf+"/name", admin,
		url.Values{
			"csrf": {csrfFrom(t, page)}, "scope": {"shared"},
			"name": {"Everyone's Name"},
		})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("an admin renaming for everybody: %d", resp.StatusCode)
	}
	bob := f.login(t, "bob")
	_, other := f.get(t, shelf, bob)
	if !strings.Contains(other, "Everyone&#39;s Name") &&
		!strings.Contains(other, "Everyone's Name") {
		t.Errorf("the shared rename did not reach another reader:\n%s", other)
	}
}

func TestSeriesRenameNeedsCSRF(t *testing.T) {
	f := newBooksFixture(t)
	seriesBook(t, f, "one", "Foundation", 1)
	shelf := "/ui/entities/series/" + seriesIDFor(t, f, "Foundation")
	resp, _ := f.postFragment(t, shelf+"/name", f.cookie,
		url.Values{"csrf": {"wrong"}, "name": {"Nope"}})
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("renaming without a CSRF token: %d, want 403", resp.StatusCode)
	}
}

func TestSeriesShowsStatusForEveryCopyOfAWork(t *testing.T) {
	f := newBooksFixture(t)
	first := seriesBook(t, f, "copy-one", "Copies", 1)
	second := seriesBook(t, f, "copy-two", "Copies", 2)
	series := seriesIDFor(t, f, "Copies")
	shelf := "/ui/entities/series/" + series
	_, initial := f.get(t, shelf, f.cookie)
	for _, id := range []string{first, second} {
		f.postForm(t, "/ui/books/"+id+"/reading-status", f.cookie, url.Values{
			"csrf": {csrfFrom(t, initial)}, "status": {"read"}, "series": {series},
		})
	}
	a, err := f.st.UserBookWork(t.Context(), "u1", first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.st.UserBookWork(t.Context(), "u1", second)
	if err != nil || a.WorkID != b.WorkID {
		t.Fatalf("copies should share a work: %+v, %+v, %v", a, b, err)
	}
	for _, id := range []string{first, second} {
		_, detail := f.get(t, "/ui/books/"+id, f.cookie)
		if !strings.Contains(detail, "<span>Finished</span>") {
			t.Errorf("book %s is not finished on its detail page", id)
		}
	}
	_, html := f.get(t, shelf, f.cookie)
	if got := strings.Count(html, "Mark unread"); got != 2 {
		t.Errorf("shelf has %d finished copies, want 2", got)
	}
	_, library := f.get(t, "/ui/library?folder="+f.folder, f.cookie)
	if got := strings.Count(grid(library), `class="done"`); got != 2 {
		t.Errorf("library shows %d finished copies, want 2", got)
	}
}
