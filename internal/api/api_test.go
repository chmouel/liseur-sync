package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/sqlite"
)

func testServer(t *testing.T) (*httptest.Server, store.Store) {
	t.Helper()
	return testServerWithConfig(t, nil)
}

// testServerWithConfig is testServer with a chance to adjust the
// configuration before the server is wired up.
func testServerWithConfig(t *testing.T, tweak func(*config.Config)) (*httptest.Server, store.Store) {
	t.Helper()
	st, err := sqlite.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.InsecureHTTP = true // httptest is plain HTTP
	if tweak != nil {
		tweak(&cfg)
	}
	srv := &Server{
		St:           st,
		Auth:         auth.NewService(st),
		Cfg:          cfg,
		LoginLimiter: auth.NewRateLimiter(100, time.Minute),
		OPDSLimiter:  auth.NewRateLimiter(100, time.Minute),
	}
	if cfg.MCP.Enabled {
		srv.OAuth = oauth.New(st, cfg)
		srv.OAuthLimiter = auth.NewRateLimiter(100, time.Minute)
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, st
}

func post(t *testing.T, url, token string, body any) (int, map[string]any) {
	t.Helper()
	return requestJSON(t, http.MethodPost, url, token, body)
}

func patch(t *testing.T, url, token string, body any) (int, map[string]any) {
	t.Helper()
	return requestJSON(t, http.MethodPatch, url, token, body)
}

func requestJSON(t *testing.T, method, url, token string, body any) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func get(t *testing.T, url, token string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestFullSyncFlow(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()

	// Create a user directly (admin CLI equivalent).
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}

	// Login.
	code, out := post(t, ts.URL+"/v1/login", "", map[string]string{
		"username": "alice", "password": "hunter2hunter",
	})
	if code != 200 {
		t.Fatalf("login: %d %v", code, out)
	}
	loginTok := out["auth_token"].(string)

	// Wrong password rejected.
	code, _ = post(t, ts.URL+"/v1/login", "", map[string]string{
		"username": "alice", "password": "wrong",
	})
	if code != 401 {
		t.Fatalf("bad login should be 401, got %d", code)
	}

	// Create a device token.
	code, out = post(t, ts.URL+"/v1/tokens", loginTok, map[string]string{
		"name": "Boox Palma", "scope": "sync",
	})
	if code != 201 {
		t.Fatalf("create token: %d %v", code, out)
	}
	devTok := out["secret"].(string)

	// Unauthenticated request rejected.
	code, _ = get(t, ts.URL+"/v1/changes?since=0", "")
	if code != 401 {
		t.Fatalf("unauth changes should be 401, got %d", code)
	}

	// Resolve a work.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "ABC123"},
			{"kind": "partial-md5", "value": "ffff"},
		},
		"title":  "A Memory Called Empire",
		"author": "Arkady Martine",
	})
	if code != 201 || out["created"] != true {
		t.Fatalf("resolve: %d %v", code, out)
	}
	workID := out["work_id"].(string)

	// Re-resolve with a new identifier set that partially overlaps:
	// registers the new alias on the same work.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "abc123"}, // normalized lowercase
			{"kind": "dc", "value": "urn:isbn:9780316419568"},
		},
	})
	if code != 200 || out["work_id"] != workID || out["confidence"] != "high" {
		t.Fatalf("re-resolve: %d %v", code, out)
	}

	// A second device resolving the same file sends identifiers that
	// *all* hit the same work. This must reuse the work, not fall
	// through to creation and die on duplicate aliases.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "abc123"},
			{"kind": "partial-md5", "value": "ffff"},
			{"kind": "ta", "value": "a memory called empire|arkady martine"},
		},
		"title":  "A Memory Called Empire",
		"author": "Arkady Martine",
	})
	if code != 200 || out["work_id"] != workID || out["created"] != false || out["confidence"] != "high" {
		t.Fatalf("second-device resolve: %d %v", code, out)
	}
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "abc123"},
			{"kind": "partial-md5", "value": "ffff"},
			{"kind": "ta", "value": "a memory called empire|arkady martine"},
		},
	})
	if code != 200 || out["work_id"] != workID {
		t.Fatalf("second-device re-resolve: %d %v", code, out)
	}

	// The first device also registers the catalog's own id for the book.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "abc123"},
			{"kind": "source", "value": "komga:0K1QJDF1TW3Rit"},
		},
	})
	if code != 200 || out["work_id"] != workID {
		t.Fatalf("source registration: %d %v", code, out)
	}

	// A device that browses the same catalog but has not downloaded the
	// file has no hashes to offer — only the catalog id and the title.
	// The catalog id alone must identify the book with high confidence.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "source", "value": "komga:0K1QJDF1TW3Rit"},
			{"kind": "ta", "value": "a memory called empire|arkady martine"},
		},
		"title":  "A Memory Called Empire",
		"author": "Arkady Martine",
	})
	if code != 200 || out["work_id"] != workID || out["confidence"] != "high" {
		t.Fatalf("catalog-only resolve: %d %v", code, out)
	}

	// A fuzzy, unconfirmed hit is a guess: the stronger identifiers
	// sent along with it must not be registered, or the next resolve
	// would match on one of them and launder the guess into a fact.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "dddd"},
			{"kind": "ta", "value": "a memory called empire|arkady martine"},
		},
	})
	if code != 200 || out["work_id"] != workID || out["confidence"] != "low" {
		t.Fatalf("fuzzy resolve: %d %v", code, out)
	}
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{{"kind": "sha256", "value": "dddd"}},
		"title":       "Some Other Edition",
	})
	if code != 201 || out["created"] != true {
		t.Fatalf("guessed sha must not have been registered: %d %v", code, out)
	}

	// The reader's word makes the same fuzzy match a real one, and the
	// stronger identifiers are registered on it.
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{
			{"kind": "source", "value": "komga:9XkPa22TR"},
			{"kind": "ta", "value": "a memory called empire|arkady martine"},
		},
		"confirmed": true,
	})
	if code != 200 || out["work_id"] != workID || out["confidence"] != "high" {
		t.Fatalf("confirmed resolve: %d %v", code, out)
	}
	code, out = post(t, ts.URL+"/v1/works/resolve", devTok, map[string]any{
		"identifiers": []map[string]string{{"kind": "source", "value": "komga:9XkPa22TR"}},
	})
	if code != 200 || out["work_id"] != workID {
		t.Fatalf("confirmed registration: %d %v", code, out)
	}

	// Push an op.
	code, out = post(t, ts.URL+"/v1/ops", devTok, map[string]any{
		"ops": []map[string]any{{
			"op_id": "018e6f1a-0000-7000-8000-000000000001", "work_id": workID,
			"edition_sha": "abc123", "client_ts": time.Now().UTC().Format(time.RFC3339Nano),
			"progression": 0.41, "locator": map[string]any{"href": "/text/ch4.xhtml"},
		}},
	})
	if code != 200 {
		t.Fatalf("push: %d %v", code, out)
	}
	res := out["results"].([]any)[0].(map[string]any)
	if res["status"] != "applied" || res["seq"].(float64) != 1 {
		t.Fatalf("push result: %v", res)
	}

	// Duplicate push -> duplicate status.
	_, out = post(t, ts.URL+"/v1/ops", devTok, map[string]any{
		"ops": []map[string]any{{
			"op_id": "018e6f1a-0000-7000-8000-000000000001", "work_id": workID,
			"edition_sha": "abc123", "client_ts": time.Now().UTC().Format(time.RFC3339Nano),
			"progression": 0.41, "locator": map[string]any{"href": "/text/ch4.xhtml"},
		}},
	})
	if code != 200 {
		t.Fatalf("duplicate push: %d %v", code, out)
	}
	// NB: client_ts differs here (time.Now() called again), which makes
	// this a payload mismatch -> conflict. That's the correct contract;
	// for a true retry the client replays the exact same op.
	res = out["results"].([]any)[0].(map[string]any)
	if res["status"] != "conflict" && res["status"] != "duplicate" {
		t.Fatalf("retry status: %v", res)
	}

	// Changes feed.
	code, out = get(t, ts.URL+"/v1/changes?since=0&limit=10", devTok)
	if code != 200 {
		t.Fatalf("changes: %d %v", code, out)
	}
	ops := out["ops"].([]any)
	if len(ops) != 1 || out["high_water"].(float64) != 1 {
		t.Fatalf("changes: %v", out)
	}

	// Heads.
	code, out = get(t, ts.URL+"/v1/heads", devTok)
	if code != 200 || out["snapshot_seq"].(float64) != 1 {
		t.Fatalf("heads: %d %v", code, out)
	}

	// Positions for the work.
	code, out = get(t, ts.URL+"/v1/works/"+workID+"/positions", devTok)
	if code != 200 {
		t.Fatalf("positions: %d", code)
	}
	if len(out["ops"].([]any)) != 1 {
		t.Fatalf("positions: %v", out)
	}
}

