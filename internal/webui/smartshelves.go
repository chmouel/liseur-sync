package webui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

var smartShelfIcons = []string{"book", "bookmark", "clock", "headphones", "heart", "star", "tag"}

type smartShelfChoice struct {
	Value string
	Label string
}

type smartShelfListItem struct {
	Shelf       store.SmartShelf
	Summary     string
	CanMoveUp   bool
	CanMoveDown bool
}

type smartShelvesView struct {
	Items     []smartShelfListItem
	Notice    string
	Problem   string
	Templates []smartShelfTemplate
}

type smartShelfEditorView struct {
	ID                string
	Name              string
	Icon              string
	Revision          int64
	IsNew             bool
	Advanced          bool
	HasDefinitionJSON bool
	SortField         string
	SortDirection     string
	CurrentDefinition string
	DefinitionJSON    string
	Problem           string
	Fields            []smartShelfChoice
	SortFields        []smartShelfChoice
	Icons             []string
	Operators         []smartShelfChoice
}

type smartShelfTemplate struct {
	ID         string
	Name       string
	Icon       string
	Definition smartshelf.Definition
}

func smartShelfTemplates(now time.Time) []smartShelfTemplate {
	rule := func(field smartshelf.Field, op smartshelf.Operator, value any) smartshelf.Node {
		if op == smartshelf.Empty || op == smartshelf.NotEmpty || value == nil {
			return smartshelf.Node{Field: field, Operator: op}
		}
		raw, _ := json.Marshal(value)
		return smartshelf.Node{Field: field, Operator: op, Value: raw}
	}
	group := func(match smartshelf.Match, nodes ...smartshelf.Node) smartshelf.Group {
		return smartshelf.Group{Match: match, Conditions: nodes}
	}
	definition := func(filter smartshelf.Group, field smartshelf.Field, direction string) smartshelf.Definition {
		return smartshelf.Definition{Version: smartshelf.Version, Filter: filter, Sort: smartshelf.SortOrder{Field: field, Direction: direction}}
	}
	start := time.Date(now.UTC().Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0).Add(-time.Nanosecond)
	return []smartShelfTemplate{
		{ID: "unread", Name: "Unread books", Icon: "book", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldReadingStatus, smartshelf.Equal, "ready_to_read")), smartshelf.FieldDateAdded, "descending")},
		{ID: "recently-added", Name: "Recently added", Icon: "clock", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldDateAdded, smartshelf.WithinLast, 30)), smartshelf.FieldDateAdded, "descending")},
		{ID: "continue-series", Name: "Continue my series", Icon: "bookmark", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldNextUnreadInSeries, smartshelf.Equal, true)), smartshelf.FieldSeriesPosition, "ascending")},
		{ID: "ready-to-listen", Name: "Ready to listen", Icon: "headphones", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldReadingStatus, smartshelf.Equal, "ready_to_read"), rule(smartshelf.FieldAudiobookAvailable, smartshelf.Equal, true)), smartshelf.FieldDateAdded, "descending")},
		{ID: "forgotten", Name: "Forgotten books", Icon: "clock", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldReadingStatus, smartshelf.Equal, "reading"), rule(smartshelf.FieldLastRead, smartshelf.OlderThan, 30)), smartshelf.FieldLastRead, "ascending")},
		{ID: "favourites", Name: "Favourites", Icon: "star", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldPersonalRating, smartshelf.GreaterThan, 7)), smartshelf.FieldPersonalRating, "descending")},
		{ID: "finished-this-year", Name: "Finished this year", Icon: "bookmark", Definition: definition(group(smartshelf.MatchAll, rule(smartshelf.FieldCompletionDate, smartshelf.Between, map[string]any{"min": start, "max": end})), smartshelf.FieldCompletionDate, "descending")},
		{ID: "missing-metadata", Name: "Missing metadata", Icon: "tag", Definition: definition(group(smartshelf.MatchAny,
			rule(smartshelf.FieldTitle, smartshelf.Empty, nil), rule(smartshelf.FieldAuthor, smartshelf.Empty, nil),
			rule(smartshelf.FieldSeries, smartshelf.Empty, nil), rule(smartshelf.FieldHasCover, smartshelf.Equal, false),
			rule(smartshelf.FieldHasDescription, smartshelf.Equal, false), rule(smartshelf.FieldHasISBN, smartshelf.Equal, false)), smartshelf.FieldTitle, "ascending")},
	}
}

