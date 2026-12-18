// Package personal reads private metadata for both catalog backends.
package personal

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/chmouel/liseur-sync/internal/store"
)

// Only edited books need rechecking. Keep every other indexed field searchable
// so a query can combine a new author with, for example, a series or translator.
const Candidates = `
WITH edits AS (
 SELECT l.book_id,
        MAX(CASE WHEN m.field = 'title' THEN m.value END) AS title,
        MAX(CASE WHEN m.field = 'author' THEN m.value END) AS author
 FROM work_metadata_overrides m
 JOIN user_book_works l ON l.user_id = m.user_id AND l.work_id = m.work_id
 JOIN user_folders uf ON uf.user_id = l.user_id AND uf.folder_id = l.folder_id
 WHERE m.user_id = ? AND l.folder_id = ? AND m.value <> 'null'
   AND (m.field = 'author' OR (m.field = 'title' AND m.value <> '""'))
 GROUP BY l.book_id
)
SELECT b.id, e.title, e.author, b.title, b.subtitle, b.publisher, b.description,
 (SELECT string_agg(c.name, ' ') FROM book_contributors bc
  JOIN contributors c ON c.id = bc.contributor_id
  WHERE bc.book_id = b.id AND bc.role = 'author'),
 (SELECT string_agg(c.name, ' ') FROM book_contributors bc
  JOIN contributors c ON c.id = bc.contributor_id
  WHERE bc.book_id = b.id AND bc.role <> 'author'),
 (SELECT string_agg(t.name, ' ') FROM book_tags bt JOIN tags t ON t.id = bt.tag_id WHERE bt.book_id = b.id),
 (SELECT string_agg(s.name, ' ') FROM book_series bs JOIN series s ON s.id = bs.series_id WHERE bs.book_id = b.id)
FROM edits e JOIN books b ON b.id = e.book_id WHERE b.status = 'active'`

// Matches returns a single JSON parameter so even a large set of corrections
// stays under the database parameter limit. A zero suppresses a stale hit.
// Positive values promote matches on the reader's own words, title first.
func Matches(ctx context.Context, db *sql.DB, statement string, query store.SearchQuery, terms []string) (string, error) {
	if !query.Personal || query.UserID == "" || len(terms) == 0 {
		return "", nil
	}
	rows, err := db.QueryContext(ctx, statement, query.UserID, query.FolderID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	scores := map[string]int{}
	for rows.Next() {
		var id, title, subtitle, publisher, description string
		var newTitle, newAuthor, authors, people, tags, series sql.NullString
		if err := rows.Scan(&id, &newTitle, &newAuthor, &title, &subtitle, &publisher, &description,
			&authors, &people, &tags, &series); err != nil {
			return "", err
		}
		raw := map[string]string{}
		if newTitle.Valid {
			raw[store.MetadataTitle] = newTitle.String
		}
		if newAuthor.Valid {
			raw[store.MetadataAuthor] = newAuthor.String
		}
		editedTitle := store.OverrideTitle(raw, "")
		author, hasAuthor := store.OverrideText(raw, store.MetadataAuthor)
		remaining := unmatched(terms, editedTitle)
		score := 2 * (len(terms) - len(remaining))
		before := len(remaining)
		remaining = unmatched(remaining, author)
		score += before - len(remaining)

		// If neither the old nor the new credit or title matches, the
		// shared index already has the right answer and rank.
		var replaced []string
		if editedTitle != "" {
			replaced = append(replaced, title)
			title = ""
		}
		if hasAuthor {
			replaced = append(replaced, authors.String)
			authors.String = ""
		}
		if score == 0 && len(unmatched(terms, strings.Join(replaced, " "))) == len(terms) {
			continue
		}
		if len(remaining) > 0 {
			other := strings.Join([]string{title, authors.String, subtitle, publisher, people.String, tags.String, series.String, description}, " ")
			if len(unmatched(remaining, other)) > 0 {
				scores[id] = 0
				continue
			}
		}
		if score > 0 {
			scores[id] = score
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(scores) == 0 {
		return "", nil
	}
	encoded, err := json.Marshal(scores)
	return string(encoded), err
}

func unmatched(terms []string, text string) []string {
	if len(terms) == 0 || text == "" {
		return terms
	}
	words := store.SearchWords(text)
	var remaining []string
nextTerm:
	for _, term := range terms {
		for _, word := range words {
			if strings.HasPrefix(word, term) {
				continue nextTerm
			}
		}
		remaining = append(remaining, term)
	}
	return remaining
}
