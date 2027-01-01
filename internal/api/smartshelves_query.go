package api

import (
	"container/heap"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/cover"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

const smartShelfBatchSize = 400
const maxSmartShelfOffset = 100_000

var errSmartShelfUnavailable = errors.New("smart shelf uses metadata not stored by this server")

// ErrSmartShelfUnavailable means a syntactically valid definition asks for
// catalog metadata this server does not collect.
var ErrSmartShelfUnavailable = errSmartShelfUnavailable

type smartShelfPreviewRequest struct {
	Definition json.RawMessage `json:"definition"`
	Offset     int             `json:"offset"`
	Limit      *int            `json:"limit"`
}

type smartShelfMatchedBook struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	Author           string            `json:"author,omitempty"`
	Series           string            `json:"series,omitempty"`
	SeriesPosition   *float64          `json:"series_position,omitempty"`
	ReadingStatus    string            `json:"reading_status"`
	ProgressPercent  *float64          `json:"reading_progress_percent,omitempty"`
	PersonalRating   *int              `json:"personal_rating,omitempty"`
	DateAdded        time.Time         `json:"date_added"`
	LastRead         *time.Time        `json:"last_read,omitempty"`
	CompletionDate   *time.Time        `json:"completion_date,omitempty"`
	AudiobookPresent bool              `json:"audiobook_available"`
	HasCover         bool              `json:"has_cover"`
	HasDescription   bool              `json:"has_description"`
	HasISBN          bool              `json:"has_isbn"`
	Library          string            `json:"library,omitempty"`
	Catalog          store.CatalogBook `json:"-"`
}

// SmartShelfMatchedBook is a matching library row with its catalog record
// attached for server-side callers such as the web library. Catalog is
// excluded from the REST representation.
type SmartShelfMatchedBook = smartShelfMatchedBook

type smartShelfCandidate struct {
	book      smartShelfMatchedBook
	sortValue any
}

type shelfSeriesCandidate struct {
	bookID    string
	position  *float64
	createdAt time.Time
	status    reading.Status
}

func availableSmartShelfFields(definition smartshelf.Definition) error {
	if definition.Sort.Field == smartshelf.FieldPageCount || definition.Sort.Field == smartshelf.FieldSource {
		return errSmartShelfUnavailable
	}
	var check func(smartshelf.Group) error
	check = func(group smartshelf.Group) error {
		for _, node := range group.Conditions {
			if node.Group != nil {
				if err := check(*node.Group); err != nil {
					return err
				}
				continue
			}
			if node.Field == smartshelf.FieldPageCount || node.Field == smartshelf.FieldSource {
				return errSmartShelfUnavailable
			}
		}
		return nil
	}
	return check(definition.Filter)
}

