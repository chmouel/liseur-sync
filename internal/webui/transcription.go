package webui

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/transcribe"
)

type transcriptionJobs struct {
	ctx       context.Context
	dir       string
	mu        sync.Mutex
	available bool
	views     map[string]generationView
}

type generationView struct {
	Enabled, Running bool
	Tracks           int
	Message, Percent string
	State, Deadline  string
	job              pendingTranscript
}

// Persist only the identity needed to resume polling, never the books or credentials.
type pendingTranscript struct {
	User, Book, Provider, Generation string
	Revision, URL, ID                string
	Cleanup, Cancel                  bool
}

func (p pendingTranscript) key() string {
	if p.Provider == "local" {
		return "local/" + p.Book
	}
	return p.User + "/audiobookshelf/" + p.Book
}

func (t transcriptTarget) revision() string {
	identity := []any{t.local.AudiobookID, t.local.MappingKey, t.local.UpdatedAt}
	if t.remote != nil {
		identity = []any{t.remote.PeerIdentity, t.remote.Generation, t.remote.ItemID, t.remote.MappingKey, t.item.AudioFiles}
	}
	data, _ := json.Marshal(identity)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (s *Server) StartTranscription(ctx context.Context, cache string) error {
	if !s.Cfg.Transcribe.Enabled {
		return nil
	}
	jobs := &transcriptionJobs{ctx: ctx, dir: filepath.Join(cache, "transcribe"), views: make(map[string]generationView)}
	if err := os.MkdirAll(jobs.dir, 0700); err != nil {
		return err
	}
	s.jobs = jobs
	entries, err := os.ReadDir(jobs.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json.tmp") {
			_ = os.Remove(filepath.Join(jobs.dir, entry.Name()))
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(jobs.dir, entry.Name())
		raw, err := os.ReadFile(path)
		var p pendingTranscript
		if err != nil || json.Unmarshal(raw, &p) != nil || filepath.Base(path) != p.ID+".json" || !s.transcribeEndpoint(p.URL) {
			slog.Warn("skipping invalid or reconfigured transcription job")
			continue
		}
		if !p.Cleanup {
			jobs.update(p, generationView{Running: true, Message: "Checking transcription…"})
		}
		go s.pollTranscript(p)
	}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			_, err := transcribe.Discover(ctx, s.Cfg.Transcribe)
			jobs.mu.Lock()
			jobs.available = err == nil
			jobs.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return nil
}

func (s *Server) transcribeEndpoint(base string) bool {
	if s.Cfg.Transcribe.URL != "" {
		return base == strings.TrimRight(s.Cfg.Transcribe.URL, "/")
	}
	return base == "http://127.0.0.1:8765" || base == "http://liseur-transcribe:8765"
}

func (jobs *transcriptionJobs) save(p pendingTranscript) error {
	path := filepath.Join(jobs.dir, p.ID+".json")
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func (jobs *transcriptionJobs) update(p pendingTranscript, v generationView) {
	jobs.mu.Lock()
	defer jobs.mu.Unlock()
	v.job = p
	jobs.views[p.key()] = v
}

func (s *Server) generation(user, book, provider string) generationView {
	if s.jobs == nil {
		return generationView{}
	}
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	p := pendingTranscript{Book: book, User: user, Provider: provider}
	v := s.jobs.views[p.key()]
	if v.job.User != user {
		if !v.Running {
			v = generationView{}
		}
		v.job = pendingTranscript{}
	}
	v.Enabled = s.jobs.available || v.Running
	return v
}

// A stale form must never control a later job for the same recording.
func (v generationView) token() string {
	if v.job.ID == "" || v.State == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(v.job.ID)))
}

