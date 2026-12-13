package webui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

const spotifyTestAudiobookID = "2PrNvlto13ivFjDSF0ltuI"

func newFakeSpotifyServer(t *testing.T) *httptest.Server {
	t.Helper()
	const abID = spotifyTestAudiobookID
	fakeSpotify := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			_ = r.ParseForm()
			switch r.FormValue("grant_type") {
			case "authorization_code":
				_ = json.NewEncoder(w).Encode(spotify.TokenResponse{
					AccessToken:  "at-1",
					RefreshToken: "rt-1",
					ExpiresIn:    3600,
				})
			case "refresh_token":
				if r.FormValue("refresh_token") != "rt-1" {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
					return
				}
				_ = json.NewEncoder(w).Encode(spotify.TokenResponse{
					AccessToken: "at-2",
					ExpiresIn:   3600,
				})
			default:
				http.Error(w, "bad grant", http.StatusBadRequest)
			}
		case "/v1/search":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"audiobooks": map[string]any{
					"items": []map[string]any{{
						"id":             abID,
						"name":           "La dernière arche",
						"authors":        []map[string]string{{"name": "Romain Benassaya"}},
						"total_chapters": 3,
					}},
				},
			})
		case "/v1/audiobooks/" + abID:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":             abID,
				"name":           "La dernière arche",
				"authors":        []map[string]string{{"name": "Romain Benassaya"}},
				"total_chapters": 3,
			})
		case "/v1/audiobooks/" + abID + "/chapters":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 3,
				"next":  nil,
				"items": []spotify.Chapter{
					{ID: "c1", Name: "Chapitre 1", DurationMs: 100000, ResumePoint: &spotify.ResumePoint{FullyPlayed: true}},
					{ID: "c2", Name: "Chapitre 2", DurationMs: 100000, ResumePoint: &spotify.ResumePoint{ResumePositionMs: 50000}},
					{ID: "c3", Name: "Chapitre 3", DurationMs: 100000, ResumePoint: &spotify.ResumePoint{}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fakeSpotify.Close)
	return fakeSpotify
}

type spotifyTestEnv struct {
	ts     *httptest.Server
	st     store.Store
	spSrv  *spotify.Service
	alice  store.User
	bookID string
}

func aligningSpotifyBookLoader(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error) {
	return []audiomap.BookChapter{
		{Title: "Chapitre 1", Href: "ch1.xhtml", Start: 0.0, End: 0.3},
		{Title: "Chapitre 2", Href: "ch2.xhtml", Start: 0.3, End: 0.7},
		{Title: "Chapitre 3", Href: "ch3.xhtml", Start: 0.7, End: 1.0},
	}, spotifyTestResources, nil
}

var spotifyTestResources = []audiomap.Resource{
	{Href: "ch1.xhtml", Start: 0.0, End: 0.3},
	{Href: "ch2.xhtml", Start: 0.3, End: 0.7},
	{Href: "ch3.xhtml", Start: 0.7, End: 1.0},
}

// unalignableSpotifyBookLoader names two chapters for a three-chapter
// audiobook, so chapter alignment fails and only the whole-book estimate
// can map a position.
func unalignableSpotifyBookLoader(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error) {
	return []audiomap.BookChapter{
		{Title: "Chapitre 1", Href: "ch1.xhtml", Start: 0.0, End: 0.5},
		{Title: "Chapitre 2", Href: "ch2.xhtml", Start: 0.5, End: 1.0},
	}, spotifyTestResources, nil
}

