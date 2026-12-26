package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Store) ReadingLanguage(ctx context.Context, userID, bookID string) (string, error) {
	var lang string
	err := s.db.QueryRowContext(ctx, q(`SELECT COALESCE(l.language, '')
 FROM books b JOIN user_folders uf ON uf.folder_id=b.folder_id
 LEFT JOIN user_book_reading_languages l ON l.user_id=uf.user_id AND l.book_id=b.id
 WHERE uf.user_id=? AND b.id=?`), userID, bookID).Scan(&lang)
	if errors.Is(err, sql.ErrNoRows) {
		return "", store.ErrNotFound
	}
	return lang, err
}

func (s *Store) SetReadingLanguage(ctx context.Context, userID, bookID, lang string) error {
	res, err := s.db.ExecContext(ctx, q(`INSERT INTO user_book_reading_languages(user_id, book_id, language)
 SELECT uf.user_id, b.id, ? FROM books b JOIN user_folders uf ON uf.folder_id=b.folder_id
 WHERE uf.user_id=? AND b.id=?
 ON CONFLICT(user_id,book_id) DO UPDATE SET language=excluded.language`), lang, userID, bookID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return store.ErrNotFound
	}
	return err
}
