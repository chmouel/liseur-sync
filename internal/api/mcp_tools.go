package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/buildinfo"
	"github.com/chmouel/liseur-sync/internal/insights"
	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

// mcpService holds what the assistant tools share (ADR-0069). Every
// tool reads through the store with the token's own user ID, so folder
// grants and per-user isolation are the same checks the native API
// makes. No tool output carries a file path, a
// download URL or a credential.
type mcpService struct {
	s         *Server
	texts     *BookTextCache
	undo      undoHistory
	online    *http.Client
	lookups   *auth.RateLimiter
	downloads *auth.RateLimiter
	budget    *textBudget
	perCall   int
	now       func() time.Time
}

func (s *Server) newMCPService() *mcpService {
	texts := s.BookTexts
	if texts == nil {
		texts = NewBookTextCache(0)
	}
	return &mcpService{
		s:         s,
		texts:     texts,
		online:    publicBookClient(),
		lookups:   auth.NewRateLimiter(1, time.Second),
		downloads: auth.NewRateLimiter(20, time.Minute),
		budget:    newTextBudget(s.Cfg.MCP.TextBytesPerHour),
		perCall:   s.Cfg.MCP.TextBytesPerCall,
		now:       time.Now,
	}
}

// mcpHandler is POST /mcp behind the bearer check: a per-grant request
// limit, then the protocol handler.
func (s *Server) mcpHandler() http.Handler {
	svc := s.newMCPService()
	scopes := func(ctx context.Context) []string {
		a, _ := oauth.AccessFrom(ctx)
		return a.Scopes
	}
	tools := svc.tools()
	server := mcp.New(buildinfo.Get().Short(), s.Cfg.MCP.PublicURL, scopes, tools)
	audio := mcp.New(buildinfo.Get().Short(), s.Cfg.MCP.PublicURL, scopes, append(tools, svc.audioTools()...))
	limiter := s.MCPLimiter
	if limiter == nil {
		limiter = auth.NewRateLimiter(120, time.Minute)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, _ := oauth.AccessFrom(r.Context())
		if !limiter.Allow("mcp:" + a.GrantID) {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "too many requests")
			return
		}
		if service := s.Audiobookshelf.Current(); service != nil && service.Cfg.Enabled {
			audio.ServeHTTP(w, r)
			return
		}
		server.ServeHTTP(w, r)
	})
}

func mcpUser(ctx context.Context) string {
	a, _ := oauth.AccessFrom(ctx)
	return a.UserID
}

