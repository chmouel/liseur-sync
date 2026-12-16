package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// AppendOps appends a batch of ops in one immediate transaction.
// Per-item results: "applied" (new seq assigned), "duplicate" (same
// op_id, same payload — returns the original seq), "conflict" (same
// op_id, different payload). seq is per-user, gap-free, assigned from
// seq_counters.
func (s *Store) AppendOps(ctx context.Context, userID, deviceID string, ops []store.Op) ([]store.OpResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := lockWorkGraph(ctx, tx, userID); err != nil {
		return nil, err
	}
	results, err := s.appendOpsTx(ctx, tx, userID, deviceID, ops)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if store.AnyOpApplied(results) {
		s.Notify(userID, store.TopicPositions)
	}
	return results, nil
}

func (s *Store) appendOpsTx(ctx context.Context, tx *sql.Tx, userID, deviceID string, ops []store.Op) ([]store.OpResult, error) {
	// One seq counter bump per new op, inside this transaction.
	results := make([]store.OpResult, len(ops))
	now := formatTime(time.Now())

	for i, o := range ops {
		results[i] = store.OpResult{OpID: o.OpID, Status: "applied"}

		// Existing op with this id?
		var existSeq int64
		var existFound bool
		err := tx.QueryRowContext(ctx,
			`SELECT seq FROM ops WHERE user_id = ? AND op_id = ?`, userID, o.OpID).Scan(&existSeq)
		switch {
		case err == nil:
			existFound = true
		case errors.Is(err, sql.ErrNoRows):
		default:
			return nil, err
		}
		if existFound {
			// Compare payload: work, edition, device, client_ts, progression,
			// locator, foreign_pos, origin.
			same, err := s.sameOp(ctx, tx, userID, o, deviceID)
			if err != nil {
				return nil, err
			}
			if same {
				results[i].Status = "duplicate"
				results[i].Seq = existSeq
			} else {
				results[i].Status = "conflict"
				results[i].Reason = "op_id reused with a different payload"
			}
			continue
		}

		// Only a genuinely new op needs its work to exist right now; a
		// replay was judged above, so a duplicate stays a duplicate even
		// after its work was deleted.
		if ok, err := workExistsTx(ctx, tx, userID, o.WorkID); err != nil {
			return nil, err
		} else if !ok {
			return nil, store.UnknownWork("op", o.OpID, i, o.WorkID)
		}
		if o.EditionSHA != nil {
			if ok, err := editionExistsTx(ctx, tx, userID, o.WorkID, *o.EditionSHA); err != nil {
				return nil, err
			} else if !ok {
				return nil, store.UnknownEdition("op", o.OpID, i, o.WorkID)
			}
		}

		// Assign next seq atomically.
		if o.ExpectedSeq != nil {
			var newest int64
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq),0) FROM ops WHERE user_id = ? AND work_id = ?`, userID, o.WorkID).Scan(&newest); err != nil {
				return nil, err
			}
			if newest != *o.ExpectedSeq {
				return nil, store.ErrConflict
			}
		}
		var seq int64
		err = tx.QueryRowContext(ctx,
			`INSERT INTO seq_counters (user_id, next_seq) VALUES (?, 2)
			 ON CONFLICT(user_id) DO UPDATE SET next_seq = next_seq + 1
			 RETURNING next_seq - 1`, userID).Scan(&seq)
		if err != nil {
			return nil, err
		}

		_, err = tx.ExecContext(ctx,
			`INSERT INTO ops (user_id, seq, op_id, work_id, edition_sha, device_id,
			                  client_ts, progression, locator_json, foreign_pos,
			                  origin, origin_alias, received_at, kind, reading_status, coverage)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, seq, o.OpID, o.WorkID, nullStr(o.EditionSHA), deviceID,
			formatTime(o.ClientTS), o.Progression, o.LocatorJSON,
			nullStr(o.ForeignPos), string(o.Origin), nullStr(o.OriginAlias), now,
			string(store.StoredKind(o.Kind)), nullStr(optStr(o.ReadingStatus)),
			nullStr(optStr(o.Coverage)))
		if err != nil {
			return nil, err
		}
		results[i].Seq = seq
	}
	return results, nil
}

func (s *Store) AppendKosyncOp(ctx context.Context, userID, partialMD5, deviceID string, op store.Op) (store.OpResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return store.OpResult{}, err
	}
	defer tx.Rollback()
	if err := lockWorkGraph(ctx, tx, userID); err != nil {
		return store.OpResult{}, err
	}
	workID, _, err := createPendingWorkTx(ctx, tx, userID, partialMD5)
	if err != nil {
		return store.OpResult{}, err
	}
	op.WorkID = workID
	results, err := s.appendOpsTx(ctx, tx, userID, deviceID, []store.Op{op})
	if err != nil {
		return store.OpResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return store.OpResult{}, err
	}
	if store.AnyOpApplied(results) {
		s.Notify(userID, store.TopicPositions)
	}
	return results[0], nil
}

