package storetest

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func testSpotify(t *testing.T, open OpenFunc) {
	t.Helper()
	s := open(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	alice := store.User{ID: "sp-alice", Name: "sp-alice", Argon2Hash: "x", Timezone: "UTC", CreatedAt: now}
	bob := store.User{ID: "sp-bob", Name: "sp-bob", Argon2Hash: "x", Timezone: "UTC", CreatedAt: now}
	for _, u := range []store.User{alice, bob} {
		if err := s.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}

	// Token CRUD and user isolation.
	if _, err := s.SpotifyToken(ctx, alice.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing token = %v, want ErrNotFound", err)
	}
	tok1 := store.SpotifyToken{UserID: alice.ID, RefreshTokenEnc: []byte("cipher-1"), UpdatedAt: now}
	if err := s.PutSpotifyToken(ctx, tok1); err != nil {
		t.Fatal(err)
	}
	gotTok, err := s.SpotifyToken(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotTok.RefreshTokenEnc, []byte("cipher-1")) {
		t.Fatalf("token = %q, want cipher-1", gotTok.RefreshTokenEnc)
	}
	if _, err := s.SpotifyToken(ctx, bob.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("bob saw alice's token: %v", err)
	}
	tok2 := store.SpotifyToken{UserID: alice.ID, RefreshTokenEnc: []byte("cipher-2"), UpdatedAt: now.Add(time.Minute)}
	if err := s.PutSpotifyToken(ctx, tok2); err != nil {
		t.Fatal(err)
	}
	gotTok, err = s.SpotifyToken(ctx, alice.ID)
	if err != nil || !bytes.Equal(gotTok.RefreshTokenEnc, []byte("cipher-2")) {
		t.Fatalf("updated token = %+v, %v", gotTok, err)
	}
	if err := s.DeleteSpotifyToken(ctx, alice.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SpotifyToken(ctx, alice.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted token = %v, want ErrNotFound", err)
	}

	// Book pairing, folder grant enforcement, user isolation, and cascade on book delete.
	folder := store.Folder{
		ID: "sp-folder", Name: "Books", RootPath: "/sp-books",
		Kind: store.FolderPlain, AcceptsUploads: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.CreateFolder(ctx, folder); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileFolder(ctx, folder.ID, []store.ObservedBook{{
		RelativePath:  "arche.epub",
		SizeBytes:     1234,
		MTime:         now,
		ContentSHA256: "sha-arche",
		Title:         "La dernière arche",
		MediaType:     "application/epub+zip",
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := s.ListCatalogBooks(ctx, "", folder.ID, nil, 10)
	if err != nil || len(books) != 1 {
		t.Fatalf("ListCatalogBooks = %+v, %v", books, err)
	}
	bookID := books[0].ID

	link := store.SpotifyBookLink{
		UserID:             alice.ID,
		BookID:             bookID,
		SpotifyAudiobookID: "2PrNvlto13ivFjDSF0ltuI",
		Title:              "La dernière arche",
		Authors:            "Romain Benassaya",
		CreatedAt:          now,
	}
	// Ungranted user cannot link.
	if err := s.PutSpotifyBookLink(ctx, link); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ungranted PutSpotifyBookLink = %v, want ErrNotFound", err)
	}
	// Grant folder to alice.
	if err := s.AssignUserFolder(ctx, alice.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.PutSpotifyBookLink(ctx, link); err != nil {
		t.Fatal(err)
	}
	gotLink, err := s.SpotifyBookLink(ctx, alice.ID, bookID)
	if err != nil {
		t.Fatal(err)
	}
	if gotLink.SpotifyAudiobookID != link.SpotifyAudiobookID || gotLink.Title != link.Title || gotLink.Authors != link.Authors {
		t.Fatalf("gotLink = %+v, want %+v", gotLink, link)
	}
	// Bob (even if granted) does not see Alice's pairing.
	if err := s.AssignUserFolder(ctx, bob.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SpotifyBookLink(ctx, bob.ID, bookID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("bob saw alice's pairing: %v", err)
	}
	// Revoking alice's folder grant hides her pairing.
	if err := s.UnassignUserFolder(ctx, alice.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SpotifyBookLink(ctx, alice.ID, bookID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("revoked grant still returned pairing: %v", err)
	}
	// Re-granting makes it visible again, and deleting the book cascades it away.
	if err := s.AssignUserFolder(ctx, alice.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SpotifyBookLink(ctx, alice.ID, bookID); err != nil {
		t.Fatalf("re-granted lookup failed: %v", err)
	}
	if _, err := s.DeleteCatalogBook(ctx, bookID, store.DeleteBookOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SpotifyBookLink(ctx, alice.ID, bookID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("pairing survived book deletion: %v", err)
	}
}