// Schema helpers. Tool descriptions and schemas are static strings:
// nothing a book or a folder says ever reaches them.
func objectSchema(props map[string]any, required ...string) map[string]any {
	out := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func strProp(desc string, maxLen int) map[string]any {
	return map[string]any{"type": "string", "description": desc, "maxLength": maxLen}
}

func intProp(desc string, lo, hi int) map[string]any {
	return map[string]any{"type": "integer", "description": desc, "minimum": lo, "maximum": hi}
}

func numProp(desc string, lo, hi float64) map[string]any {
	return map[string]any{"type": "number", "description": desc, "minimum": lo, "maximum": hi}
}

func enumProp(desc string, values ...string) map[string]any {
	return map[string]any{"type": "string", "description": desc, "enum": values}
}

const maxIDLen = 128

var mcpStatuses = []reading.Status{
	reading.StatusReading, reading.StatusFinished, reading.StatusPaused, reading.StatusWantToRead,
	reading.StatusDidNotFinish, reading.StatusUnread, reading.StatusReadyToRead,
}

func requireID(name, v string) error {
	if v == "" || len(v) > maxIDLen || !utf8.ValidString(v) {
		return mcp.Errorf("%s is required", name)
	}
	return nil
}

func limitOr(v, def, hi int) (int, error) {
	if v == 0 {
		return def, nil
	}
	if v < 1 || v > hi {
		return 0, mcp.Errorf("limit must be between 1 and %d", hi)
	}
	return v, nil
}

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

func (m *mcpService) tools() []mcp.Tool {
	tools := []mcp.Tool{
		{
			Name: "search_library", Title: "Search the library", Scope: oauth.ScopeLibrary,
			Description: "Quickly find book IDs by catalog title, author, series or subject. With mcp:library-write, private titles and authors also match. Use list_library for filters or pagination.",
			InputSchema: objectSchema(map[string]any{
				"query": strProp("Words to look for.", 200),
				"limit": intProp("Maximum books (default 10). If truncated, narrow the query or raise the limit.", 1, 50),
			}, "query"),
			Call: m.searchLibrary,
		},
		{
			Name: "get_book", Title: "Get a book", Scope: oauth.ScopeLibrary,
			Description: "Get one book's metadata, including contributors, series, subjects and description. With mcp:reading, also returns the linked work_id, status and progress when available.",
			InputSchema: objectSchema(map[string]any{"book_id": strProp("Book ID from search_library.", maxIDLen)}, "book_id"),
			Call:        m.getBook,
		},
		{
			Name: "list_series", Title: "List series", Scope: oauth.ScopeLibrary,
			Description: "Browse series and book counts, or supply series_id to see its books in order. Both views support pagination.",
			InputSchema: objectSchema(map[string]any{
				"series_id": strProp("List books in this series.", maxIDLen),
				"cursor":    strProp("next_cursor from a previous call.", 512),
				"limit":     intProp("Most entries to return (default 50).", 1, 200),
			}),
			Call: m.listSeries,
		},
		{
			Name: "get_reading_status", Title: "Get reading status", Scope: oauth.ScopeReading,
			Description: "Check one work's status, progress and recent positions. Ratings and reviews require mcp:reading-write. Omit work_id to list works by recent activity, optionally filtered by status.",
			InputSchema: objectSchema(map[string]any{
				"work_id": strProp("Work ID from a reading list or linked book.", maxIDLen),
				"status": enumProp("Filter the list when work_id is omitted.",
					string(reading.StatusReading), string(reading.StatusFinished), string(reading.StatusPaused),
					string(reading.StatusWantToRead), string(reading.StatusDidNotFinish), string(reading.StatusUnread),
					string(reading.StatusReadyToRead)),
				"limit": intProp("Most works to return (default 50).", 1, 500),
			}),
			Call: m.getReadingStatus,
		},
		{
			Name: "list_currently_reading", Title: "List books in progress", Scope: oauth.ScopeReading,
			Description: "Find books in progress, most recently read first. Returns progress and available book IDs. Use get_reading_status for other statuses or position history.",
			InputSchema: objectSchema(map[string]any{"limit": intProp("Most works to return (default 20).", 1, 100)}),
			Call:        m.listCurrentlyReading,
		},
		{
			Name: "list_annotations", Title: "List highlights, notes and bookmarks", Scope: oauth.ScopeReading,
			Description: "Review highlights, notes and bookmarks for one work in reading order. With mcp:text, pass annotation_id to read_at for context.",
			InputSchema: objectSchema(map[string]any{
				"work_id": strProp("The work.", maxIDLen),
				"kind":    enumProp("Only this kind.", string(store.AnnotationHighlight), string(store.AnnotationNote), string(store.AnnotationBookmark)),
				"cursor":  strProp("next_cursor from a previous call.", 32),
				"limit":   intProp("Most annotations to return (default 100).", 1, 500),
			}, "work_id"),
			Call: m.listAnnotations,
		},
		{
			Name: "get_stats_summary", Title: "Reading statistics summary", Scope: oauth.ScopeInsights,
			Description: "Get overall reading time, pages, sessions, streak and speed across all works in the reader's timezone. Choose a relative range or inclusive dates.",
			InputSchema: objectSchema(map[string]any{
				"range": strProp("Last N days, e.g. 7d (default 30d), or all.", 8),
				"from":  strProp("First day (YYYY-MM-DD), e.g. 2026-01-01. Pair with to instead of range.", 10),
				"to":    strProp("Last day, YYYY-MM-DD.", 10),
			}),
			Call: m.statsSummary,
		},
		{
			Name: "get_work_stats", Title: "Statistics for one work", Scope: oauth.ScopeInsights,
			Description: "Compare reading time, pages and sessions by work or supply work_id for just one. Progress and estimated time remaining require mcp:reading.",
			InputSchema: objectSchema(map[string]any{
				"work_id": strProp("Omit to include every work read in the range.", maxIDLen),
				"range":   strProp("Last N days, e.g. 7d, or all (default).", 8),
			}),
			Call: m.workStats,
		},
		{
			Name: "get_reading_calendar", Title: "Reading calendar", Scope: oauth.ScopeInsights,
			Description: "See daily reading activity between two dates (inclusive, up to 400 days). Returns minutes, pages and sessions for active days only.",
			InputSchema: objectSchema(map[string]any{
				"from": strProp("First day, YYYY-MM-DD.", 10),
				"to":   strProp("Last day, YYYY-MM-DD.", 10),
			}, "from", "to"),
			Call: m.calendar,
		},
		{
			Name: "list_vocabulary", Title: "List vocabulary", Scope: oauth.ScopeVocabulary,
			Description: "Review saved words, definitions, notes and example sentences. Follow next_cursor even when a filtered page is empty.",
			InputSchema: objectSchema(map[string]any{
				"work_id":  strProp("Only words met in this work.", maxIDLen),
				"language": strProp("BCP 47 language tag, e.g. en-GB.", 35),
				"cursor":   strProp("next_cursor from a previous call.", 32),
				"limit":    intProp("Most words to return (default 100).", 1, 500),
			}),
			Call: m.listVocabulary,
		},
	}
	tools = append(tools, m.libraryTools()...)
	tools = append(tools, m.smartShelfTools()...)
	tools = append(tools, m.seriesTool(false), m.seriesTool(true), m.metadataTool(), m.vocabularyTool())
	tools = append(tools, m.coverTools()...)
	tools = append(tools, m.readingTools()...)
	return append(tools, m.textTools()...)
}

// mcpErr turns a store miss into something the model can act on and
// lets everything else through as an internal error.
func mcpErr(err error, what string) error {
	if errors.Is(err, store.ErrNotFound) {
		return mcp.Errorf("%s not found", what)
	}
	if errors.Is(err, store.ErrInvalidInput) {
		return mcp.Errorf("invalid %s", what)
	}
	return err
}

// mcpBook is the book shape assistants see: what the book is, never
// where it lives or how to fetch it.
func mcpBook(b store.CatalogBook, rel libraryRelations) map[string]any {
	out := map[string]any{"book_id": b.ID, "folder_id": b.FolderID, "title": b.Title, "media_type": b.MediaType, "format": bookFormat(b)}
	if isbn := bookISBN(rel.Identifiers[b.ID]); isbn != "" {
		out["isbn"] = isbn
	}
	for k, v := range map[string]string{
		"subtitle": b.Subtitle, "publisher": b.Publisher, "published_date": b.PublishedDate,
	} {
		if v != "" {
			out[k] = v
		}
	}
	if b.Description != "" {
		out["description"] = clip(b.Description, 2000)
	}
	contributors := []map[string]any{}
	for _, c := range rel.Contributors[b.ID] {
		contributors = append(contributors, map[string]any{"name": c.Name, "role": c.Role})
	}
	out["contributors"] = contributors
	series := []map[string]any{}
	for _, s := range rel.Series[b.ID] {
		entry := map[string]any{"series_id": s.SeriesID, "name": s.Name, "source": s.Source}
		if s.Position != nil {
			entry["position"] = *s.Position
		}
		series = append(series, entry)
	}
	out["series"] = series
	if tags := rel.Tags[b.ID]; len(tags) > 0 {
		out["subjects"] = tags
	}
	if langs := rel.Languages[b.ID]; len(langs) > 0 {
		out["languages"] = langs
	}
	if b.Status != store.BookActive {
		out["available"] = false
	}
	for _, field := range []string{"genres", "collections"} {
		if names := store.OverrideList(rel.personal[b.ID][field]); len(names) > 0 {
			out[field] = names
		}
	}
	return out
}

func (m *mcpService) books(ctx context.Context, userID string, list []store.CatalogBook) ([]map[string]any, error) {
	rel, err := m.libraryRelations(ctx, userID, list)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(list))
	for _, b := range list {
		out = append(out, mcpBook(b, rel))
	}
	return out, nil
}

