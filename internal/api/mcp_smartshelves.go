package api

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
)

func (m *mcpService) smartShelfTools() []mcp.Tool {
	return []mcp.Tool{
		{
			Name: "list_smart_shelves", Title: "List smart shelves", Scope: oauth.ScopeLibrary,
			Description: "List saved smart shelf names and IDs. Shelf filters remain private unless you read a shelf.",
			InputSchema: objectSchema(map[string]any{}),
			Call:        m.listSmartShelves,
		},
		{
			Name: "read_smart_shelf", Title: "Browse a smart shelf", Scope: oauth.ScopeLibrary,
			Description: "Browse a saved smart shelf in its saved order. Shelves using private metadata require mcp:library-write; reading-state filters require mcp:reading; personal ratings require mcp:reading and mcp:reading-write.",
			InputSchema: objectSchema(map[string]any{
				"shelf_id": strProp("Smart shelf ID from list_smart_shelves.", maxIDLen),
				"offset":   intProp("Result offset (default 0).", 0, maxSmartShelfOffset),
				"limit":    intProp("Maximum results (default 25).", 1, 100),
			}, "shelf_id"),
			Call: m.readSmartShelf,
		},
	}
}

func (m *mcpService) listSmartShelves(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct{}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	shelves, err := m.s.St.ListSmartShelves(ctx, mcpUser(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(shelves))
	for _, shelf := range shelves {
		if shelf.DeletedAt != nil {
			continue
		}
		items = append(items, map[string]any{
			"id": shelf.ID, "name": shelf.Name, "icon": shelf.Icon,
			"display_order": shelf.DisplayOrder, "updated_at": shelf.UpdatedAt,
		})
	}
	return map[string]any{"shelves": items}, nil
}

func (m *mcpService) readSmartShelf(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		ShelfID string `json:"shelf_id"`
		Offset  int    `json:"offset"`
		Limit   int    `json:"limit"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	limit, err := limitOr(in.Limit, 25, 100)
	if err != nil || !validSmartShelfID(in.ShelfID) || in.Offset < 0 || in.Offset > maxSmartShelfOffset {
		return nil, mcp.Errorf("invalid smart shelf page")
	}
	shelf, err := m.s.St.SmartShelf(ctx, mcpUser(ctx), in.ShelfID)
	if err != nil {
		return nil, mcpErr(err, "smart shelf")
	}
	if shelf.DeletedAt != nil {
		return nil, mcp.Errorf("this smart shelf was deleted")
	}
	definition, err := smartshelf.Decode([]byte(shelf.Definition), false)
	if err != nil {
		return nil, mcp.Errorf("smart shelf definition is invalid")
	}
	a, _ := oauth.AccessFrom(ctx)
	if smartshelf.RequiresMCPReading(definition) && !oauth.HasScope(a, oauth.ScopeReading) {
		return nil, mcp.Errorf("this smart shelf requires the %s scope", oauth.ScopeReading)
	}
	if smartshelf.RequiresMCPReadingWrite(definition) && !oauth.HasScope(a, oauth.ScopeReadingWrite) {
		return nil, mcp.Errorf("this smart shelf requires the %s scope", oauth.ScopeReadingWrite)
	}
	canReadPrivateMetadata := oauth.HasScope(a, oauth.ScopeLibraryWrite)
	if smartshelf.RequiresMCPMetadataWrite(definition) && !canReadPrivateMetadata {
		return nil, mcp.Errorf("this smart shelf requires the %s scope", oauth.ScopeLibraryWrite)
	}

	count, matches, err := m.s.matchSmartShelf(ctx, mcpUser(ctx), definition, in.Offset, limit, canReadPrivateMetadata)
	if err != nil {
		if errors.Is(err, errSmartShelfUnavailable) {
			return nil, mcp.Errorf("this smart shelf uses metadata that is unavailable on the server")
		}
		return nil, err
	}
	canRead := oauth.HasScope(a, oauth.ScopeReading)
	canRate := canRead && oauth.HasScope(a, oauth.ScopeReadingWrite)
	books := make([]map[string]any, 0, len(matches))
	for _, match := range matches {
		books = append(books, smartShelfMCPBook(match, canRead, canRate))
	}
	out := map[string]any{
		"shelf_id": shelf.ID, "name": shelf.Name, "count": count,
		"offset": in.Offset, "books": books,
	}
	if next := in.Offset + len(matches); next < count && next <= maxSmartShelfOffset {
		out["next_offset"] = next
	}
	return out, nil
}

func smartShelfMCPBook(book smartShelfMatchedBook, canRead, canRate bool) map[string]any {
	out := map[string]any{
		"book_id": book.ID, "title": book.Title, "author": book.Author,
		"series": book.Series, "series_position": book.SeriesPosition,
		"date_added": book.DateAdded, "audiobook_available": book.AudiobookPresent,
		"has_cover": book.HasCover, "has_description": book.HasDescription,
		"has_isbn": book.HasISBN,
	}
	if canRead {
		out["reading_status"] = book.ReadingStatus
		out["reading_progress_percent"] = book.ProgressPercent
		out["last_read"] = book.LastRead
		out["completion_date"] = book.CompletionDate
	}
	if canRate {
		out["personal_rating"] = book.PersonalRating
	}
	return out
}
