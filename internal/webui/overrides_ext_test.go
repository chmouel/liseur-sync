//go:build unix

package webui_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// A private edit written through the MCP or the native API lands in
// work_metadata_overrides and leaves the catalog row alone. The MCP laid it
// over the row; the web pages drew the row. A reader who corrected an author
// saw the correction in their assistant and the old name on their own shelf.
// These tests pin every page that draws a book to the same answer.

const (
	overrideCatalogAuthor = "Inconnu(e)"
	overrideAuthor        = "Gabriel García Márquez"
)

type overrideBook struct {
	id, work, series, contributor string
}

// overrideFixture catalogues one book whose catalog author is unknown, the
// way a scan of an EPUB with no creator reports it, and files it in a
// series. The book is linked to a work as a first sync or an MCP edit does.
func overrideFixture(t *testing.T) (*booksFixture, overrideBook) {
	t.Helper()
	f := newBooksFixture(t)
	pos := 1.0
	id := f.observe(t, store.ObservedBook{
		RelativePath: "cent-ans.epub", SizeBytes: 4096, MTime: time.Now().UTC(),
		ContentSHA256:    strings.Repeat("c", 64),
		OriginalFilename: "cent-ans.epub", MediaType: "application/epub+zip",
		Title:       "Cent ans de solitude",
		Description: "Le roman de Macondo.",
		Series:      []store.ObservedSeries{{Name: "Macondo", Position: &pos}},
		Contributors: []store.ObservedContributor{
			{Name: overrideCatalogAuthor, Role: store.ContributorRoleAuthor, Position: 1},
		},
	})
	now := time.Now().UTC()
	if _, err := f.st.ResolveCatalogBookWork(t.Context(), "u1", id,
		store.Work{ID: "w-cent-ans", UserID: "u1", Title: "Device title", Author: overrideCatalogAuthor, CreatedAt: now},
		nil, nil, true, now); err != nil {
		t.Fatal(err)
	}
	rel, err := f.st.CatalogBookRelationsForBooks(t.Context(), "u1", []string{id})
	if err != nil || len(rel.Series[id]) != 1 || len(rel.Contributors[id]) != 1 {
		t.Fatalf("relations %+v: %v", rel, err)
	}
	return f, overrideBook{
		id: id, work: "w-cent-ans",
		series:      rel.Series[id][0].SeriesID,
		contributor: rel.Contributors[id][0].ContributorID,
	}
}

// override writes one field the way every client does.
func (b overrideBook) write(t *testing.T, f *booksFixture, user, writer string, revision int64, field, jsonValue string) {
	t.Helper()
	if err := f.st.WriteWorkMetadata(t.Context(), user, b.work, store.WorkMetadataWrite{
		ID: writer + "-" + field + "-" + string(rune('0'+revision)), WriterID: writer,
		Revision: revision, Field: field, Value: jsonValue,
	}); err != nil {
		t.Fatalf("write %s: %v", field, err)
	}
}

func overridePages(f *booksFixture, b overrideBook) map[string]string {
	return map[string]string{
		"library": "/ui/library?folder=" + f.folder,
		"search":  "/ui/folders/" + f.folder + "/search?q=" + url.QueryEscape("solitude"),
		"book":    "/ui/books/" + b.id,
		"series":  "/ui/entities/series/" + b.series,
		"author":  "/ui/entities/contributors/" + b.contributor,
		"csv":     "/ui/export/goodreads.csv",
	}
}

// sharedEntityPages name the catalog's contributor in a facet or a heading.
// Contributors are library-wide (ADR-0019): a private edit never renames one,
// so the catalog name legitimately stays there while the book row changes.
var sharedEntityPages = map[string]bool{"search": true, "author": true}

