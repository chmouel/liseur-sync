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
	"golang.org/x/text/language"
)

type translationStore struct {
	ctx        context.Context
	dir        string
	locks      [64]sync.Mutex
	submitting sync.Map
}
type edition struct {
	User      string   `json:"user,omitempty"`
	Book      string   `json:"book,omitempty"`
	Server    string   `json:"server,omitempty"`
	Source    string   `json:"source"`
	Revision  string   `json:"revision,omitempty"`
	Languages []string `json:"languages,omitempty"`
	Job       string   `json:"job,omitempty"`
	Target    string   `json:"target,omitempty"`
	State     string   `json:"state,omitempty"`
	Progress  *float64 `json:"progress,omitempty"`
}

func (e edition) key() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(e.User+"\x00"+e.Book+"\x00"+e.Source)))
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
	return json.Unmarshal(data, e)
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
		if err == nil && json.Unmarshal(data, &e) == nil && e.Job != "" && entry.Name() == e.key()+".json" {
			go s.watchTranslation(e)
		}
	}
}

func (s *Server) translationAdmin(ctx context.Context, user string) bool {
	u, err := s.St.UserByID(ctx, user)
	return err == nil && u.Enabled() && u.IsAdmin
}

func (s *Server) handleTranslations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t := s.translations
	if t == nil || s.Files == nil {
		writeError(w, 404, "translations unavailable")
		return
	}
	user := readerID(r)
	b, err := s.St.CatalogBookByID(ctx, user, r.PathValue("id"))
	if err != nil || b.Status != store.BookActive || b.MediaType != "application/epub+zip" {
		writeError(w, 404, "book unavailable")
		return
	}
	e := edition{User: user, Book: b.ID, Source: b.ContentSHA256}
	if r.Method == http.MethodPost {
		if _, loaded := t.submitting.LoadOrStore(e.key(), true); loaded {
			writeError(w, 409, "translation in progress")
			return
		}
		defer t.submitting.Delete(e.key())
	}
	if r.Method == http.MethodDelete {
		defer t.lock(e)()
	}
	if err := t.load(&e); err != nil {
		writeError(w, 500, "cannot load edition")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if strings.HasSuffix(r.URL.Path, "/download") {
		if e.Revision == "" {
			writeError(w, 404, "no translation")
			return
		}
		f, err := os.Open(t.file(e))
		if err != nil {
			writeError(w, 503, "translation unavailable")
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/epub+zip")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", contentDisposition(downloadFilename(b)))
		w.Header().Set("ETag", `"`+e.Revision+`"`)
		http.ServeContent(w, r, "book.epub", time.Time{}, f)
		return
	}
	tok, _ := auth.TokenFrom(r)
	admin := tok.Scopes.Allows(store.ScopeLibraryManage) && tok.Scopes.Allows(store.ScopeLibraryRead) && s.translationAdmin(ctx, user)
	if r.Method == http.MethodDelete {
		if !admin || e.Job == "" || r.PathValue("job") != e.Job {
			writeError(w, 404, "job not found")
			return
		}
		e.State = "cancelling"
		if t.save(e) != nil {
			writeError(w, 500, "cannot cancel")
			return
		}
		writeJSON(w, 202, map[string]string{"state": e.State})
		return
	}
	var server narrate.Server
	if admin && s.Cfg.Narrate.Enabled && e.Job == "" {
		server, _ = narrate.Discover(ctx, s.Cfg.Narrate, s.St)
	}
	if r.Method == http.MethodGet {
		e.Server = ""
		e.User = ""
		e.Book = ""
		writeJSON(w, 200, struct {
			edition
			Available bool `json:"available"`
		}{e, server.Health.Multilingual})
		return
	}
	if !admin {
		writeError(w, 403, "administrator required")
		return
	}
	if e.Job != "" {
		writeError(w, 409, "translation in progress")
		return
	}
	if !server.Health.Multilingual {
		writeError(w, 503, "translation unavailable")
		return
	}
	var input struct{ Language, Quality, Source string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		writeError(w, 400, "invalid translation")
		return
	}
	tag, err := language.Parse(input.Language)
	if input.Quality == "" {
		input.Quality = "literary"
	}
	if err != nil || tag == language.Und || !slices.Contains([]string{"fast", "standard", "literary"}, input.Quality) {
		writeError(w, 400, "invalid language or quality")
		return
	}
	if input.Source != e.Source || slices.Contains(e.Languages, tag.String()) {
		writeError(w, 409, "source changed or language already present")
		return
	}
	if err := os.MkdirAll(t.dir, 0700); err != nil {
		writeError(w, 503, "edition storage unavailable")
		return
	}
	f, err := s.translationSource(ctx, b, e)
	if err != nil {
		writeError(w, 409, "source unavailable or changed")
		return
	}
	defer f.Close()
	job, err := server.Translate(ctx, f, tag.String(), input.Quality)
	if err != nil {
		writeError(w, 502, "translation submission failed")
		return
	}
	e.Job = job.ID
	e.Target = tag.String()
	e.Server = server.URL
	e.State = "queued"
	e.Progress = nil
	if err := t.save(e); err != nil {
		_ = server.Control(t.ctx, e.Job, "pause")
		writeError(w, 500, "cannot save job")
		return
	}
	go s.watchTranslation(e)
	writeJSON(w, 202, map[string]string{"job": job.ID})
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
		if t.load(&latest) != nil || latest.Job != start.Job || (latest.State == "cancelling" && e.State != "cancelled") {
			return false
		}
		return t.save(e) == nil
	}
	finish := func(state string) bool { e.State = state; e.Job = ""; e.Progress = nil; return save() }
	if !s.Cfg.Narrate.Enabled || !slices.Contains(s.Cfg.Narrate.Endpoints(), e.Server) {
		return finish("failed")
	}
	token, err := s.St.NarrateToken(ctx, e.Server)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return false
	}
	server := narrate.Server{URL: e.Server, Token: token}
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
	b, err := s.St.CatalogBookByID(ctx, e.User, e.Book)
	if err != nil || b.Status != store.BookActive || b.ContentSHA256 != e.Source || !s.translationAdmin(ctx, e.User) {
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
		return true
	case "failed", "mismatch", "paused":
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
	defer os.Remove(f.Name())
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
	defer c.Close()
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
		file.Close()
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
