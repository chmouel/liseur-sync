package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"github.com/chmouel/liseur-sync/internal/store"
)

type workerRequest struct {
	ID, Request, Token, User, Digest string
	Scope                            store.Scope
	LeaseUntil                       time.Time
	Manual, LeasePaused, Deleted     bool
}
type workerAPI struct {
	mu      sync.Mutex
	engine  *narrate.Engine
	dir     string
	pending map[string]bool
	records map[string]workerRequest
	slots   chan struct{}
}

func (s *Server) StartWorker(ctx context.Context) error {
	e, ok := s.Narration.Backend.(*narrate.Engine)
	if !ok {
		return nil
	}
	a := &workerAPI{engine: e, dir: filepath.Join(e.DataDir(), "requests"), pending: map[string]bool{}, records: map[string]workerRequest{}, slots: make(chan struct{}, 2)}
	if err := os.MkdirAll(a.dir, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(a.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !jobs.IsValidJobID(entry.Name()) {
			continue
		}
		var rec workerRequest
		b, err := os.ReadFile(filepath.Join(a.dir, entry.Name()))
		if err != nil {
			return err
		}
		if json.Unmarshal(b, &rec) != nil || rec.ID != entry.Name() {
			return errors.New("invalid worker request record")
		}
		if j, err := e.Get(rec.ID); err == nil && j.State == jobs.StatePaused && !rec.Manual {
			rec.LeasePaused = true
			if rec.Scope == store.ScopeNarrateGenerate {
				rec.LeaseUntil = time.Time{}
			}
		}
		a.records[rec.ID] = rec
	}
	s.worker = a
	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				a.check(ctx, s.St)
			}
		}
	}()
	return nil
}

func (a *workerAPI) enabled() bool {
	n := a.engine.Settings()
	return n.Enabled && n.AcceptIncoming
}

func (a *workerAPI) save(rec workerRequest) error {
	if err := narrate.SaveRecord(a.dir, rec.ID, rec); err != nil {
		return err
	}
	a.records[rec.ID] = rec
	return nil
}

func (a *workerAPI) check(ctx context.Context, st store.Store) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, rec := range a.records {
		j, err := a.engine.Get(rec.ID)
		if err != nil {
			continue
		}
		if rec.Deleted {
			if jobs.IsActive(j.State) {
				_, _ = a.engine.Pause(rec.ID)
			} else {
				_ = a.engine.Delete(ctx, rec.ID)
			}
			continue
		}
		if !jobs.IsActive(j.State) && j.State != jobs.StatePaused {
			continue
		}
		ok, err := st.TokenAllows(ctx, rec.User, rec.Token, rec.Scope, time.Now())
		if !ok || err != nil {
			if err != nil && !rec.Manual && jobs.IsActive(j.State) {
				rec.LeasePaused = true
				_ = a.save(rec)
			}
			_, _ = a.engine.Pause(rec.ID)
			if err == nil {
				rec.Deleted = true
				_ = a.save(rec)
			}
			continue
		}
		if rec.Scope == store.ScopeNarrateGenerate && time.Now().After(rec.LeaseUntil) {
			if jobs.IsActive(j.State) && j.State != jobs.StatePausing {
				rec.LeasePaused = true
				_ = a.save(rec)
				_, _ = a.engine.Pause(rec.ID)
			}
		} else if rec.LeasePaused && j.State == jobs.StatePaused && a.enabled() {
			if _, err := a.engine.Resume(rec.ID); err == nil {
				rec.LeasePaused = false
				_ = a.save(rec)
			}
		}
	}
}

func (s *Server) workerHandler(action string) http.Handler {
	return auth.RequireSecureTransport(s.Cfg, auth.RequireToken(s.Auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok, _ := auth.TokenFrom(r)
		worker := tok.Scopes.Contains(store.ScopeNarrateGenerate)
		if len(tok.Scopes) != 1 || !tok.Scopes.IsNarration() || worker && (action == "align" || action == "translate") || !worker && action == "lease" {
			writeError(w, 403, "dedicated narration token required")
			return
		}
		a := s.worker
		if a == nil || !a.enabled() {
			writeError(w, 503, "incoming narration disabled")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		switch action {
		case "capabilities":
			_, busy, q := a.engine.Health()
			writeJSON(w, 200, map[string]any{"generate": a.engine.CanSpeak(), "translate": !worker && a.engine.CanGenerate(), "align": !worker && a.engine.CanAlign(), "busy": busy, "queued": q, "token_id": tok.ID, "worker": worker})
		case "generate", "align", "translate":
			a.submit(w, r, tok, action, s.St)
		default:
			a.handle(w, r, tok, action, s.St)
		}
	})))
}

