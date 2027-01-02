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

func smartShelfTestServer(t *testing.T) (*httptest.Server, store.Store) {
	t.Helper()
	return testServerCfg(t, nil, func(s *Server) { s.SmartShelves = true })
}

func TestSmartShelvesDisabledByDefault(t *testing.T) {
	ts, _ := testServer(t)
	cookie := loginCookie(t, ts)
	status, html := page(t, ts, cookie, "/ui/library")
	if status != http.StatusOK {
		t.Fatalf("library status=%d", status)
	}
	if strings.Contains(html, "smart-shelves") || strings.Contains(html, "Smart Shelves") {
		t.Fatal("disabled Smart Shelves should not appear in navigation")
	}
	for _, path := range []string{"/ui/smart-shelves", "/ui/smart-shelves/new/"} {
		if status, _ := page(t, ts, cookie, path); status != http.StatusNotFound {
			t.Fatalf("%s status=%d, want 404", path, status)
		}
	}
}

func TestSmartShelfManagerCRUDAndOrdering(t *testing.T) {
	ts, st := smartShelfTestServer(t)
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
	duplicate := shelves[1]
	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+duplicate.ID, url.Values{
		"csrf": {csrf}, "name": {"Dune copy edited"}, "icon": {"bookmark"},
		"revision": {strconv.FormatInt(duplicate.Revision, 10)}, "current_definition": {definition},
		"sort_field": {"date_added"}, "sort_direction": {"descending"},
	})
	if status != 303 {
		t.Fatalf("update reordered shelf status=%d", status)
	}
	shelves, err = st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 2 || shelves[1].DisplayOrder != 1 || shelves[1].Name != "Dune copy edited" {
		t.Fatalf("editing changed display order: %+v err=%v", shelves, err)
	}
	duplicate = shelves[1]

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+duplicate.ID+"/move", url.Values{
		"csrf": {csrf}, "direction": {"up"},
	})
	if status != 303 {
		t.Fatalf("reorder status=%d", status)
	}
	shelves, err = st.ListSmartShelves(t.Context(), "u1")
	if err != nil || shelves[0].ID != duplicate.ID || shelves[0].DisplayOrder != 0 {
		t.Fatalf("reordered shelves=%+v err=%v", shelves, err)
	}

	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+duplicate.ID+"/delete", url.Values{
		"csrf": {csrf}, "revision": {strconv.FormatInt(shelves[0].Revision, 10)},
	})
	if status != 303 {
		t.Fatalf("delete status=%d", status)
	}
	shelf, err := st.SmartShelf(t.Context(), "u1", duplicate.ID)
	if err != nil || shelf.DeletedAt == nil {
		t.Fatalf("deleted shelf=%+v err=%v", shelf, err)
	}
	_, html = page(t, ts, cookie, "/ui/smart-shelves")
	if strings.Contains(html, "Dune copy edited") {
		t.Fatal("deleted shelf remained in manager")
	}
}