func (m *mcpService) searchLibrary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	in.Query = strings.TrimSpace(in.Query)
	if in.Query == "" || len(in.Query) > maxSearchTextBytes {
		return nil, mcp.Errorf("query must be 1 to %d bytes", maxSearchTextBytes)
	}
	limit, err := limitOr(in.Limit, 10, 50)
	if err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	access, _ := oauth.AccessFrom(ctx)
	personal := oauth.HasScope(access, oauth.ScopeLibraryWrite)
	var found []store.CatalogBook
	seen := map[string]bool{}
	truncated := false
	after := ""
	for {
		folders, err := m.s.St.ListFolders(ctx, userID, after, 100)
		if err != nil {
			return nil, err
		}
		for _, f := range folders {
			res, err := m.s.St.SearchCatalogBooks(ctx, store.SearchQuery{
				FolderID: f.ID, UserID: userID, Text: in.Query, Limit: limit, Personal: personal,
			})
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
			truncated = truncated || res.Truncated
			for _, b := range res.Books {
				if !seen[b.ID] {
					seen[b.ID] = true
					found = append(found, b)
				}
			}
			if len(found) > limit {
				truncated = true
			}
			if truncated && len(found) >= limit {
				break
			}
		}
		if truncated && len(found) >= limit || len(folders) < 100 {
			break
		}
		after = store.FolderCursor(folders[len(folders)-1])
	}
	if len(found) > limit {
		found, truncated = found[:limit], true
	}
	books, err := m.books(ctx, userID, found)
	if err != nil {
		return nil, err
	}
	return map[string]any{"books": books, "truncated": truncated}, nil
}