func TestPersonalAuthorShowsOnEveryPage(t *testing.T) {
	f, b := overrideFixture(t)
	for name, path := range overridePages(f, b) {
		if _, page := f.get(t, path, f.cookie); !strings.Contains(page, overrideCatalogAuthor) {
			t.Fatalf("%s: setup should show the catalog author before an edit", name)
		}
	}

	b.write(t, f, "u1", "mcp-writer", 1, "author", `"`+overrideAuthor+`"`)
	b.write(t, f, "u1", "mcp-writer", 1, "title", `"Cent ans de solitude (édition corrigée)"`)

	for name, path := range overridePages(f, b) {
		resp, page := f.get(t, path, f.cookie)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: status %d", name, resp.StatusCode)
		}
		if !strings.Contains(page, overrideAuthor) {
			t.Errorf("%s does not show the reader's author", name)
		}
		if strings.Contains(page, overrideCatalogAuthor) && !sharedEntityPages[name] {
			t.Errorf("%s still shows the catalog author", name)
		}
		if !strings.Contains(page, "édition corrigée") {
			t.Errorf("%s does not show the reader's title", name)
		}
	}
}

func TestPersonalEditsAreTheReadersOwn(t *testing.T) {
	f, b := overrideFixture(t)
	b.write(t, f, "u1", "mcp-writer", 1, "author", `"`+overrideAuthor+`"`)

	bob := f.login(t, "bob")
	for name, path := range overridePages(f, b) {
		_, page := f.get(t, path, bob)
		if strings.Contains(page, overrideAuthor) {
			t.Errorf("%s leaked alice's private author to bob", name)
		}
	}
	if _, page := f.get(t, "/ui/library?folder="+f.folder, bob); !strings.Contains(page, overrideCatalogAuthor) {
		t.Error("bob should still see the catalog author")
	}
}

func TestResettingAnEditRestoresTheCatalog(t *testing.T) {
	f, b := overrideFixture(t)
	b.write(t, f, "u1", "w", 1, "author", `"`+overrideAuthor+`"`)
	b.write(t, f, "u1", "w", 2, "author", `null`)

	for name, path := range overridePages(f, b) {
		_, page := f.get(t, path, f.cookie)
		if strings.Contains(page, overrideAuthor) {
			t.Errorf("%s still shows an author the reader reset", name)
		}
		if !strings.Contains(page, overrideCatalogAuthor) {
			t.Errorf("%s lost the catalog author after a reset", name)
		}
	}
}

func TestPersonalEditsKeepBookFilesAndReadingIntact(t *testing.T) {
	f, b := overrideFixture(t)
	before, err := f.st.CatalogBookByID(t.Context(), "u1", b.id)
	if err != nil {
		t.Fatal(err)
	}
	b.write(t, f, "u1", "w", 1, "author", `"`+overrideAuthor+`"`)
	b.write(t, f, "u1", "w", 1, "description", `"Une saga."`)
	// A rescan of the same folder must not undo, or be undone by, an edit.
	f.reconcile(t)

	after, err := f.st.CatalogBookByID(t.Context(), "u1", b.id)
	if err != nil {
		t.Fatal(err)
	}
	if after.Title != before.Title || after.Description != before.Description ||
		after.ContentSHA256 != before.ContentSHA256 {
		t.Fatalf("an override changed the catalog row: %+v -> %+v", before, after)
	}
	if _, page := f.get(t, "/ui/books/"+b.id, f.cookie); !strings.Contains(page, "Une saga.") ||
		strings.Contains(page, "Le roman de Macondo.") {
		t.Error("the book page should draw the reader's description")
	}
	if _, err := f.st.UserBookWork(t.Context(), "u1", b.id); err != nil {
		t.Fatalf("the link to the reader's work was lost: %v", err)
	}
}

