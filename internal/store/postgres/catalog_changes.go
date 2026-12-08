package postgres

import (
	"context"
	"database/sql"
	"strconv"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) CatalogChanges(ctx context.Context, userID, epoch string, since int64, limit int) (store.CatalogChanges, error) {
	var changes store.CatalogChanges
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return changes, err
	}
	defer func() { _ = tx.Rollback() }()
	var generation string
	var reset int64
	err = tx.QueryRowContext(ctx, q(`SELECT epoch, seq, COALESCE((SELECT MAX(seq) FROM catalog_reset WHERE scope IN ('', ?)), 0) FROM catalog_clock WHERE id=1`), userID).Scan(&generation, &changes.Sequence, &reset)
	if err != nil {
		return changes, err
	}
	changes.Epoch = generation + "-" + strconv.FormatInt(reset, 10)
	changes.Full = epoch != changes.Epoch || since > changes.Sequence || since < reset
	if !changes.Full && since < changes.Sequence {
		rows, err := tx.QueryContext(ctx, q(`SELECT DISTINCT c.book_id FROM catalog_changed_books c JOIN user_folders uf ON uf.folder_id=c.folder_id AND uf.user_id=? WHERE c.seq>? AND c.scope IN ('', ?) LIMIT ?`), userID, since, userID, limit+1)
		if err != nil {
			return changes, err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return changes, err
			}
			changes.BookIDs = append(changes.BookIDs, id)
		}
		if err := rows.Err(); err != nil {
			return changes, err
		}
		if len(changes.BookIDs) > limit {
			changes.Full = true
			changes.BookIDs = nil
		}
	}
	return changes, tx.Commit()
}
