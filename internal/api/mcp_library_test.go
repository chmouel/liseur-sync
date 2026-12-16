package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPLibraryPagesAndAudits(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	now := time.Now().UTC()
	var books []store.ObservedBook
	for i, pos := range []float64{1, 3, 3} {
		name := fmt.Sprintf("%d.epub", i)
		books = append(books, store.ObservedBook{
			RelativePath: name, OriginalFilename: name, MediaType: "application/epub+zip", SizeBytes: 1, MTime: now,
			ContentSHA256: fmt.Sprintf("%064x", i/2+1), Title: "Example", PublishedDate: "2022-01-01",
			Languages: []string{"fr"}, Series: []store.ObservedSeries{{Name: "Shelf", Position: &pos}},
			Contributors: []store.ObservedContributor{{Name: "Author", Role: store.ContributorRoleAuthor}},
		})
	}
	if _, err := f.st.ReconcileFolder(t.Context(), f.folder.ID, books, true, now); err != nil {
		t.Fatal(err)
	}
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary)
	withReading := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading)
	args := map[string]any{"year": 2022, "language": "FR", "limit": 1, "status": "ready_to_read", "format": "epub", "missing": "description"}
	if _, msg := f.call(t, token, "list_library", args); !strings.Contains(msg, "mcp:reading") {
		t.Fatal(msg)
	}
	seen := map[string]bool{}
	for {
		out := f.mustCall(t, withReading, "list_library", args)
		page := out["books"].([]any)
		if len(page) != 1 {
			t.Fatal(out)
		}
		id := page[0].(map[string]any)["book_id"].(string)
		if seen[id] {
			t.Fatalf("repeated book %s", id)
		}
		seen[id] = true
		if out["next_cursor"] == nil {
			break
		}
		args["cursor"] = out["next_cursor"]
	}
	if len(seen) != 3 {
		t.Fatal(seen)
	}
	if got := f.mustCall(t, token, "list_library", map[string]any{"year": 202})["books"].([]any); len(got) != 0 {
		t.Fatal(got)
	}
	audit := f.mustCall(t, token, "audit_library", nil)
	for _, issue := range []string{"identical_file", "possible_edition", "repeated_position", "possible_gap"} {
		if !strings.Contains(asJSON(audit), issue) {
			t.Fatalf("missing %s: %v", issue, audit)
		}
	}
	if err := f.st.UnassignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.mustCall(t, token, "audit_library", nil)["total"]; got != float64(0) {
		t.Fatal(got)
	}
	if got := f.mustCall(t, token, "list_library", nil)["books"].([]any); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestMCPLibrarySparseFilter(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	id, sha := f.writeBook(t, "first.epub", chapterEPUB(t))
	_, resolved := f.resolveBook(t, id, f.token)
	resp, body := f.postRaw(t, "/v1/ops", f.token, `{"ops":[{"op_id":"mark","kind":"status","reading_status":"paused","progression":0,"work_id":"`+resolved.WorkID+`","edition_sha":"`+sha+`","client_ts":"2024-01-01T12:00:00Z"}]}`)
	if resp.StatusCode != 200 {
		t.Fatal(string(body))
	}
	now := time.Now().UTC().Add(time.Second)
	var books []store.ObservedBook
	for i := range 100 {
		name := fmt.Sprintf("%d.epub", i)
		books = append(books, store.ObservedBook{RelativePath: name, Title: name, SizeBytes: 1, MTime: now, ContentSHA256: fmt.Sprintf("%064x", i+1), Series: []store.ObservedSeries{{Name: "Unknown"}}})
	}
	if _, err := f.st.ReconcileFolder(t.Context(), f.folder.ID, books, false, now); err != nil {
		t.Fatal(err)
	}
	mine := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading)
	other := f.assistantToken(t, f.other.ID, oauth.ScopeLibrary, oauth.ScopeReading)
	args := map[string]any{"status": "paused"}
	page := f.mustCall(t, mine, "list_library", args)
	if len(page["books"].([]any)) != 0 || page["next_cursor"] == nil {
		t.Fatal(page)
	}
	args["cursor"] = page["next_cursor"]
	if got := f.mustCall(t, mine, "list_library", args); !strings.Contains(asJSON(got), id) {
		t.Fatal(got)
	}
	if got := f.mustCall(t, other, "list_library", args); len(got["books"].([]any)) != 0 {
		t.Fatal(got)
	}
	first := f.mustCall(t, mine, "audit_library", map[string]any{"limit": 1})
	second := f.mustCall(t, mine, "audit_library", map[string]any{"limit": 1, "cursor": first["next_cursor"]})
	if !strings.Contains(asJSON(first), "unassigned_position") || asJSON(first["findings"]) == asJSON(second["findings"]) {
		t.Fatal(first, second)
	}
}

func TestMCPBookISBN(t *testing.T) {
	if got := bookISBN([]store.BookIdentifier{{Value: "urn:isbn:"}, {Value: "URN:ISBN:080442957X"}}); got != "080442957X" {
		t.Fatal(got)
	}
}
