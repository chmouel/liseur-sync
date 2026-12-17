package webui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

// BookAudiobookshelfView is the Audiobookshelf tab state on a book's details page.
type BookAudiobookshelfView struct {
	HasCover      bool
	Generation    generationView
	BookID        string
	Item          *audiobookshelf.ItemView
	SearchQuery   string
	SearchResults []audiobookshelf.Item
	Searched      bool
	Unavailable   bool
	Notice        string
	ErrMsg        string
}

func (v *BookAudiobookshelfView) Linked() bool {
	return v != nil && v.Item != nil && v.Item.Link != nil
}

func (v BookAudiobookshelfView) RecordingTitle() string {
	if v.Item == nil {
		return ""
	}
	title, _ := v.Item.Item.Credits()
	return orPlaceholder(title)
}

func (v BookAudiobookshelfView) RecordingMeta() string {
	if v.Item == nil {
		return ""
	}
	item := v.Item.Item
	_, authors := item.Credits()
	if len(authors) > 0 && len(item.Narrators) > 0 {
		return strings.Join(authors, ", ") + " · Read by " + absItemMeta(item)
	}
	return absItemMeta(item)
}

func absItemMeta(item audiobookshelf.Item) string {
	var parts []string
	if len(item.Narrators) > 0 {
		parts = append(parts, strings.Join(item.Narrators, ", "))
	} else {
		_, authors := item.Credits()
		if len(authors) > 0 {
			parts = append(parts, strings.Join(authors, ", "))
		}
	}
	if item.Language != "" {
		parts = append(parts, formatAudioLanguage(item.Language))
	}
	if item.Duration > 0 {
		parts = append(parts, audioDuration(item.Duration))
	}
	return strings.Join(parts, " · ")
}

func formatAudioLanguage(lang string) string {
	l := strings.TrimSpace(lang)
	switch strings.ToLower(l) {
	case "en", "eng", "en-us", "en-gb":
		return "English"
	case "fr", "fra", "fre", "fr-fr", "fr-ca":
		return "French"
	case "de", "deu", "ger":
		return "German"
	case "es", "spa":
		return "Spanish"
	case "it", "ita":
		return "Italian"
	case "pt", "por":
		return "Portuguese"
	case "ja", "jpn":
		return "Japanese"
	default:
		return l
	}
}

func (s *Server) bookAudiobookshelfView(ctx context.Context, u *store.User, book store.CatalogBook) *BookAudiobookshelfView {
	if !s.audiobookAccess(u) || !bookReadable(book) {
		return nil
	}
	v := &BookAudiobookshelfView{
		HasCover:    book.CoverSHA256 != "",
		Generation:  s.generation(u.ID, book.ID, "audiobookshelf"),
		BookID:      book.ID,
		SearchQuery: s.defaultSpotifyQuery(ctx, u, book),
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	item, err := s.Audiobookshelf.BookView(lookupCtx, u.ID, book.ID)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			v.Unavailable = true
			v.ErrMsg = "Audiobookshelf is unavailable right now."
		}
		return v
	}
	v.Item = item
	if item != nil && v.Generation.Enabled {
		v.Generation.Tracks = len(item.Item.PlaybackFiles())
	}
	return v
}

func (s *Server) handleBookAudiobookshelfSearch(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	bookID := r.PathValue("id")
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, bookID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "could not load book", http.StatusInternalServerError)
		return
	}
	v := s.bookAudiobookshelfView(r.Context(), u, book)
	if v == nil {
		http.NotFound(w, r)
		return
	}
	query := strings.TrimSpace(r.FormValue("q"))
	v.SearchQuery = query
	if utf8.RuneCountInString(query) > 256 {
		v.ErrMsg = "Use 256 characters or fewer."
	} else {
		v.Searched = true
		searchCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		items, err := s.Audiobookshelf.SearchItems(searchCtx, u.ID, bookID, query)
		if err != nil {
			v.ErrMsg = "Audiobookshelf is unavailable. Try again."
		} else {
			v.SearchResults = items
		}
	}
	if isHTMX(r) && r.Header.Get("HX-Target") == "abs-search-results" {
		fragmentHTML(w)
		bookAudiobookshelfSearchResults(bookPagePrefix(bookID), csrfFor(a), *v).Render(r.Context(), w)
		return
	}
	s.renderBookAudiobookshelfPanel(w, r, a, u, *v)
}

func (s *Server) handleBookAudiobookshelfLink(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	bookID := r.PathValue("id")
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, bookID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "could not load book", http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	itemID := strings.TrimSpace(r.FormValue("item_id"))
	replaceItem := strings.TrimSpace(r.FormValue("replace_item_id"))
	replaceGen := strings.TrimSpace(r.FormValue("replace_generation"))
	if replaceItem != "" && replaceItem != itemID {
		err = s.Audiobookshelf.ReplaceLink(ctx, u.ID, replaceItem, replaceGen, itemID, bookID)
	} else {
		err = s.Audiobookshelf.Link(ctx, u.ID, itemID, bookID)
	}
	v := s.bookAudiobookshelfView(r.Context(), u, book)
	if v == nil {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		v.ErrMsg = absMutationError(err)
	} else {
		v.Notice = "Recording linked."
	}
	if isHTMX(r) {
		s.renderBookAudiobookshelfPanel(w, r, a, u, *v)
		return
	}
	s.redirectWithFlash(w, r, "books/"+url.PathEscape(bookID)+"?tab=audiobookshelf", v.Notice, v.ErrMsg)
}

func (s *Server) handleBookAudiobookshelfAction(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	bookID := r.PathValue("id")
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, bookID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "could not load book", http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	action := strings.TrimSpace(r.FormValue("action"))
	err = s.Audiobookshelf.Mutate(ctx, u.ID, r.FormValue("item_id"), r.FormValue("generation"), action)
	v := s.bookAudiobookshelfView(r.Context(), u, book)
	if v == nil {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		v.ErrMsg = absMutationError(err)
	} else {
		v.Notice = "Recording unlinked."
	}
	if isHTMX(r) {
		s.renderBookAudiobookshelfPanel(w, r, a, u, *v)
		return
	}
	s.redirectWithFlash(w, r, "books/"+url.PathEscape(bookID)+"?tab=audiobookshelf", v.Notice, v.ErrMsg)
}

func (s *Server) renderBookAudiobookshelfPanel(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v BookAudiobookshelfView,
) {
	if isHTMX(r) {
		fragmentHTML(w)
		bookAudiobookshelfPanel(bookPagePrefix(v.BookID), csrfFor(a), v).Render(r.Context(), w)
		return
	}
	page, ok := s.bookView(r, u, v.BookID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page.Audiobookshelf = &v
	page.AudioOpen = true
	page.ActiveAudioTab = "audiobookshelf"
	bookPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), page).Render(r.Context(), w)
}

func absMutationError(err error) string {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, audiobookshelf.ErrNotFound):
		return "The ebook or recording is no longer available."
	case errors.Is(err, store.ErrConflict):
		return "The link changed or that recording is already linked. Refresh and try again."
	case errors.Is(err, store.ErrInvalidInput), errors.Is(err, audiobookshelf.ErrNoAlignment):
		return "Could not link this recording. Check the ebook and recording."
	default:
		return "Audiobookshelf is unavailable. Try again later."
	}
}
