package webui

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

const oidcCookie = "liseur_oidc"
const oidcTTL = 10 * time.Minute
const oidcAdminWindow = 5 * time.Minute

type oidcKey struct{}

func usingOIDC(ctx context.Context) bool {
	enabled, _ := ctx.Value(oidcKey{}).(bool)
	return enabled
}

type oidcState struct {
	live    atomic.Pointer[config.OIDCConfig]
	saveMu  sync.RWMutex
	mu      sync.Mutex
	pending map[string]oidcFlow
}

type oidcFlow struct {
	current     *config.OIDCConfig
	candidate   *config.OIDCConfig
	sessionID   string
	client      oauth2.Config
	verifier    *oidc.IDTokenVerifier
	nonce, next string
	expires     time.Time
	authTime    int64
}

func (s *Server) oidcConfig() *config.OIDCConfig {
	if c := s.oidc.live.Load(); c != nil {
		return c
	}
	return &s.Cfg.OIDC
}

func (s *Server) OIDCEnabled() bool { return s.oidcConfig().Enabled() }

// Keep the store's web session kind for reader and OAuth grants, but
// invalidate browser credentials when the provider or account link changes.
func oidcSessionPrefix(c *config.OIDCConfig, id string) string {
	return "oidc:" + auth.HashSecret(c.Issuer+"\x00"+c.ClientID+"\x00"+c.Subjects[id]) + ":"
}

func (s *Server) sessionMatchesProvider(a store.AuthSession) bool {
	c := s.oidcConfig()
	if !c.Enabled() {
		return !strings.HasPrefix(a.ID, "oidc:")
	}
	return c.Subjects[a.UserID] != "" && strings.HasPrefix(a.ID, oidcSessionPrefix(c, a.UserID))
}

// The session ID carries the signed authentication time independently
// of when the local session was minted or renewed. Zero is ordinary SSO.
func (s *Server) recentOIDCAuth(a store.AuthSession) bool {
	c := s.oidcConfig()
	rest, ok := strings.CutPrefix(a.ID, oidcSessionPrefix(c, a.UserID))
	if !ok || c.Subjects[a.UserID] == "" {
		return false
	}
	raw, _, ok := strings.Cut(rest, ":")
	at, err := strconv.ParseInt(raw, 10, 64)
	return ok && err == nil && freshOIDCAuth(at)
}

func freshOIDCAuth(at int64) bool {
	age := time.Since(time.Unix(at, 0))
	return age >= -time.Minute && age <= oidcAdminWindow
}

// A reverse proxy may strip a prefix before routing the callback. Both
// cookies need paths as seen by the browser.
func oidcCallbackPath(redirectURL string) string {
	u, _ := url.Parse(redirectURL) // validated before discovery
	return u.EscapedPath()
}

func (s *Server) sessionCookiePath() string {
	if c := s.oidcConfig(); c.Enabled() {
		return strings.TrimSuffix(oidcCallbackPath(c.RedirectURL), "oidc/callback")
	}
	return "/ui/"
}

func (o *oidcState) put(key string, f oidcFlow) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.pending == nil {
		o.pending = make(map[string]oidcFlow)
	}
	for k, p := range o.pending {
		if time.Now().After(p.expires) {
			delete(o.pending, k)
		}
	}
	if len(o.pending) >= 512 {
		return false
	}
	o.pending[key] = f
	return true
}

func (o *oidcState) take(key string) (oidcFlow, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	f, ok := o.pending[key]
	delete(o.pending, key)
	return f, ok && time.Now().Before(f.expires)
}

var oidcHTTP = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (s *Server) handleOIDCLogin(w http.ResponseWriter, r *http.Request) {
	c := s.oidcConfig()
	if !c.Enabled() {
		http.NotFound(w, r)
		return
	}
	f := oidcFlow{current: c, next: oauthNext(r.URL.Query().Get("next"))}
	if r.URL.Query().Get("reauth") == "1" {
		a, u, ok := s.session(r)
		if !ok || !u.IsAdmin || !u.Enabled() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		f.sessionID = a.ID
		f.next = settingsBack(settingsAdmin, r.URL.Query().Get("view"), r.URL.Query().Get("user"))
	}
	s.beginOIDC(w, r, f)
}

