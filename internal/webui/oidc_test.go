package webui

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"golang.org/x/oauth2"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

// The test provider encodes the authorization request in its code, so
// the token endpoint can check PKCE and echo the nonce without shared state.
func oidcProvider(t *testing.T) string {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	p := httptest.NewServer(mux)
	t.Cleanup(p.Close)
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": p.URL, "authorization_endpoint": p.URL + "/authorize", "token_endpoint": p.URL + "/token",
			"jwks_uri": p.URL + "/keys", "id_token_signing_alg_values_supported": []string{"EdDSA"},
		})
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Set("sub", "alice-id")
		dest := q.Get("redirect_uri") + "?" + url.Values{"state": {q.Get("state")}, "code": {q.Encode()}}.Encode()
		http.Redirect(w, r, dest, http.StatusSeeOther)
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: pub}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		q, _ := url.ParseQuery(r.FormValue("code"))
		clientOK := false
		if q.Get("client_id") == "public-client" {
			_, _, hasBasic := r.BasicAuth()
			clientOK = !hasBasic && r.FormValue("client_id") == "public-client" && r.FormValue("client_secret") == ""
		} else {
			id, secret, _ := r.BasicAuth()
			clientOK = id == "client" && secret == "test-secret"
		}
		if !clientOK || r.FormValue("redirect_uri") != q.Get("redirect_uri") ||
			q.Get("code_challenge_method") != "S256" || oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != q.Get("code_challenge") {
			http.Error(w, "invalid exchange", 400)
			return
		}
		payload := map[string]any{
			"iss": p.URL, "sub": q.Get("sub"), "preferred_username": "alice", "aud": q.Get("client_id"),
			"nonce": q.Get("nonce"), "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(),
		}
		if q.Get("test_iat") == "future" {
			payload["iat"] = time.Now().Add(2 * time.Minute).Unix()
		}
		switch q.Get("test_azp") {
		case "mismatch":
			payload["azp"] = "other-client"
		case "multi_aud_no_azp":
			payload["aud"] = []string{q.Get("client_id"), "other-aud"}
		}
		if q.Get("max_age") == "0" && q.Get("prompt") == "login" {
			switch q.Get("test_auth_time") {
			case "missing":
			case "stale":
				payload["auth_time"] = time.Now().Add(-6 * time.Minute).Unix()
			case "future":
				payload["auth_time"] = time.Now().Add(time.Hour).Unix()
			case "skew_ok":
				payload["auth_time"] = time.Now().Add(30 * time.Second).Unix()
			case "skew_far":
				payload["auth_time"] = time.Now().Add(2 * time.Minute).Unix()
			default:
				payload["auth_time"] = time.Now().Unix()
			}
		}
		claims, _ := json.Marshal(payload)
		signed, err := signer.Sign(claims)
		if err != nil {
			t.Error(err)
			return
		}
		raw, err := signed.CompactSerialize()
		if err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "access", "id_token": raw, "token_type": "Bearer"})
	})
	return p.URL
}

