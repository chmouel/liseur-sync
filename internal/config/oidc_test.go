package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveOIDCNestedSubjects(t *testing.T) {
	const input = `[oidc]
issuer = "https://id.example"
client_id = "client"
redirect_url = "https://books.example/ui/oidc/callback"

[oidc.subjects]
admin = "admin-id"
reader = "old"

[content]
cache_dir = "covers" # preserve
`
	for _, disable := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "server.toml")
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		next := c.OIDC
		next.Subjects = map[string]string{"admin": "admin-id", "reader": "new"}
		if disable {
			next = OIDCConfig{}
		}
		if err := SaveOIDC(path, c.OIDC, next, false); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if got.OIDC.Enabled() == disable || got.OIDC.Subjects["reader"] != next.Subjects["reader"] || !strings.Contains(readFile(t, path), "# preserve") {
			t.Fatalf("incorrect nested table rewrite (disable=%t)", disable)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("config permissions = %#o, want 0600", info.Mode().Perm())
		}
	}
}

func TestSaveOIDCValidationAndConcurrency(t *testing.T) {
	valid := OIDCConfig{
		Issuer:      "https://id.example",
		ClientID:    "client",
		RedirectURL: "https://books.example/ui/oidc/callback",
		Subjects:    map[string]string{"u1": "sub-1"},
	}

	t.Run("rejects empty path", func(t *testing.T) {
		if err := SaveOIDC("", OIDCConfig{}, valid, false); err == nil {
			t.Fatal("expected error for empty path")
		}
	})

	t.Run("rejects enabled config with empty subjects", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "server.toml")
		if err := os.WriteFile(path, []byte(""), 0600); err != nil {
			t.Fatal(err)
		}
		for _, subs := range []map[string]string{nil, {}} {
			next := valid
			next.Subjects = subs
			if err := SaveOIDC(path, OIDCConfig{}, next, false); err == nil {
				t.Fatalf("expected error for subjects=%#v", subs)
			}
		}
	})

	t.Run("refuses overwrite after external edit", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "server.toml")
		if err := os.WriteFile(path, []byte(""), 0600); err != nil {
			t.Fatal(err)
		}
		if err := SaveOIDC(path, OIDCConfig{}, valid, false); err != nil {
			t.Fatal(err)
		}
		// Simulate an external edit to the file after the server loaded `valid`.
		external := valid
		external.Subjects = map[string]string{"u1": "sub-1", "u2": "external-sub"}
		if err := SaveOIDC(path, valid, external, false); err != nil {
			t.Fatal(err)
		}
		staleNext := valid
		staleNext.Subjects = map[string]string{"u1": "sub-1", "u3": "stale-sub"}
		if err := SaveOIDC(path, valid, staleNext, false); err == nil {
			t.Fatal("expected concurrency refusal when file changed externally")
		}
	})
}

func TestOIDCConfigValidate(t *testing.T) {
	base := OIDCConfig{
		Issuer:      "https://id.example",
		ClientID:    "client",
		RedirectURL: "https://books.example/ui/oidc/callback",
		Subjects:    map[string]string{"u1": "sub-1"},
	}
	if err := base.Validate(false); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	httpCfg := OIDCConfig{
		Issuer:      "http://id.example",
		ClientID:    "client",
		RedirectURL: "http://books.example/ui/oidc/callback",
		Subjects:    map[string]string{"u1": "sub-1"},
	}
	if err := httpCfg.Validate(false); err == nil {
		t.Fatal("expected http URLs to fail when insecure=false")
	}
	if err := httpCfg.Validate(true); err != nil {
		t.Fatalf("expected http URLs to pass when insecure=true: %v", err)
	}

	cases := []struct {
		name string
		cfg  OIDCConfig
	}{
		{
			name: "partial client_id without issuer",
			cfg:  OIDCConfig{ClientID: "client"},
		},
		{
			name: "partial issuer without client_id",
			cfg:  OIDCConfig{Issuer: "https://id.example", RedirectURL: "https://books.example/ui/oidc/callback"},
		},
		{
			name: "duplicate subjects",
			cfg: OIDCConfig{
				Issuer: base.Issuer, ClientID: base.ClientID, RedirectURL: base.RedirectURL,
				Subjects: map[string]string{"u1": "same", "u2": "same"},
			},
		},
		{
			name: "subject over 255 bytes",
			cfg: OIDCConfig{
				Issuer: base.Issuer, ClientID: base.ClientID, RedirectURL: base.RedirectURL,
				Subjects: map[string]string{"u1": strings.Repeat("a", 256)},
			},
		},
		{
			name: "whitespace-only subject",
			cfg: OIDCConfig{
				Issuer: base.Issuer, ClientID: base.ClientID, RedirectURL: base.RedirectURL,
				Subjects: map[string]string{"u1": "   \t"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.Validate(false); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
