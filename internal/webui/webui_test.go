package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func testServer(t *testing.T) (*httptest.Server, store.Store) {
	t.Helper()
	return testServerCfg(t, nil, nil)
}

// testServerCfg builds the UI against a config and a Server the caller
// can tweak, so transport security and rate limiting can be exercised
// both ways.
func testServerCfg(t *testing.T, mutate func(*config.Config), tune func(*Server)) (*httptest.Server, store.Store) {
	t.Helper()
	st := NewTestStore(t)
	hash, _ := auth.HashPassword("hunter2hunter")
	u := store.User{
		ID: "u1", Name: "alice", Argon2Hash: hash,
		KosyncEnabled: true, KopluginEnabled: true, CreatedAt: time.Now(),
	}
	if err := st.CreateUser(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.InsecureHTTP = true
	if mutate != nil {
		mutate(&cfg)
	}
	s := &Server{St: st, Auth: auth.NewService(st), Cfg: cfg}
	if tune != nil {
		tune(s)
	}
	mux := http.NewServeMux()
	s.Mount(mux, func(h http.Handler) http.Handler {
		return auth.RequireSecureTransport(cfg, h)
	})
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts, st
}

func noRedirect() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func loginCookie(t *testing.T, ts *httptest.Server) *http.Cookie {
	t.Helper()
	return loginCookieAs(t, ts, "alice", "hunter2hunter")
}

// loginCookieAs signs in as somebody other than the account
// testServerCfg makes, which is what a test about what a reader may see
// needs: alice is usually the administrator.
func loginCookieAs(t *testing.T, ts *httptest.Server, name, password string) *http.Cookie {
	t.Helper()
	resp, err := noRedirect().PostForm(ts.URL+"/ui/login", url.Values{
		"username": {name}, "password": {password},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	t.Fatalf("no session cookie for %s", name)
	return nil
}

func page(t *testing.T, ts *httptest.Server, cookie *http.Cookie, path string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", ts.URL+path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func postForm(t *testing.T, ts *httptest.Server, cookie *http.Cookie, path string, form url.Values) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// A settings mutation answers with Post/Redirect/Get, so the notice
	// it produced is on the page the browser is sent to, not in this
	// response. Follow that one hop the way a browser would — including
	// the library, which is where adding a server's first folder sends
	// it instead of back to Folders. Any other redirect — the bounce to
	// /ui/login a revoked session gets, say — is returned as it is,
	// because it is the thing under test.
	if resp.StatusCode == http.StatusSeeOther {
		loc, err := req.URL.Parse(resp.Header.Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(loc.Path, "/ui/settings") || loc.Path == "/ui/library" {
			return page(t, ts, cookie, loc.RequestURI())
		}
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func extractCSRF(t *testing.T, html string) string {
	t.Helper()
	const marker = `name="csrf" value="`
	i := strings.Index(html, marker)
	if i < 0 {
		t.Fatal("no csrf field in page")
	}
	rest := html[i+len(marker):]
	return rest[:strings.Index(rest, `"`)]
}

func secretFromPage(t *testing.T, html string) string {
	t.Helper()
	const marker = `<code class="big" id="flash-secret-value">`
	i := strings.Index(html, marker)
	if i < 0 {
		t.Fatalf("no shown-once secret in page: %s", html)
	}
	rest := html[i+len(marker):]
	end := strings.Index(rest, "</code>")
	if end < 0 {
		t.Fatalf("unterminated shown-once secret in page: %s", html)
	}
	return rest[:end]
}

func TestAuthFlowAndPages(t *testing.T) {
	ts, _ := testServer(t)

	// Root 301s with a relative Location (subpath-safe).
	resp, _ := noRedirect().Get(ts.URL + "/")
	resp.Body.Close()
	if resp.StatusCode != 301 || resp.Header.Get("Location") != "ui/" {
		t.Fatalf("root: want 301 -> ui/, got %d -> %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	// Following the root redirect lands on the UI (login page when
	// signed out).
	resp, err := http.DefaultClient.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), "Sign in") {
		t.Fatalf("root follow: %d", resp.StatusCode)
	}

	// /ui normalizes to /ui/ so relative links share one base.
	resp, _ = noRedirect().Get(ts.URL + "/ui")
	resp.Body.Close()
	if resp.StatusCode != 301 || resp.Header.Get("Location") != "ui/" {
		t.Fatalf("/ui: want 301 -> ui/, got %d -> %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	// Unauthenticated pages redirect (relatively) to the login page.
	resp, _ = noRedirect().Get(ts.URL + "/ui/library")
	resp.Body.Close()
	if resp.StatusCode != 303 || resp.Header.Get("Location") != "login" {
		t.Fatalf("unauth /ui/works: want 303 -> login, got %d -> %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	// Depth-aware: from a nested page the relative target needs "../".
	resp, _ = noRedirect().Get(ts.URL + "/ui/works/xyz")
	resp.Body.Close()
	if resp.StatusCode != 303 || resp.Header.Get("Location") != "../login" {
		t.Fatalf("unauth /ui/works/xyz: want 303 -> ../login, got %d -> %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	// Following redirects renders the login form.
	code, body := page(t, ts, nil, "/ui")
	if code != 200 || !strings.Contains(body, "Sign in") {
		t.Fatalf("unauth /ui: %d", code)
	}

	// Bad login re-renders with error.
	code, body = postForm(t, ts, nil, "/ui/login", url.Values{
		"username": {"alice"}, "password": {"wrong"},
	})
	if code != 200 || !strings.Contains(body, "invalid credentials") {
		t.Fatalf("bad login: %d", code)
	}

	cookie := loginCookie(t, ts)

	for _, path := range []string{"/ui", "/ui/", "/ui/library", "/ui/settings", "/ui/settings?section=devices"} {
		code, body = page(t, ts, cookie, path)
		if code != 200 || !strings.Contains(body, "liseur-sync") {
			t.Fatalf("%s: %d", path, code)
		}
		// Pages must render only relative URLs so they work behind a
		// prefix-stripping proxy.
		for _, abs := range []string{`href="/`, `action="/`, `src="/`} {
			if strings.Contains(body, abs) {
				t.Fatalf("%s: absolute URL %q in page", path, abs)
			}
		}
	}
	// Insights shows the day chart, the stat cards and the span picker.
	// Thirty days is the default span, which is drawn as bars; the
	// heatmap has its own test below.
	_, body = page(t, ts, cookie, "/ui/insights")
	if !strings.Contains(body, "daybars") || !strings.Contains(body, "day streak") {
		t.Fatal("insights missing chart/stats")
	}
	if !strings.Contains(body, `id="span-pick"`) {
		t.Fatal("insights missing the span picker")
	}
	// The admin tab is forbidden to an ordinary account, and the rail does
	// not advertise it in the first place.
	_, body = page(t, ts, cookie, "/ui")
	if strings.Contains(body, `>Administration<`) {
		t.Fatal("rail offers Administration to a non-admin")
	}
	code, body = page(t, ts, cookie, "/ui/settings?section=admin")
	if code != 403 {
		t.Fatalf("admin Settings tab as a non-admin: want 403, got %d", code)
	}
	if !strings.Contains(body, "Not allowed") {
		t.Fatalf("admin Settings denial is not the rendered page: %q", body)
	}
	for _, p := range []string{
		"/ui/admin", "/ui/admin/users", "/ui/admin/users/u1", "/ui/admin/folders",
		"/ui/admin/maintenance",
	} {
		code, _ = page(t, ts, cookie, p)
		if code != http.StatusNotFound {
			t.Fatalf("removed GET %s as a non-admin: want 404, got %d", p, code)
		}
	}
	for _, p := range []string{
		"/ui/admin/invites", "/ui/admin/users", "/ui/admin/users/u1/password",
		"/ui/admin/users/u1/admin", "/ui/admin/users/u1/disabled",
		"/ui/admin/users/u1/credentials/revoke",
		"/ui/admin/users/u1/tokens/t1/revoke", "/ui/admin/users/u1/kosync/s1/revoke",
		"/ui/admin/users/u1/koplugin/k1/revoke",
		"/ui/admin/folders", "/ui/admin/folders/f1/delete",
		"/ui/admin/folders/f1/scan", "/ui/admin/folders/scan-all",
		"/ui/admin/users/u1/tokens", "/ui/admin/users/u1/pairing",
		"/ui/admin/users/u1/koplugin", "/ui/admin/users/u1/backfill",
	} {
		if code, _ := postForm(t, ts, cookie, p, url.Values{}); code != 403 {
			t.Fatalf("POST %s as a non-admin: want 403, got %d", p, code)
		}
	}
}

func TestDevicesCRUDAndCSRF(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings?section=devices")
	csrf := extractCSRF(t, body)

	// Mutation without CSRF is rejected.
	code, _ := postForm(t, ts, cookie, "/ui/tokens", url.Values{"name": {"x"}, "scope": {"sync"}})
	if code != 403 {
		t.Fatalf("no-CSRF token create: want 403, got %d", code)
	}

	// Create a token with CSRF.
	code, body = postForm(t, ts, cookie, "/ui/tokens", url.Values{
		"name": {"Test Dev"}, "scopes": {"sync", "library-read"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "shown once") {
		t.Fatalf("token create: %d", code)
	}

	// The new token appears in the store.
	toks, _ := st.ListTokens(t.Context(), "u1")
	if len(toks) != 1 || toks[0].Name != "Test Dev" ||
		toks[0].Scopes.String() != "sync,library-read" {
		t.Fatalf("tokens: %+v", toks)
	}
	deviceID := toks[0].DeviceID

	// Updating scopes preserves the token and device identities.
	code, body = postForm(t, ts, cookie, "/ui/tokens/"+toks[0].ID+"/scopes", url.Values{
		"scopes": {"read-insights", "library-read"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "Token scopes updated") {
		t.Fatalf("token scope update: %d", code)
	}
	toks, _ = st.ListTokens(t.Context(), "u1")
	if len(toks) != 1 || toks[0].DeviceID != deviceID ||
		toks[0].Scopes.String() != "read-insights,library-read" {
		t.Fatalf("updated token: %+v", toks)
	}

	// Pairing code generation.
	code, body = postForm(t, ts, cookie, "/ui/pairing", url.Values{"csrf": {csrf}})
	if code != 200 || !strings.Contains(body, "pairing code") {
		t.Fatalf("pairing: %d", code)
	}

	// koplugin capability.
	code, body = postForm(t, ts, cookie, "/ui/koplugin", url.Values{
		"name": {"Kobo"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "KoInsight server URL for Kobo") {
		t.Fatalf("koplugin create: %d", code)
	}
	// The flash carries the whole URL, so nobody has to assemble it from
	// a placeholder by hand.
	if !regexp.MustCompile(`id="flash-secret-value">https?://[^<]+/adapter/koplugin/[A-Za-z0-9_-]{20,}<`).MatchString(body) {
		t.Fatalf("koplugin flash does not show the full server URL: %s", body)
	}
	devs, _ := st.ListKopluginDevices(t.Context(), "u1")
	if len(devs) != 1 {
		t.Fatalf("koplugin devices: %+v", devs)
	}

	// Revoke it.
	code, _ = postForm(t, ts, cookie, "/ui/koplugin/"+devs[0].ID+"/revoke", url.Values{"csrf": {csrf}})
	if code != 200 {
		t.Fatalf("koplugin revoke: %d", code)
	}
	devs, _ = st.ListKopluginDevices(t.Context(), "u1")
	if devs[0].RevokedAt == nil {
		t.Fatal("capability not revoked")
	}
}

// devicesPages is the whole Devices section: the default page and the Apps
// and OPDS pages, joined. It is for tests that look across the cards rather
// than at one page.
func devicesPages(t *testing.T, ts *httptest.Server, cookie *http.Cookie) (int, string) {
	t.Helper()
	var all strings.Builder
	code := http.StatusOK
	for _, path := range []string{
		"/ui/settings?section=devices",
		"/ui/settings?section=devices&view=apps",
		"/ui/settings?section=devices&view=opds",
	} {
		c, body := page(t, ts, cookie, path)
		if c != http.StatusOK {
			code = c
		}
		all.WriteString(body)
	}
	return code, all.String()
}

// TestDevicesAreSeparatePages pins the split: each kind of credential has
// one page, the others are not on it, and a mutation brings you back to
// the page it belongs to.
func TestDevicesAreSeparatePages(t *testing.T) {
	ts, _ := testServer(t)
	cookie := loginCookie(t, ts)

	pages := []struct {
		name, path string
		has, not   []string
	}{
		{"e-readers", "/ui/settings?section=devices",
			[]string{"Set up KOReader", "KOReader (kosync)", "KOReader statistics plugin", "Pair an e-reader"},
			[]string{"API tokens", "OPDS catalog</h2>", "<h2>Browsers</h2>"}},
		{"apps", "/ui/settings?section=devices&view=apps",
			[]string{"API tokens", "<h2>Browsers</h2>", "Apps such as Liseur"},
			[]string{"Set up KOReader", "KOReader (kosync)", "OPDS catalog</h2>"}},
		{"opds", "/ui/settings?section=devices&view=opds",
			[]string{"OPDS catalog</h2>", ts.URL + "/opds/v1.2"},
			[]string{"Set up KOReader", "API tokens", "<h2>Browsers</h2>"}},
	}
	for _, p := range pages {
		code, body := page(t, ts, cookie, p.path)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", p.name, code)
		}
		for _, want := range p.has {
			if !strings.Contains(body, want) {
				t.Errorf("%s page is missing %q", p.name, want)
			}
		}
		for _, gone := range p.not {
			if strings.Contains(body, gone) {
				t.Errorf("%s page still carries %q", p.name, gone)
			}
		}
		for _, tab := range []string{"E-readers", "Apps", "OPDS"} {
			if !strings.Contains(body, ">"+tab+"</a>") {
				t.Errorf("%s page has no %q tab", p.name, tab)
			}
		}
		if got := strings.Count(body, `aria-current="page">`+map[string]string{"e-readers": "E-readers", "apps": "Apps", "opds": "OPDS"}[p.name]+"</a>"); got != 1 {
			t.Errorf("%s page marks its own tab current %d times, want 1", p.name, got)
		}
	}

	// The two device cards start folded and say how many devices they hold.
	_, folded := page(t, ts, cookie, "/ui/settings?section=devices")
	if got := strings.Count(folded, `<details class="card fold">`); got != 2 {
		t.Errorf("folded device cards = %d, want 2", got)
	}
	if got := strings.Count(folded, "No devices yet"); got != 2 {
		t.Errorf("device counts = %d, want 2", got)
	}

	// A view nobody defined is the default page, not an error.
	code, body := page(t, ts, cookie, "/ui/settings?section=devices&view=nonsense")
	if code != http.StatusOK || !strings.Contains(body, "Set up KOReader") {
		t.Errorf("unknown view: %d", code)
	}

	// Creating a token shows its secret on the Apps page, where the list is.
	_, pageBody := page(t, ts, cookie, "/ui/settings?section=devices&view=apps")
	code, body = postForm(t, ts, cookie, "/ui/tokens", url.Values{
		"csrf": {extractCSRF(t, pageBody)}, "name": {"Boox"}, "scope": {"sync", "library-read"},
	})
	if code != http.StatusOK || !strings.Contains(body, "New token secret") ||
		!strings.Contains(body, `aria-current="page">Apps</a>`) {
		t.Errorf("new token did not land on the Apps page: %d", code)
	}

	// A pairing code goes to the e-readers page.
	_, pageBody = page(t, ts, cookie, "/ui/settings?section=devices")
	code, body = postForm(t, ts, cookie, "/ui/pairing", url.Values{"csrf": {extractCSRF(t, pageBody)}})
	if code != http.StatusOK || !strings.Contains(body, "kosync pairing code") ||
		!strings.Contains(body, `aria-current="page">E-readers</a>`) {
		t.Errorf("pairing code did not land on the E-readers page: %d", code)
	}
	// After an action the cards are open, so the result is in view.
	if !strings.Contains(body, `<details class="card fold" open>`) {
		t.Error("device cards stayed folded after a pairing code")
	}
}

// TestDevicesHideRevokedCredentials: the page lists what a reader can
// use, so a revoked credential is not a row with a state cell — it is
// not a device any more and does not appear at all.
func TestDevicesHideRevokedCredentials(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	now := time.Now()
	for _, tok := range []store.Token{
		{ID: "live-tok", UserID: "u1", DeviceID: "d-live", Name: "Boox Palma",
			Scopes: store.ScopeSet{store.ScopeSync}, SHA256: "live-sha", CreatedAt: now},
		{ID: "dead-tok", UserID: "u1", DeviceID: "d-dead", Name: "Old Phone",
			Scopes: store.ScopeSet{store.ScopeSync}, SHA256: "dead-sha", CreatedAt: now},
	} {
		if err := st.CreateToken(ctx, tok); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RevokeToken(ctx, "u1", "dead-tok"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []struct{ slot, label string }{{"live-slot", "Kobo"}, {"dead-slot", "Retired Kobo"}} {
		if err := st.CreateKosyncDevice(ctx, store.KosyncDevice{
			UserID: "u1", DeviceSlot: d.slot, KeySHA256: d.slot + "-sha", Label: d.label,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RevokeKosyncDevice(ctx, "u1", "dead-slot"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []struct{ id, label string }{{"live-kop", "Clara"}, {"dead-kop", "Old Clara"}} {
		if err := st.CreateKopluginDevice(ctx, store.KopluginDevice{
			ID: d.id, UserID: "u1", TokenSHA256: d.id + "-sha", Label: d.label,
			DeviceID: "koplugin:" + d.label, CreatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RevokeKopluginDevice(ctx, "u1", "dead-kop"); err != nil {
		t.Fatal(err)
	}

	cookie := loginCookie(t, ts)
	code, body := devicesPages(t, ts, cookie)
	if code != 200 {
		t.Fatalf("devices page: %d", code)
	}
	for _, want := range []string{"Boox Palma", "live-slot", "Clara", "Revoke all tokens"} {
		if !strings.Contains(body, want) {
			t.Errorf("devices page is missing the active device %q", want)
		}
	}
	for _, gone := range []string{"Old Phone", "d-dead", "dead-slot", "Retired Kobo", "Old Clara"} {
		if strings.Contains(body, gone) {
			t.Errorf("devices page still lists the revoked %q", gone)
		}
	}
	if strings.Contains(body, ">State<") {
		t.Error("devices page still has a state column")
	}
}

// TestRevokeAllTokens: the button that answers a leaked token when
// nobody knows which one leaked. Every API token goes, browser reader
// credentials stay, and the account keeps its own session.
func TestRevokeAllTokens(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	svc := auth.NewService(st)
	if _, _, err := svc.MintReaderToken(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Boox Palma", "Phone"} {
		if _, _, err := svc.MintToken(ctx, "u1", name, store.ScopeSet{store.ScopeSync}, nil); err != nil {
			t.Fatal(err)
		}
	}

	cookie := loginCookie(t, ts)
	code, body := page(t, ts, cookie, "/ui/settings?section=devices&view=apps")
	if code != 200 || !strings.Contains(body, "Revoke all tokens") {
		t.Fatalf("devices page offers no revoke-all: %d", code)
	}
	// Relative like every other action on the page, so it survives a
	// prefix-stripping proxy.
	if !strings.Contains(body, `action="tokens/revoke"`) {
		t.Fatal("the revoke-all form does not post to a relative path")
	}
	csrf := extractCSRF(t, body)

	if code, _ := postForm(t, ts, cookie, "/ui/tokens/revoke", url.Values{}); code != 403 {
		t.Fatalf("revoke all without CSRF: want 403, got %d", code)
	}
	code, body = postForm(t, ts, cookie, "/ui/tokens/revoke", url.Values{"csrf": {csrf}})
	if code != 200 || !strings.Contains(body, "All API tokens revoked.") {
		t.Fatalf("revoke all: %d", code)
	}
	if !strings.Contains(body, "No active API tokens.") {
		t.Fatal("the page still shows a token table after revoking them all")
	}

	toks, err := st.ListTokens(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	var readers, apis int
	for _, tok := range toks {
		if tok.Name == auth.ReaderTokenName {
			readers++
			if tok.RevokedAt != nil {
				t.Error("revoking API tokens signed the reader out of browser reading")
			}
			continue
		}
		apis++
		if tok.RevokedAt == nil {
			t.Errorf("API token %q survived the sweep", tok.Name)
		}
	}
	if readers != 1 || apis != 2 {
		t.Fatalf("tokens after the sweep: %d readers %d API, want 1 and 2", readers, apis)
	}
}

// A scope the store knows but no page offers is a scope only the admin
// CLI can grant, which is how library-upload shipped: the reader could
// see the offer in the app and had no way to authorise it.
func TestEveryGrantableScopeIsOfferedByTheUI(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings?section=devices&view=apps")
	csrf := extractCSRF(t, body)

	for _, scope := range []store.Scope{
		store.ScopeSync, store.ScopeReadInsights, store.ScopeLibraryRead,
		store.ScopeLibraryManage, store.ScopeLibraryUpload, store.ScopeLibraryDelete,
	} {
		if !strings.Contains(body, `value="`+string(scope)+`"`) {
			t.Errorf("the devices page offers no checkbox for %q", scope)
		}
	}

	// And the one that was missing can be granted, not just displayed.
	code, body := postForm(t, ts, cookie, "/ui/tokens", url.Values{
		"name": {"Phone"}, "scopes": {"sync", "library-upload"}, "csrf": {csrf},
	})
	if code != 200 {
		t.Fatalf("minting a library-upload token: %d", code)
	}
	toks, _ := st.ListTokens(t.Context(), "u1")
	if len(toks) != 1 || !toks[0].Scopes.Contains(store.ScopeLibraryUpload) {
		t.Fatalf("token did not keep the upload scope: %+v", toks)
	}
	if !strings.Contains(body, `<span class="tag">sync</span>`) ||
		!strings.Contains(body, `<span class="tag">library-upload</span>`) ||
		!strings.Contains(body, `<details class="scope-disclosure">`) {
		t.Fatalf("token row does not render scope badges and disclosure: %s", body)
	}
}

func TestSettingsSave(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings")
	csrf := extractCSRF(t, body)

	code, body := postForm(t, ts, cookie, "/ui/settings", url.Values{
		"timezone": {"Europe/Paris"}, "kosync_enabled": {"on"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "Saved") {
		t.Fatalf("settings save: %d", code)
	}
	u, _ := st.UserByID(t.Context(), "u1")
	if u.Timezone != "Europe/Paris" || !u.KosyncEnabled || u.KopluginEnabled {
		t.Fatalf("settings: %+v", u)
	}
}

// The reader prompt is the account's own text: it is saved as written,
// it is refused rather than trimmed when it is absurdly long, and an
// account that has never set one still has none.
func TestSettingsSaveReaderPrompt(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings")
	csrf := extractCSRF(t, body)

	if u, _ := st.UserByID(t.Context(), "u1"); u.ReaderPromptTemplate != "" {
		t.Fatalf("a fresh account came with a prompt: %q", u.ReaderPromptTemplate)
	}

	const prompt = "I am reading {title}, {percent}% in:\n\n\"{text}\""
	code, body := postForm(t, ts, cookie, "/ui/settings", url.Values{
		"timezone": {"UTC"}, "csrf": {csrf}, "reader_prompt": {prompt},
	})
	if code != 200 || !strings.Contains(body, "Saved") {
		t.Fatalf("saving a reader prompt: %d", code)
	}
	u, _ := st.UserByID(t.Context(), "u1")
	if u.ReaderPromptTemplate != prompt {
		t.Fatalf("the reader prompt was not saved as written: %q", u.ReaderPromptTemplate)
	}
	// The form shows it back, so a reader can edit what they wrote.
	if _, shown := page(t, ts, cookie, "/ui/settings"); !strings.Contains(shown, "{percent}") {
		t.Error("the settings form does not show the saved prompt")
	}

	code, body = postForm(t, ts, cookie, "/ui/settings", url.Values{
		"timezone":      {"UTC"},
		"csrf":          {csrf},
		"reader_prompt": {strings.Repeat("x", 4001)},
	})
	if code != 200 || !strings.Contains(body, "too long") {
		t.Fatalf("an over-long prompt: %d %v", code, strings.Contains(body, "too long"))
	}
	if u, _ := st.UserByID(t.Context(), "u1"); u.ReaderPromptTemplate != prompt {
		t.Fatalf("a refused prompt overwrote the saved one: %q", u.ReaderPromptTemplate)
	}

	// Saving with an empty box clears it, which is how the reader's
	// button is turned off again.
	if code, _ = postForm(t, ts, cookie, "/ui/settings", url.Values{
		"timezone": {"UTC"}, "csrf": {csrf}, "reader_prompt": {"  "},
	}); code != 200 {
		t.Fatalf("clearing the reader prompt: %d", code)
	}
	if u, _ := st.UserByID(t.Context(), "u1"); u.ReaderPromptTemplate != "" {
		t.Fatalf("the reader prompt was not cleared: %q", u.ReaderPromptTemplate)
	}
}

func TestAdminInvites(t *testing.T) {
	ts, st := testServerCfg(t, nil, generousReauth)
	// Admin is an account property (ADR-0013), not a token.
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, ts)
	code, body := page(t, ts, cookie, "/ui/settings?section=admin&view=users")
	if code != 200 || !strings.Contains(body, "Invite codes") {
		t.Fatalf("admin users page: %d", code)
	}
	if !strings.Contains(body, `>Administration<`) {
		t.Fatal("Settings hides Administration from an admin")
	}
	csrf := extractCSRF(t, body)
	if got, _ := postForm(t, ts, cookie, "/ui/admin/invites", url.Values{
		"admin_password": {"hunter2hunter"},
	}); got != http.StatusForbidden {
		t.Fatalf("invite without CSRF: want 403, got %d", got)
	}
	for _, password := range []string{"", "wrong-password"} {
		code, body = postForm(t, ts, cookie, "/ui/admin/invites", url.Values{
			"csrf": {csrf}, "admin_password": {password},
		})
		if code != http.StatusOK || !strings.Contains(body, "your password is wrong") {
			t.Fatalf("invite with admin password %q: %d %q", password, code, body)
		}
		if invs, err := st.ListInvites(t.Context(), "u1"); err != nil || len(invs) != 0 {
			t.Fatalf("refused invite created state: %+v err=%v", invs, err)
		}
	}
	code, body = postForm(t, ts, cookie, "/ui/admin/invites", url.Values{
		"csrf": {csrf}, "admin_password": {"hunter2hunter"},
	})
	if code != 200 || !strings.Contains(body, "Invite code") {
		t.Fatalf("invite create: %d", code)
	}
	secret := secretFromPage(t, body)
	if len(secret) != 32 || strings.Count(body, secret) != 1 {
		t.Fatalf("invite code should be shown exactly once: %q", secret)
	}
	// The secret is otherwise only recoverable by drag-selecting text
	// that word-break:break-all forces to wrap, a common source of
	// stray whitespace corrupting a copied code/token.
	if !strings.Contains(body, `data-copy-for="flash-secret-value"`) {
		t.Fatal("shown-once secret has no copy control")
	}
	invs, _ := st.ListInvites(t.Context(), "u1")
	if len(invs) != 1 || invs[0].CodeSHA256 != auth.HashSecret(secret) {
		t.Fatalf("invites: %+v", invs)
	}
	_, nextBody := page(t, ts, cookie, "/ui/settings?section=admin&view=users")
	if strings.Contains(nextBody, secret) {
		t.Fatal("invite code was shown after its creation response")
	}
	// Revocation reduces authority, so CSRF is enough; no password
	// re-verification field is sent.
	code, body = postForm(t, ts, cookie, "/ui/admin/invites/"+invs[0].ID+"/revoke",
		url.Values{"csrf": {csrf}})
	if code != http.StatusOK || !strings.Contains(body, "Invite revoked") {
		t.Fatalf("invite revoke without password: %d %q", code, body)
	}
}

// adminTestDatabaseURL is the planted secret: if the config card ever
// walks the config struct instead of naming its fields, this string
// lands on a web page and the test below says so.
const adminTestDatabaseURL = "postgres://liseur:hunter2secret@db.example/liseur?sslmode=require"

// TestAdminOverview covers the section's landing page: it names the
// build, it counts what the instance holds, and it shows configuration
// without ever showing the database URL — which carries the PostgreSQL
// password and is the one field the card is written by hand to exclude
// (ADR-0013).
func TestAdminOverview(t *testing.T) {
	ts, st := testServerCfg(t, func(c *config.Config) {
		c.Database.Driver = "postgres"
		c.Database.URL = adminTestDatabaseURL
	}, nil)
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, ts)
	code, body := page(t, ts, cookie, "/ui/settings?section=admin")
	if code != 200 {
		t.Fatalf("admin overview: %d", code)
	}
	for _, want := range []string{
		"Overview", "This build", "Accounts", "Folders", "Configuration",
		"Database driver", "postgres",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("overview is missing %q", want)
		}
	}
	// Nested navigation reaches every page of the section, and no page
	// that no longer exists is advertised.
	for _, want := range []string{
		`settings?section=admin&amp;view=users`,
		`settings?section=admin&amp;view=folders`,
		`settings?section=admin&amp;view=mirror`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("subnav is missing %s", want)
		}
	}
	if strings.Contains(body, "view=maintenance") {
		t.Fatal("the subnav still advertises the removed Maintenance page")
	}
	if strings.Contains(body, adminTestDatabaseURL) ||
		strings.Contains(strings.ToLower(body), "password=") {
		t.Fatal("the overview rendered the database connection string")
	}
}

func TestStaticAssets(t *testing.T) {
	ts, _ := testServer(t)
	for _, name := range []string{"style.css", "htmx.min.js"} {
		resp, err := http.Get(ts.URL + "/ui/static/" + name)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("/ui/static/%s: want 200, got %d", name, resp.StatusCode)
		}
	}
}

func TestChangePassword(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings")
	csrf := extractCSRF(t, body)

	// Wrong current password.
	code, body := postForm(t, ts, cookie, "/ui/settings/password", url.Values{
		"current": {"wrong"}, "new": {"new-password-123"}, "repeat": {"new-password-123"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "Current password is wrong") {
		t.Fatalf("wrong current: %d", code)
	}

	// Mismatched new passwords.
	code, body = postForm(t, ts, cookie, "/ui/settings/password", url.Values{
		"current": {"hunter2hunter"}, "new": {"new-password-123"}, "repeat": {"different"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "do not match") {
		t.Fatalf("mismatch: %d", code)
	}

	// Happy path.
	code, body = postForm(t, ts, cookie, "/ui/settings/password", url.Values{
		"current": {"hunter2hunter"}, "new": {"new-password-123"}, "repeat": {"new-password-123"}, "csrf": {csrf},
	})
	if code != 200 || !strings.Contains(body, "Password changed") {
		t.Fatalf("change: %d", code)
	}

	// Old password no longer works; new one does.
	u, _ := st.UserByID(t.Context(), "u1")
	ok, _ := auth.CheckPassword("hunter2hunter", u.Argon2Hash)
	if ok {
		t.Fatal("old password still valid")
	}
	ok, _ = auth.CheckPassword("new-password-123", u.Argon2Hash)
	if !ok {
		t.Fatal("new password not valid")
	}
}

func TestCrossUserIsolation(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	// Second user.
	hash, _ := auth.HashPassword("hunter2hunter")
	ub := store.User{ID: "u2", Name: "bob", Argon2Hash: hash, CreatedAt: time.Now()}
	if err := st.CreateUser(ctx, ub); err != nil {
		t.Fatal(err)
	}
	// Alice has a work.
	if err := st.CreateWork(ctx,
		store.Work{ID: "wa", UserID: "u1", Title: "Alice's Book", CreatedAt: time.Now()},
		nil, []store.Identifier{{Kind: "sha256", Value: "aaaa"}}); err != nil {
		t.Fatal(err)
	}
	// Bob signs in.
	resp, _ := noRedirect().PostForm(ts.URL+"/ui/login", url.Values{
		"username": {"bob"}, "password": {"hunter2hunter"},
	})
	var bobCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			bobCookie = c
		}
	}
	resp.Body.Close()
	if bobCookie == nil {
		t.Fatal("bob login failed")
	}
	// Bob's library is empty; Alice's work 404s for him.
	_, body := page(t, ts, bobCookie, "/ui/library")
	if strings.Contains(body, "Alice's Book") {
		t.Fatal("cross-user leak in library")
	}
	code, _ := page(t, ts, bobCookie, "/ui/works/wa")
	if code != 404 {
		t.Fatalf("cross-user work page: want 404, got %d", code)
	}
}

// TestSecureTransportOnAllUIRoutes is a regression test: only the
// login POST used to be behind RequireSecureTransport, so every other
// session-cookie-bearing route accepted the credential over plain
// HTTP even when insecure_http was false.
func TestSecureTransportOnAllUIRoutes(t *testing.T) {
	// The assistant routes only exist with the feature on, so the run
	// that checks them enables it.
	ts, _ := testServerCfg(t, func(c *config.Config) {
		c.InsecureHTTP = false
		c.MCP.Enabled = true
		c.MCP.PublicURL = "https://books.example"
	}, func(s *Server) {
		s.OAuth = oauth.New(s.St, s.Cfg)
	})
	for _, p := range []string{
		"/ui/", "/ui/login", "/ui/setup", "/ui/library", "/ui/settings",
		"/ui/settings?section=devices", "/ui/settings?section=admin",
		"/ui/library", "/ui/books/x", "/ui/books/x/download", "/ui/books/x/read",
		"/ui/export/library.csv", "/ui/export/goodreads.csv",
		"/ui/search", "/ui/audiobookshelf", "/ui/oauth/authorize",
		"/ui/oidc/login", "/ui/oidc/callback",
	} {
		if code, _ := page(t, ts, nil, p); code != http.StatusForbidden {
			t.Errorf("GET %s over plain HTTP: want 403, got %d", p, code)
		}
	}
	for _, p := range []string{
		"/ui/login", "/ui/setup", "/ui/logout", "/ui/tokens", "/ui/pairing", "/ui/koplugin",
		"/ui/tokens/example/scopes", "/ui/browsers/revoke", "/ui/koreader/setup",
		"/ui/kosync/example/crosspoint",
		"/ui/settings", "/ui/settings/password", "/ui/audiobookshelf",
		"/ui/admin/invites", "/ui/admin/users", "/ui/admin/users/u1/password",
		"/ui/admin/users/u1/admin", "/ui/admin/users/u1/disabled",
		"/ui/admin/users/u1/credentials/revoke",
		"/ui/admin/users/u1/tokens/t1/revoke", "/ui/admin/users/u1/kosync/s1/revoke",
		"/ui/admin/users/u1/koplugin/k1/revoke",
		"/ui/admin/folders", "/ui/admin/folders/f1/delete",
		"/ui/admin/folders/f1/scan", "/ui/admin/folders/scan-all",
		"/ui/admin/users/u1/tokens", "/ui/admin/users/u1/pairing",
		"/ui/admin/users/u1/koplugin", "/ui/admin/users/u1/backfill",
		"/ui/reader/token",
		"/ui/preferences",
		"/ui/library/scan",
		"/ui/oauth/authorize", "/ui/oauth/grants/g1/revoke",
		"/ui/admin/oauth/chatgpt", "/ui/admin/oauth/clients",
		"/ui/admin/oauth/clients/delete", "/ui/admin/oauth/grants/g1/revoke",
		"/ui/admin/oidc", "/ui/admin/users/u1/oidc",
	} {
		if code, _ := postForm(t, ts, nil, p, url.Values{}); code != http.StatusForbidden {
			t.Errorf("POST %s over plain HTTP: want 403, got %d", p, code)
		}
	}
	// Static assets carry no credential and must stay reachable so the
	// rejection page renders.
	if code, _ := page(t, ts, nil, "/ui/static/style.css"); code != http.StatusOK {
		t.Errorf("static asset: want 200, got %d", code)
	}
}

// TestSessionCookieSecureAttribute pins the fix for a cookie whose
// Secure flag came from r.TLS: behind a TLS-terminating proxy r.TLS is
// nil, so the session secret was sent in the clear.
func TestSessionCookieSecureAttribute(t *testing.T) {
	// insecure_http instances are plain HTTP by definition; a Secure
	// cookie would be dropped by the browser and lock the user out.
	ts, _ := testServer(t)
	if c := loginCookie(t, ts); c.Secure {
		t.Error("insecure_http instance: cookie must not be Secure")
	}

	// The proxy case: the backend speaks plain HTTP but the browser is
	// on HTTPS, so the cookie must still be Secure.
	ts2, _ := testServerCfg(t, func(c *config.Config) {
		c.InsecureHTTP = false
		c.TrustedProxies = []string{"127.0.0.0/8", "::1/128"}
	}, nil)
	req, _ := http.NewRequest("POST", ts2.URL+"/ui/login", strings.NewReader(
		url.Values{"username": {"alice"}, "password": {"hunter2hunter"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Forwarded-Proto", "https")
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			got = c
		}
	}
	if got == nil {
		t.Fatal("no session cookie behind proxy")
	}
	if !got.Secure {
		t.Error("cookie must be Secure when the instance requires HTTPS")
	}
	if !got.HttpOnly || got.SameSite != http.SameSiteStrictMode {
		t.Error("cookie must stay HttpOnly and SameSite=Strict")
	}
}

// TestLoginFormRateLimited is a regression test: POST /v1/login was
// rate-limited but POST /ui/login was not, so the form was an
// unthrottled way around the API's limit.
func TestLoginFormRateLimited(t *testing.T) {
	ts, _ := testServerCfg(t, nil, func(s *Server) {
		s.LoginLimiter = auth.NewRateLimiter(3, time.Minute)
	})
	form := url.Values{"username": {"alice"}, "password": {"wrong"}}
	for i := range 3 {
		if code, _ := postForm(t, ts, nil, "/ui/login", form); code != http.StatusOK {
			t.Fatalf("attempt %d: want 200 with an error page, got %d", i+1, code)
		}
	}
	code, body := postForm(t, ts, nil, "/ui/login", form)
	if code != http.StatusTooManyRequests {
		t.Fatalf("fourth attempt: want 429, got %d", code)
	}
	if !strings.Contains(body, "too many attempts") {
		t.Errorf("limited response should render the login page: %s", body)
	}
	// The limiter must not become an authentication bypass.
	if code, _ := postForm(t, ts, nil, "/ui/login", url.Values{
		"username": {"alice"}, "password": {"hunter2hunter"},
	}); code == http.StatusSeeOther {
		t.Error("valid credentials accepted while rate limited")
	}
}

// TestLoginDoesNotLeakUserExistence pins the constant-work check: the
// unknown-user path returned before hashing anything, and argon2id at
// 64 MiB is slow enough that the gap is a usable enumeration oracle.
func TestLoginDoesNotLeakUserExistence(t *testing.T) {
	ts, _ := testServer(t)
	unknownCode, unknownBody := postForm(t, ts, nil, "/ui/login", url.Values{
		"username": {"nosuchuser"}, "password": {"hunter2hunter"},
	})
	knownCode, knownBody := postForm(t, ts, nil, "/ui/login", url.Values{
		"username": {"alice"}, "password": {"wrong"},
	})
	if unknownCode != knownCode || unknownBody != knownBody {
		t.Fatal("unknown user and wrong password must be indistinguishable")
	}

	timeOnce := func(username string) time.Duration {
		start := time.Now()
		postForm(t, ts, nil, "/ui/login", url.Values{
			"username": {username}, "password": {"hunter2hunter"},
		})
		return time.Since(start)
	}
	// Wall-clock timing is noisy, so this only catches the gross case
	// the bug produced: a near-instant return with no hashing at all.
	unknown, known := timeOnce("nosuchuser"), timeOnce("alice")
	if unknown < known/4 {
		t.Errorf("unknown user answered in %v vs %v for a known one; "+
			"the dummy hash check is not running", unknown, known)
	}
}

func TestWorkCardShowsBookCoverWhenMapped(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	ctx := t.Context()

	now := time.Now().UTC()
	bookID := seedFolderBook(t, st, "lib1", "dune.epub", "Dune")

	work := store.Work{
		ID: "w1", UserID: "u1", Title: "Dune", CreatedAt: now,
	}
	if _, err := st.ResolveCatalogBookWork(ctx, "u1", bookID, work, nil, nil, true, now); err != nil {
		t.Fatal(err)
	}

	code, body := page(t, ts, cookie, "/ui/library")
	if code != 200 {
		t.Fatalf("works page: %d", code)
	}
	if !strings.Contains(body, "books/"+bookID+"/cover?size=full") {
		t.Fatalf("reading page does not render cover for mapped work:\n%s", body)
	}
}

// seedFolderBook puts one book in the catalog the only way books get
// there: a folder, and a pass over it that reports what it saw. The
// store mints the id, so the caller is told what it was.
func seedFolderBook(
	t *testing.T, st store.Store, folderID, relative, title string,
) string {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC()
	if _, err := st.FolderByID(ctx, "", folderID); err != nil {
		if err := st.CreateFolder(ctx, store.Folder{
			ID: folderID, Name: "Test Folder", RootPath: t.TempDir(),
			Kind: store.FolderPlain, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	users, err := st.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range users {
		if err := st.AssignUserFolder(ctx, user.ID, folderID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.ReconcileFolder(ctx, folderID, []store.ObservedBook{{
		RelativePath: relative, SizeBytes: 1024, MTime: now,
		ContentSHA256:    strings.Repeat("a", 64),
		OriginalFilename: relative, MediaType: "application/epub+zip",
		Title: title,
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := st.ListCatalogBooks(ctx, "", folderID, nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range books {
		if b.RelativePath == relative {
			return b.ID
		}
	}
	t.Fatalf("no catalogued book at %q", relative)
	return ""
}

// TestCreditStopsAtThree pins the one-line rule on a card: three names,
// then a count. A card is one line of small type, and an anthology with
// nineteen contributors would push the title off it.
func TestCreditStopsAtThree(t *testing.T) {
	for _, c := range []struct {
		names []string
		want  string
	}{
		{nil, ""},
		{[]string{"Ann"}, "Ann"},
		{[]string{"Ann", "Bo", "Cy"}, "Ann, Bo, Cy"},
		{[]string{"Ann", "Bo", "Cy", "Dee"}, "Ann, Bo, Cy and one other"},
		{[]string{"Ann", "Bo", "Cy", "Dee", "Eli"}, "Ann, Bo, Cy and 2 others"},
	} {
		if got := credit(c.names); got != c.want {
			t.Errorf("credit(%v) = %q want %q", c.names, got, c.want)
		}
	}
}

// TestDevicesShowsTheOPDSAddress checks the catalog address is a URL a
// person can retype into a reading app, not a documentation placeholder.
// It is built from the request, so the page has to show the host the
// browser actually reached — a LAN address, a Tailscale name and a
// public hostname are all correct, and only the one in front of them is
// useful.
func TestDevicesShowsTheOPDSAddress(t *testing.T) {
	ts, _ := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := devicesPages(t, ts, cookie)

	want := ts.URL + "/opds/v1.2"
	if !strings.Contains(body, want) {
		t.Fatalf("devices page does not show the OPDS address %q", want)
	}
	if strings.Contains(body, "&lt;host&gt;") {
		t.Fatal("devices page still shows a <host> placeholder")
	}
	// The koplugin address is built the same way and keeps only the
	// capability as a placeholder, since that one is per-device.
	if !strings.Contains(body, ts.URL+"/adapter/koplugin/") {
		t.Fatal("devices page does not show the koplugin server address")
	}
}

// TestSettingsRailAndAdminTab pins the account navigation after the
// account and instance controls were consolidated.
func TestSettingsRailAndAdminTab(t *testing.T) {
	ts, st := testServer(t)
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/library")

	if !strings.Contains(body, `href="settings"`) {
		t.Fatal("the rail does not point at Settings")
	}
	if strings.Contains(body, `href="admin`) {
		t.Fatal("the rail still exposes a separate Admin entry")
	}
	navStart := strings.Index(body, `<nav aria-label="Sections">`)
	if navStart < 0 {
		t.Fatal(`the library page does not contain the Sections navigation`)
	}
	railBody := body[navStart+len(`<nav aria-label="Sections">`):]
	navEnd := strings.Index(railBody, "</nav>")
	if navEnd < 0 {
		t.Fatal(`the Sections navigation is not closed`)
	}
	rail := railBody[:navEnd]
	folders := strings.Index(rail, `settings?section=admin&amp;view=folders`)
	settings := strings.Index(rail, `href="settings"`)
	if folders < 0 || settings < folders || strings.Contains(rail, "Offline shelf") {
		t.Fatal("the rail must place Folders before Settings and omit Offline shelf")
	}
	_, foldersBody := page(t, ts, cookie, "/ui/settings?section=admin&view=folders")
	if !strings.Contains(foldersBody, `href="settings?section=admin&amp;view=folders" aria-current="page"`) {
		t.Fatal("the Folders rail entry is not active on its page")
	}
	_, body = page(t, ts, cookie, "/ui/settings?section=admin")
	if !strings.Contains(body, `settings?section=admin&amp;view=folders`) {
		t.Fatal("the Settings Administration tab does not reach Folders")
	}
	readerServer, _ := testServer(t)
	_, body = page(t, readerServer, loginCookie(t, readerServer), "/ui/library")
	if strings.Contains(body, `settings?section=admin&amp;view=folders`) {
		t.Fatal("the admin Folders entry is visible to a reader")
	}
}

// TestRevokeAllTokensRevokesSpoofedReaderName: the reader exemption is
// the shape of the credential the server mints for itself, not its name.
// A row a person created under the reader's name — no creation edge
// accepts it any more, so it is written straight through the store — is
// an API token and goes with the rest.
func TestRevokeAllTokensRevokesSpoofedReaderName(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	svc := auth.NewService(st)
	if _, _, err := svc.MintReaderToken(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateToken(ctx, store.Token{
		ID: "spoof", UserID: "u1", DeviceID: "d-spoof", Name: auth.ReaderTokenName,
		Scopes: store.ScopeSet{store.ScopeSync}, SHA256: "spoof-sha", CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings?section=devices")
	csrf := extractCSRF(t, body)
	if code, _ := postForm(t, ts, cookie, "/ui/tokens/revoke", url.Values{"csrf": {csrf}}); code != 200 {
		t.Fatalf("revoke all: %d", code)
	}

	toks, err := st.ListTokens(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 2 {
		t.Fatalf("tokens after the sweep: %+v", toks)
	}
	for _, tok := range toks {
		if tok.ID == "spoof" && tok.RevokedAt == nil {
			t.Error(`a token a person named "Web reader" survived revoke all`)
		}
		if auth.IsReaderToken(tok) && tok.RevokedAt != nil {
			t.Error("revoking API tokens signed the browser reader out")
		}
	}
}

// TestCreateTokenRefusesReaderName: the browser reader's name belongs to
// the server, or the exemption it earns is anybody's to take.
func TestCreateTokenRefusesReaderName(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/settings?section=devices")
	csrf := extractCSRF(t, body)

	code, _ := postForm(t, ts, cookie, "/ui/tokens", url.Values{
		"name": {" " + auth.ReaderTokenName + " "}, "scopes": {"sync"}, "csrf": {csrf},
	})
	if code != 400 {
		t.Fatalf("reserved name: want 400, got %d", code)
	}
	if toks, _ := st.ListTokens(t.Context(), "u1"); len(toks) != 0 {
		t.Fatalf("a refused name minted a token anyway: %+v", toks)
	}
}

func TestDevicesSetupGuidesAndDisabledAdapters(t *testing.T) {
	ts, st := testServer(t)
	ctx := t.Context()
	cookie := loginCookie(t, ts)

	// With no paired devices and both adapters enabled, all three setup
	// guides open by default so a new reader sees how to pair.
	_, body := devicesPages(t, ts, cookie)
	if got := strings.Count(body, `<details class="setup-guide" open>`); got != 3 {
		t.Fatalf("open setup guides with 0 devices = %d, want 3", got)
	}

	// A sync-only token does not satisfy OPDS (which requires library-read),
	// so the OPDS setup guide stays open until a library-read token exists.
	now := time.Now()
	if err := st.CreateToken(ctx, store.Token{
		ID: "tok-sync", UserID: "u1", DeviceID: "d-sync", Name: "SyncOnly",
		Scopes: store.ScopeSet{store.ScopeSync}, SHA256: "tok-sync-sha", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	_, body = devicesPages(t, ts, cookie)
	if got := strings.Count(body, `<details class="setup-guide" open>`); got != 3 {
		t.Fatalf("open setup guides with only a sync token = %d, want 3", got)
	}

	// Pairing one device of each kind (including a library-read token for OPDS)
	// collapses the corresponding setup guide on subsequent visits.
	if err := st.CreateToken(ctx, store.Token{
		ID: "tok-1", UserID: "u1", DeviceID: "d-1", Name: "Boox",
		Scopes: store.ScopeSet{store.ScopeSync, store.ScopeLibraryRead}, SHA256: "tok-1-sha", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateKosyncDevice(ctx, store.KosyncDevice{
		UserID: "u1", DeviceSlot: "kobo-slot", KeySHA256: "k-sha", Label: "Kobo",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateKopluginDevice(ctx, store.KopluginDevice{
		ID: "kop-1", UserID: "u1", TokenSHA256: "kop-sha", Label: "Kobo", DeviceID: "koplugin:Kobo", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	_, body = devicesPages(t, ts, cookie)
	if strings.Contains(body, `<details class="setup-guide" open>`) {
		t.Fatal("setup guide stayed open after devices were paired")
	}

	// Turning adapters off while devices are still paired keeps the full
	// cards visible so existing devices can still be seen and revoked.
	if err := st.UpdateUserSettings(ctx, "u1", store.UserSettings{
		Timezone: "UTC", KosyncEnabled: false, KopluginEnabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	_, body = devicesPages(t, ts, cookie)
	if strings.Contains(body, "adapter-disabled") {
		t.Fatal("disabled adapter collapsed while an active device was still paired")
	}

	// Once those devices are revoked, disabled adapters collapse into a
	// quiet notice pointing at Profile & security.
	if err := st.RevokeKosyncDevice(ctx, "u1", "kobo-slot"); err != nil {
		t.Fatal(err)
	}
	if err := st.RevokeKopluginDevice(ctx, "u1", "kop-1"); err != nil {
		t.Fatal(err)
	}
	_, body = devicesPages(t, ts, cookie)
	if got := strings.Count(body, `class="card adapter-disabled"`); got != 2 {
		t.Fatalf("collapsed disabled adapter cards = %d, want 2", got)
	}
	if strings.Contains(body, "Generate pairing code") || strings.Contains(body, "New capability") {
		t.Fatal("disabled adapter still renders its pairing form")
	}
}