func oidcRequest(t *testing.T, dest string, form url.Values, want int, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	method := "GET"
	if form != nil {
		method = "POST"
	}
	req, err := http.NewRequest(method, dest, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != want {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		t.Fatalf("got %d, want %d: %s", resp.StatusCode, want, body)
	}
	return resp
}

func oidcResponseCookie(t *testing.T, r *http.Response, name string) *http.Cookie {
	t.Helper()
	for _, c := range r.Cookies() {
		if c.Name == name && c.Value != "" {
			return c
		}
	}
	t.Fatalf("missing %s cookie", name)
	return nil
}

func oidcReturn(t *testing.T, start *http.Response, subject string) string {
	t.Helper()
	dest, err := start.Location()
	if start.StatusCode == http.StatusOK {
		body, _ := io.ReadAll(start.Body)
		_, link, _ := strings.Cut(string(body), `href="`)
		link, _, _ = strings.Cut(link, `"`)
		dest, err = url.Parse(html.UnescapeString(link))
	}
	if err != nil {
		t.Fatal(err)
	}
	q := dest.Query()
	if q.Get("state") == "" || q.Get("nonce") == "" || q.Get("scope") != "openid" || strings.Contains(dest.String(), "test-secret") {
		t.Fatal("invalid authorize request")
	}
	q.Set("sub", subject)
	return q.Get("redirect_uri") + "?" + url.Values{"state": {q.Get("state")}, "code": {q.Encode()}}.Encode()
}

func TestOIDCAdminAndLogin(t *testing.T) {
	issuer := oidcProvider(t)
	path := filepath.Join(t.TempDir(), "liseur.toml")
	if err := os.WriteFile(path, []byte("insecure_http = true\n# keep this\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = path })
	admin := loginCookie(t, ts)
	otherPasswordSession := loginCookie(t, ts)
	if code, _ := postForm(t, ts, admin, "/ui/admin/oidc", url.Values{}); code != 403 {
		t.Fatal("non-admin could configure OIDC")
	}
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	const settings = "/ui/settings?section=admin&view=oidc"
	_, body := page(t, ts, admin, settings)
	if !strings.Contains(body, ts.URL+config.OIDCCallback) {
		t.Fatal("missing callback URL")
	}
	form := url.Values{"issuer": {issuer}, "client_id": {"client"}, "client_secret": {"test-secret"}, "redirect_url": {ts.URL + config.OIDCCallback}, "admin_password": {"hunter2hunter"}}
	oidcRequest(t, ts.URL+"/ui/admin/oidc", form, 403, admin)
	form.Set("csrf", extractCSRF(t, body))
	start := oidcRequest(t, ts.URL+"/ui/admin/oidc", form, 200, admin)
	tx := oidcResponseCookie(t, start, oidcCookie)
	callback := oidcReturn(t, start, "alice-id")
	_, body = page(t, ts, nil, "/ui/login")
	if !strings.Contains(body, `name="password"`) {
		t.Fatal("password removed before successful test")
	}
	oidcRequest(t, callback, nil, 400, &http.Cookie{Name: oidcCookie, Value: "wrong"}, admin)
	resp := oidcRequest(t, callback, nil, 303, tx, admin)
	oidcRequest(t, callback, nil, 400, tx, admin)
	oidcRequest(t, ts.URL+"/ui/settings", nil, 303, admin)
	admin = oidcResponseCookie(t, resp, cookieName)
	_, body = page(t, ts, admin, settings)
	if strings.Contains(body, "test-secret") || !strings.Contains(body, "Disable OpenID Connect") {
		t.Fatal("unexpected saved settings")
	}
	csrf := extractCSRF(t, body)
	for _, p := range []string{"/ui/login", "/ui/settings", "/ui/settings?section=admin&view=users"} {
		cookie := admin
		if p == "/ui/login" {
			cookie = nil
		}
		_, body = page(t, ts, cookie, p)
		if cookie == nil && !strings.Contains(body, "oidc/login") {
			t.Fatal("missing OIDC sign-in")
		}
		for _, forbidden := range []string{`name="username"`, `type="password"`, "Invite codes"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s still offers %s", p, forbidden)
			}
		}
	}
	for _, p := range []string{"/ui/login", "/ui/setup", "/ui/settings/password", "/ui/admin/users/u1/password", "/ui/admin/invites"} {
		oidcRequest(t, ts.URL+p, url.Values{"csrf": {csrf}, "username": {"alice"}, "password": {"hunter2hunter"}}, 403, admin)
	}
	login := func(sub string, want int) *http.Response {
		start := oidcRequest(t, ts.URL+"/ui/oidc/login?next=https://example.com", nil, 303)
		return oidcRequest(t, oidcReturn(t, start, sub), nil, want, oidcResponseCookie(t, start, oidcCookie))
	}
	login("unlinked", 403)

	// A silent SSO login is sufficient for ordinary use, never for a
	// privileged mutation. The provider must attest to a fresh login.
	silent := oidcResponseCookie(t, login("alice-id", 303), cookieName)
	_, pageHTML := page(t, ts, silent, settings)
	_, denied := postForm(t, ts, silent, "/ui/admin/oidc", url.Values{"csrf": {extractCSRF(t, pageHTML)}, "disable": {"1"}})
	if !strings.Contains(denied, "sign in again with OpenID Connect") {
		t.Fatal("silent SSO granted admin reauthentication")
	}
	for _, authTime := range []string{"missing", "stale", "future"} {
		start := oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1", nil, 303, silent)
		dest, _ := url.Parse(oidcReturn(t, start, "alice-id"))
		q := dest.Query()
		code, _ := url.ParseQuery(q.Get("code"))
		code.Set("test_auth_time", authTime)
		q.Set("code", code.Encode())
		dest.RawQuery = q.Encode()
		oidcRequest(t, dest.String(), nil, 401, oidcResponseCookie(t, start, oidcCookie), silent)
	}
	start = oidcRequest(t, ts.URL+"/ui/oidc/login", nil, 303)
	dest, _ := url.Parse(oidcReturn(t, start, "alice-id"))
	q := dest.Query()
	code, _ := url.ParseQuery(q.Get("code"))
	code.Set("nonce", "different")
	q.Set("code", code.Encode())
	dest.RawQuery = q.Encode()
	oidcRequest(t, dest.String(), nil, 401, oidcResponseCookie(t, start, oidcCookie))
	if status, _ := postForm(t, ts, admin, "/ui/admin/users", url.Values{"name": {"bob"}, "csrf": {csrf}}); status != 200 {
		t.Fatalf("create: %d", status)
	}
	bob, err := st.UserByName(t.Context(), "bob")
	if err != nil {
		t.Fatal(err)
	}
	link := func(sub string) string {
		_, body := postForm(t, ts, admin, "/ui/admin/users/"+bob.ID+"/oidc", url.Values{"subject": {sub}, "csrf": {csrf}})
		return body
	}
	if !strings.Contains(link("alice-id"), "unique subject") {
		t.Fatal("allowed duplicate subject")
	}
	if !strings.Contains(link("bob-id"), "Updated OpenID Connect") {
		t.Fatal("could not link bob")
	}
	cfg, err := config.Load(path)
	if err != nil || cfg.OIDC.Subjects[bob.ID] != "bob-id" || cfg.OIDC.Subjects["u1"] != "alice-id" || cfg.OIDC.ClientSecret != "test-secret" {
		t.Fatalf("reload: %v", err)
	}
	resp = login("bob-id", 303)
	if resp.Header.Get("Location") != "../" {
		t.Fatal("unsafe login destination")
	}
	reader := oidcResponseCookie(t, resp, cookieName)
	oidcRequest(t, ts.URL+"/ui/settings", nil, 200, reader)
	oidcRequest(t, ts.URL+settings, nil, 403, reader)
	if err := st.SetUserDisabled(t.Context(), bob.ID, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	login("bob-id", 403)
	if err := st.SetUserDisabled(t.Context(), bob.ID, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	reader = oidcResponseCookie(t, login("bob-id", 303), cookieName)
	start = oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1&view=oidc", nil, 303, admin)
	oidcRequest(t, oidcReturn(t, start, "bob-id"), nil, 403, oidcResponseCookie(t, start, oidcCookie), admin)
	service := auth.NewService(st)
	device, _, err := service.MintToken(t.Context(), bob.ID, "ereader", store.ScopeSet{store.ScopeSync}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, replacement := range []string{"", "replacement-id"} {
		browser, _, err := service.MintReaderToken(t.Context(), bob.ID)
		if err != nil {
			t.Fatal(err)
		}
		link(replacement)
		oidcRequest(t, ts.URL+"/ui/settings", nil, 303, reader)
		login("bob-id", 403)
		if _, err := service.AuthenticateToken(t.Context(), browser); err == nil {
			t.Fatal("old browser token survived link change")
		}
		if _, err := service.AuthenticateToken(t.Context(), device); err != nil {
			t.Fatal("device token revoked with browser")
		}
		link("bob-id")
		oidcRequest(t, ts.URL+"/ui/settings", nil, 303, reader)
		reader = oidcResponseCookie(t, login("bob-id", 303), cookieName)
	}
	start = oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1", nil, 303, silent)
	fresh := oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, 303, oidcResponseCookie(t, start, oidcCookie), silent)
	admin = oidcResponseCookie(t, fresh, cookieName)
	_, body = page(t, ts, admin, settings)
	oidcRequest(t, ts.URL+"/ui/admin/oidc", url.Values{"csrf": {extractCSRF(t, body)}, "disable": {"1"}}, 303, admin)
	oidcRequest(t, ts.URL+"/ui/settings", nil, 303, otherPasswordSession)
	loginCookie(t, ts)
	content, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(content), "# keep this") || strings.Contains(string(content), "test-secret") {
		t.Fatal("config did not preserve unrelated settings or remove the secret")
	}
}

// Use localhost for Liseur and 127.0.0.1 for the provider. The cross-site
// navigation exercises form-action and Strict cookies in a real browser.
func TestOIDCInRealBrowser(t *testing.T) {
	chrome := os.Getenv("LISEUR_CHROME")
	if chrome == "" {
		t.Skip("set LISEUR_CHROME to run the browser check")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is required to drive the browser")
	}

	issuer := oidcProvider(t)
	path := filepath.Join(t.TempDir(), "liseur.toml")
	ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = path })
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "node", filepath.Join("testdata", "oauthbrowser.mjs"))
	cmd.Env = append(os.Environ(), "OAUTH_CHROME="+chrome,
		"OAUTH_ISSUER="+strings.Replace(ts.URL, "127.0.0.1", "localhost", 1), "OIDC_PROVIDER="+issuer)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}