func (a *workerAPI) submit(w http.ResponseWriter, r *http.Request, tok store.Token, kind string, st store.Store) {
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		writeError(w, 429, "uploads busy")
		return
	}
	q := r.URL.Query()
	key := r.Header.Get("Idempotency-Key")
	if key == "" && !tok.Scopes.Contains(store.ScopeNarrateGenerate) {
		key = jobs.NewHexID()
	}
	if !jobs.IsValidJobID(key) {
		writeError(w, 400, "expected 32 lowercase hex digits in Idempotency-Key")
		return
	}
	limit := a.engine.MaxBook + (1 << 20)
	if kind == "align" {
		limit += a.engine.MaxAudio
	}
	if r.ContentLength > limit {
		writeError(w, 413, "upload too large")
		return
	}
	if !a.engine.HasSpace(max(r.ContentLength, 0)) {
		writeError(w, 507, "insufficient disk space")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := r.ParseMultipartForm(1 << 20); err != nil || r.MultipartForm == nil {
		writeError(w, 400, "invalid or oversized multipart upload")
		return
	}
	form := r.MultipartForm
	defer func() { _ = form.RemoveAll() }()
	if len(form.File["epub"]) != 1 || len(form.Value) != 0 {
		writeError(w, 400, "expected one EPUB")
		return
	}
	file, err := form.File["epub"][0].Open()
	if err != nil {
		writeError(w, 400, "cannot read EPUB")
		return
	}
	defer func() { _ = file.Close() }()
	in := narrate.Input{ID: jobs.NewHexID(), Book: file, Managed: true}
	lang := q.Get("language")
	fields := 1
	switch kind {
	case "generate":
		if !a.engine.CanSpeak() {
			writeError(w, 503, "speech unavailable")
			return
		}
		o := generate.Options{Language: lang, Preview: q.Get("preview") == "1", SingleVoice: q.Get("single_voice") == "1", Narrator: q.Get("narrator")}
		if files := form.File["voices"]; len(files) > 0 {
			fields++
			err = readMap(files, &o.Voices)
		}
		if err != nil || o.Validate() != nil {
			writeError(w, 400, "invalid speech options")
			return
		}
		in.Speech = &o
	case "translate":
		if !a.engine.CanGenerate() {
			writeError(w, 503, "translation unavailable")
			return
		}
		o := generate.TranslationOptions{Language: lang, Quality: q.Get("quality"), Output: q.Get("output"), Preview: q.Get("preview") == "1"}
		if files := form.File["glossary"]; len(files) > 0 {
			fields++
			err = readMap(files, &o.Glossary)
		}
		if err != nil || o.Validate() != nil {
			writeError(w, 400, "invalid translation options")
			return
		}
		in.Translation = &o
	case "align":
		if !a.engine.CanAlign() {
			writeError(w, 503, "alignment unavailable")
			return
		}
		if lang != "" {
			in.Language = &lang
		}
		fields++
		tracks := form.File["tracks"]
		single := form.File["m4b"]
		if len(single) == 1 && len(tracks) == 0 {
			tracks = single
		} else if len(single) > 0 || len(tracks) == 0 || len(tracks) > narrate.MaxTracks {
			writeError(w, 400, "expected recording or ordered tracks")
			return
		}
		for _, f := range tracks {
			ext := strings.ToLower(filepath.Ext(f.Filename))
			if len(single) == 1 {
				ext = ".m4b"
			}
			in.Tracks = append(in.Tracks, narrate.Track{Ext: ext, Open: func(context.Context) (io.ReadCloser, error) { return f.Open() }})
		}
	}
	if len(form.File) != fields {
		writeError(w, 400, "unexpected file field")
		return
	}
	h := sha256.New()
	if _, err = io.Copy(h, file); err != nil {
		writeError(w, 400, "cannot hash input")
		return
	}
	if _, err = file.Seek(0, 0); err != nil {
		writeError(w, 400, "cannot rewind input")
		return
	}
	digest := narrate.RequestDigest(fmt.Sprintf("%x", h.Sum(nil)), in)
	for _, track := range in.Tracks {
		f, err := track.Open(r.Context())
		if err != nil {
			writeError(w, 400, "cannot read track")
			return
		}
		h.Reset()
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			writeError(w, 400, "cannot hash track")
			return
		}
		digest = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%x", digest, track.Ext, h.Sum(nil)))))
	}
	a.mu.Lock()
	count := 0
	for _, rec := range a.records {
		if rec.Token == tok.ID && rec.Request == key {
			staging := a.pending[rec.ID]
			a.mu.Unlock()
			if staging {
				writeError(w, 503, "upload in progress")
				return
			}
			if rec.Digest != digest {
				writeError(w, 409, "request changed")
				return
			}
			a.reply(w, rec, 200)
			return
		}
		if rec.User == tok.UserID {
			if j, err := a.engine.Get(rec.ID); a.pending[rec.ID] || err == nil && (jobs.IsActive(j.State) || j.State == jobs.StatePaused) {
				count++
			}
		}
	}
	if count >= 8 {
		a.mu.Unlock()
		writeError(w, 429, "too many pending jobs")
		return
	}
	scope := store.ScopeNarrate
	if tok.Scopes.Contains(store.ScopeNarrateGenerate) {
		scope = store.ScopeNarrateGenerate
	}
	rec := workerRequest{ID: in.ID, Request: key, Digest: digest, Token: tok.ID, User: tok.UserID, Scope: scope}
	a.records[in.ID] = rec
	a.pending[in.ID] = true
	a.mu.Unlock()
	in.BeforeQueue = func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		cur := rec
		if ok, err := st.TokenAllows(r.Context(), cur.User, cur.Token, cur.Scope, time.Now()); !ok || err != nil {
			return jobs.ErrInvalidState
		}
		rec.LeaseUntil = time.Now().Add(time.Minute)
		return a.save(rec)
	}
	_, err = a.engine.Stage(r.Context(), in)
	a.mu.Lock()
	delete(a.pending, in.ID)
	if err != nil {
		delete(a.records, in.ID)
		_ = os.Remove(filepath.Join(a.dir, in.ID))
	}
	a.mu.Unlock()
	if err != nil {
		writeError(w, 422, "cannot stage narration input")
		return
	}
	a.reply(w, rec, 202)
}
func readMap(files []*multipart.FileHeader, dst *map[string]string) error {
	if len(files) != 1 || files[0].Size > 65536 {
		return errors.New("invalid mapping")
	}
	r, err := files[0].Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

type workerStatus struct {
	jobs.Snapshot
	Digest  string `json:"digest"`
	Request string `json:"request_id"`
}

func status(j jobs.Snapshot, rec workerRequest) workerStatus {
	for key, path := range j.Links {
		j.Links[key] = "/v1/narrate" + path
	}
	return workerStatus{j, rec.Digest, rec.Request}
}
func (a *workerAPI) reply(w http.ResponseWriter, rec workerRequest, code int) {
	j, err := a.engine.Get(rec.ID)
	if err != nil || rec.Deleted {
		writeError(w, 410, "job expired or interrupted")
		return
	}
	writeJSON(w, code, status(j, rec))
}
func (a *workerAPI) handle(w http.ResponseWriter, r *http.Request, tok store.Token, action string, st store.Store) {
	id := r.PathValue("id")
	a.mu.Lock()
	if action == "lookup" {
		for _, v := range a.records {
			if v.Token == tok.ID && v.Request == r.PathValue("request") {
				id = v.ID
				break
			}
		}
	}
	rec, ok := a.records[id]
	if !ok || rec.Token != tok.ID || !tok.Scopes.Contains(rec.Scope) {
		a.mu.Unlock()
		writeError(w, 404, "unknown job")
		return
	}
	if a.pending[id] {
		a.mu.Unlock()
		writeError(w, 503, "upload in progress")
		return
	}
	var err error
	if action == "delete" {
		rec.Deleted = true
		err = a.save(rec)
		if err == nil {
			_, _ = a.engine.Pause(id)
			_ = a.engine.Delete(r.Context(), id)
		}
		a.mu.Unlock()
		if err != nil {
			writeError(w, 503, "cannot cancel")
			return
		}
		w.WriteHeader(204)
		return
	}
	if rec.Deleted {
		a.mu.Unlock()
		writeError(w, 410, "job removed")
		return
	}
	switch action {
	case "lease":
		rec.LeaseUntil = time.Now().Add(time.Minute)
		err = a.save(rec)
	case "pause":
		rec.Manual = true
		rec.LeasePaused = false
		if _, err = a.engine.Pause(id); err == nil {
			err = a.save(rec)
		}
	case "resume":
		if rec.Scope == store.ScopeNarrateGenerate && time.Now().After(rec.LeaseUntil) {
			err = jobs.ErrInvalidState
		} else {
			rec.Manual = false
			rec.LeasePaused = false
			if _, err = a.engine.Resume(id); err == nil {
				err = a.save(rec)
			}
		}
	}
	a.mu.Unlock()
	if err != nil {
		writeError(w, 409, "cannot change job")
		return
	}
	switch action {
	case "result":
		j, err := a.engine.Get(id)
		if err != nil {
			writeError(w, 410, "job expired")
			return
		}
		if j.State != jobs.StateDone {
			writeError(w, 409, "result not ready")
			return
		}
		path := a.engine.ResultPath(id, j.Kind)
		if j.Kind == jobs.KindAlign && r.URL.Query().Get("format") == "epub" {
			if _, err := a.engine.Export(r.Context(), id, jobs.ExportOptions{HasSpace: a.engine.HasSpace}); err != nil {
				writeError(w, 422, "cannot export narrated EPUB")
				return
			}
			path = a.engine.NarratedPath(id)
		}
		f, err := os.Open(path)
		if err != nil {
			writeError(w, 410, "result unavailable")
			return
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			writeError(w, 503, "cannot read result")
			return
		}
		w.Header().Set("X-Content-SHA256", fmt.Sprintf("%x", h.Sum(nil)))
		http.ServeContent(w, r, filepath.Base(path), time.Time{}, f)
	case "events":
		w.Header().Set("Content-Type", "text/event-stream")
		for {
			if ok, err := st.TokenAllows(r.Context(), rec.User, rec.Token, rec.Scope, time.Now()); !ok || err != nil {
				return
			}
			j, err := a.engine.Get(id)
			if err != nil {
				return
			}
			data, _ := json.Marshal(status(j, rec))
			if _, err = fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return
			}
			if http.NewResponseController(w).Flush() != nil || !jobs.IsActive(j.State) {
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	default:
		a.reply(w, rec, 200)
	}
}
