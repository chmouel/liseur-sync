//go:build linux

package webui_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestBookPageNamesTheSeriesWithoutOpeningTheEditor(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "first", "Foundation", 1)

	_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	head, _, ok := strings.Cut(page, "<h1>")
	if !ok || !strings.Contains(head, "Foundation #1") || !strings.Contains(head, "Edit series") {
		t.Fatal("expected series, number and edit action above the title")
	}
	if strings.Count(page, "Foundation #1") != 1 || strings.Contains(page, "Library organization") {
		t.Fatal("duplicate series display on book page")
	}
}

func TestBookPageSeriesPreviewIsPersonal(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "first", "Foundation", 1)
	book := "/ui/books/" + bookID
	_, form := f.getFragment(t, book+"/series", f.cookie)
	resp, _ := f.postFragment(t, book+"/series", f.cookie, url.Values{
		"csrf": {csrfFrom(t, form)}, "name": {"Second Foundation"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("claiming a series: %d", resp.StatusCode)
	}
	_, page := f.get(t, book, f.cookie)
	_, editor := f.getFragment(t, book+"/series", f.cookie)
	if !strings.Contains(page, "Second Foundation") || !strings.Contains(editor, "From folder: Foundation #1") {
		t.Error("expected the personal series and a preview of the folder default")
	}
	bob := f.login(t, "bob")
	_, theirs := f.get(t, book, bob)
	_, theirEditor := f.getFragment(t, book+"/series", bob)
	if !strings.Contains(theirs, "Foundation #1") || strings.Contains(theirs+theirEditor, "Second Foundation") ||
		strings.Contains(theirEditor, "Restore defaults") {
		t.Error("another reader should only see the folder series")
	}
}

func TestBookPageOffersToAddAStandaloneBook(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "loner", []byte(strings.Repeat("web-epub", 50)))
	_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(page, "Add to series") {
		t.Error("a standalone book should offer to add a series")
	}
}

// TestSeriesDialogFieldsAreNamed covers the pair of text boxes the
// editor is made of. The placeholders disappear as soon as either has
// anything in it, and "#" does not say what number it wants, so the
// columns are headed and the fields carry a name of their own.
func TestSeriesDialogFieldsAreNamed(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "first", "Foundation", 1)

	resp, form := f.getFragment(t, "/ui/books/"+bookID+"/series", f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dialog: %d", resp.StatusCode)
	}
	for _, want := range []string{
		`aria-label="Series name"`,
		`aria-label="Number in the series"`,
		"Book no.",
	} {
		if !strings.Contains(form, want) {
			t.Errorf("the dialog is missing %q:\n%s", want, form)
		}
	}
}

func TestSeriesResetWorksWithoutScripting(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "first", "Foundation", 1)

	resp, page := f.get(t, "/ui/books/"+bookID+"/series", f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("following the link: %d", resp.StatusCode)
	}
	csrf := csrfFrom(t, page)
	if resp := f.postForm(t, "/ui/books/"+bookID+"/series", f.cookie,
		url.Values{
			"csrf": {csrf},
			"name": {"Second Foundation"}, "position": {""},
		}); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("claiming without scripting: %d", resp.StatusCode)
	}

	_, withClaim := f.get(t, "/ui/books/"+bookID+"/series", f.cookie)
	if !strings.Contains(withClaim, `id="series-reset-form"`) {
		t.Errorf("missing reset form:\n%s", withClaim)
	}

	if resp := f.postForm(t, "/ui/books/"+bookID+"/series/reset", f.cookie,
		url.Values{"csrf": {csrfFrom(t, withClaim)}},
	); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("undoing without scripting: %d", resp.StatusCode)
	}

	_, back := f.get(t, "/ui/books/"+bookID, f.cookie)
	if strings.Contains(back, "Second Foundation") || !strings.Contains(back, "Foundation #1") {
		t.Error("restoring defaults did not bring back the folder series")
	}
}

type bookRelationsUnreadable struct{ store.Store }

func (bookRelationsUnreadable) CatalogBookRelationsForBooks(
	context.Context, string, []string,
) (store.CatalogBookRelations, error) {
	return store.CatalogBookRelations{}, errors.New("could not load relations")
}

