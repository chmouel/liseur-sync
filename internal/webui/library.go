package webui

// The library page: one wall of covers for everything, whether this
// server holds the file, has only watched somebody read it, or both.
//
// Before this there were two pages. /ui/books was the catalog — what
// this server holds — and /ui/works was reading — what has been read.
// The same book appeared on both and neither knew about the other, so a
// reader had to know which of the two words meant "my books". The
// Liseur app has never had that problem: it has one screen, with a
// continue-reading shortcut at the top and filter chips over a single
// grid. This is that screen.
//
// The merge is a union rather than a join, because both halves have
// rows the other cannot produce:
//
//   - a book with no work has never been opened, which is the normal
//     state of a freshly filled library;
//   - a work with no book is progress synced from a device holding a
//     file this server never saw, so it has no cover and nothing to
//     open — and dropping it would lose the only record that somebody
//     read that book.

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

// The filters, which are the app's chips plus one. "Here" is the app's
// "Downloaded" seen from the other end of the sync: on a server, the
// question is not whether the file came down but whether it is up.
const (
	filterAll          = "all"
	filterWantToRead   = "want_to_read"
	filterPaused       = "paused"
	filterDidNotFinish = "did_not_finish"
	filterReading      = "reading"
	filterUnread       = "unread"
	filterFinished     = "finished"
	filterHere         = "here"
	// filterAudio is books with an audiobook that plays against them
	// (ADR-0057): a catalog question, answered from the catalog half.
	filterAudio       = "audio"
	filterTranscribed = "transcribed"
)

// The sorts. Alphabetical is missing on purpose: the catalog is paged
// with a (created_at, id) cursor, and sorting by title needs a second
// ordering in the store rather than a re-sort of whatever page happened
// to arrive. It is a follow-up, not a footnote.
const (
	sortRecent   = "recent"
	sortLastRead = "read"
)

// The sort direction. desc is the default for both fields: newest
// added, or most recently read, first.
const (
	sortDirDesc = "desc"
	sortDirAsc  = "asc"
)

// LibraryRow is one entry on the wall: a book, a work, or — most often —
// both, since a book that has been opened is one row and not two.
//
// Which identifiers are set is the whole meaning of the row. BookID
// present means this server holds it (cover, download, reader);
// WorkID present means somebody has read it (progress, statistics).
type LibraryRow struct {
	BookID string
	WorkID string
	Title  string
	Author string
	// Added is when the catalog got it, LastActive when it was last
	// read. Both are already formatted in the user's timezone.
	Added       string
	LastActive  string
	Progression *float64
	// Status is the resolved reading state (ADR-0066): the reader's
	// explicit choice if they made one, else what the position and the
	// recording's coverage say. It is what the chips filter on.
	Status reading.Status
	// Pending marks a work whose device has sent progress this server
	// has not yet reconciled.
	Pending bool
	// CanRead is an EPUB the browser can open; CanGet is any available
	// file. A PDF is downloadable and not readable here.
	CanRead bool
	CanGet  bool
	// Bookless is a work no catalog book maps at all, as against one
	// whose book is merely missing. Only a bookless work is the
	// reader's to delete: a missing book is evidence about a disk, and
	// the disk comes back (ADR-0024).
	Bookless bool
	// HasAudio is a book whose paired audiobook lines up with its text,
	// so its details page can play it.
	HasAudio bool
	// lastActiveAt is the unformatted time, kept for sorting only.
	lastActiveAt int64
	// addedAt is the catalog's unformatted creation time, for the CSV
	// export: the formatted Added above is "Jan 2, 2006", which is the
	// right thing to read on a card and the wrong thing in a table.
	addedAt time.Time
}

// Started reports a row somebody has begun and not finished — the rows
// the continue-reading hero and the Reading chip are made of.
func (r LibraryRow) Started() bool { return r.resolved() == reading.StatusReading }

// Finished reports a row read to the end, by choice or by position.
func (r LibraryRow) Finished() bool { return r.resolved() == reading.StatusFinished }

// resolved is the row's status, with a book nobody has read at all —
// there is no work behind it, so nothing resolved one — counted as not
// started.
func (r LibraryRow) resolved() reading.Status {
	if r.Status == "" {
		return reading.StatusReadyToRead
	}
	return r.Status
}

