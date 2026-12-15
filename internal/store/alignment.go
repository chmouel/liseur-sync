package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const AlignmentSchema = `
CREATE TABLE alignment_lock (id INTEGER PRIMARY KEY);
INSERT INTO alignment_lock VALUES(1);
CREATE TABLE alignment_jobs (
 id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 edition TEXT NOT NULL, recording TEXT NOT NULL, revision TEXT NOT NULL, generation TEXT NOT NULL, peer TEXT NOT NULL,
 source TEXT NOT NULL, cache_key TEXT NOT NULL, spec TEXT NOT NULL,
 state TEXT NOT NULL, stage TEXT NOT NULL DEFAULT '', percent INTEGER NOT NULL DEFAULT 0,
 attempt INTEGER NOT NULL DEFAULT 0, lease TEXT NOT NULL DEFAULT '', deadline BIGINT NOT NULL DEFAULT 0,
 created BIGINT NOT NULL, updated BIGINT NOT NULL, result TEXT NOT NULL DEFAULT '',
 coverage INTEGER NOT NULL DEFAULT 0);
CREATE UNIQUE INDEX alignment_user_active ON alignment_jobs(user_id) WHERE state IN ('queued','running');
CREATE INDEX alignment_lookup ON alignment_jobs(user_id,book_id,source,updated);
`

const AlignmentWindowsSchema = `
ALTER TABLE alignment_jobs ADD COLUMN clips INTEGER NOT NULL DEFAULT 0;
ALTER TABLE alignment_jobs ADD COLUMN priority INTEGER NOT NULL DEFAULT 0;
DROP INDEX alignment_user_active;
CREATE UNIQUE INDEX alignment_user_full ON alignment_jobs(user_id) WHERE priority=0 AND state IN ('queued','running');
CREATE INDEX alignment_history ON alignment_jobs(user_id,book_id,source,revision,state);
CREATE TABLE alignment_activity (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 source TEXT NOT NULL, generation TEXT NOT NULL, observed BIGINT NOT NULL,
 due BIGINT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(user_id,book_id,source));
CREATE INDEX alignment_due ON alignment_activity(due);
CREATE INDEX alignment_recent_positions ON ops(received_at) WHERE kind='position';
`

type Window struct {
	Center    int64 `json:"center_ms"`
	Sentence  *int  `json:"sentence,omitempty"`
	Automatic bool  `json:"automatic,omitempty"`
}

type AlignmentQueue struct {
	DB       *sql.DB
	Postgres bool
}

type AlignmentSpec struct {
	Window                                                                                            *Window `json:",omitempty"`
	User, Book, Source, Recording, Edition, Revision, Generation, Peer, Manifest, Language, Algorithm string
	Duration                                                                                          int64
	Count                                                                                             int
}

type AlignmentJob struct {
	Mode     string        `json:"mode"`
	ID       string        `json:"id"`
	Spec     AlignmentSpec `json:"-"`
	State    string        `json:"state"`
	Stage    string        `json:"stage"`
	Percent  int           `json:"percent"`
	Attempt  int           `json:"attempt"`
	Coverage int           `json:"coverage"`
	Place    int           `json:"queue_position,omitempty"`
	Created  int64         `json:"created_ms"`
	Updated  int64         `json:"updated_ms"`
}

var ErrQueueFull = errors.New("preparation queue full")

const columns = "id,spec,state,stage,percent,attempt,coverage,created,updated"

func scanJob(row interface{ Scan(...any) error }) (j AlignmentJob, err error) {
	var data string
	err = row.Scan(&j.ID, &data, &j.State, &j.Stage, &j.Percent, &j.Attempt, &j.Coverage, &j.Created, &j.Updated)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal([]byte(data), &j.Spec)
		j.Mode = "full"
		if j.Spec.Window != nil {
			j.Mode = "window"
		}
	}
	return
}

