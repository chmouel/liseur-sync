package store

import (
	"context"
	"time"
)

type AlignmentActivity struct {
	User, Book, Source, Generation, Payload string
	Observed, Due                           int64
}

func (q *AlignmentQueue) LastActivity(ctx context.Context, user, book, source, generation string) (string, error) {
	var raw string
	e := q.DB.QueryRowContext(ctx, "SELECT payload FROM alignment_activity WHERE user_id=$1 AND book_id=$2 AND source=$3 AND generation=$4", user, book, source, generation).Scan(&raw)
	return raw, e
}

func (q *AlignmentQueue) Observe(ctx context.Context, a AlignmentActivity) error {
	// Recency is the only winner: a report from a replaced mapping can
	// arrive after the one that replaced it, and losing that race must not
	// hand the row back to a generation nobody reads any more.
	_, e := q.DB.ExecContext(ctx, `INSERT INTO alignment_activity(user_id,book_id,source,generation,observed,due,payload)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,book_id,source) DO UPDATE SET generation=excluded.generation,observed=excluded.observed,due=excluded.due,payload=excluded.payload WHERE alignment_activity.observed<=excluded.observed`, a.User, a.Book, a.Source, a.Generation, a.Observed, a.Due, a.Payload)
	return e
}

func (q *AlignmentQueue) Scheduled(ctx context.Context, a AlignmentActivity) error {
	_, e := q.DB.ExecContext(ctx, "UPDATE alignment_activity SET due=$1,payload=$2 WHERE user_id=$3 AND book_id=$4 AND source=$5 AND generation=$6 AND observed=$7", a.Due, a.Payload, a.User, a.Book, a.Source, a.Generation, a.Observed)
	return e
}

func (q *AlignmentQueue) Due(ctx context.Context, now time.Time) ([]AlignmentActivity, error) {
	rows, e := q.DB.QueryContext(ctx, "SELECT user_id,book_id,source,generation,payload,observed FROM alignment_activity WHERE due>0 AND due<=$1 ORDER BY due LIMIT 16", now.UnixMilli())
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var due []AlignmentActivity
	for rows.Next() {
		var p AlignmentActivity
		if e = rows.Scan(&p.User, &p.Book, &p.Source, &p.Generation, &p.Payload, &p.Observed); e != nil {
			return nil, e
		}
		due = append(due, p)
	}
	return due, rows.Err()
}

type ReadingBinding struct {
	User, Book, Work, Edition string
	Native                    string
}

func (q *AlignmentQueue) RecentReading(ctx context.Context, since time.Time) ([]ReadingBinding, error) {
	var cutoff any = since
	if !q.Postgres {
		cutoff = since.UTC().Format("2006-01-02T15:04:05.000000000Z07:00")
	}
	rows, e := q.DB.QueryContext(ctx, `SELECT DISTINCT o.user_id,b.id,u.work_id,b.content_sha256,n.mapping_key
 FROM ops o JOIN user_book_works u ON u.user_id=o.user_id AND u.work_id=o.work_id
 JOIN books b ON b.id=u.book_id JOIN user_folders g ON g.user_id=u.user_id AND g.folder_id=b.folder_id
 JOIN book_audiobooks n ON n.book_id=b.id AND n.state='active'
 WHERE o.kind='position' AND o.received_at>=$1`, cutoff)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var entries []ReadingBinding
	for rows.Next() {
		var v ReadingBinding
		if e = rows.Scan(&v.User, &v.Book, &v.Work, &v.Edition, &v.Native); e != nil {
			return nil, e
		}
		entries = append(entries, v)
	}
	return entries, rows.Err()
}