func (s *Server) beginOIDC(w http.ResponseWriter, r *http.Request, f oidcFlow) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	c := f.current
	if f.candidate != nil {
		c = f.candidate
	}
	ctx := oidc.ClientContext(r.Context(), oidcHTTP)
	provider, err := oidc.NewProvider(ctx, c.Issuer)
	if err != nil {
		http.Error(w, "Could not discover the OpenID provider. Check the issuer URL.", http.StatusBadGateway)
		return
	}
	endpoints := provider.Endpoint()
	var metadata struct {
		Keys string `json:"jwks_uri"`
	}
	if provider.Claims(&metadata) != nil {
		http.Error(w, "Invalid OpenID metadata.", http.StatusBadGateway)
		return
	}
	for _, endpoint := range []string{endpoints.AuthURL, endpoints.TokenURL, metadata.Keys} {
		u, err := url.Parse(endpoint)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && (!s.Cfg.InsecureHTTP || u.Scheme != "http")) {
			http.Error(w, "Invalid OpenID provider endpoint.", http.StatusBadGateway)
			return
		}
	}
	if c.ClientSecret == "" {
		endpoints.AuthStyle = oauth2.AuthStyleInParams
	}
	f.client = oauth2.Config{
		ClientID: c.ClientID, ClientSecret: c.ClientSecret, RedirectURL: c.RedirectURL,
		Endpoint: endpoints, Scopes: []string{oidc.ScopeOpenID},
	}
	f.verifier = provider.Verifier(&oidc.Config{ClientID: c.ClientID})
	f.nonce = oauth2.GenerateVerifier()
	f.expires = time.Now().Add(oidcTTL)
	// Only the initiating browser holds the PKCE verifier. The state
	// parameter binds it to a single server-side transaction.
	verifier := oauth2.GenerateVerifier()
	state := auth.HashSecret("state:" + verifier)
	if !s.oidc.put(state, f) {
		http.Error(w, "Too many sign-ins in progress.", http.StatusTooManyRequests)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: oidcCookie, Value: verifier, Path: oidcCallbackPath(f.client.RedirectURL), MaxAge: int(oidcTTL.Seconds()),
		HttpOnly: true, Secure: !s.Cfg.InsecureHTTP, SameSite: http.SameSiteStrictMode,
	})
	opts := []oauth2.AuthCodeOption{oidc.Nonce(f.nonce), oauth2.S256ChallengeOption(verifier)}
	if f.sessionID != "" {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
	}
	dest := f.client.AuthCodeURL(state, opts...)
	if f.candidate != nil {
		// Chrome checks form-action across redirects. Finish the settings
		// POST locally before navigating to the authorization endpoint.
		callbackBouncePage(dest, "OpenID Connect").Render(r.Context(), w)
		return
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	q := r.URL.Query()
	cookie, err := r.Cookie(oidcCookie)
	if err != nil && q.Get("bounced") == "" && q.Get("state") != "" {
		// A cross-site return needs one local navigation for Strict cookies.
		next := url.Values{"bounced": {"1"}, "code": {q.Get("code")}, "state": {q.Get("state")}, "error": {q.Get("error")}}
		callbackBouncePage("callback?"+next.Encode(), "OpenID Connect").Render(r.Context(), w)
		return
	}
	if err != nil || subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(auth.HashSecret("state:"+cookie.Value))) != 1 {
		http.Error(w, "Sign-in expired. Start again.", http.StatusBadRequest)
		return
	}
	f, ok := s.oidc.take(q.Get("state"))
	if f.client.RedirectURL != "" {
		http.SetCookie(w, &http.Cookie{Name: oidcCookie, Path: oidcCallbackPath(f.client.RedirectURL), MaxAge: -1, Secure: !s.Cfg.InsecureHTTP, HttpOnly: true})
	}
	if !ok || f.current != s.oidcConfig() || q.Get("code") == "" || q.Get("error") != "" {
		http.Error(w, "Sign-in cancelled or expired. Start again.", http.StatusBadRequest)
		return
	}
	sub, err := f.subject(oidc.ClientContext(r.Context(), oidcHTTP), q.Get("code"), cookie.Value)
	if err != nil {
		http.Error(w, "OpenID Connect could not verify this sign-in.", http.StatusUnauthorized)
		return
	}
	c := f.current
	var id string
	if f.sessionID != "" {
		a, actor, ok := s.session(r)
		if !ok || a.ID != f.sessionID || !actor.IsAdmin || !actor.Enabled() {
			http.Error(w, "Administrator session expired.", http.StatusForbidden)
			return
		}
		if f.candidate != nil {
			c = f.candidate
			err = s.enableOIDC(r.Context(), f.current, c, actor.ID, sub)
			logAdminAction(r, actor, "oidc.save", "", err)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if c.Subjects[actor.ID] != sub {
			http.Error(w, "Sign in with the same account.", http.StatusForbidden)
			return
		}
	}
	for userID, subject := range c.Subjects {
		if sub == subject {
			id = userID
			break
		}
	}
	if id == "" {
		http.Error(w, "This identity has no active linked account.", http.StatusForbidden)
		return
	}
	u, err := s.St.UserByID(r.Context(), id)
	if err != nil || !u.Enabled() || c != s.oidcConfig() {
		http.Error(w, "This identity has no active linked account.", http.StatusForbidden)
		return
	}
	prefix := oidcSessionPrefix(c, id) + strconv.FormatInt(f.authTime, 10) + ":"
	if err := s.startSession(w, r, u, prefix); err != nil {
		http.Error(w, "Could not start a session.", http.StatusInternalServerError)
		return
	}
	if f.sessionID != "" {
		_ = s.St.RevokeAuthSession(r.Context(), id, f.sessionID)
	}
	redirectRel(w, "../"+f.next, http.StatusSeeOther)
}

func (f *oidcFlow) subject(ctx context.Context, code, verifier string) (string, error) {
	token, err := f.client.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", err
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := f.verifier.Verify(ctx, raw)
	if err != nil {
		return "", err
	}
	var claims struct {
		AuthorizedParty string `json:"azp"`
		AuthTime        int64  `json:"auth_time"`
	}
	if id.Claims(&claims) != nil || id.Nonce != f.nonce || id.Subject == "" || id.IssuedAt.IsZero() || id.IssuedAt.After(time.Now().Add(time.Minute)) ||
		(len(id.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != f.client.ClientID {
		return "", errors.New("invalid ID token claims")
	}
	if f.sessionID != "" {
		if !freshOIDCAuth(claims.AuthTime) {
			return "", errors.New("missing or stale provider authentication")
		}
		f.authTime = claims.AuthTime
	}
	return id.Subject, nil
}
