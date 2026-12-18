package store

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/chmouel/liseur-sync/internal/metadata"
)

// A reader's private edits (title, author, language and the rest) are stored
// beside the catalog, never over it: the catalog row is what a scan observed,
// and identity matching keeps reading that. Whatever draws a book for a
// reader therefore lays the edits over the row itself, using the functions
// below, so every surface that draws one — the MCP, the web library, a book
// page — resolves the same value.

// OverrideText decodes one field from the canonical JSON that
// CatalogMetadataForBooks returns. ok is false when the reader holds no
// override for the field.
func OverrideText(raw map[string]string, field string) (string, bool) {
	encoded, found := raw[field]
	if !found || encoded == "null" {
		return "", false
	}
	var value string
	if json.Unmarshal([]byte(encoded), &value) != nil {
		return "", false
	}
	return value, true
}

// OverrideTitle returns the title a reader sees. An override that is empty
// is not shown: a blank title cannot be clicked, and the reader's way of
// saying "none" is to restore the catalog value.
func OverrideTitle(raw map[string]string, catalog string) string {
	v, _ := OverrideText(raw, MetadataTitle)
	return cmp.Or(v, catalog)
}

// OverrideAuthors returns the author names a reader sees. An override holds
// one name, so it replaces the catalog's list; an empty one removes it.
func OverrideAuthors(raw map[string]string, catalog []string) []string {
	v, ok := OverrideText(raw, MetadataAuthor)
	switch {
	case !ok:
		return catalog
	case v == "":
		return nil
	}
	return []string{v}
}

// ApplyMetadataOverrides lays a reader's overrides over book and its
// relations, in place, and returns the decoded values keyed by field.
// Relations are replaced only for the one book, so a shared rel can be
// reused across a page. A nil rel leaves the relation fields alone.
func ApplyMetadataOverrides(b *CatalogBook, rel *CatalogBookRelations, raw map[string]string) (map[string]string, error) {
	values := map[string]string{}
	for field, encoded := range raw {
		var value string
		if err := json.Unmarshal([]byte(encoded), &value); err != nil {
			return nil, err
		}
		values[field] = value
		switch field {
		case MetadataTitle:
			b.Title = cmp.Or(value, b.Title)
		case "subtitle":
			b.Subtitle = value
		case "publisher":
			b.Publisher = value
		case "published_date":
			b.PublishedDate = value
		case MetadataDescription:
			b.Description = value
		}
		if rel == nil {
			continue
		}
		switch field {
		case MetadataAuthor:
			if rel.Contributors == nil {
				rel.Contributors = map[string][]BookContributor{}
			}
			cs := slices.DeleteFunc(rel.Contributors[b.ID], func(c BookContributor) bool { return c.Role == ContributorRoleAuthor })
			if value != "" {
				cs = append(cs, BookContributor{Name: value, Role: ContributorRoleAuthor})
			}
			rel.Contributors[b.ID] = cs
		case "isbn":
			if rel.Identifiers == nil {
				rel.Identifiers = map[string][]BookIdentifier{}
			}
			rel.Identifiers[b.ID] = []BookIdentifier{{Scheme: "isbn", Value: value}}
		case "language":
			if rel.Languages == nil {
				rel.Languages = map[string][]string{}
			}
			rel.Languages[b.ID] = OverrideList(value)
		case "tags":
			if rel.Tags == nil {
				rel.Tags = map[string][]string{}
			}
			rel.Tags[b.ID] = OverrideList(value)
		}
	}
	return values, nil
}

// OverrideList splits a newline-separated override into distinct names.
func OverrideList(value string) []string {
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
