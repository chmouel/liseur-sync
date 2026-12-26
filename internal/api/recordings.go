package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/store"
)

// Keep one immutable recording for repeated seeks and range requests.
// The metadata hash includes the account, peer, link generation, edition
// and current recording revision. Every mapping change rotates generation.
type cachedShelfRecording struct {
	key [sha256.Size]byte
	rec recording
}

type recording struct {
	Source        string  `json:"source"`
	Title         string  `json:"title"`
	Revision      string  `json:"revision"`
	Snapshot      string  `json:"snapshot"`
	Duration      int64   `json:"duration_ms"`
	Starts        []int64 `json:"track_starts"`
	Chapters      []int64 `json:"chapter_starts"`
	Normalization int     `json:"normalization"`
	local         []store.CatalogAudiobook
	item          *audiobookshelf.Item
	shelf         *audiobookshelf.Service
	mapping       audiomap.Mapping
	remote        []audiobookshelf.AudioFile
	cues          []recordingCue
}

// Keep download metadata out of the recording snapshot and its cache keys.
type listedRecording struct {
	recording
	SizeBytes int64 `json:"size_bytes,omitempty"`
}

func (rec *recording) audioSize() int64 {
	var total int64
	for i := range rec.Starts {
		var size int64
		if rec.remote != nil {
			size = rec.remote[i].Metadata.Size
		} else {
			size = rec.local[i].SizeBytes
		}
		if size <= 0 || size > math.MaxInt64-total {
			return 0
		}
		total += size
	}
	return total
}

type recordingCue struct {
	Href        string     `json:"href"`
	Quote       string     `json:"quote"`
	Start       int        `json:"start_offset"`
	End         int        `json:"end_offset"`
	Begin       int64      `json:"start_ms"`
	Finish      int64      `json:"end_ms"`
	Progression float64    `json:"progression"`
	Words       [][4]int64 `json:"words,omitempty"`
}

func audioMS(seconds float64) int64 { return int64(math.Round(seconds * 1000)) }