func TestAliasConflict409(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	_, tok, err := svc.MintToken(ctx, u.ID, "dev", store.ScopeSet{store.ScopeSync}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = tok

	// Two works, each with its own sha256 alias.
	for i, sha := range []string{"aaaa", "bbbb"} {
		if err := st.CreateWork(ctx,
			store.Work{ID: fmt.Sprintf("w%d", i), UserID: u.ID, CreatedAt: time.Now()},
			&store.Edition{UserID: u.ID, SHA256: sha, WorkID: fmt.Sprintf("w%d", i)},
			[]store.Identifier{{Kind: "sha256", Value: sha}}); err != nil {
			t.Fatal(err)
		}
	}

	code, out := post(t, ts.URL+"/v1/works/resolve", bearerSecret(t, st, u.ID), map[string]any{
		"identifiers": []map[string]string{
			{"kind": "sha256", "value": "aaaa"},
			{"kind": "sha256", "value": "bbbb"},
		},
	})
	if code != http.StatusConflict || out["works"] == nil {
		t.Fatalf("want 409 conflict listing works, got %d %v", code, out)
	}
}

func TestSplitValidatesAndNormalizesAliases(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateWork(ctx,
		store.Work{ID: "w1", UserID: u.ID, CreatedAt: time.Now()},
		&store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w1"},
		[]store.Identifier{
			{Kind: "sha256", Value: "abc123"},
			{Kind: "partial-md5", Value: "ffff"},
		}); err != nil {
		t.Fatal(err)
	}
	token := bearerSecret(t, st, u.ID)

	code, _ := post(t, ts.URL+"/v1/works/w1/split", token, map[string]any{
		"edition_sha": "abc123",
		"aliases": []map[string]string{
			{"kind": "sha256", "value": "different-edition"},
		},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("mismatched sha alias: want 400, got %d", code)
	}

	code, out := post(t, ts.URL+"/v1/works/w1/split", token, map[string]any{
		"edition_sha": " ABC123 ",
		"aliases": []map[string]string{
			{"kind": "partial-md5", "value": " FFFF "},
		},
	})
	if code != http.StatusOK {
		t.Fatalf("normalized split: %d %v", code, out)
	}
	got, err := st.WorkIDByAlias(ctx, u.ID, "partial-md5", "ffff")
	if err != nil || got != out["work_id"] {
		t.Fatalf("normalized alias not moved: work=%q response=%v err=%v", got, out, err)
	}
}

func bearerSecret(t *testing.T, st store.Store, userID string) string {
	t.Helper()
	svc := auth.NewService(st)
	secret, _, err := svc.MintToken(t.Context(), userID, "dev", store.ScopeSet{store.ScopeSync}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

func TestTenantIsolation(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	ua := store.User{ID: "ua", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	ub := store.User{ID: "ub", Name: "bob", Argon2Hash: hash, CreatedAt: time.Now()}
	for _, u := range []store.User{ua, ub} {
		if err := st.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	// Alice has a work.
	if err := st.CreateWork(ctx,
		store.Work{ID: "wa", UserID: ua.ID, CreatedAt: time.Now()}, nil,
		[]store.Identifier{{Kind: "sha256", Value: "aaaa"}}); err != nil {
		t.Fatal(err)
	}
	bobTok := bearerSecret(t, st, ub.ID)

	// Bob cannot see Alice's work's positions (404, not data).
	code, _ := get(t, ts.URL+"/v1/works/wa/positions", bobTok)
	if code != 404 {
		t.Fatalf("cross-user positions: want 404, got %d", code)
	}
	// Bob's changes feed is empty.
	_, out := get(t, ts.URL+"/v1/changes?since=0", bobTok)
	if len(out["ops"].([]any)) != 0 {
		t.Fatalf("cross-user changes leaked: %v", out)
	}
	// Bob resolving Alice's alias creates his own work (per-user works).
	code, out = post(t, ts.URL+"/v1/works/resolve", bobTok, map[string]any{
		"identifiers": []map[string]string{{"kind": "sha256", "value": "aaaa"}},
	})
	if code != 201 || out["work_id"] == "wa" {
		t.Fatalf("cross-user resolve: %d %v", code, out)
	}
}

func TestScopeEnforcement(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}

	svc := auth.NewService(st)
	syncSecret, _, _ := svc.MintToken(ctx, u.ID, "syncdev", store.ScopeSet{store.ScopeSync}, nil)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)

	// read-insights cannot push ops.
	code, _ := post(t, ts.URL+"/v1/ops", roSecret, map[string]any{
		"ops": []map[string]any{{"op_id": "x", "work_id": "w", "client_ts": time.Now().UTC().Format(time.RFC3339Nano), "progression": 0.1}},
	})
	if code != 403 {
		t.Fatalf("read-insights pushing ops: want 403, got %d", code)
	}
	// sync token cannot read insights.
	code, _ = get(t, ts.URL+"/v1/insights/summary", syncSecret)
	if code != 403 {
		t.Fatalf("sync reading insights: want 403, got %d", code)
	}
	// read-insights can read insights.
	code, _ = get(t, ts.URL+"/v1/insights/summary", roSecret)
	if code != 200 {
		t.Fatalf("read-insights summary: want 200, got %d", code)
	}
	// Both describe themselves. GET /v1/token is the one route that
	// requires no scope, so the tokens refused each other's routes above
	// are both allowed here — that is the point of it (ADR-0016).
	for name, secret := range map[string]string{"sync": syncSecret, "read-insights": roSecret} {
		code, out := get(t, ts.URL+"/v1/token", secret)
		if code != 200 || out["scope"] != name {
			t.Fatalf("%s self-read: %d %v", name, code, out)
		}
	}
}

func TestSessionsAndInsights(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, Timezone: "Europe/Paris", CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	syncSecret, _, _ := svc.MintToken(ctx, u.ID, "phone", store.ScopeSet{store.ScopeSync}, nil)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)

	// Work with a known page count.
	w := store.Work{ID: "w1", UserID: u.ID, Title: "Dune", Author: "Frank Herbert", CreatedAt: time.Now()}
	ed := &store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w1", PageCount: ptrI64(300)}
	if err := st.CreateWork(ctx, w, ed, []store.Identifier{{Kind: "sha256", Value: "abc123"}}); err != nil {
		t.Fatal(err)
	}

	current := time.Now().UTC()
	now := time.Date(current.Year(), current.Month(), current.Day(), 12, 0, 0, 0, time.UTC)
	// Two sessions: +0.10 progression over 30 min active each.
	mk := func(id string, start time.Time, sp, ep float64) map[string]any {
		return map[string]any{
			"session_id": id, "work_id": "w1", "edition_sha": "abc123",
			"started_at": start.Format(time.RFC3339Nano), "ended_at": start.Add(30 * time.Minute).Format(time.RFC3339Nano),
			"start_progression": sp, "end_progression": ep,
		}
	}
	code, out := post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{
		"sessions": []map[string]any{
			mk("s1", now.Add(-48*time.Hour), 0.1, 0.2),
			mk("s2", now.Add(-24*time.Hour), 0.2, 0.3),
		},
	})
	if code != 200 {
		t.Fatalf("sessions push: %d %v", code, out)
	}
	// Idempotent re-push.
	code, _ = post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{
		"sessions": []map[string]any{
			mk("s1", now.Add(-48*time.Hour), 0.1, 0.2),
		},
	})
	if code != 200 {
		t.Fatalf("idempotent session re-push: %d", code)
	}
	// Same id, different payload -> 409.
	code, _ = post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{
		"sessions": []map[string]any{mk("s1", now.Add(-48*time.Hour), 0.1, 0.5)},
	})
	if code != 409 {
		t.Fatalf("session id mismatch: want 409, got %d", code)
	}
	// Invalid: ended before started.
	bad := mk("s3", now, 0.3, 0.4)
	bad["ended_at"] = now.Add(-time.Hour).Format(time.RFC3339Nano)
	code, _ = post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{"sessions": []map[string]any{bad}})
	if code != 400 {
		t.Fatalf("inverted session: want 400, got %d", code)
	}

	// Work insights: 0.2 progression x 300 pages = 60 pages, 60 min.
	code, out = get(t, ts.URL+"/v1/insights/works/w1", roSecret)
	if code != 200 {
		t.Fatalf("work insights: %d", code)
	}
	if got := out["total_pages"].(float64); got < 59.9 || got > 60.1 {
		t.Fatalf("pages: %v", got)
	}
	if out["sessions"].(float64) != 2 {
		t.Fatalf("sessions: %v", out["sessions"])
	}

	// All work insights in one request for client dashboards.
	code, out = get(t, ts.URL+"/v1/insights/works", roSecret)
	works, ok := out["works"].([]any)
	if code != 200 || !ok || len(works) != 1 {
		t.Fatalf("all work insights: %d %v", code, out)
	}
	work := works[0].(map[string]any)
	if work["work_id"] != "w1" || work["sessions"].(float64) != 2 || work["last_read_at"] == nil {
		t.Fatalf("work aggregate: %v", work)
	}
	// The name travels with the figures, so a client can list a book it
	// holds no file for rather than dropping it out of a list whose
	// total already counts it.
	if work["title"] != "Dune" || work["author"] != "Frank Herbert" {
		t.Fatalf("work name: %v", work)
	}

	// Summary over 30d.
	code, out = get(t, ts.URL+"/v1/insights/summary?range=30d", roSecret)
	if code != 200 {
		t.Fatalf("summary: %d", code)
	}
	if got := out["total_pages"].(float64); got < 59.9 || got > 60.1 {
		t.Fatalf("summary pages: %v", got)
	}

	// Calendar.
	code, out = get(t, ts.URL+"/v1/insights/calendar", roSecret)
	if code != 200 || len(out["days"].([]any)) != 2 {
		t.Fatalf("calendar: %d %v", code, out)
	}
}

