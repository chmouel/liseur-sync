package webui

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestAdminSpotifyConfigureAndLiveReload(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "liseur-sync.toml")
	if err := os.WriteFile(cfgPath, []byte("listen_addr = \"127.0.0.1:8080\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ts, st := testServerCfg(t, nil, func(s *Server) {
		generousReauth(s)
		s.ConfigPath = cfgPath
	})
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}

	// Seed a non-admin user to verify admin-only access.
	bobHash, err := auth.HashPassword("bob-secret-pw")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(context.Background(), store.User{
		ID: "bob-sp-admin", Name: "bob", Argon2Hash: bobHash, Timezone: "UTC", CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	adminCookie := loginCookie(t, ts)
	bobCookie := loginCookieAs(t, ts, "bob", "bob-secret-pw")

	// Initially Spotify is off on Profile settings.
	_, profHTML := page(t, ts, adminCookie, "/ui/settings")
	if strings.Contains(profHTML, "Connect Spotify") {
		t.Fatal("expected Spotify to start disabled")
	}

	// Admin Spotify page shows callback URL and form.
	code, body := page(t, ts, adminCookie, "/ui/settings?section=admin&view=spotify")
	if code != 200 || !strings.Contains(body, "/ui/spotify/callback") || !strings.Contains(body, `name="client_id"`) {
		t.Fatalf("admin spotify page = %d, unexpected body", code)
	}
	csrf := extractCSRF(t, body)

	// Non-admin cannot save.
	_, bobSettings := page(t, ts, bobCookie, "/ui/settings")
	bobCSRF := extractCSRF(t, bobSettings)
	if status, _ := postForm(t, ts, bobCookie, "/ui/admin/spotify", url.Values{
		"csrf":           {bobCSRF},
		"client_id":      {"cid-123"},
		"admin_password": {"bob-secret-pw"},
	}); status != http.StatusForbidden {
		t.Fatalf("non-admin save = %d, want 403", status)
	}

	// Forged CSRF refused.
	if status, _ := postForm(t, ts, adminCookie, "/ui/admin/spotify", url.Values{
		"csrf":           {"forged"},
		"client_id":      {"cid-123"},
		"admin_password": {"hunter2hunter"},
	}); status != http.StatusForbidden {
		t.Fatalf("forged CSRF save = %d, want 403", status)
	}

	// Save Client ID with blank token_key -> auto-generates key, writes config, activates live.
	code, body = postForm(t, ts, adminCookie, "/ui/admin/spotify", url.Values{
		"csrf":           {csrf},
		"client_id":      {"cid-123"},
		"redirect_url":   {"https://books.example.com/ui/spotify/callback"},
		"admin_password": {"hunter2hunter"},
	})
	if code != 200 || !strings.Contains(body, "encryption key generated automatically") {
		t.Fatalf("save = %d, body missing notice", code)
	}
	saved, err := config.ReadSpotify(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ClientID != "cid-123" || saved.RedirectURL != "https://books.example.com/ui/spotify/callback" {
		t.Fatalf("saved = %+v", saved)
	}
	if _, err := saved.KeyBytes(); err != nil {
		t.Fatalf("auto-generated key invalid: %v", err)
	}

	// Live reload: Profile settings now immediately shows Connect Spotify without restart.
	_, profHTML = page(t, ts, adminCookie, "/ui/settings")
	if !strings.Contains(profHTML, "Connect Spotify") {
		t.Fatal("expected Spotify to be active immediately after admin save")
	}

	// Clearing Client ID disables Spotify live.
	code, body = postForm(t, ts, adminCookie, "/ui/admin/spotify", url.Values{
		"csrf":           {csrf},
		"client_id":      {""},
		"admin_password": {"hunter2hunter"},
	})
	if code != 200 || !strings.Contains(body, "Spotify disabled.") {
		t.Fatalf("disable = %d, body missing notice", code)
	}
	_, profHTML = page(t, ts, adminCookie, "/ui/settings")
	if strings.Contains(profHTML, "Connect Spotify") {
		t.Fatal("expected Spotify to be disabled immediately after clearing client_id")
	}
}

func TestAdminSpotifyEnvManagedIsReadOnly(t *testing.T) {
	t.Setenv("LISEUR_SPOTIFY_CLIENT_ID", "env-cid")
	cfgPath := filepath.Join(t.TempDir(), "liseur-sync.toml")
	if err := os.WriteFile(cfgPath, []byte("listen_addr = \"127.0.0.1:8080\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ts, st := testServerCfg(t, nil, func(s *Server) {
		s.ConfigPath = cfgPath
	})
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	adminCookie := loginCookie(t, ts)
	_, body := page(t, ts, adminCookie, "/ui/settings?section=admin&view=spotify")
	if !strings.Contains(body, "LISEUR_SPOTIFY_CLIENT_ID") || strings.Contains(body, `action="admin/spotify"`) {
		t.Fatalf("expected env-managed read-only page")
	}
}