// href is where the cover goes. Carrying on reading is what somebody
// clicking their own shelf almost always means, so that wins when it is
// possible; otherwise the row goes wherever it has something to say.
func (r LibraryRow) href(prefix string) string {
	switch {
	case r.CanRead && r.BookID != "":
		return prefix + "books/" + r.BookID + "/read"
	case r.BookID != "":
		return prefix + "books/" + r.BookID
	default:
		return prefix + "works/" + r.WorkID
	}
}

// detailURL is the page that holds everything this row can do: the
// book when this server has one, the work's statistics when all it has
// is a record of somebody reading it. The card's open button goes here
// rather than growing a menu of its own.
func (r LibraryRow) detailURL(prefix string) string {
	if r.BookID != "" {
		return prefix + "books/" + r.BookID
	}
	return prefix + "works/" + r.WorkID
}

// hint says what the cover will do, since it does several different
// things depending on what exists behind the row.
func (r LibraryRow) hint() string {
	switch {
	case r.CanRead && r.BookID != "" && r.Started():
		return "Continue reading " + orPlaceholder(r.Title)
	case r.CanRead && r.BookID != "":
		return "Read " + orPlaceholder(r.Title)
	default:
		return orPlaceholder(r.Title)
	}
}

// FilterChip is one of the chips over the grid.
type FilterChip struct {
	Key    string
	Label  string
	URL    string
	Active bool
}

type LibraryView struct {
	Folders  []FolderOption
	Selected string
	Rows     []LibraryRow
	// Entries is the Android-style mixed grid: a standalone book or a
	// whole series pile. Rows remains the ungrouped source and the list
	// view, which deliberately stays one row per book.
	Entries     []LibraryEntry
	GroupSeries bool
	// Hero is the one book to carry on with, or nil when there is
	// nothing started. It is a shortcut rather than a section: it
	// repeats a row that is also in the grid.
	Hero    *LibraryRow
	Chips   []FilterChip
	Filter  string
	Sort    string
	Dir     string
	DirURL  string
	NextURL string
	Notice  string
	Problem string
	View    string
	Back    string
	// CanUpload is the selected folder taking uploads, which is the
	// only thing that puts the send-a-book form on the page. It is the
	// administrator's decision (ADR-0023), read back rather than
	// guessed at, so a reader is never offered a form that would be
	// refused.
	CanUpload bool
	// ServerHasFolders is whether this server watches anything at all,
	// and is the one bit of the catalog a reader with no grant learns
	// (ADR-0029). Without it the page had to guess, and guessed wrong:
	// it told somebody whose account had simply not been assigned a
	// folder that the server watched none, which is issue #13. It never
	// carries a name, a path, an id or a count.
	ServerHasFolders bool
	includeShelf     bool
	exporting        bool
}

// HasGrant is whether any folder is this reader's to browse. It is
// separate from ServerHasFolders because the two say different things,
// and saying the wrong one was the bug.
func (v LibraryView) HasGrant() bool { return len(v.Folders) > 0 }

// CatalogUnavailable is whether the catalog half of the union is empty
// for structural reasons rather than because nothing matched. The
// reading half is unaffected: a reader's own works are theirs whether or
// not a folder is granted (ADR-0027, ADR-0029).
func (v LibraryView) CatalogUnavailable() bool { return !v.HasGrant() }