func (s *Server) handleSmartShelves(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	shelves, err := s.St.ListSmartShelves(r.Context(), u.ID)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	v := smartShelvesView{
		Notice: r.URL.Query().Get("notice"), Problem: r.URL.Query().Get("problem"),
		Templates: smartShelfTemplates(time.Now()),
	}
	total := activeCount(shelves)
	activeIndex := 0
	for _, shelf := range shelves {
		if shelf.DeletedAt != nil {
			continue
		}
		definition, err := smartshelf.Decode([]byte(shelf.Definition), false)
		summary := "Unsupported filter definition"
		if err == nil {
			summary = smartShelfSummary(definition.Filter)
		}
		v.Items = append(v.Items, smartShelfListItem{
			Shelf: shelf, Summary: summary,
			CanMoveUp: activeIndex > 0, CanMoveDown: activeIndex < total-1,
		})
		activeIndex++
	}
	smartShelvesPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).
		Render(r.Context(), w)
}

func (s *Server) handleNewSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	var selected *smartShelfTemplate
	for _, candidate := range smartShelfTemplates(time.Now()) {
		if candidate.ID == r.URL.Query().Get("template") {
			selected = &candidate
			break
		}
	}
	definition := smartshelf.Definition{
		Version: smartshelf.Version,
		Filter:  smartshelf.Group{Match: smartshelf.MatchAll},
		Sort:    smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"},
	}
	name, icon := "", "book"
	if selected != nil {
		definition, name, icon = selected.Definition, selected.Name, selected.Icon
	}
	s.renderSmartShelfEditor(w, r, a, u, smartShelfEditorView{
		Name: name, Icon: icon, IsNew: true, CurrentDefinition: encodeSmartShelfDefinition(definition),
	})
}

func (s *Server) handleEditSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	shelf, err := s.St.SmartShelf(r.Context(), u.ID, r.PathValue("id"))
	if err != nil || shelf.DeletedAt != nil {
		http.NotFound(w, r)
		return
	}
	if _, err := smartshelf.Decode([]byte(shelf.Definition), false); err != nil {
		http.Error(w, "unsupported smart shelf definition", http.StatusUnprocessableEntity)
		return
	}
	s.renderSmartShelfEditor(w, r, a, u, smartShelfEditorView{
		ID: shelf.ID, Name: shelf.Name, Icon: shelf.Icon, Revision: shelf.Revision,
		CurrentDefinition: shelf.Definition,
	})
}

func (s *Server) renderSmartShelfEditor(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v smartShelfEditorView) {
	if v.Icon == "" {
		v.Icon = "book"
	}
	if v.CurrentDefinition == "" {
		v.CurrentDefinition = encodeSmartShelfDefinition(smartshelf.Definition{
			Version: smartshelf.Version,
			Filter:  smartshelf.Group{Match: smartshelf.MatchAll},
			Sort:    smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"},
		})
	}
	if !v.HasDefinitionJSON {
		v.DefinitionJSON = v.CurrentDefinition
	}
	if definition, err := smartshelf.Decode([]byte(v.CurrentDefinition), false); err == nil {
		v.SortField = string(definition.Sort.Field)
		v.SortDirection = definition.Sort.Direction
	}
	v.SortFields = smartShelfSortChoices()
	v.Fields = smartShelfFieldChoices()
	v.Icons = smartShelfIcons
	v.Operators = smartShelfOperatorChoices()
	if len(v.SortFields) == 0 {
		v.SortFields = smartShelfSortChoices()
	}
	if len(v.Fields) == 0 {
		v.Fields = smartShelfFieldChoices()
	}
	title := "New Smart Shelf"
	if !v.IsNew {
		title = "Edit Smart Shelf"
	}
	smartShelfEditorPage(title, relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).
		Render(r.Context(), w)
}

func (s *Server) handleCreateSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	s.saveSmartShelf(w, r, a, u, true)
}

func (s *Server) handleUpdateSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	s.saveSmartShelf(w, r, a, u, false)
}

