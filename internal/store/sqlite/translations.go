package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// workTranslationCols is the column list a pull reads. The push does
// not share it: it writes every column by name and reads only the one it
// compares, so the two cannot drift in a way a scan would hide.
const workTranslationCols = `key, translation, device_id, updated_at`

// scanWorkTranslation scans one row.
func scanWorkTranslation(row interface{ Scan(...any) error }) (store.WorkTranslation, error) {
	var t store.WorkTranslation
	var updatedAt string
	if err := row.Scan(&t.Key, &t.Translation, &t.DeviceID, &updatedAt); err != nil {
		return t, err
	}
	var err error
	if t.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return t, err
	}
	return t, nil
}

// stampWorkTranslationTx returns the stamp a write under [tx] carries:
// the clock's now, unless the user's high-water mark stands at or
// beyond it — a clock stepped back, or two writes within one tick — in
// which case just past the mark. A stamp behind one a pull already
// returned would hide the row behind that pull's cursor for good, so
// stamps only ever move forward. The mark is its own row rather than
// the rows' maximum: the rows are a cache that eviction and work
// deletion take freely, and a mark that left with them would let a
// stepped-back clock write under a cursor another work's pull still
// holds. On first use the mark is seeded from the rows, for databases
// that grew before it existed.
func stampWorkTranslationTx(ctx context.Context, tx *sql.Tx, userID string, now time.Time) (string, error) {
	var high sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT high FROM work_translation_stamps WHERE user_id = ?`, userID).
		Scan(&high)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if !high.Valid {
		// Seeded from the rows, not trusted again after that.
		if err := tx.QueryRowContext(ctx,
			`SELECT MAX(updated_at) FROM work_translations WHERE user_id = ?`, userID).
			Scan(&high); err != nil {
			return "", err
		}
	}
	if high.Valid {
		if at, err := parseTime(high.String); err == nil && !now.After(at) {
			now = at.Add(time.Nanosecond)
		}
	}
	stamped := formatTime(now)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO work_translation_stamps (user_id, high) VALUES (?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET high = excluded.high`,
		userID, stamped); err != nil {
		return "", err
	}
	return stamped, nil
}

// PushWorkTranslations applies one batch atomically: insert if absent,
// update only when the text differs, evict over budget. See the Store
// interface for the contract.
func (s *Store) PushWorkTranslations(
	ctx context.Context, userID, workID, deviceID string,
	items []store.WorkTranslationWrite, budgetBytes int64,
) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if err := lockWorkGraph(ctx, tx, userID); err != nil {
			return err
		}
		if exists, err := workExistsTx(ctx, tx, userID, workID); err != nil {
			return err
		} else if !exists {
			// The work is named by the path, not by an item, so the
			// refusal names the batch's first key: enough for a client
			// to log which push to set aside, and the work_id is what
			// it actually acts on.
			id := ""
			if len(items) > 0 {
				id = items[0].Key
			}
			return store.UnknownWork("translation", id, 0, workID)
		}
		stamped, err := stampWorkTranslationTx(ctx, tx, userID, time.Now())
		if err != nil {
			return err
		}
		for _, item := range items {
			var stored string
			err := tx.QueryRowContext(ctx,
				`SELECT translation FROM work_translations
				 WHERE user_id = ? AND work_id = ? AND key = ?`,
				userID, workID, item.Key).Scan(&stored)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO work_translations (user_id, work_id, key, translation,
					         device_id, updated_at)
					 VALUES (?, ?, ?, ?, ?, ?)`,
					userID, workID, item.Key, item.Translation, deviceID, stamped); err != nil {
					return err
				}
			case err != nil:
				return err
			case stored != item.Translation:
				// Last write wins, and only a real change is a write:
				// an identical push touches nothing, so updated_at does
				// not move and no puller ever re-downloads a row it
				// already holds.
				if _, err := tx.ExecContext(ctx,
					`UPDATE work_translations SET translation = ?, device_id = ?, updated_at = ?
					 WHERE user_id = ? AND work_id = ? AND key = ?`,
					item.Translation, deviceID, stamped,
					userID, workID, item.Key); err != nil {
					return err
				}
			}
		}
		return evictWorkTranslationsTx(ctx, tx, userID, budgetBytes)
	})
}

// evictWorkTranslationsTx enforces the per-user byte budget, evicting
// the oldest-updated rows first. Inside the push transaction, so two
// concurrent pushes cannot both spend the same headroom; and after the
// inserts, so a fresh row an eviction takes was the oldest thing there.
func evictWorkTranslationsTx(ctx context.Context, tx *sql.Tx, userID string, budgetBytes int64) error {
	if budgetBytes <= 0 {
		return nil
	}
	for {
		var total sql.NullInt64
		// The budget is bytes and so is the measure: LENGTH counts
		// characters and stops at an embedded NUL, which a value full
		// of them would spend none of — CAST to BLOB counts what is
		// actually stored. The hash rides along in the measure so a row
		// of tiny text still spends its share and the row count stays
		// bounded too.
		if err := tx.QueryRowContext(ctx,
			`SELECT SUM(LENGTH(CAST(key AS BLOB)) + LENGTH(CAST(translation AS BLOB))) FROM work_translations WHERE user_id = ?`,
			userID).Scan(&total); err != nil {
			return err
		}
		excess := total.Int64 - budgetBytes
		if excess <= 0 {
			return nil
		}
		// A page of the oldest rows, rowid and length only, deleted by
		// id: the delete cannot race a re-read of the same ordering,
		// and a budget far over draws a handful of pages rather than one
		// query per row. The key rides along in the ordering so rows
		// sharing a timestamp leave in a deterministic order.
		rows, err := tx.QueryContext(ctx,
			`SELECT rowid, LENGTH(CAST(key AS BLOB)) + LENGTH(CAST(translation AS BLOB)) FROM work_translations
			 WHERE user_id = ? ORDER BY updated_at, key LIMIT 100`,
			userID)
		if err != nil {
			return err
		}
		type victim struct {
			id    int64
			bytes int64
		}
		var victims []victim
		var freed int64
		for rows.Next() {
			var v victim
			if err := rows.Scan(&v.id, &v.bytes); err != nil {
				rows.Close()
				return err
			}
			victims = append(victims, v)
			freed += v.bytes
			if freed >= excess {
				break
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(victims) == 0 {
			return nil
		}
		for _, v := range victims {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM work_translations WHERE rowid = ?`, v.id); err != nil {
				return err
			}
		}
	}
}

