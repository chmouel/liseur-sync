package storetest

import (
	"errors"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func testAlignmentQueue(t *testing.T, open OpenFunc) {
	s := open(t)
	ctx := t.Context()
	u := MkUser(t, s, "prepare")
	work := MkWork(t, s, u, "source", "sha")
	now := time.Now().UTC()
	f := store.Folder{ID: "f", Name: "Books", RootPath: "/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}
	if err := s.CreateFolder(ctx, f); err != nil {
		t.Fatal(err)
	}
	if err := s.AssignUserFolder(ctx, u.ID, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileFolder(ctx, f.ID, []store.ObservedBook{{RelativePath: "book.epub", SizeBytes: 123, MTime: now, ContentSHA256: "sha", Title: "Book", MediaType: "application/epub+zip"}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := s.ListCatalogBooks(ctx, u.ID, f.ID, nil, 10)
	if err != nil || len(books) != 1 {
		t.Fatal(books, err)
	}
	link := mkLink(work.ID, "item", store.AudiobookLinkActive)
	link.BookID, link.EditionSHA = books[0].ID, "sha"
	if err := s.CreateAudiobookLink(ctx, u.ID, link); err != nil {
		t.Fatal(err)
	}
	link = linksByItem(t, s, u.ID)["item"]
	q := s.AlignmentQueue()
	spec := store.AlignmentSpec{User: u.ID, Book: link.BookID, Source: "audiobookshelf", Recording: "item", Edition: "sha", Peer: absPeer, Generation: link.Generation}
	j, err := q.Submit(ctx, "job", spec)
	if err != nil || j.Place != 1 {
		t.Fatal(j, err)
	}
	spec.Language = "en"
	if _, err = q.Submit(ctx, "next", spec); !errors.Is(err, store.ErrQueueFull) {
		t.Fatal(err)
	}
	j, err = q.Claim(ctx, "token")
	if err != nil {
		t.Fatal(err)
	}
	if err = q.Update(ctx, j, "token", ""); err != nil {
		t.Fatal(err)
	}
	if _, err = q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET deadline=0 WHERE id='job'"); err != nil {
		t.Fatal(err)
	}
	if err = q.Maintain(ctx); err != nil {
		t.Fatal(err)
	}
	j, err = q.Claim(ctx, "new")
	if err != nil || j.Attempt != 2 {
		t.Fatal(j, err)
	}
	j.State = "ready"
	if err = q.Update(ctx, j, "token", "bad"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired worker: %v", err)
	}
	if err = s.UnassignUserFolder(ctx, u.ID, f.ID); err != nil {
		t.Fatal(err)
	}
	if err = q.Update(ctx, j, "new", "bad"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("revoked grant: %v", err)
	}
	if err = q.Maintain(ctx); err != nil {
		t.Fatal(err)
	}
	if jobs, err := q.Active(ctx); err != nil || len(jobs) != 0 {
		t.Fatal(jobs, err)
	}
}
