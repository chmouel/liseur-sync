package webui

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/metadata"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

type collectionView struct {
	store.Collections
	Children, Targets          []store.Collection
	Ancestors                  []string
	Parents                    map[string]string
	Counts                     map[string]int
	Volumes                    []SeriesVolume
	Next                       *SeriesVolume
	Finished                   int
	Sort, Back, Problem        string
	Mode, Name, Query, Notice  string
	Current                    store.Collection
	Book                       store.CollectionBook
	Books                      []store.CollectionBook
	Covers                     map[string][]string
	Uncollected, Total, Offset int
	HasGrants, HasBooks        bool
}

func collectionURL(name string) string {
	if name == "" {
		return "collections"
	}
	return "collections?name=" + url.QueryEscape(name)
}

func collectionIndex(items []store.Collection, name string) int {
	key := metadata.NormalizeName(name)
	return slices.IndexFunc(items, func(c store.Collection) bool { return metadata.NormalizeName(c.Name) == key })
}

func (s *Server) handleCollections(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	ctx := r.Context()
	q := r.URL.Query()
	v := collectionView{Mode: q.Get("mode"), Name: q.Get("name"), Query: q.Get("q"), Covers: map[string][]string{}}
	v.Sort = collectionSort(q.Get("sort"))
	v.Back = collectionBack(q.Get("back"))
	v.Problem = q.Get("problem")
	v.Notice = map[string]string{
		"merged":                "Collections merged.",
		"duplicated":            "Collection duplicated.",
		"copy":                  "Books copied.",
		"move":                  "Books moved.",
		"book marked as read":   "Book marked as read.",
		"book marked as unread": "Book marked as unread.",
		"deleted":               "Collection deleted. Your books are still in the library.",
		"saved":                 "Changes saved.",
		"added":                 "Books added.",
		"removed":               "Removed from collection.",
	}[q.Get("notice")]
	var err error
	v.Collections, err = s.St.Collections(ctx, u.ID)
	if err != nil {
		http.Error(w, "Could not load collections", http.StatusInternalServerError)
		return
	}
	if v.Name != "" {
		i := collectionIndex(v.Items, v.Name)
		if i < 0 {
			http.NotFound(w, r)
			return
		}
		v.Current = v.Items[i]
		v.Name = v.Current.Name
	}
	v.hierarchy()
	switch v.Mode {
	case "new", "rename", "delete", "merge", "duplicate", "parent", "children":
		if v.Mode != "new" && v.Name == "" {
			http.NotFound(w, r)
			return
		}
		collectionsPage(uiCtx(r, u), csrfFor(a), v).Render(ctx, w)
		return
	case "bulk", "add":
		if v.Name == "" {
			http.NotFound(w, r)
			return
		}
	case "book", "order", "uncollected", "":
	default:
		http.NotFound(w, r)
		return
	}
	query := store.CollectionBookQuery{IDsOnly: v.Name == "" && v.Mode == "", MembersOnly: v.Name != "" && (v.Mode == "" || v.Mode == "order" || v.Mode == "bulk")}
	if v.Mode == "book" {
		query.BookID = q.Get("book")
		if query.BookID == "" || strings.ContainsRune(query.BookID, 0) {
			http.NotFound(w, r)
			return
		}
	}
	books, err := s.St.CollectionBooks(ctx, u.ID, query)
	if err != nil {
		http.Error(w, "Could not load books", http.StatusInternalServerError)
		return
	}
	v.HasBooks = len(books) > 0
	if len(books) == 0 && (v.Mode == "add" || v.Mode == "uncollected") {
		folders, err := s.St.ListFolders(ctx, u.ID, "", 1)
		if err != nil {
			http.Error(w, "Could not load folders", http.StatusInternalServerError)
			return
		}
		v.HasGrants = len(folders) > 0
	} else {
		v.HasGrants = true
	}
	v.Offset, _ = strconv.Atoi(q.Get("offset"))
	if v.Offset < 0 {
		v.Offset = 0
	}
	v.selectBooks(books, q.Get("book"))
	if v.Mode == "book" && v.Book.ID == "" {
		http.NotFound(w, r)
		return
	}
	if v.Mode == "book" && v.Back == "" {
		v.Back = "books/" + url.PathEscape(v.Book.ID)
	}
	if v.Mode == "" && len(v.Books) > 0 {
		states, err := s.St.WorkReadings(ctx, u.ID, v.Current.WorkIDs)
		if err != nil {
			http.Error(w, "Could not load reading progress", http.StatusInternalServerError)
			return
		}
		v.readingList(states, books)
	}
	collectionsPage(uiCtx(r, u), csrfFor(a), v).Render(ctx, w)
}

