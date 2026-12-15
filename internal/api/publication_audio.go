package api

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) openPublicationAudio(w http.ResponseWriter, r *http.Request, user, bookID, digest, resource string) (*os.File, int64, *epub.Index, string) {
	if s.Files == nil {
		writeError(w, http.StatusServiceUnavailable, "content storage is unavailable")
		return nil, 0, nil, ""
	}
	book, err := s.St.CatalogBookByID(r.Context(), user, bookID)
	if err != nil {
		writeCatalogError(w, err, "book not found")
		return nil, 0, nil, ""
	}
	if book.Status != store.BookActive {
		writeError(w, http.StatusGone, "no readable file for this book")
		return nil, 0, nil, ""
	}
	if digest != book.ContentSHA256 {
		writeError(w, http.StatusConflict, "publication changed; reload the book")
		return nil, 0, nil, ""
	}
	file, size, err := s.Files.OpenBook(r.Context(), book)
	if err != nil {
		writeDownloadError(w, err)
		return nil, 0, nil, ""
	}
	idx, err := s.publicationIndex(r.Context(), digest, file, size)
	if err != nil {
		file.Close()
		writeError(w, http.StatusUnprocessableEntity, "invalid or unsupported EPUB")
		return nil, 0, nil, ""
	}
	mediaType := idx.AudioMediaType(resource)
	if mediaType == "" {
		file.Close()
		writeError(w, http.StatusNotFound, "publication audio not found")
		return nil, 0, nil, ""
	}
	return file, size, idx, mediaType
}

func (s *Server) servePublicationAudio(w http.ResponseWriter, r *http.Request, ticket audioTicketPayload) {
	file, size, idx, mediaType := s.openPublicationAudio(w, r, ticket.UserID, ticket.BookID, ticket.PublicationSHA, ticket.Resource)
	if file == nil {
		return
	}
	defer file.Close()
	track, err := epub.OpenIndexedAudio(file, size, idx, ticket.Resource)
	if errors.Is(err, epub.ErrPublicationChanged) {
		if s.PublicationIndexes != nil {
			s.PublicationIndexes.Evict(ticket.PublicationSHA)
		}
		writeError(w, http.StatusConflict, "publication changed; reload the book")
		return
	}
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid publication audio")
		return
	}
	defer track.Close()

	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("ETag", fmt.Sprintf("\"%x\"", sha256.Sum256([]byte(ticket.PublicationSHA+"\x00"+ticket.Resource))))
	// Browsers seek with one range. Bounding each request to one range also
	// avoids repeatedly inflating a deflated audio entry in a single request.
	if strings.Contains(r.Header.Get("Range"), ",") {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", idx.Entries[ticket.Resource].UncompressedSize))
		writeError(w, http.StatusRequestedRangeNotSatisfiable, "request one byte range")
		return
	}
	http.ServeContent(&catalogErrorWriter{ResponseWriter: w}, r, "", time.Time{}, track)
}