func TestBookPageDoesNotClaimNoSeriesWhenItCouldNotLook(t *testing.T) {
	f := newBooksFixture(t)
	bookID := seriesBook(t, f, "first", "Foundation", 1)

	f.ui.St = bookRelationsUnreadable{f.ui.St}

	resp, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("book page: %d", resp.StatusCode)
	}
	if strings.Contains(page, "Add to series") || !strings.Contains(page, "Edit series") {
		t.Error("a failed series read should still offer editing without reporting an empty shelf")
	}
}

func TestBookDiscoveryFollowsPersonalSeriesEdits(t *testing.T) {
	f := newBooksFixture(t)
	id := seriesBook(t, f, "first", "Foundation", 1)
	secondFolderSeries(t, f, "second", "Foundation")
	seriesBook(t, f, "later", "Robots", 3)
	seriesBook(t, f, "earlier", "Robots", 1)
	path := "/ui/books/" + id
	_, page := f.get(t, path, f.cookie)
	if !strings.Contains(page, "Title of second") || strings.Contains(page, "More by the author") {
		t.Fatal("expected just the series shelf across granted folders")
	}

	csrf := csrfFrom(t, page)
	_, edited := f.postFragment(t, path+"/series", f.cookie, url.Values{
		"csrf": {csrf}, "name": {"Robots"}, "position": {"2"},
	})
	_, related, ok := strings.Cut(edited, `id="book-related" hx-swap-oob="true"`)
	if !ok || strings.Contains(related, "Title of second") || strings.Contains(related, "Title of first") ||
		!strings.Contains(related, "Title of earlier") || strings.Index(related, "Title of earlier") >= strings.Index(related, "Title of later") {
		t.Fatalf("edited shelf should show the other volumes in series order: %s", edited)
	}
	_, bob := f.get(t, path, f.readerCookie(t))
	if strings.Contains(bob, "Robots") || strings.Contains(bob, "Title of second") || strings.Contains(bob, "book-discovery") {
		t.Fatal("another reader saw a personal assignment or a book in an ungranted folder")
	}
	_, reset := f.postFragment(t, path+"/series/reset", f.cookie, url.Values{"csrf": {csrf}})
	if !strings.Contains(reset, "Title of second") || strings.Contains(reset, "Title of earlier") {
		t.Fatal("reset did not restore the folder series shelf")
	}
}

func TestBookDiscoveryUsesPersonalMetadata(t *testing.T) {
	f, b := overrideFixture(t)
	id := f.observe(t, store.ObservedBook{
		RelativePath: "other.epub", SizeBytes: 10, ContentSHA256: "other", Title: "Other",
		Series:       []store.ObservedSeries{{Name: "Macondo"}},
		Contributors: []store.ObservedContributor{{Name: overrideCatalogAuthor, Role: store.ContributorRoleAuthor}},
	})
	b.write(t, f, "u1", "writer", 1, "title", `"My title"`)
	b.write(t, f, "u1", "writer", 1, "author", `"My credit"`)
	_, page := f.get(t, "/ui/books/"+id, f.cookie)
	_, shelves, _ := strings.Cut(page, `id="book-related"`)
	for _, want := range []string{"In this series", "More by the author", "../entities/series/" + b.series,
		"../entities/contributors/" + b.contributor} {
		if !strings.Contains(shelves, want) {
			t.Errorf("missing %q in %s", want, shelves)
		}
	}
	if strings.Count(shelves, "My title") != 2 || strings.Count(shelves, "My credit") != 2 {
		t.Fatal("both shelves should show personal titles and author credits")
	}
	_, edited := f.get(t, "/ui/books/"+b.id, f.cookie)
	if strings.Contains(edited, "More by the author") {
		t.Fatal("a typed author has no linked contributor")
	}
	_, bob := f.get(t, "/ui/books/"+id, f.readerCookie(t))
	if strings.Contains(bob, "My title") || strings.Contains(bob, "My credit") {
		t.Fatal("another reader saw a private edit")
	}
}