func (s *Server) recording(ctx context.Context, user string, book store.CatalogBook, source string, track bool) *recording {
	rec := &recording{Source: source}
	var raw []byte
	var shelf *store.AudiobookLink
	var chapters []m4b.Chapter
	var revision, snapshotRevision string
	switch source {
	case "local":
		link, ab, err := s.St.BookAudiobookByBookID(ctx, user, book.ID)
		if err != nil || ab.Status != store.BookActive || (link.State != store.BookAudiobookActive && link.State != store.BookAudiobookUnmapped) ||
			link.EditionSHA != book.ContentSHA256 || link.AudiobookSHA != ab.ContentSHA256 || link.MappingKey != audiomap.CatalogMappingKey(book, ab) {
			return nil
		}
		rec.local, err = content.RecordingFiles(ab)
		if err != nil {
			return nil
		}
		rec.Title, rec.Duration, rec.Revision = ab.Title, audioMS(ab.DurationSeconds), ab.ContentSHA256
		_ = json.Unmarshal(ab.ChaptersJSON, &chapters)
		if ab.Split() && len(chapters) != len(rec.local) {
			return nil
		}
		if link.State == store.BookAudiobookActive {
			raw = link.MappingJSON
		}
	case "audiobookshelf":
		rec.shelf = s.Audiobookshelf.Current()
		if rec.shelf == nil || !rec.shelf.Cfg.Enabled {
			return nil
		}
		row, err := rec.shelf.PlaybackItem(ctx, user, book.ID)
		if err != nil || row == nil || row.Link == nil || row.AudioMissing {
			return nil
		}
		link, item := row.Link, row.Item
		if (link.State != store.AudiobookLinkActive && link.State != store.AudiobookLinkNeedsMapping) || link.ItemID != item.ID || link.BookID != book.ID ||
			link.EditionSHA != book.ContentSHA256 || link.MappingKey != audiobookshelf.ChaptersKey(book.ContentSHA256, item.Chapters, item.Duration, link.ConfirmedLinear) {
			return nil
		}
		rec.remote = item.PlaybackFiles()
		if len(rec.remote) == 0 {
			return nil
		}
		rec.Title, rec.Duration, rec.item = item.Title, audioMS(item.Duration), &item
		revision = item.RecordingRevision()
		linkRevision := func(generation, mappingKey string) string {
			fields := []string{user, link.PeerIdentity, generation, item.ID, mappingKey, revision}
			return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
		}
		rec.Revision = linkRevision(link.RecordingGeneration, link.RecordingMappingKey)
		snapshotRevision = linkRevision(link.Generation, link.MappingKey)
		chapters = item.Chapters
		if link.State == store.AudiobookLinkActive {
			shelf = link
		}
	default:
		return nil
	}
	if rec.Duration <= 0 || rec.Revision == "" {
		return nil
	}
	rec.Chapters = []int64{}
	for _, ch := range chapters {
		rec.Chapters = append(rec.Chapters, audioMS(ch.Start))
	}
	rec.Starts = []int64{0}
	if len(rec.local) > 1 {
		rec.Starts = rec.Chapters
	}
	if len(rec.remote) > 1 {
		elapsed := 0.0
		for i, f := range rec.remote {
			if i > 0 {
				rec.Starts = append(rec.Starts, audioMS(elapsed))
			}
			elapsed += f.Duration
		}
	}
	// Playback URLs and the transcript cache must expire on every
	// link edit, even when the downloaded audio stays the same.
	pinned := *rec
	if rec.remote != nil {
		pinned.Revision = snapshotRevision
	}
	h := sha256.New()
	_ = json.NewEncoder(h).Encode([]any{1, book.ContentSHA256, pinned})
	var key [sha256.Size]byte
	if shelf != nil {
		key = [sha256.Size]byte(h.Sum(nil))
		if cached := s.shelfPlayback.Load(); cached != nil && cached.key == key && (track || cached.rec.Normalization == 1) {
			hit := cached.rec
			hit.item, hit.remote, hit.shelf = rec.item, rec.remote, rec.shelf
			return &hit
		}
		link, err := rec.shelf.Store.AudiobookLinkByItem(ctx, user, shelf.PeerIdentity, shelf.ItemID)
		if err != nil || link.Generation != shelf.Generation {
			return nil
		}
		raw = link.Mapping
	}
	h.Write(raw)
	rec.Snapshot = fmt.Sprintf("%x", h.Sum(nil))
	var m audiomap.Mapping
	if !track && len(raw) > 0 && json.Unmarshal(raw, &m) == nil && m.Transcribed && m.Normalization == 1 && m.RecordingRevision == revision {
		if len(rec.Starts) > 1 {
			if len(m.TrackStarts) != len(rec.Starts) {
				m.Segments = nil
			} else {
				rec.Starts, rec.Duration = m.TrackStarts, audioMS(m.Duration)
				if source == "local" || len(rec.Chapters) == 0 {
					rec.Chapters = m.TrackStarts
				}
			}
		}
		rec.cues = verifiedCues(m, rec.Duration)
		if len(rec.cues) > 0 {
			rec.Normalization = 1
			rec.mapping = m
		}
	}
	for i, start := range rec.Starts {
		if (i == 0 && start != 0) || (i > 0 && start <= rec.Starts[i-1]) || start >= rec.Duration {
			return nil
		}
	}
	// A cold range needs only the snapshot. Limit retained decoded data
	// for unusually large transcripts while still caching their range checks.
	if shelf != nil {
		entry := &cachedShelfRecording{key: key, rec: *rec}
		entry.rec.shelf = nil
		if len(raw) > 16<<20 {
			entry.rec.mapping, entry.rec.cues, entry.rec.Normalization = audiomap.Mapping{}, nil, 0
		}
		s.shelfPlayback.Store(entry)
	}
	return rec
}

