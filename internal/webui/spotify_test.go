package webui

import (
	"context"
	"encoding/json"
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
)

func TestSpotifyOAuthAndResumeFlow(t *testing.T) {
	const abID = "2PrNvlto13ivFjDSF0ltuI"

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
	defer fakeSpotify.Close()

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
		spSrv.SetBookLoader(func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error) {
			return []audiomap.BookChapter{
				{Title: "Chapitre 1", Href: "ch1.xhtml", Start: 0.0, End: 0.3},
				{Title: "Chapitre 2", Href: "ch2.xhtml", Start: 0.3, End: 0.7},
				{Title: "Chapitre 3", Href: "ch3.xhtml", Start: 0.7, End: 1.0},
			}, []audiomap.Resource{
				{Href: "ch1.xhtml", Start: 0.0, End: 0.3},
				{Href: "ch2.xhtml", Start: 0.3, End: 0.7},
				{Href: "ch3.xhtml", Start: 0.7, End: 1.0},
			}, nil
		})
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
		strings.NewReader(url.Values{"csrf": {csrf}, "return_to": {"/ui/books/" + bookID}}.Encode()))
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
	if state == "" || authLoc.Query().Get("code_challenge_method") != "S256" {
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
	if noCookieResp.StatusCode != http.StatusOK || !strings.Contains(string(bounceBody), `http-equiv="refresh"`) || !strings.Contains(string(bounceBody), "bounced=1") {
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
	if cbResp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(cbResp.Header.Get("Location"), "/ui/books/"+bookID) {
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

	// Alice searches Spotify from book page (htmx).
	postHTMX := func(path string, form url.Values) (int, http.Header, string) {
		t.Helper()
		r, _ := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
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

	status, _, searchHTML := postHTMX("/ui/books/"+bookID+"/spotify/search", url.Values{"csrf": {csrf}})
	if status != 200 || !strings.Contains(searchHTML, "La dernière arche") || !strings.Contains(searchHTML, abID) {
		t.Fatalf("search = %d, body=%s", status, searchHTML)
	}
	if strings.Contains(searchHTML, "../../../books/") {
		t.Fatalf("htmx fragment used wrong relative prefix: %s", searchHTML)
	}

	// Alice links the audiobook.
	status, _, linkHTML := postHTMX("/ui/books/"+bookID+"/spotify/link", url.Values{
		"csrf": {csrf}, "spotify_url": {"https://open.spotify.com/audiobook/" + abID + "?si=xyz"},
	})
	if status != 200 || !strings.Contains(linkHTML, "Resume from Spotify") {
		t.Fatalf("link = %d, body=%s", status, linkHTML)
	}

	// Alice previews Resume from Spotify.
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

	// Apply once ("Move & Read") -> HX-Redirect to /ui/books/<id>/read.
	status, hdr, _ := postHTMX("/ui/books/"+bookID+"/spotify/apply", url.Values{
		"csrf": {csrf}, "preview_token": {previewToken}, "candidate_index": {"0"}, "open_reader": {"1"},
	})
	if status != http.StatusNoContent || hdr.Get("HX-Redirect") != "/ui/books/"+bookID+"/read" {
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
