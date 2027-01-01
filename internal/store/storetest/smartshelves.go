package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func testSmartShelves(t *testing.T, open OpenFunc) {
	t.Helper()
	s := open(t)
	ctx := context.Background()
	alice := MkUser(t, s, "shelf-alice")
	bob := MkUser(t, s, "shelf-bob")

	first := store.SmartShelf{
		ID: "shelf-a", Name: "Continue reading", Icon: "book",
		Definition: `{"version":1,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}}`,
	}
	saved, err := s.SaveSmartShelf(ctx, alice.ID, first, 0)
	if err != nil || saved.Revision != 1 || saved.CreatedAt.IsZero() {
		t.Fatalf("create shelf: %#v %v", saved, err)
	}

	other, err := s.ListSmartShelves(ctx, bob.ID)
	if err != nil || len(other) != 0 {
		t.Fatalf("other account saw shelf: %#v %v", other, err)
	}
	if _, err := s.SmartShelf(ctx, bob.ID, first.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("other account fetched shelf: %v", err)
	}
	if _, err := s.SaveSmartShelf(ctx, bob.ID, first, 1); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("update of missing shelf returned %v", err)
	}
	bobShelf := first
	bobShelf.Name = "Bob's private shelf"
	bobSaved, err := s.SaveSmartShelf(ctx, bob.ID, bobShelf, 0)
	if err != nil || bobSaved.Revision != 1 {
		t.Fatalf("same ID in another account: %#v %v", bobSaved, err)
	}
	if got, err := s.SmartShelf(ctx, alice.ID, first.ID); err != nil || got.Name != first.Name {
		t.Fatalf("other account overwrote shelf: %#v %v", got, err)
	}

	retryPayload := first
	retryPayload.Definition = `{ "sort": {"direction":"ascending","field":"title"}, "filter": {"conditions": [], "match":"all"}, "version": 1 }`
	retry, err := s.SaveSmartShelf(ctx, alice.ID, retryPayload, 0)
	if err != nil || retry.Revision != saved.Revision {
		t.Fatalf("creation retry was not idempotent: %#v %v", retry, err)
	}

	updated := first
	updated.Name = "Continue my series"
	saved, err = s.SaveSmartShelf(ctx, alice.ID, updated, 1)
	if err != nil || saved.Revision != 2 || saved.CreatedAt != retry.CreatedAt {
		t.Fatalf("update shelf: %#v %v", saved, err)
	}
	if got, err := s.SaveSmartShelf(ctx, alice.ID, updated, 99); !errors.Is(err, store.ErrStaleRevision) {
		t.Fatalf("future revision retry returned %#v %v", got, err)
	}
	backToOriginal, err := s.SaveSmartShelf(ctx, alice.ID, first, 2)
	if err != nil || backToOriginal.Revision != 3 {
		t.Fatalf("return to old content: %#v %v", backToOriginal, err)
	}
	if _, err := s.SaveSmartShelf(ctx, alice.ID, first, 0); !errors.Is(err, store.ErrStaleRevision) {
		t.Fatalf("ancient idempotent retry returned %v", err)
	}
	if _, err := s.SaveSmartShelf(ctx, alice.ID, first, 1); !errors.Is(err, store.ErrStaleRevision) {
		t.Fatalf("stale concurrent edit returned %v", err)
	}

	deleted, err := s.DeleteSmartShelf(ctx, alice.ID, first.ID, 3)
	if err != nil || deleted.DeletedAt == nil || deleted.Revision != 4 {
		t.Fatalf("delete shelf: %#v %v", deleted, err)
	}
	retryDelete, err := s.DeleteSmartShelf(ctx, alice.ID, first.ID, 3)
	if err != nil || retryDelete.Revision != deleted.Revision {
		t.Fatalf("deletion retry was not idempotent: %#v %v", retryDelete, err)
	}
	if _, err := s.SaveSmartShelf(ctx, alice.ID, updated, 4); !errors.Is(err, store.ErrInvalidTransition) {
		t.Fatalf("deleted shelf was resurrected: %v", err)
	}

	second := store.SmartShelf{ID: "shelf-b", Name: "Unread", Icon: "bookmark", Definition: first.Definition}
	third := store.SmartShelf{ID: "shelf-c", Name: "Recently added", Icon: "clock", Definition: first.Definition}
	second, err = s.SaveSmartShelf(ctx, alice.ID, second, 0)
	if err != nil {
		t.Fatal(err)
	}
	third, err = s.SaveSmartShelf(ctx, alice.ID, third, 0)
	if err != nil {
		t.Fatal(err)
	}
	ordered, err := s.ReorderSmartShelves(ctx, alice.ID,
		[]string{third.ID, second.ID}, map[string]int64{second.ID: second.Revision, third.ID: third.Revision})
	if err != nil || len(ordered) != 2 || ordered[0].ID != third.ID || ordered[1].DisplayOrder != 1 {
		t.Fatalf("reorder shelves: %#v %v", ordered, err)
	}
	if _, err := s.ReorderSmartShelves(ctx, alice.ID,
		[]string{second.ID, third.ID}, map[string]int64{second.ID: 1, third.ID: third.Revision}); !errors.Is(err, store.ErrStaleRevision) {
		t.Fatalf("stale reorder returned %v", err)
	}

	listed, err := s.ListSmartShelves(ctx, alice.ID)
	if err != nil || len(listed) != 3 || listed[0].ID != third.ID || listed[2].DeletedAt == nil {
		t.Fatalf("list shelves with tombstone: %#v %v", listed, err)
	}
}