func ptrI64(v int64) *int64 { return &v }

func ptrF64(v float64) *float64 { return &v }

// A range narrows what the totals cover but must never narrow what the
// server knows. The per-book aggregates gain the same window the
// summary already had, so a dashboard's headline and its rows describe
// one span; the streak keeps counting every day on record, because a
// hundred-day run is still a hundred days when you ask about last week.
func TestInsightsRanges(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, Timezone: "UTC", CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	syncSecret, _, _ := svc.MintToken(ctx, u.ID, "phone", store.ScopeSet{store.ScopeSync}, nil)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)

	w := store.Work{ID: "w1", UserID: u.ID, CreatedAt: time.Now()}
	if err := st.CreateWork(ctx, w, &store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w1"},
		[]store.Identifier{{Kind: "sha256", Value: "abc123"}}); err != nil {
		t.Fatal(err)
	}

	current := time.Now().UTC()
	noon := time.Date(current.Year(), current.Month(), current.Day(), 12, 0, 0, 0, time.UTC)
	// Ten consecutive days ending today, plus one session far enough
	// back that a thirty-day window cannot see it.
	sessions := []map[string]any{}
	mk := func(id string, start time.Time, sp, ep float64) map[string]any {
		return map[string]any{
			"session_id": id, "work_id": "w1", "edition_sha": "abc123",
			"started_at":        start.Format(time.RFC3339Nano),
			"ended_at":          start.Add(30 * time.Minute).Format(time.RFC3339Nano),
			"start_progression": sp, "end_progression": ep,
		}
	}
	for day := range 10 {
		sessions = append(sessions, mk(
			fmt.Sprintf("recent-%d", day),
			noon.AddDate(0, 0, -day),
			0.5, 0.5,
		))
	}
	sessions = append(sessions, mk("ancient", noon.AddDate(0, 0, -100), 0.1, 0.2))
	if code, out := post(t, ts.URL+"/v1/sessions", syncSecret,
		map[string]any{"sessions": sessions}); code != 200 {
		t.Fatalf("sessions push: %d %v", code, out)
	}

	// A seven-day window sees seven of the eleven sessions.
	code, out := get(t, ts.URL+"/v1/insights/works/w1?range=7d", roSecret)
	if code != 200 {
		t.Fatalf("ranged work insights: %d %v", code, out)
	}
	if got := out["sessions"].(float64); got != 7 {
		t.Fatalf("7d work sessions: want 7, got %v", got)
	}
	// And a lifetime one, asked for by name, sees all of them.
	code, out = get(t, ts.URL+"/v1/insights/works/w1?range=all", roSecret)
	if code != 200 || out["sessions"].(float64) != 11 {
		t.Fatalf("range=all work sessions: %d %v", code, out["sessions"])
	}
	// No range at all still means lifetime, as it always has.
	code, out = get(t, ts.URL+"/v1/insights/works/w1", roSecret)
	if code != 200 || out["sessions"].(float64) != 11 {
		t.Fatalf("unranged work sessions: %d %v", code, out["sessions"])
	}
	// The collection endpoint honours the same window.
	code, out = get(t, ts.URL+"/v1/insights/works?range=7d", roSecret)
	works, ok := out["works"].([]any)
	if code != 200 || !ok || len(works) != 1 {
		t.Fatalf("ranged works: %d %v", code, out)
	}
	if got := works[0].(map[string]any)["sessions"].(float64); got != 7 {
		t.Fatalf("7d works sessions: want 7, got %v", got)
	}

	// The streak is the reader's, not the window's: ten days either way.
	for _, rng := range []string{"7d", "30d", "all"} {
		code, out = get(t, ts.URL+"/v1/insights/summary?range="+rng, roSecret)
		if code != 200 {
			t.Fatalf("summary %s: %d", rng, code)
		}
		if got := out["streak_days"].(float64); got != 10 {
			t.Fatalf("streak at range=%s: want 10, got %v", rng, got)
		}
	}
	// The totals, unlike the streak, do follow the window.
	code, out = get(t, ts.URL+"/v1/insights/summary?range=7d", roSecret)
	if code != 200 || out["sessions"].(float64) != 7 {
		t.Fatalf("7d summary sessions: %d %v", code, out["sessions"])
	}
	// A bounded answer names the days it counted. Without that a client
	// cannot tell a narrowed total from an old server's lifetime one.
	wantFrom := noon.AddDate(0, 0, -6).Format("2006-01-02")
	wantTo := noon.Format("2006-01-02")
	if out["from"] != wantFrom || out["to"] != wantTo {
		t.Fatalf("summary echo: want %s..%s, got %v..%v", wantFrom, wantTo, out["from"], out["to"])
	}
	if out["range_days"].(float64) != 7 {
		t.Fatalf("7d range_days: %v", out["range_days"])
	}
	code, out = get(t, ts.URL+"/v1/insights/summary?range=all", roSecret)
	if code != 200 || out["sessions"].(float64) != 11 {
		t.Fatalf("all summary sessions: %d %v", code, out["sessions"])
	}
	// Everything on record has no bounds to name, and says so by naming
	// none rather than by quoting a ten-year window it did not mean.
	if _, echoed := out["from"]; echoed {
		t.Fatalf("range=all echoed bounds: %v", out)
	}
	if out["range_days"].(float64) != 0 {
		t.Fatalf("range=all range_days: want 0, got %v", out["range_days"])
	}
	// The collection endpoint echoes on the same terms.
	code, out = get(t, ts.URL+"/v1/insights/works?range=7d", roSecret)
	if code != 200 || out["from"] != wantFrom || out["to"] != wantTo {
		t.Fatalf("works echo: %d %v..%v", code, out["from"], out["to"])
	}
	code, out = get(t, ts.URL+"/v1/insights/works", roSecret)
	if _, echoed := out["from"]; code != 200 || echoed {
		t.Fatalf("unranged works echoed bounds: %d %v", code, out)
	}
	// A span named as days is the same span named as dates.
	code, out = get(t, ts.URL+"/v1/insights/summary?from="+wantFrom+"&to="+wantTo, roSecret)
	if code != 200 || out["sessions"].(float64) != 7 {
		t.Fatalf("dated summary sessions: %d %v", code, out["sessions"])
	}

	// A bounded calendar answers one span in one request and echoes the
	// bounds, so a client can tell it apart from a server that ignored
	// them and replied with this calendar year.
	from := noon.AddDate(0, 0, -100).Format("2006-01-02")
	to := noon.Format("2006-01-02")
	code, out = get(t, ts.URL+"/v1/insights/calendar?from="+from+"&to="+to, roSecret)
	if code != 200 {
		t.Fatalf("bounded calendar: %d %v", code, out)
	}
	if out["from"] != from || out["to"] != to {
		t.Fatalf("calendar echo: want %s..%s, got %v..%v", from, to, out["from"], out["to"])
	}
	if got := len(out["days"].([]any)); got != 11 {
		t.Fatalf("bounded calendar days: want 11, got %d", got)
	}
	// A span the reader did not read in is empty, not the whole year.
	early := noon.AddDate(0, 0, -400).Format("2006-01-02")
	code, out = get(t, ts.URL+"/v1/insights/calendar?from="+early+"&to="+early, roSecret)
	if code != 200 || len(out["days"].([]any)) != 0 {
		t.Fatalf("empty bounded calendar: %d %v", code, out["days"])
	}
	// Nonsense bounds fall back to the year form, and say so by not
	// echoing anything.
	code, out = get(t, ts.URL+"/v1/insights/calendar?from=whenever&to=later", roSecret)
	if code != 200 {
		t.Fatalf("malformed calendar bounds: %d", code)
	}
	if _, echoed := out["from"]; echoed {
		t.Fatalf("malformed bounds echoed as honoured: %v", out)
	}
	if out["year"].(float64) != float64(noon.Year()) {
		t.Fatalf("fallback year: %v", out["year"])
	}
	// A calendar longer than any reader can have is refused rather than
	// walked: one authenticated request must not be able to ask the
	// store for an unbounded history.
	huge := noon.AddDate(-40, 0, 0).Format("2006-01-02")
	if code, _ = get(t, ts.URL+"/v1/insights/calendar?from="+huge+"&to="+to, roSecret); code != 400 {
		t.Fatalf("over-long calendar span: want 400, got %d", code)
	}
}

