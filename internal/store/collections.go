package store

import "errors"

// Membership lives in work_metadata_overrides. The layout remembers empty
// collections and display order, never granting membership on its own.
const CollectionLayoutSchema = `
CREATE TABLE collection_layouts (
 user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 layout TEXT NOT NULL
);
`

type Collection struct {
	Name    string   `json:"name"`
	Parent  string   `json:"parent,omitempty"`
	WorkIDs []string `json:"work_ids"`
}

type Collections struct {
	Version string       `json:"version"`
	Items   []Collection `json:"collections"`
}

// CollectionAddition resolves a catalog copy only when the reader saves.
type CollectionAddition struct {
	Book  CatalogMetadataEdit
	Names []string
}

var ErrInvalidCollection = errors.New("invalid collection name, duplicate entry or membership too long")

// CollectionBook is the compact projection used by the cross-folder picker.
type CollectionBook struct {
	ID, WorkID, Title, Author, MediaType string
}

// CollectionBookQuery keeps the index and individual edits from loading
// title and author data for every book in the library.
type CollectionBookQuery struct {
	BookID      string
	IDsOnly     bool
	MembersOnly bool
}