// sameOp reports whether an incoming op's payload matches the stored
// one for the same op_id.
func (s *Store) sameOp(ctx context.Context, tx *sql.Tx, userID string, o store.Op, deviceID string) (bool, error) {
	var (
		workID, devID, clientTS, origin, kind string
		edSHA, fpos, oalias, status           sql.NullString
		coverage                              sql.NullString
		prog                                  float64
		locator                               []byte
	)
	err := tx.QueryRowContext(ctx,
		`SELECT work_id, edition_sha, device_id, client_ts, progression, locator_json, foreign_pos, origin, origin_alias,
		        kind, reading_status, coverage
		 FROM ops WHERE user_id = ? AND op_id = ?`, userID, o.OpID).
		Scan(&workID, &edSHA, &devID, &clientTS, &prog, &locator, &fpos, &origin, &oalias,
			&kind, &status, &coverage)
	if err != nil {
		return false, err
	}
	if workID != o.WorkID || devID != deviceID || prog != o.Progression ||
		clientTS != formatTime(o.ClientTS) || origin != string(o.Origin) ||
		kind != string(store.StoredKind(o.Kind)) ||
		status.String != string(o.ReadingStatus) || status.Valid != (o.ReadingStatus != "") ||
		coverage.String != string(o.Coverage) || coverage.Valid != (o.Coverage != "") {
		return false, nil
	}
	if (edSHA.Valid != (o.EditionSHA != nil)) || (edSHA.Valid && edSHA.String != *o.EditionSHA) {
		return false, nil
	}
	if (fpos.Valid != (o.ForeignPos != nil)) || (fpos.Valid && fpos.String != *o.ForeignPos) {
		return false, nil
	}
	if (oalias.Valid != (o.OriginAlias != nil)) || (oalias.Valid && oalias.String != *o.OriginAlias) {
		return false, nil
	}
	if string(locator) != string(o.LocatorJSON) {
		return false, nil
	}
	return true, nil
}

const opCols = `user_id, seq, op_id, work_id, edition_sha, device_id, client_ts,
                progression, locator_json, foreign_pos, origin, origin_alias, received_at,
                kind, reading_status, coverage`

// Ownership groups survive edition and legacy-alias splits. Equal
// progressions retain the first report rather than moving on every echo.
const furthestRank = `ROW_NUMBER() OVER (
	PARTITION BY work_id, edition_sha, origin_alias
	ORDER BY progression DESC, seq ASC)`

// aboveFurthestFloor drops candidates a reader forgot (ADR-0054): an op
// at or below its work's furthest_floor is still in the log but no
// longer ranks. It reads the work through the op's own user_id, so it
// can never consult another account's floor.
const aboveFurthestFloor = `seq > (SELECT w.furthest_floor FROM works w
	WHERE w.user_id = ops.user_id AND w.id = ops.work_id)`