func (s *Server) controlTranscript(ctx context.Context, target pendingTranscript, token, action string) error {
	jobs := s.jobs
	jobs.mu.Lock()
	v := jobs.views[target.key()]
	p := v.job
	if token == "" || v.token() != token || p.User != target.User || p.Generation != target.Generation ||
		(action != "cancel" && p.Revision != target.Revision) {
		jobs.mu.Unlock()
		return store.ErrConflict
	}
	if action == "cancel" {
		p.Cancel = true
		err := jobs.save(p)
		if err == nil {
			jobs.views[p.key()] = generationView{job: p, Running: true, Message: "Cancelling transcription…"}
		}
		jobs.mu.Unlock()
		return err
	}
	jobs.mu.Unlock()
	switch {
	case action == "pause" && (v.State == "running" || v.State == "queued"),
		action == "resume" && (v.State == "paused" || v.State == "failed"):
		server := transcribe.Server{URL: p.URL}
		return server.Control(ctx, p.ID, action)
	default:
		return store.ErrConflict
	}
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if s.jobs == nil || !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	p := pendingTranscript{User: u.ID, Book: r.PathValue("id"), Provider: r.FormValue("provider"), Generation: r.FormValue("generation")}
	t, err := s.transcriptTarget(r.Context(), u, isAdmin(r), p.Book, p.Provider, p.Generation)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	p.Revision = t.revision()
	back := "../" + url.PathEscape(p.Book) + "?tab=" + p.Provider + "#audiobook"
	if action := r.FormValue("action"); action != "" {
		if err := s.controlTranscript(r.Context(), p, r.FormValue("job"), action); err != nil {
			if errors.Is(err, store.ErrConflict) {
				s.uploadDone(w, r, back, "", "The transcription has changed. Check its current status.")
			} else {
				s.uploadDone(w, r, back, "", "Could not update transcription. Try again.")
			}
			return
		}
		redirectRel(w, back, http.StatusSeeOther)
		return
	}
	source, path := r.FormValue("source"), r.FormValue("path")
	if mapping := r.FormValue("mapping"); p.Provider == "audiobookshelf" && source == "file" && mapping != "" {
		i, err := strconv.Atoi(mapping)
		if err != nil || i < 0 || i >= len(s.Cfg.Transcribe.Paths) || (path != "." && !content.SafeRelativePath(path)) {
			http.Error(w, "Invalid recording path", http.StatusBadRequest)
			return
		}
		path = filepath.Join(s.Cfg.Transcribe.Paths[i].To, path)
	} else {
		path = strings.TrimSpace(path)
	}
	jobs := s.jobs
	jobs.mu.Lock()
	if !jobs.views[p.key()].Running {
		jobs.views[p.key()] = generationView{job: p, Running: true, Message: "Preparing transcription…"}
		go s.submitTranscript(p, t, source, path)
	}
	jobs.mu.Unlock()
	redirectRel(w, back, http.StatusSeeOther)
}

func (s *Server) handleGenerationStatus(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	id, provider := r.PathValue("id"), r.URL.Query().Get("provider")
	book, err := s.St.CatalogBookByID(r.Context(), u.ID, id)
	if err != nil || !bookReadable(book) {
		http.NotFound(w, r)
		return
	}
	if provider == "local" {
		_, ab, e := s.St.BookAudiobookByBookID(r.Context(), u.ID, id)
		if e != nil || s.checkLocalMapping(r.Context(), u.ID, book, ab, isAdmin(r)) != nil {
			http.NotFound(w, r)
			return
		}
	} else if provider != "audiobookshelf" || !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	view := s.generation(u.ID, id, provider)
	if !view.Running {
		w.Header().Set("HX-Refresh", "true")
		return
	}
	fragmentHTML(w)
	_ = generationStatus(bookPagePrefix(id), csrfFor(a), id, provider, view).Render(r.Context(), w)
}

func playbackFiles(item audiobookshelf.Item) []audiobookshelf.AudioFile {
	var files []audiobookshelf.AudioFile
	for _, f := range item.AudioFiles {
		if !f.Exclude {
			files = append(files, f)
		}
	}
	slices.SortStableFunc(files, func(a, b audiobookshelf.AudioFile) int {
		return cmp.Compare(a.Index, b.Index)
	})
	return files
}

