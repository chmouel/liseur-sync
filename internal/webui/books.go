package webui

// Books handlers: the browser surface of the catalog. All of the byte
// handling is delegated — this file decides what a page shows, not how
// a file is opened or served.
//
// Almost nothing here writes. A folder's contents belong to whoever
// curates it on disk (ADR-0017), so there is no trash and no metadata
// form: the catalog says what the folder says, and the way to change it
// is to change the folder. The one exception is an administrator
// retiring a catalog row whose file a pass already reported missing
// (ADR-0024) — a row leaves, never a file.

import (
	"context"
	"errors"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/insights"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

// Downloader serves a book's bytes for a caller identified some other
// way than by a token — here, by a session cookie. Reusing it keeps the
// media-type allowlist and filename sanitizing in one place.
//
// The user id is part of the call because shared catalog rows are
// visible only through that reader's folder grants (ADR-0027).
type Downloader interface {
	ServeBookDownload(w http.ResponseWriter, r *http.Request, viewerID, bookID string)
}

// AudioStreamer streams the linked .m4b audiobook for a book on behalf of
// a cookie-authenticated UI caller.
type AudioStreamer interface {
	ServeBookAudio(w http.ResponseWriter, r *http.Request, viewerID, bookID, expectedAudiobookID, expectedSHA string)
}

// booksPageSize keeps the page short enough to read. The UI paginates
// with the same opaque cursor the API hands out.
const booksPageSize = 25

// isHTMXRequest reports whether this is htmx asking for a fragment.
// Nothing about access depends on it — the header is a hint about what
// to render, never about what may be read — so an attacker setting it
// gains a page of markup they were already entitled to.
func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// listBooksPage returns one page of a folder's books and the cursor for
// the next, or "" when this is the last one. dir picks the direction:
// sortDirAsc pages oldest first, anything else (the default) newest
// first. The filter can restrict the catalog to audiobooks or transcripts.
func (s *Server) listBooksPage(
	r *http.Request, userID, folderID, dir, filter string, includeShelf bool,
) ([]store.CatalogBook, string, error) {
	after, err := decodeBooksCursor(r.URL.Query().Get("cursor"))
	if err != nil {
		// A mangled cursor restarts at the beginning. There is nothing
		// for a reader to do about it, and an error page would be worse
		// than the first page.
		after = nil
	}
	list := s.St.ListRecentCatalogBooks
	if dir == sortDirAsc {
		list = s.St.ListCatalogBooks
	}
	switch filter {
	case filterTranscribed:
		list = func(
			ctx context.Context, viewerID, folderID string, cursor *store.CatalogBookCursor, limit int,
		) ([]store.CatalogBook, error) {
			return s.St.ListTranscribedCatalogBooks(ctx, viewerID, folderID, cursor, limit, dir == sortDirAsc, includeShelf)
		}
	case filterAudio:
		list = func(
			ctx context.Context, viewerID, folderID string, cursor *store.CatalogBookCursor, limit int,
		) ([]store.CatalogBook, error) {
			return s.St.ListAudiobookCatalogBooks(ctx, viewerID, folderID, cursor, limit, dir == sortDirAsc)
		}
	}
	books, err := list(r.Context(), userID, folderID, after, booksPageSize)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, "", nil
		}
		return nil, "", err
	}
	if len(books) < booksPageSize {
		return books, "", nil
	}
	last := books[len(books)-1]
	return books, encodeBooksCursor(store.CatalogBookCursor{
		CreatedAt: last.CreatedAt, ID: last.ID,
	}), nil
}

// booksByID reads a bounded set of catalog books by id. A book is one
// row and one file now, so everything a shelf asks about it — its media
// type, whether the last pass could still find it — is on the row, and
// there is nothing left to batch. The callers are the reading shelves,
// which are bounded by construction; a catalog page already holds the
// rows it needs.
func (s *Server) booksByID(ctx context.Context, userID string, ids []string) map[string]store.CatalogBook {
	out := make(map[string]store.CatalogBook, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, done := out[id]; done {
			continue
		}
		book, err := s.St.CatalogBookByID(ctx, userID, id)
		if err != nil {
			continue
		}
		out[id] = book
	}
	return out
}

func (s *Server) handleBook(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	v, ok := s.bookView(r, u, r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	v.Notice = r.URL.Query().Get("notice")
	v.Problem = r.URL.Query().Get("problem")
	bookPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).
		Render(r.Context(), w)
}

