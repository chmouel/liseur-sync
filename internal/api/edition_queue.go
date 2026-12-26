package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/google/uuid"
	"golang.org/x/text/language"
)

func (s *Server) editionBook(ctx context.Context, user, id string) (store.CatalogBook, bool) {
	if s.translations == nil || s.Files == nil {
		return store.CatalogBook{}, false
	}
	// Background jobs outlive the session that started them.
	reader, err := s.St.UserByID(ctx, user)
	if err != nil || !reader.Enabled() {
		return store.CatalogBook{}, false
	}
	b, err := s.St.CatalogBookByID(ctx, user, id)
	return b, err == nil && b.Status == store.BookActive && b.MediaType == "application/epub+zip"
}

// BookEdition serves both the browser session and the native client. The
// native client additionally checks its token scopes before allowing changes.
func (s *Server) BookEdition(ctx context.Context, user, id string, checkAvailability bool) (narrate.Edition, bool, error) {
	b, ok := s.editionBook(ctx, user, id)
	if !ok {
		return narrate.Edition{}, false, store.ErrNotFound
	}
	e := newEdition(b)
	if err := s.translations.load(&e); err != nil {
		return narrate.Edition{}, false, err
	}
	if len(e.Languages) > 1 && e.Revision != "" {
		lang, err := s.St.ReadingLanguage(ctx, user, id)
		if err != nil {
			return narrate.Edition{}, false, err
		}
		e.ReadingLanguage = e.Languages[0]
		if slices.Contains(e.Languages, lang) {
			e.ReadingLanguage = lang
		}
	}
	available := checkAvailability && s.Narration.Backend != nil && s.Narration.CanGenerate()
	for _, q := range e.Pending {
		e.Queue = append(e.Queue, q.Translation)
	}
	return e.Edition, available, nil
}

func (s *Server) ServeEditionDownload(w http.ResponseWriter, r *http.Request, user, id string) {
	b, ok := s.editionBook(r.Context(), user, id)
	if !ok {
		writeError(w, 404, "book unavailable")
		return
	}
	e := newEdition(b)
	t := s.translations
	unlock := t.lock(e)
	if t.load(&e) != nil || e.Revision == "" {
		unlock()
		writeError(w, 404, "no translation")
		return
	}
	f, err := os.Open(t.file(e))
	unlock()
	if err != nil {
		writeError(w, 503, "translation unavailable")
		return
	}
	defer f.Close()
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/epub+zip")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", contentDisposition(downloadFilename(b)))
	w.Header().Set("ETag", `"`+e.Revision+`"`)
	http.ServeContent(w, r, "book.epub", time.Time{}, f)
}

func newEdition(b store.CatalogBook) edition {
	return edition{Book: b.ID, Edition: narrate.Edition{Source: b.ContentSHA256}}
}

// Version changes on queue edits and job transitions, never on a progress
// tick. A stale browser form cannot approve a different job or queue.
func (s *Server) ChangeEdition(ctx context.Context, user, id string, c narrate.EditionChange) (string, int, error) {
	b, ok := s.editionBook(ctx, user, id)
	if !ok {
		return "", 404, errors.New("book unavailable")
	}
	e := newEdition(b)
	if c.Action == "read" {
		if err := s.translations.load(&e); err != nil {
			return "", 500, errors.New("cannot load languages")
		}
		if len(c.Languages) != 1 || e.Revision == "" || !slices.Contains(e.Languages, c.Languages[0]) {
			return "", 400, errors.New("reading language unavailable")
		}
		if err := s.St.SetReadingLanguage(ctx, user, id, c.Languages[0]); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return "", 404, errors.New("book unavailable")
			}
			return "", 500, errors.New("cannot save reading language")
		}
		return "", 204, nil
	}
	if code, err := s.editQueue(ctx, user, &e, c); err != nil {
		return "", code, err
	}
	if e.State == "submitting" {
		return s.submitEdition(e)
	}
	return e.Job, 202, nil
}