func (s *Server) recording(ctx context.Context, t transcriptTarget, source, path string) ([]transcribe.Track, error) {
	if t.remote == nil {
		files, err := content.RecordingFiles(t.audio)
		if err != nil {
			return nil, errors.New("invalid local recording")
		}
		storage := content.NewFiles(s.St)
		tracks := make([]transcribe.Track, 0, len(files))
		for _, file := range files {
			track := transcribe.Track{
				Ext: strings.ToLower(filepath.Ext(file.RelativePath)),
				Open: func(ctx context.Context) (io.ReadCloser, error) {
					f, _, err := storage.OpenAudiobook(ctx, file)
					if err != nil {
						return nil, errors.New("cannot open the paired recording")
					}
					return f, nil
				},
			}
			if t.audio.Split() {
				f, _, err := storage.OpenAudiobook(ctx, file)
				if err != nil {
					return nil, errors.New("cannot open the paired recording")
				}
				track.Path = f.Name()
				f.Close()
			}
			tracks = append(tracks, track)
		}
		return tracks, nil
	}
	files := playbackFiles(t.item)
	m4b := len(files) == 1 && strings.EqualFold(filepath.Ext(files[0].Metadata.Path), ".m4b")
	var paths []string
	if !m4b {
		paths = trackPaths(files)
		if len(paths) == 0 {
			return nil, errors.New("choose one M4B or a recording with distinct MP3, OGG or Opus tracks")
		}
	}
	manual := source == "file"
	var folder, subdir string
	if manual {
		path = filepath.Clean(path)
		if !filepath.IsAbs(path) {
			return nil, errors.New("choose an absolute recording path")
		}
		if m4b {
			if !strings.EqualFold(filepath.Ext(path), ".m4b") {
				return nil, errors.New("choose an M4B file")
			}
			paths = []string{filepath.Base(path)}
			path = filepath.Dir(path)
		}
		folder, subdir = s.Cfg.Transcribe.ResolveAudio(path, true)
		if folder == "" && t.admin {
			folder = path
		}
	}
	client := audiobookshelf.NewClient(s.Cfg.Audiobookshelf)
	var tracks []transcribe.Track
	for i, file := range files {
		name := file.Metadata.Path
		track := transcribe.Track{Ext: strings.ToLower(filepath.Ext(name)), Open: func(ctx context.Context) (io.ReadCloser, error) {
			return client.StreamAudio(ctx, t.item.ID, file.Ino)
		}}
		if source != "stream" {
			var root, rel string
			if manual {
				root, rel = folder, filepath.Join(subdir, paths[i])
			} else {
				root, rel = s.Cfg.Transcribe.ResolveAudio(name, false)
			}
			local, ok := localTrack(root, rel, file.Metadata.Size)
			if ok {
				track = local
			} else if manual {
				return nil, errors.New("cannot open the recording, check the folder mapping, file names and sizes")
			}
		}
		tracks = append(tracks, track)
	}
	return tracks, nil
}

func localTrack(root, rel string, size int64) (transcribe.Track, bool) {
	if root == "" {
		return transcribe.Track{}, false
	}
	// Check the path before offering it to the shared socket. Reopen only
	// when uploading, so the number of open files stays bounded.
	f, err := content.OpenMappedAudio(root, rel, size)
	if err != nil {
		return transcribe.Track{}, false
	}
	f.Close()
	return transcribe.Track{
		Path: filepath.Join(root, rel),
		Ext:  strings.ToLower(filepath.Ext(rel)),
		Open: func(context.Context) (io.ReadCloser, error) {
			f, err := content.OpenMappedAudio(root, rel, size)
			if err != nil {
				return nil, errors.New("cannot reopen the recording")
			}
			return f, nil
		},
	}, true
}

func (s *Server) submitTranscript(p pendingTranscript, t transcriptTarget, source, path string) {
	jobs := s.jobs
	submit := func() (string, string, error) {
		ctx, cancel := context.WithTimeout(jobs.ctx, 6*time.Hour)
		defer cancel()
		server, err := transcribe.Discover(ctx, s.Cfg.Transcribe)
		if err != nil {
			return "", "", err
		}
		epub, _, err := content.NewFiles(s.St).OpenBook(ctx, t.book)
		if err != nil {
			return "", "", errors.New("cannot open the EPUB")
		}
		defer epub.Close()
		tracks, err := s.recording(ctx, t, source, path)
		if err != nil {
			return "", "", err
		}
		jobs.update(p, generationView{Running: true, Message: "Sending files…"})
		var job transcribe.Job
		if tracks[0].Ext == ".m4b" {
			audio, openErr := tracks[0].Open(ctx)
			if openErr != nil {
				return "", "", openErr
			}
			defer audio.Close()
			job, err = server.Submit(ctx, epub, audio)
		} else {
			job, err = server.SubmitTracks(ctx, epub, tracks)
		}
		return server.URL, job.ID, err
	}
	var err error
	p.URL, p.ID, err = submit()
	if err != nil {
		jobs.update(p, generationView{Message: err.Error()})
		return
	}
	if err := jobs.save(p); err != nil {
		slog.Warn("could not persist transcription job", "error", err)
	}
	s.pollTranscript(p)
}