// A range names calendar days, not a count of hours ending now.
//
// The reader's device works in whole local days, and a headline that
// disagreed with the list beneath it by one partial day would be
// unexplainable. The old spelling reached back N times twenty-four
// hours from the moment of the request, so an evening request counted
// part of an eighth day; these two sessions sit either side of that
// difference.
func TestInsightsRangeIsWholeDays(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, Timezone: "UTC", CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	syncSecret, _, _ := svc.MintToken(ctx, u.ID, "phone", store.ScopeSet{store.ScopeSync}, nil)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)
	if err := st.CreateWork(ctx,
		store.Work{ID: "w1", UserID: u.ID, CreatedAt: time.Now()},
		&store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w1"},
		[]store.Identifier{{Kind: "sha256", Value: "abc123"}}); err != nil {
		t.Fatal(err)
	}

	current := time.Now().UTC()
	midnight := time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)
	at := func(id string, start time.Time) map[string]any {
		return map[string]any{
			"session_id": id, "work_id": "w1", "edition_sha": "abc123",
			"started_at":        start.Format(time.RFC3339Nano),
			"ended_at":          start.Add(20 * time.Minute).Format(time.RFC3339Nano),
			"start_progression": 0.5, "end_progression": 0.5,
		}
	}
	// Just inside the seventh day back, and just outside the eighth.
	inside := midnight.AddDate(0, 0, -6).Add(30 * time.Minute)
	outside := midnight.AddDate(0, 0, -7).Add(22 * time.Hour)
	if code, out := post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{
		"sessions": []map[string]any{at("inside", inside), at("outside", outside)},
	}); code != 200 {
		t.Fatalf("sessions push: %d %v", code, out)
	}

	code, out := get(t, ts.URL+"/v1/insights/summary?range=7d", roSecret)
	if code != 200 {
		t.Fatalf("7d summary: %d %v", code, out)
	}
	if got := out["sessions"].(float64); got != 1 {
		t.Fatalf("7d covers whole days only: want 1 session, got %v", got)
	}
	code, out = get(t, ts.URL+"/v1/insights/works/w1?range=7d", roSecret)
	if code != 200 || out["sessions"].(float64) != 1 {
		t.Fatalf("7d work sessions: %d %v", code, out["sessions"])
	}
	// Eight days reaches the earlier one, which is the proof that it was
	// excluded for being on the wrong day rather than lost.
	code, out = get(t, ts.URL+"/v1/insights/summary?range=8d", roSecret)
	if code != 200 || out["sessions"].(float64) != 2 {
		t.Fatalf("8d summary sessions: %d %v", code, out["sessions"])
	}
}

