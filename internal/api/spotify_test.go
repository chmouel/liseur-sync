package api

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

func TestSpotifyAccountAndScopes(t *testing.T) {
	_, st := testServer(t)
	ctx := t.Context()
	bookID := storetest.SeedSpotifyLink(t, st)
	cfg := config.Default()
	cfg.InsecureHTTP = true
	sp, err := spotify.NewService(st, config.SpotifyConfig{Personal: true, TokenKey: strings.Repeat("12", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if err := sp.Connect(ctx, "sp-orphan", "private-refresh", "personal"); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(st)
	srv := &Server{St: st, Auth: svc, Cfg: cfg, Spotify: func() *spotify.Service { return sp }}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	bookURL := ts.URL + "/v1/books/" + bookID
	url := bookURL + "/spotify"
	hash, err := auth.HashPassword("other-reader-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(ctx, store.User{ID: "other", Name: "other", Argon2Hash: hash, CreatedAt: time.Now(), Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignUserFolder(ctx, "other", "sp-orphan-folder"); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		user   string
		scopes store.ScopeSet
		want   int
	}{
		{"other", store.ScopeSet{store.ScopeLibraryRead, store.ScopeSync}, 404},
		{"sp-orphan", store.ScopeSet{store.ScopeLibraryRead}, 403},
		{"sp-orphan", store.ScopeSet{store.ScopeSync}, 403},
		{"sp-orphan", store.ScopeSet{store.ScopeLibraryRead, store.ScopeSync}, 200},
	} {
		token, _, err := svc.MintToken(ctx, test.user, "reader", test.scopes, nil)
		if err != nil {
			t.Fatal(err)
		}
		if code, _ := get(t, url, token); code != test.want {
			t.Fatalf("%v: GET %d", test, code)
		}
		want := test.want
		if want == 200 {
			want = 400
		}
		if code, _ := post(t, url, token, map[string]any{"action": "bogus"}); code != want {
			t.Fatalf("%v: POST %d", test, code)
		}
		if len(test.scopes) == 2 {
			code, body := post(t, bookURL+"/resolve", token, map[string]any{})
			if (code != 200 && code != 201) || (body["has_spotify"] == true) != (test.user == "sp-orphan") {
				t.Fatalf("%v: resolving Spotify availability returned %d, %v", test, code, body)
			}
		}
	}

	// The numbers openapi.yaml bounds are rejected at the edge, before
	// the Spotify layer sees a correction it would only clamp.
	token, _, err := svc.MintToken(ctx, "sp-orphan", "reader",
		store.ScopeSet{store.ScopeLibraryRead, store.ScopeSync}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []map[string]any{
		{"action": "reset", "offset_ms": -1},
		{"action": "align", "index": -1, "reading": .5},
		{"action": "align", "reading": -0.1},
		{"action": "align", "reading": 1.5},
	} {
		if code, _ := post(t, url, token, body); code != 400 {
			t.Fatalf("%v: POST %d, want 400", body, code)
		}
	}
}
