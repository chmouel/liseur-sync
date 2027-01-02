package webui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

// handleBookReadingStatus records the reader's explicit read/unread choice
// as a status act beside the position (ADR-0066), so it is private to the
// reader and syncs to their other devices like any progress update. The
// act carries the reader's own progression: marking a book read is a
// statement about the book, not a jump to the last page.
func (s *Server) handleBookReadingStatus(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	bookID := r.PathValue("id")
	back := s.readingStatusReturn(r, u.ID, bookID)
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, bookID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		s.deleteDone(w, back, "", "could not load the book")
		return
	}

	status, notice := store.ReadingStatusFinished, "book marked as read"
	switch r.FormValue("status") {
	case "read":
	case "unread":
		status, notice = store.ReadingStatusUnread, "book marked as unread"
	case "want_to_read":
		status, notice = store.ReadingStatusWantToRead, "Want to read saved. Past 5%, your status follows your progress."
	case "reading":
		status, notice = store.ReadingStatusReading, "marked reading"
	case "paused":
		status, notice = store.ReadingStatusPaused, "reading paused"
	case "did_not_finish":
		status, notice = store.ReadingStatusDidNotFinish, "marked did not finish"
	case "automatic":
		status, notice = store.ReadingStatusAutomatic, "automatic status restored"
	default:
		s.deleteDone(w, back, "", "invalid reading status")
		return
	}

	workID, err := s.markWorkForBook(r, u.ID, book)
	if err != nil {
		problem := "could not find the book's reading history"
		if errors.Is(err, store.ErrConflict) {
			problem = "the book has conflicting reading histories"
		}
		s.deleteDone(w, back, "", problem)
		return
	}
	var editionSHA *string
	if book.ContentSHA256 != "" {
		sha := book.ContentSHA256
		editionSHA = &sha
	}
	ops, err := s.readingStatusOps(r.Context(), u.ID, workID, editionSHA, status)
	if err != nil {
		s.deleteDone(w, back, "", "could not save reading status")
		return
	}
	results, err := s.St.AppendOps(r.Context(), u.ID, "web-ui", ops)
	if err != nil || !appliedOrDuplicate(results) {
		s.deleteDone(w, back, "", "could not save reading status")
		return
	}
	s.deleteDone(w, back, notice, "")
}

// readingStatusOps builds the write behind one toggle: the status act,
// which carries the reader's current position, and — for unread — the
// position reset that rides in the same batch, because the act says what
// the reader decided and the reset is where their devices resume from
// (ADR-0066).
func (s *Server) readingStatusOps(
	ctx context.Context, userID, workID string, editionSHA *string, status store.ReadingStatus,
) ([]store.Op, error) {
	mint := func() (store.Op, error) {
		id, err := s.generateSecret()
		if err != nil {
			return store.Op{}, err
		}
		return store.Op{
			UserID: userID, OpID: id, WorkID: workID, EditionSHA: editionSHA,
			ClientTS: time.Now().UTC(), Origin: store.OriginNative,
		}, nil
	}
	act, err := mint()
	if err != nil {
		return nil, err
	}
	act.Kind = store.OpKindStatus
	act.ReadingStatus = status
	if ops, err := s.St.Positions(ctx, userID, workID, 1); err == nil && len(ops) > 0 {
		act.Progression = ops[0].Progression
	}
	if status != store.ReadingStatusUnread {
		return []store.Op{act}, nil
	}
	reset, err := mint()
	if err != nil {
		return nil, err
	}
	return []store.Op{reset, act}, nil
}

// readingChoice is the newest reading-status act on a book's work, or
// empty when the reader never made one. A book with no work behind it
// has no history to act on.
func (s *Server) readingChoice(r *http.Request, userID, bookID string) string {
	link, err := s.St.UserBookWork(r.Context(), userID, bookID)
	if err != nil {
		return ""
	}
	readings, err := s.St.WorkReadings(r.Context(), userID, []string{link.WorkID})
	if err != nil {
		return ""
	}
	return string(readings[link.WorkID].Choice)
}

// appliedOrDuplicate reports whether a batch was stored: every item was
// new or already there.
func appliedOrDuplicate(results []store.OpResult) bool {
	if len(results) == 0 {
		return false
	}
	for _, r := range results {
		if r.Status != "applied" && r.Status != "duplicate" {
			return false
		}
	}
	return true
}

// markWorkForBook returns the reader's existing work or creates the same
// catalog-backed work that the API resolve route would create on first open.
func (s *Server) markWorkForBook(
	r *http.Request, userID string, book store.CatalogBook,
) (string, error) {
	return workident.Ensure(r.Context(), s.St, userID, book, s.generateSecret)
}

func (s *Server) readingStatusReturn(r *http.Request, userID, bookID string) string {
	prefix := relPrefix(r.URL.Path)
	if name := r.PostFormValue("collection"); name != "" {
		back := prefix + collectionURL(name)
		if sort := collectionSort(r.PostFormValue("sort")); sort != "" {
			back += "&sort=" + sort
		}
		return back
	}
	if id := r.PostFormValue("series"); id != "" {
		if series, err := s.St.CatalogEntityByID(r.Context(), userID, id, store.EntitySeries); err == nil {
			back := prefix + uiEntity("series", series.ID)
			if cursor, err := decodeBooksCursor(r.PostFormValue("cursor")); err == nil && cursor != nil {
				back += "?cursor=" + url.QueryEscape(encodeBooksCursor(*cursor))
			}
			return back
		}
	}
	return prefix + "books/" + url.PathEscape(bookID)
}