func newSpotifyTestEnv(
	t *testing.T, fakeSpotify *httptest.Server,
	loader func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error),
) *spotifyTestEnv {
	t.Helper()
	var spSrv *spotify.Service
	ts, st := testServerCfg(t, func(cfg *config.Config) {
		cfg.Spotify = config.SpotifyConfig{
			ClientID: "test-client-id",
			TokenKey: strings.Repeat("11", 32),
		}
	}, func(s *Server) {
		var err error
		spSrv, err = spotify.NewService(s.St, s.Cfg.Spotify)
		if err != nil {
			t.Fatal(err)
		}
		spSrv.Client.AccountsBase = fakeSpotify.URL
		spSrv.Client.APIBase = fakeSpotify.URL
		spSrv.SetBookLoader(loader)
		s.Spotify = spSrv
	})

	ctx := context.Background()
	now := time.Now().UTC()

	// Seed a second user without folder access for isolation tests.
	bobHash, err := auth.HashPassword("bob-secret-pw")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(ctx, store.User{
		ID: "bob-id", Name: "bob", Argon2Hash: bobHash, Timezone: "UTC", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	// Seed a folder + EPUB book granted to alice (the default testServer user).
	alice, err := st.UserByName(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	folder := store.Folder{
		ID: "f1", Name: "Books", RootPath: "/tmp/books", Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateFolder(ctx, folder); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignUserFolder(ctx, alice.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ReconcileFolder(ctx, folder.ID, []store.ObservedBook{{
		RelativePath:  "arche.epub",
		SizeBytes:     500,
		MTime:         now,
		ContentSHA256: "sha-v1",
		Title:         "La dernière arche",
		MediaType:     "application/epub+zip",
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := st.ListCatalogBooks(ctx, alice.ID, folder.ID, nil, 10)
	if err != nil || len(books) != 1 {
		t.Fatalf("ListCatalogBooks = %+v, %v", books, err)
	}
	bookID := books[0].ID
	return &spotifyTestEnv{ts: ts, st: st, spSrv: spSrv, alice: alice, bookID: bookID}
}

func TestSpotifyOAuthAndResumeFlow(t *testing.T) {
	const abID = spotifyTestAudiobookID
	fakeSpotify := newFakeSpotifyServer(t)
	env := newSpotifyTestEnv(t, fakeSpotify, aligningSpotifyBookLoader)
	ts, st, spSrv, alice, bookID := env.ts, env.st, env.spSrv, env.alice, env.bookID
	ctx := context.Background()

	aliceCookie := loginCookie(t, ts)
	bobCookie := loginCookieAs(t, ts, "bob", "bob-secret-pw")

	// Settings page shows Connect Spotify button.
	code, html := page(t, ts, aliceCookie, "/ui/settings")
	if code != 200 || !strings.Contains(html, "Connect Spotify") {
		t.Fatalf("settings = %d, missing Connect Spotify", code)
	}
	csrf := extractCSRF(t, html)

	// CSRF enforced on connect.
	if status, _ := postForm(t, ts, aliceCookie, "/ui/spotify/connect", url.Values{}); status != http.StatusForbidden {
		t.Fatalf("connect without CSRF = %d, want 403", status)
	}

	// Start PKCE connect -> redirects to fakeSpotify /authorize with state.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/ui/spotify/connect",
		strings.NewReader(url.Values{"client_id": {strings.Repeat("a", 32)}, "csrf": {csrf}, "return_to": {"/ui/books/" + bookID}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(aliceCookie)
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("connect status = %d, want 303", resp.StatusCode)
	}
	authLoc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := authLoc.Query().Get("state")
	if authLoc.Query().Get("client_id") != strings.Repeat("a", 32) || state == "" || authLoc.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("bad authorize URL: %s", authLoc)
	}

	// Simulate cross-site SameSite=Strict arrival: first hit has NO cookie
	// and must return the same-origin meta-refresh bounce without consuming state.
	noCookieReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/ui/spotify/callback?code=ok-code&state="+url.QueryEscape(state), nil)
	noCookieResp, err := noRedirect().Do(noCookieReq)
	if err != nil {
		t.Fatal(err)
	}
	bounceBody, _ := io.ReadAll(noCookieResp.Body)
	noCookieResp.Body.Close()
	if noCookieResp.StatusCode != http.StatusOK || !strings.Contains(string(bounceBody), `http-equiv="refresh"`) || !strings.Contains(string(bounceBody), "bounced=1") ||
		!strings.Contains(string(bounceBody), `url=callback?`) || strings.Contains(string(bounceBody), "/ui/") {
		t.Fatalf("cross-site bounce = %d, body=%s", noCookieResp.StatusCode, string(bounceBody))
	}

	// Second hit (same-origin bounce) carries alice's SameSite=Strict cookie and completes OAuth.
	cbReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/ui/spotify/callback?bounced=1&code=ok-code&state="+url.QueryEscape(state), nil)
	cbReq.AddCookie(aliceCookie)
	cbResp, err := noRedirect().Do(cbReq)
	if err != nil {
		t.Fatal(err)
	}
	cbResp.Body.Close()
	if cbResp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(cbResp.Header.Get("Location"), "../books/"+bookID) {
		t.Fatalf("callback = %d %q", cbResp.StatusCode, cbResp.Header.Get("Location"))
	}

	// State replay must be rejected.
	replayReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/ui/spotify/callback?code=ok-code&state="+url.QueryEscape(state), nil)
	replayReq.AddCookie(aliceCookie)
	replayResp, err := noRedirect().Do(replayReq)
	if err != nil {
		t.Fatal(err)
	}
	replayResp.Body.Close()
	if !strings.Contains(replayResp.Header.Get("Location"), "problem=") {
		t.Fatalf("expected replay rejection flash, got %q", replayResp.Header.Get("Location"))
	}

	// Bob (no folder grant) cannot link alice's book.
	_, bobSettings := page(t, ts, bobCookie, "/ui/settings")
	bobCSRF := extractCSRF(t, bobSettings)
	if status, _ := postForm(t, ts, bobCookie, "/ui/books/"+bookID+"/spotify/link", url.Values{
		"csrf": {bobCSRF}, "spotify_url": {abID},
	}); status != http.StatusNotFound {
		t.Fatalf("bob link ungranted book = %d, want 404", status)
	}

	stored, err := st.SpotifyToken(ctx, alice.ID)
	if err != nil || stored.ClientID != strings.Repeat("a", 32) {
		t.Fatal("personal client ID not saved")
	}
	// Alice searches Spotify from book page (htmx).
	postHTMX := func(path string, form url.Values) (int, http.Header, string) {
		t.Helper()
		r, _ := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		if strings.HasSuffix(path, "/search") {
			r.Header.Set("HX-Target", "spotify-search-results")
		}
		r.AddCookie(aliceCookie)
		res, err := noRedirect().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, res.Header, string(b)
	}

	// Non-htmx POST to search must render the book page with results (not redirect away).
	status, nonHTMXSearch := postForm(t, ts, aliceCookie, "/ui/books/"+bookID+"/spotify/search", url.Values{"csrf": {csrf}})
	if status != 200 || !strings.Contains(nonHTMXSearch, "La dernière arche") || !strings.Contains(nonHTMXSearch, abID) {
		t.Fatalf("non-htmx search = %d, missing results", status)
	}

	status, _, searchHTML := postHTMX("/ui/books/"+bookID+"/spotify/search", url.Values{"csrf": {csrf}, "q": {"La dernière"}})
	if status != 200 || !strings.Contains(searchHTML, "La dernière arche") || !strings.Contains(searchHTML, abID) {
		t.Fatalf("search = %d, body=%s", status, searchHTML)
	}
	if strings.Contains(searchHTML, "../../../books/") || strings.Contains(searchHTML, `id="spotify-card"`) {
		t.Fatalf("htmx response must replace just the results at the right prefix: %s", searchHTML)
	}
	if _, err := st.SpotifyBookLink(ctx, alice.ID, bookID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("search created a pairing: %v", err)
	}

	// Alice links the audiobook.
	status, _, linkHTML := postHTMX("/ui/books/"+bookID+"/spotify/link", url.Values{
		"csrf": {csrf}, "spotify_url": {"https://open.spotify.com/audiobook/" + abID + "?si=xyz"},
	})
	if status != 200 || !strings.Contains(linkHTML, "Preview EPUB position from audio") {
		t.Fatalf("link = %d, body=%s", status, linkHTML)
	}

	// Alice previews Preview EPUB position from audio.
	status, _, prevHTML := postHTMX("/ui/books/"+bookID+"/spotify/preview", url.Values{"csrf": {csrf}})
	if status != 200 || !strings.Contains(prevHTML, "Chapitre 2") || !strings.Contains(prevHTML, "50%") {
		t.Fatalf("preview = %d, body=%s", status, prevHTML)
	}
	reToken := regexp.MustCompile(`name="preview_token" value="([^"]+)"`)
	m := reToken.FindStringSubmatch(prevHTML)
	if len(m) != 2 {
		t.Fatalf("preview_token not found in %s", prevHTML)
	}
	previewToken := m[1]

	// Apply once ("Move & Read") -> HX-Redirect to the reader, relative to the book page.
	status, hdr, _ := postHTMX("/ui/books/"+bookID+"/spotify/apply", url.Values{
		"csrf": {csrf}, "preview_token": {previewToken}, "candidate_index": {"0"}, "open_reader": {"1"},
	})
	if status != http.StatusNoContent || hdr.Get("HX-Redirect") != "../books/"+bookID+"/read" {
		t.Fatalf("apply = %d, HX-Redirect=%q", status, hdr.Get("HX-Redirect"))
	}

	// Apply a second time with the same preview -> idempotent (still 1 op, no duplicate).
	status, _, _ = postHTMX("/ui/books/"+bookID+"/spotify/apply", url.Values{
		"csrf": {csrf}, "preview_token": {previewToken}, "candidate_index": {"0"}, "open_reader": {"0"},
	})
	if status != http.StatusNoContent {
		t.Fatalf("duplicate apply = %d, want 204", status)
	}
	ubw, err := st.UserBookWork(ctx, alice.ID, bookID)
	if err != nil {
		t.Fatal(err)
	}
	ops, err := st.Positions(ctx, alice.ID, ubw.WorkID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 1 {
		t.Fatalf("expected 1 op after duplicate apply, got %d", len(ops))
	}
	if ops[0].Progression < 0.49 || ops[0].Progression > 0.51 {
		t.Fatalf("op progression = %v, want ~0.50", ops[0].Progression)
	}

	// Disconnect removes stored token.
	status, discBody := postForm(t, ts, aliceCookie, "/ui/spotify/disconnect", url.Values{"csrf": {csrf}})
	if status != http.StatusOK || !strings.Contains(discBody, "Spotify disconnected.") {
		t.Fatalf("disconnect = %d, missing confirmation", status)
	}
	if conn, err := spSrv.Connected(ctx, alice.ID); err != nil || conn {
		t.Fatalf("still connected after disconnect: %v, %v", conn, err)
	}
}

// spotifyTestSession is a signed-in alice with a stored Spotify credential.
type spotifyTestSession struct {
	*spotifyTestEnv
	cookie *http.Cookie
	csrf   string
}

func newSpotifySession(t *testing.T, loader func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error)) *spotifyTestSession {
	t.Helper()
	env := newSpotifyTestEnv(t, newFakeSpotifyServer(t), loader)
	if err := env.spSrv.SaveRefreshToken(context.Background(), env.alice.ID, "rt-1"); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, env.ts)
	_, settings := page(t, env.ts, cookie, "/ui/settings")
	return &spotifyTestSession{spotifyTestEnv: env, cookie: cookie, csrf: extractCSRF(t, settings)}
}

func (e *spotifyTestSession) post(t *testing.T, path string, form url.Values, htmx bool) (int, http.Header, string) {
	t.Helper()
	form.Set("csrf", e.csrf)
	r, _ := http.NewRequest(http.MethodPost, e.ts.URL+path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if htmx {
		r.Header.Set("HX-Request", "true")
	}
	r.AddCookie(e.cookie)
	res, err := noRedirect().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, string(b)
}

func (e *spotifyTestSession) link(t *testing.T) {
	t.Helper()
	status, _, body := e.post(t, "/ui/books/"+e.bookID+"/spotify/link",
		url.Values{"spotify_url": {spotifyTestAudiobookID}}, true)
	if status != http.StatusOK || !strings.Contains(body, "Preview EPUB position from audio") {
		t.Fatalf("link = %d, body=%s", status, body)
	}
}

var spotifyPreviewTokenRe = regexp.MustCompile(`name="preview_token" value="([^"]+)"`)

func (e *spotifyTestSession) preview(t *testing.T, extra url.Values) (token, body string) {
	t.Helper()
	form := url.Values{}
	for k, v := range extra {
		form[k] = v
	}
	status, _, body := e.post(t, "/ui/books/"+e.bookID+"/spotify/preview", form, true)
	if status != http.StatusOK {
		t.Fatalf("preview = %d, body=%s", status, body)
	}
	if m := spotifyPreviewTokenRe.FindStringSubmatch(body); len(m) == 2 {
		token = m[1]
	}
	return token, body
}

func (e *spotifyTestSession) opCount(t *testing.T) int {
	t.Helper()
	ctx := context.Background()
	ubw, err := e.st.UserBookWork(ctx, e.alice.ID, e.bookID)
	if err != nil {
		t.Fatal(err)
	}
	ops, err := e.st.Positions(ctx, e.alice.ID, ubw.WorkID, 20)
	if err != nil {
		t.Fatal(err)
	}
	return len(ops)
}

// TestSpotifyFreshPreviewOfUnchangedBookmarkApplies: the op id is derived
// per preview, so confirming a second preview taken later of the very same
// bookmark appends a new op instead of colliding with the first one, while
// confirming one preview twice is still a single op.
func TestSpotifyFreshPreviewOfUnchangedBookmarkApplies(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	e.link(t)
	apply := func(token string) int {
		status, _, _ := e.post(t, "/ui/books/"+e.bookID+"/spotify/apply", url.Values{
			"preview_token": {token}, "candidate_index": {"0"}, "open_reader": {"0"},
		}, true)
		return status
	}

	first, _ := e.preview(t, nil)
	if first == "" {
		t.Fatal("no preview token")
	}
	if status := apply(first); status != http.StatusNoContent {
		t.Fatalf("first apply = %d, want 204", status)
	}
	if n := e.opCount(t); n != 1 {
		t.Fatalf("ops after first apply = %d, want 1", n)
	}

	// PreviewedAt is truncated to the second; wait so the second preview
	// really carries a different client timestamp, as it would in use.
	time.Sleep(1100 * time.Millisecond)
	second, _ := e.preview(t, nil)
	if second == "" || second == first {
		t.Fatalf("second preview token = %q (first %q)", second, first)
	}
	if status := apply(second); status != http.StatusNoContent {
		t.Fatalf("apply of a fresh preview = %d, want 204", status)
	}
	if n := e.opCount(t); n != 2 {
		t.Fatalf("ops after second preview apply = %d, want 2", n)
	}

	for _, token := range []string{first, second} {
		if status := apply(token); status != http.StatusNoContent {
			t.Fatalf("duplicate apply = %d, want 204", status)
		}
	}
	if n := e.opCount(t); n != 2 {
		t.Fatalf("ops after duplicate applies = %d, want still 2", n)
	}
}

func TestSpotifyWholeBookEstimateNeedsConfirmation(t *testing.T) {
	e := newSpotifySession(t, unalignableSpotifyBookLoader)
	e.link(t)

	_, body := e.preview(t, nil)
	for _, want := range []string{
		"Estimate across whole book",
		`name="confirm_whole_book"`,
		`for="spotify-confirm-whole-book"`,
		"This audiobook covers the whole book",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("unaligned preview lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, `name="confirm_whole_book" value="1" checked`) {
		t.Fatal("confirmation checkbox must start unchecked")
	}

	token, body := e.preview(t, url.Values{"linear": {"1"}})
	if token != "" || !strings.Contains(body, "Confirm the audiobook covers the whole book to estimate.") {
		t.Fatalf("linear without confirmation: token=%q body=%s", token, body)
	}

	token, body = e.preview(t, url.Values{"linear": {"1"}, "confirm_whole_book": {"1"}})
	if token == "" || !strings.Contains(body, "Whole-book estimate") {
		t.Fatalf("linear with confirmation: token=%q body=%s", token, body)
	}
}

func TestSpotifyPostRedirectsStayUnderTheProxyPrefix(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	e.link(t)
	token, _ := e.preview(t, nil)

	status, hdr, _ := e.post(t, "/ui/books/"+e.bookID+"/spotify/apply", url.Values{
		"preview_token": {token}, "candidate_index": {"0"}, "open_reader": {"0"},
	}, false)
	wantApply := "../../../books/" + e.bookID + "?notice=Position+updated+from+Spotify."
	if status != http.StatusSeeOther || hdr.Get("Location") != wantApply {
		t.Fatalf("apply = %d Location %q, want %q", status, hdr.Get("Location"), wantApply)
	}

	status, hdr, _ = e.post(t, "/ui/spotify/disconnect", url.Values{}, false)
	if status != http.StatusSeeOther || hdr.Get("Location") != "../settings?notice=Spotify+disconnected." {
		t.Fatalf("disconnect = %d Location %q", status, hdr.Get("Location"))
	}

	// No session on the second arrival from Spotify: back to login, relative.
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/ui/spotify/callback?bounced=1", nil)
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "../login" {
		t.Fatalf("sessionless callback = %d Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestSafeSpotifyReturnTo(t *testing.T) {
	for raw, want := range map[string]string{
		"/ui/settings":                 "settings",
		"/ui/books/abc":                "books/abc",
		"/ui/books/abc?x=1":            "books/abc?x=1",
		"":                             "settings",
		"/ui/":                         "settings",
		"//evil.example/ui/":           "settings",
		"https://evil.example/ui/x":    "settings",
		"/ui//evil.example":            "settings",
		"/ui/../admin":                 "settings",
		"/ui/books/../../x":            "settings",
		"/ui/%2e%2e/x":                 "settings",
		"/ui/books\\x":                 "settings",
		"/ui/books/a\r\nSet-Cookie: x": "settings",
		"/ui/https://evil.example":     "settings",
		"/elsewhere":                   "settings",
	} {
		if got := safeSpotifyReturnTo(raw); got != want {
			t.Errorf("safeSpotifyReturnTo(%q) = %q, want %q", raw, got, want)
		}
	}
}

// A redirect back to a book page carries the message once, at page level;
// the Spotify card must not repeat it.
func TestSpotifyFlashAppearsOnceOnBookPage(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	for _, tc := range []struct{ query, msg string }{
		{"notice=Linked+to+Spotify.", "Linked to Spotify."},
		{"problem=Something+odd+happened.", "Something odd happened."},
	} {
		_, html := page(t, e.ts, e.cookie, "/ui/books/"+e.bookID+"?"+tc.query)
		if n := strings.Count(html, tc.msg); n != 1 {
			t.Errorf("%q appears %d times, want 1", tc.msg, n)
		}
	}
}

func TestSpotifyPasteLinkInputHasLabel(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	_, html := page(t, e.ts, e.cookie, "/ui/books/"+e.bookID)
	if !strings.Contains(html, `id="spotify-link-url"`) || !strings.Contains(html, `for="spotify-link-url"`) {
		t.Fatalf("paste input has no associated label:\n%s", html)
	}
}

func TestSpotifySwitchAndAlign(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	e.link(t)
	post := func(action string, form url.Values) string {
		form.Set("action", action)
		code, _, body := e.post(t, "/ui/books/"+e.bookID+"/spotify/action", form, true)
		if code != 200 || strings.Contains(body, `class="error"`) {
			t.Fatalf("%s: %d %s", action, code, body)
		}
		return body
	}
	if !strings.Contains(post("check", url.Values{}), "Save alignment") {
		t.Fatal("missing alignment preview")
	}
	post("sync", url.Values{})
	post("sync", url.Values{})
	if e.opCount(t) != 1 {
		t.Fatal("expected one position")
	}
	if !strings.Contains(post("resume", url.Values{}), "open.spotify.com/episode/c2?t=50") {
		t.Fatal("missing fallback")
	}
	run := func(action string) spotify.Status {
		st, err := e.spSrv.Run(t.Context(), e.alice.ID, e.bookID, spotify.Command{Action: action})
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := run("check")
	if st.Reading != .5 {
		t.Fatal(st)
	}
	code, _, body := e.post(t, "/ui/books/"+e.bookID+"/spotify/action", url.Values{
		"action": {"align"}, "checked": {st.Checked}, "reading": {"0.5"}, "time": {"1:15"},
	}, true)
	if code != 200 || !strings.Contains(body, "Check the chapter and timestamp.") || len(run("status").Anchors) != 0 {
		t.Fatal("a time without a chapter must not silently align to the paused position")
	}
	post("align", url.Values{"checked": {st.Checked}, "reading": {"0.5"}, "chapter": {"c2"}, "time": {"1:15"}})
	if st = run("status"); st.Target.Offset != 75000 || len(st.Anchors) != 1 {
		t.Fatal(st)
	}
	post("sync", url.Values{})
	if e.opCount(t) != 1 {
		t.Fatal("sync moved reading back")
	}
	st = run("status")
	post("import", url.Values{"checked": {st.Checked}, "reading": {"0.5"}})
	if e.opCount(t) != 2 {
		t.Fatal("explicit re-read failed")
	}
}

func TestSpotifyRefreshPreservesAnEPUBRewind(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	e.link(t)
	ctx := t.Context()
	book, err := e.st.CatalogBookByID(ctx, e.alice.ID, e.bookID)
	if err != nil {
		t.Fatal(err)
	}
	workID, err := workident.Ensure(ctx, e.st, e.alice.ID, book, auth.NewSecret)
	if err != nil {
		t.Fatal(err)
	}
	read := func(opID string, progression float64) {
		t.Helper()
		if _, err := e.st.AppendOps(ctx, e.alice.ID, "reader-device", []store.Op{{
			OpID: opID, WorkID: workID, ClientTS: time.Now().UTC(),
			Progression: progression, Origin: store.OriginNative,
		}}); err != nil {
			t.Fatal(err)
		}
	}

	read("reader-first-position", .1)
	st, err := e.spSrv.Run(ctx, e.alice.ID, e.bookID, spotify.Command{Action: "poll"})
	if err != nil || st.Updated || st.Reading != .1 || e.opCount(t) != 1 {
		t.Fatalf("first hourly poll = %+v, %v", st, err)
	}

	refresh := spotify.Command{Action: "refresh"}
	st, err = e.spSrv.Run(ctx, e.alice.ID, e.bookID, refresh)
	if err != nil || !st.Updated || st.Reading != .5 || st.Played {
		t.Fatalf("first refresh = %+v, %v", st, err)
	}
	read("reader-rewind", .2)
	st, err = e.spSrv.Run(ctx, e.alice.ID, e.bookID, refresh)
	if err != nil || st.Updated || st.Reading != .2 || e.opCount(t) != 3 {
		t.Fatalf("refresh after rewind = %+v, %v", st, err)
	}
	code, _, body := e.post(t, "/ui/books/"+e.bookID+"/spotify/action", url.Values{"action": {"resume"}}, true)
	if code != 200 || !strings.Contains(body, "Audio is ahead") || strings.Contains(body, "EPUB and audio aligned") {
		t.Fatal("resuming the later audio bookmark must preserve the separate EPUB position")
	}

}

func TestSpotifyLibrary(t *testing.T) {
	e := newSpotifySession(t, aligningSpotifyBookLoader)
	const path = "/ui/spotify"
	resp, _ := get(t, e.ts, nil, path)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("anonymous shelf: %d", resp.StatusCode)
	}
	check := func(want ...string) string {
		t.Helper()
		code, html := page(t, e.ts, e.cookie, path)
		if code != 200 {
			t.Fatalf("Spotify library: %d", code)
		}
		for _, part := range want {
			if !strings.Contains(html, part) {
				t.Fatalf("Spotify library missing %q", part)
			}
		}
		return html
	}
	check(`href="spotify" aria-current="page"`, "Choose an EPUB", "https://chmouel.github.io/liseur-sync/spotify/")
	e.link(t)
	check("La dernière arche", "No listening position yet", `href="books/`+e.bookID+`#spotify-card"`)
	if _, err := e.spSrv.Run(t.Context(), e.alice.ID, e.bookID, spotify.Command{Action: "sync"}); err != nil {
		t.Fatal(err)
	}
	html := check("Chapitre 2", "0:50", "Reading", "Listening")
	if strings.Count(html, ">50%</span>") != 2 {
		t.Fatal("missing reading or listening progress")
	}
	bob := loginCookieAs(t, e.ts, "bob", "bob-secret-pw")
	if code, body := page(t, e.ts, bob, path); code != 200 || !strings.Contains(body, "Set up Spotify") || strings.Contains(body, e.bookID) {
		t.Fatal("unexpected disconnected shelf")
	}
	if err := e.st.UnassignUserFolder(t.Context(), e.alice.ID, "f1"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(check("Choose an EPUB"), e.bookID) {
		t.Fatal("revoked book remains visible")
	}
}

func TestSpotifyLibraryDisabled(t *testing.T) {
	ts, _ := testServer(t)
	cookie := loginCookie(t, ts)
	if code, body := page(t, ts, cookie, "/ui/library"); code != 200 || strings.Contains(body, `href="spotify"`) {
		t.Fatal("Spotify navigation shown without integration")
	}
	if code, _ := page(t, ts, cookie, "/ui/spotify"); code != http.StatusNotFound {
		t.Fatalf("disabled shelf: %d", code)
	}
}