func TestOIDCCallbackCookieUsesPublicPath(t *testing.T) {
	issuer := oidcProvider(t)
	const callback = "https://books.example/sync/ui/oidc/callback"
	ts, _ := testServerCfg(t, func(cfg *config.Config) {
		cfg.OIDC = config.OIDCConfig{Issuer: issuer, ClientID: "client", ClientSecret: "test-secret", RedirectURL: callback, Subjects: map[string]string{"u1": "alice-id"}}
	}, nil)
	start := oidcRequest(t, ts.URL+"/ui/oidc/login", nil, 303)
	tx := oidcResponseCookie(t, start, oidcCookie)
	if tx.Path != "/sync/ui/oidc/callback" {
		t.Fatalf("transaction cookie path %q", tx.Path)
	}
	dest := strings.Replace(oidcReturn(t, start, "alice-id"), callback, ts.URL+config.OIDCCallback, 1)
	resp := oidcRequest(t, dest, nil, 303, tx)
	session := oidcResponseCookie(t, resp, cookieName)
	if session.Path != "/sync/ui/" {
		t.Fatalf("session path %q", session.Path)
	}
	for _, c := range resp.Cookies() {
		if c.Name == oidcCookie && c.MaxAge < 0 && c.Path == tx.Path {
			return
		}
	}
	t.Fatal("transaction cookie not cleared at the public callback path")
}