func (s *Server) handleLibrary(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	folders, err := s.St.ListFolders(r.Context(), u.ID, "", folderPickerLimit)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	hasFolders, err := s.St.HasAnyFolder(r.Context())
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	p := readPrefs(r)
	v := LibraryView{
		Notice:           r.URL.Query().Get("notice"),
		Problem:          r.URL.Query().Get("problem"),
		View:             p.View,
		GroupSeries:      p.GroupSeries,
		ServerHasFolders: hasFolders,
		includeShelf:     s.audiobookAccess(u),
		Filter:           normalizeFilter(r.URL.Query().Get("filter")),
		Sort:             normalizeSort(r.URL.Query().Get("sort")),
		Dir:              normalizeDir(r.URL.Query().Get("dir")),
	}
	selected := r.URL.Query().Get("folder")
	if selected != "" {
		folder, err := s.St.FolderByID(r.Context(), u.ID, selected)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		found := false
		for _, listed := range folders {
			if listed.ID == folder.ID {
				found = true
				break
			}
		}
		if !found {
			// A directly selected granted folder may sit beyond the
			// bounded picker page. Keep direct access correct and include
			// that selection in the control.
			folders = append(folders, folder)
		}
	}
	if selected == "" && len(folders) > 0 && v.Filter != filterTranscribed {
		selected = folders[0].ID
	}
	for _, f := range folders {
		v.Folders = append(v.Folders, FolderOption{
			ID: f.ID, Name: f.Name, Selected: f.ID == selected,
		})
		if f.ID == selected {
			v.Selected = selected
			v.CanUpload = f.AcceptsUploads && s.Uploads != nil
		}
	}
	v.Back = libraryURL(v.Selected, v.Filter, v.Sort, v.Dir, "")
	v.Chips = libraryChips(v.Selected, v.Filter, v.Sort, v.Dir)
	v.DirURL = libraryURL(v.Selected, v.Filter, v.Sort, otherDir(v.Dir), "")

	src, err := s.librarySource(r, u, v)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}

	rows, entries, next, err := s.libraryRows(
		r, u.ID, v, src.works, src.links, src.readings, src.byBook, src.loc)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	v.Rows = rows
	v.Entries = entries
	if next != "" {
		v.NextURL = libraryURL(v.Selected, v.Filter, v.Sort, v.Dir, next)
	}
	v.Hero = s.libraryHero(r, u.ID, src.works, src.links, src.readings, src.loc)

	// An htmx continuation asks for more of one list, not for the page
	// around it: answering with the whole document would append a second
	// copy of the shell to the grid.
	if isHTMXRequest(r) {
		libraryFragment(relPrefix(r.URL.Path), csrfFor(a), v).Render(r.Context(), w)
		return
	}
	libraryPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).
		Render(r.Context(), w)
}

// folderPickerLimit bounds the picker at the top of the page. A server
// watching more folders than this has a navigation problem no <select>
// solves, and the list is read on every render.
const folderPickerLimit = 200

// librarySource is the reading half of the union, read once and handed
// to [Server.libraryRows]: the page draws one slice of it and the CSV
// export draws all of it, and neither should be paying for it twice.
type librarySource struct {
	works    []store.WorkSummary
	links    map[string]store.WorkBookLink
	readings map[string]store.WorkReading
	byBook   map[string]store.WorkSummary
	loc      *time.Location
}

func (s *Server) librarySource(r *http.Request, u *store.User, v LibraryView) (librarySource, error) {
	loc := userLoc(u)
	works, err := s.St.ListWorks(r.Context(), u.ID)
	if err != nil {
		return librarySource{}, err
	}
	links, err := s.St.WorkBookLinks(r.Context(), u.ID)
	if err != nil {
		return librarySource{}, err
	}
	readings, err := s.St.WorkReadings(r.Context(), u.ID, nil)
	if err != nil {
		return librarySource{}, err
	}
	byBook := make(map[string]store.WorkSummary, len(works))
	edits, err := s.St.WorkDisplayOverrides(r.Context(), u.ID)
	if err != nil && v.exporting {
		return librarySource{}, err
	}
	for i := range works {
		ws := &works[i]
		raw := edits[ws.Work.ID]
		link := links[ws.Work.ID]
		if _, edited := raw[store.MetadataTitle]; edited {
			base := ws.Work.Title
			if link.BookID != "" {
				base = link.Title
			}
			ws.Work.Title = store.OverrideTitle(raw, base)
		}
		if author, ok := store.OverrideText(raw, store.MetadataAuthor); ok {
			ws.Work.Author = author
		}
		if link.BookID != "" {
			byBook[link.BookID] = *ws
		}
	}
	return librarySource{
		works: works, links: links, readings: readings, byBook: byBook, loc: loc,
	}, nil
}

