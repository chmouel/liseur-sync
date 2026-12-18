package api

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPEditBooks(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	one, _ := f.publishWithAuthor(t, "one", "Alpha", "Ada", []byte("One"))
	two, _ := f.publishWithAuthor(t, "two", "Bravo", "A.", []byte("Two"))
	ctx := t.Context()
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	read := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary)
	other := f.assistantToken(t, f.other.ID)
	for _, filter := range []string{"collection", "genre"} {
		if _, msg := f.call(t, read, "list_library", map[string]any{filter: "private"}); !strings.Contains(msg, "require mcp:library-write") {
			t.Fatal(msg)
		}
	}
	get := map[string]any{"book_id": one}
	fields := map[string]any{"title": "Updated", "author": "Ada Lovelace", "subtitle": "A story", "isbn": "080442957X", "language": "fr", "published_date": "1890", "publisher": "Demo", "description": "Summary", "tags": "Code\nMath", "genres": "History", "collections": "Summer\nFavorites"}
	args := map[string]any{"edits": []any{map[string]any{"book_id": one, "fields": fields}, map[string]any{"book_id": two, "fields": map[string]any{"author": "Ada Lovelace"}}}}
	if _, msg := f.call(t, read, "edit_books", args); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	f.mustCall(t, token, "edit_books", args)
	if _, err := f.st.UserBookWork(ctx, f.user.ID, one); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("preview created work: %v", err)
	}
	receipt := f.applyPreview(t, token, "edit_books", args)
	if receipt["count"] != float64(2) {
		t.Fatal(receipt)
	}
	for _, access := range []string{read, other} {
		if got := f.mustCall(t, access, "get_book", get); got["title"] != "Alpha" || got["collections"] != nil {
			t.Fatal(got)
		}
	}
	filters := map[string]any{"query": "updated", "year": 1890, "language": "fr", "genre": "history", "tag": "math", "collection": "summer"}
	page := f.mustCall(t, token, "list_library", filters)
	if books := page["books"].([]any); len(books) != 1 || books[0].(map[string]any)["isbn"] != "080442957X" {
		t.Fatal(page)
	}
	if got := f.mustCall(t, token, "list_library", map[string]any{"query": "lovelace"}); len(got["books"].([]any)) != 2 {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		token string
		count int
	}{{token, 2}, {read, 0}} {
		got := f.mustCall(t, tc.token, "search_library", map[string]any{"query": "lovelace"})
		if len(got["books"].([]any)) != tc.count {
			t.Fatal(got)
		}
	}
	link, err := f.st.UserBookWork(ctx, f.user.ID, one)
	if err != nil {
		t.Fatal(err)
	}
	md, err := f.st.ReadWorkMetadata(ctx, f.user.ID, link.WorkID)
	if err != nil || len(md.Fields) != len(fields) {
		t.Fatal(md, err)
	}
	undo := map[string]any{"undo_id": receipt["undo_id"]}
	if _, msg := f.call(t, other, "edit_books", undo); !strings.Contains(msg, "unknown") {
		t.Fatal(msg)
	}
	f.applyPreview(t, token, "edit_books", undo)
	if got := f.mustCall(t, token, "get_book", get); got["title"] != "Alpha" || got["collections"] != nil {
		t.Fatal(got)
	}
	preview := f.mustCall(t, token, "edit_books", args)
	if err := f.st.WriteWorkMetadata(ctx, f.user.ID, link.WorkID, store.WorkMetadataWrite{ID: "device-change", WriterID: "phone", Revision: 1, Field: "title", Value: `"Newer"`}); err != nil {
		t.Fatal(err)
	}
	args["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "edit_books", args); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	if _, msg := f.call(t, token, "edit_books", undo); !strings.Contains(msg, "cannot undo") {
		t.Fatal(msg)
	}
	if got := f.mustCall(t, token, "get_book", get); got["title"] != "Newer" {
		t.Fatal(got)
	}
}

func TestMCPUndoExpiry(t *testing.T) {
	var h undoHistory
	now := time.Now()
	id := h.remember(undoBatch{grant: "a", expires: now.Add(time.Minute)})
	for range 40 {
		h.remember(undoBatch{grant: "b", expires: now.Add(time.Hour)})
	}
	if _, err := h.lookup(id, "a", now); err != nil {
		t.Fatal(err)
	}
	if _, err := h.lookup(id, "b", now); err == nil {
		t.Fatal("other grant")
	}
	if _, err := h.lookup(id, "a", now.Add(time.Minute)); err == nil {
		t.Fatal("expired")
	}
}

func TestMCPEditBooksAmbiguity(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	one, sha := f.publishWithAuthor(t, "one", "Alpha", "Ada", []byte("One"))
	two, sha2 := f.publishWithAuthor(t, "two", "Bravo", "Ada", []byte("Two"))
	three, _ := f.publishWithAuthor(t, "three", "Charlie", "Ada", []byte("Three"))
	w := store.Work{ID: "same", UserID: f.user.ID, Title: "Charlie", CreatedAt: time.Now().UTC()}
	if err := f.st.CreateWork(t.Context(), w, nil, []store.Identifier{{Kind: "sha256", Value: sha}, {Kind: "sha256", Value: sha2}, {Kind: "ta", Value: "charlie|ada"}}); err != nil {
		t.Fatal(err)
	}
	change := func(id string) any {
		return map[string]any{"book_id": id, "fields": map[string]string{"title": "Updated"}}
	}
	for want, edits := range map[string][]any{"ambiguous": {change(three)}, "only once": {change(one), change(two)}} {
		if _, msg := f.call(t, token, "edit_books", map[string]any{"edits": edits}); !strings.Contains(msg, want) {
			t.Fatal(want, msg)
		}
	}
}
