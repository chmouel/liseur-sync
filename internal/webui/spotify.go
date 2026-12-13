package webui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
)

const (
	spotifyStateTTL   = 10 * time.Minute
	spotifyPreviewTTL = 10 * time.Minute
)

var spotifyClientID = regexp.MustCompile("^[a-zA-Z0-9]{32}$")

type spotifyOAuthState struct {
	ClientID    string
	SessionID   string
	UserID      string
	Verifier    string
	RedirectURI string
	ReturnTo    string
	ExpiresAt   time.Time
}

type spotifyCachedPreview struct {
	SessionID   string
	UserID      string
	BookID      string
	EditionSHA  string
	AudiobookID string
	Preview     spotify.SyncPreview
	PreviewedAt time.Time
	ExpiresAt   time.Time
}

type spotifyMemStore struct {
	mu       sync.Mutex
	states   map[string]spotifyOAuthState
	previews map[string]spotifyCachedPreview
}

func (m *spotifyMemStore) putState(key string, st spotifyOAuthState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.states == nil {
		m.states = make(map[string]spotifyOAuthState)
	}
	now := time.Now()
	for k, v := range m.states {
		if now.After(v.ExpiresAt) {
			delete(m.states, k)
		}
	}
	m.states[key] = st
}

func (m *spotifyMemStore) takeState(key string) (spotifyOAuthState, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[key]
	if ok {
		delete(m.states, key)
	}
	if !ok || time.Now().After(st.ExpiresAt) {
		return spotifyOAuthState{}, false
	}
	return st, true
}

func (m *spotifyMemStore) putPreview(key string, p spotifyCachedPreview) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.previews == nil {
		m.previews = make(map[string]spotifyCachedPreview)
	}
	now := time.Now()
	for k, v := range m.previews {
		if now.After(v.ExpiresAt) {
			delete(m.previews, k)
		}
	}
	m.previews[key] = p
}

func (m *spotifyMemStore) getPreview(key string) (spotifyCachedPreview, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.previews[key]
	if !ok || time.Now().After(p.ExpiresAt) {
		delete(m.previews, key)
		return spotifyCachedPreview{}, false
	}
	return p, true
}

// BookSpotifyView holds the state rendered inside the book page's Spotify card.
type BookSpotifyView struct {
	Status        spotify.Status
	Align         bool
	Fallback      *spotify.Place
	BookID        string
	CanRead       bool
	Connected     bool
	Link          *store.SpotifyBookLink
	SearchQuery   string
	SearchResults []spotify.Audiobook
	Searched      bool
	PreviewToken  string
	Preview       *spotify.SyncPreview
	CurrentProg   *float64
	Notice        string
	ErrMsg        string
	NeedReconnect bool
}

func (s *Server) SpotifyService() *spotify.Service {
	s.spotifyMu.RLock()
	defer s.spotifyMu.RUnlock()
	return s.Spotify
}

func (s *Server) setSpotifyService(srv *spotify.Service) {
	s.spotifyMu.Lock()
	defer s.spotifyMu.Unlock()
	s.Spotify = srv
}

func (s *Server) spotifyEnabled() bool {
	return s.SpotifyService() != nil
}

type spotifyLibraryRow struct {
	BookID, Title, AudioTitle, Authors string
	Status                             spotify.Status
}

func (s *Server) handleSpotifyLibrary(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	connected, err := sp.Connected(r.Context(), u.ID)
	if err != nil {
		http.Error(w, "Could not check the Spotify connection.", http.StatusInternalServerError)
		return
	}
	var rows []spotifyLibraryRow
	if connected {
		rows, err = s.spotifyLibrary(r.Context(), u.ID)
		if err != nil {
			http.Error(w, "Could not load linked books.", http.StatusInternalServerError)
			return
		}
	}
	spotifyLibraryPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), connected, rows).Render(r.Context(), w)
}

