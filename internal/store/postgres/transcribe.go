package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) TranscribeToken(ctx context.Context, url string) (string, error) {
	var token string
	err := s.db.QueryRowContext(ctx, q(`SELECT token FROM transcribe_pairings WHERE url = ?`), url).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return "", store.ErrNotFound
	}
	return token, err
}

func (s *Store) PutTranscribeToken(ctx context.Context, url, token string) error {
	_, err := s.db.ExecContext(ctx, q(`INSERT INTO transcribe_pairings (url, token) VALUES (?, ?)
		 ON CONFLICT(url) DO UPDATE SET token = excluded.token`), url, token)
	return err
}