// A malformed span is not a licence to answer about everything. The
// summary's default is thirty days; a `range` that cannot be read must
// land there rather than on the whole history, which is both the most
// expensive answer the endpoint has and one nobody asked for.
func TestInsightsBadRangeFallsBackToDefault(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, Timezone: "UTC", CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)

	for _, raw := range []string{"wat", "30", "0d", "-3d", "99999d"} {
		code, out := get(t, ts.URL+"/v1/insights/summary?range="+raw, roSecret)
		if code != 200 {
			t.Fatalf("range=%s: %d %v", raw, code, out)
		}
		if got := out["range_days"].(float64); got != 30 {
			t.Fatalf("range=%s: want the 30d default, got range_days=%v", raw, got)
		}
	}
	// The works endpoints have no default, so there a bad span is still
	// the lifetime they answered with before spans existed.
	code, out := get(t, ts.URL+"/v1/insights/works?range=wat", roSecret)
	if code != 200 {
		t.Fatalf("works range=wat: %d %v", code, out)
	}
	if got := out["range_days"].(float64); got != 0 {
		t.Fatalf("works range=wat: want unbounded, got range_days=%v", got)
	}
}

// A sitting that begins before the span and runs into it belongs to one
// day, and both the summary and the per-work rows have to pick the same
// one — otherwise a dashboard showing them together displays a headline
// that its own rows do not add up to.
func TestInsightsStraddlingSessionCountedOnce(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, Timezone: "UTC", CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	syncSecret, _, _ := svc.MintToken(ctx, u.ID, "phone", store.ScopeSet{store.ScopeSync}, nil)
	roSecret, _, _ := svc.MintToken(ctx, u.ID, "ro", store.ScopeSet{store.ScopeReadInsights}, nil)
	if err := st.CreateWork(ctx,
		store.Work{ID: "w1", UserID: u.ID, CreatedAt: time.Now()},
		&store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w1"},
		[]store.Identifier{{Kind: "sha256", Value: "abc123"}}); err != nil {
		t.Fatal(err)
	}

	current := time.Now().UTC()
	midnight := time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)
	// Begins on the day before the window opens, ends inside it.
	start := midnight.AddDate(0, 0, -7).Add(23*time.Hour + 30*time.Minute)
	if code, out := post(t, ts.URL+"/v1/sessions", syncSecret, map[string]any{
		"sessions": []map[string]any{{
			"session_id": "straddle", "work_id": "w1", "edition_sha": "abc123",
			"started_at":        start.Format(time.RFC3339Nano),
			"ended_at":          start.Add(time.Hour).Format(time.RFC3339Nano),
			"start_progression": 0.1, "end_progression": 0.2,
		}},
	}); code != 200 {
		t.Fatalf("sessions push: %d %v", code, out)
	}

	code, summary := get(t, ts.URL+"/v1/insights/summary?range=7d", roSecret)
	if code != 200 {
		t.Fatalf("summary: %d %v", code, summary)
	}
	code, work := get(t, ts.URL+"/v1/insights/works/w1?range=7d", roSecret)
	if code != 200 {
		t.Fatalf("work: %d %v", code, work)
	}
	if summary["sessions"] != work["sessions"] {
		t.Fatalf("summary and work disagree: %v vs %v", summary["sessions"], work["sessions"])
	}
	if summary["total_active_minutes"] != work["total_active_minutes"] {
		t.Fatalf("minutes disagree: %v vs %v",
			summary["total_active_minutes"], work["total_active_minutes"])
	}
	// It ended inside the window, so it counts — the two agreeing on
	// nothing would pass the checks above and prove nothing.
	if summary["sessions"].(float64) != 1 {
		t.Fatalf("sitting ending inside the span should count: %v", summary["sessions"])
	}
	code, collection := get(t, ts.URL+"/v1/insights/works?range=7d", roSecret)
	works, ok := collection["works"].([]any)
	if code != 200 || !ok || len(works) != 1 {
		t.Fatalf("works collection: %d %v", code, collection)
	}
	if works[0].(map[string]any)["sessions"] != work["sessions"] {
		t.Fatalf("collection disagrees with the single work: %v", works[0])
	}
}