// The shelf uses stored observations. Opening it should never poll every recording.
func (s *Server) spotifyLibrary(ctx context.Context, userID string) ([]spotifyLibraryRow, error) {
	books, err := s.St.ListSpotifyBooks(ctx, userID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, b := range books {
		if b.WorkID != "" {
			ids = append(ids, b.WorkID)
		}
	}
	var readings map[string]store.WorkReading
	if len(ids) > 0 {
		readings, err = s.St.WorkReadings(ctx, userID, ids)
		if err != nil {
			return nil, err
		}
	}
	rows := make([]spotifyLibraryRow, 0, len(books))
	for _, b := range books {
		rows = append(rows, spotifyLibraryRow{
			BookID: b.BookID, Title: b.Title, AudioTitle: b.AudioTitle, Authors: b.Authors,
			Status: spotify.Cached(store.SpotifyBookLink{State: b.State}, b.SHA256, readings[b.WorkID].Progression),
		})
	}
	return rows, nil
}

func (s *Server) spotifyRedirectURI(r *http.Request) string {
	if sp := s.SpotifyService(); sp != nil && sp.Cfg.RedirectURL != "" {
		return sp.Cfg.RedirectURL
	}
	return s.serverBaseURL(r) + "/ui/spotify/callback"
}

// safeSpotifyReturnTo turns the return_to form value (a path under /ui/)
// into a UI-root-relative target such as "books/{id}", which
// redirectWithFlash joins to the request's relPrefix so the redirect
// stays under a stripped proxy prefix. Anything that is not a plain path
// under /ui/ — another origin, a scheme, backslashes, dot segments —
// becomes "settings".
func safeSpotifyReturnTo(raw string) string {
	const fallback = "settings"
	raw = strings.TrimSpace(raw)
	rest, ok := strings.CutPrefix(raw, "/ui/")
	if !ok || rest == "" || strings.HasPrefix(rest, "/") || strings.ContainsAny(rest, "\\\r\n") {
		return fallback
	}
	u, err := url.Parse(rest)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Path == "" {
		return fallback
	}
	for _, seg := range strings.Split(u.Path, "/") {
		if seg == "." || seg == ".." {
			return fallback
		}
	}
	return rest
}

func (s *Server) bookSpotifyView(ctx context.Context, u *store.User, book store.CatalogBook, currentProg *float64) *BookSpotifyView {
	sp := s.SpotifyService()
	if sp == nil || !bookReadable(book) {
		return nil
	}
	connected, err := sp.Connected(ctx, u.ID)
	if err != nil || !connected {
		return nil
	}
	v := &BookSpotifyView{
		BookID:      book.ID,
		CanRead:     bookReadable(book),
		Connected:   connected,
		CurrentProg: currentProg,
	}
	if link, err := s.St.SpotifyBookLink(ctx, u.ID, book.ID); err == nil {
		v.Link = &link
		var p float64
		if currentProg != nil {
			p = *currentProg
		}
		v.Status = spotify.Cached(link, book.ContentSHA256, p)
	} else {
		v.SearchQuery = s.defaultSpotifyQuery(ctx, u, book)
	}
	return v
}

func spotifySearchTrigger(v BookSpotifyView) string {
	triggers := "submit, input changed delay:650ms from:find input[type=search]"
	if !v.Searched && v.ErrMsg == "" && v.SearchQuery != "" {
		return triggers + ", intersect once"
	}
	return triggers
}

func (s *Server) handleSpotifyConnect(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	state, err := s.generateSecret()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	verifier, challenge, err := spotify.NewPKCE()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	client := *sp.Client
	if id := strings.TrimSpace(r.FormValue("client_id")); id != "" {
		if !spotifyClientID.MatchString(id) {
			s.redirectWithFlash(w, r, "settings", "", "Enter the 32-character Spotify client ID.")
			return
		}
		client.ClientID = id
	}
	if client.ClientID == "" {
		s.redirectWithFlash(w, r, "settings", "", "Enter your Spotify client ID in Settings.")
		return
	}
	cbURL := s.spotifyRedirectURI(r)
	returnTo := safeSpotifyReturnTo(r.FormValue("return_to"))
	s.spotifyMem.putState(state, spotifyOAuthState{
		SessionID:   a.ID,
		UserID:      u.ID,
		Verifier:    verifier,
		ClientID:    client.ClientID,
		RedirectURI: cbURL,
		ReturnTo:    returnTo,
		ExpiresAt:   time.Now().Add(spotifyStateTTL),
	})
	authURL := client.AuthorizeURL(cbURL, state, challenge)
	http.Redirect(w, r, authURL, http.StatusSeeOther)
}

// handleSpotifyCallback receives Spotify's OAuth redirect. The session
// cookie is SameSite=Strict, so the cross-site redirect from
// accounts.spotify.com arrives without it. When no session is present on
// the first arrival, we render a same-origin meta-refresh page that
// navigates once more from this origin — bringing the SameSite=Strict
// cookie along without weakening cookie security.
func (s *Server) handleSpotifyCallback(w http.ResponseWriter, r *http.Request) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")

	a, u, ok := s.session(r)
	if !ok {
		q := r.URL.Query()
		if q.Get("bounced") != "1" {
			next := url.Values{"bounced": {"1"}}
			for _, k := range []string{"code", "state", "error"} {
				if v := q.Get(k); v != "" {
					next.Set(k, v)
				}
			}
			// Relative to /ui/spotify/callback itself, so the bounce
			// stays under whatever prefix a proxy mounted the UI at.
			self := "callback?" + next.Encode()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			spotifyCallbackBouncePage(self).Render(r.Context(), w)
			return
		}
		redirectRel(w, relPrefix(r.URL.Path)+"login", http.StatusSeeOther)
		return
	}
	s.renewSession(w, r, a)

	stateKey := strings.TrimSpace(r.URL.Query().Get("state"))
	st, ok := s.spotifyMem.takeState(stateKey)
	if !ok || st.SessionID != a.ID || st.UserID != u.ID {
		s.redirectWithFlash(w, r, "settings", "", "Spotify authorization expired or did not match your session. Please try again.")
		return
	}
	if errCode := strings.TrimSpace(r.URL.Query().Get("error")); errCode != "" {
		msg := "Spotify authorization was cancelled."
		if errCode != "access_denied" {
			msg = "Spotify authorization failed (" + errCode + ")."
		}
		s.redirectWithFlash(w, r, st.ReturnTo, "", msg)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		s.redirectWithFlash(w, r, st.ReturnTo, "", "Spotify did not return an authorization code.")
		return
	}
	tok, err := sp.ExchangeCode(r.Context(), st.ClientID, code, st.RedirectURI, st.Verifier)
	if err != nil || tok.RefreshToken == "" {
		s.redirectWithFlash(w, r, st.ReturnTo, "", "Could not complete Spotify sign-in. Please try again.")
		return
	}
	if err := sp.Connect(r.Context(), u.ID, tok.RefreshToken, st.ClientID); err != nil {
		s.redirectWithFlash(w, r, st.ReturnTo, "", "Could not save Spotify connection.")
		return
	}
	s.redirectWithFlash(w, r, st.ReturnTo, "Spotify connected.", "")
}

