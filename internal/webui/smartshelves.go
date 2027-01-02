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

	"github.com/chmouel/liseur-sync/internal/api"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

var smartShelfIcons = []smartShelfIconChoice{
	{Value: "book", Label: "Book", Icon: "Pages"},
	{Value: "bookmark", Label: "Bookmark", Icon: "Bookmark"},
	{Value: "clock", Label: "Clock", Icon: "Minutes"},
	{Value: "headphones", Label: "Headphones", Icon: "Audiobookshelf"},
	{Value: "heart", Label: "Heart", Icon: "Heart"},
	{Value: "star", Label: "Star", Icon: "Star"},
	{Value: "tag", Label: "Tag", Icon: "Tag"},
	{Value: "library", Label: "Library", Icon: "Library"},
	{Value: "finished", Label: "Finished", Icon: "Finished"},
	{Value: "paused", Label: "Paused", Icon: "Paused"},
	{Value: "streak", Label: "Streak", Icon: "Streak"},
	{Value: "calendar", Label: "Calendar", Icon: "Calendar"},
	{Value: "sessions", Label: "Sessions", Icon: "Sessions"},
	{Value: "pace", Label: "Pace", Icon: "Pace"},
	{Value: "offline", Label: "Offline", Icon: "Offline"},
	{Value: "folders", Label: "Folders", Icon: "Folders"},
}

type smartShelfIconChoice struct {
	Value string
	Label string
	Icon  string
}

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
	PreviewCount      *int
	PreviewBooks      []smartShelfPreviewBook
	PreviewProblem    string
	SortField         string
	SortDirection     string
	Filter            smartshelf.Group
	Submitted         url.Values
	CurrentDefinition string
	DefinitionJSON    string
	Problem           string
	Fields            []smartShelfChoice
	SortFields        []smartShelfChoice
	Icons             []smartShelfIconChoice
	Operators         []smartShelfChoice
}

type smartShelfPreviewBook struct {
	ID     string
	Title  string
	Author string
}

type smartShelfBrowseView struct {
	Shelf          store.SmartShelf
	Summary        string
	Count          int
	Rows           []LibraryRow
	Entries        []LibraryEntry
	View           string
	GroupSeries    bool
	SortField      string
	SortDirection  string
	SortFields     []smartShelfChoice
	Fields         []smartShelfChoice
	Operators      []smartShelfChoice
	FilterField    string
	FilterOperator string
	FilterValue    string
	Offset         int
	PreviousURL    string
	NextURL        string
	Problem        string
	Notice         string
	Back           string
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
		Filter:  smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{}},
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

const smartShelfWebPageSize = 30
const smartShelfPreviewLimit = 12
const smartShelfWebMaxOffset = 100_000

