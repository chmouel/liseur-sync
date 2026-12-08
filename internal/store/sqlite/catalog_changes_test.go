package sqlite

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestCatalogChangesOnLargeShelf(t *testing.T) {
	ctx := t.Context()
	s, err := Open(filepath.Join(t.TempDir(), "shelf.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err = s.CreateUser(ctx, store.User{ID: "reader", Name: "reader", Argon2Hash: "x", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err = s.CreateFolder(ctx, store.Folder{ID: "f", Name: "Books", RootPath: "/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err = s.AssignUserFolder(ctx, "reader", "f"); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<10000)
 INSERT INTO books (id,folder_id,status,relative_path,size_bytes,mtime,content_sha256,title,created_at,updated_at)
 SELECT printf('b%d',i),'f','active',printf('%d.epub',i),1,'2026-01-01T00:00:00Z',printf('%d',i),'Book','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z' FROM n`)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.CatalogChanges(ctx, "reader", "", 0, 64)
	if err != nil || !first.Full {
		t.Fatalf("first: %+v %v", first, err)
	}
	start := time.Now()
	clean, err := s.CatalogChanges(ctx, "reader", first.Epoch, first.Sequence, 64)
	if err != nil || clean.Full || len(clean.BookIDs) != 0 {
		t.Fatalf("unchanged: %+v %v", clean, err)
	}
	t.Logf("unchanged change lookup: %s", time.Since(start))
	if _, err = s.db.ExecContext(ctx, `UPDATE books SET updated_at='2026-01-02T00:00:00Z',title='Edited' WHERE id='b5000'`); err != nil {
		t.Fatal(err)
	}
	start = time.Now()
	edit, err := s.CatalogChanges(ctx, "reader", clean.Epoch, clean.Sequence, 64)
	if err != nil || edit.Full || len(edit.BookIDs) != 1 || edit.BookIDs[0] != "b5000" {
		t.Fatalf("edited: %+v %v", edit, err)
	}
	t.Logf("one changed book lookup: %s", time.Since(start))
}