func (m *mcpService) getBook(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		BookID string `json:"book_id"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := requireID("book_id", in.BookID); err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	b, err := m.s.St.CatalogBookByID(ctx, userID, in.BookID)
	if err != nil {
		return nil, mcpErr(err, "book")
	}
	list, err := m.books(ctx, userID, []store.CatalogBook{b})
	if err != nil {
		return nil, err
	}
	out := list[0]
	// The reader's own link is reading state; only a grant that may read
	// reading state learns it.
	if a, _ := oauth.AccessFrom(ctx); oauth.HasScope(a, oauth.ScopeReading) {
		if workID, err := m.readerWork(ctx, userID, b); err == nil {
			out["work_id"] = workID
			if readings, err := m.s.St.WorkReadings(ctx, userID, []string{workID}); err == nil {
				if r, ok := readings[workID]; ok {
					out["reading_status"] = string(r.Resolve())
					if r.HasPosition {
						out["progression"] = r.Progression
					}
				}
			}
		}
	}
	return out, nil
}

func (m *mcpService) listSeries(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		SeriesID string `json:"series_id"`
		Cursor   string `json:"cursor"`
		Limit    int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 50, 200)
	if err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	if in.SeriesID == "" {
		list, err := m.s.St.ListCatalogEntities(ctx, userID, store.EntitySeries, in.Cursor, limit)
		if err != nil {
			return nil, mcpErr(err, "cursor")
		}
		series := []map[string]any{}
		for _, e := range list {
			series = append(series, map[string]any{"series_id": e.ID, "name": e.Name, "book_count": e.BookCount})
		}
		out := map[string]any{"series": series}
		if len(list) == limit {
			out["next_cursor"] = list[len(list)-1].NormalizedName
		}
		return out, nil
	}
	if err := requireID("series_id", in.SeriesID); err != nil {
		return nil, err
	}
	entity, err := m.s.St.CatalogEntityByID(ctx, userID, in.SeriesID, store.EntitySeries)
	if err != nil {
		return nil, mcpErr(err, "series")
	}
	var after *store.CatalogBookCursor
	if in.Cursor != "" {
		if after, err = decodeCatalogCursor(in.Cursor); err != nil {
			return nil, mcp.Errorf("invalid cursor")
		}
	}
	list, next, err := m.s.St.ListBooksByEntity(ctx, userID, in.SeriesID, store.EntitySeries, after, limit)
	if err != nil {
		return nil, mcpErr(err, "series")
	}
	books, err := m.books(ctx, userID, list)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"series_id": entity.ID, "name": entity.Name, "books": books}
	if next != nil {
		out["next_cursor"] = encodeCatalogCursor(*next)
	}
	return out, nil
}

// workEntry describes a work for a reading-status listing, with the
// catalog books the reader can open its text through.
func (m *mcpService) workEntry(ctx context.Context, userID string, w store.WorkSummary, r store.WorkReading) map[string]any {
	out := map[string]any{"work_id": w.Work.ID, "title": w.Work.Title, "status": string(r.Resolve())}
	if w.Work.Author != "" {
		out["author"] = w.Work.Author
	}
	if w.Progression != nil {
		out["progression"] = *w.Progression
	}
	if w.LastActive != nil {
		out["last_read_at"] = rfc3339(*w.LastActive)
	}
	if ids, err := m.s.St.WorkBookIDs(ctx, userID, w.Work.ID); err == nil {
		visible := []string{}
		for _, id := range ids {
			if _, err := m.s.St.CatalogBookByID(ctx, userID, id); err == nil {
				visible = append(visible, id)
			}
		}
		out["book_ids"] = visible
	}
	return out
}

func (m *mcpService) works(ctx context.Context, userID string) ([]store.WorkSummary, map[string]store.WorkReading, error) {
	list, err := m.s.St.ListWorks(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	readings, err := m.s.St.WorkReadings(ctx, userID, nil)
	if err != nil {
		return nil, nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i].LastActive, list[j].LastActive
		switch {
		case a == nil:
			return false
		case b == nil:
			return true
		}
		return a.After(*b)
	})
	return list, readings, nil
}

func (m *mcpService) getReadingStatus(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		WorkID string `json:"work_id"`
		Status string `json:"status"`
		Limit  int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 50, 500)
	if err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	if in.WorkID != "" {
		if err := requireID("work_id", in.WorkID); err != nil {
			return nil, err
		}
		summary, err := m.s.St.WorkSummaryByID(ctx, userID, in.WorkID)
		if err != nil {
			return nil, mcpErr(err, "work")
		}
		w := summary.Work
		readings, err := m.s.St.WorkReadings(ctx, userID, []string{w.ID})
		if err != nil {
			return nil, err
		}
		snap, err := m.s.St.PositionSnapshot(ctx, userID, w.ID, 10)
		if err != nil {
			return nil, err
		}
		out := m.workEntry(ctx, userID, summary, readings[w.ID])
		a, _ := oauth.AccessFrom(ctx)
		if oauth.HasScope(a, oauth.ScopeReadingWrite) {
			fields, err := m.s.St.ReadEvaluation(ctx, userID, w.ID)
			if err != nil {
				return nil, err
			}
			for _, f := range fields {
				out[f.Field] = json.RawMessage(f.Value)
			}
		}
		furthest := 0.0
		for _, o := range snap.Furthest {
			furthest = max(furthest, o.Progression)
		}
		out["furthest_progression"] = furthest
		recent := []map[string]any{}
		for _, o := range snap.Ops {
			recent = append(recent, map[string]any{"progression": o.Progression, "at": rfc3339(o.ClientTS), "device_id": o.DeviceID})
		}
		out["recent_positions"] = recent
		return out, nil
	}
	if in.Status != "" && !slices.Contains(mcpStatuses, reading.Status(in.Status)) {
		return nil, mcp.Errorf("unknown status")
	}
	list, readings, err := m.works(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	more := false
	for _, w := range list {
		r := readings[w.Work.ID]
		if in.Status != "" && string(r.Resolve()) != in.Status {
			continue
		}
		if len(out) == limit {
			more = true
			break
		}
		out = append(out, m.workEntry(ctx, userID, w, r))
	}
	return map[string]any{"works": out, "truncated": more}, nil
}

func (m *mcpService) listCurrentlyReading(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Limit int `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 20, 100)
	if err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	list, readings, err := m.works(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, w := range list {
		r := readings[w.Work.ID]
		if r.Resolve() != reading.StatusReading {
			continue
		}
		out = append(out, m.workEntry(ctx, userID, w, r))
		if len(out) == limit {
			break
		}
	}
	return map[string]any{"works": out}, nil
}

