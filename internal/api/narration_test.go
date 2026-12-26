package api

import (
	"bytes"
	"encoding/json"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestNarrationWorkerAccess(t *testing.T) {
	f := newFolderFixture(t)
	if err := f.st.SetUserAdmin(t.Context(), f.user.ID, true); err != nil {
		t.Fatal(err)
	}
	script := f.mintToken(t, f.user.ID, store.ScopeNarrate)
	token := f.mintToken(t, f.user.ID, store.ScopeNarrateGenerate)
	other := f.mintToken(t, f.user.ID, store.ScopeNarrateGenerate)
	admin := f.mintToken(t, f.user.ID, store.ScopeAdmin)
	base := f.ts.URL + "/v1/narrate"
	if code, _ := getJSON(t, base+"/capabilities", admin); code != 403 {
		t.Fatalf("admin got %d", code)
	}
	if code, _ := getJSON(t, base+"/capabilities", script); code != 503 {
		t.Fatalf("disabled got %d", code)
	}
	f.srv.Cfg.Narrate.OpenAIKey = "fixture"
	e, err := narrate.Start(t.Context(), f.srv.Cfg, t.TempDir(), http.NewFileTransport(http.Dir(t.TempDir())))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	// Exercise submission without configuring a paid provider.
	e.Media = true
	f.srv.Narration = e.Server()
	if err = f.srv.StartWorker(t.Context()); err != nil {
		t.Fatal(err)
	}
	if code, _ := getJSON(t, base+"/capabilities", script); code != 503 {
		t.Fatalf("disabled incoming jobs got %d", code)
	}
	n := e.Settings()
	n.AcceptIncoming = true
	e.Configure(n)
	if code, _ := post(t, base+"/jobs/translate", token, map[string]any{}); code != 403 {
		t.Fatalf("worker translation got %d", code)
	}
	key := jobs.NewHexID()
	submit := func(title string, want int) string {
		var b bytes.Buffer
		form := multipart.NewWriter(&b)
		part, _ := form.CreateFormFile("epub", "book.epub")
		_, _ = part.Write(makeEPUB(t, title, "Author", nil))
		form.Close()
		req, _ := http.NewRequest("POST", base+"/jobs/generate", &b)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Idempotency-Key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var j workerStatus
		if err = json.NewDecoder(res.Body).Decode(&j); err != nil || res.StatusCode != want {
			t.Fatalf("submit got %d want %d %v", res.StatusCode, want, err)
		}
		return j.ID
	}
	id := submit("Birds", 202)
	if !jobs.IsValidJobID(id) || submit("Birds", 200) != id {
		t.Fatal("request not idempotent")
	}
	submit("Fish", 409)
	if code, j := getJSON(t, base+"/requests/"+key, token); code != 200 || j["id"] != id {
		t.Fatal("lookup", code)
	}
	for _, secret := range []string{other, script} {
		if code, _ := getJSON(t, base+"/jobs/"+id, secret); code != 404 {
			t.Fatalf("cross-token status got %d", code)
		}
	}
	if res, _ := f.req(t, "DELETE", "/v1/narrate/jobs/"+id, token); res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	submit("Birds", 410)
}

func TestWorkerLeaseRecovery(t *testing.T) {
	f := newFolderFixture(t)
	ctx := t.Context()
	if err := f.st.SetUserAdmin(ctx, f.user.ID, true); err != nil {
		t.Fatal(err)
	}
	secret := f.mintToken(t, f.user.ID, store.ScopeNarrateGenerate)
	tok, err := f.srv.Auth.AuthenticateToken(ctx, secret)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	engine := &narrate.Engine{Manager: jobs.NewManager(jobs.Config{DataDir: dir})}
	n := engine.Settings()
	n.Enabled, n.AcceptIncoming = true, true
	engine.Configure(n)
	id := jobs.NewHexID()
	if _, err = engine.EnqueueGeneration(id, t.TempDir(), "digest", "", generate.Options{}); err != nil {
		t.Fatal(err)
	}
	a := workerAPI{engine: engine, dir: dir, records: map[string]workerRequest{}}
	rec := workerRequest{ID: id, User: tok.UserID, Token: tok.ID, Scope: store.ScopeNarrateGenerate, Request: jobs.NewHexID()}
	if err := a.save(rec); err != nil {
		t.Fatal(err)
	}
	a.check(ctx, f.st)
	if snap, _ := engine.Get(id); snap.State != jobs.StatePaused || !a.records[id].LeasePaused {
		t.Fatal("expired lease did not pause")
	}
	control := func(action string, want int) {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		a.handle(w, r, tok, action, f.st)
		if w.Code != want {
			t.Fatalf("%s: %d", action, w.Code)
		}
	}
	control("pause", 409)
	control("lease", 200)
	a.check(ctx, f.st)
	if snap, _ := engine.Get(id); snap.State != jobs.StateQueued {
		t.Fatal("renewal did not resume")
	}
	control("pause", 200)
	control("lease", 200)
	a.check(ctx, f.st)
	if snap, _ := engine.Get(id); snap.State != jobs.StatePaused {
		t.Fatal("manual pause lost")
	}
	if err = f.st.RevokeToken(ctx, tok.UserID, tok.ID); err != nil {
		t.Fatal(err)
	}
	a.check(ctx, f.st)
	a.check(ctx, f.st)
	if _, err := engine.Get(id); err == nil {
		t.Fatal("revoked job survived")
	}
}
