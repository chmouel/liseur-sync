package webui

import (
	"context"
	"errors"
	"maps"
	"slices"
)

// overrideBatch keeps one read under SQLite's bound-variable limit.
const overrideBatch = 500

// personalEdits reads what the reader has written over the books about to
// be drawn: the private title, author and the rest that the MCP and the
// native API store beside the catalog (ADR-0073). The catalog row stays what
// the last scan saw, so each page lays these over it with the store.Override*
// helpers, as the MCP does.
//
// The result maps book id to field to canonical JSON. A failed read draws the
// catalog values: a page that cannot say what a reader changed is still a
// correct page of what the library holds.
func (s *Server) personalEdits(ctx context.Context, userID string, ids []string) map[string]map[string]string {
	edits, _ := s.lookupPersonalEdits(ctx, userID, ids)
	return edits
}

// Keep successful batches for page rendering. Exports must check the error
// before writing any rows.
func (s *Server) lookupPersonalEdits(ctx context.Context, userID string, ids []string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	if userID == "" {
		return out, nil
	}
	var failures []error
	for chunk := range slices.Chunk(ids, overrideBatch) {
		got, err := s.St.CatalogMetadataForBooks(ctx, userID, chunk)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		maps.Copy(out, got)
	}
	return out, errors.Join(failures...)
}
