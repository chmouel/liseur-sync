package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) SpotifyToken(ctx context.Context, userID string) (store.SpotifyToken, error) {
	var tok store.SpotifyToken
	err := s.db.QueryRowContext(ctx, q(
		`SELECT user_id, refresh_token_enc, updated_at
		 FROM user_spotify_tokens
		 WHERE user_id = ?`), userID,
	).Scan(&tok.UserID, &tok.RefreshTokenEnc, &tok.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return store.SpotifyToken{}, store.ErrNotFound
	}
	return tok, err
}

func (s *Store) PutSpotifyToken(ctx context.Context, tok store.SpotifyToken) error {
	now := tok.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, q(
		`INSERT INTO user_spotify_tokens (user_id, refresh_token_enc, updated_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		     refresh_token_enc = excluded.refresh_token_enc,
		     updated_at = excluded.updated_at`),
		tok.UserID, tok.RefreshTokenEnc, now.UTC(),
	)
	return err
}

func (s *Store) RotateSpotifyToken(ctx context.Context, userID string, old, next []byte, at time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx, q(
		`UPDATE user_spotify_tokens
		 SET refresh_token_enc = ?, updated_at = ?
		 WHERE user_id = ? AND refresh_token_enc = ?`),
		next, at.UTC(), userID, old,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) DeleteSpotifyToken(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, q(`DELETE FROM user_spotify_tokens WHERE user_id = ?`), userID)
	return err
}

func (s *Store) SpotifyBookLink(ctx context.Context, userID, bookID string) (store.SpotifyBookLink, error) {
	var link store.SpotifyBookLink
	err := s.db.QueryRowContext(ctx, q(
		`SELECT l.user_id, l.book_id, l.spotify_audiobook_id, l.title, l.authors, l.created_at
		 FROM user_book_spotify l
		 JOIN books b ON b.id = l.book_id
		 JOIN user_folders uf ON uf.folder_id = b.folder_id AND uf.user_id = l.user_id
		 WHERE l.user_id = ? AND l.book_id = ?`),
		userID, bookID,
	).Scan(&link.UserID, &link.BookID, &link.SpotifyAudiobookID, &link.Title, &link.Authors, &link.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return store.SpotifyBookLink{}, store.ErrNotFound
	}
	return link, err
}

func (s *Store) PutSpotifyBookLink(ctx context.Context, link store.SpotifyBookLink) error {
	now := link.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var granted int
	err := s.db.QueryRowContext(ctx, q(
		`SELECT 1 FROM books b
		 JOIN user_folders uf ON uf.folder_id = b.folder_id
		 WHERE b.id = ? AND uf.user_id = ?`),
		link.BookID, link.UserID,
	).Scan(&granted)
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrNotFound
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, q(
		`INSERT INTO user_book_spotify (user_id, book_id, spotify_audiobook_id, title, authors, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, book_id) DO UPDATE SET
		     spotify_audiobook_id = excluded.spotify_audiobook_id,
		     title = excluded.title,
		     authors = excluded.authors,
		     created_at = excluded.created_at`),
		link.UserID, link.BookID, link.SpotifyAudiobookID, link.Title, link.Authors, now.UTC(),
	)
	return err
}

func (s *Store) DeleteSpotifyBookLink(ctx context.Context, userID, bookID string) error {
	_, err := s.db.ExecContext(ctx, q(
		`DELETE FROM user_book_spotify WHERE user_id = ? AND book_id = ?`),
		userID, bookID,
	)
	return err
}
