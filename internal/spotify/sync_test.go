package spotify

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/sqlite"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

func TestTimelineRoundTrip(t *testing.T) {
	m := Timeline{Total: 1000000}
	if m.TextToAudio(.5) != 500000 {
		t.Fatal("not proportional")
	}
	for _, a := range []Anchor{{.2, 230000, 1}, {.7, 730000, 2}, {.45, 410000, 3}, {0, 10000, 4}, {1, 990000, 5}} {
		if err := m.set(a); err != nil {
			t.Fatal(err)
		}
		for i := range 1001 {
			p := float64(i) / 1000
			if math.Abs(m.AudioToText(m.TextToAudio(p))-p) > .000002 {
				t.Fatalf("round trip %v with %v", p, m)
			}
		}
	}
	if m.TextToAudio(.325) != 320000 || m.AudioToText(0) != 0 || m.AudioToText(1000000) != 1 {
		t.Fatal(m)
	}
	if !errors.Is(m.set(Anchor{.3, 800000, 0}), ErrAnchor) {
		t.Fatal("accepted crossing anchors")
	}
	if m.set(Anchor{.45, 420000, 6}) != nil || len(m.Anchors) != 5 || m.TextToAudio(.45) != 420000 {
		t.Fatal("replacement")
	}
}

func TestObserveAndPoll(t *testing.T) {
	var s Snapshot
	chapters := []Chapter{{ID: "intro", DurationMs: 50000}, {ID: "body", DurationMs: 600000, ResumePoint: &ResumePoint{ResumePositionMs: 1000}}, {ID: "end", DurationMs: 10000}}
	if err := s.observe(chapters, player{}); err != nil || s.Listening.Absolute != 51000 || s.moved() {
		t.Fatal("initial observation", s)
	}
	var live player
	live.Item.URI = "spotify:episode:body"
	pos := int64(100000)
	live.Progress = &pos
	if s.observe(chapters, live) != nil || s.moved() {
		t.Fatal("jitter")
	}
	pos = 181000
	if s.observe(chapters, live) != nil || !s.moved() || s.moved() {
		t.Fatal("cumulative movement")
	}
	live.Item.URI = "spotify:episode:end"
	pos = 500
	if s.observe(chapters, live) != nil || !s.moved() || s.Listening.Absolute != 650500 {
		t.Fatal("chapter transition")
	}
	next := append([]Chapter(nil), chapters...)
	next[2].ResumePoint = &ResumePoint{FullyPlayed: true}
	if s.observe(next, player{}) != nil || !s.moved() || s.Listening.Absolute != s.Total {
		t.Fatal("completion")
	}
	live.Item.URI = "spotify:episode:intro"
	if s.observe(next, live) != nil || s.moved() || s.Listening.Absolute != 500 {
		t.Fatal("re-listen")
	}
}

func TestPlayerRequestAndBackoff(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URIs     []string
			Position int64 `json:"position_ms"`
		}
		if r.Method != "PUT" || r.URL.Path != "/v1/me/player/play" || json.NewDecoder(r.Body).Decode(&body) != nil || len(body.URIs) != 1 || body.URIs[0] != "spotify:episode:test" || body.Position != 125000 {
			t.Error("wrong playback request")
		}
		switch r.Header.Get("Authorization") {
		case "Bearer ok":
			w.WriteHeader(204)
		case "Bearer restricted":
			w.WriteHeader(403)
		default:
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(429)
		}
	}))
	defer srv.Close()
	c := NewClient("client")
	c.APIBase = srv.URL
	p := Place{ID: "test", Offset: 125000}
	if c.play(t.Context(), "ok", p) != nil || c.play(t.Context(), "restricted", p) == nil {
		t.Fatal("playback")
	}
	if !errors.Is(c.play(t.Context(), "limited", p), ErrRateLimited) || !errors.Is(c.play(t.Context(), "ok", p), ErrRateLimited) {
		t.Fatal("backoff")
	}
}

func TestSavedMatch(t *testing.T) {
	a := Audiobook{Name: "Étoile !", Authors: []string{"J. Smith"}, Languages: []string{"fr-FR"}}
	if !a.Exact("Etoile", "J Smith", []string{"fr"}) || a.Exact("Etoile", "J Smith", []string{"en"}) || a.Exact("Etoile 2", "J Smith", []string{"fr"}) {
		t.Fatal("confidence")
	}
}

func TestSavedAudiobookWrapperAndPagination(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/v1/me/audiobooks" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("offset") == "0" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []any{map[string]any{"audiobook": map[string]any{"id": "first", "name": "Other"}}},
				"next":  srvURLForPage(r, 1),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []any{map[string]any{"added_at": "2026-01-01T00:00:00Z", "audiobook": map[string]any{
				"id": "saved-id", "name": "The Book", "authors": []any{map[string]any{"name": "An Author"}},
			}}, map[string]any{"id": "direct-id", "name": "The Book"}},
			"next": nil,
		})
	}))
	defer srv.Close()
	c := NewClient("client")
	c.APIBase = srv.URL
	books, err := c.saved(t.Context(), "token", "The Book")
	if err != nil || len(books) != 2 || books[0].ID != "saved-id" || books[1].ID != "direct-id" || !books[0].Saved || !books[1].Saved || requests != 2 {
		t.Fatalf("books = %+v, requests = %d, err = %v", books, requests, err)
	}
}

func srvURLForPage(r *http.Request, offset int) string {
	return "http://" + r.Host + "/v1/me/audiobooks?limit=50&offset=" + strconv.Itoa(offset)
}

