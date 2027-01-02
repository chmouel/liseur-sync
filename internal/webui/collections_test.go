package webui

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestCollections(t *testing.T) {
	ts, st := testServer(t)
	book := seedFolderBook(t, st, "home", "sea.epub", "At Sea")
	cookie := loginCookie(t, ts)
	const path = "/ui/collections"
	resp, err := noRedirect().Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 303 {
		t.Fatal(resp.StatusCode)
	}
	_, html := page(t, ts, cookie, path)
	csrf := extractCSRF(t, html)
	save := func(action string, fields url.Values, want int) {
		t.Helper()
		data, err := st.Collections(t.Context(), "u1")
		if err != nil {
			t.Fatal(err)
		}
		fields.Set("operation", action)
		fields.Set("csrf", csrf)
		fields.Set("version", data.Version)
		if status, body := postForm(t, ts, cookie, path, fields); status != want {
			t.Fatalf("%s: %d %s", action, status, body)
		}
	}
	if status, _ := postForm(t, ts, cookie, path, url.Values{"operation": {"new"}}); status != 403 {
		t.Fatal(status)
	}
	save("new", url.Values{"new": {"Travel"}}, 303)
	save("new", url.Values{"new": {"travel"}}, 400)
	save("add", url.Values{"name": {"Travel"}, "book": {book}}, 303)
	save("book", url.Values{"target": {"Travel"}, "new": {"Club"}, "book": {book}}, 303)
	for _, p := range []string{path + "?name=Travel", path + "?name=Club", "/ui/books/" + book} {
		if status, html := page(t, ts, cookie, p); status != 200 || !strings.Contains(html, "At Sea") {
			t.Fatalf("missing book at %s: %d", p, status)
		}
	}
	save("rename", url.Values{"name": {"Travel"}, "new": {"Trip"}}, 303)
	save("order", url.Values{"order": {"Club", "Trip"}}, 303)
	save("new", url.Values{"new": {"Summer"}, "parent": {"Trip"}}, 303)
	save("parent", url.Values{"name": {"Trip"}, "destination": {"Summer"}}, 400)
	save("merge", url.Values{"name": {"Trip"}, "destination": {"Summer"}, "confirm": {"yes"}}, 400)
	save("duplicate", url.Values{"name": {"Trip"}, "new": {"Copy"}}, 303)
	snapshot, err := st.Collections(t.Context(), "u1")
	if err != nil || len(snapshot.Items) != 4 || snapshot.Items[2].Parent != "Trip" || !slices.Equal(snapshot.Items[3].WorkIDs, snapshot.Items[1].WorkIDs) {
		t.Fatal(snapshot, err)
	}
	id := snapshot.Items[3].WorkIDs[0]
	save("bulk", url.Values{"name": {"Copy"}, "work": {id}, "change": {"remove"}}, 400)
	save("bulk", url.Values{"name": {"Copy"}, "work": {id}, "change": {"move"}, "destination": {"Summer"}}, 303)
	save("bulk", url.Values{"name": {"Summer"}, "work": {id}, "change": {"copy"}, "destination": {"Trip"}}, 303)
	save("rename", url.Values{"name": {"Trip"}, "new": {"Travel"}}, 303)
	save("merge", url.Values{"name": {"Travel"}, "destination": {"Copy"}, "confirm": {"yes"}}, 303)
	snapshot, err = st.Collections(t.Context(), "u1")
	if err != nil || len(snapshot.Items) != 3 || snapshot.Items[1].Parent != "Copy" || !slices.Equal(snapshot.Items[2].WorkIDs, []string{id}) {
		t.Fatal(snapshot, err)
	}
	save("delete", url.Values{"name": {"Copy"}}, 303)
	if _, html := page(t, ts, cookie, path); !strings.Contains(html, "Summer") {
		t.Fatal("child was not promoted")
	}
	save("rename", url.Values{"name": {"Summer"}, "new": {"Trip"}}, 303)
	if err := st.UnassignUserFolder(t.Context(), "u1", "home"); err != nil {
		t.Fatal(err)
	}
	if _, html := page(t, ts, cookie, path+"?name=Trip"); strings.Contains(html, "At Sea") || !strings.Contains(html, "Unavailable book") {
		t.Fatal("hidden book is not removable or exposed title")
	}
	save("add", url.Values{"name": {"Trip"}, "book": {book}}, 404)
	data, err := st.Collections(t.Context(), "u1")
	if err != nil || len(data.Items) != 2 || data.Items[0].Name != "Club" || len(data.Items[1].WorkIDs) != 1 {
		t.Fatal(data, err)
	}
	save("remove", url.Values{"name": {"Trip"}, "work": {data.Items[1].WorkIDs[0]}}, 303)
	save("delete", url.Values{"name": {"Trip"}}, 303)
	data, err = st.Collections(t.Context(), "u1")
	if err != nil || len(data.Items) != 1 || len(data.Items[0].WorkIDs) != 1 {
		t.Fatal(data, err)
	}
}

