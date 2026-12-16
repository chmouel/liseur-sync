package api

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPEditReading(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	book, _ := f.writeBook(t, "one.epub", chapterEPUB(t))
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeReading, oauth.ScopeReadingWrite)
	read := f.assistantToken(t, f.user.ID, oauth.ScopeReading)
	other := f.assistantToken(t, f.other.ID)
	args := map[string]any{"book_id": book, "field": "status", "value": "want_to_read"}
	if _, msg := f.call(t, read, "edit_reading", args); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	noLibrary := f.assistantToken(t, f.user.ID, oauth.ScopeReading, oauth.ScopeReadingWrite)
	if _, msg := f.call(t, noLibrary, "edit_reading", args); !strings.Contains(msg, "library access") {
		t.Fatal(msg)
	}
	f.mustCall(t, token, "edit_reading", args)
	ctx := t.Context()
	if _, err := f.st.UserBookWork(ctx, f.user.ID, book); !errors.Is(err, store.ErrNotFound) {
		t.Fatal(err)
	}
	work := f.applyPreview(t, token, "edit_reading", args)["work_id"].(string)
	get := map[string]any{"work_id": work}
	if _, msg := f.call(t, token, "edit_reading", map[string]any{"work_id": work, "field": "status", "value": "unread"}); !strings.Contains(msg, "invalid status") {
		t.Fatal(msg)
	}
	rating := map[string]any{"work_id": work, "field": "rating", "value": 7}
	rating["confirm"] = f.mustCall(t, token, "edit_reading", rating)["confirm"]
	if got := f.mustCall(t, token, "get_reading_status", get); got["status"] != "want_to_read" {
		t.Fatal(got)
	}
	args = map[string]any{"work_id": work, "field": "status", "value": "finished"}
	if _, msg := f.call(t, other, "edit_reading", args); !strings.Contains(msg, "not found") {
		t.Fatal(msg)
	}
	preview := f.mustCall(t, token, "edit_reading", args)
	if _, err := f.st.AppendOps(ctx, f.user.ID, "phone", []store.Op{{OpID: "moved", WorkID: work, ClientTS: time.Now(), Origin: store.OriginNative, Progression: 0.47}}); err != nil {
		t.Fatal(err)
	}
	args["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "edit_reading", args); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	delete(args, "confirm")
	f.applyPreview(t, token, "edit_reading", args)
	for field, value := range map[string]any{"rating": 9, "review": "Reread this."} {
		f.applyPreview(t, token, "edit_reading", map[string]any{"work_id": work, "field": field, "value": value})
	}
	if _, msg := f.call(t, token, "edit_reading", rating); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	got := f.mustCall(t, token, "get_reading_status", get)
	if got["rating"] != float64(9) || got["review"] != "Reread this." || got["status"] != "finished" || got["progression"] != 0.47 {
		t.Fatal(got)
	}
	if got := f.mustCall(t, read, "get_reading_status", get); got["review"] != nil {
		t.Fatal(got)
	}
	f.applyPreview(t, token, "edit_reading", map[string]any{"work_id": work, "field": "review", "value": nil})
	if got := f.mustCall(t, token, "get_reading_status", get); got["review"] != nil {
		t.Fatal(got)
	}
}

func TestMCPEditAnnotation(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	token := f.assistantToken(t, f.user.ID, oauth.ScopeReading, oauth.ScopeReadingWrite)
	w := store.Work{ID: "work", UserID: f.user.ID, Title: "Book", CreatedAt: time.Now().UTC()}
	if err := f.st.CreateWork(t.Context(), w, nil, nil); err != nil {
		t.Fatal(err)
	}
	add := map[string]any{"work_id": w.ID, "action": "create", "kind": "highlight", "body": "Idea"}
	if _, msg := f.call(t, token, "edit_annotation", add); !strings.Contains(msg, "locator") {
		t.Fatal(msg)
	}
	add["locator"] = map[string]string{"href": "one.xhtml"}
	id := f.applyPreview(t, token, "edit_annotation", add)["annotation_id"]
	del := map[string]any{"work_id": w.ID, "annotation_id": id, "action": "delete"}
	if _, msg := f.call(t, f.assistantToken(t, f.other.ID), "edit_annotation", del); !strings.Contains(msg, "not found") {
		t.Fatal(msg)
	}
	if _, msg := f.call(t, f.assistantToken(t, f.user.ID, oauth.ScopeReading), "edit_annotation", del); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	preview := f.mustCall(t, token, "edit_annotation", del)
	f.applyPreview(t, token, "edit_annotation", map[string]any{"work_id": w.ID, "annotation_id": id, "action": "edit", "body": "New note"})
	list, err := f.st.WorkAnnotations(t.Context(), f.user.ID, w.ID)
	if err != nil || len(list) != 1 || list[0].Body != "New note" || len(list[0].LocatorJSON) == 0 {
		t.Fatal(list, err)
	}
	del["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "edit_annotation", del); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	delete(del, "confirm")
	f.applyPreview(t, token, "edit_annotation", del)
	if list, err := f.st.WorkAnnotations(t.Context(), f.user.ID, w.ID); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
}
