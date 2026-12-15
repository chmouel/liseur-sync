package audiobookshelf

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestTitleKey(t *testing.T) {
	for in, want := range map[string]string{
		"Disquiet Gods: The Sun Eater: Book Six": "disquiet gods",
		"Shadows upon Time: Sun Eater, Book 7":   "shadows upon time",
		"Disquiet Gods (The Sun Eater #6)":       "disquiet gods",
		"Les Dieux inquiets, tome 6":             "les dieux inquiets",
		"Les Dieux Inquiets":                     "les dieux inquiets",
		"Élan vital [Unabridged]":                "elan vital",
		"The Book Thief":                         "the book thief",
		"Example, Book 6":                        "example",
		"Example, book 6":                        "example",
		"Example, Book VI":                       "example",
		"The Book Thief: A Novel":                "the book thief",
	} {
		if got := titleKey(in); got != want {
			t.Errorf("titleKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatchFindsExactlyOneVisibleBook(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	want := f.book(t, "f-main", "dg", "Disquiet Gods", "Christopher Ruocchio")
	f.book(t, "f-main", "sut", "Shadows upon Time", "Christopher Ruocchio")
	f.book(t, "f-main", "other", "Disquiet Gods", "Somebody Else")

	item := Item{Title: "Disquiet Gods: The Sun Eater: Book Six", Authors: []string{"Christopher Ruocchio"}}
	got, err := Match(ctx, f.st, f.user.ID, item)
	if err != nil || got.ID != want {
		t.Fatalf("Match = %v %v, want %s", got.ID, err, want)
	}

	// No author, no match: a title alone is not enough.
	if _, err := Match(ctx, f.st, f.user.ID, Item{Title: "Disquiet Gods"}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("authorless: %v", err)
	}

	// A copy in a folder the account cannot see is not a candidate.
	other := f.addUser(t, "other")
	f.addFolder(t, "f-hidden", other.ID)
	f.book(t, "f-hidden", "dg-hidden", "Disquiet Gods", "Christopher Ruocchio")
	if got, err := Match(ctx, f.st, f.user.ID, item); err != nil || got.ID != want {
		t.Fatalf("hidden copy changed the answer: %v %v", got.ID, err)
	}
	// The other account sees only its copy.
	if got, err := Match(ctx, f.st, other.ID, item); err != nil || got.ID != f.ids["dg-hidden"] {
		t.Fatalf("other account: %v %v", got.ID, err)
	}

	// A second visible copy makes it ambiguous.
	f.book(t, "f-main", "dg2", "Disquiet Gods", "Christopher Ruocchio")
	if _, err := Match(ctx, f.st, f.user.ID, item); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("two copies: %v", err)
	}
}

func TestMatchRefusesTruncatedSearch(t *testing.T) {
	f := newFixture(t)
	var observed []store.ObservedBook
	for i := 0; i < store.MaxSearchLimit+2; i++ {
		title := "Disquiet Gods"
		if i > 0 {
			title = fmt.Sprintf("Disquiet Gods Reference %d", i)
		}
		if i == store.MaxSearchLimit+1 {
			title = "Disquiet Gods: " + strings.Repeat("Extended subtitle ", 300)
		}
		observed = append(observed, store.ObservedBook{RelativePath: fmt.Sprintf("book-%d.epub", i), Title: title,
			SizeBytes: 1000, MTime: f.now, ContentSHA256: fmt.Sprintf("%064x", i+1),
			Contributors: []store.ObservedContributor{{Name: "Christopher Ruocchio", Role: "author"}}})
	}
	if _, err := f.st.ReconcileFolder(t.Context(), f.folder.ID, observed, true, f.now); err != nil {
		t.Fatal(err)
	}
	res, err := f.st.SearchCatalogBooks(t.Context(), store.SearchQuery{UserID: f.user.ID, FolderID: f.folder.ID, Text: "disquiet gods", Limit: store.MaxSearchLimit})
	if err != nil || !res.Truncated {
		t.Fatalf("fixture is not truncated: %v", err)
	}
	exact := 0
	for _, b := range res.Books {
		if titleKey(b.Title) == "disquiet gods" {
			exact++
		}
	}
	if exact != 1 {
		t.Fatalf("fixture must hide the second exact match beyond the cut; got %d", exact)
	}
	item := Item{Title: "Disquiet Gods", Authors: []string{"Christopher Ruocchio"}}
	if _, err := Match(context.Background(), f.st, f.user.ID, item); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("truncated search: %v", err)
	}
}

func TestNumberedCollectionSuggestsVisibleEditionsWithoutLinking(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	id := f.book(t, "f-main", "first", "Ubik", "Dick,Philip K.")
	second := f.book(t, "f-main", "other", "Ubik", "Philip K. Dick")
	f.book(t, "f-main", "wrong", "Ubik", "Other Writer")
	f.addFolder(t, "private", f.addUser(t, "other").ID)
	f.book(t, "private", "hidden", "Ubik", "Philip K. Dick")

	item := Item{ID: "recording", Title: "42 - Ubik - Philip K. Dick - 1969", Authors: []string{"Science Fiction Collection"}}
	if _, err := Match(ctx, f.st, f.user.ID, item); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("collection credits must never trigger automatic sync: %v", err)
	}
	rows := []ItemView{{Item: item}}
	s := &Service{Store: f.st}
	if err := s.suggest(ctx, f.user.ID, "peer", rows); err != nil {
		t.Fatal(err)
	}
	got := rows[0].Suggestions
	if len(got) != 2 || got[0].ID == got[1].ID {
		t.Fatalf("suggestions: %+v", got)
	}
	for _, book := range got {
		if book.ID != id && book.ID != second {
			t.Fatalf("unexpected edition: %+v", book)
		}
		if _, err := f.st.UserBookWork(ctx, f.user.ID, book.ID); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("browsing created a work: %v", err)
		}
	}
}

