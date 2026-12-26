package api

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/google/uuid"
	"golang.org/x/text/language"
)

type translationStore struct {
	ctx   context.Context
	dir   string
	locks [64]sync.Mutex
}

// Keep the requester with each paid job so a later addition by a different
// reader cannot change whose access is checked when the job starts.
type queuedTranslation struct {
	narrate.Translation
	User string `json:"user"`
}

type edition struct {
	ResumeJob string              `json:"resume_job,omitempty"`
	Pending   []queuedTranslation `json:"pending,omitempty"`
	User      string              `json:"user,omitempty"`
	Book      string              `json:"book,omitempty"`
	Server    string              `json:"server,omitempty"`
	narrate.Edition
}

func (e edition) key() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(e.Book+"\x00"+e.Source)))
}
func (t *translationStore) lock(e edition) func() {
	key := sha256.Sum256([]byte(e.key()))
	l := &t.locks[int(key[0])%len(t.locks)]
	l.Lock()
	return l.Unlock
}
func (t *translationStore) path(e edition) string { return filepath.Join(t.dir, e.key()+".json") }
func (t *translationStore) file(e edition) string {
	return filepath.Join(t.dir, e.key()+"-"+e.Revision+".epub")
}
func (t *translationStore) save(e edition) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	path := t.path(e)
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
func (t *translationStore) load(e *edition) error {
	data, err := os.ReadFile(t.path(*e))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved edition
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}
	if saved.Book != e.Book || saved.Source != e.Source {
		return errors.New("invalid translation identity")
	}
	*e = saved
	return nil
}

func (s *Server) StartTranslations(ctx context.Context, dir string) {
	t := &translationStore{ctx: ctx, dir: dir}
	s.translations = t
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		var e edition
		if err == nil && json.Unmarshal(data, &e) == nil && entry.Name() == e.key()+".json" {
			if e.Job != "" {
				go s.watchTranslation(e)
			} else if e.State == "submitting" {
				e.State = "failed"
				e.Version = uuid.NewString()
				_ = t.save(e)
			}
		}
	}
}

func (s *Server) handleReadingLanguage(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Language string `json:"language"`
	}
	if !decodeSingleJSONBody(w, r, 1024, &input) {
		return
	}
	if input.Language == "" {
		writeError(w, 400, "choose a reading language")
		return
	}
	_, code, err := s.ChangeEdition(r.Context(), readerID(r), r.PathValue("id"), narrate.EditionChange{Action: "read", Languages: []string{input.Language}})
	if err != nil {
		writeError(w, code, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleTranslations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, id := readerID(r), r.PathValue("id")
	w.Header().Set("Cache-Control", "private, no-store")
	if strings.HasSuffix(r.URL.Path, "/download") {
		s.ServeEditionDownload(w, r, user, id)
		return
	}
	tok, _ := auth.TokenFrom(r)
	manage := tok.Scopes.Allows(store.ScopeLibraryManage) && tok.Scopes.Allows(store.ScopeLibraryRead)
	if r.Method == http.MethodGet {
		e, available, err := s.BookEdition(ctx, user, id, manage)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, 404, "book unavailable")
			return
		}
		if err != nil {
			writeError(w, 500, "cannot load translation")
			return
		}
		writeJSON(w, 200, struct {
			narrate.Edition
			Available bool `json:"available"`
		}{e, available && e.Job == "" && len(e.Queue) == 0 && e.State != "submitting"})
		return
	}
	if !manage {
		writeError(w, 403, "library-read and library-manage required")
		return
	}
	c := narrate.EditionChange{Action: "cancel", Job: r.PathValue("job")}
	if r.Method == http.MethodPost {
		var input struct{ Language, Quality, Source string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
			writeError(w, 400, "invalid translation")
			return
		}
		if input.Quality == "" {
			input.Quality = "literary"
		}
		c = narrate.EditionChange{Action: "start", Source: input.Source, Languages: []string{input.Language}, Quality: input.Quality}
	}
	job, code, err := s.ChangeEdition(ctx, user, id, c)
	if err != nil {
		writeError(w, code, err.Error())
		return
	}
	if c.Action == "cancel" {
		writeJSON(w, 202, map[string]string{"state": "cancelling"})
		return
	}
	writeJSON(w, 202, map[string]string{"job": job})
}

func (s *Server) translationSource(ctx context.Context, b store.CatalogBook, e edition) (*os.File, error) {
	f, _, err := s.Files.OpenBook(ctx, b)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	_, err = io.Copy(hash, f)
	if err != nil || fmt.Sprintf("%x", hash.Sum(nil)) != e.Source {
		f.Close()
		return nil, errors.New("source changed")
	}
	if e.Revision != "" {
		f.Close()
		return os.Open(s.translations.file(e))
	}
	if _, err = f.Seek(0, 0); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (s *Server) watchTranslation(e edition) {
	t := s.translations
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			if s.pollTranslation(e) {
				return
			}
		}
	}
}