// bookView assembles the book page from one catalog row and its
// relations. The row must be visible through this reader's folder grant.
func (s *Server) bookView(r *http.Request, u *store.User, bookID string) (BookView, bool) {
	v, book, ok := s.bookCatalogView(r.Context(), u, bookID)
	if !ok {
		return BookView{}, false
	}
	if v.Present && book.MediaType == "application/epub+zip" {
		v.Edition = s.languages(r, u, book)
		if p := s.productions; p != nil {
			v.ProductionOpen = r.URL.Query().Get("tab") == "production"
			n := p.engine.Settings()
			v.RemoteSpeech = n.Enabled && len(n.Workers) > 0
			v.Speech = p.engine.CanSpeak() || v.RemoteSpeech
			v.Translate = p.engine.CanGenerate()
			v.Align = p.engine.CanAlign()
			v.Productions = p.list(u.ID, book.ID)
		}
	}
	if link, err := s.St.UserBookWork(r.Context(), readerID(u), book.ID); err == nil {
		readings, err := s.St.WorkReadings(r.Context(), readerID(u), []string{link.WorkID})
		if err != nil {
			readings = nil
		}
		s.populateBookReading(r.Context(), u, &v, link.WorkID, readings[link.WorkID])
	}
	// Retiring a missing row is the one write this page offers, and
	// only where it would stick: a Calibre folder's metadata.db is
	// authoritative, so a book it still lists comes back on the next
	// pass (ADR-0022, ADR-0024).
	// Deleting a book outright is the other write, and bounded by the
	// flag that bounds uploading: a folder nobody marked as accepting
	// one is still read-only to this server (ADR-0023, ADR-0025). Admin
	// rather than a scope, because a browser session carries no scopes
	// — the account carries the role.
	if folder, err := s.St.FolderByID(r.Context(), u.ID, book.FolderID); err == nil {
		if isAdmin(r) {
			if !v.Present {
				v.Retirable = folder.Kind != store.FolderCalibre
			}
			v.Deletable = v.Present && folder.AcceptsUploads && s.Deletes != nil
		}
		v.CanAddAudio = s.canAddAudiobook(r.Context(), book, folder)
	}
	v.Audio = s.bookAudio(r.Context(), u.ID, book, isAdmin(r))
	v.Audiobookshelf = s.bookAudiobookshelfView(r.Context(), u, book)
	v.Spotify = s.bookSpotifyView(r.Context(), u, book, v.Progression)
	tab := r.URL.Query().Get("tab")
	if tab == "" {
		switch a := v.Audiobookshelf; {
		case a != nil && a.Generation.Running:
			tab = "audiobookshelf"
		case v.Audio != nil && v.Audio.CanMap && v.Audio.Generation.Running:
			tab = "local"
		case a != nil && a.ErrMsg != "":
			tab = "audiobookshelf"
		}
	}
	v.ActiveAudioTab = selectAudiobookTab(tab, v)
	v.AudioOpen = tab != "" && v.ActiveAudioTab == tab
	return v, true
}

func (s *Server) populateBookReading(ctx context.Context, u *store.User, v *BookView, workID string, rd store.WorkReading) {
	v.WorkID = workID
	v.Choice = string(rd.Choice)
	if rd.HasPosition {
		v.Progression = &rd.Progression
	}
	v.Status = rd.Resolve()
	v.Activity = s.bookActivity(ctx, u, workID, rd)
}

// Inline series edits redraw the catalog parts without touching the
// reader's sessions, editions or audiobook providers.
func (s *Server) bookCatalogView(ctx context.Context, u *store.User, bookID string) (BookView, store.CatalogBook, bool) {
	book, err := s.St.CatalogBookByID(ctx, u.ID, bookID)
	if err != nil {
		return BookView{}, book, false
	}
	// What the reader corrected is what they see; the catalog row keeps
	// what the last scan observed.
	edits := s.personalEdits(ctx, u.ID, []string{book.ID})[book.ID]
	rel, err := s.St.CatalogBookRelationsForBooks(ctx, u.ID, []string{book.ID})
	values, _ := store.ApplyMetadataOverrides(&book, &rel, edits)
	v := s.bookHeroView(u, book, rel)
	v.Collections = store.OverrideList(values["collections"])
	if err == nil {
		if len(v.Series.Current) > 0 {
			id := v.Series.Current[0].SeriesID
			v.addShelf("In this series", uiEntity("series", id), s.relatedBooks(ctx, u.ID, book.ID, store.EntitySeries, id, ""))
		}
		for _, c := range rel.Contributors[book.ID] {
			if c.ContributorID != "" && isBookAuthor(c) {
				v.addShelf("More by the author", uiEntity("contributors", c.ContributorID),
					s.relatedBooks(ctx, u.ID, book.ID, store.EntityContributor, c.ContributorID, c.Name))
				break
			}
		}
	}
	return v, book, true
}