func smartShelfReadingMaps(ctx context.Context, st store.Store, userID string) (
	map[string]string, map[string]store.WorkReading, map[string]map[string]string, error,
) {
	links, err := st.WorkBookLinks(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}
	bookToWork := make(map[string]string)
	for workID, link := range links {
		if link.BookID != "" {
			bookToWork[link.BookID] = workID
		}
		for _, id := range link.OtherBookIDs {
			bookToWork[id] = workID
		}
	}
	readings, err := st.WorkReadings(ctx, userID, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	evaluations, err := st.ReadEvaluations(ctx, userID)
	return bookToWork, readings, evaluations, err
}

func readStatusForBook(bookID string, bookToWork map[string]string, readings map[string]store.WorkReading) (reading.Status, store.WorkReading, string) {
	workID := bookToWork[bookID]
	state, ok := readings[workID]
	if !ok {
		return reading.StatusReadyToRead, store.WorkReading{}, workID
	}
	return state.Resolve(), state, workID
}

func walkSmartShelfBooks(
	ctx context.Context,
	st store.Store,
	userID string,
	visit func([]store.CatalogBook, store.CatalogBookRelations) error,
) error {
	var before *store.CatalogBookCursor
	for {
		books, err := st.ListRecentLibraryBooks(ctx, userID, before, smartShelfBatchSize)
		if err != nil {
			return err
		}
		if len(books) == 0 {
			return nil
		}
		ids := make([]string, len(books))
		for i, book := range books {
			ids[i] = book.ID
		}
		relations, err := st.CatalogBookRelationsForBooks(ctx, userID, ids)
		if err != nil {
			return err
		}
		if err := visit(books, relations); err != nil {
			return err
		}
		last := books[len(books)-1]
		before = &store.CatalogBookCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		if len(books) < smartShelfBatchSize {
			return nil
		}
	}
}

func nextUnreadSeriesBooks(
	ctx context.Context,
	st store.Store,
	userID string,
	bookToWork map[string]string,
	readings map[string]store.WorkReading,
) (map[string]bool, error) {
	series := map[string][]shelfSeriesCandidate{}
	err := walkSmartShelfBooks(ctx, st, userID, func(books []store.CatalogBook, rel store.CatalogBookRelations) error {
		for _, book := range books {
			memberships := rel.Series[book.ID]
			if len(memberships) == 0 {
				continue
			}
			status, _, _ := readStatusForBook(book.ID, bookToWork, readings)
			for _, membership := range memberships {
				if membership.SeriesID == "" {
					continue
				}
				series[membership.SeriesID] = append(series[membership.SeriesID], shelfSeriesCandidate{
					bookID: book.ID, position: membership.Position, createdAt: book.CreatedAt, status: status,
				})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, volumes := range series {
		started := false
		var latestStarted *float64
		for _, volume := range volumes {
			switch volume.status {
			case reading.StatusReading, reading.StatusPaused, reading.StatusDidNotFinish, reading.StatusFinished:
				started = true
				if volume.position != nil && (latestStarted == nil || *volume.position > *latestStarted) {
					position := *volume.position
					latestStarted = &position
				}
			}
		}
		if !started {
			continue
		}
		sort.Slice(volumes, func(i, j int) bool {
			left, right := volumes[i], volumes[j]
			if left.position == nil || right.position == nil {
				if left.position == nil && right.position != nil {
					return false
				}
				if left.position != nil && right.position == nil {
					return true
				}
			} else if *left.position != *right.position {
				return *left.position < *right.position
			}
			if !left.createdAt.Equal(right.createdAt) {
				return left.createdAt.Before(right.createdAt)
			}
			return left.bookID < right.bookID
		})
		for _, volume := range volumes {
			if volume.status != reading.StatusReadyToRead && volume.status != reading.StatusUnread && volume.status != reading.StatusWantToRead {
				continue
			}
			if latestStarted != nil && (volume.position == nil || *volume.position <= *latestStarted) {
				continue
			}
			out[volume.bookID] = true
			break
		}
	}
	return out, nil
}

func shelfFacts(
	book store.CatalogBook,
	rel store.CatalogBookRelations,
	bookToWork map[string]string,
	readings map[string]store.WorkReading,
	evaluations map[string]map[string]string,
	nextUnread map[string]bool,
	personal map[string]string,
	hasCover bool,
) (smartshelf.Facts, smartShelfMatchedBook) {
	status, state, workID := readStatusForBook(book.ID, bookToWork, readings)
	authors := make([]string, 0, len(rel.Contributors[book.ID]))
	for _, contributor := range rel.Contributors[book.ID] {
		if contributor.Role == store.ContributorRoleAuthor && strings.TrimSpace(contributor.Name) != "" {
			authors = append(authors, contributor.Name)
		}
	}
	seriesNames := make([]string, 0, len(rel.Series[book.ID]))
	var position *float64
	for i, membership := range rel.Series[book.ID] {
		seriesNames = append(seriesNames, membership.Name)
		if i == 0 {
			position = membership.Position
		}
	}
	facts := smartshelf.Facts{
		smartshelf.FieldTitle:              book.Title,
		smartshelf.FieldAuthor:             authors,
		smartshelf.FieldSeries:             seriesNames,
		smartshelf.FieldPublisher:          book.Publisher,
		smartshelf.FieldLanguage:           rel.Languages[book.ID],
		smartshelf.FieldSubject:            rel.Tags[book.ID],
		smartshelf.FieldGenre:              store.OverrideList(personal["genres"]),
		smartshelf.FieldTags:               rel.Tags[book.ID],
		smartshelf.FieldReadingStatus:      string(status),
		smartshelf.FieldAudiobookAvailable: rel.AudiobookAvailable[book.ID],
		smartshelf.FieldHasCover:           hasCover,
		smartshelf.FieldHasDescription:     strings.TrimSpace(book.Description) != "",
		smartshelf.FieldHasISBN:            hasISBN(rel.Identifiers[book.ID]),
		smartshelf.FieldLibrary:            rel.Libraries[book.ID],
		smartshelf.FieldDateAdded:          book.CreatedAt,
		smartshelf.FieldNextUnreadInSeries: nextUnread[book.ID],
	}
	if position != nil {
		facts[smartshelf.FieldSeriesPosition] = *position
	}
	if year, ok := publicationYear(book.PublishedDate); ok {
		facts[smartshelf.FieldPublicationYear] = year
	}
	if state.HasPosition {
		percent := state.Progression * 100
		facts[smartshelf.FieldReadingProgressPercent] = percent
	}
	rating, _ := strconv.Atoi(evaluations[workID]["rating"])
	if rating >= 2 && rating <= 10 {
		facts[smartshelf.FieldPersonalRating] = float64(rating)
	}
	lastRead := state.PositionAt
	if !lastRead.IsZero() {
		facts[smartshelf.FieldLastRead] = lastRead
	}
	var completion *time.Time
	if status == reading.StatusFinished {
		finished := state.PositionAt
		if state.Choice == store.ReadingStatusFinished {
			finished = state.ChoiceAt
		}
		if !finished.IsZero() {
			facts[smartshelf.FieldCompletionDate] = finished
			completion = &finished
		}
	}
	var percent *float64
	if state.HasPosition {
		value := state.Progression * 100
		percent = &value
	}
	var ratingPtr *int
	if rating >= 2 && rating <= 10 {
		value := rating
		ratingPtr = &value
	}
	bookView := smartShelfMatchedBook{
		ID: book.ID, Title: book.Title, Author: strings.Join(authors, ", "),
		ReadingStatus: string(status), ProgressPercent: percent, PersonalRating: ratingPtr,
		DateAdded: book.CreatedAt, AudiobookPresent: rel.AudiobookAvailable[book.ID],
		Catalog:        book,
		HasCover:       hasCover,
		HasDescription: strings.TrimSpace(book.Description) != "", HasISBN: hasISBN(rel.Identifiers[book.ID]),
		Library: rel.Libraries[book.ID], CompletionDate: completion,
	}
	if len(seriesNames) > 0 {
		bookView.Series = seriesNames[0]
		bookView.SeriesPosition = position
	}
	if !lastRead.IsZero() {
		bookView.LastRead = &lastRead
	}
	return facts, bookView
}

func hasISBN(ids []store.BookIdentifier) bool {
	for _, id := range ids {
		if strings.EqualFold(id.Scheme, "isbn") || strings.HasPrefix(strings.ToLower(id.Value), "urn:isbn:") {
			return strings.TrimSpace(id.Value) != ""
		}
	}
	return false
}

func publicationYear(value string) (float64, bool) {
	if len(value) < 4 {
		return 0, false
	}
	year, err := strconv.Atoi(value[:4])
	return float64(year), err == nil && year > 0 && year <= 9999
}

func compareSmartShelfValues(a, b any) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	switch left := a.(type) {
	case string:
		right, _ := b.(string)
		return strings.Compare(strings.ToLower(left), strings.ToLower(right))
	case float64:
		right, _ := b.(float64)
		if left < right {
			return -1
		}
		if left > right {
			return 1
		}
		return 0
	case time.Time:
		right, _ := b.(time.Time)
		if left.Before(right) {
			return -1
		}
		if left.After(right) {
			return 1
		}
		return 0
	case bool:
		right, _ := b.(bool)
		if left == right {
			return 0
		}
		if !left {
			return -1
		}
		return 1
	case []string:
		right, _ := b.([]string)
		return strings.Compare(strings.ToLower(strings.Join(left, "\x00")), strings.ToLower(strings.Join(right, "\x00")))
	default:
		return 0
	}
}

func smartShelfValueMissing(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case []string:
		return len(typed) == 0
	default:
		return false
	}
}

func smartShelfLess(a, b smartShelfCandidate, definition smartshelf.Definition) bool {
	aMissing, bMissing := smartShelfValueMissing(a.sortValue), smartShelfValueMissing(b.sortValue)
	if aMissing != bMissing {
		return !aMissing
	}
	order := compareSmartShelfValues(a.sortValue, b.sortValue)
	if order != 0 {
		if definition.Sort.Direction == "descending" {
			return order > 0
		}
		return order < 0
	}
	return a.book.ID < b.book.ID
}

func smartShelfUsesField(group smartshelf.Group, field smartshelf.Field) bool {
	for _, node := range group.Conditions {
		if node.Group != nil {
			if smartShelfUsesField(*node.Group, field) {
				return true
			}
			continue
		}
		if node.Field == field {
			return true
		}
	}
	return false
}

type smartShelfCandidateHeap struct {
	items      []smartShelfCandidate
	definition smartshelf.Definition
}

func (h smartShelfCandidateHeap) Len() int { return len(h.items) }

// heap.Interface keeps the worst retained result at its root.
func (h smartShelfCandidateHeap) Less(i, j int) bool {
	return smartShelfLess(h.items[j], h.items[i], h.definition)
}

func (h smartShelfCandidateHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }

func (h *smartShelfCandidateHeap) Push(value any) {
	h.items = append(h.items, value.(smartShelfCandidate))
}

func (h *smartShelfCandidateHeap) Pop() any {
	last := len(h.items) - 1
	value := h.items[last]
	h.items[last] = smartShelfCandidate{}
	h.items = h.items[:last]
	return value
}

func retainSmartShelfCandidate(top *smartShelfCandidateHeap, candidate smartShelfCandidate, capacity int) {
	if top.Len() < capacity {
		heap.Push(top, candidate)
		return
	}
	if smartShelfLess(candidate, top.items[0], top.definition) {
		top.items[0] = candidate
		heap.Fix(top, 0)
	}
}

func (s *Server) matchSmartShelf(
	ctx context.Context,
	userID string,
	definition smartshelf.Definition,
	offset int,
	limit int,
	includePersonalMetadata bool,
) (int, []smartShelfMatchedBook, error) {
	if err := availableSmartShelfFields(definition); err != nil {
		return 0, nil, err
	}
	bookToWork, readings, evaluations, err := smartShelfReadingMaps(ctx, s.St, userID)
	if err != nil {
		return 0, nil, err
	}
	nextUnread := map[string]bool{}
	if smartShelfUsesField(definition.Filter, smartshelf.FieldNextUnreadInSeries) {
		nextUnread, err = nextUnreadSeriesBooks(ctx, s.St, userID, bookToWork, readings)
		if err != nil {
			return 0, nil, err
		}
	}
	evaluator, err := smartshelf.Compile(definition, false)
	if err != nil {
		return 0, nil, err
	}
	useCover := definition.Sort.Field == smartshelf.FieldHasCover ||
		smartShelfUsesField(definition.Filter, smartshelf.FieldHasCover)
	count := 0
	now := time.Now().UTC()
	capacity := offset + limit
	top := &smartShelfCandidateHeap{
		items:      make([]smartShelfCandidate, 0, min(capacity, smartShelfBatchSize)),
		definition: definition,
	}
	err = walkSmartShelfBooks(ctx, s.St, userID, func(books []store.CatalogBook, rel store.CatalogBookRelations) error {
		ids := make([]string, len(books))
		for i := range books {
			ids[i] = books[i].ID
		}
		var overrides map[string]map[string]string
		if includePersonalMetadata {
			overrides, err = s.St.CatalogMetadataForBooks(ctx, userID, ids)
			if err != nil {
				return err
			}
		}
		for i := range books {
			book := books[i]
			var personal map[string]string
			if includePersonalMetadata {
				personal, err = store.ApplyMetadataOverrides(&book, &rel, overrides[book.ID])
				if err != nil {
					return err
				}
			}
			hasCover := false
			if useCover {
				hasCover, err = s.smartShelfHasCover(ctx, book)
				if err != nil {
					return err
				}
			}
			facts, view := shelfFacts(book, rel, bookToWork, readings, evaluations, nextUnread, personal, hasCover)
			if !evaluator.Matches(facts, now) {
				continue
			}
			count++
			retainSmartShelfCandidate(top, smartShelfCandidate{book: view, sortValue: facts[definition.Sort.Field]}, capacity)
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	sort.Slice(top.items, func(i, j int) bool {
		return smartShelfLess(top.items[i], top.items[j], definition)
	})
	end := min(len(top.items), offset+limit)
	if offset >= end {
		return count, []smartShelfMatchedBook{}, nil
	}
	page := make([]smartShelfMatchedBook, end-offset)
	for i, candidate := range top.items[offset:end] {
		page[i] = candidate.book
	}
	if !useCover {
		for i := range page {
			hasCover, err := s.smartShelfHasCover(ctx, page[i].Catalog)
			if err != nil {
				return 0, nil, err
			}
			page[i].HasCover = hasCover
		}
	}
	return count, page, nil
}

func (s *Server) smartShelfHasCover(ctx context.Context, book store.CatalogBook) (bool, error) {
	if s.Files == nil {
		return false, errSmartShelfUnavailable
	}
	_, _, err := s.renderCover(ctx, book, cover.SizeIcon)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, epub.ErrNoCover) || errors.Is(err, cover.ErrUnsupported) ||
		isValidationFailure(err) || errors.Is(err, content.ErrStageMissing) ||
		errors.Is(err, content.ErrRootMissing) || errors.Is(err, content.ErrUnsafePath) {
		return false, nil
	}
	return false, err
}

// MatchSmartShelf applies the portable definition to one account's visible
// library and returns the exact count plus a stable page. WebUI calls this
// same evaluator as the versioned API so it does not maintain a second filter.
func (s *Server) MatchSmartShelf(
	ctx context.Context,
	userID string,
	definition smartshelf.Definition,
	offset int,
	limit int,
) (int, []SmartShelfMatchedBook, error) {
	return s.matchSmartShelf(ctx, userID, definition, offset, limit, true)
}

func parseSmartShelfPage(r *http.Request) (int, int, bool) {
	offset := 0
	limit := 50
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return 0, 0, false
		}
		offset = parsed
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return 0, 0, false
		}
		limit = parsed
	}
	return offset, limit, offset >= 0 && offset <= maxSmartShelfOffset && limit >= 1 && limit <= 100
}
