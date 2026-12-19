package api

import (
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/store"
	"golang.org/x/net/http/httpguts"
)

// AudiobookFiles opens one file behind a catalog audiobook under its
// folder's root without following symlinks. *content.Files implements it.
type AudiobookFiles interface {
	OpenAudiobook(ctx context.Context, ab store.CatalogAudiobook) (*os.File, int64, error)
}

const (
	audioTicketTTL    = 6 * time.Hour
	maxEPUBXHTMLBytes = 8 << 20
)

type audioTicketState struct {
	mu          sync.Mutex
	key         [32]byte
	initialized bool
}

var serverAudioState sync.Map // map[*Server]*audioTicketState

func (s *Server) audioState() *audioTicketState {
	if v, ok := serverAudioState.Load(s); ok {
		return v.(*audioTicketState)
	}
	st := &audioTicketState{}
	if _, err := rand.Read(st.key[:]); err == nil {
		st.initialized = true
	}
	actual, _ := serverAudioState.LoadOrStore(s, st)
	return actual.(*audioTicketState)
}

// RotateAudioTicketKey replaces this server instance's in-memory HMAC
// signing key (used by tests to simulate a server restart invalidating
// outstanding stream tickets).
func (s *Server) RotateAudioTicketKey() {
	st := s.audioState()
	st.mu.Lock()
	defer st.mu.Unlock()
	_, _ = rand.Read(st.key[:])
	st.initialized = true
}

func (s *Server) audioTicketKey() [32]byte {
	st := s.audioState()
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.initialized {
		_, _ = rand.Read(st.key[:])
		st.initialized = true
	}
	return st.key
}

type audioTicketPayload struct {
	Kind          string `json:"k"`
	AuthID        string `json:"aid"`
	UserID        string `json:"uid"`
	BookID        string `json:"bid"`
	AudiobookID   string `json:"abid"`
	AudiobookSHA  string `json:"sha"`
	ShelfSnapshot string `json:"shelf,omitempty"`
	ExpiresUnix   int64  `json:"exp"`
}

func (s *Server) signAudioTicket(p audioTicketPayload) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	key := s.audioTicketKey()
	mac := hmac.New(sha256.New, key[:])
	mac.Write(raw)
	sig := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(raw) + "." +
		base64.RawURLEncoding.EncodeToString(sig), nil
}

func (s *Server) verifyAudioTicket(ticket string, now time.Time) (audioTicketPayload, bool) {
	payloadB64, sigB64, ok := strings.Cut(ticket, ".")
	if !ok || payloadB64 == "" || sigB64 == "" {
		return audioTicketPayload{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return audioTicketPayload{}, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return audioTicketPayload{}, false
	}
	key := s.audioTicketKey()
	mac := hmac.New(sha256.New, key[:])
	mac.Write(raw)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return audioTicketPayload{}, false
	}
	var p audioTicketPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return audioTicketPayload{}, false
	}
	if p.UserID == "" || p.AuthID == "" || p.BookID == "" || p.AudiobookID == "" || (p.ShelfSnapshot == "" && p.AudiobookSHA == "") {
		return audioTicketPayload{}, false
	}
	if now.Unix() >= p.ExpiresUnix {
		return audioTicketPayload{}, false
	}
	return p, true
}

// RedactAudioStreamPath replaces the bearer ticket segment of an audio
// stream URL path with [REDACTED] so request logs never record live
// stream tickets.
func RedactAudioStreamPath(p string) string {
	const marker = "/audio/stream/"
	idx := strings.Index(p, marker)
	if idx < 0 {
		return p
	}
	prefix := p[:idx+len(marker)]
	rest := p[idx+len(marker):]
	if rest == "" {
		return p
	}
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		return prefix + "[REDACTED]" + rest[slash:]
	}
	return prefix + "[REDACTED]"
}

type localAudioUse int

const (
	audioAlignment localAudioUse = iota
	audioStream
	audioPreview
)