func (s *Server) handleSmartShelfBooks(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	shelf, err := s.St.SmartShelf(r.Context(), u.ID, r.PathValue("id"))
	if err != nil || shelf.DeletedAt != nil {
		http.NotFound(w, r)
		return
	}
	saved, err := smartshelf.Decode([]byte(shelf.Definition), false)
	if err != nil {
		http.Error(w, "unsupported smart shelf definition", http.StatusUnprocessableEntity)
		return
	}
	browseProblem := ""
	definition, err := smartShelfBrowseDefinition(saved, r)
	if err != nil {
		definition = saved
		browseProblem = "Temporary filter or sorting is invalid."
	}
	offset, err := parseShelfRevision(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") == "" {
		offset, err = 0, nil
	}
	if err != nil || offset > smartShelfWebMaxOffset {
		http.Error(w, "invalid shelf page", http.StatusBadRequest)
		return
	}
	if s.SmartShelfMatcher == nil {
		http.Error(w, "Smart Shelf browsing is unavailable", http.StatusServiceUnavailable)
		return
	}
	count, matches, err := s.SmartShelfMatcher.MatchSmartShelf(
		r.Context(), u.ID, definition, int(offset), smartShelfWebPageSize)
	if err != nil {
		if errors.Is(err, api.ErrSmartShelfUnavailable) {
			http.Error(w, "unsupported smart shelf condition", http.StatusUnprocessableEntity)
		} else {
			http.Error(w, "could not load Smart Shelf", http.StatusInternalServerError)
		}
		return
	}
	src, err := s.librarySource(r, u, LibraryView{})
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	rows := make([]LibraryRow, 0, len(matches))
	folderByBook := make(map[string]string, len(matches))
	for _, match := range matches {
		book := match.Catalog
		folderByBook[match.ID] = book.FolderID
		row := LibraryRow{
			BookID: match.ID, Title: match.Title, Author: match.Author,
			Added: book.CreatedAt.In(src.loc).Format("Jan 2, 2006"), addedAt: book.CreatedAt,
			Status: reading.Status(match.ReadingStatus), HasAudio: match.AudiobookPresent,
			CanGet: book.Status == store.BookActive, CanRead: bookReadable(book),
		}
		if match.ProgressPercent != nil {
			progress := *match.ProgressPercent / 100
			row.Progression = &progress
		}
		if match.LastRead != nil {
			row.LastActive = match.LastRead.In(src.loc).Format("Jan 2")
			row.lastActiveAt = match.LastRead.Unix()
		}
		if work, ok := src.byBook[match.ID]; ok {
			row.WorkID, row.Pending = work.Work.ID, work.Pending
			if work.LastActive != nil {
				row.LastActive = work.LastActive.In(src.loc).Format("Jan 2")
				row.lastActiveAt = work.LastActive.Unix()
			}
		}
		rows = append(rows, row)
	}
	view := readPrefs(r)
	values := r.URL.Query()
	current := smartShelfBrowseURL(shelf.ID, values, int(offset))
	var nextURL, previousURL string
	if next := int(offset) + len(matches); next < count && next <= smartShelfWebMaxOffset {
		nextURL = smartShelfBrowseURL(shelf.ID, values, next)
	}
	if offset > 0 {
		previous := max(0, int(offset)-smartShelfWebPageSize)
		previousURL = smartShelfBrowseURL(shelf.ID, values, previous)
	}
	result := smartShelfBrowseView{
		Shelf: shelf, Summary: smartShelfSummary(definition.Filter), Count: count, Rows: rows,
		View: view.View, GroupSeries: view.GroupSeries, SortField: string(definition.Sort.Field),
		SortDirection: definition.Sort.Direction, SortFields: smartShelfSortChoices(),
		Fields: smartShelfFieldChoices(), Operators: smartShelfOperatorChoices(),
		FilterField: r.URL.Query().Get("filter_field"), FilterOperator: r.URL.Query().Get("filter_operator"),
		FilterValue: r.URL.Query().Get("filter_value"), Offset: int(offset),
		PreviousURL: previousURL, NextURL: nextURL, Back: current,
		Notice: r.URL.Query().Get("notice"), Problem: browseProblem,
	}
	if result.FilterField != "" && result.FilterOperator == "" {
		result.FilterOperator = string(smartshelf.Equal)
	}
	if view.View == viewGrid && view.GroupSeries {
		result.Entries, err = s.smartShelfEntries(r, u.ID, rows, folderByBook, src.readings, src.byBook, src.loc)
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
	}
	smartShelfBooksPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), result).
		Render(r.Context(), w)
}