func offsetCursor(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, mcp.Errorf("invalid cursor")
	}
	return n, nil
}

func (m *mcpService) listAnnotations(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		WorkID string `json:"work_id"`
		Kind   string `json:"kind"`
		Cursor string `json:"cursor"`
		Limit  int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := requireID("work_id", in.WorkID); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 100, 500)
	if err != nil {
		return nil, err
	}
	skip, err := offsetCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	userID := mcpUser(ctx)
	if _, err := m.s.St.WorkByID(ctx, userID, in.WorkID); err != nil {
		return nil, mcpErr(err, "work")
	}
	list, err := m.s.St.WorkAnnotations(ctx, userID, in.WorkID)
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(a store.Annotation) bool {
		return a.Deleted() || (in.Kind != "" && string(a.Kind) != in.Kind)
	})
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i].Progression, list[j].Progression
		switch {
		case a == nil:
			return false
		case b == nil:
			return true
		}
		return *a < *b
	})
	out := []map[string]any{}
	for i := skip; i < len(list) && len(out) < limit; i++ {
		a := list[i]
		entry := map[string]any{"annotation_id": a.ID, "revision": a.Rev, "kind": string(a.Kind), "updated_at": rfc3339(a.UpdatedAt)}
		if a.Excerpt != "" {
			entry["excerpt"] = clip(a.Excerpt, 2000)
		}
		if a.Body != "" {
			entry["note"] = clip(a.Body, 4000)
		}
		if a.Color != "" {
			entry["color"] = a.Color
		}
		if a.Progression != nil {
			entry["progression"] = *a.Progression
		}
		out = append(out, entry)
	}
	answer := map[string]any{"work_id": in.WorkID, "annotations": out}
	if skip+len(out) < len(list) {
		answer["next_cursor"] = strconv.Itoa(skip + len(out))
	}
	return answer, nil
}

