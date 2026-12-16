package api

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/metadata"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

type libraryRelations struct {
	store.CatalogBookRelations
	personal map[string]map[string]string
}

// Keep the catalog evidence for identity resolution separate from the
// reader's display values. Only the latter should affect MCP filtering.
func (m *mcpService) libraryRelations(ctx context.Context, userID string, books []store.CatalogBook) (libraryRelations, error) {
	ids := make([]string, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}
	rel, err := m.s.St.CatalogBookRelationsForBooks(ctx, userID, ids)
	if err != nil {
		return libraryRelations{}, err
	}
	result := libraryRelations{CatalogBookRelations: rel}
	a, _ := oauth.AccessFrom(ctx)
	if !oauth.HasScope(a, oauth.ScopeLibraryWrite) {
		return result, nil
	}
	overrides, err := m.s.St.CatalogMetadataForBooks(ctx, userID, ids)
	if err != nil {
		return libraryRelations{}, err
	}
	result.personal = map[string]map[string]string{}
	for i := range books {
		b := &books[i]
		raw := overrides[b.ID]
		if len(raw) == 0 {
			continue
		}
		values := map[string]string{}
		for field, v := range raw {
			var value string
			if err := json.Unmarshal([]byte(v), &value); err != nil {
				return libraryRelations{}, err
			}
			values[field] = value
			switch field {
			case "title":
				b.Title = value
			case "subtitle":
				b.Subtitle = value
			case "publisher":
				b.Publisher = value
			case "published_date":
				b.PublishedDate = value
			case "description":
				b.Description = value
			case "author":
				cs := slices.DeleteFunc(rel.Contributors[b.ID], func(c store.BookContributor) bool { return c.Role == store.ContributorRoleAuthor })
				if value != "" {
					cs = append(cs, store.BookContributor{Name: value, Role: store.ContributorRoleAuthor})
				}
				rel.Contributors[b.ID] = cs
			case "isbn":
				rel.Identifiers[b.ID] = []store.BookIdentifier{{Scheme: "isbn", Value: value}}
			case "language":
				rel.Languages[b.ID] = metadataList(value)
			case "tags":
				rel.Tags[b.ID] = metadataList(value)
			}
		}
		result.personal[b.ID] = values
	}
	return result, nil
}

func metadataList(value string) []string {
	var names []string
	seen := map[string]bool{}
	for name := range strings.SplitSeq(value, "\n") {
		key := metadata.NormalizeName(name)
		if key != "" && !seen[key] {
			names = append(names, strings.TrimSpace(name))
			seen[key] = true
		}
	}
	return names
}

func matchesName(names []string, filter string) bool {
	return filter == "" || slices.ContainsFunc(names, func(s string) bool { return metadata.NormalizeName(s) == metadata.NormalizeName(filter) })
}

type bookEdit struct {
	BookID string             `json:"book_id"`
	Fields map[string]*string `json:"fields"`
}
type undoBatch struct {
	grant   string
	expires time.Time
	edits   []bookEdit
	heads   map[string]map[string]string
}

// Undo retains only the previous values and the write IDs that replaced
// them. Limit both the number of receipts and the size of each batch.
type undoHistory struct {
	mu      sync.Mutex
	batches map[string]undoBatch
}

func (h *undoHistory) remember(b undoBatch) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.batches == nil {
		h.batches = map[string]undoBatch{}
	}
	oldest, own := "", ""
	count := 0
	for key, entry := range h.batches {
		if oldest == "" || entry.expires.Before(h.batches[oldest].expires) {
			oldest = key
		}
		if entry.grant == b.grant {
			count++
			if own == "" || entry.expires.Before(h.batches[own].expires) {
				own = key
			}
		}
	}
	if count >= 32 {
		delete(h.batches, own)
	} else if len(h.batches) >= 128 {
		delete(h.batches, oldest)
	}
	id := store.NewID()
	h.batches[id] = b
	return id
}

func (h *undoHistory) lookup(id, grant string, now time.Time) (undoBatch, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	b, ok := h.batches[id]
	if !ok || b.grant != grant || !now.Before(b.expires) {
		return undoBatch{}, mcp.Errorf("unknown or expired undo_id")
	}
	return b, nil
}

func (m *mcpService) metadataTool() mcp.Tool {
	fields := map[string]any{}
	for _, field := range []string{"title", "subtitle", "author", "description", "publisher", "published_date", "language", "isbn", "tags", "genres", "collections"} {
		limit, _ := metadataFieldLimit(field)
		fields[field] = map[string]any{"type": []string{"string", "null"}, "maxLength": limit}
	}
	return mcp.Tool{Name: "edit_books", Title: "Edit private book details", Scope: oauth.ScopeLibraryWrite, Requires: oauth.ScopeLibrary, Write: true,
		Description: "Preview and apply private metadata edits atomically to 1–25 books. Supply only changed fields. Use null to restore the catalog value. Separate tags, genres, collections and languages with newlines. Use one consistent author spelling across books to normalize names. To undo, supply undo_id instead of edits. Preview first, then repeat with confirm after approval.",
		InputSchema: objectSchema(map[string]any{
			"edits":   arrayProp(objectSchema(map[string]any{"book_id": strProp("Book ID.", maxIDLen), "fields": objectSchema(fields)}, "book_id", "fields"), 25),
			"undo_id": strProp("Receipt from a previous batch on this connection.", 32),
			"confirm": strProp("Confirmation digest from the preview.", 64),
		}), Call: m.editBooks}
}

