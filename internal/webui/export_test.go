package webui

import (
	"testing"

	"github.com/chmouel/liseur-sync/internal/store/sqlite"
	"github.com/chmouel/liseur-sync/internal/store/sqlitetest"
)

// NewTestStore is exported only to the external webui test package.
func NewTestStore(t *testing.T) *sqlite.Store {
	t.Helper()
	return sqlitetest.New(t)
}