func TestBookDiscoveryLimitsAndExclusions(t *testing.T) {
	f := newBooksFixture(t)
	now := time.Now().UTC()
	current := observeSeriesBook(t, f, "now.epub", "Current book", "Stories", 1, now)
	for i := 15; i >= 2; i-- {
		name := "volume-" + strconv.Itoa(i)
		observeSeriesBook(t, f, name+".epub", name, "Stories", float64(i), now)
	}
	_, page := f.get(t, "/ui/books/"+current, f.cookie)
	_, shelves, _ := strings.Cut(page, `id="book-related"`)
	series, author, ok := strings.Cut(shelves, "More by the author")
	if !ok || strings.Count(series, "/cover?size=thumbnail") != 12 || strings.Count(author, "/cover?size=thumbnail") != 12 ||
		strings.Contains(shelves, current) || !strings.Contains(series, "volume-13") || strings.Contains(series, "volume-14") {
		t.Fatalf("expected 12 other books per shelf in catalog order: %s", shelves)
	}
}

func TestBookDiscoveryOmitsMissingFilesAndNonAuthors(t *testing.T) {
	f := newBooksFixture(t)
	now := time.Now().UTC()
	observeSeriesBook(t, f, "gone.epub", "Gone", "Stories", 2, now)
	_, err := f.st.ReconcileFolder(t.Context(), f.folder, []store.ObservedBook{{
		RelativePath: "only.epub", SizeBytes: 10, ContentSHA256: "only", Title: "Only",
		Series:       []store.ObservedSeries{{Name: "Stories"}},
		Contributors: []store.ObservedContributor{{Name: "Series Author", Role: store.ContributorRoleAuthor}},
	}, {
		RelativePath: "edited.epub", SizeBytes: 10, ContentSHA256: "edited", Title: "Edited",
		Contributors: []store.ObservedContributor{{Name: "Series Author", Role: "editor"}},
	}}, true, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"only.epub", "edited.epub"} {
		_, page := f.get(t, "/ui/books/"+f.bookAt(t, path), f.cookie)
		if strings.Contains(page, "book-discovery") || strings.Contains(page, "book-synopsis") {
			t.Errorf("%s unexpectedly offers discovery or a synopsis", path)
		}
	}
}

func TestBookDiscoveryUsesFirstLinkedAuthor(t *testing.T) {
	f := newBooksFixture(t)
	author := store.ObservedContributor{Name: "First", Role: store.ContributorRoleAuthor, Position: 1}
	coauthor := store.ObservedContributor{Name: "Second", Role: store.ContributorRoleAuthor, Position: 2}
	observe := func(title string, credits ...store.ObservedContributor) string {
		t.Helper()
		return f.observe(t, store.ObservedBook{
			RelativePath: title + ".epub", Title: title, ContentSHA256: title, SizeBytes: 10,
			Contributors: credits,
		})
	}
	id := observe("Together", author, coauthor)
	observe("Both roles", author, store.ObservedContributor{Name: author.Name, Role: "editor"})
	observe("Other author", coauthor)
	_, page := f.get(t, "/ui/books/"+id, f.cookie)
	_, related, _ := strings.Cut(page, `id="book-related"`)
	if !strings.Contains(related, "More by the author") || strings.Contains(related, "In this series") ||
		strings.Count(related, "Both roles") != 1 || strings.Contains(related, "Other author") {
		t.Fatalf("expected just the first author's other book: %s", related)
	}
}