const collectionPageSize = 48

func (v *collectionView) selectBooks(books []store.CollectionBook, bookID string) {
	filed := map[string]bool{}
	for _, c := range v.Items {
		for _, id := range c.WorkIDs {
			filed[id] = true
		}
	}
	already := map[string]bool{}
	for _, id := range v.Current.WorkIDs {
		already[id] = true
	}
	byWork := map[string]store.CollectionBook{}
	query := store.FoldForSearch(v.Query)
	for _, b := range books {
		if b.ID == bookID {
			v.Book = b
		}
		if b.WorkID == "" {
			continue
		}
		// Prefer a readable copy when multiple formats map to one work.
		prior, seen := byWork[b.WorkID]
		if !seen || !isEPUB(prior.MediaType) && isEPUB(b.MediaType) {
			byWork[b.WorkID] = b
		}
	}
	for _, b := range books {
		if b.WorkID != "" && byWork[b.WorkID].ID != b.ID {
			continue
		}
		if !filed[b.WorkID] {
			v.Uncollected++
		}
		if v.Mode != "add" && v.Mode != "uncollected" {
			continue
		}
		if already[b.WorkID] || v.Mode == "uncollected" && filed[b.WorkID] {
			continue
		}
		if query != "" && !strings.Contains(store.FoldForSearch(b.Title+" "+b.Author), query) {
			continue
		}
		if v.Total >= v.Offset && len(v.Books) < collectionPageSize {
			v.Books = append(v.Books, b)
		}
		v.Total++
	}
	if v.Mode == "add" || v.Mode == "uncollected" {
		return
	}
	for _, c := range v.Items {
		for _, id := range c.WorkIDs {
			b := byWork[id]
			if b.ID != "" && len(v.Covers[c.Name]) < 3 {
				v.Covers[c.Name] = append(v.Covers[c.Name], b.ID)
			}
			if c.Name == v.Name {
				b.WorkID = id
				v.Books = append(v.Books, b)
			}
		}
	}
}

func (v collectionView) pageURL(offset int) string {
	return "collections?" + url.Values{"mode": {v.Mode}, "name": {v.Name}, "q": {v.Query}, "offset": {i2s(offset)}}.Encode()
}

func (s *Server) handleSaveCollections(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	dest, err := s.saveCollections(r, u.ID)
	switch {
	case errors.Is(err, store.ErrConflict):
		http.Error(w, "Collections or book details changed. Reload and check your choices before saving.", http.StatusConflict)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, "A book or collection is no longer available. Reload to see the current list.", http.StatusNotFound)
	case errors.Is(err, store.ErrInvalidCollection):
		http.Error(w, "Check your selection. Collection names must be non-empty and unique across your account.", http.StatusBadRequest)
	case err != nil:
		http.Error(w, "Could not save collections. Please try again.", http.StatusInternalServerError)
	default:
		if r.Header.Get("X-Collection-Form") == "1" {
			w.Header().Set("Location", dest)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		redirectRel(w, dest, http.StatusSeeOther)
	}
}

