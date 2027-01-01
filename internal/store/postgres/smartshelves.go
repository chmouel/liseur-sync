package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

type smartShelfRow interface {
	Scan(...any) error
}

func scanSmartShelf(row smartShelfRow) (store.SmartShelf, error) {
	var shelf store.SmartShelf
	var createdAt, updatedAt int64
	var deletedAt sql.NullInt64
	if err := row.Scan(
		&shelf.ID, &shelf.Name, &shelf.Icon, &shelf.Definition,
		&shelf.DisplayOrder, &shelf.Revision, &createdAt, &updatedAt, &deletedAt,
	); err != nil {
		return store.SmartShelf{}, err
	}
	shelf.CreatedAt = time.UnixMilli(createdAt).UTC()
	shelf.UpdatedAt = time.UnixMilli(updatedAt).UTC()
	if deletedAt.Valid {
		at := time.UnixMilli(deletedAt.Int64).UTC()
		shelf.DeletedAt = &at
	}
	return shelf, nil
}

const smartShelfColumns = `id, name, icon, definition, display_order, revision, created_at, updated_at, deleted_at`

func (s *Store) SmartShelf(ctx context.Context, userID, shelfID string) (store.SmartShelf, error) {
	shelf, err := scanSmartShelf(s.db.QueryRowContext(ctx,
		q(`SELECT `+smartShelfColumns+` FROM smart_shelves WHERE user_id = ? AND id = ?`), userID, shelfID))
	if errors.Is(err, sql.ErrNoRows) {
		return store.SmartShelf{}, store.ErrNotFound
	}
	return shelf, err
}

func (s *Store) ListSmartShelves(ctx context.Context, userID string) ([]store.SmartShelf, error) {
	rows, err := s.db.QueryContext(ctx, q(`SELECT `+smartShelfColumns+` FROM smart_shelves WHERE user_id = ? `+
		`ORDER BY CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END, display_order, id`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []store.SmartShelf{}
	for rows.Next() {
		shelf, err := scanSmartShelf(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, shelf)
	}
	return out, rows.Err()
}

func (s *Store) SaveSmartShelf(
	ctx context.Context, userID string, shelf store.SmartShelf, expectedRevision int64,
) (store.SmartShelf, error) {
	var saved store.SmartShelf
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		current, err := scanSmartShelf(tx.QueryRowContext(ctx,
			q(`SELECT `+smartShelfColumns+` FROM smart_shelves WHERE user_id = ? AND id = ? FOR UPDATE`), userID, shelf.ID))
		if errors.Is(err, sql.ErrNoRows) {
			if expectedRevision != 0 {
				return store.ErrNotFound
			}
			now := time.Now().UTC().Truncate(time.Millisecond)
			result, err := tx.ExecContext(ctx, q(`INSERT INTO smart_shelves
				(user_id, id, name, icon, definition, display_order, revision, created_at, updated_at, deleted_at)
				VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, NULL)
				ON CONFLICT (user_id, id) DO NOTHING`), userID, shelf.ID, shelf.Name, shelf.Icon,
				shelf.Definition, shelf.DisplayOrder, now.UnixMilli(), now.UnixMilli())
			if err != nil {
				return err
			}
			inserted, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if inserted == 0 {
				current, err = scanSmartShelf(tx.QueryRowContext(ctx,
					q(`SELECT `+smartShelfColumns+` FROM smart_shelves WHERE user_id = ? AND id = ? FOR UPDATE`), userID, shelf.ID))
				if err != nil {
					return err
				}
				if current.DeletedAt != nil {
					return store.ErrInvalidTransition
				}
				if current.Revision != expectedRevision+1 || !current.SameContent(shelf) {
					return store.ErrStaleRevision
				}
				saved = current
				return nil
			}
			saved = shelf
			saved.Revision = 1
			saved.CreatedAt = now
			saved.UpdatedAt = now
			return nil
		}
		if err != nil {
			return err
		}
		if current.DeletedAt != nil {
			return store.ErrInvalidTransition
		}
		if current.Revision != expectedRevision {
			if current.Revision == expectedRevision+1 && current.SameContent(shelf) {
				saved = current
				return nil
			}
			return store.ErrStaleRevision
		}
		now := time.Now().UTC().Truncate(time.Millisecond)
		shelf.Revision = current.Revision + 1
		shelf.CreatedAt = current.CreatedAt
		shelf.UpdatedAt = now
		result, err := tx.ExecContext(ctx, q(`UPDATE smart_shelves SET name = ?, icon = ?, definition = ?,
			display_order = ?, revision = ?, updated_at = ? WHERE user_id = ? AND id = ? AND revision = ? AND deleted_at IS NULL`),
			shelf.Name, shelf.Icon, shelf.Definition, shelf.DisplayOrder, shelf.Revision,
			now.UnixMilli(), userID, shelf.ID, current.Revision)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if changed != 1 {
			return store.ErrStaleRevision
		}
		saved = shelf
		return nil
	})
	return saved, err
}