func (s *Server) editQueue(ctx context.Context, user string, e *edition, c narrate.EditionChange) (int, error) {
	t := s.translations
	defer t.lock(*e)()
	if err := t.load(e); err != nil {
		return 500, errors.New("cannot load translation")
	}
	if c.Action != "start" && c.Action != "cancel" && (c.Source != e.Source || c.Version != e.Version) {
		return 409, errors.New("the language list changed, please check it again")
	}
	if e.State == "submitting" {
		return 409, errors.New("translation submission in progress")
	}
	paused := e.State == "failed" || e.State == "cancelled"
	switch c.Action {
	case "cancel":
		if e.Job == "" || e.Job != c.Job {
			return 404, errors.New("job not found")
		}
		e.State = "cancelling"
	case "remove":
		if len(c.Languages) != 1 {
			return 400, errors.New("choose one queued language")
		}
		i := slices.IndexFunc(e.Pending, func(q queuedTranslation) bool { return q.Language == c.Languages[0] })
		if i < 0 {
			return 409, errors.New("language no longer queued")
		}
		e.Pending = slices.Delete(e.Pending, i, i+1)
	case "clear":
		if !paused {
			return 409, errors.New("queue is not paused")
		}
		e.Pending = nil
		e.ResumeJob = ""
		e.State, e.Target, e.Quality = "", "", ""
	case "skip":
		if !paused || len(e.Pending) == 0 {
			return 409, errors.New("no paused queue")
		}
		e.promote()
	case "start", "add", "retry":
		if c.Source != e.Source || e.State == "cancelling" || (c.Action == "start" && (e.Job != "" || len(e.Pending) > 0)) || (c.Action == "add" && paused) {
			return 409, errors.New("source or queue changed")
		}
		if c.Action == "retry" && (!paused || len(c.Languages) != 1 || c.Languages[0] != e.Target) {
			return 409, errors.New("translation changed")
		}
		if len(c.Languages) == 0 || !slices.Contains([]string{"fast", "standard", "literary"}, c.Quality) {
			return 400, errors.New("choose a language and translation quality")
		}
		langs := e.Languages
		if len(langs) == 0 {
			rel, err := s.St.CatalogBookRelationsForBooks(ctx, user, []string{e.Book})
			if err != nil {
				return 503, errors.New("cannot check original language")
			}
			if original := rel.Languages[e.Book]; len(original) > 0 {
				langs = []string{original[0]}
			}
		}
		seen := map[string]bool{}
		if len(langs) == 0 {
			seen[""] = true
		}
		for _, l := range langs {
			seen[language.Make(l).String()] = true
		}
		if e.Job != "" {
			seen[e.Target] = true
		}
		for _, q := range e.Pending {
			seen[q.Language] = true
		}
		if len(seen)+len(c.Languages) > 32 {
			return 400, errors.New("an EPUB can contain up to 32 languages")
		}
		var jobs []queuedTranslation
		for _, l := range c.Languages {
			tag, err := language.Parse(l)
			if err != nil || tag == language.Und || len(l) > 63 {
				return 400, errors.New("invalid language")
			}
			if seen[tag.String()] {
				return 409, errors.New("language already included or queued")
			}
			seen[tag.String()] = true
			jobs = append(jobs, queuedTranslation{Translation: narrate.Translation{Language: tag.String(), Quality: c.Quality}, User: user})
		}
		if c.Action == "retry" && e.ResumeJob != "" && e.Quality == c.Quality {
			e.User, e.State = user, "submitting"
			break
		}
		if c.Action == "retry" {
			e.Pending = append(jobs, e.Pending...)
		} else {
			e.Pending = append(e.Pending, jobs...)
		}
		if e.Job == "" {
			e.promote()
		}
	default:
		return 400, errors.New("unknown translation action")
	}
	e.Version = uuid.NewString()
	if err := os.MkdirAll(t.dir, 0700); err != nil || t.save(*e) != nil {
		return 503, errors.New("cannot save translation")
	}
	return 202, nil
}

func (e *edition) promote() {
	q := e.Pending[0]
	e.Pending = e.Pending[1:]
	e.User, e.Target, e.Quality = q.User, q.Language, q.Quality
	e.State = "submitting"
	e.ResumeJob = ""
	e.Job, e.Server, e.Progress = "", "", nil
}

// Persist the reservation before sending any text. A crash during the
// request leaves an ambiguous result, which must never be resubmitted.
func (s *Server) submitEdition(e edition) (string, int, error) {
	t := s.translations
	ctx, cancel := context.WithTimeout(t.ctx, 2*time.Minute)
	defer cancel()
	fail := func(code int, msg string) (string, int, error) {
		e.State = "failed"
		e.Version = uuid.NewString()
		if t.save(e) != nil {
			return "", 503, errors.New("cannot save translation")
		}
		return "", code, errors.New(msg)
	}
	b, ok := s.editionBook(ctx, e.User, e.Book)
	if !ok || b.ContentSHA256 != e.Source {
		return fail(409, "source or access changed")
	}
	server := s.Narration
	if server.Backend == nil || !server.CanGenerate() {
		return fail(503, "translation unavailable")
	}
	f, err := s.translationSource(ctx, b, e)
	if err != nil {
		return fail(409, "source unavailable or changed")
	}
	defer f.Close()
	// A retry can reuse paid steps until the engine expires the job.
	// Never submit a second job if the resume outcome is uncertain.
	if e.ResumeJob != "" && e.Server == server.URL {
		err = server.Control(ctx, e.ResumeJob, "resume")
		if err == nil {
			e.Job = e.ResumeJob
		} else if !errors.Is(err, narrate.ErrGone) {
			// A crash can leave a resumed job running before its ID is saved.
			current, checkErr := server.Status(ctx, e.ResumeJob)
			if checkErr != nil || (current.State != "queued" && current.State != "running" && current.State != "done") {
				return fail(502, "translation resume failed")
			}
			e.Job = e.ResumeJob
		}
	}
	if e.Job == "" {
		job, err := server.Translate(ctx, f, e.Target, e.Quality)
		if err != nil {
			return fail(502, "translation submission failed")
		}
		e.Job = job.ID
	}
	e.Server, e.State, e.ResumeJob = server.URL, "queued", ""
	e.Version = uuid.NewString()
	if err := t.save(e); err != nil {
		_ = server.Control(ctx, e.Job, "pause")
		return "", 500, errors.New("cannot save job")
	}
	go s.watchTranslation(e)
	return e.Job, 202, nil
}