func smartShelfBrowseDefinition(saved smartshelf.Definition, r *http.Request) (smartshelf.Definition, error) {
	definition := saved
	if field := r.URL.Query().Get("sort_field"); field != "" {
		definition.Sort.Field = smartshelf.Field(field)
	}
	if direction := r.URL.Query().Get("sort_direction"); direction != "" {
		definition.Sort.Direction = direction
	}
	field := smartshelf.Field(r.URL.Query().Get("filter_field"))
	if field != "" {
		operator := smartshelf.Operator(r.URL.Query().Get("filter_operator"))
		if operator == "" {
			operator = smartshelf.Equal
		}
		condition, err := shelfConditionFromForm(field, operator, r.URL.Query().Get("filter_value"))
		if err != nil {
			return smartshelf.Definition{}, err
		}
		definition = addSmartShelfCondition(definition, condition)
	}
	if _, err := smartshelf.Compile(definition, false); err != nil {
		return smartshelf.Definition{}, errors.New("invalid temporary sort or filter")
	}
	return definition, nil
}

func addSmartShelfCondition(definition smartshelf.Definition, condition smartshelf.Node) smartshelf.Definition {
	if definition.Filter.Match == smartshelf.MatchAll {
		definition.Filter.Match = smartshelf.MatchAll
		definition.Filter.Conditions = append(definition.Filter.Conditions, condition)
		return definition
	}
	original := definition.Filter
	definition.Filter = smartshelf.Group{
		Match:      smartshelf.MatchAll,
		Conditions: []smartshelf.Node{{Group: &original}, condition},
	}
	return definition
}

func smartShelfBrowseURL(id string, values url.Values, offset int) string {
	query := make(url.Values, len(values)+1)
	for key, entries := range values {
		if key == "offset" {
			continue
		}
		query[key] = append([]string(nil), entries...)
	}
	if offset > 0 {
		query.Set("offset", strconv.Itoa(offset))
	}
	base := "smart-shelves/" + url.PathEscape(id)
	if len(query) == 0 {
		return base
	}
	return base + "?" + query.Encode()
}

func (s *Server) smartShelfEntries(
	r *http.Request,
	userID string,
	rows []LibraryRow,
	folderByBook map[string]string,
	readings map[string]store.WorkReading,
	byBook map[string]store.WorkSummary,
	loc *time.Location,
) ([]LibraryEntry, error) {
	matched := make(map[string]LibraryRow, len(rows))
	byFolder := make(map[string][]LibraryRow)
	for _, row := range rows {
		matched[row.BookID] = row
		byFolder[folderByBook[row.BookID]] = append(byFolder[folderByBook[row.BookID]], row)
	}
	groups := make(map[string]*LibrarySeries)
	groupBookIDs := make(map[string]map[string]bool)
	bookGroup := make(map[string]string, len(rows))
	for folderID, seeds := range byFolder {
		_, byVolume, err := s.librarySeriesForRows(r, userID, folderID, filterAll, seeds, readings, byBook, loc)
		if err != nil {
			return nil, err
		}
		for _, seed := range seeds {
			group := byVolume[seed.BookID]
			if group == nil {
				continue
			}
			merged := groups[group.ID]
			if merged == nil {
				merged = &LibrarySeries{ID: group.ID, Name: group.Name}
				groups[group.ID] = merged
				groupBookIDs[group.ID] = make(map[string]bool)
			}
			for _, volume := range group.Volumes {
				row, ok := matched[volume.Row.BookID]
				if !ok || groupBookIDs[group.ID][volume.Row.BookID] {
					continue
				}
				volume.Row = row
				merged.Volumes = append(merged.Volumes, volume)
				groupBookIDs[group.ID][row.BookID] = true
				bookGroup[row.BookID] = group.ID
			}
		}
	}
	seen := map[string]bool{}
	entries := make([]LibraryEntry, 0, len(rows))
	for _, row := range rows {
		group := groups[bookGroup[row.BookID]]
		if group == nil || seen[group.ID] {
			if group == nil {
				entries = append(entries, LibraryEntry{Row: &row})
			}
			continue
		}
		seen[group.ID] = true
		if len(group.Volumes) < 2 {
			entries = append(entries, LibraryEntry{Row: &row})
			continue
		}
		seriesCopy := *group
		seriesCopy.FinishedCount, seriesCopy.StartedCount, seriesCopy.Complete = 0, 0, false
		seriesCopy.LastActiveAt, seriesCopy.AddedAt = 0, 0
		seriesCopy.BackBookIDs = nil
		finalizeLibrarySeries(&seriesCopy, "", filterAll)
		seriesCopy.Author = commonSeriesAuthor(seriesCopy.Volumes)
		entries = append(entries, LibraryEntry{Series: &seriesCopy})
	}
	return entries, nil
}

