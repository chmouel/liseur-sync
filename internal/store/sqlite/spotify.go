package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) SpotifyToken(ctx context.Context, userID string) (store.SpotifyToken, error) {
	var tok store.SpotifyToken
	var updatedAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT client_id,user_id, refresh_token_enc, updated_at
		 FROM user_spotify_tokens
		 WHERE user_id = ?`, userID,
	).Scan(&tok.ClientID, &tok.UserID, &tok.RefreshTokenEnc, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return store.SpotifyToken{}, store.ErrNotFound
	}
	if err != nil {
		return store.SpotifyToken{}, err
	}
	tok.UpdatedAt, err = parseTime(updatedAt)
	return tok, err
}

func (s *Store) PutSpotifyToken(ctx context.Context, tok store.SpotifyToken) error {
	now := tok.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO user_spotify_tokens (client_id,user_id, refresh_token_enc, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		     client_id=excluded.client_id, refresh_token_enc = excluded.refresh_token_enc,
		     updated_at = excluded.updated_at`,
		tok.ClientID, tok.UserID, tok.RefreshTokenEnc, formatTime(now),
	)
	return err
}

func (s *Store) RotateSpotifyToken(ctx context.Context, userID string, old, next []byte, at time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE user_spotify_tokens
		 SET refresh_token_enc = ?, updated_at = ?
		 WHERE user_id = ? AND refresh_token_enc = ?`,
		next, formatTime(at), userID, old,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) DeleteSpotifyToken(ctx context.Context, userID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM user_spotify_tokens WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM user_book_spotify WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SpotifyBookLink(ctx context.Context, userID, bookID string) (store.SpotifyBookLink, error) {
	var link store.SpotifyBookLink
	var createdAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT l.user_id, l.book_id, l.spotify_audiobook_id, l.title, l.authors,l.sync_state, l.created_at
		 FROM user_book_spotify l
		 JOIN books b ON b.id = l.book_id
		 JOIN user_folders uf ON uf.folder_id = b.folder_id AND uf.user_id = l.user_id
		 WHERE l.user_id = ? AND l.book_id = ?`,
		userID, bookID,
	).Scan(&link.UserID, &link.BookID, &link.SpotifyAudiobookID, &link.Title, &link.Authors, &link.State, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return store.SpotifyBookLink{}, store.ErrNotFound
	}
	if err != nil {
		return store.SpotifyBookLink{}, err
	}
	link.CreatedAt, err = parseTime(createdAt)
	return link, err
}

func (s *Store) PutSpotifyBookLink(ctx context.Context, link store.SpotifyBookLink) error {
	now := link.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var granted int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM books b
		 JOIN user_folders uf ON uf.folder_id = b.folder_id
		 WHERE b.id = ? AND uf.user_id = ?`,
		link.BookID, link.UserID,
	).Scan(&granted)
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrNotFound
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO user_book_spotify (user_id, book_id, spotify_audiobook_id, title, authors, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, book_id) DO UPDATE SET
		     spotify_audiobook_id = excluded.spotify_audiobook_id,
		     sync_state='', title = excluded.title,
		     authors = excluded.authors,
		     created_at = excluded.created_at`,
		link.UserID, link.BookID, link.SpotifyAudiobookID, link.Title, link.Authors, formatTime(now),
	)
	return err
}

func (s *Store) DeleteSpotifyBookLink(ctx context.Context, userID, bookID string) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM user_book_spotify WHERE user_id = ? AND book_id = ?`,
		userID, bookID,
	)
	return err
}

func (s *Store) ListSpotifyBooks(ctx context.Context, userID string) ([]store.SpotifyBook, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT b.id, COALESCE(w.work_id, ''), b.content_sha256, b.title, l.title, l.authors, l.sync_state
 FROM user_book_spotify l
 JOIN books b ON b.id = l.book_id
 JOIN user_folders uf ON uf.folder_id = b.folder_id AND uf.user_id = l.user_id
 LEFT JOIN user_book_works w ON w.user_id = l.user_id AND w.book_id = l.book_id
 WHERE l.user_id = ? AND b.status = 'active'
 ORDER BY l.created_at DESC, b.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []store.SpotifyBook
	for rows.Next() {
		var b store.SpotifyBook
		if err := rows.Scan(&b.BookID, &b.WorkID, &b.SHA256, &b.Title, &b.AudioTitle, &b.Authors, &b.State); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (s *Store) SpotifyPairs(ctx context.Context, userID string) ([]store.SpotifyBookLink, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.user_id,l.book_id,CASE WHEN ?='' THEN '' ELSE l.sync_state END FROM user_book_spotify l JOIN user_spotify_tokens t ON t.user_id=l.user_id
 JOIN books b ON b.id=l.book_id JOIN user_folders uf ON uf.folder_id=b.folder_id AND uf.user_id=l.user_id
 WHERE (? = '' OR l.user_id=?) ORDER BY l.user_id,l.book_id`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SpotifyBookLink
	for rows.Next() {
		var l store.SpotifyBookLink
		if err := rows.Scan(&l.UserID, &l.BookID, &l.State); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Commit the observation and its optional position together. A racing
// reader, relink or correction invalidates the calculation, so any call
// is checked against the work head it was computed from, with or
// without an op.
func (s *Store) SaveSpotifyState(ctx context.Context, l store.SpotifyBookLink, sha, state string, op *store.Op, expectedSeq int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockWorkGraph(ctx, tx, l.UserID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE user_book_spotify SET sync_state=? WHERE user_id=? AND book_id=? AND spotify_audiobook_id=? AND created_at=? AND sync_state=?
 AND EXISTS(SELECT 1 FROM books b JOIN user_folders uf ON uf.folder_id=b.folder_id WHERE b.id=? AND b.content_sha256=? AND uf.user_id=?)`, state, l.UserID, l.BookID, l.SpotifyAudiobookID, formatTime(l.CreatedAt), l.State, l.BookID, sha, l.UserID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return store.ErrConflict
	}
	var work string
	err = tx.QueryRowContext(ctx, `SELECT work_id FROM user_book_works WHERE user_id=? AND book_id=?`, l.UserID, l.BookID).Scan(&work)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Nothing maps this book yet, so a position has nowhere to go
		// and any expectation about that work is already false.
		if op != nil || expectedSeq != 0 {
			return store.ErrConflict
		}
	case err != nil:
		return err
	default:
		if op != nil && work != op.WorkID {
			return store.ErrConflict
		}
		rd, err := workReadingsTx(ctx, tx, l.UserID, []string{work})
		if err != nil {
			return err
		}
		if rd[work].NewestSeq() != expectedSeq {
			return store.ErrConflict
		}
	}
	if op != nil {
		results, err := s.appendOpsTx(ctx, tx, l.UserID, "spotify", []store.Op{*op})
		if err != nil {
			return err
		}
		if !store.AnyOpApplied(results) {
			return store.ErrConflict
		}
	}
	if err = tx.Commit(); err == nil && op != nil {
		s.Notify(l.UserID, store.TopicPositions)
	}
	return err
}