func (s *Server) loadActiveBookAudiobook(
	w http.ResponseWriter, r *http.Request, viewerID, bookID string, use localAudioUse,
) (store.CatalogBook, store.BookAudiobook, store.CatalogAudiobook, audiomap.Mapping, bool) {
	if bookID == "" || len(bookID) > maxFolderIDBytes {
		writeError(w, http.StatusNotFound, "book not found")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	book, err := s.St.CatalogBookByID(r.Context(), viewerID, bookID)
	if err != nil {
		writeCatalogError(w, err, "book not found")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	if book.Status != store.BookActive {
		writeError(w, http.StatusGone, "no active file for this book")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	query := s.St.BookAudiobookHeader
	if use == audioAlignment {
		query = s.St.BookAudiobookByBookID
	}
	link, ab, err := query(r.Context(), viewerID, bookID)
	if err != nil {
		writeCatalogError(w, err, "no linked audiobook for this book")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	if ab.Status != store.BookActive {
		writeError(w, http.StatusGone, "audiobook file is missing")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	// The details page can play unaligned tracks without writing a position.
	unmappedPreview := use == audioPreview && ab.Split() && link.State == store.BookAudiobookUnmapped
	if (link.State != store.BookAudiobookActive && !unmappedPreview) ||
		link.EditionSHA != book.ContentSHA256 || link.AudiobookSHA != ab.ContentSHA256 ||
		link.MappingKey != audiomap.CatalogMappingKey(book, ab) {
		writeError(w, http.StatusNotFound, "audiobook is not aligned to this book")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	if use != audioAlignment {
		return book, link, ab, audiomap.Mapping{}, true
	}
	var mapping audiomap.Mapping
	if err := json.Unmarshal(link.MappingJSON, &mapping); err != nil || len(mapping.Segments) == 0 {
		writeError(w, http.StatusNotFound, "audiobook mapping is unavailable")
		return store.CatalogBook{}, store.BookAudiobook{}, store.CatalogAudiobook{}, audiomap.Mapping{}, false
	}
	return book, link, ab, mapping, true
}

type readerAudiobook struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Authors     []string      `json:"authors"`
	Narrators   []string      `json:"narrators"`
	SeriesName  string        `json:"series_name"`
	Duration    float64       `json:"duration_seconds"`
	Chapters    []m4b.Chapter `json:"chapters"`
	Split       bool          `json:"split"`
	ContentSHA  string        `json:"content_sha256,omitempty"`
	Snapshot    string        `json:"snapshot,omitempty"`
	TrackStarts []int64       `json:"track_starts,omitempty"`
}

func (s *Server) shelfRecording(ctx context.Context, userID, bookID string, track bool) (store.CatalogBook, *recording) {
	book, err := s.St.CatalogBookByID(ctx, userID, bookID)
	if err != nil || book.Status != store.BookActive || book.ContentSHA256 == "" {
		return store.CatalogBook{}, nil
	}
	return book, s.recording(ctx, userID, book, "audiobookshelf", track)
}

// Only discovery may select an Audiobookshelf recording without a snapshot.
// A seek or renewed ticket must still refer to the passages on screen.
func (s *Server) readerAudio(w http.ResponseWriter, r *http.Request, userID string, use localAudioUse) (store.CatalogBook, readerAudiobook, string, audiomap.Mapping, bool) {
	bookID := r.PathValue("id")
	q := r.URL.Query()
	var audio readerAudiobook
	source := q.Get("source")
	if source == "audiobookshelf" {
		if r.Method == http.MethodPost && q.Get("snapshot") == "" {
			writeError(w, 400, "Audiobookshelf snapshot required")
			return store.CatalogBook{}, audio, "", audiomap.Mapping{}, false
		}
		book, rec := s.shelfRecording(r.Context(), userID, bookID, false)
		if rec == nil || rec.Normalization != 1 || (q.Has("snapshot") && rec.Snapshot != q.Get("snapshot")) {
			writeError(w, 404, "no current Audiobookshelf transcript")
			return book, audio, "", audiomap.Mapping{}, false
		}
		audio = readerAudiobook{
			ID: rec.item.ID, Title: rec.Title, Authors: rec.item.Authors, Narrators: rec.item.Narrators,
			Duration: float64(rec.Duration) / 1000, Chapters: rec.item.Chapters, Split: len(rec.Starts) > 1,
			Snapshot: rec.Snapshot, TrackStarts: rec.Starts,
		}
		return book, audio, source, rec.mapping, true
	}
	if source != "" || q.Has("snapshot") {
		writeError(w, 400, "invalid audio source")
		return store.CatalogBook{}, audio, "", audiomap.Mapping{}, false
	}
	book, link, ab, mapping, ok := s.loadActiveBookAudiobook(w, r, userID, bookID, use)
	if !ok {
		return book, audio, "", mapping, false
	}
	audio = readerAudiobook{
		ID: ab.ID, Title: ab.Title, SeriesName: ab.SeriesName, Duration: ab.DurationSeconds,
		Split: ab.Split(), ContentSHA: ab.ContentSHA256,
	}
	_ = json.Unmarshal(ab.AuthorsJSON, &audio.Authors)
	_ = json.Unmarshal(ab.NarratorsJSON, &audio.Narrators)
	_ = json.Unmarshal(ab.ChaptersJSON, &audio.Chapters)
	return book, audio, link.Source, mapping, true
}

// HandleBookAudioInfo implements GET /v1/books/{id}/audio/info.
func (s *Server) HandleBookAudioInfo(w http.ResponseWriter, r *http.Request) {
	tok, ok := auth.TokenFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	book, audio, source, mapping, ok := s.readerAudio(w, r, tok.UserID, audioAlignment)
	if !ok {
		return
	}
	if audio.Authors == nil {
		audio.Authors = []string{}
	}
	if audio.Narrators == nil {
		audio.Narrators = []string{}
	}
	if audio.Chapters == nil {
		audio.Chapters = []m4b.Chapter{}
	}

	var audioTime *float64
	var progression *float64
	if ubw, err := s.St.UserBookWork(r.Context(), tok.UserID, book.ID); err == nil && ubw.WorkID != "" {
		if snap, err := s.St.PositionSnapshot(r.Context(), tok.UserID, ubw.WorkID, 1); err == nil && len(snap.Ops) > 0 {
			latest := snap.Ops[0]
			if t, ok, _ := mapping.ToAudioLocator(latest.Progression, latest.LocatorJSON, func(href string) ([]byte, error) {
				return s.readBookResource(r.Context(), book, href)
			}); ok {
				audioTime = &t
				p := latest.Progression
				progression = &p
			}
		}
	}

	// The web player follows quotes. The recording map serves exact UTF-16
	// offsets and word timings to clients that need them.
	mapping.Segments = slices.Clone(mapping.Segments)
	for i := range mapping.Segments {
		seg := &mapping.Segments[i]
		seg.Words = nil
		seg.StartOffset, seg.EndOffset = 0, 0
	}
	info := map[string]any{
		"book_id":   book.ID,
		"audiobook": audio,
		"mapping": map[string]any{
			"source":         source,
			"transcribed":    mapping.Transcribed,
			"segments":       mapping.Segments,
			"resources":      mapping.Resources,
			"full_narrative": mapping.FullNarrative,
		},
		"audio_time":  audioTime,
		"progression": progression,
	}
	w.Header().Set("Cache-Control", "private, no-store")
	// A book's passage quotes can still span several megabytes.
	w.Header().Add("Vary", "Accept-Encoding")
	if !mapping.Transcribed {
		writeJSON(w, http.StatusOK, info)
		return
	}
	data, err := json.Marshal(info)
	if err != nil {
		writeError(w, 500, "could not encode audiobook metadata")
		return
	}
	// Fetch exposes decompressed bytes even when Content-Length counts gzip bytes.
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Uncompressed-Content-Length", strconv.Itoa(len(data)))
	if httpguts.HeaderValuesContainsToken(r.Header.Values("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		_, _ = z.Write(data)
		_ = z.Close()
		return
	}
	_, _ = w.Write(data)
}

// HandleCreateBookAudioTicket implements POST /v1/books/{id}/audio/ticket.
func (s *Server) HandleCreateBookAudioTicket(w http.ResponseWriter, r *http.Request) {
	tok, ok := auth.TokenFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req struct {
		Locator json.RawMessage `json:"locator"`
	}
	if r.ContentLength != 0 && decodeBatch(w, r, 64<<10, &req) {
		return
	}
	use := audioStream
	if len(req.Locator) > 0 {
		if req.Locator[0] != '{' {
			writeError(w, 400, "locator must be an object")
			return
		}
		use = audioAlignment
	}
	book, audio, _, mapping, ok := s.readerAudio(w, r, tok.UserID, use)
	if !ok {
		return
	}
	out := make(map[string]any)
	if len(req.Locator) > 0 {
		if at, matched := s.audioTimeForPage(r.Context(), book, mapping, req.Locator, nil); matched {
			out["audio_time"] = at
		}
	}
	now := time.Now().UTC()
	expiresAt := now.Add(audioTicketTTL)
	if tok.ExpiresAt != nil && tok.ExpiresAt.Before(expiresAt) {
		expiresAt = tok.ExpiresAt.UTC()
	}
	if !expiresAt.After(now) {
		writeError(w, http.StatusUnauthorized, "token expired")
		return
	}
	ticket, err := s.signAudioTicket(audioTicketPayload{
		Kind:          "token",
		AuthID:        tok.ID,
		UserID:        tok.UserID,
		BookID:        book.ID,
		AudiobookID:   audio.ID,
		AudiobookSHA:  audio.ContentSHA,
		ShelfSnapshot: audio.Snapshot,
		ExpiresUnix:   expiresAt.Unix(),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ticket creation failed")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	out["stream_url"] = "v1/books/" + url.PathEscape(book.ID) + "/audio/stream/" + ticket
	out["expires_at"] = expiresAt.Format(time.RFC3339Nano)
	writeJSON(w, http.StatusOK, out)
}

// HandleStreamBookAudioTicket implements GET and HEAD
// /v1/books/{id}/audio/stream/{ticket}.
func (s *Server) HandleStreamBookAudioTicket(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	payload, ok := s.verifyAudioTicket(r.PathValue("ticket"), now)
	if !ok || payload.BookID != r.PathValue("id") {
		writeError(w, http.StatusUnauthorized, "invalid or expired stream ticket")
		return
	}
	if !s.isAudioTicketAuthActive(r.Context(), payload, now) {
		writeError(w, http.StatusUnauthorized, "stream ticket credential has been revoked")
		return
	}
	if payload.ShelfSnapshot != "" {
		_, rec := s.shelfRecording(r.Context(), payload.UserID, payload.BookID, true)
		if rec == nil || rec.Snapshot != payload.ShelfSnapshot {
			writeError(w, 404, "recording unavailable")
			return
		}
		index, ok := audioTrackIndex(w, r, len(rec.Starts) > 1)
		if !ok {
			return
		}
		if index >= len(rec.Starts) {
			writeError(w, 400, "invalid audio track")
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		s.serveShelfTrack(w, r, rec, index)
		return
	}
	s.ServeBookAudio(w, r, payload.UserID, payload.BookID, payload.AudiobookID, payload.AudiobookSHA)
}

func (s *Server) isAudioTicketAuthActive(ctx context.Context, p audioTicketPayload, now time.Time) bool {
	if p.Kind != "token" {
		return false
	}
	allowed, err := s.St.TokenAllows(ctx, p.UserID, p.AuthID, store.ScopeLibraryRead, now)
	return err == nil && allowed
}

func audioTrackIndex(w http.ResponseWriter, r *http.Request, split bool) (int, bool) {
	indices, selected := r.URL.Query()["track"]
	if !split && !selected {
		return 0, true
	}
	if !split || len(indices) != 1 {
		writeError(w, http.StatusBadRequest, "select one track for a split audiobook")
		return 0, false
	}
	i, err := strconv.Atoi(indices[0])
	if err != nil || i < 0 {
		writeError(w, http.StatusBadRequest, "invalid audio track")
		return 0, false
	}
	return i, true
}

// ServeBookAudio streams a linked audio file with HTTP Range and strong
// ETag support after verifying the viewer's folder grants on both the
// book's folder and the audiobook's folder.
func (s *Server) ServeBookAudio(
	w http.ResponseWriter, r *http.Request, viewerID, bookID, expectedAudiobookID, expectedSHA string,
) {
	s.serveBookAudio(w, r, viewerID, bookID, expectedAudiobookID, expectedSHA, false)
}

// serveBookAudio is ServeBookAudio, optionally as a download: a catalog
// reader saves the file rather than playing it, and names it after the
// file on disk rather than after the URL.
func (s *Server) serveBookAudio(
	w http.ResponseWriter, r *http.Request, viewerID, bookID, expectedAudiobookID, expectedSHA string,
	attachment bool,
) {
	af, ok := s.Files.(AudiobookFiles)
	if !ok || s.Files == nil {
		writeError(w, http.StatusServiceUnavailable, "content storage is unavailable")
		return
	}
	use := audioStream
	if !attachment && expectedAudiobookID == "" {
		use = audioPreview
	}
	_, _, ab, _, ok := s.loadActiveBookAudiobook(w, r, viewerID, bookID, use)
	if !ok {
		return
	}
	if expectedAudiobookID != "" && (ab.ID != expectedAudiobookID || ab.ContentSHA256 != expectedSHA) {
		writeError(w, http.StatusUnauthorized, "stream ticket no longer matches active audiobook")
		return
	}
	mediaType := "audio/mp4"
	if attachment && ab.Split() {
		writeError(w, http.StatusNotFound, "no single-file audiobook")
		return
	}
	i, ok := audioTrackIndex(w, r, ab.Split())
	if !ok {
		return
	}
	if ab.Split() {
		tracks, err := content.RecordingFiles(ab)
		if err != nil {
			writeError(w, http.StatusConflict, "invalid recording")
			return
		}
		if i >= len(tracks) {
			writeError(w, http.StatusBadRequest, "invalid audio track")
			return
		}
		ab = tracks[i]
		mediaType = "audio/ogg"
		if strings.EqualFold(path.Ext(ab.RelativePath), ".mp3") {
			mediaType = "audio/mpeg"
		}
	}
	file, _, err := af.OpenAudiobook(r.Context(), ab)
	if err != nil {
		writeDownloadError(w, err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Strong ETag so RFC 9110 If-Range byte-range resumptions succeed in
	// http.ServeContent.
	w.Header().Set("ETag", `"`+ab.ContentSHA256+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Accept-Ranges", "bytes")
	if attachment {
		name := sanitizeFilename(path.Base(ab.RelativePath))
		if name == "" {
			name = "audiobook.m4b"
		}
		w.Header().Set("Content-Disposition", contentDisposition(name))
	}
	http.ServeContent(&catalogErrorWriter{ResponseWriter: w}, r, "",
		ab.UpdatedAt.UTC(), file)
}

type audioLocateRequest struct {
	AudioTime   *float64        `json:"audio_time,omitempty"`
	Progression *float64        `json:"progression,omitempty"`
	Locator     json.RawMessage `json:"locator,omitempty"`
}

// HandleBookAudioLocate implements POST /v1/books/{id}/audio/locate for
// bidirectional Page <-> Audio translation.
func (s *Server) HandleBookAudioLocate(w http.ResponseWriter, r *http.Request) {
	tok, ok := auth.TokenFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	book, audio, _, mapping, ok := s.readerAudio(w, r, tok.UserID, audioAlignment)
	if !ok {
		return
	}

	var req audioLocateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.AudioTime != nil {
		t := *req.AudioTime
		if math.IsNaN(t) || math.IsInf(t, 0) || t < 0 {
			writeError(w, http.StatusBadRequest, "audio_time must be a non-negative number")
			return
		}
		if audio.Duration > 0 && t > audio.Duration {
			t = audio.Duration
		}
		bookProg, seg, matched := mapping.ToBook(t)
		if !matched {
			writeError(w, http.StatusNotFound, "no mapped book passage for this audio timestamp")
			return
		}
		locator, err := mapping.LocatorAt(bookProg, seg, false)
		if err != nil {
			writeError(w, http.StatusNotFound, "audiobook mapping has no reading order")
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"direction":   "audio_to_book",
			"audio_time":  t,
			"progression": bookProg,
			"locator":     json.RawMessage(locator),
			"segment":     seg,
		})
		return
	}

	if len(req.Locator) == 0 && req.Progression == nil {
		writeError(w, http.StatusBadRequest, "audio_time, locator, or progression is required")
		return
	}
	if len(req.Locator) > 0 {
		var loc map[string]json.RawMessage
		if err := json.Unmarshal(req.Locator, &loc); err != nil || loc == nil {
			writeError(w, http.StatusBadRequest, "locator must be an object")
			return
		}
	}

	if req.Progression != nil {
		p := *req.Progression
		if math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
			writeError(w, http.StatusBadRequest, "progression must be in [0, 1]")
			return
		}
	}
	audioTime, matched := s.audioTimeForPage(r.Context(), book, mapping, req.Locator, req.Progression)
	if !matched {
		writeError(w, http.StatusNotFound, "no mapped audio timestamp for this book position")
		return
	}
	prog, seg, _ := mapping.ToBook(audioTime)
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"direction":   "book_to_audio",
		"audio_time":  audioTime,
		"progression": prog,
		"segment":     seg,
	})
}

func (s *Server) audioTimeForPage(ctx context.Context, book store.CatalogBook, mapping audiomap.Mapping, locator json.RawMessage, progression *float64) (float64, bool) {
	locHref, _, locTotalProg, locChapProg := parseLocateInput(locator)
	prog := -1.0
	if progression != nil {
		prog = *progression
	} else if locTotalProg >= 0 {
		prog = locTotalProg
	} else if locHref != "" && locChapProg >= 0 {
		cleanHref := stripHrefFrag(locHref)
		for _, resource := range mapping.Resources {
			if stripHrefFrag(resource.Href) == cleanHref {
				prog = resource.Start + locChapProg*(resource.End-resource.Start)
				break
			}
		}
	}
	audioTime, matched, _ := mapping.ToAudioLocator(prog, locator, func(href string) ([]byte, error) {
		return s.readBookResource(ctx, book, href)
	})
	return audioTime, matched
}

func (s *Server) readBookResource(ctx context.Context, book store.CatalogBook, href string) ([]byte, error) {
	if s.Files == nil {
		return nil, errors.New("content storage unavailable")
	}
	cleanHref := stripHrefFrag(href)
	if cleanHref == "" {
		return nil, errors.New("empty resource href")
	}
	file, size, err := s.Files.OpenBook(ctx, book)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	idx, err := s.publicationIndex(ctx, book.ContentSHA256, file, size)
	if err != nil {
		return nil, err
	}
	target := cleanHref
	if !idx.HasResource(target) {
		trimmed := strings.TrimPrefix(target, "/")
		if idx.HasResource(trimmed) {
			target = trimmed
		} else {
			return nil, os.ErrNotExist
		}
	}
	rc, resSize, err := epub.OpenIndexedResource(file, size, idx, target)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	if resSize > maxEPUBXHTMLBytes {
		return nil, errors.New("resource exceeds maximum XHTML size")
	}
	return io.ReadAll(io.LimitReader(rc, maxEPUBXHTMLBytes))
}

func parseLocateInput(raw json.RawMessage) (href, text string, totalProg, chapProg float64) {
	totalProg = -1
	chapProg = -1
	if len(raw) == 0 {
		return "", "", -1, -1
	}
	var loc struct {
		Href      string `json:"href"`
		Locations struct {
			Progression      *float64 `json:"progression"`
			TotalProgression *float64 `json:"totalProgression"`
		} `json:"locations"`
		Text struct {
			Before    string `json:"before"`
			Highlight string `json:"highlight"`
			After     string `json:"after"`
		} `json:"text"`
	}
	if err := json.Unmarshal(raw, &loc); err != nil {
		return "", "", -1, -1
	}
	href = strings.TrimSpace(loc.Href)
	var parts []string
	for _, s := range []string{loc.Text.Before, loc.Text.Highlight, loc.Text.After} {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	text = strings.Join(parts, " ")
	if loc.Locations.TotalProgression != nil &&
		!math.IsNaN(*loc.Locations.TotalProgression) &&
		*loc.Locations.TotalProgression >= 0 && *loc.Locations.TotalProgression <= 1 {
		totalProg = *loc.Locations.TotalProgression
	}
	if loc.Locations.Progression != nil &&
		!math.IsNaN(*loc.Locations.Progression) &&
		*loc.Locations.Progression >= 0 && *loc.Locations.Progression <= 1 {
		chapProg = *loc.Locations.Progression
	}
	return href, text, totalProg, chapProg
}

func stripHrefFrag(href string) string {
	if i := strings.IndexByte(href, '#'); i >= 0 {
		href = href[:i]
	}
	if i := strings.IndexByte(href, '?'); i >= 0 {
		href = href[:i]
	}
	return strings.TrimSpace(href)
}