// statusOpsTx returns a work's newest status acts, newest first, inside
// the caller's snapshot (ADR-0066). They travel beside the positions so a
// reader seeding a book learns the explicit choice in the same read as
// the place it resumes from.
func statusOpsTx(ctx context.Context, db querier, userID, workID string, limit int) ([]store.Op, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops
		 WHERE user_id = ? AND work_id = ? AND kind = 'status'
		 ORDER BY seq DESC LIMIT ?`, userID, workID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Op
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func furthestOpsTx(ctx context.Context, tx *sql.Tx, userID, workID string) ([]store.Op, error) {
	where := `user_id = ? AND kind = 'position'`
	args := []any{userID}
	if workID != "" {
		where += ` AND work_id = ?`
		args = append(args, workID)
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT `+opCols+` FROM (
			SELECT `+opCols+`, `+furthestRank+` AS furthest_rank FROM ops
			WHERE `+where+` AND progression >= 0 AND progression <= 1
			  AND `+aboveFurthestFloor+`
		) ranked WHERE furthest_rank = 1 ORDER BY work_id, progression DESC, seq`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Op
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Changes returns ops with seq > since, paginated, plus high-water mark
// and compaction-horizon signaling.
//
// High water, horizon and the page come from one read transaction. Read
// separately, a compaction committing in between could pass the horizon
// check and then delete rows out of the page, handing the client a
// cursor past a gap it will never learn about — the exact thing the
// horizon exists to prevent.
func (s *Store) Changes(ctx context.Context, userID string, since int64, limit int) (store.ChangesPage, error) {
	var page store.ChangesPage
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) FROM ops WHERE user_id = ?`, userID).Scan(&page.HighWater); err != nil {
		return page, err
	}
	var horizon int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(horizon, 0) FROM compaction_state WHERE user_id = ?`, userID).Scan(&horizon); err != nil &&
		!errors.Is(err, sql.ErrNoRows) {
		return page, err
	}
	if since < horizon {
		page.ResyncNeeded = true
		return page, nil
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops WHERE user_id = ? AND seq > ? ORDER BY seq LIMIT ?`,
		userID, since, limit+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return page, err
		}
		page.Ops = append(page.Ops, o)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Ops) > limit {
		page.HasMore = true
		page.Ops = page.Ops[:limit]
	}
	rows.Close()
	page.FurthestFloors, err = furthestFloorsTx(ctx, tx, userID)
	return page, err
}

// Positions returns the most recent position ops for a work (newest
// first). A status act is not a move, so it is not here; it travels in
// changes and heads (ADR-0066).
func (s *Store) Positions(ctx context.Context, userID, workID string, limit int) ([]store.Op, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops WHERE user_id = ? AND work_id = ? AND kind = 'position' ORDER BY seq DESC LIMIT ?`,
		userID, workID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Op
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) PositionSnapshot(ctx context.Context, userID, workID string, limit int) (store.PositionSnapshot, error) {
	var snapshot store.PositionSnapshot
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return snapshot, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops WHERE user_id = ? AND work_id = ? AND kind = 'position' ORDER BY seq DESC LIMIT ?`,
		userID, workID, limit)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return snapshot, err
		}
		snapshot.Ops = append(snapshot.Ops, o)
	}
	if err := rows.Err(); err != nil {
		return snapshot, err
	}
	if err := rows.Close(); err != nil {
		return snapshot, err
	}
	snapshot.Furthest, err = furthestOpsTx(ctx, tx, userID, workID)
	if err != nil {
		return snapshot, err
	}
	status, err := statusOpsTx(ctx, tx, userID, workID, 1)
	if err != nil {
		return snapshot, err
	}
	snapshot.Status = status
	err = tx.QueryRowContext(ctx,
		`SELECT furthest_floor FROM works WHERE user_id = ? AND id = ?`,
		userID, workID).Scan(&snapshot.FurthestFloor)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return snapshot, err
}

// HeadsFor returns the newest op of each kind per (work, device) plus
// the snapshot high-water mark, all from one read transaction. The kinds
// are separate heads on purpose: a status act is not a move, so letting
// one hide a device's newest position would leave a resync without the
// place that device is at (ADR-0066).
func (s *Store) HeadsFor(ctx context.Context, userID string) (store.Heads, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return store.Heads{}, err
	}
	defer tx.Rollback()
	var h store.Heads
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) FROM ops WHERE user_id = ?`, userID).Scan(&h.SnapshotSeq); err != nil {
		return h, err
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops o
		 WHERE user_id = ? AND seq = (
		     SELECT MAX(seq) FROM ops o2
		     WHERE o2.user_id = o.user_id AND o2.work_id = o.work_id
		       AND o2.device_id = o.device_id AND o2.kind = o.kind)
		 ORDER BY work_id, device_id, kind`, userID)
	if err != nil {
		return h, err
	}
	defer rows.Close()
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return h, err
		}
		h.Ops = append(h.Ops, o)
	}
	if err := rows.Err(); err != nil {
		return h, err
	}
	if err := rows.Close(); err != nil {
		return h, err
	}
	h.Furthest, err = furthestOpsTx(ctx, tx, userID, "")
	if err != nil {
		return h, err
	}
	h.FurthestFloors, err = furthestFloorsTx(ctx, tx, userID)
	return h, err
}

// furthestFloorsTx returns the forgotten floor of every work that has
// one (ADR-0054), inside the caller's snapshot.
func furthestFloorsTx(ctx context.Context, tx *sql.Tx, userID string) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, furthest_floor FROM works WHERE user_id = ? AND furthest_floor > 0`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out map[string]int64
	for rows.Next() {
		var id string
		var floor int64
		if err := rows.Scan(&id, &floor); err != nil {
			return nil, err
		}
		if out == nil {
			out = make(map[string]int64)
		}
		out[id] = floor
	}
	return out, rows.Err()
}