func (m *mcpService) insightsFor(ctx context.Context) (store.StatsSnapshot, *time.Location, error) {
	snap, err := m.s.St.StatisticsSnapshot(ctx, mcpUser(ctx), nil)
	if err != nil {
		return snap, nil, err
	}
	loc, err := time.LoadLocation(snap.Timezone)
	if err != nil {
		return snap, nil, err
	}
	return snap, loc, nil
}

func validRange(v string) error {
	if v == "" || v == insights.UnboundedRange {
		return nil
	}
	if n, err := strconv.Atoi(strings.TrimSuffix(v, "d")); err != nil || !strings.HasSuffix(v, "d") || n < 1 || n > insights.MaxRangeDays {
		return mcp.Errorf("range must look like \"30d\" or be \"all\"")
	}
	return nil
}

func validDay(name, v string) error {
	if _, err := time.Parse(insights.DayFormat, v); err != nil {
		return mcp.Errorf("%s must be a date as YYYY-MM-DD", name)
	}
	return nil
}

func (m *mcpService) statsSummary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Range string `json:"range"`
		From  string `json:"from"`
		To    string `json:"to"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := validRange(in.Range); err != nil {
		return nil, err
	}
	if (in.From == "") != (in.To == "") {
		return nil, mcp.Errorf("from and to go together")
	}
	if in.From != "" {
		if err := errors.Join(validDay("from", in.From), validDay("to", in.To)); err != nil {
			return nil, mcp.Errorf("from and to must be dates as YYYY-MM-DD")
		}
		if in.From > in.To {
			return nil, mcp.Errorf("from must be on or before to")
		}
	}
	now := m.now()
	snap, loc, err := m.insightsFor(ctx)
	if err != nil {
		return nil, err
	}
	win := insights.ParseWindow(in.From, in.To, in.Range, insights.DefaultSummaryRange, loc, now)
	res, err := insights.Build(snap, win, now)
	if err != nil {
		return nil, err
	}
	sum := res.Summary
	out := map[string]any{
		"total_active_minutes": sum.TotalActiveMinutes, "total_pages": sum.TotalPages,
		"sessions": sum.Sessions, "streak_days": sum.StreakDays,
		"speed_progression_per_hour": sum.SpeedProgPerHour, "first_activity_day": res.FirstActivityDay,
		"timezone": snap.Timezone,
	}
	describe(win, out)
	return out, nil
}

type mcpWorkStats struct {
	insights.Work
	CurrentProgression *float64        `json:"current_progression,omitempty"`
	Status             *reading.Status `json:"status,omitempty"`
	ETASeconds         **float64       `json:"eta_seconds,omitempty"`
	CoversNarrative    *bool           `json:"covers_narrative,omitempty"`
}

func scopedWorkStats(work insights.Work, readingAllowed bool) mcpWorkStats {
	out := mcpWorkStats{Work: work}
	if readingAllowed {
		out.CurrentProgression = &work.CurrentProgression
		out.Status = &work.Status
		out.ETASeconds = &work.ETASeconds
		out.CoversNarrative = &work.CoversNarrative
	}
	return out
}

func (m *mcpService) workStats(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		WorkID string `json:"work_id"`
		Range  string `json:"range"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := validRange(in.Range); err != nil {
		return nil, err
	}
	now := m.now()
	snap, loc, err := m.insightsFor(ctx)
	if err != nil {
		return nil, err
	}
	win := insights.ParseWindow("", "", in.Range, "", loc, now)
	res, err := insights.Build(snap, win, now)
	if err != nil {
		return nil, err
	}
	access, _ := oauth.AccessFrom(ctx)
	readingAllowed := oauth.HasScope(access, oauth.ScopeReading)
	if in.WorkID == "" {
		works := make([]mcpWorkStats, 0, len(res.Works))
		for _, work := range res.Works {
			works = append(works, scopedWorkStats(work, readingAllowed))
		}
		out := map[string]any{"works": works, "timezone": snap.Timezone}
		describe(win, out)
		return out, nil
	}
	w, ok := res.ByWork[in.WorkID]
	if !ok {
		return nil, mcp.Errorf("no statistics for that work in this range")
	}
	return scopedWorkStats(w, readingAllowed), nil
}

