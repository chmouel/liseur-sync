package storetest

import (
	"errors"
	"fmt"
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
	if _, err = q.RecentReading(ctx, now); err != nil {
		t.Fatal(err)
	}
	activity := store.AlignmentActivity{User: u.ID, Book: link.BookID, Generation: link.Generation, Source: "audiobookshelf", Observed: now.UnixMilli(), Due: now.Add(time.Minute).UnixMilli(), Payload: "one"}
	if err = q.Observe(ctx, activity); err != nil {
		t.Fatal(err)
	}
	stale := activity
	stale.Payload = "stale"
	stale.Observed--
	if err = q.Observe(ctx, stale); err != nil {
		t.Fatal(err)
	}
	if due, e := q.Due(ctx, now.Add(time.Minute)); e != nil || len(due) != 1 || due[0].Payload != "one" {
		t.Fatal(due, e)
	}
	if err = q.Scheduled(ctx, stale); err != nil {
		t.Fatal(err)
	}
	if payload, e := q.LastActivity(ctx, u.ID, link.BookID, activity.Source, activity.Generation); e != nil || payload != "one" {
		t.Fatal(payload, e)
	}
	// The mapping that replaced this one was observed later, so a report
	// that arrives from the old generation afterwards must not take the row
	// back: recency wins over which generation wrote last.
	replaced := store.AlignmentActivity{User: u.ID, Book: link.BookID, Source: activity.Source, Generation: "map-2", Observed: activity.Observed + 60000, Due: now.Add(2 * time.Minute).UnixMilli(), Payload: "two"}
	if err = q.Observe(ctx, replaced); err != nil {
		t.Fatal(err)
	}
	if err = q.Observe(ctx, activity); err != nil {
		t.Fatal(err)
	}
	if payload, e := q.LastActivity(ctx, u.ID, link.BookID, activity.Source, replaced.Generation); e != nil || payload != "two" {
		t.Fatal(payload, e)
	}
	if due, e := q.Due(ctx, now.Add(2*time.Minute)); e != nil || len(due) != 1 || due[0].Payload != "two" || due[0].Generation != replaced.Generation {
		t.Fatal(due, e)
	}
	spec := store.AlignmentSpec{User: u.ID, Book: link.BookID, Source: "audiobookshelf", Recording: "item", Edition: "sha", Peer: absPeer, Generation: link.Generation}
	j, err := q.Submit(ctx, "job", spec)
	if err != nil || j.Place != 1 {
		t.Fatal(j, err)
	}
	spec.Language = "en"
	if _, err = q.Submit(ctx, "next", spec); !errors.Is(err, store.ErrQueueFull) {
		t.Fatal(err)
	}
	window := spec
	window.Window = &store.Window{Center: 1200, Automatic: true}
	if _, err = q.Submit(ctx, "older", window); err != nil {
		t.Fatal(err)
	}
	window.Window.Center = 2200
	if _, err = q.Submit(ctx, "latest", window); err != nil {
		t.Fatal(err)
	}
	if old, e := q.Find(ctx, u.ID, link.BookID, "", "older"); e != nil || old.State != "cancelled" {
		t.Fatal(old, e)
	}
	window.Window = &store.Window{Center: 2300}
	if _, err = q.Submit(ctx, "manual", window); err != nil {
		t.Fatal(err)
	}
	manual, e := q.Claim(ctx, "window")
	if e != nil || manual.ID != "manual" {
		t.Fatal(manual, e)
	}
	manual.State = "ready"
	if e = q.Update(ctx, manual, "window", "[[3,2000,2400,98]]"); e != nil {
		t.Fatal(e)
	}
	if _, e = q.Prepared(ctx, u.ID, link.BookID, spec.Source, spec.Edition, spec.Recording, spec.Revision, spec.Peer); !errors.Is(e, store.ErrNotFound) {
		t.Fatalf("window advertised as a full map: %v", e)
	}
	hit := [4]int64{3, 2000, 2400, 91}
	window.Window.Center = 2100
	if cached, e := q.SubmitWithHit(ctx, "cached", window, &hit); e != nil || cached.Stage != "cached" {
		t.Fatal(cached, e)
	}
	if cues, e := q.Timings(ctx, window); e != nil || len(cues) != 1 || cues[0][3] != 98 {
		t.Fatal(cues, e)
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

// Passive windows and durable preparations queue in separate lanes: readers
// moving through a book can fill the window lane without denying the full
// preparation they are reading against, and both lanes stay bounded.
func testAlignmentQueueAdmission(t *testing.T, open OpenFunc) {
	s := open(t)
	ctx := t.Context()
	u := MkUser(t, s, "admission")
	work := MkWork(t, s, u, "source", "sha")
	now := time.Now().UTC()
	f := store.Folder{ID: "f-admission", Name: "Books", RootPath: "/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}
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
	full := store.AlignmentSpec{User: u.ID, Book: link.BookID, Source: "audiobookshelf", Recording: "item", Edition: "sha", Peer: absPeer, Generation: link.Generation}
	window := func(user string, center int64, automatic bool) store.AlignmentSpec {
		w := full
		w.User, w.Window = user, &store.Window{Center: center, Automatic: automatic}
		return w
	}

	// An automatic window whose worker never returns is dropped; a manual one
	// and a durable preparation wait for a person, not for a schedule.
	if _, err = q.Submit(ctx, "manual-old", window(u.ID, 1000, false)); err != nil {
		t.Fatal(err)
	}
	if _, err = q.Submit(ctx, "auto-old", window(u.ID, 2000, true)); err != nil {
		t.Fatal(err)
	}
	if _, err = q.Submit(ctx, "durable", full); err != nil {
		t.Fatal(err)
	}
	if _, err = q.DB.ExecContext(ctx, "UPDATE alignment_jobs SET created=created-660000 WHERE id IN ('manual-old','auto-old','durable')"); err != nil {
		t.Fatal(err)
	}
	if err = q.Maintain(ctx); err != nil {
		t.Fatal(err)
	}
	if j, e := q.Find(ctx, u.ID, link.BookID, "", "auto-old"); e != nil || j.State != "cancelled" {
		t.Fatalf("abandoned automatic window kept: %v %v", j, e)
	}
	for _, id := range []string{"manual-old", "durable"} {
		if j, e := q.Find(ctx, u.ID, link.BookID, "", id); e != nil || j.State != "queued" {
			t.Fatalf("%s expired: %v %v", id, j, e)
		}
	}

	// A full window lane refuses further windows and never the durable job.
	for i := range 7 {
		if _, err = q.Submit(ctx, fmt.Sprintf("manual-%d", i), window(u.ID, int64(3000*(i+1)), false)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = q.Submit(ctx, "manual-full", window(u.ID, 99000, false)); !errors.Is(err, store.ErrQueueFull) {
		t.Fatalf("window lane unbounded: %v", err)
	}
	other := MkUser(t, s, "admission-other")
	full.User = other.ID
	if j, e := q.Submit(ctx, "durable-other", full); e != nil {
		t.Fatalf("windows denied a durable preparation: %v %v", j, e)
	}
	hit := [4]int64{3, 2000, 2400, 91}
	if j, e := q.SubmitWithHit(ctx, "cached", window(u.ID, 95000, false), &hit); e != nil || j.Stage != "cached" {
		t.Fatalf("cached window refused: %v %v", j, e)
	}

	// The durable lane keeps a ceiling of its own.
	for i := range 6 {
		full.User = MkUser(t, s, fmt.Sprintf("admission-%d", i)).ID
		if _, err = q.Submit(ctx, fmt.Sprintf("durable-%d", i), full); err != nil {
			t.Fatal(err)
		}
	}
	full.User = MkUser(t, s, "admission-9").ID
	if _, err = q.Submit(ctx, "durable-9", full); !errors.Is(err, store.ErrQueueFull) {
		t.Fatalf("durable lane unbounded: %v", err)
	}

	// Saturating the durable lane with 8 distinct users must never block an
	// uncached window in the separate window lane, while still rejecting a
	// 9th full preparation.
	for _, id := range []string{"manual-old", "manual-0", "manual-1", "manual-2", "manual-3", "manual-4", "manual-5", "manual-6"} {
		if err = q.Cancel(ctx, id, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = q.Submit(ctx, "window-while-durable-full", window(u.ID, 120000, false)); err != nil {
		t.Fatalf("full durable lane denied an uncached window: %v", err)
	}
	if _, err = q.Submit(ctx, "durable-still-full", full); !errors.Is(err, store.ErrQueueFull) {
		t.Fatalf("durable lane allowed a 9th preparation: %v", err)
	}
}

// A lease claimed before a grant change must not survive it: re-granting
// the folder restores visibility, but not the old worker's right to
// publish.
func testAlignmentFenceOnGrantChange(t *testing.T, open OpenFunc) {
	s := open(t)
	ctx := t.Context()
	u := MkUser(t, s, "regrant")
	work := MkWork(t, s, u, "source", "sha")
	now := time.Now().UTC()
	f := store.Folder{ID: "f-grant", Name: "Books", RootPath: "/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}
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
	if _, err := q.Submit(ctx, "job", spec); err != nil {
		t.Fatal(err)
	}
	j, err := q.Claim(ctx, "token")
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Update(ctx, j, "token", ""); err != nil {
		t.Fatalf("lease not authorized before the change: %v", err)
	}
	if err := s.UnassignUserFolder(ctx, u.ID, f.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.AssignUserFolder(ctx, u.ID, f.ID); err != nil {
		t.Fatal(err)
	}
	if err := q.Update(ctx, j, "token", "bad"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("lease survived a re-grant: %v", err)
	}
}

// A native lease must die with the link it was claimed against, even if
// the same mapping key comes back.
func testAlignmentFenceOnNativeLinkChange(t *testing.T, open OpenFunc) {
	s := open(t)
	ctx := t.Context()
	u := MkUser(t, s, "relink")
	now := time.Now().UTC()
	books := store.Folder{ID: "f-relink-books", Name: "Books", RootPath: "/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}
	audio := store.Folder{ID: "f-relink-audio", Name: "Audio", RootPath: "/audio", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now}
	for _, f := range []store.Folder{books, audio} {
		if err := s.CreateFolder(ctx, f); err != nil {
			t.Fatal(err)
		}
		if err := s.AssignUserFolder(ctx, u.ID, f.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReconcileFolder(ctx, books.ID, []store.ObservedBook{{RelativePath: "book.epub", SizeBytes: 123, MTime: now, ContentSHA256: "sha", Title: "Book", MediaType: "application/epub+zip"}}, true, now); err != nil {
		t.Fatal(err)
	}
	catalogued, err := s.ListCatalogBooks(ctx, u.ID, books.ID, nil, 10)
	if err != nil || len(catalogued) != 1 {
		t.Fatal(catalogued, err)
	}
	if _, err := s.ReconcileFolderAudiobooks(ctx, audio.ID, []store.ObservedAudiobook{{
		RelativePath: "book.m4b", SizeBytes: 456, MTime: now, ContentSHA256: "aud", Title: "Book", DurationSeconds: 3600,
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	known, err := s.AudiobooksInFolder(ctx, audio.ID)
	if err != nil || len(known) != 1 {
		t.Fatal(known, err)
	}
	link := store.BookAudiobook{
		BookID: catalogued[0].ID, AudiobookID: known[0].ID,
		EditionSHA: "sha", AudiobookSHA: "aud", Source: "title_author",
		State: store.BookAudiobookActive, MappingKey: "mk", MappingJSON: []byte(`{"version":1}`), UpdatedAt: now,
	}
	if err := s.UpsertBookAudiobook(ctx, link, now); err != nil {
		t.Fatal(err)
	}
	q := s.AlignmentQueue()
	spec := store.AlignmentSpec{User: u.ID, Book: link.BookID, Source: "native", Recording: link.AudiobookID, Edition: "sha", Revision: "aud", Generation: "mk"}
	if _, err := q.Submit(ctx, "job", spec); err != nil {
		t.Fatal(err)
	}
	j, err := q.Claim(ctx, "token")
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Update(ctx, j, "token", ""); err != nil {
		t.Fatalf("lease not authorized before the change: %v", err)
	}
	if err := s.DeleteBookAudiobook(ctx, link.BookID); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertBookAudiobook(ctx, link, now); err != nil {
		t.Fatal(err)
	}
	if err := q.Update(ctx, j, "token", "bad"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("lease survived a relink: %v", err)
	}
}
