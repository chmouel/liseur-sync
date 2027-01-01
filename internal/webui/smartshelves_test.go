package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestSmartShelfManagerCRUDAndOrdering(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	status, html := page(t, ts, cookie, "/ui/smart-shelves")
	if status != 200 || !strings.Contains(html, "Smart Shelves") || !strings.Contains(html, "Start from a template") {
		t.Fatalf("shelf manager status=%d", status)
	}
	if strings.Contains(html, "Name=\"Unread books\"") {
		t.Fatal("templates should not create shelves on their own")
	}
	csrf := extractCSRF(t, html)
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"contains","value":"Dune"}]},"sort":{"field":"title","direction":"ascending"}}`
	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
		"csrf": {csrf}, "name": {"Dune books"}, "icon": {"book"},
		"revision": {"0"}, "current_definition": {definition},
		"sort_field": {"title"}, "sort_direction": {"ascending"},
	})
	if status != 303 {
		t.Fatalf("create status=%d", status)
	}
	shelves, err := st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 1 || shelves[0].Name != "Dune books" || shelves[0].Revision != 1 {
		t.Fatalf("created shelves=%+v err=%v", shelves, err)
	}
	first := shelves[0]

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+first.ID, url.Values{
		"csrf": {csrf}, "name": {"Dune and Arrakis"}, "icon": {"bookmark"},
		"revision": {"1"}, "current_definition": {definition},
		"sort_field": {"date_added"}, "sort_direction": {"descending"},
	})
	if status != 303 {
		t.Fatalf("update status=%d", status)
	}
	updated, err := st.SmartShelf(t.Context(), "u1", first.ID)
	if err != nil || updated.Name != "Dune and Arrakis" || updated.Revision != 2 {
		t.Fatalf("updated shelf=%+v err=%v", updated, err)
	}

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+first.ID+"/duplicate", url.Values{"csrf": {csrf}})
	if status != 303 {
		t.Fatalf("duplicate status=%d", status)
	}
	shelves, err = st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 2 || shelves[1].Name != "Dune and Arrakis copy" {
		t.Fatalf("duplicated shelves=%+v err=%v", shelves, err)
	}
	copy := shelves[1]
	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+copy.ID, url.Values{
		"csrf": {csrf}, "name": {"Dune copy edited"}, "icon": {"bookmark"},
		"revision": {strconv.FormatInt(copy.Revision, 10)}, "current_definition": {definition},
		"sort_field": {"date_added"}, "sort_direction": {"descending"},
	})
	if status != 303 {
		t.Fatalf("update reordered shelf status=%d", status)
	}
	shelves, err = st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 2 || shelves[1].DisplayOrder != 1 || shelves[1].Name != "Dune copy edited" {
		t.Fatalf("editing changed display order: %+v err=%v", shelves, err)
	}
	copy = shelves[1]

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+copy.ID+"/move", url.Values{
		"csrf": {csrf}, "direction": {"up"},
	})
	if status != 303 {
		t.Fatalf("reorder status=%d", status)
	}
	shelves, err = st.ListSmartShelves(t.Context(), "u1")
	if err != nil || shelves[0].ID != copy.ID || shelves[0].DisplayOrder != 0 {
		t.Fatalf("reordered shelves=%+v err=%v", shelves, err)
	}

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+copy.ID+"/delete", url.Values{
		"csrf": {csrf}, "revision": {strconv.FormatInt(shelves[0].Revision, 10)},
	})
	if status != 303 {
		t.Fatalf("delete status=%d", status)
	}
	shelf, err := st.SmartShelf(t.Context(), "u1", copy.ID)
	if err != nil || shelf.DeletedAt == nil {
		t.Fatalf("deleted shelf=%+v err=%v", shelf, err)
	}
	_, html = page(t, ts, cookie, "/ui/smart-shelves")
	if strings.Contains(html, "Dune copy edited") {
		t.Fatal("deleted shelf remained in manager")
	}
}

func TestSmartShelfEditorAddsConditionWithoutSaving(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	status, html := page(t, ts, cookie, "/ui/smart-shelves/new?template=recently-added")
	if status != 200 || !strings.Contains(html, "Recently added") || !strings.Contains(html, "within_last_days") {
		t.Fatalf("template editor status=%d", status)
	}
	csrf := extractCSRF(t, html)
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"date_added","operator":"within_last_days","value":30}]},"sort":{"field":"date_added","direction":"descending"}}`
	status, html = postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
		"csrf": {csrf}, "name": {"Recently added"}, "icon": {"clock"}, "revision": {"0"},
		"current_definition": {definition}, "field": {"language"}, "operator": {"contains"},
		"value": {"fr"}, "sort_field": {"date_added"}, "sort_direction": {"descending"},
		"action": {"add-condition"},
	})
	if status != 200 || !strings.Contains(html, "language") {
		t.Fatalf("condition editor status=%d", status)
	}
	shelves, err := st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 0 {
		t.Fatalf("adding a condition saved a shelf: %+v err=%v", shelves, err)
	}
	if truncateShelfName(strings.Repeat("é", 50), 80) != strings.Repeat("é", 40) {
		t.Fatal("shelf name truncation split a UTF-8 rune")
	}
}