func TestOIDCCallbackBounceAndProviderError(t *testing.T) {
	issuer := oidcProvider(t)
	ts, _ := testServerCfg(t, func(cfg *config.Config) {
		cfg.OIDC = config.OIDCConfig{
			Issuer: issuer, ClientID: "client", ClientSecret: "test-secret",
			RedirectURL: "https://books.example" + config.OIDCCallback,
			Subjects:    map[string]string{"u1": "alice-id"},
		}
	}, nil)

	// Without liseur_oidc cookie on a cross-site return, callback serves a one-hop bounce.
	bounceResp := oidcRequest(t, ts.URL+config.OIDCCallback+"?state=abc&code=xyz", nil, http.StatusOK)
	bounceBody, _ := io.ReadAll(bounceResp.Body)
	if !strings.Contains(string(bounceBody), "callback?") || !strings.Contains(string(bounceBody), "bounced=1") {
		t.Fatalf("expected bounce page, got %s", bounceBody)
	}
	for _, c := range bounceResp.Cookies() {
		if c.Name == cookieName {
			t.Fatal("bounce page must not set a session cookie")
		}
	}

	// Second hit with bounced=1 and still no cookie fails cleanly with 400.
	oidcRequest(t, ts.URL+config.OIDCCallback+"?bounced=1&state=abc&code=xyz", nil, http.StatusBadRequest)

	// Provider error response with valid transaction cookie returns 400 and clears cookie.
	start := oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusSeeOther)
	tx := oidcResponseCookie(t, start, oidcCookie)
	loc, err := start.Location()
	if err != nil {
		t.Fatal(err)
	}
	errResp := oidcRequest(t, ts.URL+config.OIDCCallback+"?state="+url.QueryEscape(loc.Query().Get("state"))+"&error=access_denied", nil, http.StatusBadRequest, tx)
	cleared := false
	for _, c := range errResp.Cookies() {
		if c.Name == oidcCookie && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("provider error response did not clear transaction cookie")
	}
}