const maxMCPCalendarDays = 400

func (m *mcpService) calendar(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	from, errFrom := time.Parse(insights.DayFormat, in.From)
	to, errTo := time.Parse(insights.DayFormat, in.To)
	if errFrom != nil || errTo != nil || to.Before(from) {
		return nil, mcp.Errorf("from and to must be dates as YYYY-MM-DD, from first")
	}
	now := m.now()
	snap, loc, err := m.insightsFor(ctx)
	if err != nil {
		return nil, err
	}
	win := insights.DayWindow(from, to, loc)
	if win.Days() > maxMCPCalendarDays {
		return nil, mcp.Errorf("at most %d days at a time", maxMCPCalendarDays)
	}
	res, err := insights.Build(snap, win, now)
	if err != nil {
		return nil, err
	}
	days := []insights.Day{}
	for _, d := range res.Days {
		if d.Minutes > 0 || d.Pages > 0 || d.Sessions > 0 {
			days = append(days, d)
		}
	}
	out := map[string]any{"from": in.From, "to": in.To, "days": days}
	describeSnapshot(snap, out)
	return out, nil
}

func (m *mcpService) listVocabulary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		WorkID   string `json:"work_id"`
		Language string `json:"language"`
		Cursor   string `json:"cursor"`
		Limit    int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 100, 500)
	if err != nil {
		return nil, err
	}
	var since int64
	if in.Cursor != "" {
		if since, err = strconv.ParseInt(in.Cursor, 10, 64); err != nil || since < 0 {
			return nil, mcp.Errorf("invalid cursor")
		}
	}
	userID := mcpUser(ctx)
	out := []map[string]any{}
	for pages, scanned := 0, 0; pages < 32 && scanned < 500 && len(out) < limit; pages++ {
		page, err := m.s.St.VocabularyChanges(ctx, userID, since, min(limit-len(out), 500-scanned), 1<<20)
		if err != nil {
			return nil, err
		}
		scanned += len(page.Words) + len(page.Reviews)
		for _, w := range page.Words {
			if w.Deleted() || (in.Language != "" && !strings.EqualFold(w.Language, in.Language)) {
				continue
			}
			entry := map[string]any{"word": w.Word, "language": w.Language, "normalized": w.Normalized, "revision": w.Rev, "generation": w.Generation, "added_at": rfc3339(w.AddedAt)}
			if w.Definition != nil && *w.Definition != "" {
				entry["definition"] = clip(*w.Definition, 2000)
			}
			if w.Notes != "" {
				entry["notes"] = clip(w.Notes, 2000)
			}
			occurrences := []map[string]any{}
			matched := in.WorkID == ""
			for _, o := range w.Occurrences {
				if o.WorkID != nil && *o.WorkID == in.WorkID {
					matched = true
				}
				oc := map[string]any{"encounters": o.Encounters}
				if o.BookTitle != "" {
					oc["book_title"] = o.BookTitle
				}
				if o.WorkID != nil {
					oc["work_id"] = *o.WorkID
				}
				if o.Sentence != nil {
					oc["sentence"] = clip(*o.Sentence, 1000)
				}
				occurrences = append(occurrences, oc)
			}
			if !matched {
				continue
			}
			entry["occurrences"] = occurrences
			out = append(out, entry)
		}
		since = page.NextCursor
		if !page.HasMore {
			return map[string]any{"words": out}, nil
		}
	}
	return map[string]any{"words": out, "next_cursor": strconv.FormatInt(since, 10)}, nil
}