func (s *Server) bookHeroView(u *store.User, book store.CatalogBook, rel store.CatalogBookRelations) BookView {
	v := BookView{
		CanRead: bookReadable(book),
		ID:      book.ID, Title: book.Title, Subtitle: book.Subtitle,
		Description: strings.TrimSpace(book.Description), Publisher: book.Publisher,
		Published: publicationDate(book.PublishedDate), FolderID: book.FolderID,
		Added:    book.CreatedAt.In(userLoc(u)).Format("2 Jan 2006"),
		Filename: book.OriginalFilename,
		// A book whose file the last pass could not find stays in the
		// catalog and stops being downloadable: the row is a record of
		// what the folder held, and offering a button that answers 410
		// would be worse than saying so.
		Present:   book.Status == store.BookActive,
		MediaType: book.MediaType,
		SHA256:    book.ContentSHA256,
		Offline:   s.Cfg.ReaderOrigin == "",
	}
	v.Series.BookID = book.ID
	v.Contributors, v.Authors = contributorChips(rel.Contributors[book.ID])
	v.Byline = chipNames(v.Authors)
	var languages []string
	for _, lang := range rel.Languages[book.ID] {
		languages = append(languages, formatAudioLanguage(lang))
	}
	v.Language = strings.Join(languages, ", ")
	v.Series.Current = assignRows(rel.Series[book.ID])
	v.Series.Source = string(rel.SeriesSource[book.ID])
	return v
}

func (v *BookView) addShelf(label, url string, books []BookRow) {
	if len(books) > 0 {
		v.Related = append(v.Related, bookShelf{Label: label, URL: url, Books: books})
	}
}

func (s *Server) relatedBooks(ctx context.Context, userID, bookID string, kind store.EntityKind, entityID, author string) []BookRow {
	const limit = 12
	var out []BookRow
	var cursor *store.CatalogBookCursor
	for {
		// The catalog orders active books by resolved series position.
		// Allow one extra row for the book already open.
		books, next, err := s.St.ListBooksByEntity(ctx, userID, entityID, kind, cursor, limit+1)
		if err != nil {
			return out
		}
		// Contributor results can repeat a book for multiple roles.
		books = slices.CompactFunc(books, func(a, b store.CatalogBook) bool { return a.ID == b.ID })
		var ids []string
		for _, b := range books {
			if b.ID != bookID {
				ids = append(ids, b.ID)
			}
		}
		authors, err := s.St.CatalogAuthorsForBooks(ctx, userID, ids)
		if err != nil && kind == store.EntityContributor {
			return out
		}
		edits := s.personalEdits(ctx, userID, ids)
		for _, b := range books {
			// A contributor can write one book and translate another.
			if b.ID == bookID || (kind == store.EntityContributor && !slices.Contains(authors[b.ID], author)) {
				continue
			}
			out = append(out, BookRow{
				ID: b.ID, Title: store.OverrideTitle(edits[b.ID], b.Title),
				Author: credit(store.OverrideAuthors(edits[b.ID], authors[b.ID])),
			})
			if len(out) == limit {
				return out
			}
		}
		if next == nil {
			return out
		}
		cursor = next
	}
}

func isBookAuthor(c store.BookContributor) bool {
	return c.Role == "" || strings.EqualFold(c.Role, store.ContributorRoleAuthor) || strings.EqualFold(c.Role, "aut")
}

func publicationDate(raw string) string {
	for _, layout := range []string{time.RFC3339, time.DateOnly} {
		if date, err := time.Parse(layout, raw); err == nil {
			return date.Format("2 Jan 2006")
		}
	}
	return raw
}

// Use the same sitting and pace rules as Insights, reading only this work.
func (s *Server) bookActivity(ctx context.Context, u *store.User, workID string, rd store.WorkReading) *WorkDetail {
	sessions, err := s.St.CurrentSessionsForWork(ctx, u.ID, workID, math.MaxInt32)
	if err != nil {
		return nil
	}
	rollups, err := s.St.RollupsForWork(ctx, u.ID, workID)
	if err != nil || len(sessions)+len(rollups) == 0 {
		return nil
	}
	editions, err := s.St.EditionsBySHA(ctx, u.ID, store.EditionSHAsNeedingPages(sessions))
	if err != nil {
		return nil
	}
	snap := store.StatsSnapshot{Timezone: u.Timezone, Sessions: sessions, Rollups: rollups, Editions: editions}
	if rd.HasPosition {
		snap.Positions = map[string]store.Op{workID: {Progression: rd.Progression}}
	}
	stats, err := insights.Build(snap, insights.Window{}, time.Now())
	if err != nil {
		return nil
	}
	stat := stats.ByWork[workID]
	if stat.LastReadAt == nil || stat.TotalActiveMinutes <= 0 {
		return nil
	}
	d := &WorkDetail{
		Duration: readingMinutes(stat.TotalActiveMinutes),
		Sessions: stat.Sessions,
		LastRead: stat.LastReadAt.In(userLoc(u)).Format("2 Jan 2006"),
	}
	if seconds := stat.ETASeconds; seconds != nil && rd.Resolve() == reading.StatusReading {
		d.ETAHuman = readingDuration(asDuration(*seconds, time.Second))
	}
	return d
}

