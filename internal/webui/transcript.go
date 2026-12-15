package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) canMapLocal(ctx context.Context, user string, book store.CatalogBook, ab store.CatalogAudiobook, admin bool) bool {
	if !bookReadable(book) || ab.Status != store.BookActive {
		return false
	}
	if admin {
		return true
	}
	for _, id := range []string{book.FolderID, ab.FolderID} {
		folder, err := s.St.FolderByID(ctx, user, id)
		if err != nil || !folder.AcceptsUploads {
			return false
		}
		if book.FolderID == ab.FolderID {
			break
		}
	}
	return true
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
	book, err := s.St.CatalogBookByID(ctx, u.ID, id)
	if err != nil || !bookReadable(book) {
		http.NotFound(w, r)
		return
	}
	var duration float64
	var digest string
	var local store.BookAudiobook
	var remote *store.AudiobookLink
	switch provider {
	case "local":
		link, ab, e := s.St.BookAudiobookByBookID(ctx, u.ID, id)
		if e != nil || !s.canMapLocal(ctx, u.ID, book, ab, isAdmin(r)) || link.MappingKey != audiomap.CatalogMappingKey(book, ab) || link.EditionSHA != book.ContentSHA256 || link.AudiobookSHA != ab.ContentSHA256 || ab.ContentSHA256 == "" {
			http.NotFound(w, r)
			return
		}
		local, duration, digest = link, ab.DurationSeconds, ab.ContentSHA256
	case "audiobookshelf":
		if !s.audiobookAccess(u) {
			http.NotFound(w, r)
			return
		}
		row, e := s.Audiobookshelf.BookView(ctx, u.ID, id)
		if e != nil || row == nil || row.Link == nil || row.AudioMissing || row.Link.State == store.AudiobookLinkSuspended {
			fail("Audiobookshelf recording unavailable.")
			return
		}
		link := row.Link
		if link.BookID != id || link.ItemID != row.Item.ID || link.Generation != q.Get("generation") || link.EditionSHA != book.ContentSHA256 || link.MappingKey != audiobookshelf.ChaptersKey(book.ContentSHA256, row.Item.Chapters, row.Item.Duration, link.ConfirmedLinear) {
			fail("The Audiobookshelf link changed. Reload the page.")
			return
		}
		remote, duration = link, row.Item.Duration
	default:
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<20)
	parts, err := r.MultipartReader()
	if err != nil {
		fail("Choose a .transcribe file.")
		return
	}
	file, err := parts.NextPart()
	if err != nil || file.FormName() != "file" || !strings.HasSuffix(file.FileName(), ".transcribe") {
		fail("Choose a .transcribe file.")
		return
	}
	f, size, err := content.NewFiles(s.St).OpenBook(ctx, book)
	if err != nil {
		fail("Cannot open the EPUB.")
		return
	}
	defer f.Close()
	pub, err := epub.OpenPublication(ctx, f, size, s.Cfg.EPUBLimits())
	if err != nil {
		fail("Cannot read the EPUB.")
		return
	}
	defer pub.Close()
	m, err := audiomap.ReadTranscript(ctx, file, pub, book.ContentSHA256, digest, duration)
	if err != nil {
		fail(err.Error())
		return
	}
	data, err := json.Marshal(m)
	if err == nil {
		if remote == nil {
			err = s.St.SetBookAudiobookTranscript(ctx, u.ID, isAdmin(r), local, data, time.Now())
		} else {
			link := *remote
			link.Mapping = data
			if link.State == store.AudiobookLinkActive {
				err = s.St.AdjustAudiobookMapping(ctx, u.ID, link)
			} else {
				link.State = store.AudiobookLinkActive
				err = s.St.UpdateAudiobookLink(ctx, u.ID, link)
			}
		}
	}
	if err != nil {
		fail("Could not save the transcript. Reload the book and try again.")
		return
	}
	s.uploadDone(w, r, back, fmt.Sprintf("Synced %d passages.", len(m.Segments)), "")
}
