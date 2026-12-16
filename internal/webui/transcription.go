package webui

import (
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
	Message, Percent string
	Owner            string
}

// Persist only the identity needed to resume polling, never the books or credentials.
type pendingTranscript struct {
	User, Book, Provider, Generation string
	Revision, URL, ID                string
	Cleanup                          bool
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
	v.Owner = p.User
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
	if v.Owner != user && !v.Running {
		v = generationView{}
	}
	v.Enabled = s.jobs.available || v.Running
	return v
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
	source, path := r.FormValue("source"), r.FormValue("path")
	if mapping := r.FormValue("mapping"); p.Provider == "audiobookshelf" && source == "file" && mapping != "" {
		i, err := strconv.Atoi(mapping)
		if err != nil || i < 0 || i >= len(s.Cfg.Transcribe.Paths) || !content.SafeRelativePath(path) {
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
		jobs.views[p.key()] = generationView{Owner: p.User, Running: true, Message: "Preparing transcription…"}
		go s.submitTranscript(p, t, source, path)
	}
	jobs.mu.Unlock()
	redirectRel(w, "../"+url.PathEscape(p.Book)+"?tab="+p.Provider+"#audiobook", http.StatusSeeOther)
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
	_ = generationStatus(bookPagePrefix(id), id, provider, view).Render(r.Context(), w)
}

func (s *Server) recording(ctx context.Context, t transcriptTarget, source, path string) (io.ReadCloser, error) {
	if t.remote == nil {
		f, _, err := content.NewFiles(s.St).OpenAudiobook(ctx, t.audio)
		if err != nil {
			return nil, errors.New("cannot open the paired M4B")
		}
		return f, nil
	}
	if len(t.item.AudioFiles) != 1 {
		return nil, errors.New("choose an Audiobookshelf recording with one M4B file")
	}
	track := t.item.AudioFiles[0]
	if !strings.EqualFold(filepath.Ext(track.Metadata.Path), ".m4b") {
		return nil, errors.New("transcription requires a single M4B recording")
	}
	if source != "stream" {
		manual := source == "file"
		if !manual {
			path = track.Metadata.Path
		}
		root, rel := s.Cfg.Transcribe.ResolveAudio(path, manual)
		if manual && t.admin && filepath.IsAbs(path) {
			root, rel = filepath.Split(path)
		}
		if root != "" {
			if f, err := content.OpenMappedAudio(root, rel, track.Metadata.Size); err == nil {
				return f, nil
			}
		}
		if manual {
			return nil, errors.New("cannot open this M4B, check the path, folder mapping and file size")
		}
	}
	return audiobookshelf.NewClient(s.Cfg.Audiobookshelf).StreamAudio(ctx, t.item.ID, track.Ino)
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
		audio, err := s.recording(ctx, t, source, path)
		if err != nil {
			return "", "", err
		}
		defer audio.Close()
		jobs.update(p, generationView{Running: true, Message: "Sending files…"})
		job, err := server.Submit(ctx, epub, audio)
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
	v := generationView{Running: true}
	switch {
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
			var msg string
			switch {
			case errors.Is(err, transcribe.ErrGone):
				msg = err.Error()
			case err != nil:
				jobs.update(p, generationView{Running: true, Message: "Waiting for transcription server…"})
			case job.State == "failed":
				msg = "Transcription failed. Check the model and recording."
			case job.State == "mismatch":
				msg = "The recording does not match the book."
			case job.State == "done":
				jobs.update(p, generationView{Running: true, Message: "Importing transcript…"})
				msg, err = s.collectTranscript(ctx, p, server)
				if err != nil {
					jobs.update(p, generationView{Running: true, Message: "Waiting to retrieve the transcript…"})
				}
			default:
				jobs.update(p, describeJob(job))
			}
			if msg != "" && jobs.ctx.Err() == nil {
				jobs.update(p, generationView{Message: msg})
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