func TestPersonalEditsOnReadingShelves(t *testing.T) {
	f, b := overrideFixture(t)
	progressOn(t, f, b.work, "reading", 0.4, time.Now().UTC())
	b.write(t, f, "u1", "reader", 1, "author", `"`+overrideAuthor+`"`)
	b.write(t, f, "u1", "reader", 1, "title", `"Cien años de soledad"`)
	check := func(path string, body string) {
		t.Helper()
		if !strings.Contains(body, "Cien años de soledad") || !strings.Contains(body, overrideAuthor) ||
			strings.Contains(body, "Cent ans de solitude") || strings.Contains(body, overrideCatalogAuthor) {
			t.Errorf("%s: wrong title or author", path)
		}
	}
	_, page := f.get(t, "/ui/library", f.cookie)
	_, hero, _ := strings.Cut(page, `class="resume"`)
	hero, _, _ = strings.Cut(hero, "</section>")
	check("continue reading", hero)
	for _, query := range []string{"filter=reading", "sort=read", "filter=finished"} {
		if query == "filter=finished" {
			statusOn(t, f, b.work, "finished", store.ReadingStatusFinished, 0.4, time.Now().UTC())
		}
		_, page = f.get(t, "/ui/library?"+query, f.cookie)
		check(query, grid(page))
		for _, format := range []string{"library", "goodreads"} {
			path := "/ui/export/" + format + ".csv?" + query
			_, body := f.get(t, path, f.cookie)
			check(path, body)
		}
	}
}

func TestEmptyAuthorSurvivesWorkFallback(t *testing.T) {
	f, b := overrideFixture(t)
	b.write(t, f, "u1", "reader", 1, "author", `""`)
	b.write(t, f, "u1", "reader", 1, "title", `""`)
	for _, path := range []string{"/ui/library", "/ui/library?sort=read", "/ui/books/" + b.id, "/ui/export/library.csv", "/ui/export/goodreads.csv"} {
		_, body := f.get(t, path, f.cookie)
		if !strings.Contains(body, "Cent ans de solitude") || strings.Contains(body, overrideCatalogAuthor) {
			t.Errorf("%s: expected catalog title and no author", path)
		}
	}
	observeSeriesBook(t, f, "two.epub", "Another volume", "Macondo", 2, time.Now().UTC())
	_, body := f.get(t, "/ui/library", f.cookie)
	if !strings.Contains(body, "Series Author") || strings.Contains(body, overrideCatalogAuthor) {
		t.Error("series restored the cleared author")
	}
}

func TestSearchUsesPersonalWords(t *testing.T) {
	f, b := overrideFixture(t)
	b.write(t, f, "u1", "writer", 1, "author", `"`+overrideAuthor+`"`)
	b.write(t, f, "u1", "writer", 1, "title", `"Cien años de soledad"`)
	for query, want := range map[string]bool{"garcia": true, "cien": true, "marq macondo": true, "inconnu": false, "solitude": false} {
		resp, page := f.get(t, "/ui/folders/"+f.folder+"/search?q="+url.QueryEscape(query), f.cookie)
		if resp.StatusCode != http.StatusOK || strings.Contains(page, b.id) != want {
			t.Errorf("search %q: status %d, want match %v", query, resp.StatusCode, want)
		}
	}
}

type unavailableMetadata struct{ store.Store }

func (unavailableMetadata) CatalogMetadataForBooks(context.Context, string, []string) (map[string]map[string]string, error) {
	return nil, errors.New("metadata unavailable")
}

func TestExportRequiresPersonalMetadata(t *testing.T) {
	f, b := overrideFixture(t)
	progressOn(t, f, b.work, "reading", 0.4, time.Now().UTC())
	f.ui.St = unavailableMetadata{f.st}
	if resp, page := f.get(t, "/ui/library", f.cookie); resp.StatusCode != http.StatusOK || !strings.Contains(grid(page), b.id) {
		t.Fatal("library lost catalog fallback")
	}
	for _, path := range []string{"/ui/export/library.csv", "/ui/export/goodreads.csv?filter=reading"} {
		resp, _ := f.get(t, path, f.cookie)
		if resp.StatusCode != http.StatusInternalServerError || resp.Header.Get("Content-Disposition") != "" {
			t.Errorf("%s: expected error before download, got %d", path, resp.StatusCode)
		}
	}
}