func TestMatchInvertedCatalogAuthorStillRequiresUniqueBook(t *testing.T) {
	f := newFixture(t)
	item := Item{Title: "Fahrenheit 451", Authors: []string{"Ray Bradbury"}}
	id := f.book(t, "f-main", "first", item.Title, "Bradbury,Ray")
	if got, err := Match(t.Context(), f.st, f.user.ID, item); err != nil || got.ID != id {
		t.Fatalf("inverted name: %s, %v", got.ID, err)
	}
	f.book(t, "f-main", "other", item.Title, "Ray Bradbury")
	if _, err := Match(t.Context(), f.st, f.user.ID, item); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("two visible editions: %v", err)
	}
}

func TestSuggestionsRespectUnlinkAndReservedWork(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	l := f.link(t)
	duplicate := f.observed["f-main"][0]
	duplicate.RelativePath = "copy.epub"
	duplicate.OriginalFilename = duplicate.RelativePath
	f.observed["f-main"] = append(f.observed["f-main"], duplicate)
	if _, err := f.st.ReconcileFolder(t.Context(), "f-main", f.observed["f-main"], true, f.now); err != nil {
		t.Fatal(err)
	}
	books, err := f.st.BooksInFolder(t.Context(), "f-main")
	if err != nil {
		t.Fatal(err)
	}
	for _, book := range books {
		if book.RelativePath == duplicate.RelativePath {
			if _, err := f.st.UserBookWork(t.Context(), f.user.ID, book.ID); !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("copy unexpectedly mapped: %v", err)
			}
			catalog, err := f.st.CatalogBookByID(t.Context(), f.user.ID, book.ID)
			if err != nil {
				t.Fatal(err)
			}
			if workID, err := CandidateWork(t.Context(), f.st, f.user.ID, catalog); err != nil || workID != l.WorkID {
				t.Fatalf("copy identity: %q, %v", workID, err)
			}
		}
	}
	other := Item{ID: "other", Title: "The Book", Authors: []string{"An Author"}}
	rows := []ItemView{{Link: &l}, {Item: other}}
	if err := f.service.suggest(t.Context(), f.user.ID, l.PeerIdentity, rows); err != nil || len(rows[1].Suggestions) != 0 {
		t.Fatalf("reserved work suggested: %+v, %v", rows, err)
	}
	if err := f.service.Mutate(t.Context(), f.user.ID, "item", l.Generation, "unlink"); err != nil {
		t.Fatal(err)
	}
	views, err := f.service.View(t.Context(), f.user.ID)
	if err != nil || len(views) != 1 || views[0].Link != nil || len(views[0].Suggestions) != 0 {
		t.Fatalf("unlinked pair suggested: %+v, %v", views, err)
	}
}

type disappearingSuggestionStore struct {
	store.Store
	missingBook   string
	missingFolder string
	lookupCount   int
}

func (s *disappearingSuggestionStore) UserBookWork(ctx context.Context, userID, bookID string) (store.UserBookWork, error) {
	s.lookupCount++
	return s.Store.UserBookWork(ctx, userID, bookID)
}

func (s *disappearingSuggestionStore) CatalogBookIdentifiers(ctx context.Context, userID, bookID string) ([]store.BookIdentifier, error) {
	if bookID == s.missingBook {
		return nil, store.ErrNotFound
	}
	return s.Store.CatalogBookIdentifiers(ctx, userID, bookID)
}

func (s *disappearingSuggestionStore) FolderByID(ctx context.Context, userID, folderID string) (store.Folder, error) {
	if folderID == s.missingFolder {
		return store.Folder{}, store.ErrNotFound
	}
	return s.Store.FolderByID(ctx, userID, folderID)
}

func TestSuggestionsSkipAuthorMismatchAndDisappearedCandidates(t *testing.T) {
	f := newFixture(t)
	wrong := f.book(t, "f-main", "wrong", "Shared Title", "Other Writer")
	right := f.book(t, "f-main", "right", "Shared Title", "Right Writer")
	st := &disappearingSuggestionStore{Store: f.st, missingBook: right}
	s := &Service{Store: st}
	row := []ItemView{{Item: Item{ID: "audio", Title: "Shared Title", Authors: []string{"Right Writer"}}}}
	if err := s.suggest(t.Context(), f.user.ID, "peer", row); err != nil || len(row[0].Suggestions) != 0 {
		t.Fatalf("disappeared book: %+v, %v", row, err)
	}
	if st.lookupCount != 1 {
		t.Fatalf("work lookups = %d, want only the author match; wrong book %s", st.lookupCount, wrong)
	}
	st.missingBook, st.missingFolder = "", "f-main"
	st.lookupCount = 0
	if err := s.suggest(t.Context(), f.user.ID, "peer", row); err != nil || len(row[0].Suggestions) != 0 {
		t.Fatalf("revoked folder: %+v, %v", row, err)
	}
}