func chipNames(chips []ChipLink) string {
	names := make([]string, len(chips))
	for i, chip := range chips {
		names[i] = chip.Name
	}
	return strings.Join(names, ", ")
}

// contributorChips returns the links and the byline. The byline names
// authors only when the file said who they are, and falls back to every
// contributor when it did not: a book credited solely to a translator
// should still say so rather than say nothing.
func contributorChips(rows []store.BookContributor) ([]ChipLink, []ChipLink) {
	chips := make([]ChipLink, 0, len(rows))
	var authors []ChipLink
	seenContributors := make(map[string]struct{}, len(rows))
	seenAuthors := make(map[string]struct{}, len(rows))
	for _, c := range rows {
		key := c.ContributorID
		if key == "" {
			key = c.Name
		}
		chip := ChipLink{Name: c.Name}
		// A name the reader typed over the catalog's has no contributor
		// page to go to: nothing in the catalog is filed under it.
		if c.ContributorID != "" {
			chip.URL = uiEntity("contributors", c.ContributorID)
		}
		if _, seen := seenContributors[key]; !seen {
			chips = append(chips, chip)
			seenContributors[key] = struct{}{}
		}
		if !isBookAuthor(c) {
			continue
		}
		if _, seen := seenAuthors[key]; seen {
			continue
		}
		seenAuthors[key] = struct{}{}
		authors = append(authors, chip)
	}
	if len(authors) == 0 {
		authors = chips
	}
	return chips, authors
}

// handleBookDownload hands off to the API's download, which owns the
// rules about what a stored file may claim to be.
func (s *Server) handleBookDownload(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if s.Downloads == nil {
		http.Error(w, "content storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	s.Downloads.ServeBookDownload(w, r, u.ID, r.PathValue("id"))
}

func (s *Server) handleBookAudio(w http.ResponseWriter, r *http.Request, _ store.AuthSession, u *store.User) {
	streamer, ok := s.Downloads.(AudioStreamer)
	if !ok || s.Downloads == nil {
		http.Error(w, "content storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	streamer.ServeBookAudio(w, r, u.ID, r.PathValue("id"), "", "")
}

func encodeBooksCursor(c store.CatalogBookCursor) string {
	return c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID
}

func decodeBooksCursor(raw string) (*store.CatalogBookCursor, error) {
	if raw == "" {
		return nil, nil
	}
	at, id, ok := strings.Cut(raw, "|")
	if !ok || id == "" {
		return nil, errors.New("malformed cursor")
	}
	parsed, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, errors.New("malformed cursor")
	}
	return &store.CatalogBookCursor{CreatedAt: parsed, ID: id}, nil
}

// bookReadable reports whether a catalog row is something the browser
// reader can open: an EPUB the last pass could still find.
func bookReadable(b store.CatalogBook) bool {
	return b.Status == store.BookActive && isEPUB(b.MediaType)
}

// isEPUB reports whether a stored file is something the browser reader
// can open. Everything else in a folder stays downloadable; only EPUB
// is offered for reading, because that is the only format the reader
// knows how to unpack.
func isEPUB(mediaType string) bool {
	return strings.HasPrefix(mediaType, "application/epub")
}

func (b BookView) hasAudiobookSection() bool {
	return b.Audiobookshelf != nil || b.Audio != nil || b.CanAddAudio || b.Spotify != nil
}

func (b BookView) canAlignLocal() bool {
	return b.Align && b.Audio != nil && b.Audio.CanMap
}

func (b BookView) canAlignShelf() bool {
	return b.Align && b.Audiobookshelf.Linked()
}

// selectAudiobookTab picks the active tab in the Audiobook section:
// explicit query override first, then the first linked provider, then
// the first available provider.
func selectAudiobookTab(requested string, b BookView) string {
	hasLocal := b.Audio != nil || b.CanAddAudio
	switch requested {
	case "audiobookshelf":
		if b.Audiobookshelf != nil {
			return "audiobookshelf"
		}
	case "local":
		if hasLocal {
			return "local"
		}
	case "spotify":
		if b.Spotify != nil {
			return "spotify"
		}
	}
	if b.Audiobookshelf != nil && b.Audiobookshelf.Linked() {
		return "audiobookshelf"
	}
	if b.Audio != nil {
		return "local"
	}
	if b.Spotify != nil && b.Spotify.Link != nil {
		return "spotify"
	}
	if b.Audiobookshelf != nil {
		return "audiobookshelf"
	}
	if hasLocal {
		return "local"
	}
	if b.Spotify != nil {
		return "spotify"
	}
	return ""
}