func (s *Server) renderSmartShelfEditor(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v smartShelfEditorView) {
	if v.Icon == "" {
		v.Icon = "book"
	}
	if v.CurrentDefinition == "" {
		v.CurrentDefinition = encodeSmartShelfDefinition(smartshelf.Definition{
			Version: smartshelf.Version,
			Filter:  smartshelf.Group{Match: smartshelf.MatchAll, Conditions: []smartshelf.Node{}},
			Sort:    smartshelf.SortOrder{Field: smartshelf.FieldDateAdded, Direction: "descending"},
		})
	}
	if !v.HasDefinitionJSON {
		v.DefinitionJSON = v.CurrentDefinition
	}
	if definition, err := smartshelf.Decode([]byte(v.CurrentDefinition), false); err == nil {
		v.Filter = definition.Filter
		v.SortField = string(definition.Sort.Field)
		v.SortDirection = definition.Sort.Direction
	}
	if v.Problem != "" && !v.Advanced {
		v.Submitted = r.PostForm
		v.SortField = v.formValue("sort_field", v.SortField)
		v.SortDirection = v.formValue("sort_direction", v.SortDirection)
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
	if r.FormValue("action") == "preview" {
		if s.SmartShelfMatcher == nil {
			v.PreviewProblem = "Preview is unavailable on this server."
		} else if count, matches, err := s.SmartShelfMatcher.MatchSmartShelf(r.Context(), u.ID, definition, 0, smartShelfPreviewLimit); err != nil {
			v.PreviewProblem = "This filter cannot be evaluated by the server."
		} else {
			v.PreviewCount = &count
			v.PreviewBooks = make([]smartShelfPreviewBook, 0, len(matches))
			for _, match := range matches {
				v.PreviewBooks = append(v.PreviewBooks, smartShelfPreviewBook{
					ID: match.ID, Title: match.Title, Author: match.Author,
				})
			}
		}
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	name := strings.TrimSpace(v.Name)
	if name == "" || len(name) > 80 || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		v.Problem = "Name must be UTF-8 text between 1 and 80 bytes."
		s.renderSmartShelfEditor(w, r, a, u, v)
		return
	}
	if !slices.ContainsFunc(smartShelfIcons, func(icon smartShelfIconChoice) bool { return icon.Value == v.Icon }) {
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
			if err := updateShelfConditions(r, definition.Filter, "rule_"); err != nil {
				return smartshelf.Definition{}, err
			}
			field := smartshelf.Field(r.FormValue("field"))
			op := smartshelf.Operator(r.FormValue("operator"))
			if r.FormValue("action") == "add-condition" {
				condition, conditionErr := shelfConditionFromForm(field, op, r.FormValue("value"))
				if conditionErr != nil {
					return smartshelf.Definition{}, conditionErr
				}
				if definition.Filter.Match == smartshelf.MatchAll {
					definition.Filter.Match = smartshelf.MatchAll
					definition.Filter.Conditions = append(definition.Filter.Conditions, condition)
				} else {
					original := definition.Filter
					definition.Filter = smartshelf.Group{
						Match:      smartshelf.MatchAll,
						Conditions: []smartshelf.Node{{Group: &original}, condition},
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
		return smartshelf.Definition{}, errors.New("enter a valid version 1 filter definition")
	}
	if _, err := smartshelf.Compile(definition, false); err != nil {
		return smartshelf.Definition{}, errors.New("the filter has an unsupported field, operator, value or nesting level")
	}
	encoded, err := json.Marshal(definition)
	if err != nil || len(encoded) > smartshelf.MaxJSONBytes {
		return smartshelf.Definition{}, errors.New("the filter definition exceeds the 32 KiB limit")
	}
	return definition, nil
}

func (v smartShelfEditorView) formValue(name, fallback string) string {
	if v.Submitted.Has(name) {
		return v.Submitted.Get(name)
	}
	return fallback
}

// HTML forms submit textarea line breaks as CRLF, regardless of the stored convention.
func shelfLineEndings(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

func shelfInputValue(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return string(raw)
}

func shelfRangeValues(raw json.RawMessage) map[string]json.RawMessage {
	var bounds map[string]json.RawMessage
	_ = json.Unmarshal(raw, &bounds)
	return bounds
}

func updateShelfConditions(r *http.Request, group smartshelf.Group, prefix string) error {
	for i, node := range group.Conditions {
		key := prefix + strconv.Itoa(i) + "_"
		if node.Group != nil {
			if err := updateShelfConditions(r, *node.Group, key); err != nil {
				return err
			}
			continue
		}
		if !r.Form.Has(key + "field") {
			continue
		}
		field := smartshelf.Field(r.FormValue(key + "field"))
		op := smartshelf.Operator(r.FormValue(key + "operator"))
		value := r.FormValue(key + "value")
		if node.Operator == smartshelf.Between && op == smartshelf.Between {
			bounds := map[string]string{"min": value, "max": r.FormValue(key + "max")}
			if shelfConditionValueKind(field, smartshelf.Equal) == "date" {
				raw, _ := json.Marshal(bounds)
				value = string(raw)
			} else {
				raw, err := json.Marshal(map[string]json.Number{"min": json.Number(value), "max": json.Number(bounds["max"])})
				if err != nil || value == "" || bounds["max"] == "" {
					return errors.New("enter a minimum and maximum number")
				}
				value = string(raw)
			}
		}
		if field == node.Field && op == node.Operator && shelfLineEndings(value) == shelfLineEndings(shelfInputValue(node.Value)) {
			continue
		}
		edited, err := shelfConditionFromForm(field, op, value)
		if err != nil {
			return err
		}
		group.Conditions[i] = edited
	}
	return nil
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
			return smartshelf.Node{}, errors.New("enter true or false for this condition")
		}
		value = parsed
	case "number":
		if json.Unmarshal([]byte(trimmed), &value) != nil {
			return smartshelf.Node{}, errors.New("enter a number or a JSON min/max range")
		}
	case "date":
		switch operator {
		case smartshelf.Between:
			if json.Unmarshal([]byte(trimmed), &value) != nil {
				return smartshelf.Node{}, errors.New("enter a JSON min/max date range")
			}
		case smartshelf.WithinLast, smartshelf.OlderThan:
			if json.Unmarshal([]byte(trimmed), &value) != nil {
				return smartshelf.Node{}, errors.New("enter a day count")
			}
		default:
			value = raw
		}
	default:
		return smartshelf.Node{}, errors.New("choose a supported field")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return smartshelf.Node{}, errors.New("enter a condition value")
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
	duplicate := store.SmartShelf{ID: store.NewID(), Name: name, Icon: shelf.Icon, Definition: shelf.Definition, DisplayOrder: len(shelves)}
	if _, err := s.St.SaveSmartShelf(r.Context(), u.ID, duplicate, 0); err != nil {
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
		if group.Match == smartshelf.MatchAny {
			return "No books"
		}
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
		smartshelf.FieldLibrary, smartshelf.FieldSource,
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
	encoded, err := json.Marshal(definition)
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

func smartShelfIconName(icon string) string {
	for _, choice := range smartShelfIcons {
		if choice.Value == icon {
			return choice.Icon
		}
	}
	return "Pages"
}