// libraryRows builds the union, and returns the cursor for the next page
// when there is one.
//
// There are two ways through this, because the two halves of the union
// are counted differently. The catalog is paged with a cursor and can be
// enormous; the reading history is complete in memory already and is
// bounded by what one person has actually read. So a filter about
// reading state is answered from the reading half — every match at
// once, no paging — and a filter about the catalog is answered from the
// catalog half, paged. Answering "Reading" from a paged catalog would
// mean clicking "next page" past ninety unread books to find the second
// book you are in the middle of.
func (s *Server) libraryRows(
	r *http.Request, userID string, v LibraryView,
	works []store.WorkSummary, links map[string]store.WorkBookLink, readings map[string]store.WorkReading,
	byBook map[string]store.WorkSummary, loc *time.Location,
) ([]LibraryRow, []LibraryEntry, string, error) {
	if v.Filter == filterReading || v.Filter == filterFinished || v.Filter == filterWantToRead ||
		v.Filter == filterPaused || v.Filter == filterDidNotFinish || (v.Sort == sortLastRead && v.Filter != filterTranscribed) {
		rows := s.readingRows(r, userID, v, works, links, readings, loc)
		if !v.groupedGrid() {
			return rows, nil, "", nil
		}
		entries, err := s.groupedReadingEntries(
			r, userID, v, rows, readings, byBook, loc)
		return rows, entries, "", err
	}

	byLastRead := v.Filter == filterTranscribed && v.Sort == sortLastRead
	if byLastRead {
		r = withCursor(r, "")
	}
	books, next, err := s.listBooksPage(r, userID, v.Selected, v.Dir, v.Filter, v.includeShelf)
	if err != nil {
		return nil, nil, "", err
	}
	// The catalog cursor orders by date added. For last read, collect the
	// matching transcripts before sorting so unread books also appear.
	for byLastRead && next != "" {
		more, cursor, err := s.listBooksPage(withCursor(r, next), userID, v.Selected, v.Dir, v.Filter, v.includeShelf)
		if err != nil {
			return nil, nil, "", err
		}
		books = append(books, more...)
		next = cursor
	}
	bookIDs := make([]string, 0, len(books))
	for _, b := range books {
		bookIDs = append(bookIDs, b.ID)
	}
	authors, err := s.St.CatalogAuthorsForBooks(r.Context(), userID, bookIDs)
	if err != nil && v.exporting {
		return nil, nil, "", err
	}
	edits, err := s.lookupPersonalEdits(r.Context(), userID, bookIDs)
	if err != nil && v.exporting {
		return nil, nil, "", err
	}

	raw := make([]LibraryRow, 0, len(books))
	for _, b := range books {
		row := LibraryRow{
			BookID:  b.ID,
			Title:   store.OverrideTitle(edits[b.ID], b.Title),
			Author:  libraryCredit(edits[b.ID], authors[b.ID], byBook[b.ID].Work.Author),
			Added:   b.CreatedAt.In(loc).Format("Jan 2, 2006"),
			addedAt: b.CreatedAt,
			// The row already holds the book, so what it can do is read
			// off it rather than asked for: one file, one media type,
			// and a status that says whether a scan can still find it.
			CanGet:  b.Status == store.BookActive,
			CanRead: bookReadable(b),
		}
		if ws, ok := byBook[b.ID]; ok {
			row.WorkID = ws.Work.ID
			row.Progression = ws.Progression
			row.Pending = ws.Pending
			row.Status = resolveReading(readings, ws.Work.ID)
			if ws.LastActive != nil {
				row.LastActive = ws.LastActive.In(loc).Format("Jan 2")
				row.lastActiveAt = ws.LastActive.Unix()
			}
		}
		raw = append(raw, row)
	}
	s.markLibraryAudio(r.Context(), userID, raw)
	rows := make([]LibraryRow, 0, len(raw))
	for _, row := range raw {
		if keepRow(row, v.Filter) {
			rows = append(rows, row)
		}
	}
	if byLastRead {
		sortLibraryRowsByLastRead(rows, v.Dir)
	}
	var entries []LibraryEntry
	if v.groupedGrid() {
		entries, err = s.groupedCatalogEntries(
			r, userID, v, raw, readings, byBook, loc)
		if err != nil {
			return nil, nil, "", err
		}
	}

	// Works with no book belong to the whole shelf, not to a folder, so
	// they cannot be paged with one. They ride on the first page, ahead
	// of the catalog: they are all things somebody has read, which is
	// more interesting than the next twenty-five books nobody has
	// opened. Repeating them on every page would be the alternative,
	// and it would be a bug.
	if v.Filter == filterAll && r.URL.Query().Get("cursor") == "" {
		orphans := orphanRows(works, links, readings, loc)
		rows = append(orphans, rows...)
		if v.groupedGrid() {
			entries = append(rowEntries(orphans), entries...)
		}
	}
	return rows, entries, next, nil
}

func libraryCredit(edits map[string]string, names []string, workAuthor string) string {
	if len(names) == 0 && workAuthor != "" {
		names = []string{workAuthor}
	}
	return credit(store.OverrideAuthors(edits, names))
}