// A batch item that names a work the server no longer holds — orphan
// cleanup deleted it — is the one refusal a client can recover from, so
// it answers with the machine-readable code and the exact ids. The
// batch stays atomic: nothing from it is stored.
func TestUnknownWorkRefusal(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	devTok, _, _ := svc.MintToken(ctx, u.ID, "phone", store.ScopeSet{store.ScopeSync}, nil)

	w := store.Work{ID: "w-real", UserID: u.ID, CreatedAt: time.Now()}
	if err := st.CreateWork(ctx, w, &store.Edition{UserID: u.ID, SHA256: "abc123", WorkID: "w-real"},
		[]store.Identifier{{Kind: "sha256", Value: "abc123"}}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	op := func(id, workID string) map[string]any {
		return map[string]any{
			"op_id": id, "work_id": workID, "client_ts": now.Format(time.RFC3339Nano),
			"progression": 0.41,
		}
	}

	// Unknown work in an ops batch: 400 with the structured fields, and
	// the exact ids the client needs to recover.
	code, out := post(t, ts.URL+"/v1/ops", devTok, map[string]any{
		"ops": []map[string]any{op("op-good", "w-real"), op("op-gone", "w-gone")},
	})
	if code != 400 {
		t.Fatalf("unknown work op: want 400, got %d %v", code, out)
	}
	if out["error"] != "op op-gone: unknown work" {
		t.Fatalf("error message changed: %v", out)
	}
	if out["code"] != "unknown_work" || out["work_id"] != "w-gone" || out["op_id"] != "op-gone" || out["item_index"] != 1.0 {
		t.Fatalf("structured fields: %v", out)
	}

	// The batch was atomic: the valid op that rode along is not stored.
	code, out = get(t, ts.URL+"/v1/changes?since=0", devTok)
	if code != 200 || len(out["ops"].([]any)) != 0 {
		t.Fatalf("rejected ops batch must store nothing: %d %v", code, out)
	}

	// Unknown work in a sessions batch: the analogous shape, keyed by
	// session_id.
	sess := func(id, workID string) map[string]any {
		return map[string]any{
			"session_id": id, "work_id": workID,
			"started_at":        now.Add(-time.Hour).Format(time.RFC3339Nano),
			"ended_at":          now.Format(time.RFC3339Nano),
			"start_progression": 0.1, "end_progression": 0.2,
		}
	}
	code, out = post(t, ts.URL+"/v1/sessions", devTok, map[string]any{
		"sessions": []map[string]any{sess("s-good", "w-real"), sess("s-gone", "w-gone")},
	})
	if code != 400 {
		t.Fatalf("unknown work session: want 400, got %d %v", code, out)
	}
	if out["error"] != "session s-gone: unknown work" {
		t.Fatalf("error message changed: %v", out)
	}
	if out["code"] != "unknown_work" || out["work_id"] != "w-gone" || out["session_id"] != "s-gone" {
		t.Fatalf("structured fields: %v", out)
	}

	// Nothing from the rejected session batch was stored either.
	code, out = post(t, ts.URL+"/v1/sessions", devTok, map[string]any{
		"sessions": []map[string]any{sess("s-good", "w-real")},
	})
	if code != 200 {
		t.Fatalf("re-push after rejection: %d %v", code, out)
	}

	// Edition belonging to another work is refused with unknown_edition
	// rather than tripping the deferred FK on commit as a 500.
	wOther := store.Work{ID: "w-other", UserID: u.ID, CreatedAt: time.Now()}
	if err := st.CreateWork(ctx, wOther, &store.Edition{UserID: u.ID, SHA256: "other-sha", WorkID: "w-other"},
		[]store.Identifier{{Kind: "sha256", Value: "other-sha"}}); err != nil {
		t.Fatal(err)
	}
	wrongEdOp := op("op-wrong-ed", "w-real")
	wrongEdOp["edition_sha"] = "other-sha"
	code, out = post(t, ts.URL+"/v1/ops", devTok, map[string]any{
		"ops": []map[string]any{op("op-good-2", "w-real"), wrongEdOp},
	})
	if code != 400 {
		t.Fatalf("unknown edition op: want 400, got %d %v", code, out)
	}
	if out["code"] != "unknown_edition" || out["work_id"] != "w-real" || out["op_id"] != "op-wrong-ed" || out["item_index"] != 1.0 {
		t.Fatalf("unknown edition op fields: %v", out)
	}
	code, out = get(t, ts.URL+"/v1/changes?since=0", devTok)
	if code != 200 || len(out["ops"].([]any)) != 0 {
		t.Fatalf("rejected unknown_edition ops batch must store nothing: %d %v", code, out)
	}

	wrongEdSess := sess("s-wrong-ed", "w-real")
	wrongEdSess["edition_sha"] = "other-sha"
	code, out = post(t, ts.URL+"/v1/sessions", devTok, map[string]any{
		"sessions": []map[string]any{sess("s-good-2", "w-real"), wrongEdSess},
	})
	if code != 400 {
		t.Fatalf("unknown edition session: want 400, got %d %v", code, out)
	}
	if out["code"] != "unknown_edition" || out["work_id"] != "w-real" || out["session_id"] != "s-wrong-ed" || out["item_index"] != 1.0 {
		t.Fatalf("unknown edition session fields: %v", out)
	}

	// Every item-level 400 keeps its message and now also names itself:
	// a code, the item's position, and its id when it had one. A
	// batch-level refusal has no item to name.
	code, out = post(t, ts.URL+"/v1/ops", devTok, map[string]any{"ops": []map[string]any{}})
	if code != 400 || out["error"] != "ops required" || out["code"] != nil {
		t.Fatalf("empty batch: %d %v", code, out)
	}
	code, out = post(t, ts.URL+"/v1/ops", devTok, map[string]any{
		"ops": []map[string]any{op("op-fine", "w-real"), op("op-bad", "")},
	})
	if code != 400 || out["error"] != "op op-bad: work_id required" ||
		out["code"] != "missing_field" || out["item_index"] != 1.0 || out["op_id"] != "op-bad" {
		t.Fatalf("missing work_id: %d %v", code, out)
	}
	bad := sess("s-bad", "w-real")
	bad["ended_at"] = now.Add(-2 * time.Hour).Format(time.RFC3339Nano)
	code, out = post(t, ts.URL+"/v1/sessions", devTok, map[string]any{
		"sessions": []map[string]any{bad},
	})
	if code != 400 || out["error"] != "session s-bad: ended_at before started_at" ||
		out["code"] != "bad_time" || out["item_index"] != 0.0 || out["session_id"] != "s-bad" {
		t.Fatalf("inverted session: %d %v", code, out)
	}
}

func TestSessionRollupPreservesTotals(t *testing.T) {
	_, st := testServer(t)
	ctx := t.Context()
	u := store.User{
		ID: "rollup-user", Name: "rollup-user", Argon2Hash: "x",
		Timezone: "Europe/Paris", KosyncEnabled: true, KopluginEnabled: true,
		CreatedAt: time.Now(),
	}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	w := store.Work{
		ID: "rollup-work", UserID: u.ID, Title: "Old book", CreatedAt: time.Now(),
	}
	ed := store.Edition{
		UserID: u.ID, SHA256: "rollup-edition", WorkID: w.ID, PageCount: ptrI64(462),
	}
	if err := st.CreateWork(ctx, w, &ed, nil); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	ses := store.Session{
		SessionID: "rollup-session", WorkID: w.ID, EditionSHA: &ed.SHA256, DeviceID: "reader",
		StartedAt: old, EndedAt: old.Add(time.Hour), StartProg: 0.1, EndProg: 0.2,
		Origin: store.OriginNative,
	}
	if err := st.AppendSessions(ctx, u.ID, []store.Session{ses}); err != nil {
		t.Fatal(err)
	}

	srv := &Server{St: st}
	srv.rollupSessionsOnce(ctx, 180*24*time.Hour)

	raw, err := st.CurrentSessionsForWork(ctx, u.ID, w.ID, 10)
	if err != nil || len(raw) != 0 {
		t.Fatalf("raw sessions after rollup: %d %v", len(raw), err)
	}
	rollups, err := st.RollupsForWork(ctx, u.ID, w.ID)
	if err != nil || len(rollups) != 1 {
		t.Fatalf("rollups: %+v %v", rollups, err)
	}
	got := rollups[0]
	if got.ActiveSeconds != 3600 || got.SessionCount != 1 ||
		got.Pages < 46.19 || got.Pages > 46.21 ||
		got.ProgDelta < 0.099 || got.ProgDelta > 0.101 {
		t.Fatalf("unexpected totals: %+v", got)
	}
}

// TestAdminScopeNotSelfMintable is a regression test for a privilege
// escalation: POST /v1/tokens accepted scope=admin from any user
// holding an ordinary login credential. Admin scope implies every
// other scope and unlocks the instance-wide admin pages, so it must
// only be mintable by an existing admin (or the admin CLI).
func TestAdminScopeNotSelfMintable(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	hash, _ := auth.HashPassword("hunter2hunter")
	if err := st.CreateUser(ctx, store.User{
		ID: "u1", Name: "alice", Argon2Hash: hash, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	login := func() string {
		code, out := post(t, ts.URL+"/v1/login", "", map[string]string{
			"username": "alice", "password": "hunter2hunter",
		})
		if code != 200 {
			t.Fatalf("login: %d %v", code, out)
		}
		return out["auth_token"].(string)
	}

	code, out := post(t, ts.URL+"/v1/tokens", login(), map[string]string{
		"name": "escalate", "scope": "admin",
	})
	if code != http.StatusForbidden {
		t.Fatalf("self-minted admin token: want 403, got %d %v", code, out)
	}
	if code, out = post(t, ts.URL+"/v1/tokens", login(), map[string]any{
		"name": "hidden escalation", "scopes": []string{"sync", "admin"},
	}); code != http.StatusForbidden {
		t.Fatalf("multi-scope admin escalation: want 403, got %d %v", code, out)
	}
	// Ordinary scopes still work.
	if code, out = post(t, ts.URL+"/v1/tokens", login(), map[string]string{
		"name": "Boox Palma", "scope": "sync",
	}); code != 201 {
		t.Fatalf("sync token: want 201, got %d %v", code, out)
	}

	// An admin account may mint an admin token. Admin is a property of
	// the account (ADR-0013), so the way to become one is the flag, not
	// a token that would have to exist before it could be granted.
	if err := st.SetUserAdmin(ctx, "u1", true); err != nil {
		t.Fatal(err)
	}
	if code, out = post(t, ts.URL+"/v1/tokens", login(), map[string]string{
		"name": "second admin", "scope": "admin",
	}); code != 201 {
		t.Fatalf("admin minting admin: want 201, got %d %v", code, out)
	}
}

// TestRedactPath pins the fix for the koplugin capability secret
// leaking into the server log: LogServerErrors logged r.URL.Path
// verbatim, and the upload handler answers 500 on any store error.
func TestRedactPath(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{
			"/adapter/koplugin/s3cr3tcapability/api/plugin/upload",
			"/adapter/koplugin/[redacted]/api/plugin/upload",
		},
		{"/adapter/koplugin/s3cr3tcapability", "/adapter/koplugin/[redacted]"},
		{"/adapter/koplugin/", "/adapter/koplugin/[redacted]"},
		{"/v1/ops", "/v1/ops"},
		{"/adapter/kosync/syncs/progress", "/adapter/kosync/syncs/progress"},
		{"/ui/settings", "/ui/settings"},
	} {
		if got := RedactPath(tc.in); got != tc.want {
			t.Errorf("RedactPath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

}

// TestServerErrorLogRedactsCapability checks the redaction where it
// matters: through the logging middleware itself.
func TestServerErrorLogRedactsCapability(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := LogServerErrors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	req := httptest.NewRequest("POST",
		"/adapter/koplugin/s3cr3tcapability/api/plugin/upload", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)

	if got := buf.String(); strings.Contains(got, "s3cr3tcapability") {
		t.Fatalf("capability secret leaked into the log: %s", got)
	} else if !strings.Contains(got, "[redacted]") {
		t.Fatalf("path not logged redacted: %s", got)
	}
}
