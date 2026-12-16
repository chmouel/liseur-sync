package webui

// A book's audiobook on its details page (ADR-0057, ADR-0058): what is
// attached, a player when it lines up with the text, and the form that
// attaches one where the book's folder accepts uploads.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/store"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// AudiobookUploader receives one .m4b onto a book. The rules live in the
// API's ReceiveAudiobook; Uploads implements this when it can, and a
// value that does not hides the form.
type AudiobookUploader interface {
	ReceiveAudiobookTo(w http.ResponseWriter, r *http.Request, userID, bookID string) (state string, err error)
}

// BookAudioView is the audiobook paired with a book, as its page shows it.
type BookAudioView struct {
	Split, Preview bool
	Generation     generationView
	Title          string
	HasCover       bool
	Meta           string
	Seconds        float64
	Chapters       []BookAudioChapter
	// Playable is a pairing the API would stream positions across: the
	// same gate as audio/info, so the player never offers what the
	// endpoints behind it would refuse.
	Playable           bool
	CanMap             bool
	TranscriptPassages int
}

func syncedPassages(n int) string {
	if n == 1 {
		return "1 synced passage"
	}
	return message.NewPrinter(language.English).Sprintf("%d synced passages", n)
}

type BookAudioChapter struct {
	Title string
	// Value is the start in seconds, as the chapter picker's option.
	Value string
	Clock string
}

func (s *Server) audiobookUploader() AudiobookUploader {
	up, _ := s.Uploads.(AudiobookUploader)
	return up
}

// bookAudio reads the pairing for a book the viewer can already see.
// Nil means there is nothing to say: no audiobook, or one whose folder
// the viewer holds no grant on.
func (s *Server) bookAudio(ctx context.Context, viewerID string, book store.CatalogBook, admin bool) *BookAudioView {
	link, ab, err := s.St.BookAudiobookByBookID(ctx, viewerID, book.ID)
	if err != nil || ab.Status != store.BookActive {
		return nil
	}
	v := &BookAudioView{
		Split:      ab.Split(),
		Generation: s.generation(viewerID, book.ID, "local"),
		CanMap:     s.checkLocalMapping(ctx, viewerID, book, ab, admin) == nil,
		Title:      cmp.Or(ab.Title, book.Title),
		HasCover:   book.CoverSHA256 != "",
		Seconds:    ab.DurationSeconds,
	}
	var mapping audiomap.Mapping
	if book.Status == store.BookActive &&
		link.EditionSHA == book.ContentSHA256 &&
		link.AudiobookSHA == ab.ContentSHA256 &&
		link.MappingKey == audiomap.CatalogMappingKey(book, ab) {
		v.Preview = ab.Split() && link.State == store.BookAudiobookUnmapped
		v.Playable = link.State == store.BookAudiobookActive && json.Unmarshal(link.MappingJSON, &mapping) == nil && len(mapping.Segments) > 0
	}
	if v.Playable && mapping.Transcribed {
		v.TranscriptPassages = len(mapping.Segments)
	}
	var chapters []m4b.Chapter
	_ = json.Unmarshal(ab.ChaptersJSON, &chapters)
	var authors, narrators, meta []string
	_ = json.Unmarshal(ab.AuthorsJSON, &authors)
	_ = json.Unmarshal(ab.NarratorsJSON, &narrators)
	if len(authors) > 0 {
		meta = append(meta, strings.Join(authors, ", "))
	}
	if len(narrators) > 0 {
		meta = append(meta, "Read by "+strings.Join(narrators, ", "))
	}
	if duration := audioDuration(ab.DurationSeconds); duration != "" {
		meta = append(meta, duration)
	}
	if len(chapters) > 0 {
		meta = append(meta, plural(len(chapters), "chapter"))
	}
	v.Meta = strings.Join(meta, " · ")
	for _, c := range chapters {
		// "Track 07" says less than the book does about the same chapter.
		title := c.Title
		if audiomap.GenericTitle(title, ab.Title) {
			if named := mapping.BookTitleAt(c.Start); named != "" {
				title = named
			}
		}
		v.Chapters = append(v.Chapters, BookAudioChapter{
			Title: title, Value: strconv.FormatFloat(c.Start, 'f', -1, 64), Clock: audioClock(c.Start),
		})
	}
	return v
}

// canAddAudiobook mirrors the API's checks that need no body: an active
// book, in a folder that accepts uploads, with no audiobook linked to it
// in any folder.
func (s *Server) canAddAudiobook(ctx context.Context, book store.CatalogBook, folder store.Folder) bool {
	if s.audiobookUploader() == nil || book.Status != store.BookActive || !folder.AcceptsUploads {
		return false
	}
	_, _, err := s.St.BookAudiobookByBookID(ctx, "", book.ID)
	return errors.Is(err, store.ErrNotFound)
}

// handleBookAudiobookUpload implements POST /ui/books/{id}/audiobook.
func (s *Server) handleBookAudiobookUpload(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	bookID := r.PathValue("id")
	// A relative Location resolves against /ui/books/{id}/audiobook, so
	// the details page is one level up; relative keeps a proxy prefix.
	back := "../" + url.PathEscape(bookID)
	// The token rides in the query string, as on the library upload, so
	// checking it does not consume the multipart body.
	if !checkCSRFValue(r.URL.Query().Get("csrf"), a) {
		s.uploadDone(w, r, back, "", "that form had expired; try again")
		return
	}
	up := s.audiobookUploader()
	if up == nil {
		s.uploadDone(w, r, back, "", "this server cannot receive uploads")
		return
	}
	state, err := up.ReceiveAudiobookTo(w, r, u.ID, bookID)
	if err != nil {
		s.uploadDone(w, r, back, "", err.Error())
		return
	}
	switch store.BookAudiobookState(state) {
	case store.BookAudiobookActive:
		s.uploadDone(w, r, back+"#listen", "audiobook added", "")
	case store.BookAudiobookUnmapped:
		s.uploadDone(w, r, back, "audiobook added, but its chapters could not be lined up with this book", "")
	default:
		s.uploadDone(w, r, back, "audiobook saved; it appears here once the folder has been scanned", "")
	}
}
