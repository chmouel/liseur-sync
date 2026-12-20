package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) NarrateToken(ctx context.Context, url string) (string, error) {
	var token string
	err := s.db.QueryRowContext(ctx, q(`SELECT token FROM narrate_pairings WHERE url = ?`), url).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return "", store.ErrNotFound
	}
	return token, err
}

func (s *Store) PutNarrateToken(ctx context.Context, url, token string) error {
	_, err := s.db.ExecContext(ctx, q(`INSERT INTO narrate_pairings (url, token) VALUES (?, ?)
		 ON CONFLICT(url) DO UPDATE SET token = excluded.token`), url, token)
	return err
}