func (v LibraryView) groupedGrid() bool {
	return v.View == viewGrid && v.GroupSeries && v.Filter != filterTranscribed
}

// readingRows answers the reading-state filters from the reading half of
// the union: every work, whether or not this server holds its file,
// newest read first.
func (s *Server) readingRows(
	r *http.Request, userID string, v LibraryView,
	works []store.WorkSummary, links map[string]store.WorkBookLink, readings map[string]store.WorkReading,
	loc *time.Location,
) []LibraryRow {
	rows := make([]LibraryRow, 0, len(works))
	for _, ws := range works {
		row := workRowOf(ws, links, readings, loc)
		if v.Filter != filterAudio && !keepRow(row, v.Filter) {
			continue
		}
		rows = append(rows, row)
	}
	s.markLibraryAudio(r.Context(), userID, rows)
	if v.Filter == filterAudio {
		kept := rows[:0]
		for _, row := range rows {
			if keepRow(row, v.Filter) {
				kept = append(kept, row)
			}
		}
		rows = kept
	}
	sortLibraryRowsByLastRead(rows, v.Dir)
	return rows
}

func sortLibraryRowsByLastRead(rows []LibraryRow, dir string) {
	sort.SliceStable(rows, func(i, j int) bool {
		if dir == sortDirAsc {
			return rows[i].lastActiveAt < rows[j].lastActiveAt
		}
		return rows[i].lastActiveAt > rows[j].lastActiveAt
	})
}

// orphanRows is the works this server holds no file for. They render as
// text tiles, because there is no cover to show and inventing one would
// be pretending the file is here.
func orphanRows(
	works []store.WorkSummary, links map[string]store.WorkBookLink, readings map[string]store.WorkReading,
	loc *time.Location,
) []LibraryRow {
	rows := make([]LibraryRow, 0)
	for _, ws := range works {
		if links[ws.Work.ID].BookID != "" {
			continue
		}
		row := workRowOf(ws, links, readings, loc)
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].lastActiveAt > rows[j].lastActiveAt
	})
	return rows
}

func workRowOf(
	ws store.WorkSummary, links map[string]store.WorkBookLink,
	readings map[string]store.WorkReading, loc *time.Location,
) LibraryRow {
	link, mapped := links[ws.Work.ID]
	row := LibraryRow{
		BookID:      link.BookID,
		Bookless:    !mapped,
		CanGet:      link.BookID != "",
		CanRead:     isEPUB(link.MediaType),
		addedAt:     link.CreatedAt,
		WorkID:      ws.Work.ID,
		Title:       ws.Work.Title,
		Author:      ws.Work.Author,
		Progression: ws.Progression,
		Pending:     ws.Pending,
		Status:      resolveReading(readings, ws.Work.ID),
	}
	if ws.LastActive != nil {
		row.LastActive = ws.LastActive.In(loc).Format("Jan 2")
		row.lastActiveAt = ws.LastActive.Unix()
	}
	return row
}

// resolveReading is the one resolution rule (ADR-0066), applied to the
// store's answer for one work. A work with no reading at all resolves to
// not started.
func resolveReading(readings map[string]store.WorkReading, workID string) reading.Status {
	return readings[workID].Resolve()
}

// keepRow is what each chip means, in one place, so the grid and the
// counts can never disagree about it.
func keepRow(row LibraryRow, filter string) bool {
	switch filter {
	case filterWantToRead, filterPaused, filterDidNotFinish:
		return string(row.resolved()) == filter
	case filterReading:
		return row.Started()
	case filterFinished:
		return row.Finished()
	case filterUnread:
		return row.resolved().UnreadShelf()
	case filterHere:
		return row.CanGet || row.CanRead
	case filterAudio:
		return row.HasAudio
	default:
		return true
	}
}

// markLibraryAudio flags the rows whose book has an audiobook to play,
// in one store read for the whole page.
func (s *Server) markLibraryAudio(ctx context.Context, userID string, rows []LibraryRow) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.BookID != "" {
			ids = append(ids, row.BookID)
		}
	}
	if len(ids) == 0 {
		return
	}
	playable, err := s.St.PlayableAudiobookBookIDs(ctx, userID, ids, false)
	if err != nil {
		return
	}
	for i := range rows {
		rows[i].HasAudio = playable[rows[i].BookID]
	}
}