func (q *AlignmentQueue) Find(ctx context.Context, user, book, source, id string) (AlignmentJob, error) {
	j, e := scanJob(q.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE user_id=$1 AND book_id=$2 AND (source=$3 OR $3='') AND (id=$4 OR ($4='' AND priority=0)) ORDER BY CASE WHEN state IN ('queued','running') THEN 0 ELSE 1 END,updated DESC,created DESC,id DESC LIMIT 1", user, book, source, id))
	if e == nil && j.State == "queued" {
		e = q.DB.QueryRowContext(ctx, "SELECT count(*) FROM alignment_jobs WHERE state='queued' AND (priority>$1 OR (priority=$1 AND created<=$2))", j.Spec.priority(), j.Created).Scan(&j.Place)
	}
	return j, e
}

func (q *AlignmentQueue) Prepared(ctx context.Context, user, book, source, edition, recording, revision, peer string) (AlignmentJob, error) {
	return scanJob(q.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE user_id=$1 AND book_id=$2 AND source=$3 AND edition=$4 AND recording=$5 AND revision=$6 AND peer=$7 AND priority=0 AND state IN ('partial','ready') ORDER BY updated DESC LIMIT 1", user, book, source, edition, recording, revision, peer))
}

func (q *AlignmentQueue) Submit(ctx context.Context, id string, s AlignmentSpec) (AlignmentJob, error) {
	return q.SubmitWithHit(ctx, id, s, nil)
}

func (q *AlignmentQueue) SubmitWithHit(ctx context.Context, id string, s AlignmentSpec, hit *[4]int64) (AlignmentJob, error) {
	var empty AlignmentJob
	tx, e := q.DB.BeginTx(ctx, nil)
	if e != nil {
		return empty, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "UPDATE alignment_lock SET id=id WHERE id=1"); e != nil {
		return empty, e
	}
	data, _ := json.Marshal(s)
	keySpec := s
	if s.Window == nil {
		keySpec.Generation = ""
	} else {
		window := *s.Window
		window.Automatic = false
		keySpec.Window = &window
	}
	keyData, _ := json.Marshal(keySpec)
	key := fmt.Sprintf("%x", sha256.Sum256(keyData))
	if s.Window != nil {
		if _, e = tx.ExecContext(ctx, "UPDATE alignment_jobs SET state='cancelled',lease='' WHERE user_id=$1 AND book_id=$2 AND source=$3 AND priority=1 AND state='queued' AND cache_key<>$4", s.User, s.Book, s.Source, key); e != nil {
			return empty, e
		}
	}
	j, e := scanJob(tx.QueryRowContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE user_id=$1 AND cache_key=$2 AND state IN ('ready','partial','queued','running') ORDER BY created DESC LIMIT 1", s.User, key))
	if e == nil && (j.State == "running" || j.State == "queued") && j.Spec.Generation != s.Generation {
		if _, e = tx.ExecContext(ctx, "UPDATE alignment_jobs SET state='cancelled',lease='' WHERE id=$1 AND state IN ('queued','running')", j.ID); e != nil {
			return empty, e
		}
		e = ErrNotFound
	}
	if e == nil {
		if j.State == "ready" || j.State == "partial" {
			j.Updated = time.Now().UnixMilli()
			if _, e = tx.ExecContext(ctx, "UPDATE alignment_jobs SET updated=$1 WHERE id=$2", j.Updated, j.ID); e != nil {
				return empty, e
			}
			return j, tx.Commit()
		}
		if j.State == "queued" && s.priority() > j.Spec.priority() {
			_, e = tx.ExecContext(ctx, "UPDATE alignment_jobs SET priority=2,spec=$1 WHERE id=$2 AND state='queued'", string(data), j.ID)
			if e != nil {
				return empty, e
			}
			return j, tx.Commit()
		}
		return j, tx.Commit()
	}
	if !errors.Is(e, ErrNotFound) {
		return empty, e
	}
	var durable, windows, mine int
	if e = tx.QueryRowContext(ctx, "SELECT count(CASE WHEN priority=0 THEN 1 END),count(CASE WHEN priority>0 THEN 1 END),count(CASE WHEN user_id=$1 AND priority=0 THEN 1 END) FROM alignment_jobs WHERE state IN ('queued','running')", s.User).Scan(&durable, &windows, &mine); e != nil {
		return empty, e
	}
	// Each lane has its own ceiling: readers moving through a book must not
	// deny the full preparation they are reading against, full preparations
	// must not block the window lane, and passive windows must not grow
	// without bound. A cached window still lands.
	if s.Window == nil {
		if durable >= 8 || mine > 0 {
			return empty, ErrQueueFull
		}
	} else if hit == nil && windows >= 8 {
		return empty, ErrQueueFull
	}
	now := time.Now().UnixMilli()
	_, e = tx.ExecContext(ctx, `INSERT INTO alignment_jobs(id,user_id,book_id,source,cache_key,spec,state,created,updated,edition,recording,revision,generation,peer,priority) VALUES($1,$2,$3,$4,$5,$6,'queued',$7,$7,$8,$9,$10,$11,$12,$13)`, id, s.User, s.Book, s.Source, key, string(data), now, s.Edition, s.Recording, s.Revision, s.Generation, s.Peer, s.priority())
	if e != nil {
		return empty, e
	}
	if hit != nil {
		data, _ := json.Marshal([][4]int64{*hit})
		res, err := tx.ExecContext(ctx, "UPDATE alignment_jobs SET state='ready',stage='cached',percent=100,result=$1 WHERE id=$2 AND "+alignmentAuthorized, string(data), id)
		if err != nil {
			return empty, err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return empty, ErrNotFound
		}
	}
	if e = tx.Commit(); e != nil {
		return empty, e
	}
	return q.Find(ctx, s.User, s.Book, s.Source, id)
}

func (q *AlignmentQueue) Claim(ctx context.Context, hash string) (AlignmentJob, error) {
	return q.ClaimAvailable(ctx, hash, true)
}
func (q *AlignmentQueue) ClaimAvailable(ctx context.Context, hash string, windows bool) (AlignmentJob, error) {
	tx, e := q.DB.BeginTx(ctx, nil)
	if e != nil {
		return AlignmentJob{}, e
	}
	defer tx.Rollback()
	query := "SELECT " + columns + " FROM alignment_jobs WHERE state='queued'"
	if !windows {
		query += " AND priority=0"
	}
	query += " ORDER BY priority DESC,created,id LIMIT 1"
	if q.Postgres {
		query += " FOR UPDATE SKIP LOCKED"
	}
	j, e := scanJob(tx.QueryRowContext(ctx, query))
	if e != nil {
		return j, e
	}
	now := time.Now().UnixMilli()
	_, e = tx.ExecContext(ctx, "UPDATE alignment_jobs SET state='running',attempt=attempt+1,stage='loading',percent=0,lease=$1,updated=$2,deadline=$3 WHERE id=$4", hash, now, now+120000, j.ID)
	if e != nil {
		return j, e
	}
	j.Attempt++
	j.State = "running"
	return j, tx.Commit()
}

func (q *AlignmentQueue) Leased(ctx context.Context, id, hash string) (AlignmentJob, error) {
	return scanJob(q.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE id=$1 AND lease=$2 AND state='running' AND deadline>$3", id, hash, time.Now().UnixMilli()))
}

func (q *AlignmentQueue) Result(ctx context.Context, id, user string) (string, error) {
	var data string
	err := q.DB.QueryRowContext(ctx, "SELECT result FROM alignment_jobs WHERE id=$1 AND user_id=$2 AND state IN ('ready','partial')", id, user).Scan(&data)
	return data, err
}

func (q *AlignmentQueue) Reject(ctx context.Context, id, lease string) error {
	_, e := q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET state='cancelled',lease='',updated=$1 WHERE id=$2 AND lease=$3 AND state='running' AND deadline>$1", time.Now().UnixMilli(), id, lease)
	return e
}

func (q *AlignmentQueue) Cancel(ctx context.Context, id, user string) error {
	_, e := q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET state='cancelled',lease='',updated=$1 WHERE id=$2 AND user_id=$3 AND state IN ('queued','running')", time.Now().UnixMilli(), id, user)
	return e
}

const alignmentAuthorized = `EXISTS(SELECT 1 FROM books b JOIN user_folders g ON b.folder_id=g.folder_id JOIN users u ON g.user_id=u.id
 WHERE b.id=alignment_jobs.book_id AND b.status='active' AND b.content_sha256=alignment_jobs.edition AND u.id=alignment_jobs.user_id AND u.disabled_at IS NULL)
 AND (EXISTS(SELECT 1 FROM book_audiobooks l JOIN catalog_audiobooks a ON a.id=l.audiobook_id JOIN user_folders g ON g.folder_id=a.folder_id
 WHERE alignment_jobs.source='native' AND g.user_id=alignment_jobs.user_id AND l.book_id=alignment_jobs.book_id AND l.state='active' AND a.status='active' AND a.id=alignment_jobs.recording AND a.content_sha256=alignment_jobs.revision AND l.mapping_key=alignment_jobs.generation AND l.edition_sha=alignment_jobs.edition AND l.audiobook_sha=alignment_jobs.revision)
 OR EXISTS(SELECT 1 FROM audiobook_links l WHERE alignment_jobs.source='audiobookshelf' AND l.user_id=alignment_jobs.user_id AND l.book_id=alignment_jobs.book_id AND l.abs_item_id=alignment_jobs.recording AND l.peer_identity=alignment_jobs.peer AND l.generation=alignment_jobs.generation AND l.edition_sha=alignment_jobs.edition AND l.state='active'))`

func (q *AlignmentQueue) Update(ctx context.Context, j AlignmentJob, hash, data string) error {
	now := time.Now().UnixMilli()
	token := ""
	if j.State == "running" {
		token = hash
	}
	res, e := q.DB.ExecContext(ctx, `UPDATE alignment_jobs SET state=$1,stage=$2,percent=$3,coverage=$4,result=$5,lease=$6,deadline=$7,updated=$8
 WHERE id=$9 AND lease=$10 AND deadline>$8 AND state='running'
 AND `+alignmentAuthorized,
		j.State, j.Stage, j.Percent, j.Coverage, data, token, now+120000, now, j.ID, hash)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if n != 1 {
		return ErrNotFound
	}
	return e
}

func (q *AlignmentQueue) Maintain(ctx context.Context) error {
	now := time.Now().UnixMilli()
	_, e := q.DB.ExecContext(ctx, `UPDATE alignment_jobs SET state='cancelled',lease='',updated=$1 WHERE state IN ('queued','running') AND NOT (`+alignmentAuthorized+")", now)
	if e != nil {
		return e
	}
	_, e = q.DB.ExecContext(ctx, `UPDATE alignment_jobs SET state=CASE WHEN attempt>=3 THEN 'failed' ELSE 'queued' END,stage='timeout',lease='',updated=$1 WHERE state='running' AND deadline<=$1`, now)
	if e != nil {
		return e
	}
	// A worker that never comes back must not hold a window forever. Manual
	// windows and durable preparations wait for a person, not a schedule.
	_, e = q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET state='cancelled',lease='',updated=$1 WHERE state='queued' AND priority=1 AND lease='' AND created<$2", now, now-600000)
	if e != nil {
		return e
	}
	_, e = q.DB.ExecContext(ctx, "DELETE FROM alignment_jobs WHERE state IN ('cancelled','failed') AND updated<$1", now-7*86400000)
	return e
}

func (q *AlignmentQueue) Active(ctx context.Context) ([]AlignmentJob, error) {
	rows, e := q.DB.QueryContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE state IN ('queued','running') ORDER BY created")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var jobs []AlignmentJob
	for rows.Next() {
		j, e := scanJob(rows)
		if e != nil {
			return nil, e
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

func (s AlignmentSpec) priority() int {
	if s.Window == nil {
		return 0
	}
	if s.Window.Automatic {
		return 1
	}
	return 2
}

func (q *AlignmentQueue) LastWindow(ctx context.Context, user, book, source string) (AlignmentJob, error) {
	return scanJob(q.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM alignment_jobs WHERE user_id=$1 AND book_id=$2 AND source=$3 AND priority>0 ORDER BY CASE WHEN state IN ('queued','running') THEN 0 ELSE 1 END,updated DESC,created DESC,priority DESC,id DESC LIMIT 1", user, book, source))
}

// Timings combines immutable results without rewriting a full preparation.
func (q *AlignmentQueue) Timings(ctx context.Context, s AlignmentSpec) ([][4]int64, error) {
	rows, e := q.DB.QueryContext(ctx, `SELECT spec,result FROM alignment_jobs WHERE user_id=$1 AND book_id=$2 AND source=$3 AND edition=$4 AND recording=$5 AND revision=$6 AND peer=$7 AND (priority=0 OR generation=$8) AND state IN ('ready','partial') ORDER BY priority,updated DESC`, s.User, s.Book, s.Source, s.Edition, s.Recording, s.Revision, s.Peer, s.Generation)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	best := map[int64][4]int64{}
	for rows.Next() {
		var raw, data string
		if e = rows.Scan(&raw, &data); e != nil {
			return nil, e
		}
		var spec AlignmentSpec
		if e = json.Unmarshal([]byte(raw), &spec); e != nil {
			return nil, e
		}
		if spec.Manifest != s.Manifest || spec.Language != s.Language || spec.Algorithm != s.Algorithm {
			continue
		}
		var cues [][4]int64
		if e = json.Unmarshal([]byte(data), &cues); e != nil {
			return nil, e
		}
		for _, c := range cues {
			if c[3] > best[c[0]][3] {
				best[c[0]] = c
			}
		}
	}
	out := make([][4]int64, 0, len(best))
	for _, c := range best {
		out = append(out, c)
	}
	return out, rows.Err()
}

// ReserveClip keeps reconnects and retries within the same five-clip budget.
func (q *AlignmentQueue) ReserveClip(ctx context.Context, id, lease string) error {
	res, e := q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET clips=clips+1 WHERE id=$1 AND lease=$2 AND state='running' AND deadline>$3 AND priority>0 AND clips<5 AND "+alignmentAuthorized, id, lease, time.Now().UnixMilli())
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrNotFound
	}
	return nil
}
