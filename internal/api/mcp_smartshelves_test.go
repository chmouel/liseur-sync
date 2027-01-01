package api

import (
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func saveMCPTestSmartShelf(t *testing.T, f *folderFixture, id, definition string) store.SmartShelf {
	t.Helper()
	shelf, err := f.st.SaveSmartShelf(t.Context(), f.user.ID, store.SmartShelf{
		ID: id, Name: "MCP shelf", Icon: "bookmark", Definition: definition,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return shelf
}

func TestMCPReadsSmartShelvesWithReadingScopes(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	bookID, _ := f.writeBook(t, "one.epub", chapterEPUB(t))
	statusDefinition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"reading_status","operator":"equals","value":"ready_to_read"}]},"sort":{"field":"date_added","direction":"ascending"}}`
	shelf := saveMCPTestSmartShelf(t, f, "unread", statusDefinition)
	deleted := saveMCPTestSmartShelf(t, f, "deleted", statusDefinition)
	if _, err := f.st.DeleteSmartShelf(t.Context(), f.user.ID, deleted.ID, deleted.Revision); err != nil {
		t.Fatal(err)
	}
	catalog := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary)
	reading := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading)
	other := f.assistantToken(t, f.other.ID, oauth.ScopeLibrary)

	listing := f.mustCall(t, catalog, "list_smart_shelves", map[string]any{})["shelves"].([]any)
	if len(listing) != 1 || listing[0].(map[string]any)["id"] != shelf.ID || listing[0].(map[string]any)["definition"] != nil {
		t.Fatalf("smart shelf listing exposed a filter or missed the shelf: %v", listing)
	}
	if _, message := f.call(t, reading, "read_smart_shelf", map[string]any{"shelf_id": deleted.ID}); !strings.Contains(message, "was deleted") {
		t.Fatalf("deleted shelf was still readable: %q", message)
	}
	if _, message := f.call(t, reading, "read_smart_shelf", map[string]any{"shelf_id": "bad\x00id"}); !strings.Contains(message, "invalid smart shelf page") {
		t.Fatalf("invalid shelf ID was not rejected: %q", message)
	}
	args := map[string]any{"shelf_id": shelf.ID, "limit": 10}
	if _, message := f.call(t, catalog, "read_smart_shelf", args); !strings.Contains(message, oauth.ScopeReading) {
		t.Fatalf("catalog-only credential read a reading-state shelf: %q", message)
	}
	if out, message := f.call(t, other, "read_smart_shelf", args); !strings.Contains(message, "not found") || out != nil {
		t.Fatalf("cross-account shelf was visible: out=%v error=%q", out, message)
	}
	result := f.mustCall(t, reading, "read_smart_shelf", args)
	books := result["books"].([]any)
	if result["count"] != float64(1) || len(books) != 1 || books[0].(map[string]any)["book_id"] != bookID ||
		books[0].(map[string]any)["reading_status"] != "ready_to_read" {
		t.Fatalf("reading-scoped shelf result = %v", result)
	}

	publicShelf := saveMCPTestSmartShelf(t, f, "public", `{"version":1,"filter":{"match":"all","conditions":[{"field":"date_added","operator":"not_empty"}]},"sort":{"field":"date_added","direction":"ascending"}}`)
	plain := f.mustCall(t, catalog, "read_smart_shelf", map[string]any{"shelf_id": publicShelf.ID})
	plainBook := plain["books"].([]any)[0].(map[string]any)
	if _, leaked := plainBook["reading_status"]; leaked {
		t.Fatalf("catalog-only result exposed reading state: %v", plainBook)
	}
}

func TestMCPSmartShelfPrivateMetadataNeedsLibraryWrite(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	bookID, _ := f.publishWithAuthor(t, "one", "Public title", "Public author", []byte("One"))
	reader := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	edit := map[string]any{
		"edits": []any{map[string]any{"book_id": bookID, "fields": map[string]any{"title": "Private title", "genres": "History"}}},
	}
	f.applyPreview(t, reader, "edit_books", edit)
	shelf := saveMCPTestSmartShelf(t, f, "genre", `{"version":1,"filter":{"match":"all","conditions":[{"field":"genre","operator":"equals","value":"History"}]},"sort":{"field":"title","direction":"ascending"}}`)
	catalog := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary)
	withWrite := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	args := map[string]any{"shelf_id": shelf.ID}
	if _, message := f.call(t, catalog, "read_smart_shelf", args); !strings.Contains(message, oauth.ScopeLibraryWrite) {
		t.Fatalf("private genre shelf did not require library-write: %q", message)
	}
	result := f.mustCall(t, withWrite, "read_smart_shelf", args)
	books := result["books"].([]any)
	if result["count"] != float64(1) || len(books) != 1 || books[0].(map[string]any)["title"] != "Private title" {
		t.Fatalf("private metadata shelf result = %v", result)
	}
	publicShelf := saveMCPTestSmartShelf(t, f, "public", `{"version":1,"filter":{"match":"all","conditions":[{"field":"date_added","operator":"not_empty"}]},"sort":{"field":"date_added","direction":"ascending"}}`)
	public := f.mustCall(t, catalog, "read_smart_shelf", map[string]any{"shelf_id": publicShelf.ID})
	if got := public["books"].([]any)[0].(map[string]any)["title"]; got != "Public title" {
		t.Fatalf("catalog-only result exposed personal title override: %v", got)
	}
}

func TestMCPSmartShelfRatingNeedsReadingWrite(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	shelf := saveMCPTestSmartShelf(t, f, "favourites", `{"version":1,"filter":{"match":"all","conditions":[{"field":"personal_rating","operator":"greater_than","value":7}]},"sort":{"field":"personal_rating","direction":"descending"}}`)
	reading := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading)
	readingWrite := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading, oauth.ScopeReadingWrite)
	args := map[string]any{"shelf_id": shelf.ID}
	if _, message := f.call(t, reading, "read_smart_shelf", args); !strings.Contains(message, oauth.ScopeReadingWrite) {
		t.Fatalf("rating shelf did not require reading-write: %q", message)
	}
	if result := f.mustCall(t, readingWrite, "read_smart_shelf", args); result["count"] != float64(0) {
		t.Fatalf("empty rating shelf result = %v", result)
	}
}