func describeJob(j transcribe.Job) generationView {
	v := generationView{Running: true, State: j.State}
	if j.ExpiresAt > 0 && (j.State == "paused" || j.State == "failed") {
		v.Deadline = time.Unix(int64(j.ExpiresAt), 0).UTC().Format("2 Jan, 15:04 UTC")
	}
	switch {
	case j.State == "failed":
		v.Message = "Transcription failed"
	case j.State == "done":
		return generationView{Running: true, Message: "Importing transcript…"}
	case j.State == "mismatch":
		return generationView{Message: "The recording does not match the book."}
	case j.State == "queued":
		v.Message = "Transcription queued"
		if j.Position > 0 {
			v.Message += fmt.Sprintf(" · position %d", j.Position)
		}
	case j.State == "paused":
		v.Message = "Transcription paused"
	case j.State == "pausing":
		v.Message = "Pausing transcription…"
	case j.WaitReason != "":
		v.Message = "Transcription waiting · " + j.WaitReason
	case j.Stage == "checking":
		v.Message = "Checking recording…"
	case j.Stage == "aligning":
		v.Message = "Aligning passages…"
		return v
	case j.Stage == "transcribing":
		v.Message = "Transcribing audio"
		if j.ETA != nil && *j.ETA > 0 {
			v.Message += " · " + readingDuration(time.Duration(*j.ETA)*time.Second) + " remaining"
		}
	default:
		v.Message = "Preparing transcription…"
	}
	if j.Progress != nil && (j.Stage == "transcribing" || *j.Progress > 0) {
		v.Percent = fmt.Sprint(*j.Progress)
	}
	return v
}

func (s *Server) pollTranscript(p pendingTranscript) {
	jobs := s.jobs
	server := transcribe.Server{URL: p.URL}
	retrying := false
	for jobs.ctx.Err() == nil {
		ctx, cancel := context.WithTimeout(jobs.ctx, 5*time.Minute)
		var err error
		if p.Cleanup {
			err = server.Delete(ctx, p.ID)
			if err == nil || errors.Is(err, transcribe.ErrGone) {
				cancel()
				_ = os.Remove(filepath.Join(jobs.dir, p.ID+".json"))
				return
			}
		} else {
			var job transcribe.Job
			job, err = server.Status(ctx, p.ID)
			v := describeJob(job)
			if errors.Is(err, transcribe.ErrGone) {
				v = generationView{Message: "Transcription expired. Generate a new transcript."}
			} else if err != nil {
				v = generationView{Running: true, Message: "Waiting for transcription server…"}
			}

			// Claim a completed result before importing it. A cancellation
			// accepted during the status request takes priority.
			jobs.mu.Lock()
			p.Cancel = p.Cancel || jobs.views[p.key()].job.Cancel
			if p.Cancel {
				v = generationView{Running: true, Message: "Cancelling transcription…"}
			}
			v.job = p
			jobs.views[p.key()] = v
			jobs.mu.Unlock()

			var msg string
			switch {
			case p.Cancel && (job.State == "running" || job.State == "queued"):
				err = server.Control(ctx, p.ID, "pause")
			case p.Cancel && (errors.Is(err, transcribe.ErrGone) || (err == nil && job.State != "pausing")):
				msg = "Transcription cancelled."
			case !v.Running:
				msg = v.Message
			case !p.Cancel && job.State == "done":
				msg, err = s.collectTranscript(ctx, p, server)
				if err != nil {
					jobs.update(p, generationView{Running: true, Message: "Waiting to retrieve the transcript…"})
				}
			}
			if msg != "" && jobs.ctx.Err() == nil {
				if v.Running {
					jobs.update(p, generationView{Message: msg})
				}
				p.Cleanup = true
				if err := jobs.save(p); err != nil {
					slog.Warn("could not record transcription cleanup", "error", err)
				}
				cancel()
				continue
			}
		}
		cancel()
		delay := 3 * time.Second
		if err != nil && retrying {
			delay = 30 * time.Second
		}
		retrying = err != nil
		select {
		case <-jobs.ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (s *Server) collectTranscript(ctx context.Context, p pendingTranscript, server transcribe.Server) (string, error) {
	u, err := s.St.UserByID(ctx, p.User)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	if err != nil || u.DisabledAt != nil {
		return "Account unavailable.", nil
	}
	t, err := s.transcriptTarget(ctx, &u, u.IsAdmin, p.Book, p.Provider, p.Generation)
	var storageErr *transcriptStorageError
	if errors.Is(err, errShelfOffline) || errors.As(err, &storageErr) {
		return "", err
	}
	if err != nil || t.revision() != p.Revision {
		return "The pairing changed or is no longer available.", nil
	}
	result, err := server.Result(ctx, p.ID)
	if err != nil {
		return "", err
	}
	defer result.Close()
	n, err := s.importTranscript(ctx, t, io.LimitReader(result, 128<<20))
	if err != nil {
		var networkError net.Error
		if errors.As(err, &storageErr) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkError) || ctx.Err() != nil {
			return "", err
		}
		return err.Error(), nil
	}
	return fmt.Sprintf("Synced %d passages.", n), nil
}