func (m *mcpService) metadataTarget(ctx context.Context, uid, id string) (store.CatalogMetadataEdit, store.WorkMetadata, map[string]string, error) {
	var edit store.CatalogMetadataEdit
	var current store.WorkMetadata
	st := m.s.St
	b, err := st.CatalogBookByID(ctx, uid, id)
	if err != nil {
		return edit, current, nil, editError(err)
	}
	if b.Status != store.BookActive {
		return edit, current, nil, mcp.Errorf("book unavailable")
	}
	rel, err := st.CatalogBookRelationsForBooks(ctx, uid, []string{id})
	if err != nil {
		return edit, current, nil, err
	}
	var author string
	for _, c := range rel.Contributors[id] {
		if c.Role == store.ContributorRoleAuthor {
			author = c.Name
			break
		}
	}
	edit.BookID, edit.Digest = id, b.ContentSHA256
	edit.Proposed, edit.Editions, edit.Identifiers = workident.Plan(uid, store.NewID(), b, rel.Identifiers[id], author)
	edit.Proposed.CreatedAt = m.now().UTC()
	ids := store.CatalogWorkIdentifiers(id, edit.Identifiers)
	matches, err := st.ResolveAliases(ctx, uid, ids)
	if err != nil {
		return edit, current, nil, err
	}
	target := store.DecideWorkResolution(ids, matches, false)
	if len(target.ConflictingWorkIDs) > 0 || target.Confidence == "low" {
		return edit, current, nil, mcp.Errorf("ambiguous work; resolve the edition first")
	}
	edit.WorkID = target.WorkID
	if edit.WorkID != "" {
		current, err = st.ReadWorkMetadata(ctx, uid, edit.WorkID)
		if err != nil {
			return edit, current, nil, editError(err)
		}
	}
	edit.Heads = current.Heads
	orig := map[string]string{"title": b.Title, "author": bookAuthors(rel.Contributors[id]), "subtitle": b.Subtitle, "description": b.Description, "published_date": b.PublishedDate, "publisher": b.Publisher, "language": strings.Join(rel.Languages[id], "\n"), "isbn": bookISBN(rel.Identifiers[id]), "tags": strings.Join(rel.Tags[id], "\n")}
	return edit, current, orig, nil
}

func (m *mcpService) editBooks(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Edits   []bookEdit `json:"edits"`
		UndoID  string     `json:"undo_id"`
		Confirm string     `json:"confirm"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	a, _ := oauth.AccessFrom(ctx)
	var undo undoBatch
	if in.UndoID != "" {
		if in.Edits != nil {
			return nil, mcp.Errorf("use edits or undo_id")
		}
		var err error
		undo, err = m.undo.lookup(in.UndoID, a.GrantID, m.now())
		if err != nil {
			return nil, err
		}
		in.Edits = undo.edits
	}
	if len(in.Edits) == 0 || len(in.Edits) > 25 {
		return nil, mcp.Errorf("supply 1–25 edits")
	}
	before, after := map[string]any{}, map[string]any{}
	next := undoBatch{grant: a.GrantID, expires: m.now().Add(30 * time.Minute), heads: map[string]map[string]string{}}
	var writes []store.CatalogMetadataEdit
	seen := map[string]bool{}
	size := 0
	writer := store.NewID()
	for _, change := range in.Edits {
		id := change.BookID
		if err := requireID("book_id", id); err != nil {
			return nil, err
		}
		if before[id] != nil || len(change.Fields) == 0 {
			return nil, mcp.Errorf("each book requires one nonempty field map")
		}
		edit, current, original, err := m.metadataTarget(ctx, a.UserID, id)
		if err != nil {
			return nil, err
		}
		if edit.WorkID != "" && seen[edit.WorkID] {
			return nil, mcp.Errorf("edit each work only once")
		}
		seen[edit.WorkID] = true
		prior := map[string]*string{}
		for _, field := range current.Fields {
			var value string
			if err := json.Unmarshal([]byte(field.Value), &value); err != nil {
				return nil, err
			}
			prior[field.Field] = &value
		}
		old, newValues := map[string]string{}, map[string]string{}
		restore := bookEdit{BookID: id, Fields: map[string]*string{}}
		next.heads[id] = map[string]string{}
		for field, value := range change.Fields {
			limit, ok := metadataFieldLimit(field)
			if !ok || (value != nil && (len(*value) > limit || strings.ContainsRune(*value, 0))) {
				return nil, mcp.Errorf("invalid metadata field or value")
			}
			if in.UndoID != "" && undo.heads[id][field] != current.Heads[field] {
				return nil, mcp.Errorf("a field changed since this batch; cannot undo")
			}
			restore.Fields[field] = prior[field]
			old[field] = original[field]
			if prior[field] != nil {
				old[field] = *prior[field]
			}
			newValues[field] = original[field]
			if value != nil {
				newValues[field] = *value
			}
			size += len(old[field]) + len(newValues[field])
			encoded, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			write := store.WorkMetadataWrite{ID: store.NewID(), WriterID: writer, Revision: 1, Field: field, Value: string(encoded)}
			next.heads[id][field] = write.ID
			edit.Fields = append(edit.Fields, write)
		}
		if size > 256<<10 {
			return nil, mcp.Errorf("preview too large; split this batch")
		}
		before[id] = map[string]any{"values": old, "heads": current.Heads, "edition": edit.Digest}
		after[id] = map[string]any{"values": newValues, "overrides": change.Fields}
		next.edits = append(next.edits, restore)
		writes = append(writes, edit)
	}
	if preview, err := editPreview(ctx, "books", before, after, in.Confirm); preview != nil || err != nil {
		return preview, err
	}
	if err := m.s.St.EditCatalogMetadata(ctx, a.UserID, writes); err != nil {
		return nil, editError(err)
	}
	return map[string]any{"applied": true, "count": len(writes), "undo_id": m.undo.remember(next), "undo_expires": rfc3339(next.expires)}, nil
}
