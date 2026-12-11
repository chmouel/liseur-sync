package audiobookshelf

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

// A numbered collection often puts its own name in authorName and the
// recording's credits in the title. Use those credits for display and
// reader-reviewed suggestions only. Match always sees the original item.
var collectionTitle = regexp.MustCompile(`^\d+\s+[-–—]\s+(.+?)\s+[-–—]\s+(.+?)\s+[-–—]\s+\d{4}$`)

func (it Item) Credits() (string, []string) {
	if parts := collectionTitle.FindStringSubmatch(strings.TrimSpace(it.Title)); parts != nil {
		return parts[1], []string{parts[2]}
	}
	return it.Title, it.Authors
}

type Suggestion struct {
	ID, Title, Subtitle, Author, Folder string
}

// candidateWorks resolves one page of visible books without writing mappings.
// A missing book can disappear during reconciliation, so it is omitted.
func candidateWorks(ctx context.Context, st store.Store, userID string, books []store.CatalogBook, authors map[string][]string) (map[string]string, error) {
	works := make(map[string]string, len(books))
	identities := make(map[string][]store.Identifier)
	var allIDs []store.Identifier
	var shas []string
	for _, book := range books {
		mapping, err := st.UserBookWork(ctx, userID, book.ID)
		if err == nil {
			works[book.ID] = mapping.WorkID
			continue
		}
		if !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		bookIDs, err := st.CatalogBookIdentifiers(ctx, userID, book.ID)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var author string
		if names := authors[book.ID]; len(names) > 0 {
			author = names[0]
		}
		ids := store.CatalogWorkIdentifiers(book.ID, workident.ForCatalogBook(book, bookIDs, author))
		identities[book.ID] = ids
		allIDs = append(allIDs, ids...)
		if book.ContentSHA256 != "" {
			shas = append(shas, book.ContentSHA256)
		}
	}
	aliases, err := st.ResolveAliases(ctx, userID, allIDs)
	if err != nil {
		return nil, err
	}
	editions, err := st.EditionsBySHA(ctx, userID, shas)
	if err != nil {
		return nil, err
	}
	for _, book := range books {
		ids, ok := identities[book.ID]
		if !ok {
			continue
		}
		matches := make(map[string]string, len(ids))
		conflict := false
		for _, id := range ids {
			key := id.Kind + ":" + id.Value
			if workID := aliases[key]; workID != "" {
				matches[key] = workID
			}
		}
		if edition, ok := editions[book.ContentSHA256]; ok {
			key := "sha256:" + book.ContentSHA256
			if alias := matches[key]; alias != "" && alias != edition.WorkID {
				conflict = true
			}
			matches[key] = edition.WorkID
		}
		if conflict {
			continue
		}
		resolution := store.DecideWorkResolution(ids, matches, true)
		if len(resolution.ConflictingWorkIDs) == 0 {
			works[book.ID] = resolution.WorkID
		}
	}
	return works, nil
}

// CandidateWork reports the work a link would use without recording a mapping.
// An empty ID means no existing work claims the book's identity.
func CandidateWork(ctx context.Context, st store.Store, userID string, book store.CatalogBook) (string, error) {
	if mapping, err := st.UserBookWork(ctx, userID, book.ID); err == nil {
		return mapping.WorkID, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	bookIDs, author, err := workident.Evidence(ctx, st, userID, book.ID)
	if err != nil {
		return "", err
	}
	ids := store.CatalogWorkIdentifiers(book.ID, workident.ForCatalogBook(book, bookIDs, author))
	matches, err := st.ResolveAliases(ctx, userID, ids)
	if err != nil {
		return "", err
	}
	if book.ContentSHA256 != "" {
		editions, err := st.EditionsBySHA(ctx, userID, []string{book.ContentSHA256})
		if err != nil {
			return "", err
		}
		if edition, ok := editions[book.ContentSHA256]; ok {
			key := "sha256:" + book.ContentSHA256
			if alias, ok := matches[key]; ok && alias != edition.WorkID {
				return "", store.ErrConflict
			}
			matches[key] = edition.WorkID
		}
	}
	resolution := store.DecideWorkResolution(ids, matches, true)
	if len(resolution.ConflictingWorkIDs) > 0 {
		return "", store.ErrConflict
	}
	return resolution.WorkID, nil
}

// Look up the unmatched titles in one paged walk of this reader's library.
// Only matching titles need author and work lookups. Never resolve a work
// here: browsing the matching page must be read-only.
func (s *Service) suggest(ctx context.Context, userID, peer string, rows []ItemView) error {
	wanted := make(map[string][]int)
	reserved := make(map[string]bool)
	for i, row := range rows {
		if row.Link != nil {
			reserved[row.Link.WorkID] = true
			continue
		}
		title, _ := row.Item.Credits()
		if key := fold(title); key != "" {
			wanted[key] = append(wanted[key], i)
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	rejections, err := s.Store.AudiobookRejections(ctx, userID, peer)
	if err != nil {
		return err
	}
	rejected := make(map[store.AudiobookRejection]bool)
	for _, r := range rejections {
		rejected[r] = true
	}
	const pageSize = 250
	var cursor *store.CatalogBookCursor
	folders := make(map[string]string)
	for {
		books, err := s.Store.ListRecentLibraryBooks(ctx, userID, cursor, pageSize)
		if err != nil {
			return err
		}
		var ids []string
		var matches []store.CatalogBook
		for _, b := range books {
			if b.MediaType == "application/epub+zip" && len(wanted[fold(b.Title)]) > 0 {
				ids = append(ids, b.ID)
				matches = append(matches, b)
			}
		}
		authors, err := s.Store.CatalogAuthorsForBooks(ctx, userID, ids)
		if err != nil {
			return err
		}
		eligible := make(map[string][]int)
		var candidates []store.CatalogBook
		for _, b := range matches {
			for _, i := range wanted[fold(b.Title)] {
				_, names := rows[i].Item.Credits()
				if len(names) > 0 && len(authors[b.ID]) > 0 && !hasAuthor(authors[b.ID], names[0]) {
					continue
				}
				eligible[b.ID] = append(eligible[b.ID], i)
			}
			if len(eligible[b.ID]) > 0 {
				candidates = append(candidates, b)
			}
		}
		works, err := candidateWorks(ctx, s.Store, userID, candidates, authors)
		if err != nil {
			return err
		}
		for _, b := range candidates {
			workID, ok := works[b.ID]
			if !ok || reserved[workID] {
				continue
			}
			if _, ok := folders[b.FolderID]; !ok {
				f, err := s.Store.FolderByID(ctx, userID, b.FolderID)
				if errors.Is(err, store.ErrNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				folders[f.ID] = f.Name
			}
			for _, i := range eligible[b.ID] {
				row := &rows[i]
				if rejected[store.AudiobookRejection{ItemID: row.Item.ID, WorkID: workID}] {
					continue
				}
				row.Suggestions = append(row.Suggestions, Suggestion{
					ID: b.ID, Title: b.Title, Subtitle: b.Subtitle,
					Author: strings.Join(authors[b.ID], ", "), Folder: folders[b.FolderID],
				})
			}
		}
		if len(books) < pageSize {
			return nil
		}
		last := books[len(books)-1]
		cursor = &store.CatalogBookCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
}