func TestCollectionReadingOrder(t *testing.T) {
	const epub = "application/epub+zip"
	books := []store.CollectionBook{
		{ID: "a", WorkID: "one", Title: "Zulu", MediaType: epub},
		{ID: "b", WorkID: "two", Title: "Bravo", MediaType: "application/pdf"},
		{ID: "c", WorkID: "three", Title: "Alpha", MediaType: epub},
		{ID: "d", WorkID: "four", Title: "Delta", MediaType: epub},
	}
	states := map[string]store.WorkReading{
		"two":   {HasPosition: true, Progression: .5},
		"three": {HasPosition: true, Progression: .2},
		"four":  {Choice: store.ReadingStatusFinished},
	}
	for sort, want := range map[string]string{"": "abcd", "title": "cbda", "added": "dcba", "progress": "dbca"} {
		v := collectionView{Books: books, Sort: sort}
		v.readingList(states, []store.CollectionBook{books[3], books[2], books[1], books[0]})
		var order string
		for _, b := range v.Volumes {
			order += b.BookID
		}
		if order != want || v.Next == nil || v.Next.BookID != "c" || v.Finished != 1 {
			t.Errorf("%q: order %q next %+v finished %d", sort, order, v.Next, v.Finished)
		}
	}
}

func TestCollectionBack(t *testing.T) {
	for _, path := range []string{"https://example.com/library", "//example.com/library", "folders/../search", "folders/%2f/search", "books/id", "library#oops"} {
		if collectionBack(path) != "" {
			t.Errorf("accepted %q", path)
		}
	}
	for _, path := range []string{"library?filter=reading", "folders/home/search?entity=one&entity=two&q=sea"} {
		if collectionBack(path) != path {
			t.Errorf("lost %q", path)
		}
	}
}

func TestCollectionPrefersReadableCopy(t *testing.T) {
	list := store.Collection{Name: "Travel", WorkIDs: []string{"sea", "land"}}
	v := collectionView{Name: list.Name, Current: list, Collections: store.Collections{Items: []store.Collection{list}}, Covers: map[string][]string{}}
	books := []store.CollectionBook{
		{ID: "new", WorkID: "sea", MediaType: "application/pdf"},
		{ID: "other", WorkID: "land", MediaType: "application/pdf"},
		{ID: "old", WorkID: "sea", MediaType: "application/epub+zip"},
	}
	for _, mode := range []string{"add", "uncollected"} {
		picker := collectionView{Mode: mode}
		picker.selectBooks(books, "")
		if picker.Uncollected != 2 || picker.Total != 2 || len(picker.Books) != 2 || picker.Books[1].ID != "old" {
			t.Fatalf("%s: expected one copy per work, got %+v", mode, picker.Books)
		}
	}
	v.selectBooks(books, "")
	v.readingList(nil, books)
	if v.Next == nil || v.Next.BookID != "old" || len(v.Volumes) != 2 || v.Volumes[1].BookID != "other" || v.Volumes[1].CanRead {
		t.Fatalf("unexpected next read %+v for %+v", v.Next, v.Volumes)
	}
}
