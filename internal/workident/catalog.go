package workident

import (
	"context"
	"errors"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// Ensure returns the current work or resolves the catalog edition for a first position.
func Ensure(ctx context.Context, st store.Store, userID string, book store.CatalogBook, generate func() (string, error)) (string, error) {
	link, err := st.UserBookWork(ctx, userID, book.ID)
	switch {
	case err == nil:
		return link.WorkID, nil
	case !errors.Is(err, store.ErrNotFound):
		return "", err
	}

	bookIDs, author, err := Evidence(ctx, st, userID, book.ID)
	if err != nil {
		return "", err
	}
	workID, err := generate()
	if err != nil {
		return "", err
	}
	proposed, editions, ids := Plan(userID, workID, book, bookIDs, author)
	proposed.CreatedAt = time.Now().UTC()
	result, err := st.ResolveCatalogBookWork(
		ctx, userID, book.ID, proposed, editions, ids, true, proposed.CreatedAt,
	)
	if err != nil {
		return "", err
	}
	if result.WorkID == "" {
		return "", store.ErrConflict
	}
	return result.WorkID, nil
}
