package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/metadata"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (m *mcpService) libraryTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "list_library", Title: "Browse the library", Scope: oauth.ScopeLibrary,
			Description: "Browse active books by displayed metadata, newest first. Combine filters and repeat them with next_cursor even after an empty page. Personal metadata, genre and collection require mcp:library-write.",
			InputSchema: objectSchema(map[string]any{
				"cursor":     strProp("next_cursor from the preceding page.", 512),
				"limit":      intProp("Maximum results (default 25).", 1, 100),
				"query":      strProp("Substring of the displayed title, subtitle, author or ISBN.", 200),
				"collection": strProp("Personal collection.", 512),
				"genre":      strProp("Genre.", 512),
				"tag":        strProp("Subject tag.", 512),
				"language":   strProp("Language tag, e.g. fr.", 35),
				"year":       intProp("Publication year.", 1, 9999),
				"format":     strProp("File extension or media type, e.g. epub.", 100),
				"status":     enumProp("Exact status (requires mcp:reading). Unopened books are ready_to_read.", "ready_to_read", "reading", "paused", "finished", "want_to_read", "did_not_finish", "unread"),
				"missing":    enumProp("Return books lacking this field.", "title", "author", "description", "publisher", "published_date", "language", "isbn", "series", "subjects"),
			}), Call: m.listLibrary},
		{Name: "audit_library", Title: "Check duplicates and series numbering", Scope: oauth.ScopeLibrary,
			Description: "Check for duplicate files, possible alternate editions by title and author, and repeated, missing or unspecified series numbers. Gaps are suggestions, never evidence to merge or delete books.",
			InputSchema: objectSchema(map[string]any{
				"cursor": strProp("next_cursor from the preceding page.", 32),
				"limit":  intProp("Maximum findings (default 50).", 1, 200),
			}), Call: m.auditLibrary},
	}
}

type libraryFilter struct {
	Query, Collection, Genre, Tag string
	Cursor                        string
	Limit                         int
	Language                      string
	Year                          int
	Format                        string
	Status                        reading.Status
	Missing                       string
}

func bookISBN(ids []store.BookIdentifier) string {
	for _, id := range ids {
		const prefix = "urn:isbn:"
		value := strings.TrimSpace(id.Value)
		if len(value) >= len(prefix) && strings.EqualFold(value[:len(prefix)], prefix) {
			value = strings.TrimSpace(value[len(prefix):])
		} else if !strings.EqualFold(id.Scheme, "isbn") {
			continue
		}
		if value != "" {
			return value
		}
	}
	return ""
}

func bookAuthors(cs []store.BookContributor) string {
	var names []string
	for _, c := range cs {
		if c.Role == store.ContributorRoleAuthor {
			names = append(names, c.Name)
		}
	}
	return strings.Join(names, ", ")
}

func bookFormat(b store.CatalogBook) string {
	name := strings.ToLower(b.OriginalFilename)
	if strings.HasSuffix(name, ".kepub.epub") {
		return "kepub"
	}
	return strings.TrimPrefix(path.Ext(name), ".")
}

func (in libraryFilter) matches(b store.CatalogBook, rel libraryRelations) bool {
	if !matchesName(rel.Tags[b.ID], in.Tag) || !matchesName(store.OverrideList(rel.personal[b.ID]["collections"]), in.Collection) || !matchesName(store.OverrideList(rel.personal[b.ID]["genres"]), in.Genre) {
		return false
	}
	if in.Query != "" && !strings.Contains(strings.ToLower(strings.Join([]string{b.Title, b.Subtitle, bookAuthors(rel.Contributors[b.ID]), bookISBN(rel.Identifiers[b.ID])}, " ")), strings.ToLower(in.Query)) {
		return false
	}
	if in.Year != 0 && !strings.HasPrefix(b.PublishedDate, fmt.Sprintf("%04d", in.Year)) {
		return false
	}
	if in.Format != "" && !strings.EqualFold(in.Format, b.MediaType) && !strings.EqualFold(in.Format, bookFormat(b)) {
		return false
	}
	if in.Language != "" && !slices.ContainsFunc(rel.Languages[b.ID], func(lang string) bool { return strings.EqualFold(lang, in.Language) }) {
		return false
	}
	switch in.Missing {
	case "title":
		return b.Title == ""
	case "author":
		return bookAuthors(rel.Contributors[b.ID]) == ""
	case "description":
		return b.Description == ""
	case "publisher":
		return b.Publisher == ""
	case "published_date":
		return b.PublishedDate == ""
	case "language":
		return len(rel.Languages[b.ID]) == 0
	case "isbn":
		return bookISBN(rel.Identifiers[b.ID]) == ""
	case "series":
		return len(rel.Series[b.ID]) == 0
	case "subjects":
		return len(rel.Tags[b.ID]) == 0
	}
	return true
}

func (m *mcpService) libraryPage(ctx context.Context, userID string, cursor *store.CatalogBookCursor, n int) ([]store.CatalogBook, libraryRelations, error) {
	page, err := m.s.St.ListRecentLibraryBooks(ctx, userID, cursor, n)
	if err != nil {
		return nil, libraryRelations{}, err
	}
	rel, err := m.libraryRelations(ctx, userID, page)
	return page, rel, err
}