// libraryHero picks the book to carry on with: the most recently read
// unfinished work whose file is here to open. It ignores the filter,
// because it is a shortcut back to what you were doing rather than a
// view of the list below it.
func (s *Server) libraryHero(
	r *http.Request, userID string,
	works []store.WorkSummary, links map[string]store.WorkBookLink, readings map[string]store.WorkReading,
	loc *time.Location,
) *LibraryRow {
	best := LibraryRow{}
	found := false
	for _, ws := range works {
		if ws.LastActive == nil || links[ws.Work.ID].BookID == "" {
			continue
		}
		row := workRowOf(ws, links, readings, loc)
		if !row.Started() {
			continue
		}
		if !found || row.lastActiveAt > best.lastActiveAt {
			best, found = row, true
		}
	}
	if !found || !best.CanRead {
		return nil
	}
	rows := []LibraryRow{best}
	s.markLibraryAudio(r.Context(), userID, rows)
	return &rows[0]
}

// normalizeFilter is the chip a request is asking for.
//
// Asking for nothing is the landing view, and that is "on this server"
// rather than everything: "all" also carries the works this server holds
// no file for, and a wall of coverless text tiles is a poor first
// impression of a library. They are one chip away, which is where a
// thing that is not really on the shelf belongs.
//
// A name that is not a chip is still everything, though. That is the one
// case where the wrong answer should be the generous one: a mistyped or
// stale link should not quietly hide books.
func normalizeFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return filterHere
	case filterWantToRead, filterPaused, filterDidNotFinish:
		return strings.ToLower(strings.TrimSpace(raw))
	case filterReading:
		return filterReading
	case filterUnread:
		return filterUnread
	case filterFinished:
		return filterFinished
	case filterHere:
		return filterHere
	case filterAudio:
		return filterAudio
	case filterTranscribed:
		return filterTranscribed
	default:
		return filterAll
	}
}

func normalizeSort(raw string) string {
	if strings.ToLower(strings.TrimSpace(raw)) == sortLastRead {
		return sortLastRead
	}
	return sortRecent
}

func normalizeDir(raw string) string {
	if strings.ToLower(strings.TrimSpace(raw)) == sortDirAsc {
		return sortDirAsc
	}
	return sortDirDesc
}

func otherDir(current string) string {
	if current == sortDirAsc {
		return sortDirDesc
	}
	return sortDirAsc
}

func dirLabel(current string) string {
	if current == sortDirAsc {
		return "Oldest first"
	}
	return "Newest first"
}

func dirArrow(current string) string {
	if current == sortDirAsc {
		return "↑"
	}
	return "↓"
}

// libraryURL keeps the whole state of the page in its URL, so a filtered
// shelf is something you can send to somebody and an htmx continuation
// asks for more of what is on screen rather than more of the default.
func libraryURL(folder, filter, sortBy, dir, cursor string) string {
	return libraryHref("library", folder, filter, sortBy, dir, cursor)
}

func libraryHref(base, folder, filter, sortBy, dir, cursor string) string {
	q := url.Values{}
	if folder != "" {
		q.Set("folder", folder)
	}
	// Always spelled out: no filter means "here", so leaving "all" out
	// would turn the All tab into a second link to the landing view.
	if filter != "" {
		q.Set("filter", filter)
	}
	if sortBy != "" && sortBy != sortRecent {
		q.Set("sort", sortBy)
	}
	if dir != "" && dir != sortDirDesc {
		q.Set("dir", dir)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if len(q) == 0 {
		return base
	}
	return base + "?" + q.Encode()
}

func libraryChips(folder, filter, sortBy, dir string) []FilterChip {
	defs := []struct{ key, label string }{
		{filterAll, "All"},
		{filterReading, "Reading"},
		{filterWantToRead, "Want to read"},
		{filterPaused, "Paused"},
		{filterDidNotFinish, "Did not finish"},
		{filterUnread, "Unread"},
		{filterFinished, "Finished"},
		{filterHere, "On this server"},
		{filterAudio, "Audiobooks"},
		{filterTranscribed, "Transcribed"},
	}
	chips := make([]FilterChip, 0, len(defs))
	for _, d := range defs {
		target := folder
		if d.key == filterTranscribed && d.key != filter {
			target = ""
		}
		chips = append(chips, FilterChip{
			Key:    d.key,
			Label:  d.label,
			URL:    libraryURL(target, d.key, sortBy, dir, ""),
			Active: d.key == filter,
		})
	}
	return chips
}
