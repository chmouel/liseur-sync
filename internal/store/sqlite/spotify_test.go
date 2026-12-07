package sqlite

import (
	"context"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

func TestDeleteCatalogBookLeavesNoSpotifyLinkRow(t *testing.T) {
	st := openStore(t)
	bookID := storetest.SeedSpotifyLink(t, st)
	ctx := context.Background()
	db := st.(*Store).db
	count := func() int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_book_spotify`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 1 {
		t.Fatalf("user_book_spotify rows before delete = %d, want 1", n)
	}
	if _, err := st.DeleteCatalogBook(ctx, bookID, store.DeleteBookOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 0 {
		t.Fatalf("user_book_spotify rows after delete = %d, want 0", n)
	}
}
