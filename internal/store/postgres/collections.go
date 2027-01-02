package postgres

import (
	"context"
	"database/sql"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/internal/personal"
)

func (s *Store) Collections(ctx context.Context, userID string) (store.Collections, error) {
	return personal.Collections(ctx, s.db, userID)
}

func (s *Store) SaveCollections(ctx context.Context, userID string, next store.Collections, additions []store.CollectionAddition) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if err := lockWorkGraph(ctx, tx, userID); err != nil {
			return err
		}
		return personal.SaveCollections(ctx, tx, userID, next, additions, resolveCatalogBookWorkTx, writeWorkMetadataTx)
	})
}

func (s *Store) CollectionBooks(ctx context.Context, userID string, query store.CollectionBookQuery) ([]store.CollectionBook, error) {
	return personal.CollectionBooks(ctx, s.db, userID, query)
}