func (s *Server) handleSpotifyDisconnect(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := sp.Disconnect(r.Context(), u.ID); err != nil {
		s.redirectWithFlash(w, r, "settings", "", "Could not disconnect Spotify.")
		return
	}
	s.redirectWithFlash(w, r, "settings", "Spotify disconnected.", "")
}

func (s *Server) handleBookSpotifySearch(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	sp := s.SpotifyService()
	if sp == nil {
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
	v := s.bookSpotifyView(r.Context(), u, book, s.currentBookProgression(r.Context(), u, book.ID))
	if v == nil {
		http.NotFound(w, r)
		return
	}
	live := isHTMX(r) && r.Header.Get("HX-Target") == "spotify-search-results"
	if v.Link == nil {
		query := strings.TrimSpace(r.FormValue("q"))
		if query == "" && !live {
			query = v.SearchQuery
		}
		title := book.Title
		if live && query != v.SearchQuery {
			title = ""
		}
		v.SearchQuery = query
		switch n := utf8.RuneCountInString(query); {
		case n > 256:
			v.ErrMsg = "Use 256 characters or fewer."
		case n >= 2:
			v.Searched = true
			v.SearchResults, err = sp.Search(r.Context(), u.ID, query, title)
			if err != nil {
				applySpotifyError(v, err)
			}
		}
	}
	if live {
		if !v.NeedReconnect && v.Link == nil {
			fragmentHTML(w)
			spotifySearchResults(bookPagePrefix(bookID), csrfFor(a), *v).Render(r.Context(), w)
			return
		}
		w.Header().Set("HX-Retarget", "#spotify-card")
		w.Header().Set("HX-Reswap", "outerHTML")
	}
	s.renderBookSpotifyCard(w, r, a, u, *v)
}

func (s *Server) handleBookSpotifyLink(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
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
	raw := strings.TrimSpace(r.FormValue("spotify_url"))
	link, err := sp.LinkBook(r.Context(), u.ID, bookID, raw)
	v := s.bookSpotifyView(r.Context(), u, book, s.currentBookProgression(r.Context(), u, book.ID))
	if v == nil {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		applySpotifyError(v, err)
	} else {
		v.Link = &link
		v.Notice = "Linked to Spotify."
	}
	if isHTMX(r) {
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	s.redirectWithFlash(w, r, "books/"+url.PathEscape(bookID), v.Notice, v.ErrMsg)
}

func (s *Server) handleBookSpotifyUnlink(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.spotifyEnabled() {
		http.NotFound(w, r)
		return
	}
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
	if err := s.St.DeleteSpotifyBookLink(r.Context(), u.ID, bookID); err != nil {
		http.Error(w, "could not unlink Spotify audiobook", http.StatusInternalServerError)
		return
	}
	v := s.bookSpotifyView(r.Context(), u, book, s.currentBookProgression(r.Context(), u, book.ID))
	if v == nil {
		http.NotFound(w, r)
		return
	}
	v.Link = nil
	v.Notice = "Unlinked from Spotify."
	if isHTMX(r) {
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	s.redirectWithFlash(w, r, "books/"+url.PathEscape(bookID), v.Notice, "")
}

func (s *Server) handleBookSpotifyPreview(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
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
	curProg := s.currentBookProgression(r.Context(), u, book.ID)
	v := s.bookSpotifyView(r.Context(), u, book, curProg)
	if v == nil {
		http.NotFound(w, r)
		return
	}
	if v.Link == nil {
		v.ErrMsg = "Link a Spotify audiobook first."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	linear := r.FormValue("linear") == "1"
	if linear && r.FormValue("confirm_whole_book") != "1" {
		v.ErrMsg = "Confirm the audiobook covers the whole book to estimate."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	preview, err := sp.PreviewSync(r.Context(), u.ID, book, *v.Link, linear)
	if err != nil {
		applySpotifyError(v, err)
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	token, err := s.generateSecret()
	if err != nil {
		v.ErrMsg = "Could not prepare Spotify preview."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	now := time.Now().UTC().Truncate(time.Second)
	s.spotifyMem.putPreview(token, spotifyCachedPreview{
		SessionID:   a.ID,
		UserID:      u.ID,
		BookID:      book.ID,
		EditionSHA:  book.ContentSHA256,
		AudiobookID: v.Link.SpotifyAudiobookID,
		Preview:     preview,
		PreviewedAt: now,
		ExpiresAt:   now.Add(spotifyPreviewTTL),
	})
	v.PreviewToken = token
	v.Preview = &preview
	s.renderBookSpotifyCard(w, r, a, u, *v)
}

func (s *Server) handleBookSpotifyApply(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.spotifyEnabled() {
		http.NotFound(w, r)
		return
	}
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
	v := s.bookSpotifyView(r.Context(), u, book, s.currentBookProgression(r.Context(), u, book.ID))
	if v == nil {
		http.NotFound(w, r)
		return
	}
	if !bookReadable(book) {
		v.ErrMsg = "This book file is not currently available."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	link, err := s.St.SpotifyBookLink(r.Context(), u.ID, bookID)
	if err != nil {
		v.ErrMsg = "This book is no longer linked to Spotify."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	previewToken := strings.TrimSpace(r.FormValue("preview_token"))
	cached, ok := s.spotifyMem.getPreview(previewToken)
	if !ok || cached.SessionID != a.ID || cached.UserID != u.ID || cached.BookID != bookID || cached.AudiobookID != link.SpotifyAudiobookID {
		v.ErrMsg = "That Spotify preview expired. Choose Options → Preview EPUB position from audio to fetch your latest position."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	if cached.EditionSHA != book.ContentSHA256 {
		v.ErrMsg = "This ebook changed since the preview was calculated. Choose Options → Preview EPUB position from audio to try again."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	idx, err := strconv.Atoi(strings.TrimSpace(r.FormValue("candidate_index")))
	if err != nil || idx < 0 || idx >= len(cached.Preview.Candidates) {
		v.ErrMsg = "Choose a valid Spotify chapter to apply."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	chosen := cached.Preview.Candidates[idx]
	if chosen.Mapped == nil || chosen.MapError != nil {
		v.ErrMsg = "That chapter could not be aligned with this ebook, so your position was left unchanged."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}

	workID, err := s.markWorkForBook(r, u.ID, book)
	if err != nil {
		v.ErrMsg = "Could not resolve this book's reading history."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}
	editionSHA := book.ContentSHA256
	opID := spotify.DeterministicOpID(u.ID, editionSHA, link.SpotifyAudiobookID, chosen.Candidate.ChapterID, chosen.Candidate.ResumePositionMs, previewToken)
	op := store.Op{
		OpID:        opID,
		WorkID:      workID,
		EditionSHA:  &editionSHA,
		ClientTS:    cached.PreviewedAt,
		Progression: chosen.Mapped.Progression,
		LocatorJSON: chosen.Mapped.LocatorJSON,
		Origin:      store.OriginNative,
		Coverage:    chosen.Mapped.Coverage,
	}
	results, err := s.St.AppendOps(r.Context(), u.ID, "spotify", []store.Op{op})
	if err != nil || !appliedOrDuplicate(results) {
		v.ErrMsg = "Could not save the new reading position."
		s.renderBookSpotifyCard(w, r, a, u, *v)
		return
	}

	// dest is a UI-root-relative target. A 303 Location resolves against
	// this request (/ui/books/{id}/spotify/apply) and htmx's HX-Redirect
	// against the book page it was posted from, so each takes the prefix
	// of its own base.
	dest := "books/" + url.PathEscape(bookID)
	if r.FormValue("open_reader") == "1" {
		dest += "/read"
	} else {
		dest += "?" + url.Values{"notice": {"Position updated from Spotify."}}.Encode()
	}
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", bookPagePrefix(bookID)+dest)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectRel(w, relPrefix(r.URL.Path)+dest, http.StatusSeeOther)
}

func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func (s *Server) renderBookSpotifyCard(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v BookSpotifyView,
) {
	if isHTMX(r) {
		fragmentHTML(w)
		bookSpotifyCard(bookPagePrefix(v.BookID), csrfFor(a), v).Render(r.Context(), w)
		return
	}
	page, ok := s.bookView(r, u, v.BookID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page.Spotify = &v
	bookPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), page).Render(r.Context(), w)
}

// redirectWithFlash answers with a 303 to dest, a UI-root-relative target
// such as "settings" or "books/{id}", carrying a notice or problem in the
// query. The Location is relative so it stays under a stripped proxy prefix.
func (s *Server) redirectWithFlash(w http.ResponseWriter, r *http.Request, dest, okMsg, errMsg string) {
	u, err := url.Parse(dest)
	if err != nil {
		u = &url.URL{Path: "settings"}
	}
	q := u.Query()
	if okMsg != "" {
		q.Set("notice", okMsg)
	}
	if errMsg != "" {
		q.Set("problem", errMsg)
	}
	u.RawQuery = q.Encode()
	redirectRel(w, relPrefix(r.URL.Path)+u.String(), http.StatusSeeOther)
}

func (s *Server) currentBookProgression(ctx context.Context, u *store.User, bookID string) *float64 {
	link, err := s.St.UserBookWork(ctx, readerID(u), bookID)
	if err != nil {
		return nil
	}
	readings, err := s.St.WorkReadings(ctx, readerID(u), []string{link.WorkID})
	if err != nil {
		return nil
	}
	rd := readings[link.WorkID]
	if !rd.HasPosition {
		return nil
	}
	p := rd.Progression
	return &p
}

func (s *Server) defaultSpotifyQuery(ctx context.Context, u *store.User, book store.CatalogBook) string {
	query := strings.TrimSpace(book.Title)
	if rel, err := s.St.CatalogBookRelationsForBooks(ctx, readerID(u), []string{book.ID}); err == nil {
		_, byline := contributorChips(rel.Contributors[book.ID])
		if byline != "" {
			query = strings.TrimSpace(query + " " + byline)
		}
	}
	return query
}

func applySpotifyError(v *BookSpotifyView, err error) {
	switch {
	case errors.Is(err, store.ErrConflict):
		v.ErrMsg = "Positions changed. Refresh and try again."
	case errors.Is(err, spotify.ErrAnchor):
		v.ErrMsg = "Choose a time between the surrounding corrections."
	case errors.Is(err, spotify.ErrAction):
		v.ErrMsg = "Check the chapter and timestamp."
	case errors.Is(err, spotify.ErrUnauthorized):
		v.NeedReconnect = true
		v.ErrMsg = "Your Spotify connection expired or was revoked. Reconnect Spotify to continue."
	case errors.Is(err, spotify.ErrInvalidAudiobookURL):
		v.ErrMsg = "Paste a Spotify audiobook link (open.spotify.com/audiobook/…) or search by title or author."
	case errors.Is(err, spotify.ErrNotFound):
		v.ErrMsg = "That Spotify audiobook was not found on your account."
	case errors.Is(err, spotify.ErrRateLimited):
		var rle spotify.RateLimitError
		if errors.As(err, &rle) && rle.RetryAfter > 0 {
			v.ErrMsg = fmt.Sprintf("Spotify asked us to slow down. Try again in %s.", rle.RetryAfter.Round(time.Second))
		} else {
			v.ErrMsg = "Spotify asked us to slow down. Wait a moment and try again."
		}
	case errors.Is(err, spotify.ErrIncompletePagination):
		v.ErrMsg = "Spotify returned an incomplete chapter list, so your position was left unchanged. Try again."
	case errors.Is(err, audiomap.ErrNoAlignment):
		v.ErrMsg = "Could not align Spotify's chapters with this ebook's table of contents, so your position was left unchanged."
	default:
		v.ErrMsg = "Could not reach Spotify right now. Try again in a moment."
	}
}

func spotifyChecked(value string) string {
	return strings.Replace(value[:16], "T", " ", 1)
}

func fmtSpotifyMs(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	totalSec := ms / 1000
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func isBackwardJump(current *float64, target float64) bool {
	return current != nil && *current-target > 0.005
}

func hasAnyMappedCandidate(p *spotify.SyncPreview) bool {
	if p == nil {
		return false
	}
	for _, c := range p.Candidates {
		if c.Mapped != nil && c.MapError == nil {
			return true
		}
	}
	return false
}

func firstMappedIndex(p *spotify.SyncPreview) int {
	if p == nil {
		return -1
	}
	if p.SelectedIndex >= 0 && p.SelectedIndex < len(p.Candidates) &&
		p.Candidates[p.SelectedIndex].Mapped != nil && p.Candidates[p.SelectedIndex].MapError == nil {
		return p.SelectedIndex
	}
	for i, c := range p.Candidates {
		if c.Mapped != nil && c.MapError == nil {
			return i
		}
	}
	return -1
}

func pctDelta(p float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(p*100)))
}

func spotifyAlignReason(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	msg = strings.TrimPrefix(msg, audiomap.ErrNoAlignment.Error()+": ")
	msg = strings.TrimPrefix(msg, audiomap.ErrNoAlignment.Error())
	return strings.TrimSpace(msg)
}

func (s *Server) handleSpotifyAction(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	ctx := r.Context()
	book, err := s.St.CatalogBookByID(ctx, u.ID, r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v := s.bookSpotifyView(ctx, u, book, s.currentBookProgression(ctx, u, book.ID))
	if v == nil || v.Link == nil || !v.Connected {
		http.NotFound(w, r)
		return
	}
	cmd := spotify.Command{Action: r.FormValue("action"), Checked: r.FormValue("checked"), Chapter: r.FormValue("chapter")}
	if cmd.Action == "align" || cmd.Action == "import" {
		p, e := strconv.ParseFloat(r.FormValue("reading"), 64)
		if e != nil {
			http.Error(w, "invalid position", http.StatusBadRequest)
			return
		}
		cmd.Reading = &p
		if cmd.Chapter == "" && r.FormValue("time") != "" {
			err = spotify.ErrAction
		}
		if cmd.Chapter != "" {
			parts := strings.Split(r.FormValue("time"), ":")
			if len(parts) < 2 || len(parts) > 3 {
				err = spotify.ErrAction
			}
			for i, part := range parts {
				n, e := strconv.Atoi(part)
				if e != nil || n < 0 || n > 9999 || i > 0 && n >= 60 {
					err = spotify.ErrAction
					break
				}
				cmd.Offset = cmd.Offset*60 + int64(n)*1000
			}
		}
	}
	if cmd.Action == "delete" {
		cmd.Index, err = strconv.Atoi(r.FormValue("index"))
		if err != nil {
			err = spotify.ErrAction
		}
	}
	if err == nil {
		v.Status, err = sp.Run(ctx, u.ID, book.ID, cmd)
	}
	if err != nil {
		applySpotifyError(v, err)
	} else {
		v.Align = cmd.Action == "check"
		switch {
		case v.Status.Updated:
			if isHTMX(r) {
				w.Header().Set("HX-Refresh", "true")
				return
			}
			s.redirectWithFlash(w, r, "books/"+url.PathEscape(book.ID), "Reading position updated.", "")
			return
		case v.Status.Played:
			v.Notice = "Playback started in Spotify."
		case strings.HasPrefix(cmd.Action, "resume"):
			v.Fallback = v.Status.Target
		case cmd.Action == "align":
			v.Notice = "Positions aligned."
		case cmd.Action == "sync":
			v.Notice = "Checked Spotify. Reading position unchanged."
		}
	}
	s.renderBookSpotifyCard(w, r, a, u, *v)
}

func (s *Server) handleSpotifySync(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	sp := s.SpotifyService()
	if sp == nil {
		http.NotFound(w, r)
		return
	}
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := sp.Poll(r.Context(), u.ID); err != nil {
		v := BookSpotifyView{}
		applySpotifyError(&v, err)
		s.redirectWithFlash(w, r, "settings", "", v.ErrMsg)
		return
	}
	s.redirectWithFlash(w, r, "settings", "Checked active Spotify audiobooks.", "")
}
