//go:build linux

package webui_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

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
