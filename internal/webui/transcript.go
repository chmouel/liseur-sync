package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/klauspost/compress/zstd"
)

// A failed lookup or write must not discard a completed job. Keep database
// details out of both the upload response and the background status.
type transcriptStorageError struct{ cause error }

func (e *transcriptStorageError) Error() string {
	return "transcript storage unavailable, try again later"
}
func (e *transcriptStorageError) Unwrap() error { return e.cause }

func transcriptStoreError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return store.ErrNotFound
	}
	if errors.Is(err, store.ErrConflict) {
		return errors.New("the pairing changed, reload the book and try again")
	}
	return &transcriptStorageError{cause: err}
}

func (s *Server) checkLocalMapping(ctx context.Context, user string, book store.CatalogBook, ab store.CatalogAudiobook, admin bool) error {
	if !bookReadable(book) || ab.Status != store.BookActive {
		return store.ErrNotFound
	}
	if admin {
		return nil
	}
	for _, id := range []string{book.FolderID, ab.FolderID} {
		folder, err := s.St.FolderByID(ctx, user, id)
		if err != nil {
			return transcriptStoreError(err)
		}
		if !folder.AcceptsUploads {
			return store.ErrNotFound
		}
		if book.FolderID == ab.FolderID {
			break
		}
	}
	return nil
}

func (s *Server) handleTranscript(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	ctx := r.Context()
	q := r.URL.Query()
	id := r.PathValue("id")
	provider := q.Get("provider")
	back := "../" + url.PathEscape(id) + "?tab=" + url.QueryEscape(provider) + "#audiobook"
	fail := func(msg string) { s.uploadDone(w, r, back, "", msg) }
	if !checkCSRFValue(q.Get("csrf"), a) {
		fail("The form expired. Reload the page.")
		return
	}
	t, err := s.transcriptTarget(ctx, u, isAdmin(r), id, provider, q.Get("generation"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
		} else {
			fail(err.Error())
		}
		return
	}
	const maxBytes = 128 << 20
	const chooseFile = "Choose a .narrate or .zst file."
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	parts, err := r.MultipartReader()
	if err != nil {
		fail(chooseFile)
		return
	}
	file, err := parts.NextPart()
	if err != nil || file.FormName() != "file" {
		fail(chooseFile)
		return
	}
	var transcript io.Reader = file
	switch strings.ToLower(path.Ext(file.FileName())) {
	case ".narrate":
	case ".zst":
		decoder, err := zstd.NewReader(file, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxBytes))
		if err != nil {
			fail("Cannot open the compressed transcript.")
			return
		}
		defer decoder.Close()
		transcript = http.MaxBytesReader(w, decoder.IOReadCloser(), maxBytes)
	default:
		fail(chooseFile)
		return
	}
	n, err := s.importTranscript(ctx, t, transcript)
	if err != nil {
		fail(err.Error())
		return
	}
	s.uploadDone(w, r, back, fmt.Sprintf("Synced %d passages.", n), "")
}

type transcriptTarget struct {
	userID string
	admin  bool
	book   store.CatalogBook
	local  store.BookAudiobook
	audio  store.CatalogAudiobook
	remote *store.AudiobookLink
	item   audiobookshelf.Item
	client *audiobookshelf.Client
}

var errShelfOffline = errors.New("cannot reach Audiobookshelf")

