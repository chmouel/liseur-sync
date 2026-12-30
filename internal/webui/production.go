package webui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"github.com/chmouel/liseur-sync/internal/store"
)

type production struct {
	ID, User, Book, Source, Kind, Digest string
	Worker                               narrate.Worker
	RemoteID, State, Action, Message     string
	Preview, Cleanup, Manual             bool
	Created, Expires, Renewed            time.Time
	Provider, Generation, Recording      string
}

type productions struct {
	ctx    context.Context
	engine *narrate.Engine
	dir    string
	mu     sync.Mutex
	items  map[string]production
}

func (p *productions) store(v production) error {
	if err := narrate.SaveRecord(p.dir, v.ID, v); err != nil {
		return err
	}
	p.items[v.ID] = v
	return nil
}

func (s *Server) startProductions(ctx context.Context, cache string, e *narrate.Engine) error {
	p := &productions{ctx: ctx, dir: filepath.Join(cache, "productions"), engine: e, items: map[string]production{}}
	if err := os.MkdirAll(p.dir, 0700); err != nil {
		return err
	}
	files, err := os.ReadDir(p.dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		if !jobs.IsValidJobID(f.Name()) {
			continue
		}
		var v production
		raw, err := os.ReadFile(filepath.Join(p.dir, f.Name()))
		if err != nil || json.Unmarshal(raw, &v) != nil || v.ID != f.Name() {
			return errors.New("invalid narration record")
		}
		p.items[v.ID] = v
	}
	s.productions = p
	for _, v := range p.list("", "") {
		go s.followProduction(v.ID, nil)
	}
	return nil
}

func (p *productions) list(user, book string) []production {
	p.mu.Lock()
	defer p.mu.Unlock()
	var list []production
	for _, v := range p.items {
		if user == "" || v.User == user && v.Book == book {
			list = append(list, v)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Created.After(list[j].Created) })
	return list
}

func (s *Server) productionSource(ctx context.Context, v production) (store.CatalogBook, transcriptTarget, error) {
	var t transcriptTarget
	u, err := s.St.UserByID(ctx, v.User)
	if err != nil {
		return store.CatalogBook{}, t, err
	}
	if !u.Enabled() {
		return store.CatalogBook{}, t, store.ErrNotFound
	}
	b, err := s.St.CatalogBookByID(ctx, v.User, v.Book)
	if err != nil {
		return b, t, err
	}
	if !bookReadable(b) || b.ContentSHA256 != v.Source {
		return b, t, store.ErrNotFound
	}
	if v.Provider != "" {
		t, err = s.transcriptTarget(ctx, &u, u.IsAdmin, v.Book, v.Provider, v.Generation)
		if err != nil {
			return b, t, err
		}
		if t.revision() != v.Recording {
			return b, t, store.ErrNotFound
		}
	}
	return b, t, nil
}

func (s *Server) submitProduction(ctx context.Context, v production, in narrate.Input) error {
	b, t, err := s.productionSource(ctx, v)
	if err != nil {
		return err
	}
	f, _, err := content.NewFiles(s.St).OpenBook(ctx, b)
	if err != nil {
		return err
	}
	defer f.Close()
	in.Book = f
	in.BeforeQueue = func() error {
		if _, _, err := s.productionSource(ctx, v); err != nil {
			return err
		}
		p := s.productions
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.items[v.ID].Action == "cancel" {
			return context.Canceled
		}
		return nil
	}
	in.ExpectedSHA = v.Source
	if v.Worker.Base != "" {
		p := s.productions
		if b.SizeBytes > p.engine.MaxBook || !p.engine.HasSpace(b.SizeBytes) {
			return errors.New("insufficient space")
		}
		// Only send bytes that match the edition the reader selected.
		copyFile, err := os.CreateTemp(p.dir, ".epub-*")
		if err != nil {
			return err
		}
		defer func() { copyFile.Close(); _ = os.Remove(copyFile.Name()) }()
		hash := sha256.New()
		if _, err = io.Copy(io.MultiWriter(copyFile, hash), io.LimitReader(f, b.SizeBytes)); err != nil || fmt.Sprintf("%x", hash.Sum(nil)) != v.Source {
			return content.ErrSourceChanged
		}
		if _, err = copyFile.Seek(0, 0); err != nil {
			return err
		}
		if err = in.BeforeQueue(); err != nil {
			return err
		}
		n := p.engine.Settings()
		if !n.Enabled {
			return errors.New("narration disabled")
		}
		return v.Worker.Submit(ctx, n, v.ID, copyFile, *in.Speech)
	}
	if v.Provider != "" {
		in.Tracks, err = s.recording(ctx, t, "auto", "")
		if err != nil {
			return err
		}
	}
	_, err = s.productions.engine.Stage(ctx, in)
	return err
}