func TestSmartShelfWebMutationsStayAccountScopedAndCheckCSRF(t *testing.T) {
	ts, st := testServer(t)
	alice := loginCookie(t, ts)
	definition := `{"version":1,"filter":{"match":"all","conditions":[]},"sort":{"field":"date_added","direction":"descending"}}`
	shelf, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "owned-by-alice", Name: "Alice shelf", Icon: "book", Definition: definition,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	password, err := auth.HashPassword("hunter2hunter")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(t.Context(), store.User{ID: "u2", Name: "bob", Argon2Hash: password, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	bob := loginCookieAs(t, ts, "bob", "hunter2hunter")
	bobCSRF := extractCSRF(t, mustSmartShelfPage(t, ts, bob, "/ui/smart-shelves"))
	status, _ := page(t, ts, bob, "/ui/smart-shelves/"+shelf.ID+"/edit")
	if status != 404 {
		t.Fatalf("other account shelf editor status=%d", status)
	}
	for _, suffix := range []string{"", "/delete", "/duplicate", "/move"} {
		status, _ := postForm(t, ts, bob, "/ui/smart-shelves/"+shelf.ID+suffix, url.Values{
			"csrf": {bobCSRF}, "revision": {"1"}, "direction": {"up"}, "name": {"Bob edit"}, "icon": {"book"},
			"current_definition": {definition},
		})
		if status != 404 {
			t.Fatalf("other account POST %s status=%d", suffix, status)
		}
	}
	aliceCSRF := extractCSRF(t, mustSmartShelfPage(t, ts, alice, "/ui/smart-shelves"))
	status, _ = postForm(t, ts, alice, "/ui/smart-shelves/"+shelf.ID+"/delete", url.Values{
		"csrf": {"invalid"}, "revision": {"1"},
	})
	if status != 403 {
		t.Fatalf("invalid CSRF status=%d", status)
	}
	active, err := st.SmartShelf(t.Context(), "u1", shelf.ID)
	if err != nil || active.DeletedAt != nil {
		t.Fatalf("CSRF failure changed shelf=%+v err=%v", active, err)
	}
	if aliceCSRF == "" {
		t.Fatal("manager did not provide its CSRF token")
	}
}

func TestSmartShelfWebUpdatePreservesNestedFilterAndDetectsStaleRevision(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	nested := `{"version":1,"filter":{"match":"any","conditions":[{"field":"title","operator":"contains","value":"north"},{"group":{"match":"all","conditions":[{"field":"reading_status","operator":"equals","value":"reading"},{"field":"last_read","operator":"older_than_days","value":30}]}}]},"sort":{"field":"date_added","direction":"descending"}}`
	shelf, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "nested-shelf", Name: "Nested", Icon: "book", Definition: nested,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	csrf := extractCSRF(t, mustSmartShelfPage(t, ts, cookie, "/ui/smart-shelves"))
	status, _ := postForm(t, ts, cookie, "/ui/smart-shelves/"+shelf.ID, url.Values{
		"csrf": {csrf}, "name": {"Nested edited"}, "icon": {"bookmark"}, "revision": {"1"},
		"current_definition": {nested}, "sort_field": {"title"}, "sort_direction": {"ascending"},
	})
	if status != 303 {
		t.Fatalf("nested update status=%d", status)
	}
	updated, err := st.SmartShelf(t.Context(), "u1", shelf.ID)
	if err != nil {
		t.Fatal(err)
	}
	var got, want smartshelf.Definition
	if err := json.Unmarshal([]byte(updated.Definition), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(nested), &want); err != nil {
		t.Fatal(err)
	}
	want.Sort = smartshelf.SortOrder{Field: smartshelf.FieldTitle, Direction: "ascending"}
	if !reflect.DeepEqual(got.Filter, want.Filter) || got.Sort != want.Sort {
		t.Fatalf("nested definition changed unexpectedly: got=%+v want=%+v", got, want)
	}
	concurrent := updated
	concurrent.Name = "Concurrent edit"
	concurrent, err = st.SaveSmartShelf(t.Context(), "u1", concurrent, updated.Revision)
	if err != nil {
		t.Fatal(err)
	}
	status, html := postForm(t, ts, cookie, "/ui/smart-shelves/"+shelf.ID, url.Values{
		"csrf": {csrf}, "name": {"Stale edit"}, "icon": {"book"}, "revision": {"2"},
		"current_definition": {nested}, "sort_field": {"date_added"}, "sort_direction": {"descending"},
	})
	if status != 200 || !strings.Contains(html, "changed in another session") {
		t.Fatalf("stale update status=%d body=%s", status, html)
	}
}

func TestSmartShelfTemplatesCompileAndCanSave(t *testing.T) {
	ts, st := testServer(t)
	_ = ts
	templates := smartShelfTemplates(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC))
	if len(templates) != 8 {
		t.Fatalf("template count=%d", len(templates))
	}
	for i, template := range templates {
		if _, err := smartshelf.Compile(template.Definition, false); err != nil {
			t.Fatalf("template %s does not compile: %v", template.ID, err)
		}
		encoded := encodeSmartShelfDefinition(template.Definition)
		if _, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
			ID: template.ID, Name: template.Name, Icon: template.Icon, Definition: encoded, DisplayOrder: i,
		}, 0); err != nil {
			t.Fatalf("template %s could not be saved: %v", template.ID, err)
		}
	}
	node, err := shelfConditionFromForm(smartshelf.FieldTitle, smartshelf.Contains, "1984")
	if err != nil {
		t.Fatal(err)
	}
	var textValue any
	if err := json.Unmarshal(node.Value, &textValue); err != nil || textValue != "1984" {
		t.Fatalf("text condition encoded as %s err=%v", node.Value, err)
	}
	definition := smartshelf.Definition{Version: smartshelf.Version, Filter: smartshelf.Group{Match: smartshelf.MatchAll},
		Sort: smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"}}
	for range 12 {
		form := url.Values{"action": {"add-condition"}, "field": {"title"}, "operator": {"contains"}, "value": {"book"}}
		r := httptest.NewRequest("POST", "/ui/smart-shelves", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		current, err := definitionFromShelfForm(r, encodeSmartShelfDefinition(definition))
		if err != nil {
			t.Fatal(err)
		}
		definition = current
	}
	if len(definition.Filter.Conditions) != 12 {
		t.Fatalf("added conditions nested instead of appended: %+v", definition.Filter)
	}
}

func mustSmartShelfPage(t *testing.T, ts *httptest.Server, cookie *http.Cookie, path string) string {
	t.Helper()
	status, body := page(t, ts, cookie, path)
	if status != 200 {
		t.Fatalf("GET %s status=%d", path, status)
	}
	return body
}