func (m *mcpService) listLibrary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in libraryFilter
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 25, 100)
	if err != nil {
		return nil, err
	}
	cursor, err := decodeCatalogCursor(in.Cursor)
	if err != nil || len(in.Cursor) > 512 || (cursor != nil && (len(cursor.ID) > maxIDLen || strings.ContainsRune(cursor.ID, 0))) {
		return nil, mcp.Errorf("invalid cursor")
	}
	if len(in.Query) > 200 || len(in.Genre) > 512 || len(in.Tag) > 512 || len(in.Collection) > 512 || in.Year < 0 || in.Year > 9999 || len(in.Language) > 35 || len(in.Format) > 100 ||
		!slices.Contains([]string{"", "author", "title", "language", "series", "description", "subjects", "isbn", "publisher", "published_date"}, in.Missing) {
		return nil, mcp.Errorf("invalid filter")
	}
	a, _ := oauth.AccessFrom(ctx)
	if (in.Genre != "" || in.Collection != "") && !oauth.HasScope(a, oauth.ScopeLibraryWrite) {
		return nil, mcp.Errorf("personal filters require mcp:library-write")
	}
	if in.Status != "" && (!oauth.HasScope(a, oauth.ScopeReading) || !slices.Contains(mcpStatuses, in.Status)) {
		return nil, mcp.Errorf("status requires a valid reading status and mcp:reading")
	}
	userID := mcpUser(ctx)
	const scan = 100
	page, rel, err := m.libraryPage(ctx, userID, cursor, scan+1)
	if err != nil {
		return nil, err
	}
	books := []map[string]any{}
	out := map[string]any{}
	for i, b := range page {
		if i == scan || len(books) == limit {
			last := page[i-1]
			out["next_cursor"] = encodeCatalogCursor(store.CatalogBookCursor{CreatedAt: last.CreatedAt, ID: last.ID})
			break
		}
		if !in.matches(b, rel) {
			continue
		}
		entry := mcpBook(b, rel)
		if in.Status != "" {
			work, err := m.readerWork(ctx, userID, b)
			state := reading.StatusReadyToRead
			if err == nil {
				readings, err := m.s.St.WorkReadings(ctx, userID, []string{work})
				if err != nil {
					return nil, err
				}
				state = readings[work].Resolve()
			} else if !errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
			if state != in.Status {
				continue
			}
			entry["reading_status"] = state
		}
		books = append(books, entry)
	}
	out["books"] = books
	return out, nil
}

type auditFinding struct {
	Issue    string  `json:"issue"`
	BookID   string  `json:"book_id,omitempty"`
	OtherID  string  `json:"other_book_id,omitempty"`
	SeriesID string  `json:"series_id,omitempty"`
	From     float64 `json:"from,omitempty"`
	To       float64 `json:"to,omitempty"`
}

func (m *mcpService) auditLibrary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Cursor string
		Limit  int
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	skip, err := offsetCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 50, 200)
	if err != nil {
		return nil, err
	}
	findings := []auditFinding{}
	count := 0
	report := func(f auditFinding) {
		if count >= skip && len(findings) < limit {
			findings = append(findings, f)
		}
		count++
	}
	files, titles := map[string]string{}, map[string]string{}
	positions := map[string]map[float64]string{}
	var cursor *store.CatalogBookCursor
	for {
		page, rel, err := m.libraryPage(ctx, mcpUser(ctx), cursor, maxCatalogPageSize)
		if err != nil {
			return nil, err
		}
		for _, b := range page {
			author := bookAuthors(rel.Contributors[b.ID])
			key := metadata.TitleAuthorFingerprint(b.Title, author)
			if other := files[b.ContentSHA256]; other != "" && b.ContentSHA256 != "" {
				report(auditFinding{Issue: "identical_file", BookID: b.ID, OtherID: other})
			} else if other := titles[key]; other != "" && key != "" && author != "" {
				report(auditFinding{Issue: "possible_edition", BookID: b.ID, OtherID: other})
			}
			files[b.ContentSHA256] = b.ID
			titles[key] = b.ID
			for _, s := range rel.Series[b.ID] {
				if s.Position == nil || !validSeriesPosition(*s.Position) {
					report(auditFinding{Issue: "unassigned_position", BookID: b.ID, SeriesID: s.SeriesID})
					continue
				}
				if positions[s.SeriesID] == nil {
					positions[s.SeriesID] = map[float64]string{}
				}
				if other := positions[s.SeriesID][*s.Position]; other != "" {
					report(auditFinding{Issue: "repeated_position", BookID: b.ID, OtherID: other, SeriesID: s.SeriesID})
				}
				positions[s.SeriesID][*s.Position] = b.ID
			}
		}
		if len(page) < maxCatalogPageSize {
			break
		}
		last := page[len(page)-1]
		cursor = &store.CatalogBookCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	// Sort observed integers, never iterate across an untrusted position range.
	for _, id := range slices.Sorted(maps.Keys(positions)) {
		last := 0.0
		for _, p := range slices.Sorted(maps.Keys(positions[id])) {
			if p < 1 || p != math.Trunc(p) {
				continue
			}
			if p > last+1 {
				report(auditFinding{Issue: "possible_gap", SeriesID: id, From: last + 1, To: p - 1})
			}
			last = p
		}
	}
	out := map[string]any{"findings": findings, "total": count}
	if count > skip+len(findings) {
		out["next_cursor"] = strconv.Itoa(skip + len(findings))
	}
	return out, nil
}
