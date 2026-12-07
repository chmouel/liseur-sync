package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/sqlite"
)

// refreshRaceService returns a Service whose token endpoint announces each
// refresh on started and then waits for release, so a test can act while a
// refresh is in flight. Every refresh rotates the token to "rt-rotated".
func refreshRaceService(t *testing.T) (svc *Service, started <-chan struct{}, release chan<- struct{}) {
	t.Helper()
	ctx := context.Background()
	st, err := sqlite.Open(filepath.Join(t.TempDir(), "spotify.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(ctx, store.User{
		ID: "u1", Name: "alice", Argon2Hash: "x", Timezone: "UTC", CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	startedCh := make(chan struct{}, 1)
	releaseCh := make(chan struct{})
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedCh <- struct{}{}
		<-releaseCh
		_ = json.NewEncoder(w).Encode(TokenResponse{AccessToken: "at", RefreshToken: "rt-rotated", ExpiresIn: 3600})
	}))
	t.Cleanup(fake.Close)

	svc, err = NewService(st, config.SpotifyConfig{ClientID: "cid", TokenKey: strings.Repeat("11", 32)})
	if err != nil {
		t.Fatal(err)
	}
	svc.Client.AccountsBase = fake.URL
	if err := svc.SaveRefreshToken(ctx, "u1", "rt-old"); err != nil {
		t.Fatal(err)
	}
	return svc, startedCh, releaseCh
}

func storedRefreshToken(t *testing.T, svc *Service) string {
	t.Helper()
	row, err := svc.Store.SpotifyToken(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := DecryptToken(svc.key, row.RefreshTokenEnc)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func runRefresh(svc *Service) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := svc.AccessToken(context.Background(), "u1")
		done <- err
	}()
	return done
}

func TestDisconnectDuringRefreshLeavesNoCredential(t *testing.T) {
	svc, started, release := refreshRaceService(t)
	ctx := context.Background()
	done := runRefresh(svc)
	<-started
	if err := svc.Disconnect(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatalf("refresh = %v", err)
	}
	if connected, err := svc.Connected(ctx, "u1"); err != nil || connected {
		t.Fatalf("Connected = %v, %v; a refresh finishing after Disconnect resurrected the credential", connected, err)
	}
}

func TestReconnectDuringRefreshKeepsNewToken(t *testing.T) {
	svc, started, release := refreshRaceService(t)
	done := runRefresh(svc)
	<-started
	if err := svc.SaveRefreshToken(context.Background(), "u1", "rt-reconnected"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatalf("refresh = %v", err)
	}
	if got := storedRefreshToken(t, svc); got != "rt-reconnected" {
		t.Fatalf("stored token = %q, want rt-reconnected", got)
	}
}

func TestRefreshRotatesStoredTokenWhenNothingIntervenes(t *testing.T) {
	svc, started, release := refreshRaceService(t)
	done := runRefresh(svc)
	<-started
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatalf("refresh = %v", err)
	}
	if got := storedRefreshToken(t, svc); got != "rt-rotated" {
		t.Fatalf("stored token = %q, want rt-rotated", got)
	}
}

// replacementService returns a second Service on svc's store and token
// endpoint, as the admin save produces when it swaps the Service in.
func replacementService(t *testing.T, svc *Service) *Service {
	t.Helper()
	next, err := NewService(svc.Store, svc.Cfg)
	if err != nil {
		t.Fatal(err)
	}
	next.Client.AccountsBase = svc.Client.AccountsBase
	return next
}

func TestReplacedServiceDisconnectDuringRefreshLeavesNoCredential(t *testing.T) {
	old, started, release := refreshRaceService(t)
	ctx := context.Background()
	done := runRefresh(old)
	<-started
	replacement := replacementService(t, old)
	if err := replacement.Disconnect(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatalf("refresh = %v", err)
	}
	if connected, err := replacement.Connected(ctx, "u1"); err != nil || connected {
		t.Fatalf("Connected = %v, %v; a refresh on the replaced service resurrected the credential", connected, err)
	}
}

func TestReplacedServiceReconnectDuringRefreshKeepsNewToken(t *testing.T) {
	old, started, release := refreshRaceService(t)
	ctx := context.Background()
	done := runRefresh(old)
	<-started
	replacement := replacementService(t, old)
	if err := replacement.Disconnect(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if err := replacement.SaveRefreshToken(ctx, "u1", "rt-reconnected"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatalf("refresh = %v", err)
	}
	if got := storedRefreshToken(t, replacement); got != "rt-reconnected" {
		t.Fatalf("stored token = %q, want rt-reconnected", got)
	}
}