// DeleteWorkTranslations drops one work's cached translations. See the
// Store interface for the contract. Under the work-graph lock, like a
// push, so a clear cannot interleave with a merge carrying the same
// rows to another work.
func (s *Store) DeleteWorkTranslations(ctx context.Context, userID, workID string) (int64, error) {
	var n int64
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if err := lockWorkGraph(ctx, tx, userID); err != nil {
			return err
		}
		if exists, err := workExistsTx(ctx, tx, userID, workID); err != nil {
			return err
		} else if !exists {
			return store.ErrNotFound
		}
		res, err := tx.ExecContext(ctx,
			`DELETE FROM work_translations WHERE user_id = ? AND work_id = ?`, userID, workID)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n, err
}

// DeleteAllWorkTranslations drops the user's whole translation cache.
func (s *Store) DeleteAllWorkTranslations(ctx context.Context, userID string) (int64, error) {
	var n int64
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		if err := lockWorkGraph(ctx, tx, userID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx,
			`DELETE FROM work_translations WHERE user_id = ?`, userID)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n, err
}

// PullWorkTranslations returns one page of a work's rows, strictly after
// the cursor, in (updated_at, key) order. See the Store interface for
// the contract.
func (s *Store) PullWorkTranslations(
	ctx context.Context, userID, workID, after string, limit int,
) (store.WorkTranslationPage, error) {
	var page store.WorkTranslationPage
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM works WHERE user_id = ? AND id = ?`, userID, workID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return page, store.ErrNotFound
	}
	if err != nil {
		return page, err
	}
	at, key, ok := store.SplitWorkTranslationCursor(after)
	if after != "" && !ok {
		return page, store.ErrInvalidInput
	}
	query := `SELECT ` + workTranslationCols + ` FROM work_translations
	          WHERE user_id = ? AND work_id = ?`
	args := []any{userID, workID}
	if after != "" {
		// formatTime is fixed-width and UTC, so string comparison on it
		// is chronological comparison — the property the cursor format
		// is chosen for.
		stamp := formatTime(at)
		query += ` AND (updated_at, key) > (?, ?)`
		args = append(args, stamp, key)
	}
	query += ` ORDER BY updated_at, key LIMIT ?`
	args = append(args, limit+1)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		t, err := scanWorkTranslation(rows)
		if err != nil {
			return page, err
		}
		page.Translations = append(page.Translations, t)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Translations) > limit {
		page.HasMore = true
		page.Translations = page.Translations[:limit]
	}
	if n := len(page.Translations); n > 0 {
		page.NextCursor = store.WorkTranslationCursor(page.Translations[n-1])
	}
	return page, nil
}

// moveWorkTranslationsTx carries one work's cached sentence
// translations to another work, inside a merge. Key collisions keep the
// survivor's row; what moves is stamped beyond anything the user holds,
// so a pull cursor on the survivor discovers it. A split does not call
// this: a translation is keyed by content, not by edition, so it stays
// with the work it was pushed to.
func moveWorkTranslationsTx(ctx context.Context, tx *sql.Tx, userID, fromWorkID, intoWorkID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM work_translations WHERE user_id = ? AND work_id = ? AND key IN
		   (SELECT key FROM work_translations WHERE user_id = ? AND work_id = ?)`,
		userID, fromWorkID, userID, intoWorkID); err != nil {
		return err
	}
	stamped, err := stampWorkTranslationTx(ctx, tx, userID, time.Now())
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE work_translations SET work_id = ?, updated_at = ? WHERE user_id = ? AND work_id = ?`,
		intoWorkID, stamped, userID, fromWorkID)
	return err
}

func (s *Store) TranslationHeads(ctx context.Context, userID string, workIDs ...string) (map[string]string, error) {
	query := `SELECT w.id, (
            SELECT t.updated_at || ' ' || t.key FROM work_translations t
            WHERE t.user_id = w.user_id AND t.work_id = w.id
            ORDER BY t.updated_at DESC, t.key DESC LIMIT 1
        ) FROM works w WHERE w.user_id = ?`
	args := []any{userID}
	if len(workIDs) > 0 {
		ids, err := json.Marshal(workIDs)
		if err != nil {
			return nil, err
		}
		query += ` AND w.id IN (SELECT value FROM json_each(?))`
		args = append(args, string(ids))
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	heads := make(map[string]string)
	for rows.Next() {
		var id string
		var cursor sql.NullString
		if err := rows.Scan(&id, &cursor); err != nil {
			return nil, err
		}
		if cursor.Valid {
			heads[id] = cursor.String
		}
	}
	return heads, rows.Err()
}
