package personal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/metadata"
	"github.com/chmouel/liseur-sync/internal/store"
)

type collectionReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Read layout and current work values in one snapshot. Metadata writers can
// add or remove a membership without knowing about the display order.
func Collections(ctx context.Context, db collectionReader, user string) (store.Collections, error) {
	rows, err := db.QueryContext(ctx, `SELECT '' AS work_id,layout AS value FROM collection_layouts WHERE user_id=$1
 UNION ALL SELECT work_id,value FROM work_metadata_overrides WHERE user_id=$1 AND field='collections' AND value <> 'null'
 ORDER BY work_id`, user)
	if err != nil {
		return store.Collections{}, err
	}
	defer rows.Close()
	out := store.Collections{Items: []store.Collection{}}
	index := map[string]int{}
	members := map[string]map[string]bool{}
	for rows.Next() {
		var id, value string
		if err := rows.Scan(&id, &value); err != nil {
			return out, err
		}
		if id == "" {
			if err := json.Unmarshal([]byte(value), &out.Items); err != nil {
				return out, err
			}
			for i, c := range out.Items {
				index[metadata.NormalizeName(c.Name)] = i
			}
			continue
		}
		var text string
		if err := json.Unmarshal([]byte(value), &text); err != nil {
			return out, err
		}
		for _, name := range store.OverrideList(text) {
			key := metadata.NormalizeName(name)
			if _, ok := index[key]; !ok {
				index[key] = len(out.Items)
				out.Items = append(out.Items, store.Collection{Name: name})
			}
			if members[key] == nil {
				members[key] = map[string]bool{}
			}
			members[key][id] = true
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for i, c := range out.Items {
		live := members[metadata.NormalizeName(c.Name)]
		ids := []string{}
		for _, id := range c.WorkIDs {
			if live[id] {
				ids = append(ids, id)
				delete(live, id)
			}
		}
		start := len(ids)
		for id := range live {
			ids = append(ids, id)
		}
		slices.Sort(ids[start:])
		out.Items[i].WorkIDs = ids
	}
	raw, err := json.Marshal(out.Items)
	out.Version = fmt.Sprintf("%x", sha256.Sum256(raw))
	return out, err
}

func memberships(items []store.Collection) map[string][]string {
	m := map[string][]string{}
	for _, c := range items {
		for _, id := range c.WorkIDs {
			m[id] = append(m[id], c.Name)
		}
	}
	for _, names := range m {
		slices.Sort(names)
	}
	return m
}

type catalogResolver func(context.Context, *sql.Tx, string, string, store.Work, []store.Edition, []store.Identifier, bool, time.Time) (store.WorkResolution, error)
type metadataWriter func(context.Context, *sql.Tx, string, string, store.WorkMetadataWrite) error

func SaveCollections(ctx context.Context, tx *sql.Tx, user string, next store.Collections, adds []store.CollectionAddition, resolve catalogResolver, write metadataWriter) error {
	current, err := Collections(ctx, tx, user)
	if err != nil {
		return err
	}
	if current.Version != next.Version {
		return store.ErrConflict
	}
	if next.Items == nil {
		return store.ErrInvalidCollection
	}
	index := map[string]*store.Collection{}
	for i, c := range next.Items {
		key := metadata.NormalizeName(c.Name)
		if key == "" || index[key] != nil || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 16384 || strings.ContainsAny(c.Name, "\r\n\x00") || !utf8.ValidString(c.Name) || c.WorkIDs == nil {
			return store.ErrInvalidCollection
		}
		index[key] = &next.Items[i]
		seen := map[string]bool{}
		for _, id := range c.WorkIDs {
			if id == "" || strings.ContainsRune(id, 0) || seen[id] {
				return store.ErrInvalidCollection
			}
			seen[id] = true
		}
	}
	// Parent names refer to this snapshot only. Mark complete chains so
	// validating a long nested list stays linear.
	visited := map[string]int{}
	for i, item := range next.Items {
		for name := item.Name; name != ""; {
			if visited[name] == i+1 {
				return store.ErrInvalidCollection
			}
			if visited[name] != 0 {
				break
			}
			visited[name] = i + 1
			c := index[metadata.NormalizeName(name)]
			if c == nil || c.Name != name {
				return store.ErrInvalidCollection
			}
			name = c.Parent
		}
	}
	for _, add := range adds {
		b := add.Book
		var digest string
		err := tx.QueryRowContext(ctx, `SELECT b.content_sha256 FROM books b JOIN user_folders uf ON uf.folder_id=b.folder_id WHERE uf.user_id=$1 AND b.id=$2 AND b.status='active'`, user, b.BookID).Scan(&digest)
		if errors.Is(err, sql.ErrNoRows) {
			return store.ErrNotFound
		}
		if err != nil {
			return err
		}
		if digest != b.Digest {
			return store.ErrConflict
		}
		r, err := resolve(ctx, tx, user, b.BookID, b.Proposed, b.Editions, b.Identifiers, false, time.Now())
		if err != nil {
			return err
		}
		if r.Confidence != "high" || r.WorkID == "" || len(r.ConflictingWorkIDs) > 0 {
			return store.ErrConflict
		}
		for _, name := range add.Names {
			c := index[metadata.NormalizeName(name)]
			if c == nil {
				return store.ErrInvalidCollection
			}
			if !slices.Contains(c.WorkIDs, r.WorkID) {
				c.WorkIDs = append(c.WorkIDs, r.WorkID)
			}
		}
	}
	old, newMembers := memberships(current.Items), memberships(next.Items)
	for id := range old {
		if newMembers[id] == nil {
			newMembers[id] = nil
		}
	}
	for id, names := range newMembers {
		if slices.Equal(old[id], names) {
			continue
		}
		if old[id] == nil {
			var ok bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM works WHERE user_id=$1 AND id=$2)`, user, id).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return store.ErrNotFound
			}
		}
		value := "null"
		if len(names) > 0 {
			text := strings.Join(names, "\n")
			if len(text) > 16384 {
				return store.ErrInvalidCollection
			}
			raw, err := json.Marshal(text)
			if err != nil {
				return err
			}
			value = string(raw)
		}
		item := store.WorkMetadataWrite{ID: store.NewID(), WriterID: store.NewID(), Revision: 1, Field: "collections", Value: value}
		if err := write(ctx, tx, user, id, item); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(next.Items)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO collection_layouts(user_id,layout) VALUES ($1,$2) ON CONFLICT(user_id) DO UPDATE SET layout=excluded.layout`, user, string(raw))
	return err
}

func CollectionBooks(ctx context.Context, db *sql.DB, user string, query store.CollectionBookQuery) ([]store.CollectionBook, error) {
	columns := "b.id,COALESCE(l.work_id,'')"
	joins := ""
	if !query.IDsOnly {
		columns += `,b.title,b.media_type,
 COALESCE((SELECT c.name FROM book_contributors bc JOIN contributors c ON c.id=bc.contributor_id
 WHERE bc.book_id=b.id AND bc.role IN ('author','aut','') ORDER BY bc.position,c.id LIMIT 1),''),
 COALESCE(t.value,'null'),COALESCE(a.value,'null')`
		joins = ` LEFT JOIN work_metadata_overrides t ON t.user_id=l.user_id AND t.work_id=l.work_id AND t.field='title'
 LEFT JOIN work_metadata_overrides a ON a.user_id=l.user_id AND a.work_id=l.work_id AND a.field='author'`
	}
	statement := `SELECT ` + columns + ` FROM books b JOIN user_folders uf ON uf.folder_id=b.folder_id
 LEFT JOIN user_book_works l ON l.user_id=uf.user_id AND l.book_id=b.id` + joins + `
 WHERE uf.user_id=$1 AND b.status='active'`
	args := []any{user}
	if query.BookID != "" {
		statement += " AND b.id=$2"
		args = append(args, query.BookID)
	}
	if query.MembersOnly {
		statement += ` AND EXISTS (SELECT 1 FROM work_metadata_overrides m WHERE m.user_id=l.user_id
 AND m.work_id=l.work_id AND m.field='collections' AND m.value <> 'null')`
	}
	rows, err := db.QueryContext(ctx, statement+" ORDER BY b.created_at DESC,b.id DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []store.CollectionBook
	for rows.Next() {
		var b store.CollectionBook
		if query.IDsOnly {
			if err := rows.Scan(&b.ID, &b.WorkID); err != nil {
				return nil, err
			}
			books = append(books, b)
			continue
		}
		var title, author string
		if err := rows.Scan(&b.ID, &b.WorkID, &b.Title, &b.MediaType, &b.Author, &title, &author); err != nil {
			return nil, err
		}
		raw := map[string]string{"title": title, "author": author}
		b.Title = store.OverrideTitle(raw, b.Title)
		if v, ok := store.OverrideText(raw, "author"); ok {
			b.Author = v
		}
		books = append(books, b)
	}
	return books, rows.Err()
}