func TestBookPageAddToMenuAndInlineCollections(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "collected", []byte(strings.Repeat("web-epub", 50)))
	bookPath := "/ui/books/" + bookID
	collPath := bookPath + "/collections"

	versionFrom := func(html string) string {
		t.Helper()
		_, rest, ok := strings.Cut(html, `name="version" value="`)
		if !ok {
			t.Fatalf("version input not found in:\n%s", html)
		}
		v, _, _ := strings.Cut(rest, `"`)
		return v
	}

	// Book page shows the expandable "Add to" menu with both Collection and Series.
	_, page := f.get(t, bookPath, f.cookie)
	for _, want := range []string{
		`class="bookmenu book-add-menu"`,
		"Add to",
		`hx-target="#collection-assign"`,
		`hx-target="#series-assign"`,
		`id="collection-assign"`,
		`id="book-collections"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("book page missing %q", want)
		}
	}

	// htmx GET returns the inline collection editor fragment, not a full page.
	resp, form := f.getFragment(t, collPath, f.cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET inline collections form: %d", resp.StatusCode)
	}
	if strings.Contains(form, "<!doctype") || !strings.Contains(form, `id="collection-assign-form"`) {
		t.Fatalf("expected inline collection form fragment, got:\n%s", form)
	}

	// htmx POST creates a new collection and swaps #book-collections OOB.
	csrf := csrfFrom(t, form)
	ver := versionFrom(form)
	resp, saved := f.postFragment(t, collPath, f.cookie, url.Values{
		"csrf":    {csrf},
		"version": {ver},
		"new":     {"Favorites"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST inline collections: %d\n%s", resp.StatusCode, saved)
	}
	for _, want := range []string{
		`id="book-collections"`,
		`hx-swap-oob="true"`,
		"Favorites",
		"Collections saved",
	} {
		if !strings.Contains(saved, want) {
			t.Errorf("save response missing %q:\n%s", want, saved)
		}
	}
	if strings.Contains(saved, `id="collection-assign-form"`) {
		t.Error("expected inline form to close on successful save")
	}

	// Reopening shows Favorites checked.
	_, form2 := f.getFragment(t, collPath, f.cookie)
	if !strings.Contains(form2, `value="Favorites" checked`) {
		t.Fatalf("expected Favorites checked on reopen:\n%s", form2)
	}

	// Duplicate new collection name returns 400 with inline error.
	ver2 := versionFrom(form2)
	resp, dupBody := f.postFragment(t, collPath, f.cookie, url.Values{
		"csrf":    {csrfFrom(t, form2)},
		"version": {ver2},
		"target":  {"Favorites"},
		"new":     {"favorites"},
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("duplicate collection status = %d, want 400", resp.StatusCode)
	}
	if !strings.Contains(dupBody, "already exists") || !strings.Contains(dupBody, `id="collection-assign-form"`) {
		t.Fatalf("expected inline duplicate error:\n%s", dupBody)
	}

	// Stale version returns 409 with inline conflict message and fresh version.
	resp, conflictBody := f.postFragment(t, collPath, f.cookie, url.Values{
		"csrf":    {csrfFrom(t, form2)},
		"version": {"stale-version"},
		"target":  {"Favorites"},
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("stale version status = %d, want 409", resp.StatusCode)
	}
	if !strings.Contains(conflictBody, "Collections changed elsewhere") || versionFrom(conflictBody) != ver2 {
		t.Fatalf("expected refreshed version on conflict:\n%s", conflictBody)
	}

	// Uncheck Favorites and create Weekend Reads via htmx.
	resp, swapped := f.postFragment(t, collPath, f.cookie, url.Values{
		"csrf":    {csrfFrom(t, form2)},
		"version": {ver2},
		"new":     {"Weekend Reads"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("updating collections: %d", resp.StatusCode)
	}
	if strings.Contains(swapped, "Favorites") || !strings.Contains(swapped, "Weekend Reads") {
		t.Fatalf("expected Favorites removed and Weekend Reads added:\n%s", swapped)
	}

	// Direct non-htmx GET renders the full book page with the collection form open,
	// and non-htmx POST redirects back to the book page.
	resp, fullPage := f.get(t, collPath, f.cookie)
	if resp.StatusCode != http.StatusOK || !strings.Contains(fullPage, "<!doctype") ||
		!strings.Contains(fullPage, `id="collection-assign-form"`) {
		t.Fatalf("direct GET failed: status=%d", resp.StatusCode)
	}
	resp = f.postForm(t, collPath, f.cookie, url.Values{
		"csrf":    {csrfFrom(t, fullPage)},
		"version": {versionFrom(fullPage)},
		"target":  {"Favorites", "Weekend Reads"},
	})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("non-htmx POST status = %d, want 303", resp.StatusCode)
	}
	_, finalPage := f.get(t, bookPath, f.cookie)
	if !strings.Contains(finalPage, "Favorites") || !strings.Contains(finalPage, "Weekend Reads") {
		t.Error("expected both collections on book page after non-htmx save")
	}
}