func (s *Server) saveCollections(r *http.Request, user string) (string, error) {
	f := r.PostForm
	data, err := s.St.Collections(r.Context(), user)
	if err != nil {
		return "", err
	}
	if data.Version != f.Get("version") {
		return "", store.ErrConflict
	}
	name := f.Get("name")
	i := collectionIndex(data.Items, name)
	action := f.Get("operation")
	if name != "" {
		if i < 0 {
			return "", store.ErrNotFound
		}
		name = data.Items[i].Name
	}
	fresh := strings.TrimSpace(f.Get("new"))
	dest := "collections?notice=saved"
	var adds []store.CollectionAddition
	switch action {
	case "new":
		if f.Has("parent") {
			name = f.Get("parent")
		}
		data.Items = append(data.Items, store.Collection{Name: fresh, Parent: name, WorkIDs: []string{}})
		dest = collectionURL(fresh) + "&mode=add"
	case "order", "children":
		if i < 0 || action == "children" {
			if err := reorderChildren(data.Items, name, f["order"]); err != nil {
				return "", err
			}
		} else {
			if !sameCollectionSet(data.Items[i].WorkIDs, f["order"]) {
				return "", store.ErrInvalidCollection
			}
			data.Items[i].WorkIDs = f["order"]
		}
		dest = collectionNotice(name, "saved")
	case "book", "add", "file":
		names := f["target"]
		if action == "add" {
			if i < 0 {
				return "", store.ErrNotFound
			}
			names = []string{name}
			dest = collectionURL(name) + "&notice=added"
		} else if fresh != "" {
			data.Items = append(data.Items, store.Collection{Name: fresh, WorkIDs: []string{}})
			names = append(names, fresh)
		}
		ids := f["book"]
		for _, id := range ids {
			if id == "" || strings.ContainsAny(id, "/\\\x00") || id == "." || id == ".." {
				return "", store.ErrInvalidCollection
			}
		}
		if len(ids) == 0 || len(ids) > 500 || action == "book" && len(ids) != 1 {
			return "", store.ErrInvalidCollection
		}
		if action == "file" {
			dest = "collections?mode=uncollected&notice=added"
		}
		if action == "book" {
			dest = "books/" + url.PathEscape(ids[0]) + "?notice=Collections+saved."
			if back := collectionBack(f.Get("back")); back != "" {
				dest = back
			}
			link, err := s.St.UserBookWork(r.Context(), user, ids[0])
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				return "", err
			}
			if link.WorkID != "" {
				for j, c := range data.Items {
					if !slices.Contains(names, c.Name) {
						data.Items[j].WorkIDs = slices.DeleteFunc(c.WorkIDs, func(id string) bool { return id == link.WorkID })
					}
				}
			}
		} else if len(names) == 0 {
			return "", store.ErrInvalidCollection
		}
		adds, err = s.collectionAdditions(r, user, ids, names)
		if err != nil {
			return "", err
		}
	default:
		if i < 0 {
			return "", store.ErrNotFound
		}
		dest, err = editCollection(&data, i, f)
		if err != nil {
			return "", err
		}
	}
	return dest, s.St.SaveCollections(r.Context(), user, data, adds)
}

func sameCollectionSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func (s *Server) collectionAdditions(r *http.Request, user string, ids, names []string) ([]store.CollectionAddition, error) {
	ctx := r.Context()
	rel, err := s.St.CatalogBookRelationsForBooks(ctx, user, ids)
	if err != nil {
		return nil, err
	}
	var adds []store.CollectionAddition
	for _, id := range ids {
		b, err := s.St.CatalogBookByID(ctx, user, id)
		if err != nil {
			return nil, err
		}
		if b.Status != store.BookActive {
			return nil, store.ErrNotFound
		}
		if len(names) == 0 {
			continue
		}
		var author string
		for _, c := range rel.Contributors[id] {
			if isBookAuthor(c) {
				author = c.Name
				break
			}
		}
		edit := store.CatalogMetadataEdit{BookID: id, Digest: b.ContentSHA256}
		edit.Proposed, edit.Editions, edit.Identifiers = workident.Plan(user, store.NewID(), b, rel.Identifiers[id], author)
		edit.Proposed.CreatedAt = time.Now().UTC()
		adds = append(adds, store.CollectionAddition{Book: edit, Names: names})
	}
	return adds, nil
}