func TestOIDCAuthTimeSkewAndIDTokenClaims(t *testing.T) {
	issuer := oidcProvider(t)
	ts, st := testServerCfg(t, func(cfg *config.Config) {
		cfg.OIDC = config.OIDCConfig{
			Issuer: issuer, ClientID: "client", ClientSecret: "test-secret",
			RedirectURL: "https://books.example" + config.OIDCCallback,
			Subjects:    map[string]string{"u1": "alice-id"},
		}
	}, nil)
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}

	mutateCode := func(rawURL string, k, v string) string {
		dest, err := url.Parse(strings.Replace(rawURL, "https://books.example"+config.OIDCCallback, ts.URL+config.OIDCCallback, 1))
		if err != nil {
			t.Fatal(err)
		}
		q := dest.Query()
		code, _ := url.ParseQuery(q.Get("code"))
		code.Set(k, v)
		q.Set("code", code.Encode())
		dest.RawQuery = q.Encode()
		return dest.String()
	}

	// Sign in via SSO to get an admin session for reauth tests.
	start := oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusSeeOther)
	tx := oidcResponseCookie(t, start, oidcCookie)
	cb := strings.Replace(oidcReturn(t, start, "alice-id"), "https://books.example"+config.OIDCCallback, ts.URL+config.OIDCCallback, 1)
	admin := oidcResponseCookie(t, oidcRequest(t, cb, nil, http.StatusSeeOther, tx), cookieName)

	// Small positive clock skew (+30s) is accepted; larger forward skew (+2m) is rejected.
	start = oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1", nil, http.StatusSeeOther, admin)
	tx = oidcResponseCookie(t, start, oidcCookie)
	resp := oidcRequest(t, mutateCode(oidcReturn(t, start, "alice-id"), "test_auth_time", "skew_ok"), nil, http.StatusSeeOther, tx, admin)
	admin = oidcResponseCookie(t, resp, cookieName)

	start = oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1", nil, http.StatusSeeOther, admin)
	tx = oidcResponseCookie(t, start, oidcCookie)
	oidcRequest(t, mutateCode(oidcReturn(t, start, "alice-id"), "test_auth_time", "skew_far"), nil, http.StatusUnauthorized, tx, admin)

	// Invalid ID token claims: azp mismatch, multi-aud without azp, future iat.
	for _, tc := range []struct {
		name, key, val string
	}{
		{"azp mismatch", "test_azp", "mismatch"},
		{"multi-aud without azp", "test_azp", "multi_aud_no_azp"},
		{"future iat", "test_iat", "future"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusSeeOther)
			tx := oidcResponseCookie(t, start, oidcCookie)
			oidcRequest(t, mutateCode(oidcReturn(t, start, "alice-id"), tc.key, tc.val), nil, http.StatusUnauthorized, tx)
		})
	}
}