func (s *Server) transcriptTarget(ctx context.Context, u *store.User, admin bool, id, provider, generation string) (transcriptTarget, error) {
	t := transcriptTarget{userID: u.ID, admin: admin}
	book, err := s.St.CatalogBookByID(ctx, u.ID, id)
	if err != nil {
		return t, transcriptStoreError(err)
	}
	if !bookReadable(book) {
		return t, store.ErrNotFound
	}
	t.book = book
	switch provider {
	case "local":
		link, ab, e := s.St.BookAudiobookByBookID(ctx, u.ID, id)
		if e != nil {
			return t, transcriptStoreError(e)
		}
		if err := s.checkLocalMapping(ctx, u.ID, book, ab, admin); err != nil {
			return t, err
		}
		if link.MappingKey != audiomap.CatalogMappingKey(book, ab) || link.EditionSHA != book.ContentSHA256 || link.AudiobookSHA != ab.ContentSHA256 || ab.ContentSHA256 == "" {
			return t, store.ErrNotFound
		}
		t.local, t.audio = link, ab
	case "audiobookshelf":
		if !s.audiobookAccess(u) {
			return t, store.ErrNotFound
		}
		service := s.shelf()
		row, e := service.BookView(ctx, u.ID, id)
		if e != nil && !errors.Is(e, store.ErrNotFound) {
			return t, errShelfOffline
		}
		if e != nil || row == nil || row.Link == nil || row.AudioMissing || row.Link.State == store.AudiobookLinkSuspended {
			return t, errors.New("recording unavailable on Audiobookshelf")
		}
		link := row.Link
		if link.BookID != id || link.ItemID != row.Item.ID || link.Generation != generation || link.EditionSHA != book.ContentSHA256 || link.MappingKey != audiobookshelf.ChaptersKey(book.ContentSHA256, row.Item.Chapters, row.Item.Duration, link.ConfirmedLinear) {
			return t, errors.New("the Audiobookshelf link changed, reload the page after the next sync")
		}
		t.remote, t.item = link, row.Item
		if peer, ok := service.(*audiobookshelf.Service); ok {
			t.client = peer.Client
		}
	default:
		return t, store.ErrNotFound
	}
	return t, nil
}

func (s *Server) importTranscript(ctx context.Context, t transcriptTarget, file io.Reader) (int, error) {
	book, local, remote := t.book, t.local, t.remote
	duration, digest := t.audio.DurationSeconds, t.audio.ContentSHA256
	var tracks []float64
	if remote != nil {
		duration = t.item.Duration
		for _, file := range t.item.PlaybackFiles() {
			tracks = append(tracks, file.Duration)
		}
	} else if t.audio.Split() {
		var files []store.AudiobookTrack
		if err := json.Unmarshal(t.audio.TracksJSON, &files); err != nil {
			return 0, err
		}
		for _, file := range files {
			tracks = append(tracks, file.Duration)
		}
	}
	f, size, err := content.NewFiles(s.St).OpenBook(ctx, book)
	if err != nil {
		if errors.Is(err, content.ErrRootMissing) {
			return 0, &transcriptStorageError{cause: err}
		}
		return 0, errors.New("cannot open the EPUB")
	}
	defer f.Close()
	pub, err := epub.OpenPublication(ctx, f, size, s.Cfg.EPUBLimits())
	if err != nil {
		return 0, errors.New("cannot read the EPUB")
	}
	defer pub.Close()
	m, err := audiomap.ReadTranscript(ctx, file, pub, book.ContentSHA256, digest, duration, tracks...)
	if err != nil {
		return 0, err
	}
	if remote != nil {
		m.RecordingRevision = t.item.RecordingRevision()
	}
	data, err := json.Marshal(m)
	if err == nil {
		if remote == nil {
			err = s.St.SetBookAudiobookTranscript(ctx, t.userID, t.admin, local, data, time.Now())
		} else {
			link := *remote
			link.Mapping = data
			if link.State == store.AudiobookLinkActive {
				err = s.St.AdjustAudiobookMapping(ctx, t.userID, link)
			} else {
				link.State = store.AudiobookLinkActive
				link.ConfirmedLinear = false
				link.MappingKey = audiobookshelf.ChaptersKey(link.EditionSHA, t.item.Chapters, t.item.Duration, false)
				err = s.St.UpdateAudiobookLink(ctx, t.userID, link)
			}
		}
	}
	if err != nil {
		return 0, transcriptStoreError(err)
	}
	return len(m.Segments), nil
}