func TestPersonalClientRateLimitsAreSeparate(t *testing.T) {
	const audiobookID = "2PrNvlto13ivFjDSF0ltuI"
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Authorization") == "Bearer limited" {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": audiobookID, "name": "Book"})
	}))
	defer srv.Close()
	s := &Service{Client: NewClient("default")}
	s.Client.APIBase = srv.URL
	first := s.clientForID("personal-a")
	other := s.clientForID("personal-b")
	if _, err := first.Audiobook(t.Context(), "limited", audiobookID); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("first rate limit = %v", err)
	}
	if _, err := s.clientForID("personal-a").Audiobook(t.Context(), "ok", audiobookID); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("same app bypassed pause: %v", err)
	}
	if _, err := other.Audiobook(t.Context(), "ok", audiobookID); err != nil {
		t.Fatalf("other app blocked: %v", err)
	}
	if _, err := s.clientForID("").Audiobook(t.Context(), "ok", audiobookID); err != nil {
		t.Fatalf("default app blocked: %v", err)
	}
	if requests.Load() != 3 {
		t.Fatalf("requests = %d, want 3", requests.Load())
	}
}

func TestRateLimitKeepsLongestDeadline(t *testing.T) {
	c := NewClient("app")
	limited := func(retryAfter string) *http.Response {
		h := http.Header{}
		if retryAfter != "" {
			h.Set("Retry-After", retryAfter)
		}
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: h}
	}
	if err := c.rateLimit(limited("600")); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("first 429 = %v", err)
	}
	long := c.pause.Load()
	if err := c.rateLimit(limited("1")); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("second 429 = %v", err)
	}
	if c.pause.Load() != long {
		t.Fatalf("a shorter 429 shortened the cooldown to %v", time.Until(time.Unix(0, c.pause.Load())))
	}
	if err := c.rateLimit(limited("1200")); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("third 429 = %v", err)
	}
	if c.pause.Load() <= long {
		t.Fatal("a longer 429 did not extend the cooldown")
	}
	var limit RateLimitError
	if err := c.ready(); !errors.As(err, &limit) || limit.RetryAfter < 10*time.Minute {
		t.Fatalf("ready = %v, want the surviving long cooldown", err)
	}
}

// A 429 belongs to one Spotify application, so it must not stop the poll
// from reaching a reader whose app is still answering.
func TestPollContinuesPastRateLimitedApp(t *testing.T) {
	st, err := sqlite.Open(filepath.Join(t.TempDir(), "poll.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := t.Context()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	folder := storetest.MkFolder(t, st, "poll", store.FolderPlain)
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := st.ReconcileFolder(ctx, folder.ID, []store.ObservedBook{{
		RelativePath: "poll.epub", SizeBytes: 1, MTime: now, ContentSHA256: "sha-poll",
		Title: "Poll", MediaType: "application/epub+zip",
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	bookList, err := st.ListCatalogBooks(ctx, "", folder.ID, nil, 10)
	if err != nil || len(bookList) != 1 {
		t.Fatalf("ListCatalogBooks = %+v, %v", bookList, err)
	}
	key := bytes.Repeat([]byte("k"), 32)
	var userIDs []string
	for _, r := range []struct{ name, clientID, token string }{
		{"poll-a", "app-a", "refresh-a"},
		{"poll-b", "app-b", "refresh-b"},
	} {
		u := storetest.MkUser(t, st, r.name)
		userIDs = append(userIDs, u.ID)
		work := store.Work{ID: "work-" + r.name, UserID: u.ID, Title: "Poll", CreatedAt: now}
		if _, err := st.ResolveCatalogBookWork(ctx, u.ID, bookList[0].ID, work, nil, nil, true, now); err != nil {
			t.Fatal(err)
		}
		if _, err := st.AppendOps(ctx, u.ID, "device", []store.Op{{
			OpID: "op-" + r.name, WorkID: work.ID, ClientTS: now, Progression: .4, Origin: store.OriginNative,
		}}); err != nil {
			t.Fatal(err)
		}
		enc, err := EncryptToken(key, r.token)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.PutSpotifyToken(ctx, store.SpotifyToken{
			UserID: u.ID, ClientID: r.clientID, RefreshTokenEnc: enc, UpdatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
		if err := st.PutSpotifyBookLink(ctx, store.SpotifyBookLink{
			UserID: u.ID, BookID: bookList[0].ID, SpotifyAudiobookID: "2PrNvlto13ivFjDSF0ltuI",
			Title: "Poll", CreatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
	}

	var answered atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at-" + r.FormValue("client_id")})
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer at-app-a":
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		case "Bearer at-app-b":
			answered.Add(1)
		default:
			t.Errorf("unexpected authorization %q", r.Header.Get("Authorization"))
		}
		if strings.HasSuffix(r.URL.Path, "/chapters") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []any{map[string]any{"id": "chapter", "duration_ms": 600000}},
				"total": 1, "next": nil,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}))
	defer srv.Close()

	s := &Service{Store: st, Client: NewClient("default"), key: key}
	s.Client.AccountsBase = srv.URL
	s.Client.APIBase = srv.URL
	if err := s.Poll(ctx, ""); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("Poll = %v, want the rate limit reported", err)
	}
	if answered.Load() < 2 {
		t.Fatalf("the other application was polled %d times, want 2 Spotify requests", answered.Load())
	}
	fine, err := st.SpotifyBookLink(ctx, userIDs[1], bookList[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fine.State, "synced") {
		t.Fatalf("the readable application did not sync: %q", fine.State)
	}
	blocked, err := st.SpotifyBookLink(ctx, userIDs[0], bookList[0].ID)
	if err != nil || strings.Contains(blocked.State, "synced") {
		t.Fatalf("the rate-limited application recorded a sync: %q %v", blocked.State, err)
	}
}