func TestOIDCNonHTTPSDiscoveryEndpointReturns502(t *testing.T) {
	issuer := oidcProvider(t)
	var srv *Server
	_, _ = testServerCfg(t, func(cfg *config.Config) {
		cfg.InsecureHTTP = false
		cfg.OIDC = config.OIDCConfig{
			Issuer: issuer, ClientID: "client", ClientSecret: "test-secret",
			RedirectURL: "https://books.example" + config.OIDCCallback,
			Subjects:    map[string]string{"u1": "alice-id"},
		}
	}, func(s *Server) { srv = s })

	req := httptest.NewRequest("GET", "/ui/oidc/login", nil)
	w := httptest.NewRecorder()
	srv.handleOIDCLogin(w, req)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "Invalid OpenID provider endpoint.") {
		t.Fatalf("http discovery endpoint with InsecureHTTP=false: want 502 endpoint error, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestOIDCPublicClientAndActiveSettingsUpdate(t *testing.T) {
	issuer := oidcProvider(t)

	t.Run("public client without secret", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "liseur.toml")
		if err := os.WriteFile(path, []byte("insecure_http = true\n"), 0600); err != nil {
			t.Fatal(err)
		}
		ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = path })
		if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
			t.Fatal(err)
		}
		admin := loginCookie(t, ts)
		_, body := page(t, ts, admin, "/ui/settings?section=admin&view=oidc")
		form := url.Values{
			"csrf":           {extractCSRF(t, body)},
			"issuer":         {issuer},
			"client_id":      {"public-client"},
			"client_secret":  {""},
			"redirect_url":   {ts.URL + config.OIDCCallback},
			"admin_password": {"hunter2hunter"},
		}
		start := oidcRequest(t, ts.URL+"/ui/admin/oidc", form, http.StatusOK, admin)
		tx := oidcResponseCookie(t, start, oidcCookie)
		resp := oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, http.StatusSeeOther, tx, admin)
		oidcResponseCookie(t, resp, cookieName)

		// Ordinary SSO login with the public client succeeds.
		start = oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusSeeOther)
		tx = oidcResponseCookie(t, start, oidcCookie)
		oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, http.StatusSeeOther, tx)
	})

	t.Run("active update preserves secret and blocks provider switch", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "liseur.toml")
		if err := os.WriteFile(path, []byte("insecure_http = true\n"), 0600); err != nil {
			t.Fatal(err)
		}
		ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = path })
		if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
			t.Fatal(err)
		}
		admin := loginCookie(t, ts)
		const settings = "/ui/settings?section=admin&view=oidc"
		_, body := page(t, ts, admin, settings)
		form := url.Values{
			"csrf":           {extractCSRF(t, body)},
			"issuer":         {issuer},
			"client_id":      {"client"},
			"client_secret":  {"test-secret"},
			"redirect_url":   {ts.URL + config.OIDCCallback},
			"admin_password": {"hunter2hunter"},
		}
		start := oidcRequest(t, ts.URL+"/ui/admin/oidc", form, http.StatusOK, admin)
		resp := oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, http.StatusSeeOther, oidcResponseCookie(t, start, oidcCookie), admin)
		admin = oidcResponseCookie(t, resp, cookieName)

		_, body = page(t, ts, admin, settings)
		csrf := extractCSRF(t, body)

		// Changing issuer or client_id while active is refused.
		for _, bad := range []url.Values{
			{"csrf": {csrf}, "issuer": {issuer + "/other"}, "client_id": {"client"}, "redirect_url": {ts.URL + config.OIDCCallback}},
			{"csrf": {csrf}, "issuer": {issuer}, "client_id": {"other-client"}, "redirect_url": {ts.URL + config.OIDCCallback}},
		} {
			_, refused := postForm(t, ts, admin, "/ui/admin/oidc", bad)
			if !strings.Contains(refused, "disable OpenID Connect before switching providers or clients") {
				t.Fatalf("expected provider switch refusal, got %s", refused)
			}
		}

		// Submitting blank client_secret while active preserves existing secret.
		updateForm := url.Values{
			"csrf":          {csrf},
			"issuer":        {issuer},
			"client_id":     {"client"},
			"client_secret": {""},
			"redirect_url":  {ts.URL + config.OIDCCallback},
		}
		start = oidcRequest(t, ts.URL+"/ui/admin/oidc", updateForm, http.StatusOK, admin)
		resp = oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, http.StatusSeeOther, oidcResponseCookie(t, start, oidcCookie), admin)
		oidcResponseCookie(t, resp, cookieName)

		cfg, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.OIDC.ClientSecret != "test-secret" {
			t.Fatalf("blank secret update cleared saved secret: got %q", cfg.OIDC.ClientSecret)
		}
	})
}