func (s *Server) saveSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, creating bool) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	revision, revisionErr := parseShelfRevision(r.FormValue("revision"))
	v := smartShelfEditorView{
		ID: id, Name: r.FormValue("name"), Icon: r.FormValue("icon"), Revision: revision,
		IsNew: creating, CurrentDefinition: r.FormValue("current_definition"),
	}
	if creating {
		v.ID = store.NewID()
		revision = 0
		v.Revision = 0
	}
	v.Advanced = r.FormValue("advanced") == "1"
	v.HasDefinitionJSON = v.Advanced
	if v.Advanced {
		v.DefinitionJSON = r.FormValue("definition_json")
	}
	if revisionErr != nil && !creating {
		v.Problem = "The shelf revision is invalid. Reload this editor before saving."
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	definition, err := definitionFromShelfForm(r, v.CurrentDefinition)
	if err != nil {
		v.Problem = err.Error()
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	v.CurrentDefinition = encodeSmartShelfDefinition(definition)
	if r.FormValue("action") == "add-condition" {
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	name := strings.TrimSpace(v.Name)
	if name == "" || len(name) > 80 || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		v.Problem = "Name must be UTF-8 text between 1 and 80 bytes."
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	if !slices.Contains(smartShelfIcons, v.Icon) {
		v.Problem = "Choose one of the listed icons."
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	shelf := store.SmartShelf{ID: v.ID, Name: name, Icon: v.Icon, Definition: v.CurrentDefinition}
	if creating {
		shelves, err := s.St.ListSmartShelves(r.Context(), u.ID)
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		shelf.DisplayOrder = len(shelves)
	} else {
		if revision <= 0 {
			http.Error(w, "a shelf revision is required", http.StatusBadRequest)
			return
		}
		existing, err := s.St.SmartShelf(r.Context(), u.ID, v.ID)
		if err != nil || existing.DeletedAt != nil {
			http.NotFound(w, r)
			return
		}
		shelf.DisplayOrder = existing.DisplayOrder
	}
	saved, err := s.St.SaveSmartShelf(r.Context(), u.ID, shelf, revision)
	if err != nil {
		v.Problem = smartShelfSaveProblem(err)
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	redirectRel(w, relPrefix(r.URL.Path)+"smart-shelves?notice="+url.QueryEscape("Smart Shelf saved."), http.StatusSeeOther)
	_ = saved
}

func definitionFromShelfForm(r *http.Request, current string) (smartshelf.Definition, error) {
	var definition smartshelf.Definition
	var err error
	if r.FormValue("advanced") == "1" {
		definition, err = smartshelf.Decode([]byte(r.FormValue("definition_json")), false)
	} else {
		definition, err = smartshelf.Decode([]byte(current), false)
		if err == nil {
			field := smartshelf.Field(r.FormValue("field"))
			op := smartshelf.Operator(r.FormValue("operator"))
			if r.FormValue("action") == "add-condition" {
				condition, conditionErr := shelfConditionFromForm(field, op, r.FormValue("value"))
				if conditionErr != nil {
					return smartshelf.Definition{}, conditionErr
				}
				if definition.Filter.Match == smartshelf.MatchAll || len(definition.Filter.Conditions) == 0 {
					definition.Filter.Match = smartshelf.MatchAll
					definition.Filter.Conditions = append(definition.Filter.Conditions, condition)
				} else {
					definition.Filter = smartshelf.Group{
						Match:      smartshelf.MatchAll,
						Conditions: []smartshelf.Node{{Group: &definition.Filter}, condition},
					}
				}
			}
			if sortField := smartshelf.Field(r.FormValue("sort_field")); sortField != "" {
				definition.Sort.Field = sortField
			}
			if direction := r.FormValue("sort_direction"); direction != "" {
				definition.Sort.Direction = direction
			}
		}
	}
	if err != nil {
		return smartshelf.Definition{}, errors.New("Enter a valid version 1 filter definition.")
	}
	if _, err := smartshelf.Compile(definition, false); err != nil {
		return smartshelf.Definition{}, errors.New("The filter has an unsupported field, operator, value or nesting level.")
	}
	return definition, nil
}

func shelfConditionFromForm(field smartshelf.Field, operator smartshelf.Operator, raw string) (smartshelf.Node, error) {
	if operator == smartshelf.Empty || operator == smartshelf.NotEmpty {
		return smartshelf.Node{Field: field, Operator: operator}, nil
	}
	var value any
	trimmed := strings.TrimSpace(raw)
	switch shelfConditionValueKind(field, operator) {
	case "text":
		value = raw
	case "boolean":
		parsed, err := strconv.ParseBool(trimmed)
		if err != nil {
			return smartshelf.Node{}, errors.New("Enter true or false for this condition.")
		}
		value = parsed
	case "number":
		if json.Unmarshal([]byte(trimmed), &value) != nil {
			return smartshelf.Node{}, errors.New("Enter a number or a JSON min/max range.")
		}
	case "date":
		if operator == smartshelf.Between {
			if json.Unmarshal([]byte(trimmed), &value) != nil {
				return smartshelf.Node{}, errors.New("Enter a JSON min/max date range.")
			}
		} else if operator == smartshelf.WithinLast || operator == smartshelf.OlderThan {
			if json.Unmarshal([]byte(trimmed), &value) != nil {
				return smartshelf.Node{}, errors.New("Enter a day count.")
			}
		} else {
			value = raw
		}
	default:
		return smartshelf.Node{}, errors.New("Choose a supported field.")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return smartshelf.Node{}, errors.New("Enter a condition value.")
	}
	return smartshelf.Node{Field: field, Operator: operator, Value: encoded}, nil
}

func shelfConditionValueKind(field smartshelf.Field, operator smartshelf.Operator) string {
	if operator == smartshelf.Between {
		return "number"
	}
	switch field {
	case smartshelf.FieldTitle, smartshelf.FieldAuthor, smartshelf.FieldSeries, smartshelf.FieldPublisher,
		smartshelf.FieldLanguage, smartshelf.FieldGenre, smartshelf.FieldSubject, smartshelf.FieldTags,
		smartshelf.FieldReadingStatus, smartshelf.FieldLibrary, smartshelf.FieldSource:
		return "text"
	case smartshelf.FieldAudiobookAvailable, smartshelf.FieldHasCover, smartshelf.FieldHasDescription,
		smartshelf.FieldHasISBN, smartshelf.FieldDownloadedEbook, smartshelf.FieldDownloadedAudiobook,
		smartshelf.FieldNextUnreadInSeries:
		return "boolean"
	case smartshelf.FieldDateAdded, smartshelf.FieldLastRead, smartshelf.FieldCompletionDate:
		if operator == smartshelf.WithinLast || operator == smartshelf.OlderThan {
			return "number"
		}
		return "date"
	case smartshelf.FieldSeriesPosition, smartshelf.FieldPublicationYear, smartshelf.FieldReadingProgressPercent,
		smartshelf.FieldPersonalRating, smartshelf.FieldPageCount:
		return "number"
	default:
		return ""
	}
}

func (s *Server) handleDeleteSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	shelf, err := s.St.SmartShelf(r.Context(), u.ID, r.PathValue("id"))
	if err != nil || shelf.DeletedAt != nil {
		http.NotFound(w, r)
		return
	}
	revision, err := parseShelfRevision(r.FormValue("revision"))
	if err != nil || revision <= 0 {
		http.Error(w, "a shelf revision is required", http.StatusBadRequest)
		return
	}
	if _, err := s.St.DeleteSmartShelf(r.Context(), u.ID, shelf.ID, revision); err != nil {
		redirectSmartShelvesProblem(w, r, smartShelfSaveProblem(err))
		return
	}
	redirectSmartShelvesNotice(w, r, "Smart Shelf deleted.")
}

func (s *Server) handleDuplicateSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	shelf, err := s.St.SmartShelf(r.Context(), u.ID, r.PathValue("id"))
	if err != nil || shelf.DeletedAt != nil {
		http.NotFound(w, r)
		return
	}
	shelves, err := s.St.ListSmartShelves(r.Context(), u.ID)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	name := truncateShelfName(shelf.Name+" copy", 80)
	copy := store.SmartShelf{ID: store.NewID(), Name: name, Icon: shelf.Icon, Definition: shelf.Definition, DisplayOrder: len(shelves)}
	if _, err := s.St.SaveSmartShelf(r.Context(), u.ID, copy, 0); err != nil {
		redirectSmartShelvesProblem(w, r, smartShelfSaveProblem(err))
		return
	}
	redirectSmartShelvesNotice(w, r, "Smart Shelf duplicated.")
}

func (s *Server) handleMoveSmartShelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	direction := r.FormValue("direction")
	if direction != "up" && direction != "down" {
		http.Error(w, "invalid shelf direction", http.StatusBadRequest)
		return
	}
	shelves, err := s.St.ListSmartShelves(r.Context(), u.ID)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	active := make([]store.SmartShelf, 0, len(shelves))
	for _, shelf := range shelves {
		if shelf.DeletedAt == nil {
			active = append(active, shelf)
		}
	}
	index := slices.IndexFunc(active, func(shelf store.SmartShelf) bool { return shelf.ID == r.PathValue("id") })
	if index < 0 {
		http.NotFound(w, r)
		return
	}
	target := index - 1
	if direction == "down" {
		target = index + 1
	}
	if target < 0 || target >= len(active) {
		redirectSmartShelvesNotice(w, r, "Shelf order unchanged.")
		return
	}
	active[index], active[target] = active[target], active[index]
	ids := make([]string, len(active))
	revisions := make(map[string]int64, len(active))
	for i, shelf := range active {
		ids[i], revisions[shelf.ID] = shelf.ID, shelf.Revision
	}
	if _, err := s.St.ReorderSmartShelves(r.Context(), u.ID, ids, revisions); err != nil {
		redirectSmartShelvesProblem(w, r, smartShelfSaveProblem(err))
		return
	}
	redirectSmartShelvesNotice(w, r, "Shelf order updated.")
}

func smartShelfSaveProblem(err error) string {
	switch {
	case errors.Is(err, store.ErrStaleRevision):
		return "This shelf changed in another session. Reload it before saving."
	case errors.Is(err, store.ErrInvalidTransition):
		return "A deleted shelf ID cannot be reused."
	case errors.Is(err, store.ErrInvalidInput):
		return "The shelf could not be saved because its data is invalid."
	default:
		return "The shelf could not be saved. Try again."
	}
}

func redirectSmartShelvesNotice(w http.ResponseWriter, r *http.Request, notice string) {
	redirectRel(w, relPrefix(r.URL.Path)+"smart-shelves?notice="+url.QueryEscape(notice), http.StatusSeeOther)
}

func redirectSmartShelvesProblem(w http.ResponseWriter, r *http.Request, problem string) {
	redirectRel(w, relPrefix(r.URL.Path)+"smart-shelves?problem="+url.QueryEscape(problem), http.StatusSeeOther)
}

func smartShelfSummary(group smartshelf.Group) string {
	if len(group.Conditions) == 0 {
		return "All books"
	}
	parts := make([]string, 0, len(group.Conditions))
	for _, condition := range group.Conditions {
		if condition.Group != nil {
			parts = append(parts, "("+smartShelfSummary(*condition.Group)+")")
			continue
		}
		field := smartShelfFieldLabel(condition.Field)
		operator := smartShelfOperatorLabel(condition.Operator)
		value := ""
		if len(condition.Value) > 0 {
			var decoded any
			if json.Unmarshal(condition.Value, &decoded) == nil && decoded != nil {
				value = fmt.Sprint(decoded)
			}
		}
		part := field + " " + operator
		if value != "" {
			part += " " + value
		}
		parts = append(parts, part)
	}
	separator := " and "
	if group.Match == smartshelf.MatchAny {
		separator = " or "
	}
	return strings.Join(parts, separator)
}

func smartShelfFieldLabel(field smartshelf.Field) string {
	labels := map[smartshelf.Field]string{
		smartshelf.FieldTitle: "Title", smartshelf.FieldAuthor: "Author", smartshelf.FieldSeries: "Series",
		smartshelf.FieldSeriesPosition: "Series position", smartshelf.FieldPublisher: "Publisher",
		smartshelf.FieldLanguage: "Language", smartshelf.FieldGenre: "Genre", smartshelf.FieldSubject: "Subject",
		smartshelf.FieldTags: "Tags", smartshelf.FieldPublicationYear: "Publication year",
		smartshelf.FieldReadingStatus: "Reading status", smartshelf.FieldReadingProgressPercent: "Reading progress",
		smartshelf.FieldPersonalRating: "Personal rating", smartshelf.FieldDateAdded: "Date added",
		smartshelf.FieldLastRead: "Last read", smartshelf.FieldCompletionDate: "Completion date",
		smartshelf.FieldAudiobookAvailable: "Audiobook", smartshelf.FieldPageCount: "Page count",
		smartshelf.FieldHasCover: "Cover", smartshelf.FieldHasDescription: "Description", smartshelf.FieldHasISBN: "ISBN",
		smartshelf.FieldLibrary: "Library", smartshelf.FieldSource: "Source",
		smartshelf.FieldNextUnreadInSeries: "Next unread in series",
	}
	if field == smartshelf.FieldDownloadedEbook || field == smartshelf.FieldDownloadedAudiobook {
		return string(field) + " (this device)"
	}
	if label := labels[field]; label != "" {
		return label
	}
	return string(field)
}

func smartShelfOperatorLabel(operator smartshelf.Operator) string {
	labels := map[smartshelf.Operator]string{
		smartshelf.Equal: "is", smartshelf.Contains: "contains", smartshelf.Excludes: "does not contain",
		smartshelf.GreaterThan: "is greater than", smartshelf.LessThan: "is less than",
		smartshelf.Between: "is between", smartshelf.Empty: "is empty", smartshelf.NotEmpty: "is not empty",
		smartshelf.WithinLast: "within last days", smartshelf.OlderThan: "older than days",
	}
	return labels[operator]
}

func smartShelfFieldChoices() []smartShelfChoice {
	fields := []smartshelf.Field{
		smartshelf.FieldTitle, smartshelf.FieldAuthor, smartshelf.FieldSeries, smartshelf.FieldSeriesPosition,
		smartshelf.FieldPublisher, smartshelf.FieldLanguage, smartshelf.FieldGenre, smartshelf.FieldSubject,
		smartshelf.FieldTags, smartshelf.FieldPublicationYear, smartshelf.FieldReadingStatus,
		smartshelf.FieldReadingProgressPercent, smartshelf.FieldPersonalRating, smartshelf.FieldDateAdded,
		smartshelf.FieldLastRead, smartshelf.FieldCompletionDate, smartshelf.FieldAudiobookAvailable,
		smartshelf.FieldHasCover, smartshelf.FieldHasDescription, smartshelf.FieldHasISBN,
		smartshelf.FieldLibrary, smartshelf.FieldSource, smartshelf.FieldNextUnreadInSeries,
	}
	choices := make([]smartShelfChoice, len(fields))
	for i, field := range fields {
		choices[i] = smartShelfChoice{Value: string(field), Label: smartShelfFieldLabel(field)}
	}
	return choices
}

func smartShelfSortChoices() []smartShelfChoice {
	fields := []smartshelf.Field{
		smartshelf.FieldTitle, smartshelf.FieldAuthor, smartshelf.FieldSeries, smartshelf.FieldSeriesPosition,
		smartshelf.FieldPublicationYear, smartshelf.FieldReadingStatus, smartshelf.FieldPersonalRating,
		smartshelf.FieldDateAdded, smartshelf.FieldLastRead, smartshelf.FieldCompletionDate,
		smartshelf.FieldPageCount, smartshelf.FieldLibrary, smartshelf.FieldSource,
	}
	choices := make([]smartShelfChoice, len(fields))
	for i, field := range fields {
		choices[i] = smartShelfChoice{Value: string(field), Label: smartShelfFieldLabel(field)}
	}
	return choices
}

func smartShelfOperatorChoices() []smartShelfChoice {
	operators := []smartshelf.Operator{smartshelf.Equal, smartshelf.Contains, smartshelf.Excludes,
		smartshelf.GreaterThan, smartshelf.LessThan, smartshelf.Between, smartshelf.Empty,
		smartshelf.NotEmpty, smartshelf.WithinLast, smartshelf.OlderThan}
	choices := make([]smartShelfChoice, len(operators))
	for i, operator := range operators {
		choices[i] = smartShelfChoice{Value: string(operator), Label: smartShelfOperatorLabel(operator)}
	}
	return choices
}

func encodeSmartShelfDefinition(definition smartshelf.Definition) string {
	encoded, err := json.MarshalIndent(definition, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func activeCount(shelves []store.SmartShelf) int {
	count := 0
	for _, shelf := range shelves {
		if shelf.DeletedAt == nil {
			count++
		}
	}
	return count
}

func parseShelfRevision(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return 0, store.ErrInvalidInput
	}
	return parsed, nil
}

func truncateShelfName(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	value = value[:maxBytes]
	for !utf8.ValidString(value) {
		value = value[:len(value)-1]
	}
	return value
}

func smartShelfFormAction(prefix string, v smartShelfEditorView) string {
	if v.IsNew {
		return prefix + "smart-shelves"
	}
	return prefix + "smart-shelves/" + url.PathEscape(v.ID)
}

func smartShelfIconGlyph(icon string) string {
	glyphs := map[string]string{
		"book": "▤", "bookmark": "◆", "clock": "◷", "headphones": "♫",
		"heart": "♥", "star": "★", "tag": "◇",
	}
	if glyph := glyphs[icon]; glyph != "" {
		return glyph
	}
	return "▤"
}
