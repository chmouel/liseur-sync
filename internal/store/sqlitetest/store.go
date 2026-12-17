// Package sqlitetest provides isolated SQLite stores for tests.
package sqlitetest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store/sqlite"
)

// Run the real migrations once, then give each fixture its own database file.
// Closing the template checkpoints its WAL before the main file is copied.
var testDatabase = sync.OnceValues(func() (data []byte, err error) {
	dir, err := os.MkdirTemp("", "sqlite-test-schema-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if cleanupErr := os.RemoveAll(dir); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove temporary SQLite test directory: %w", cleanupErr))
		}
	}()
	path := filepath.Join(dir, "template.db")
	st, err := sqlite.Open(path)
	if err != nil {
		return nil, err
	}
	if err := st.Migrate(context.Background()); err != nil {
		st.Close()
		return nil, err
	}
	if err := st.Close(); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
})

// New opens a private copy of the migrated database and closes it after the test.
// Copies share the initial catalog epoch. Tests that need distinct epochs
// must migrate separate databases.
func New(t *testing.T) *sqlite.Store {
	t.Helper()
	data, err := testDatabase()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "t.db")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}
