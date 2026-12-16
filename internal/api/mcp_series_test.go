package api

import (
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (f *folderFixture) applyPreview(t *testing.T, token, tool string, args map[string]any) map[string]any {
	t.Helper()
	preview := f.mustCall(t, token, tool, args)
	if preview["applied"] != false || preview["confirm"] == nil {
		t.Fatalf("missing preview: %v", preview)
	}
	args["confirm"] = preview["confirm"]
	defer delete(args, "confirm")
	out := f.mustCall(t, token, tool, args)
	if out["applied"] != true {
		t.Fatal(out)
	}
	return out
}

func TestMCPSeriesPermissionsAndPreview(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	id, _ := f.writeBook(t, "one.epub", chapterEPUB(t))
	get := map[string]any{"book_id": id}
	set := map[string]any{"action": "set", "book_id": id, "series": []any{map[string]any{"name": "Private", "position": 1}}}
	for _, sc := range []string{oauth.ScopeLibrary, oauth.ScopeLibraryWrite} {
		token := f.assistantToken(t, f.user.ID, sc)
		if _, msg := f.call(t, token, "edit_series", set); !strings.Contains(msg, "unknown tool") {
			t.Fatal(msg)
		}
	}
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	other := f.assistantToken(t, f.other.ID)
	_, raw := f.rpc(t, token, "tools/list", nil)
	if !strings.Contains(string(raw), `"readOnlyHint":false`) || strings.Contains(string(raw), "edit_shared_series") {
		t.Fatalf("incorrect tool permissions: %s", raw)
	}
	preview := f.mustCall(t, token, "edit_series", set)
	if got := f.mustCall(t, token, "get_book", get); len(got["series"].([]any)) != 0 {
		t.Fatal(got)
	}
	f.applyPreview(t, token, "edit_series", set)
	set["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "edit_series", set); !strings.Contains(msg, "preview again") {
		t.Fatalf("accepted stale preview: %s", msg)
	}
	delete(set, "confirm")
	if got := f.mustCall(t, other, "get_book", get); len(got["series"].([]any)) != 0 {
		t.Fatal(got)
	}
	series := f.mustCall(t, token, "get_book", get)["series"].([]any)[0].(map[string]any)["series_id"]
	f.applyPreview(t, token, "edit_series", map[string]any{"action": "rename", "name": "Renamed", "series_id": series})
	f.applyPreview(t, token, "edit_series", map[string]any{"action": "reorder", "series_id": series, "order": []any{map[string]any{"book_id": id, "position": 2}}})
	got := f.mustCall(t, token, "get_book", get)["series"].([]any)[0].(map[string]any)
	if got["position"] != float64(2) || got["name"] != "Renamed" {
		t.Fatal(got)
	}
	f.applyPreview(t, token, "edit_series", map[string]any{"action": "reset", "book_id": id})
	if _, msg := f.call(t, other, "edit_shared_series", set); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	if err := f.st.SetUserAdmin(t.Context(), f.user.ID, true); err != nil {
		t.Fatal(err)
	}
	admin := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeSharedWrite)
	f.applyPreview(t, admin, "edit_shared_series", set)
	if got := f.mustCall(t, other, "get_book", get); len(got["series"].([]any)) != 1 {
		t.Fatal(got)
	}
	if err := f.st.SetUserAdmin(t.Context(), f.other.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := f.st.SetUserAdmin(t.Context(), f.user.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, msg := f.call(t, admin, "edit_shared_series", set); !strings.Contains(msg, "administrator") {
		t.Fatal(msg)
	}
	if err := f.st.UnassignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, msg := f.call(t, token, "edit_series", set); !strings.Contains(msg, "not found") {
		t.Fatal(msg)
	}
}

func TestMCPSharedSeriesOperations(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	ctx := t.Context()
	if err := f.st.SetUserAdmin(ctx, f.user.ID, true); err != nil {
		t.Fatal(err)
	}
	token := f.assistantToken(t, f.user.ID)
	two := store.Folder{ID: store.NewID(), Name: "Two", RootPath: t.TempDir(), Kind: store.FolderPlain}
	if err := f.st.CreateFolder(ctx, two); err != nil {
		t.Fatal(err)
	}
	if err := f.st.AssignUserFolder(ctx, f.user.ID, two.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, folder := range []store.Folder{f.folder, two} {
		if _, err := f.st.ReconcileFolder(ctx, folder.ID, []store.ObservedBook{{RelativePath: "one.epub", SizeBytes: 1, MTime: now, ContentSHA256: folder.ID, Title: folder.Name, Series: []store.ObservedSeries{{Name: "Both"}}}}, true, now); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []any { return f.mustCall(t, token, "list_series", nil)["series"].([]any) }
	id := list()[0].(map[string]any)["series_id"].(string)
	shared := "edit_shared_series"
	f.applyPreview(t, token, "edit_series", map[string]any{"action": "rename", "name": "Personal", "series_id": id})
	rename := map[string]any{"action": "rename", "name": "Shared", "series_id": id}
	preview := f.mustCall(t, token, shared, rename)
	if err := f.st.SetSeriesName(ctx, f.user.ID, id, store.SeriesSourceShared, "Changed", now); err != nil {
		t.Fatal(err)
	}
	rename["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, shared, rename); !strings.Contains(msg, "preview again") {
		t.Fatalf("missed shared rename: %s", msg)
	}
	f.applyPreview(t, token, shared, map[string]any{"action": "reset_name", "series_id": id})
	split := map[string]any{"action": "split", "series_id": id, "folder_id": two.ID, "name": "Split"}
	if _, msg := f.call(t, token, "edit_series", split); msg == "" {
		t.Fatal("personal split")
	}
	f.applyPreview(t, token, shared, split)
	shelves := list()
	if len(shelves) != 2 {
		t.Fatal(shelves)
	}
	for _, s := range shelves {
		other := s.(map[string]any)["series_id"].(string)
		if other == id {
			continue
		}
		merge := map[string]any{"action": "merge", "series_id": other, "into": id}
		if _, msg := f.call(t, token, "edit_series", merge); msg == "" {
			t.Fatal("personal merge")
		}
		f.applyPreview(t, token, shared, merge)
	}
	if len(list()) != 1 {
		t.Fatal(list())
	}
	book := f.mustCall(t, token, "list_library", nil)["books"].([]any)[0].(map[string]any)["book_id"]
	f.applyPreview(t, token, shared, map[string]any{"action": "set", "book_id": book, "series": []any{}})
	if got := f.mustCall(t, token, "get_book", map[string]any{"book_id": book}); len(got["series"].([]any)) != 0 {
		t.Fatal(got)
	}
}