func TestSmartShelfEditorAddsConditionWithoutSaving(t *testing.T) {
	ts, st := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	status, html := page(t, ts, cookie, "/ui/smart-shelves/new/?template=recently-added")
	if status != 200 || !strings.Contains(html, "Recently added") || !strings.Contains(html, `value="within_last_days" selected`) ||
		!strings.Contains(html, `name="rule_0_value" value="30"`) {
		t.Fatalf("template editor status=%d", status)
	}
	csrf := extractCSRF(t, html)
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"date_added","operator":"within_last_days","value":30}]},"sort":{"field":"date_added","direction":"descending"}}`
	status, html = postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
		"csrf": {csrf}, "name": {"Recently added"}, "icon": {"clock"}, "revision": {"0"},
		"rule_0_field": {"date_added"}, "rule_0_operator": {"within_last_days"}, "rule_0_value": {"14"},
		"current_definition": {definition}, "field": {"language"}, "operator": {"contains"},
		"value": {"fr"}, "sort_field": {"date_added"}, "sort_direction": {"descending"},
		"action": {"add-condition"},
	})
	if status != 200 || !strings.Contains(html, `name="rule_0_value" value="14"`) ||
		!strings.Contains(html, `name="rule_1_value" value="fr"`) {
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

func TestSmartShelfEditorDateRange(t *testing.T) {
	ts, _ := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	editor := mustSmartShelfPage(t, ts, cookie, "/ui/smart-shelves/new/?template=finished-this-year")
	if !strings.Contains(editor, `name="rule_0_value" value="`) || !strings.Contains(editor, `name="rule_0_max" value="`) {
		t.Fatal("date range missing from template")
	}
	for _, template := range smartShelfTemplates(time.Now()) {
		if template.ID != "finished-this-year" {
			continue
		}
		status, preview := postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
			"csrf": {extractCSRF(t, editor)}, "action": {"preview"}, "current_definition": {encodeSmartShelfDefinition(template.Definition)},
			"rule_0_field": {"completion_date"}, "rule_0_operator": {"between"},
			"rule_0_value": {"2025-01-01T00:00:00Z"}, "rule_0_max": {"2025-06-01T00:00:00Z"},
		})
		if status != 200 || !strings.Contains(preview, `name="rule_0_max" value="2025-06-01T00:00:00Z"`) {
			t.Fatal("preview lost edited date range")
		}
	}
}

func TestSmartShelfAnyConditionAdditionsPreserveOriginalGroup(t *testing.T) {
	base := `{"version":1,"filter":{"match":"any","conditions":[{"field":"title","operator":"contains","value":"north"}]} ,"sort":{"field":"title","direction":"ascending"}}`
	definition, err := smartshelf.Decode([]byte(base), false)
	if err != nil {
		t.Fatal(err)
	}
	checkWrapped := func(t *testing.T, got smartshelf.Definition) {
		t.Helper()
		if _, err := smartshelf.Compile(got, false); err != nil {
			t.Fatalf("wrapped ANY filter did not compile: %v", err)
		}
		if got.Filter.Match != smartshelf.MatchAll || len(got.Filter.Conditions) != 2 || got.Filter.Conditions[0].Group == nil ||
			got.Filter.Conditions[0].Group.Match != smartshelf.MatchAny || len(got.Filter.Conditions[0].Group.Conditions) != 1 {
			t.Fatalf("original ANY group was not preserved: %+v", got.Filter)
		}
	}
	temporaryRequest := httptest.NewRequest(http.MethodGet,
		"/ui/smart-shelves/shelf?filter_field=author&filter_operator=contains&filter_value=Le+Guin", nil)
	temporary, err := smartShelfBrowseDefinition(definition, temporaryRequest)
	if err != nil {
		t.Fatal(err)
	}
	checkWrapped(t, temporary)

	form := url.Values{"action": {"add-condition"}, "field": {"author"}, "operator": {"contains"}, "value": {"Le Guin"}}
	r := httptest.NewRequest("POST", "/ui/smart-shelves", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	got, err := definitionFromShelfForm(r, base)
	if err != nil {
		t.Fatal(err)
	}
	checkWrapped(t, got)
}

func TestSmartShelfDefinitionSerializationKeepsEmptyArrayAndSizeLimit(t *testing.T) {
	empty := smartshelf.Definition{
		Version: smartshelf.Version,
		Filter:  smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{}},
		Sort:    smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"},
	}
	encoded := encodeSmartShelfDefinition(empty)
	if !strings.Contains(encoded, `"conditions":[]`) || strings.Contains(encoded, `"conditions":null`) {
		t.Fatalf("empty shelf conditions were not serialized as an array: %s", encoded)
	}
	if _, err := smartshelf.Decode([]byte(encoded), false); err != nil {
		t.Fatalf("empty shelf definition did not decode: %v", err)
	}

	largeValue := strings.Repeat("x", smartshelf.MaxTextBytes)
	largeCondition, err := shelfConditionFromForm(smartshelf.FieldTitle, smartshelf.Contains, largeValue)
	if err != nil {
		t.Fatal(err)
	}
	definition := empty
	for len(definition.Filter.Conditions) < smartshelf.MaxRules {
		candidate := definition
		candidate.Filter.Conditions = append(append([]smartshelf.Node(nil), definition.Filter.Conditions...), largeCondition)
		if len(encodeSmartShelfDefinition(candidate)) > smartshelf.MaxJSONBytes {
			break
		}
		definition = candidate
	}
	if len(definition.Filter.Conditions) == 0 || len(definition.Filter.Conditions) >= smartshelf.MaxRules {
		t.Fatalf("could not build a valid definition near the size limit: %d conditions", len(definition.Filter.Conditions))
	}
	form := url.Values{"action": {"add-condition"}, "field": {"title"}, "operator": {"contains"}, "value": {largeValue}}
	r := httptest.NewRequest("POST", "/ui/smart-shelves", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	if _, err := definitionFromShelfForm(r, encodeSmartShelfDefinition(definition)); err == nil || !strings.Contains(err.Error(), "32 KiB") {
		t.Fatalf("oversized final definition was accepted: %v", err)
	}
}

func TestSavingBlankSmartShelfStoresArrayConditions(t *testing.T) {
	ts, st := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	csrf := extractCSRF(t, mustSmartShelfPage(t, ts, cookie, "/ui/smart-shelves"))
	empty := smartshelf.Definition{
		Version: smartshelf.Version,
		Filter:  smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{}},
		Sort:    smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"},
	}
	status, _ := postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
		"csrf": {csrf}, "name": {"Blank shelf"}, "icon": {"book"}, "revision": {"0"},
		"current_definition": {encodeSmartShelfDefinition(empty)},
	})
	if status != http.StatusSeeOther {
		t.Fatalf("blank shelf save status=%d", status)
	}
	shelves, err := st.ListSmartShelves(t.Context(), "u1")
	if err != nil || len(shelves) != 1 {
		t.Fatalf("saved shelves=%+v err=%v", shelves, err)
	}
	if !strings.Contains(shelves[0].Definition, `"conditions":[]`) || strings.Contains(shelves[0].Definition, `"conditions":null`) {
		t.Fatalf("blank shelf stored invalid conditions: %s", shelves[0].Definition)
	}
	if _, err := smartshelf.Decode([]byte(shelves[0].Definition), false); err != nil {
		t.Fatalf("saved blank shelf did not decode: %v", err)
	}
}

func TestSmartShelfIDNewDoesNotShadowCreationRoute(t *testing.T) {
	ts, st := smartShelfTestServer(t)
	definition := `{"version":1,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}}`
	if _, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "new", Name: "Shelf named new", Icon: "book", Definition: definition,
	}, 0); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, ts)
	status, body := page(t, ts, cookie, "/ui/smart-shelves/new")
	if status != http.StatusServiceUnavailable || !strings.Contains(body, "Smart Shelf browsing is unavailable") {
		t.Fatalf("shelf ID new did not reach its browse route: status=%d body=%s", status, body)
	}
	status, body = page(t, ts, cookie, "/ui/smart-shelves/new/")
	if status != http.StatusOK || !strings.Contains(body, "New Smart Shelf") {
		t.Fatalf("creation route failed: status=%d body=%s", status, body)
	}
}

func TestSmartShelfWebMutationsStayAccountScopedAndCheckCSRF(t *testing.T) {
	ts, st := smartShelfTestServer(t)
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
	ts, st := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	nested := `{"version":1,"filter":{"match":"any","conditions":[{"field":"title","operator":"contains","value":"north"},{"group":{"match":"all","conditions":[{"field":"reading_status","operator":"equals","value":"reading"},{"field":"last_read","operator":"older_than_days","value":30}]}}]},"sort":{"field":"date_added","direction":"descending"}}`
	shelf, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "nested-shelf", Name: "Nested", Icon: "book", Definition: nested,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	editor := mustSmartShelfPage(t, ts, cookie, "/ui/smart-shelves/"+shelf.ID+"/edit")
	if !strings.Contains(editor, "Match any") || !strings.Contains(editor, "Match all") ||
		!strings.Contains(editor, `name="rule_1_1_value" value="30"`) {
		t.Fatal("nested shelf rules missing from editor")
	}
	csrf := extractCSRF(t, editor)
	status, preview := postForm(t, ts, cookie, "/ui/smart-shelves/"+shelf.ID, url.Values{
		"csrf": {csrf}, "revision": {"1"}, "current_definition": {nested}, "action": {"preview"},
		"rule_1_1_field": {"last_read"}, "rule_1_1_operator": {"older_than_days"}, "rule_1_1_value": {"45"},
	})
	if status != 200 || !strings.Contains(preview, `name="rule_1_1_value" value="45"`) {
		t.Fatal("preview lost nested condition edit")
	}
	status, _ = postForm(t, ts, cookie, "/ui/smart-shelves/"+shelf.ID, url.Values{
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
	ts, st := smartShelfTestServer(t)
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
	definition := smartshelf.Definition{Version: smartshelf.Version, Filter: smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{}},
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

func TestSmartShelfEditorKeepsInvalidRangeAndOtherEdits(t *testing.T) {
	ts, _ := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	editor := mustSmartShelfPage(t, ts, cookie, "/ui/smart-shelves/new/")
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"personal_rating","operator":"between","value":{"min":1,"max":5}},{"field":"title","operator":"contains","value":"north"}]},"sort":{"field":"title","direction":"ascending"}}`
	status, html := postForm(t, ts, cookie, "/ui/smart-shelves", url.Values{
		"csrf": {extractCSRF(t, editor)}, "current_definition": {definition}, "action": {"preview"},
		"rule_0_field": {"personal_rating"}, "rule_0_operator": {"between"},
		"rule_0_value": {"3"}, "rule_0_max": {"oops"},
		"rule_1_field": {"author"}, "rule_1_operator": {"excludes"}, "rule_1_value": {"Le Guin"},
	})
	if status != 200 || !strings.Contains(html, "enter a minimum and maximum number") {
		t.Fatalf("expected range validation error, status=%d", status)
	}
	for _, want := range []string{`name="rule_0_value" value="3"`, `name="rule_0_max" value="oops"`,
		`value="author" selected`, `value="excludes" selected`, `name="rule_1_value" value="Le Guin"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing submitted edit %s", want)
		}
	}
}

func TestSmartShelfEditorPreservesMultilineText(t *testing.T) {
	ts, st := smartShelfTestServer(t)
	cookie := loginCookie(t, ts)
	definition := `{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"contains","value":"\nfirst\nsecond\r\nthird"}]},"sort":{"field":"title","direction":"ascending"}}`
	shelf, err := st.SaveSmartShelf(t.Context(), "u1", store.SmartShelf{
		ID: "multiline", Name: "Original", Icon: "book", Definition: definition,
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	path := "/ui/smart-shelves/" + shelf.ID
	editor := mustSmartShelfPage(t, ts, cookie, path+"/edit")
	// The HTML parser strips the first newline after the opening textarea tag.
	if !strings.Contains(editor, "<textarea name=\"rule_0_value\" rows=\"3\">\n\nfirst\nsecond\nthird</textarea>") {
		t.Fatal("multiline text missing from editor")
	}
	status, _ := postForm(t, ts, cookie, path, url.Values{
		"csrf": {extractCSRF(t, editor)}, "current_definition": {definition}, "revision": {"1"},
		"name": {"Renamed"}, "icon": {"book"}, "rule_0_field": {"title"}, "rule_0_operator": {"contains"},
		"rule_0_value": {"\r\nfirst\r\nsecond\r\nthird"},
	})
	updated, err := st.SmartShelf(t.Context(), "u1", shelf.ID)
	if status != 303 || err != nil || updated.Name != "Renamed" || updated.Definition != definition {
		t.Fatalf("rename changed multiline filter: status=%d err=%v definition=%q", status, err, updated.Definition)
	}
}