func TestOIDCAuthorizationAndEdgeCases(t *testing.T) {
	issuer := oidcProvider(t)

	t.Run("login returns 404 when disabled", func(t *testing.T) {
		ts, _ := testServer(t)
		oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusNotFound)
	})

	t.Run("no config path fails fast without revoking sessions", func(t *testing.T) {
		ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = "" })
		if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
			t.Fatal(err)
		}
		admin := loginCookie(t, ts)
		_, body := page(t, ts, admin, "/ui/settings?section=admin&view=oidc")
		form := url.Values{
			"csrf":           {extractCSRF(t, body)},
			"issuer":         {issuer},
			"client_id":      {"client"},
			"client_secret":  {"test-secret"},
			"redirect_url":   {ts.URL + config.OIDCCallback},
			"admin_password": {"hunter2hunter"},
		}
		code, respBody := postForm(t, ts, admin, "/ui/admin/oidc", form)
		if code != http.StatusOK || !strings.Contains(respBody, "writable configuration file") {
			t.Fatalf("expected writable config file error, got %d: %s", code, respBody)
		}
		// Admin session must remain active.
		oidcRequest(t, ts.URL+"/ui/settings", nil, http.StatusOK, admin)
	})

	t.Run("link route auth, csrf, self-link, and non-admin reauth", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "liseur.toml")
		if err := os.WriteFile(path, []byte("insecure_http = true\n"), 0600); err != nil {
			t.Fatal(err)
		}
		ts, st := testServerCfg(t, nil, func(s *Server) { s.ConfigPath = path })
		if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
			t.Fatal(err)
		}
		// Create a second non-admin user bob before enabling OIDC.
		hash, err := auth.HashPassword("bob-password-123")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.CreateUser(t.Context(), store.User{
			ID: "u2", Name: "bob", Argon2Hash: hash, CreatedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatal(err)
		}

		admin := loginCookie(t, ts)
		_, body := page(t, ts, admin, "/ui/settings?section=admin&view=oidc")
		form := url.Values{
			"csrf":           {extractCSRF(t, body)},
			"issuer":         {issuer},
			"client_id":      {"client"},
			"client_secret":  {"test-secret"},
			"redirect_url":   {ts.URL + config.OIDCCallback},
			"admin_password": {"hunter2hunter"},
		}
		start := oidcRequest(t, ts.URL+"/ui/admin/oidc", form, http.StatusOK, admin)
		resp := oidcRequest(t, oidcReturn(t, start, "alice-id"), nil, http.StatusSeeOther, oidcResponseCookie(t, start, oidcCookie), admin)
		admin = oidcResponseCookie(t, resp, cookieName)

		_, body = page(t, ts, admin, "/ui/settings?section=admin&view=user&user=u2")
		csrf := extractCSRF(t, body)

		// Missing CSRF on link POST returns 403.
		oidcRequest(t, ts.URL+"/ui/admin/users/u2/oidc", url.Values{"subject": {"bob-id"}}, http.StatusForbidden, admin)

		// Self-link on own account is refused.
		_, selfBody := postForm(t, ts, admin, "/ui/admin/users/u1/oidc", url.Values{"csrf": {csrf}, "subject": {"other-sub"}})
		if !strings.Contains(selfBody, "only another account can be linked here") {
			t.Fatalf("expected self-link refusal, got %s", selfBody)
		}

		// Link bob and sign in as non-admin bob.
		_, linkedBody := postForm(t, ts, admin, "/ui/admin/users/u2/oidc", url.Values{"csrf": {csrf}, "subject": {"bob-id"}})
		if !strings.Contains(linkedBody, "Updated OpenID Connect") {
			t.Fatalf("expected bob link success, got %s", linkedBody)
		}
		start = oidcRequest(t, ts.URL+"/ui/oidc/login", nil, http.StatusSeeOther)
		bobCookie := oidcResponseCookie(t, oidcRequest(t, oidcReturn(t, start, "bob-id"), nil, http.StatusSeeOther, oidcResponseCookie(t, start, oidcCookie)), cookieName)

		// Non-admin cannot post to link route (even with a valid CSRF token) or request reauth=1.
		_, bobSettings := page(t, ts, bobCookie, "/ui/settings")
		bobCSRF := extractCSRF(t, bobSettings)
		oidcRequest(t, ts.URL+"/ui/admin/users/u1/oidc", url.Values{"csrf": {bobCSRF}, "subject": {"hijack"}}, http.StatusForbidden, bobCookie)
		oidcRequest(t, ts.URL+"/ui/oidc/login?reauth=1", nil, http.StatusForbidden, bobCookie)
	})
}

