package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (m *mcpService) audioTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "search_audiobooks", Title: "Find a recording on Audiobookshelf", Scope: oauth.ScopeAudio, Requires: oauth.ScopeLibrary, External: true,
			Description: "Search the configured reader's Audiobookshelf account for up to 25 unlinked recordings by title, author or narrator.",
			InputSchema: objectSchema(map[string]any{"query": strProp("Title or credits.", 200)}, "query"), Call: m.searchAudiobooks},
		{Name: "link_audiobook", Title: "Link an Audiobookshelf recording", Scope: oauth.ScopeAudio, Requires: oauth.ScopeLibrary, External: true, Write: true,
			Description: "Preview a new link between an existing EPUB and an unlinked Audiobookshelf recording. Confirm only after the reader approves progress sync. Generate or upload a transcript on the book page to start syncing. Existing links cannot be replaced here.",
			InputSchema: objectSchema(map[string]any{"book_id": strProp("Library EPUB.", maxIDLen), "item_id": strProp("Recording from search_audiobooks.", maxIDLen), "confirm": strProp("Confirmation digest from the preview.", 64)}, "book_id", "item_id"), Call: m.linkAudiobook},
	}
}

func audioDetails(item audiobookshelf.Item) map[string]any {
	return map[string]any{"item_id": item.ID, "title": item.Title, "subtitle": item.Subtitle, "authors": item.Authors, "narrators": item.Narrators, "language": item.Language, "duration_seconds": item.Duration}
}

func (m *mcpService) searchAudiobooks(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct{ Query string }
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if len(in.Query) > 200 || len(store.SearchTerms(in.Query)) == 0 {
		return nil, mcp.Errorf("supply a title or credits")
	}
	items, err := m.s.Audiobookshelf.SearchItems(ctx, mcpUser(ctx), "", in.Query)
	if err != nil {
		return nil, mcp.Errorf("Audiobookshelf unavailable for this account")
	}
	results := make([]map[string]any, 0, len(items))
	for _, item := range items {
		results = append(results, audioDetails(item))
	}
	return map[string]any{"recordings": results}, nil
}

func (m *mcpService) linkAudiobook(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		BookID  string `json:"book_id"`
		ItemID  string `json:"item_id"`
		Confirm string
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := requireID("book_id", in.BookID); err != nil {
		return nil, err
	}
	if err := requireID("item_id", in.ItemID); err != nil {
		return nil, err
	}
	if strings.ContainsAny(in.ItemID, "/\\\x00") || in.ItemID == "." || in.ItemID == ".." {
		return nil, mcp.Errorf("invalid item_id")
	}
	uid := mcpUser(ctx)
	// Check the folder grant before contacting the listening account.
	edition, err := m.s.St.CatalogBookByID(ctx, uid, in.BookID)
	if err != nil {
		return nil, editError(err)
	}
	if edition.Status != store.BookActive || edition.MediaType != "application/epub+zip" {
		return nil, mcp.Errorf("select an available EPUB")
	}
	mapping, err := m.s.St.UserBookWork(ctx, uid, in.BookID)
	workID := mapping.WorkID
	if errors.Is(err, store.ErrNotFound) {
		target, _, _, err := m.metadataTarget(ctx, uid, in.BookID)
		if err != nil {
			return nil, err
		}
		workID = target.WorkID
	} else if err != nil {
		return nil, err
	}
	var preview map[string]any
	err = m.s.Audiobookshelf.LinkIf(ctx, uid, in.ItemID, in.BookID, func(peer string, book store.CatalogBook, item audiobookshelf.Item) (bool, error) {
		if book.Status != store.BookActive || book.MediaType != "application/epub+zip" || book.ContentSHA256 != edition.ContentSHA256 {
			return false, mcp.Errorf("select an available EPUB")
		}
		links, err := m.s.St.AudiobookLinks(ctx, uid, peer)
		if err != nil {
			return false, err
		}
		for _, link := range links {
			if link.BookID == book.ID || link.ItemID == item.ID || (workID != "" && link.WorkID == workID) {
				return false, mcp.Errorf("book or recording already linked")
			}
		}
		before := map[string]any{"book_id": book.ID, "title": book.Title, "edition": book.ContentSHA256, "linked": false}
		after := audioDetails(item)
		after["book_id"] = book.ID
		after["progress_sync"] = false
		after["needs_transcript"] = true
		preview, err = editPreview(ctx, "audio:"+peer+":"+workID+":"+audiobookshelf.ChaptersKey(book.ContentSHA256, item.Chapters, item.Duration, false), before, after, in.Confirm)
		return preview == nil && err == nil, err
	})
	if err != nil {
		var safe *mcp.Error
		if errors.As(err, &safe) {
			return nil, safe
		}
		return nil, mcp.Errorf("could not link this recording; check the account and book")
	}
	if preview != nil {
		return preview, nil
	}
	return map[string]any{"applied": true, "book_id": in.BookID, "item_id": in.ItemID}, nil
}
