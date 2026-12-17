package config

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func TestValidateSpotify(t *testing.T) {
	key32 := make([]byte, 32)
	for i := range key32 {
		key32[i] = byte(i + 1)
	}
	b64Key := base64.StdEncoding.EncodeToString(key32)
	hexKey := hex.EncodeToString(key32)

	tests := []struct {
		name    string
		sp      SpotifyConfig
		wantErr string
	}{
		{name: "disabled", sp: SpotifyConfig{}},
		{name: "valid base64 key no redirect", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key}},
		{name: "valid hex key https redirect", sp: SpotifyConfig{ClientID: "cid", TokenKey: hexKey, RedirectURL: "https://books.example.com/ui/spotify/callback"}},
		{name: "valid loopback ipv4", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key, RedirectURL: "http://127.0.0.1:8080/ui/spotify/callback"}},
		{name: "valid loopback ipv6", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key, RedirectURL: "http://[::1]:8080/ui/spotify/callback"}},
		{name: "missing key", sp: SpotifyConfig{ClientID: "cid"}, wantErr: "spotify.token_key"},
		{name: "bad key length", sp: SpotifyConfig{ClientID: "cid", TokenKey: "short"}, wantErr: "32 bytes"},
		{name: "localhost rejected", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key, RedirectURL: "http://localhost:8080/ui/spotify/callback"}, wantErr: "127.0.0.1"},
		{name: "plain http rejected", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key, RedirectURL: "http://books.example.com/ui/spotify/callback"}, wantErr: "https"},
		{name: "query rejected", sp: SpotifyConfig{ClientID: "cid", TokenKey: b64Key, RedirectURL: "https://books.example.com/ui/spotify/callback?a=1"}, wantErr: "query"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			cfg.Spotify = tc.sp
			err := cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got error %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestApplySpotifyEnvironment(t *testing.T) {
	t.Setenv("LISEUR_SPOTIFY_CLIENT_ID", "env-cid")
	t.Setenv("LISEUR_SPOTIFY_REDIRECT_URL", "https://books.example.com/ui/spotify/callback")
	t.Setenv("LISEUR_SPOTIFY_TOKEN_KEY", strings.Repeat("aa", 32))

	cfg := Default()
	cfg.ApplySpotifyEnvironment()
	if cfg.Spotify.ClientID != "env-cid" {
		t.Fatalf("ClientID = %q", cfg.Spotify.ClientID)
	}
	if cfg.Spotify.RedirectURL != "https://books.example.com/ui/spotify/callback" {
		t.Fatalf("RedirectURL = %q", cfg.Spotify.RedirectURL)
	}
	if !cfg.Spotify.Enabled() {
		t.Fatalf("expected Enabled() == true")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// TestASpotifySaveAcceptsAnyRetiredSpeechToTextKey: an opaque retired table
// is no business of a Spotify save, whatever keys it holds (ADR-0075).
func TestASpotifySaveAcceptsAnyRetiredSpeechToTextKey(t *testing.T) {
	path := writeMirrorConfig(t, "[speech_to_text]\ntimeout = \"30s\"\nlanes = 4\n\n[content]\ncache_dir = \"covers\"\n")
	if err := UpdateSpotify(path, func(s *SpotifyConfig) error {
		s.RedirectURL = "https://books.example.com/ui/spotify/callback"
		return nil
	}); err != nil {
		t.Fatalf("the save was refused: %v", err)
	}
	for _, kept := range []string{"[speech_to_text]", `timeout = "30s"`, "lanes = 4"} {
		if got := readFile(t, path); !strings.Contains(got, kept) {
			t.Fatalf("the save lost %q:\n%s", kept, got)
		}
	}
}