func TestReaderTokenAndHandoffOnRevokedSession(t *testing.T) {
	var srv *Server
	ts, st := testServerCfg(t, func(cfg *config.Config) {
		cfg.ReaderOrigin = "https://reader.example"
	}, func(s *Server) { srv = s })

	cookie := loginCookie(t, ts)
	a, err := st.AuthSessionByHash(t.Context(), auth.HashSecret(cookie.Value))
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.UserByID(t.Context(), a.UserID)
	if err != nil {
		t.Fatal(err)
	}

	// Revoke the session before handleReaderToken/handleReaderHandoff call mintReaderToken.
	if err := st.RevokeUserSessions(t.Context(), u.ID); err != nil {
		t.Fatal(err)
	}

	// handleReaderToken must return 401 (not 500).
	form := url.Values{"csrf": {csrfFor(a)}}
	req := httptest.NewRequest("POST", "/ui/reader/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	srv.handleReaderToken(w, req, a, &u)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("handleReaderToken on revoked session: want 401, got %d (%s)", w.Code, w.Body.String())
	}

	// handleReaderHandoff must redirect to login (303, not 500).
	bookID := seedFolderBook(t, st, "f1", "book.epub", "Book")
	handoffReq := httptest.NewRequest("GET", "/ui/books/"+bookID+"/read", nil)
	handoffReq.SetPathValue("id", bookID)
	handoffReq.AddCookie(cookie)
	handoffW := httptest.NewRecorder()
	srv.handleReaderHandoff(handoffW, handoffReq, a, &u)
	if handoffW.Code != http.StatusSeeOther || handoffW.Header().Get("Location") != "../../login" {
		t.Fatalf("handleReaderHandoff on revoked session: want 303 -> ../../login, got %d -> %q", handoffW.Code, handoffW.Header().Get("Location"))
	}
}