// ForgetFurthest raises a work's furthest floor (ADR-0054), so every
// furthest candidate at or below it stops counting and later reading
// counts again. uptoSeq is clamped to the newest op the work holds, so a
// floor can never hide an op not yet written; the floor never falls, so
// repeating a request changes nothing. The op log is not touched.
func (s *Store) ForgetFurthest(ctx context.Context, userID, workID string, uptoSeq int64) (int64, error) {
	if uptoSeq < 0 {
		return 0, store.ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := lockWorkGraph(ctx, tx, userID); err != nil {
		return 0, err
	}
	var floor, newest int64
	err = tx.QueryRowContext(ctx,
		`SELECT furthest_floor,
		        (SELECT COALESCE(MAX(seq), 0) FROM ops WHERE user_id = ? AND work_id = ?)
		 FROM works WHERE user_id = ? AND id = ?`,
		userID, workID, userID, workID).Scan(&floor, &newest)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, store.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	target := min(uptoSeq, newest)
	if target <= floor {
		return floor, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE works SET furthest_floor = ? WHERE user_id = ? AND id = ?`,
		target, userID, workID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	s.Notify(userID, store.TopicPositions)
	return target, nil
}

func (s *Store) CompactionHorizon(ctx context.Context, userID string) (int64, error) {
	var h int64
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(horizon, 0) FROM compaction_state WHERE user_id = ?`, userID).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return h, err
}

// PendingInferenceOps returns every unmaterialized kosync op, including
// recent ones needed to decide whether an older group is truly closed.
func (s *Store) PendingInferenceOps(ctx context.Context, userID string) ([]store.Op, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+opCols+` FROM ops
		 WHERE user_id = ? AND origin = 'kosync' AND inferred_session_id IS NULL
 AND NOT EXISTS (SELECT 1 FROM kosync_devices kd
                 WHERE kd.user_id = ops.user_id AND ops.device_id = 'kosync:' || kd.device_slot
                   AND kd.measured_sessions_from IS NOT NULL AND ops.received_at >= kd.measured_sessions_from)
		 ORDER BY device_id, work_id, received_at, seq`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Op
	for rows.Next() {
		o, err := scanOp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Compact reduces ops older than the cutoff to daily
// last-op-per-(work, device, kind) snapshots, preserving every
// (work, device) head of each kind and each ownership group's furthest
// op, regardless of age.
// The horizon is the greatest seq any compaction has deleted; replacing
// an older retained peak must not lower it. Clients with since < horizon get
// resync_required. seq is never renumbered.
func (s *Store) Compact(ctx context.Context, userID string, olderThan time.Time) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := lockWorkGraph(ctx, tx, userID); err != nil {
		return 0, err
	}
	cut := formatTime(olderThan)

	rows, err := tx.QueryContext(ctx,
		`DELETE FROM ops
		 WHERE user_id = ? AND received_at < ?
		 AND (origin <> 'kosync' OR inferred_session_id IS NOT NULL OR EXISTS (SELECT 1 FROM kosync_devices kd
                 WHERE kd.user_id = ops.user_id AND ops.device_id = 'kosync:' || kd.device_slot
                   AND kd.measured_sessions_from IS NOT NULL AND ops.received_at >= kd.measured_sessions_from))
		 AND seq NOT IN (
		     -- keep daily last-op snapshots, one per kind: the day's last
		     -- position and the day's last choice are different facts
		     SELECT MAX(seq) FROM ops o2
		     WHERE o2.user_id = ops.user_id AND o2.received_at < ?
		     GROUP BY o2.work_id, o2.device_id, o2.kind, substr(o2.received_at, 1, 10))
		 AND seq NOT IN (
		     -- keep heads per (work, device, kind)
		     SELECT MAX(seq) FROM ops o3
		     WHERE o3.user_id = ops.user_id
		     GROUP BY o3.work_id, o3.device_id, o3.kind)
		 AND seq NOT IN (
		     SELECT seq FROM (
		         SELECT seq, `+furthestRank+` AS furthest_rank FROM ops
		         WHERE user_id = ? AND progression >= 0 AND progression <= 1
		           AND kind = 'position'
		           AND `+aboveFurthestFloor+`
		     ) ranked WHERE furthest_rank = 1)
		 RETURNING seq`, userID, cut, cut, userID)
	if err != nil {
		return 0, err
	}
	var horizon int64
	for rows.Next() {
		var seq int64
		if err := rows.Scan(&seq); err != nil {
			rows.Close()
			return 0, err
		}
		if seq > horizon {
			horizon = seq
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	if horizon == 0 {
		return 0, tx.Commit()
	}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO compaction_state (user_id, horizon) VALUES (?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET horizon = MAX(compaction_state.horizon, excluded.horizon)
		 RETURNING horizon`,
		userID, horizon).Scan(&horizon); err != nil {
		return 0, err
	}
	return horizon, tx.Commit()
}
