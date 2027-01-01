package api

import (
	"net/http"
	"testing"
	"time"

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

func TestSmartShelfPreviewFiltersBeforePaginationAndCounts(t *testing.T) {
	f := newFolderFixture(t)
	f.publishWithAuthor(t, "a", "Dragon novel", "Le Guin", []byte("one"))
	f.publishWithAuthor(t, "b", "Dragon stories", "Another Author", []byte("two"))
	f.publishWithAuthor(t, "c", "Quiet book", "Somebody Else", []byte("three"))
	definition := map[string]any{
		"version": 1,
		"filter": map[string]any{
			"match": "all",
			"conditions": []any{map[string]any{"group": map[string]any{
				"match": "any",
				"conditions": []any{
					map[string]any{"field": "title", "operator": "contains", "value": "Dragon"},
					map[string]any{"field": "author", "operator": "contains", "value": "Le Guin"},
				},
			}}},
		},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	url := f.ts.URL + "/v1/smart-shelves/preview"
	code, out := requestJSON(t, http.MethodPost, url, f.token, map[string]any{
		"definition": definition, "offset": 1, "limit": 1,
	})
	books, ok := out["books"].([]any)
	if code != http.StatusOK || out["count"] != float64(2) || out["next_offset"] != nil || !ok || len(books) != 1 {
		t.Fatalf("preview page: %d %v", code, out)
	}
	book, ok := books[0].(map[string]any)
	if !ok || book["title"] != "Dragon stories" || out["offset"] != float64(1) {
		t.Fatalf("preview did not filter and sort before pagination: %v", out)
	}
	definition["filter"] = map[string]any{"match": "all", "conditions": []any{
		map[string]any{"field": "page_count", "operator": "greater_than", "value": 10},
	}}
	code, unsupported := requestJSON(t, http.MethodPost, url, f.token, map[string]any{"definition": definition})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("unsupported catalogue field was silently broadened: %d %v", code, unsupported)
	}
	catalogOnly := f.mintToken(t, f.user.ID, store.ScopeLibraryRead)
	if code, out := requestJSON(t, http.MethodPost, url, catalogOnly, map[string]any{"definition": map[string]any{
		"version": 1, "filter": map[string]any{"match": "all", "conditions": []any{}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}}); code != http.StatusForbidden {
		t.Fatalf("catalog-only token previewed a private smart shelf: %d %v", code, out)
	}
}

func TestSmartShelfPreviewUsesReaderStateAndGenreOverride(t *testing.T) {
	f := newFolderFixture(t)
	bookID, _ := f.publishWithAuthor(t, "personal", "Personal copy", "Reader Author", []byte("reader state"))
	resp, work := f.resolveBook(t, bookID, f.token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("resolve: %d", resp.StatusCode)
	}
	if _, err := f.st.AppendOps(t.Context(), f.user.ID, "phone", []store.Op{{
		OpID: "finish-personal", WorkID: work.WorkID, ClientTS: time.Now().UTC(),
		Origin: store.OriginNative, Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusFinished,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.WriteEvaluation(t.Context(), f.user.ID, work.WorkID, store.EvaluationWrite{
		ID: "rating-personal", WriterID: "phone", Revision: 1, Field: "rating", Value: "9",
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.WriteWorkMetadata(t.Context(), f.user.ID, work.WorkID, store.WorkMetadataWrite{
		ID: "genre-personal", WriterID: "phone", Revision: 1, Field: "genres", Value: `"Fantasy"`,
	}); err != nil {
		t.Fatal(err)
	}
	definition := map[string]any{
		"version": 1,
		"filter": map[string]any{"match": "all", "conditions": []any{
			map[string]any{"field": "reading_status", "operator": "equals", "value": "finished"},
			map[string]any{"field": "personal_rating", "operator": "greater_than", "value": 8},
			map[string]any{"field": "genre", "operator": "contains", "value": "fantasy"},
		}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	code, out := requestJSON(t, http.MethodPost, f.ts.URL+"/v1/smart-shelves/preview", f.token, map[string]any{"definition": definition})
	books, ok := out["books"].([]any)
	if code != http.StatusOK || out["count"] != float64(1) || !ok || len(books) != 1 {
		t.Fatalf("personal smart shelf preview: %d %v", code, out)
	}
	book, ok := books[0].(map[string]any)
	if !ok || book["id"] != bookID || book["reading_status"] != "finished" || book["personal_rating"] != float64(9) {
		t.Fatalf("preview omitted resolved reader state: %v", books[0])
	}
}

func TestSmartShelfDatesUseReadingActivityAndExplicitCompletion(t *testing.T) {
	f := newFolderFixture(t)
	wantID, _ := f.publishWithAuthor(t, "want", "Want to read", "Reader", []byte("want"))
	oldID, _ := f.publishWithAuthor(t, "old", "Marked unread", "Reader", []byte("old"))
	finishedID, _ := f.publishWithAuthor(t, "finished", "Finished later position", "Reader", []byte("finished"))
	_, wantWork := f.resolveBook(t, wantID, f.token)
	_, oldWork := f.resolveBook(t, oldID, f.token)
	_, finishedWork := f.resolveBook(t, finishedID, f.token)
	positionAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	choiceAt := positionAt.Add(24 * time.Hour)
	laterPositionAt := choiceAt.Add(24 * time.Hour)
	_, err := f.st.AppendOps(t.Context(), f.user.ID, "phone", []store.Op{
		{OpID: "want-choice", WorkID: wantWork.WorkID, ClientTS: choiceAt, Origin: store.OriginNative,
			Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusWantToRead},
		{OpID: "old-position", WorkID: oldWork.WorkID, ClientTS: positionAt, Origin: store.OriginNative,
			Kind: store.OpKindPosition, Progression: 0.4, Coverage: store.CoverageFull},
		{OpID: "old-unread", WorkID: oldWork.WorkID, ClientTS: laterPositionAt, Origin: store.OriginNative,
			Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusUnread},
		{OpID: "finished-choice", WorkID: finishedWork.WorkID, ClientTS: choiceAt, Origin: store.OriginNative,
			Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusFinished},
		{OpID: "finished-position", WorkID: finishedWork.WorkID, ClientTS: laterPositionAt, Origin: store.OriginNative,
			Kind: store.OpKindPosition, Progression: 0.8, Coverage: store.CoverageFull},
	})
	if err != nil {
		t.Fatal(err)
	}
	definition := map[string]any{
		"version": 1,
		"filter":  map[string]any{"match": "all", "conditions": []any{}},
		"sort":    map[string]any{"field": "title", "direction": "ascending"},
	}
	code, out := requestJSON(t, http.MethodPost, f.ts.URL+"/v1/smart-shelves/preview", f.token,
		map[string]any{"definition": definition})
	books, ok := out["books"].([]any)
	if code != http.StatusOK || !ok || len(books) != 3 {
		t.Fatalf("date preview: %d %v", code, out)
	}
	byID := make(map[string]map[string]any, len(books))
	for _, raw := range books {
		book := raw.(map[string]any)
		byID[book["id"].(string)] = book
	}
	if _, exists := byID[wantID]["last_read"]; exists {
		t.Fatalf("status-only Want to read action became last_read: %v", byID[wantID])
	}
	oldLastRead, err := time.Parse(time.RFC3339Nano, byID[oldID]["last_read"].(string))
	if err != nil || !oldLastRead.Equal(positionAt) {
		t.Fatalf("marking unread changed last_read: got=%v err=%v", byID[oldID]["last_read"], err)
	}
	finishedCompletion, err := time.Parse(time.RFC3339Nano, byID[finishedID]["completion_date"].(string))
	if err != nil || !finishedCompletion.Equal(choiceAt) {
		t.Fatalf("later position changed explicit completion date: got=%v err=%v", byID[finishedID]["completion_date"], err)
	}
	finishedLastRead, err := time.Parse(time.RFC3339Nano, byID[finishedID]["last_read"].(string))
	if err != nil || !finishedLastRead.Equal(laterPositionAt) {
		t.Fatalf("last_read did not follow position activity: got=%v err=%v", byID[finishedID]["last_read"], err)
	}
}

func TestSavedSmartShelfBooksScopesPaginationAndUnavailableFields(t *testing.T) {
	f := newFolderFixture(t)
	f.publishWithAuthor(t, "one", "Dragon one", "Le Guin", []byte("one"))
	f.publishWithAuthor(t, "two", "Dragon two", "Another Author", []byte("two"))
	f.publishWithAuthor(t, "three", "Quiet", "Somebody Else", []byte("three"))
	definition := map[string]any{
		"version": 1,
		"filter": map[string]any{"match": "all", "conditions": []any{
			map[string]any{"field": "title", "operator": "contains", "value": "Dragon"},
		}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	shelvesURL := f.ts.URL + "/v1/smart-shelves"
	create := map[string]any{
		"id": "dragon-books", "name": "Dragon books", "icon": "book", "definition": definition,
		"display_order": 0, "expected_revision": 0,
	}
	if code, out := post(t, shelvesURL, f.token, create); code != http.StatusCreated {
		t.Fatalf("create shelf: %d %v", code, out)
	}
	booksURL := shelvesURL + "/dragon-books/books?offset=1&limit=1"
	code, page := get(t, booksURL, f.token)
	books, ok := page["books"].([]any)
	if code != http.StatusOK || page["count"] != float64(2) || page["next_offset"] != nil || !ok || len(books) != 1 {
		t.Fatalf("saved shelf page: %d %v", code, page)
	}
	book, ok := books[0].(map[string]any)
	if !ok || book["title"] != "Dragon two" {
		t.Fatalf("saved shelf did not apply filter before pagination: %v", page)
	}
	if code, out := requestJSON(t, http.MethodPost, f.ts.URL+"/v1/smart-shelves/preview", f.token, map[string]any{
		"definition": definition, "limit": 0,
	}); code != http.StatusBadRequest {
		t.Fatalf("explicit zero limit was accepted: %d %v", code, out)
	}
	otherToken := f.mintToken(t, f.other.ID, store.ScopeSync)
	if code, out := get(t, shelvesURL+"/dragon-books/books", otherToken); code != http.StatusForbidden {
		t.Fatalf("sync-only token read shelf matches: %d %v", code, out)
	}
	otherToken = f.mintToken(t, f.other.ID, store.ScopeLibraryRead, store.ScopeSync)
	if code, out := get(t, shelvesURL+"/dragon-books/books", otherToken); code != http.StatusNotFound {
		t.Fatalf("other account read shelf matches: %d %v", code, out)
	}
	unsupported := map[string]any{
		"version": 1,
		"filter": map[string]any{"match": "all", "conditions": []any{
			map[string]any{"field": "page_count", "operator": "greater_than", "value": 10},
		}},
		"sort": map[string]any{"field": "title", "direction": "ascending"},
	}
	create["id"] = "missing-page-count"
	create["name"] = "Page count"
	create["definition"] = unsupported
	if code, out := post(t, shelvesURL, f.token, create); code != http.StatusCreated {
		t.Fatalf("create unsupported-but-portable shelf: %d %v", code, out)
	}
	if code, out := get(t, shelvesURL+"/missing-page-count/books", f.token); code != http.StatusUnprocessableEntity {
		t.Fatalf("unavailable condition broadened saved shelf: %d %v", code, out)
	}
	if code, out := del(t, shelvesURL+"/dragon-books?expected_revision=1", f.token); code != http.StatusOK {
		t.Fatalf("delete shelf: %d %v", code, out)
	}
	if code, out := get(t, shelvesURL+"/dragon-books/books", f.token); code != http.StatusGone {
		t.Fatalf("deleted shelf returned matches: %d %v", code, out)
	}
}

func TestSmartShelfDescendingSortKeepsMissingValuesLast(t *testing.T) {
	f := newFolderFixture(t)
	f.publishWithAuthor(t, "named", "Has author", "Zulu", []byte("named"))
	f.publish(t, "unnamed", []byte("unnamed"))
	definition := map[string]any{
		"version": 1,
		"filter":  map[string]any{"match": "all", "conditions": []any{}},
		"sort":    map[string]any{"field": "author", "direction": "descending"},
	}
	code, out := requestJSON(t, http.MethodPost, f.ts.URL+"/v1/smart-shelves/preview", f.token, map[string]any{"definition": definition})
	books, ok := out["books"].([]any)
	if code != http.StatusOK || out["count"] != float64(2) || !ok || len(books) != 2 {
		t.Fatalf("descending preview: %d %v", code, out)
	}
	first, _ := books[0].(map[string]any)
	last, _ := books[1].(map[string]any)
	if first["title"] != "Has author" || last["title"] != "unnamed" {
		t.Fatalf("missing author sorted before a value: %v", books)
	}
}