func (s *Server) pollTranslation(start edition) bool {
	t := s.translations
	ctx, cancel := context.WithTimeout(t.ctx, 2*time.Minute)
	defer cancel()
	e := start
	if t.load(&e) != nil {
		return false
	}
	if e.Job != start.Job {
		return true
	}
	save := func() bool {
		defer t.lock(e)()
		latest := start
		if t.load(&latest) != nil || latest.Job != start.Job || (latest.State == "cancelling" && e.State != "cancelled" && e.State != "failed") {
			return false
		}
		// Appending or removing queued languages must survive an in-flight poll.
		e.Pending, e.Version = latest.Pending, latest.Version
		if e.Job == "" {
			e.Version = uuid.NewString()
			if e.State == "done" && len(e.Pending) > 0 {
				e.promote()
			}
		}
		return t.save(e) == nil
	}
	finish := func(state string) bool { e.State = state; e.Job = ""; e.Progress = nil; return save() }
	server := s.Narration
	if server.Backend == nil || server.URL != e.Server {
		return finish("failed")
	}
	job, err := server.Status(ctx, e.Job)
	if errors.Is(err, narrate.ErrGone) {
		if e.State == "cancelling" {
			return finish("cancelled")
		}
		return finish("failed")
	}
	if err != nil {
		return false
	}
	b, ok := s.editionBook(ctx, e.User, e.Book)
	if !ok || b.ContentSHA256 != e.Source {
		e.State = "cancelling"
	}
	if e.State == "cancelling" {
		if job.State == "running" || job.State == "queued" {
			_ = server.Control(ctx, e.Job, "pause")
			return false
		}
		if server.Delete(ctx, e.Job) != nil {
			return false
		}
		return finish("cancelled")
	}
	switch job.State {
	case "done":
		old := t.file(e)
		if err := s.importTranslation(ctx, b, server, &e); err != nil {
			if errors.Is(err, errBadTranslation) {
				return finish("failed")
			}
			return false
		}
		if !finish("done") {
			if old != t.file(e) {
				_ = os.Remove(t.file(e))
			}
			return false
		}
		if old != t.file(e) {
			_ = os.Remove(old)
		}
		_ = server.Delete(ctx, start.Job)
		if e.State == "submitting" {
			_, _, _ = s.submitEdition(e)
		}
		return true
	case "failed", "paused":
		e.ResumeJob = e.Job
		return finish("failed")
	case "mismatch":
		return finish("failed")
	default:
		e.State = job.State
		e.Progress = job.Progress
		_ = save()
		return false
	}
}

var errBadTranslation = errors.New("invalid translation")

func (s *Server) importTranslation(ctx context.Context, b store.CatalogBook, server narrate.Server, e *edition) error {
	t := s.translations
	src, err := s.translationSource(ctx, b, *e)
	if err != nil {
		return errBadTranslation
	}
	src.Close()
	body, err := server.Result(ctx, e.Job)
	if err != nil {
		return err
	}
	defer body.Close()
	f, err := os.CreateTemp(t.dir, "edition-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	defer f.Close()
	h := sha256.New()
	limit := s.Cfg.Content.MaxUploadBytes
	size, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, limit+1))
	if err != nil {
		return err
	}
	if size > limit {
		return errBadTranslation
	}
	valid, err := epub.Validate(ctx, f, size, s.Cfg.EPUBLimits())
	if err != nil || valid.Encrypted {
		return errBadTranslation
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return errBadTranslation
	}
	c, err := z.Open("META-INF/container.xml")
	if err != nil {
		return errBadTranslation
	}
	defer func() { _ = c.Close() }()
	var doc struct {
		Roots []struct {
			Language string `xml:"language,attr"`
			Path     string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if xml.NewDecoder(io.LimitReader(c, 1<<20)).Decode(&doc) != nil || len(doc.Roots) < 2 {
		return errBadTranslation
	}
	var langs []string
	for _, r := range doc.Roots {
		file, err := z.Open(r.Path)
		if err != nil {
			return errBadTranslation
		}
		_ = file.Close()
		tag, err := language.Parse(r.Language)
		if err != nil || tag == language.Und || slices.Contains(langs, tag.String()) {
			return errBadTranslation
		}
		langs = append(langs, tag.String())
	}
	if langs[len(langs)-1] != e.Target || (len(e.Languages) > 0 && !slices.Equal(langs[:len(langs)-1], e.Languages)) {
		return errBadTranslation
	}
	if err := f.Sync(); err != nil {
		return err
	}
	e.Languages = langs
	e.Revision = fmt.Sprintf("%x", h.Sum(nil))
	e.Progress = nil
	return os.Rename(f.Name(), t.file(*e))
}