func (s *Store) DeleteSmartShelf(
	ctx context.Context, userID, shelfID string, expectedRevision int64,
) (store.SmartShelf, error) {
	var saved store.SmartShelf
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		current, err := scanSmartShelf(tx.QueryRowContext(ctx,
			q(`SELECT `+smartShelfColumns+` FROM smart_shelves WHERE user_id = ? AND id = ? FOR UPDATE`), userID, shelfID))
		if errors.Is(err, sql.ErrNoRows) {
			return store.ErrNotFound
		}
		if err != nil {
			return err
		}
		if current.DeletedAt != nil {
			saved = current
			return nil
		}
		if current.Revision != expectedRevision {
			return store.ErrStaleRevision
		}
		now := time.Now().UTC().Truncate(time.Millisecond)
		result, err := tx.ExecContext(ctx, q(`UPDATE smart_shelves SET deleted_at = ?, updated_at = ?, revision = revision + 1
			WHERE user_id = ? AND id = ? AND revision = ? AND deleted_at IS NULL`),
			now.UnixMilli(), now.UnixMilli(), userID, shelfID, current.Revision)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if changed != 1 {
			return store.ErrStaleRevision
		}
		current.Revision++
		current.UpdatedAt = now
		current.DeletedAt = &now
		saved = current
		return nil
	})
	return saved, err
}

func (s *Store) ReorderSmartShelves(
	ctx context.Context, userID string, shelfIDs []string, revisions map[string]int64,
) ([]store.SmartShelf, error) {
	var ordered []store.SmartShelf
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, q(`SELECT `+smartShelfColumns+` FROM smart_shelves
			WHERE user_id = ? AND deleted_at IS NULL ORDER BY display_order, id FOR UPDATE`), userID)
		if err != nil {
			return err
		}
		current := make(map[string]store.SmartShelf)
		for rows.Next() {
			shelf, err := scanSmartShelf(rows)
			if err != nil {
				rows.Close()
				return err
			}
			current[shelf.ID] = shelf
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if len(shelfIDs) != len(current) || len(revisions) != len(current) {
			return store.ErrInvalidInput
		}
		seen := make(map[string]bool, len(shelfIDs))
		for _, id := range shelfIDs {
			shelf, ok := current[id]
			if !ok || seen[id] || revisions[id] != shelf.Revision {
				if ok && revisions[id] != shelf.Revision {
					return store.ErrStaleRevision
				}
				return store.ErrInvalidInput
			}
			seen[id] = true
		}
		now := time.Now().UTC().Truncate(time.Millisecond)
		for position, id := range shelfIDs {
			shelf := current[id]
			if shelf.DisplayOrder != position {
				_, err := tx.ExecContext(ctx, q(`UPDATE smart_shelves SET display_order = ?, revision = revision + 1, updated_at = ?
					WHERE user_id = ? AND id = ? AND revision = ? AND deleted_at IS NULL`),
					position, now.UnixMilli(), userID, id, shelf.Revision)
				if err != nil {
					return err
				}
				shelf.DisplayOrder = position
				shelf.Revision++
				shelf.UpdatedAt = now
			}
			ordered = append(ordered, shelf)
		}
		return nil
	})
	return ordered, err
}
