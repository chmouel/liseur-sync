package api

import (
	"net/http"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestSmartShelvesCRUDTombstonesAndScopes(t *testing.T) {
	f := newFolderFixture(t)
	body := map[string]any{
		"id": "shelf-one", "name": "Unread", "icon": "bookmark", "definition": map[string]any{
			"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
			"sort": map[string]any{"field": "title", "direction": "ascending"},
		},
		"expected_revision": 0,
	}
	url := f.ts.URL + "/v1/smart-shelves"
	if code, caps := get(t, f.ts.URL+"/v1/token", f.token); code != http.StatusOK || caps["features"].([]any)[0] != "smart_shelves" {
		t.Fatalf("smart shelf capability missing: %d %v", code, caps)
	}

	if code, out := post(t, url, "", body); code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated create: %d %v", code, out)
	}
	invalidID := map[string]any{"id": "bad/id", "name": "bad", "icon": "book", "display_order": 0, "expected_revision": 0,
		"definition": map[string]any{"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
			"sort": map[string]any{"field": "title", "direction": "ascending"}}}
	if code, out := post(t, url, f.token, invalidID); code != http.StatusBadRequest {
		t.Fatalf("invalid shelf ID accepted: %d %v", code, out)
	}
	for _, id := range []string{".", "..", "_shelf", "-shelf"} {
		invalidID["id"] = id
		if code, out := post(t, url, f.token, invalidID); code != http.StatusBadRequest {
			t.Fatalf("invalid leading shelf ID %q accepted: %d %v", id, code, out)
		}
	}
	invalidOrder := map[string]any{
		"id": "large-order", "name": "bad", "icon": "book", "display_order": int64(1 << 31), "expected_revision": 0,
		"definition": map[string]any{"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
			"sort": map[string]any{"field": "title", "direction": "ascending"}},
	}
	if code, out := post(t, url, f.token, invalidOrder); code != http.StatusBadRequest {
		t.Fatalf("out-of-range display order accepted: %d %v", code, out)
	}
	catalogOnly := f.mintToken(t, f.user.ID, store.ScopeLibraryRead)
	if code, out := get(t, url, catalogOnly); code != http.StatusForbidden {
		t.Fatalf("catalog-only token read shelf definition: %d %v", code, out)
	}

	code, created := post(t, url, f.token, body)
	if code != http.StatusCreated || created["revision"] != float64(1) {
		t.Fatalf("create: %d %v", code, created)
	}
	if _, has := created["definition"].(map[string]any); !has {
		t.Fatalf("definition was not returned as JSON: %v", created)
	}

	code, listed := get(t, url, f.token)
	items, ok := listed["shelves"].([]any)
	if code != http.StatusOK || !ok || len(items) != 1 || items[0].(map[string]any)["id"] != "shelf-one" {
		t.Fatalf("list: %d %v", code, listed)
	}

	update := map[string]any{
		"id":   "shelf-one",
		"name": "Continue reading", "icon": "book", "expected_revision": 1,
		"definition": map[string]any{
			"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
			"sort": map[string]any{"field": "date_added", "direction": "descending"},
		},
	}
	code, updated := requestJSON(t, http.MethodPut, url+"/shelf-one", f.token, update)
	if code != http.StatusOK || updated["revision"] != float64(2) || updated["name"] != "Continue reading" {
		t.Fatalf("update: %d %v", code, updated)
	}
	code, retry := requestJSON(t, http.MethodPut, url+"/shelf-one", f.token, update)
	if code != http.StatusOK || retry["revision"] != float64(2) {
		t.Fatalf("idempotent update retry: %d %v", code, retry)
	}
	update["name"] = "Stale edit"
	if code, out := requestJSON(t, http.MethodPut, url+"/shelf-one", f.token, update); code != http.StatusConflict {
		t.Fatalf("stale update: %d %v", code, out)
	}
	missingUpdate := map[string]any{
		"id": "missing-shelf", "name": "Missing", "icon": "book", "expected_revision": 1,
		"definition": body["definition"], "display_order": 0,
	}
	if code, out := requestJSON(t, http.MethodPut, url+"/missing-shelf", f.token, missingUpdate); code != http.StatusNotFound {
		t.Fatalf("update of missing shelf: %d %v", code, out)
	}

	code, deleted := del(t, url+"/shelf-one?expected_revision=2", f.token)
	if code != http.StatusOK || deleted["deleted_at"] == nil || deleted["revision"] != float64(3) {
		t.Fatalf("delete: %d %v", code, deleted)
	}
	if code, retry := del(t, url+"/shelf-one?expected_revision=2", f.token); code != http.StatusOK || retry["revision"] != float64(3) {
		t.Fatalf("idempotent delete retry: %d %v", code, retry)
	}
	update["expected_revision"] = 3
	if code, out := requestJSON(t, http.MethodPut, url+"/shelf-one", f.token, update); code != http.StatusGone {
		t.Fatalf("deleted shelf resurrected: %d %v", code, out)
	}
	body["id"] = "shelf-one"
	body["expected_revision"] = 0
	body["definition"] = map[string]any{
		"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	if code, out := post(t, url, f.token, body); code != http.StatusGone {
		t.Fatalf("create reused a tombstoned ID: %d %v", code, out)
	}

	privateDefinition := map[string]any{
		"version": 1,
		"filter": map[string]any{"match": "all", "conditions": []any{map[string]any{
			"field": "reading_status", "operator": "equals", "value": "unread",
		}}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	body["id"] = "private-shelf"
	body["definition"] = privateDefinition
	if code, out := post(t, url, catalogOnly, body); code != http.StatusForbidden {
		t.Fatalf("catalog-only token created reading shelf: %d %v", code, out)
	}
	if code, out := post(t, url, f.token, body); code != http.StatusCreated {
		t.Fatalf("reader could not create reading shelf: %d %v", code, out)
	}
	body["id"] = "second-shelf"
	if code, out := post(t, url, f.token, body); code != http.StatusCreated {
		t.Fatalf("create second shelf: %d %v", code, out)
	}
	code, reordered := post(t, url+"/reorder", f.token, map[string]any{"items": []any{
		map[string]any{"id": "second-shelf", "revision": 1},
		map[string]any{"id": "private-shelf", "revision": 1},
	}})
	ordered, ok := reordered["shelves"].([]any)
	if code != http.StatusOK || !ok || len(ordered) != 2 || ordered[0].(map[string]any)["id"] != "second-shelf" {
		t.Fatalf("reorder: %d %v", code, reordered)
	}

	localDefinition := map[string]any{
		"version": 1,
		"filter": map[string]any{"match": "all", "conditions": []any{map[string]any{
			"field": "downloaded_ebook", "operator": "equals", "value": true,
		}}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	body["id"] = "device-only"
	body["definition"] = localDefinition
	if code, out := post(t, url, f.token, body); code != http.StatusBadRequest {
		t.Fatalf("device-local condition reached server: %d %v", code, out)
	}

	sharedID := "same-id-in-two-accounts"
	portable := map[string]any{
		"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	ownerBody := map[string]any{
		"id": sharedID, "name": "Owner shelf", "icon": "book", "definition": portable,
		"display_order": 0, "expected_revision": 0,
	}
	if code, out := post(t, url, f.token, ownerBody); code != http.StatusCreated {
		t.Fatalf("create owner shelf: %d %v", code, out)
	}
	otherToken := f.mintToken(t, f.other.ID, store.ScopeLibraryRead, store.ScopeSync)
	otherBody := map[string]any{
		"id": sharedID, "name": "Other shelf", "icon": "star", "definition": portable,
		"display_order": 0, "expected_revision": 0,
	}
	if code, out := post(t, url, otherToken, otherBody); code != http.StatusCreated {
		t.Fatalf("same shelf ID in second account: %d %v", code, out)
	}
	otherBody["name"] = "Other shelf updated"
	otherBody["expected_revision"] = 1
	if code, out := requestJSON(t, http.MethodPut, url+"/"+sharedID, otherToken, otherBody); code != http.StatusOK {
		t.Fatalf("update second-account shelf: %d %v", code, out)
	}
	if code, out := del(t, url+"/"+sharedID+"?expected_revision=2", otherToken); code != http.StatusOK {
		t.Fatalf("delete second-account shelf: %d %v", code, out)
	}
	ownerShelves, ownerList := get(t, url, f.token)
	if ownerShelves != http.StatusOK || !containsShelfName(ownerList["shelves"], sharedID, "Owner shelf") {
		t.Fatalf("second account changed owner shelf: %d %v", ownerShelves, ownerList)
	}
}

func containsShelfName(raw any, id, name string) bool {
	shelves, ok := raw.([]any)
	if !ok {
		return false
	}
	for _, rawShelf := range shelves {
		shelf, ok := rawShelf.(map[string]any)
		if ok && shelf["id"] == id && shelf["name"] == name && shelf["deleted_at"] == nil {
			return true
		}
	}
	return false
}