func (s *Server) followProduction(id string, in *narrate.Input) {
	p := s.productions
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	for {
		if p.ctx.Err() != nil {
			return
		}
		p.mu.Lock()
		v, ok := p.items[id]
		p.mu.Unlock()
		if !ok {
			return
		}
		old := v
		if in != nil {
			ctx, cancel := context.WithTimeout(p.ctx, 6*time.Hour)
			err := s.submitProduction(ctx, v, *in)
			cancel()
			in = nil
			if err != nil && v.Worker.Base == "" {
				v.State = "interrupted"
				v.Message = "Could not prepare this book. Check server settings and the source files."
			}
		}
		if p.ctx.Err() != nil {
			return
		}
		ctx, cancel := context.WithTimeout(p.ctx, 15*time.Second)
		remove := s.pollProduction(ctx, &v)
		cancel()
		if p.ctx.Err() != nil {
			return
		}
		p.mu.Lock()
		current := p.items[id]
		if current.Action != old.Action {
			v.Action = current.Action
			remove = false
		}
		if remove {
			if err := os.Remove(filepath.Join(p.dir, id)); err == nil {
				delete(p.items, id)
				_ = os.Remove(filepath.Join(p.dir, id+".m4b"))
				p.mu.Unlock()
				return
			}
		} else if v != old {
			if err := p.store(v); err != nil {
				slog.Error("persist narration job", "error", err)
			}
		}
		p.mu.Unlock()
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) pollProduction(ctx context.Context, v *production) bool {
	p := s.productions
	if !v.Expires.IsZero() && time.Now().After(v.Expires) {
		v.Action = "cancel"
	}
	if v.State == "done" && !v.Cleanup {
		if v.Action != "cancel" {
			v.Action = ""
			return false
		}
		if v.Worker.Base != "" {
			return true
		}
	}
	if v.Action != "cancel" && v.State != "interrupted" {
		_, _, err := s.productionSource(ctx, *v)
		if errors.Is(err, store.ErrNotFound) {
			v.Action = "cancel"
		} else if err != nil {
			if v.Worker.Base == "" {
				_, _ = p.engine.Pause(v.ID)
			}
			return false
		}
	}
	if v.State == "interrupted" {
		return v.Action == "cancel" || time.Since(v.Created) > p.engine.Settings().Retention.Duration()
	}
	var snap jobs.Snapshot
	var err error
	if v.Worker.Base != "" {
		snap, err = s.pollWorker(ctx, v)
	} else {
		if v.Action == "cancel" {
			_, _ = p.engine.Pause(v.ID)
			err = p.engine.Delete(ctx, v.ID)
			return err == nil || errors.Is(err, jobs.ErrNotFound)
		}
		if v.Action != "" {
			if err = p.engine.Control(ctx, v.ID, v.Action); err == nil {
				v.Manual = v.Action == "pause"
			}
			v.Action = ""
		}
		snap, err = p.engine.Get(v.ID)
		if errors.Is(err, jobs.ErrNotFound) {
			v.State = "interrupted"
			v.Message = "The local job expired or was interrupted during preparation."
			return false
		}
		if err == nil && snap.State == jobs.StatePaused && !v.Manual {
			_, _ = p.engine.Resume(v.ID)
		}
	}
	if err != nil {
		if errors.Is(err, narrate.ErrGone) || errors.Is(err, narrate.ErrWorkerConflict) {
			if v.Cleanup {
				v.Cleanup = false
				return false
			}
			if v.Action == "cancel" && errors.Is(err, narrate.ErrGone) {
				return true
			}
			v.State = "interrupted"
			v.Action = ""
			v.Message = "Job unavailable. Check the worker before starting another paid job."
		} else if errors.Is(err, narrate.ErrWorkerChanged) {
			// A rotated credential cannot delete the old worker's copy.
			// Without further renewals its lease lapses within a minute.
			if v.Action == "cancel" {
				return true
			}
			v.Message = "Worker or credential changed. Restore the original worker settings."
		} else if !v.Cleanup {
			v.Message = "Waiting for the configured worker."
		}
		return false
	}
	if v.Action == "cancel" && v.Worker.Base != "" {
		return true
	}
	if snap.ID == "" {
		return false
	}
	v.State = snap.State
	v.Message = jobSummary(snap)
	if v.State == jobs.StateDone && v.Expires.IsZero() {
		v.Expires = time.Now().Add(p.engine.Settings().Retention.Duration())
	}
	return false
}

func (s *Server) pollWorker(ctx context.Context, v *production) (jobs.Snapshot, error) {
	var zero jobs.Snapshot
	p := s.productions
	c := s.narrateConfig()
	if !c.Enabled && !v.Cleanup && v.Action != "cancel" {
		return zero, narrate.ErrWorkerUnavailable
	}
	w := v.Worker
	if v.RemoteID != "" && (v.Cleanup || v.Action == "cancel") {
		err := w.Control(ctx, c, v.RemoteID, "delete")
		if err == nil || errors.Is(err, narrate.ErrGone) {
			v.Cleanup = false
			return zero, nil
		}
		return zero, err
	}
	status, err := w.Lookup(ctx, c, v.ID, v.Digest)
	if err != nil {
		return zero, err
	}
	if v.RemoteID != "" && v.RemoteID != status.ID {
		return zero, narrate.ErrWorkerConflict
	}
	v.RemoteID = status.ID
	if v.Action == "cancel" {
		return zero, w.Control(ctx, c, status.ID, "delete")
	}
	if status.State == jobs.StateDone {
		v.Action = ""
		if err = w.Fetch(p.ctx, c, status.ID, filepath.Join(p.dir, v.ID+".m4b"), p.engine); err != nil {
			return zero, err
		}
		v.Cleanup = true
	} else {
		// The worker distinguishes a lease pause from a reader pause.
		// Renewing is enough to resume only the former after a restart.
		if time.Since(v.Renewed) >= 20*time.Second {
			if err = w.Control(ctx, c, status.ID, "lease"); err != nil {
				return zero, err
			}
			v.Renewed = time.Now()
		}
		if v.Action != "" {
			err = w.Control(ctx, c, status.ID, v.Action)
			if errors.Is(err, narrate.ErrWorkerUnavailable) {
				return zero, err
			}
			v.Action = ""
		}
	}
	return status.Snapshot, nil
}

func jobSummary(j jobs.Snapshot) string {
	var usage generate.Usage
	text := ""
	if g := j.Generation; g != nil {
		text = fmt.Sprintf("%d of %d clips", g.Completed, g.Clips)
		usage = g.Usage
	}
	if t := j.Translation; t != nil {
		if t.Paragraphs > 0 {
			text = fmt.Sprintf("%d/%d paragraphs", t.Completed, t.Paragraphs)
		}
		usage = t.Usage
	}
	if usage.Input+usage.Output > 0 {
		text += fmt.Sprintf(" · %d input and %d output tokens", usage.Input, usage.Output)
	}
	if j.ProgressPercent != nil {
		text += " · " + jobPercent(*j.ProgressPercent) + "%"
	}
	if g := j.Generation; j.State == jobs.StateDone && g != nil && len(g.Warnings) > 0 {
		shown := min(3, len(g.Warnings))
		text += " · " + strings.Join(g.Warnings[:shown], " · ")
		if shown < len(g.Warnings) {
			text += fmt.Sprintf(" · %d more", len(g.Warnings)-shown)
		}
	}
	return text
}

func (s *Server) newProduction(r *http.Request, u *store.User, b store.CatalogBook) error {
	p := s.productions
	n := p.engine.Settings()
	if !n.Enabled {
		return errors.New("narration disabled")
	}
	v := production{ID: jobs.NewHexID(), User: u.ID, Book: b.ID, Source: b.ContentSHA256, State: "submitting", Created: time.Now().UTC(), Kind: r.PostFormValue("kind"), Preview: r.PostFormValue("preview") == "1"}
	if preview := r.PostFormValue("preview"); preview != "" && preview != "1" && preview != "0" {
		return errors.New("invalid preview option")
	}
	if r.PostFormValue("source") != v.Source {
		return errors.New("the book has changed")
	}
	in := narrate.Input{ID: v.ID, Managed: true}
	lang := strings.TrimSpace(r.PostFormValue("language"))
	var overrides map[string]string
	if raw := strings.TrimSpace(r.PostFormValue("overrides")); raw != "" && (len(raw) > 65536 || json.Unmarshal([]byte(raw), &overrides) != nil || overrides == nil) {
		return errors.New("enter a JSON object with text values")
	}
	switch v.Kind {
	case jobs.KindGenerate:
		in.Speech = &generate.Options{Preview: v.Preview, Language: lang, SingleVoice: r.PostFormValue("single_voice") == "on", Narrator: r.PostFormValue("narrator"), Voices: overrides}
		if err := in.Speech.Validate(); err != nil {
			return err
		}
		if len(n.Workers) > 0 {
			worker, err := narrate.FirstReady(r.Context(), n)
			if err != nil {
				return errors.New("no audiobook worker is available. Try again later")
			}
			v.Worker = worker
		} else if !p.engine.CanSpeak() {
			return errors.New("speech unavailable")
		}
	case jobs.KindTranslate:
		if !p.engine.CanGenerate() {
			return errors.New("translation unavailable")
		}
		in.Translation = &generate.TranslationOptions{Preview: v.Preview, Language: lang, Quality: r.PostFormValue("quality"), Glossary: overrides, Output: r.PostFormValue("output")}
		if err := in.Translation.Validate(); err != nil {
			return err
		}
	case jobs.KindAlign:
		if !p.engine.CanAlign() {
			return errors.New("alignment unavailable")
		}
		v.Provider = r.PostFormValue("provider")
		v.Generation = r.PostFormValue("generation")
		t, err := s.transcriptTarget(r.Context(), u, u.IsAdmin, b.ID, v.Provider, v.Generation)
		if err != nil {
			return errors.New("recording unavailable")
		}
		v.Recording = t.revision()
	default:
		return errors.New("unknown job")
	}
	v.Digest = narrate.RequestDigest(v.Source, in)
	p.mu.Lock()
	defer p.mu.Unlock()
	active := 0
	for _, j := range p.items {
		if j.User != u.ID || j.State == "done" || j.State == "interrupted" {
			continue
		}
		active++
		if j.Book == v.Book && j.Source == v.Source && j.Digest == v.Digest && j.Recording == v.Recording {
			return errors.New("this job already exists")
		}
	}
	if active >= 8 {
		return errors.New("finish or discard an earlier job first")
	}
	if err := p.store(v); err != nil {
		return errors.New("cannot save job")
	}
	go s.followProduction(v.ID, &in)
	return nil
}

func (s *Server) handleProduction(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	p := s.productions
	id := r.PathValue("id")
	w.Header().Set("Cache-Control", "private, no-store")
	b, err := s.St.CatalogBookByID(r.Context(), u.ID, id)
	if p == nil || err != nil || !bookReadable(b) {
		http.NotFound(w, r)
		return
	}
	back := "../" + url.PathEscape(id) + "?tab=production#production"
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		if r.ParseForm() != nil || !checkCSRFValue(r.PostFormValue("csrf"), a) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.PostFormValue("action") == "" {
			if err = s.newProduction(r, u, b); err != nil {
				s.uploadDone(w, r, back, "", err.Error())
				return
			}
			redirectRel(w, back, 303)
			return
		}
	} else if r.PathValue("job") == "" {
		fragmentHTML(w)
		_ = productionList(bookPagePrefix(id), csrfFor(a), id, p.list(u.ID, id), s.canAttach(r.Context(), u.ID, b)).Render(r.Context(), w)
		return
	}
	job := r.PathValue("job")
	if r.Method == "POST" {
		job = r.PostFormValue("job")
	}
	p.mu.Lock()
	v, ok := p.items[job]
	p.mu.Unlock()
	if !ok || v.User != u.ID || v.Book != id {
		http.NotFound(w, r)
		return
	}
	if r.Method != "POST" || r.PostFormValue("action") != "cancel" {
		if _, _, err = s.productionSource(r.Context(), v); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	if r.Method == "POST" {
		switch action := r.PostFormValue("action"); action {
		case "pause", "resume", "cancel":
			p.mu.Lock()
			latest, found := p.items[job]
			if !found || latest.Action == "cancel" || action != "cancel" && (latest.State == "interrupted" || latest.State == "done") {
				err = store.ErrConflict
			} else {
				latest.Action = action
				err = p.store(latest)
			}
			p.mu.Unlock()
			if err != nil {
				http.Error(w, "job changed", http.StatusConflict)
				return
			}
			redirectRel(w, back, 303)
			return
		case "attach":
			if v.Preview || v.Kind != jobs.KindGenerate || v.State != "done" || v.Action == "cancel" {
				http.Error(w, "cannot attach", http.StatusConflict)
				return
			}
		default:
			http.Error(w, "invalid action", http.StatusBadRequest)
			return
		}
	}
	if v.State != "done" || v.Action == "cancel" || (!v.Expires.IsZero() && time.Now().After(v.Expires)) {
		http.Error(w, "result unavailable", http.StatusGone)
		return
	}
	path := p.engine.ResultPath(v.ID, v.Kind)
	if v.Worker.Base != "" {
		path = filepath.Join(p.dir, v.ID+".m4b")
	}
	if v.Kind == jobs.KindAlign {
		if _, err := p.engine.Export(r.Context(), v.ID, jobs.ExportOptions{HasSpace: p.engine.HasSpace}); err != nil {
			http.Error(w, "cannot build narrated EPUB", http.StatusUnprocessableEntity)
			return
		}
		path = p.engine.NarratedPath(v.ID)
	}
	if _, _, err = s.productionSource(r.Context(), v); err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "result expired", http.StatusGone)
		return
	}
	defer f.Close()
	if r.Method == "POST" {
		up, ok := s.Uploads.(interface {
			AttachGenerated(context.Context, string, string, string, *os.File) error
		})
		if !ok || up.AttachGenerated(r.Context(), u.ID, id, v.Source, f) != nil {
			s.uploadDone(w, r, back, "", "Could not attach the recording. Check folder permissions and existing recordings.")
			return
		}
		s.uploadDone(w, r, back, "Audiobook saved.", "")
		return
	}
	name := "book.epub"
	if v.Kind == jobs.KindGenerate {
		name = "book.m4b"
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+name)
	http.ServeContent(w, r, name, time.Time{}, f)
}

func (s *Server) canAttach(ctx context.Context, user string, b store.CatalogBook) bool {
	folder, err := s.St.FolderByID(ctx, user, b.FolderID)
	return err == nil && s.canAddAudiobook(ctx, b, folder)
}

func productionTrigger(list []production) string {
	for _, v := range list {
		if v.Action != "" || jobs.IsActive(v.State) || v.State == "submitting" || v.State == "paused" {
			return "every 5s"
		}
	}
	return "production-refresh"
}

func (v production) label() string {
	name := map[string]string{"align": "Narrated EPUB", "generate": "Audiobook", "translate": "Translation"}[v.Kind]
	if v.Preview {
		name += " preview"
	}
	return name + " · " + v.Created.Format("2 Jan 15:04 UTC")
}