func verifiedCues(m audiomap.Mapping, duration int64) []recordingCue {
	resources := make(map[string]audiomap.Resource, len(m.Resources))
	for _, res := range m.Resources {
		resources[res.Href] = res
	}
	cues := make([]recordingCue, 0, len(m.Segments))
	for _, seg := range m.Segments {
		res := resources[seg.Href]
		begin, finish := audioMS(seg.AudioStart), audioMS(seg.AudioEnd)
		if begin < 0 || finish <= begin || finish > duration || seg.Approx || seg.EndOffset <= seg.StartOffset || seg.Quote == "" || res.End <= res.Start {
			return nil
		}
		cues = append(cues, recordingCue{Href: seg.Href, Quote: seg.Quote, Start: seg.StartOffset, End: seg.EndOffset, Begin: begin, Finish: finish, Progression: (seg.BookStart - res.Start) / (res.End - res.Start), Words: seg.Words})
	}
	return cues
}

// HandleRecordings rechecks grants and recording identity on every map and range read.
func (s *Server) HandleRecordings(w http.ResponseWriter, r *http.Request) {
	tok, ok := auth.TokenFrom(r)
	if !ok {
		writeError(w, 401, "authentication required")
		return
	}
	ctx := r.Context()
	book, err := s.St.CatalogBookByID(ctx, tok.UserID, r.PathValue("id"))
	if err != nil || book.Status != store.BookActive || book.ContentSHA256 == "" {
		writeError(w, 404, "book unavailable")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	source := r.PathValue("source")
	if source == "" {
		recordings := []listedRecording{}
		for _, kind := range []string{"local", "audiobookshelf"} {
			if rec := s.recording(ctx, tok.UserID, book, kind, false); rec != nil {
				recordings = append(recordings, listedRecording{*rec, rec.audioSize()})
			}
		}
		writeJSON(w, 200, map[string]any{"edition_sha256": book.ContentSHA256, "recordings": recordings})
		return
	}
	rec := s.recording(ctx, tok.UserID, book, source, r.PathValue("track") != "")
	if rec == nil || rec.Snapshot != r.PathValue("snapshot") {
		writeError(w, 404, "recording unavailable")
		return
	}
	if r.PathValue("track") == "" {
		if len(rec.cues) == 0 {
			writeError(w, 404, "no verified transcript")
			return
		}
		writeJSON(w, 200, rec.cues)
		return
	}
	i, err := strconv.Atoi(r.PathValue("track"))
	if err != nil || i < 0 || i >= len(rec.Starts) {
		writeError(w, 400, "invalid audio track")
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if rec.remote != nil {
		s.serveShelfTrack(w, r, rec, i)
		return
	}
	af, ok := s.Files.(AudiobookFiles)
	if !ok {
		writeError(w, 503, "content storage unavailable")
		return
	}
	file := rec.local[i]
	opened, _, err := af.OpenAudiobook(ctx, file)
	if err != nil {
		writeDownloadError(w, err)
		return
	}
	defer opened.Close()
	w.Header().Set("Content-Type", recordingType(file.RelativePath))
	w.Header().Set("ETag", strconv.Quote(file.ContentSHA256))
	http.ServeContent(&catalogErrorWriter{ResponseWriter: w}, r, "", file.UpdatedAt.UTC(), opened)
}

func (s *Server) serveShelfTrack(w http.ResponseWriter, r *http.Request, rec *recording, i int) {
	f := rec.remote[i]
	// A recording snapshot cannot validate an If-Range for the file bytes.
	byteRange := r.Header.Get("Range")
	if r.Header.Get("If-Range") != "" {
		byteRange = ""
	}
	resp, err := rec.shelf.Client.OpenAudio(r.Context(), rec.item.ID, f.Ino, byteRange)
	if err != nil {
		writeError(w, 502, "audio unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 416 {
		w.Header().Set("Content-Range", resp.Header.Get("Content-Range"))
		writeError(w, 416, "invalid audio range")
		return
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		writeError(w, 502, "audio unavailable")
		return
	}
	for _, name := range []string{"Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(name); v != "" {
			w.Header().Set(name, v)
		}
	}
	w.Header().Set("Content-Type", recordingType(f.Metadata.Path))
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}

func recordingType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3":
		return "audio/mpeg"
	case ".ogg", ".opus":
		return "audio/ogg"
	default:
		return "audio/mp4"
	}
}
