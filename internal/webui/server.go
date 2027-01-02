// Package webui is the embedded admin/insights UI: templ templates,
// vendored htmx (no CDN), no SPA build step. Sessions are HttpOnly
// SameSite=Strict cookies backed by hashed auth_sessions rows; every
// mutation checks a per-session CSRF token.
package webui

import (
	"context"
	"crypto/subtle"
	"embed"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/api"
	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
)

//go:embed static
var staticFS embed.FS

// staticContent returns the embedded files rooted at static/, so the
// stripped request path matches ("/ui/static/x" -> "x" in static/).
func staticContent() fs.FS {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// Server is the web UI handler set.
type Server struct {
	productions     *productions
	Narration       narrate.Server
	oidc            oidcState
	jobs            *narrateJobs
	Audiobookshelf  Audiobookshelf
	AudiobookRunner *audiobookshelf.Runner
	St              store.Store
	// SmartShelves exposes the Smart Shelves pages and rail entry when true.
	// Disabled by default while the UI is paused.
	SmartShelves bool
	// SmartShelfMatcher is the API's account-scoped evaluator, shared with
	// the versioned REST endpoints so web browsing cannot drift in semantics.
	SmartShelfMatcher interface {
		MatchSmartShelf(context.Context, string, smartshelf.Definition, int, int) (int, []api.SmartShelfMatchedBook, error)
	}
	Auth *auth.Service
	// Cfg is the instance config. The session cookie's Secure
	// attribute derives from it rather than from r.TLS: in the
	// documented deployment TLS terminates at a reverse proxy and the
	// backend is spoken to over HTTP, so r.TLS is nil even though the
	// browser is on HTTPS.
	Cfg config.Config
	// ConfigPath is the TOML file the admin forms read and write. A form
	// applies validated changes to the live service after the write.
	// Cfg remains the immutable startup configuration.
	ConfigPath string
	// Downloads delegates the content server's byte-handling to the
	// API's implementation. It is an interface rather than a concrete
	// server so that this package keeps depending on nothing but the
	// store — and, more importantly, so that there is exactly one
	// implementation of the download rules.
	Downloads Downloader
	// Covers renders book covers. Nil shows the placeholder everywhere,
	// which is a page that looks plain rather than a page that fails.
	Covers CoverServer
	// Uploads receives a book sent from the browser. Like Downloads it
	// is the API's implementation behind an interface, so there is one
	// set of rules about what may be written into a folder. Nil hides
	// the form rather than showing one that cannot work.
	Uploads Uploader
	// Deletes takes a book back out of a folder that accepts uploads
	// (ADR-0025). Nil hides the control.
	Deletes Deleter
	// Watching is told about a folder the moment somebody adds or
	// removes one, so "add a folder and the books show up" is true
	// without a restart. Nil means the server was started without a
	// watcher: a new folder is still catalogued, but not until the
	// periodic safety pass notices it, which is up to half an hour.
	Watching FolderWatcher
	// LoginLimiter throttles the login form. It is the same limiter
	// the API's /v1/login uses, so the two surfaces share one budget
	// per IP and the form cannot be used to sidestep the API's limit.
	LoginLimiter *auth.RateLimiter
	// AdminReauthUserLimiter and AdminReauthIPLimiter throttle the
	// admin panel's password re-verification on two independent
	// budgets, both of which must allow an attempt (ADR-0013). One is
	// keyed on the acting administrator, so an attacker who moves
	// between addresses still runs out; the other on the remote
	// address, so one account cannot spend the instance's whole budget.
	// Mount fills in defaults when they are nil.
	AdminReauthUserLimiter *auth.RateLimiter
	AdminReauthIPLimiter   *auth.RateLimiter
	// OAuth is the assistant endpoint's authorization server
	// (ADR-0069). Nil when [mcp] is off: the consent page is a 404 and
	// the settings pages say the feature is disabled.
	OAuth *oauth.Server
	// Three admin forms read and update different parts of [narrate].
	narrateAdminMu sync.Mutex
	shelfAdminMu   sync.Mutex
	mirrorAdminMu  sync.Mutex
	ApplyMirrors   func(config.Config)
	// Spotify is the optional Spotify audiobook integration. Nil when
	// [spotify] is not configured. Guarded by spotifyMu so the admin
	// settings page can apply changes live without a restart.
	spotifyMu sync.RWMutex
	// spotifyAdminMu serialises the admin save (config file write plus
	// live service swap) as one step.
	spotifyAdminMu sync.Mutex
	Spotify        *spotify.Service
	spotifyMem     spotifyMemStore
	// newSecret is an entropy-failure test hook. Production leaves it nil
	// and generateSecret uses auth.NewSecret.
	newSecret func() (string, error)
}

func (s *Server) generateSecret() (string, error) {
	if s.newSecret != nil {
		return s.newSecret()
	}
	return auth.NewSecret()
}

// FolderWatcher is the watcher surface the admin panel needs. It is an
// interface so this package keeps depending on nothing but the store,
// and so a test can add a folder without an inotify instance.
type FolderWatcher interface {
	Add(ctx context.Context, folder store.Folder)
	Remove(folderID string)
	// ScanFolders runs a pass over each of these folders and waits for
	// all of them, returning what they changed between them.
	//
	// Every scan this UI offers waits. A pass asked for and not waited
	// on cannot say what it found, and "a pass was asked for" is not an
	// answer to the question the button is pressed with. The wait is
	// bounded by the caller (scanBudget), which is what makes it safe to
	// do from a request.
	ScanFolders(ctx context.Context, folders []store.Folder) (store.ReconcileResult, error)
}

const cookieName = "liseur_session"

// csrfFor derives a per-session CSRF token the server can recompute
// without storing plaintext: sha256(stored session hash). Stateless
// double-submit variant bound to the session row.
func csrfFor(a store.AuthSession) string {
	return auth.HashSecret(a.SHA256)
}

func (s *Server) session(r *http.Request) (store.AuthSession, *store.User, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return store.AuthSession{}, nil, false
	}
	a, err := s.St.AuthSessionByHash(r.Context(), auth.HashSecret(c.Value))
	if err != nil || !s.sessionMatchesProvider(a) || a.Kind != "web" || a.RevokedAt != nil || time.Now().After(a.ExpiresAt) {
		return store.AuthSession{}, nil, false
	}
	u, err := s.St.UserByID(r.Context(), a.UserID)
	if err != nil {
		return store.AuthSession{}, nil, false
	}
	return a, &u, true
}

func (s *Server) checkCSRF(r *http.Request, a store.AuthSession) bool {
	return checkCSRFValue(r.FormValue("csrf"), a)
}

// checkCSRFValue compares a token that has already been read. The upload
// form needs this: r.FormValue would parse the multipart body to find
// the field, and that body is a book being streamed to disk.
func checkCSRFValue(got string, a store.AuthSession) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(csrfFor(a))) == 1
}

// redirectRel emits a redirect with a relative Location header. Unlike
// http.Redirect (which would resolve the target against the stripped
// request path), the browser resolves it against its own URL — this is
// what keeps redirects under the proxy prefix.
func redirectRel(w http.ResponseWriter, loc string, code int) {
	w.Header().Set("Location", loc)
	w.WriteHeader(code)
}

// uiPolicy is the Content-Security-Policy every /ui page carries. It is
// as narrow as this UI actually needs, which is very narrow: the whole
// interface is server-rendered HTML, one vendored copy of htmx, one
// small script of our own, one stylesheet and same-origin cover images.
// There is no CDN, no analytics, no font service and no inline anything
// — ADR-0011 banned style attributes for exactly this reason, so the
// progress bars are width classes rather than styles a policy would
// have to permit.
//
// The reason it matters is that this UI displays metadata that arrived
// inside somebody's EPUB: titles, authors, and descriptions that are
// HTML in practice. The sanitizer parses that markup and lets almost
// nothing through, but a sanitizer is one mistake away from being no
// sanitizer at all, and this header is the fence behind it: a script
// that reaches the page still cannot run, and one that runs anyway
// cannot phone anywhere.
//
// The reader page is not covered by this: it writes its own, stricter,
// per-response nonce policy (setReaderPolicy) after this middleware
// runs, because it has to admit the blob: URLs a rendering engine needs
// while refusing everything a publication might try.
const uiPolicy = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self'; " +
	"img-src 'self' data:; " +
	"font-src 'self'; " +
	"connect-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'none'; " +
	"form-action 'self'; " +
	"frame-ancestors 'none'"

// pagePolicy puts the UI's policy and the two headers that go with it
// on a response before the handler writes anything. A handler that
// needs a different policy — the reader does — simply sets its own,
// which replaces this one.
func pagePolicy(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", uiPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		h(w, r)
	}
}

// Mount registers the UI routes. Route patterns stay absolute /ui/...;
// only rendered URLs and redirect Locations are relative, so the UI
// can be served under a stripped subpath (e.g. Caddy `handle_path
// /sync*`, ideally paired with `redir /sync /sync/`).
func (s *Server) Mount(mux *http.ServeMux, secure func(http.Handler) http.Handler) {
	// Every route below carries or sets the session cookie, so all of
	// them go through the transport check — not just the login POST.
	// Static assets are exempt: they hold no credential, and serving
	// the stylesheet keeps the "https required" page readable.
	sec := func(h http.HandlerFunc) http.Handler {
		next := h
		h = func(w http.ResponseWriter, r *http.Request) {
			if s.OIDCEnabled() {
				r = r.WithContext(context.WithValue(r.Context(), oidcKey{}, true))
			}
			next(w, withOfflineEnabled(r, s.Cfg.ReaderOrigin == ""))
		}
		return secure(pagePolicy(h))
	}

	// The sign-in mode can change while the server is running.
	localOnly := func(h http.HandlerFunc) http.Handler {
		return sec(func(w http.ResponseWriter, r *http.Request) {
			if s.OIDCEnabled() {
				http.Error(w, "Password sign-in is disabled.", http.StatusForbidden)
				return
			}
			h(w, r)
		})
	}

	// The re-verification budgets are stricter than the login limiter
	// (10 a minute): this verifier sits behind an authenticated session
	// and guards taking over another account, so an operator who
	// mistypes twice is expected, and a script is not.
	if s.AdminReauthUserLimiter == nil {
		s.AdminReauthUserLimiter = auth.NewRateLimiter(5, 15*time.Minute)
	}
	if s.AdminReauthIPLimiter == nil {
		s.AdminReauthIPLimiter = auth.NewRateLimiter(10, 15*time.Minute)
	}

	mux.Handle("GET /{$}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectRel(w, "ui/", http.StatusMovedPermanently)
	}))
	mux.Handle("GET /ui/audiobookshelf", sec(s.requireAuth(s.handleAudiobookshelf)))
	mux.Handle("POST /ui/audiobookshelf", sec(s.requireAuth(s.handleAudiobookMutation)))
	mux.Handle("GET /ui/static/", http.StripPrefix("/ui/static/",
		// The files are embedded, so they carry no modification time
		// and the response has no validator a browser could ask about
		// — left alone, a browser that cached yesterday's reader keeps
		// running it against today's binary with no error anywhere.
		// no-cache means revalidate, which without a validator means
		// fetch: correct beats cached for a LAN-sized server.
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			http.FileServerFS(staticContent()).ServeHTTP(w, r)
		})))

	// The offline shell is authenticated when opened online, but its
	// data-free assets are public so the service worker can install and
	// refresh without ever handling a session response. A separate reader
	// origin deliberately leaves this same-origin feature unavailable.
	if s.Cfg.ReaderOrigin == "" {
		mux.Handle("GET /ui/offline/{$}", sec(s.requireAuth(s.handleOfflineShell)))
		mux.Handle("GET /ui/offline/account", sec(s.requireAuth(s.handleOfflineAccount)))
		mux.Handle("GET /ui/offline/", pagePolicy(handleOfflineAsset))
		mux.Handle("GET /ui/offline/read/{$}", pagePolicy(s.handleOfflineReaderPage))
		mux.Handle("GET /ui/offline/assets/{name...}", pagePolicy(handleOfflineReaderAsset))
	}

	// /ui normalizes to /ui/ so the front door shares the /ui/ base
	// directory with the other top-level pages and relative links
	// resolve identically everywhere.
	mux.Handle("GET /ui", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Carry the query across: /ui?span=90d is a link somebody
		// bookmarked, and a redirect that dropped it would answer a
		// different question than the one that was asked.
		to := "ui/"
		if r.URL.RawQuery != "" {
			to += "?" + r.URL.RawQuery
		}
		redirectRel(w, to, http.StatusMovedPermanently)
	}))
	frontDoor := s.requireAuth(func(w http.ResponseWriter, r *http.Request, _ store.AuthSession, _ *store.User) {
		// The library is what a reader comes here for, so it is what
		// the front door opens onto. Not a permanent redirect: which
		// page is home is a decision, and a 301 would outlive it in
		// every browser that saw one. It stays behind the sign-in
		// check so a stranger is still asked who they are first.
		redirectRel(w, "library", http.StatusFound)
	})
	mux.Handle("GET /ui/{$}", sec(frontDoor))
	mux.Handle("/ui/", http.NotFoundHandler())
	mux.Handle("GET /ui/insights", sec(s.requireAuth(s.handleInsights)))
	mux.Handle("GET /ui/insights/recap", sec(s.requireAuth(s.handleRecap)))
	mux.Handle("GET /ui/oidc/login", sec(s.rateLimited(s.handleOIDCLogin)))
	mux.Handle("GET /ui/oidc/callback", sec(s.rateLimited(s.handleOIDCCallback)))
	mux.Handle("POST /ui/admin/oidc", sec(s.requireAdminAction("oidc.save", s.handleOIDCAdmin)))
	mux.Handle("POST /ui/admin/users/{id}/oidc", sec(s.requireAdmin(s.handleOIDCLink)))
	mux.Handle("GET /ui/login", sec(func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := s.session(r); ok {
			redirectRel(w, "./", http.StatusSeeOther)
			return
		}
		s.unauthenticatedLanding(w, r)
	}))
	mux.Handle("GET /ui/setup", localOnly(s.handleSetupPage))
	mux.Handle("POST /ui/setup", localOnly(s.rateLimited(s.handleSetup)))
	mux.Handle("GET /ui/library", sec(s.requireAuth(s.handleLibrary)))
	mux.Handle("GET /ui/collections", sec(s.requireAuth(s.handleCollections)))
	mux.Handle("POST /ui/collections", sec(s.requireAuth(s.handleSaveCollections)))
	if s.SmartShelves {
		mux.Handle("GET /ui/smart-shelves", sec(s.requireAuth(s.handleSmartShelves)))
		mux.Handle("GET /ui/smart-shelves/new/{$}", sec(s.requireAuth(s.handleNewSmartShelf)))
		mux.Handle("GET /ui/smart-shelves/{id}", sec(s.requireAuth(s.handleSmartShelfBooks)))
		mux.Handle("GET /ui/smart-shelves/{id}/edit", sec(s.requireAuth(s.handleEditSmartShelf)))
		mux.Handle("POST /ui/smart-shelves", sec(s.requireAuth(s.handleCreateSmartShelf)))
		mux.Handle("POST /ui/smart-shelves/{id}", sec(s.requireAuth(s.handleUpdateSmartShelf)))
		mux.Handle("POST /ui/smart-shelves/{id}/delete", sec(s.requireAuth(s.handleDeleteSmartShelf)))
		mux.Handle("POST /ui/smart-shelves/{id}/duplicate", sec(s.requireAuth(s.handleDuplicateSmartShelf)))
		mux.Handle("POST /ui/smart-shelves/{id}/move", sec(s.requireAuth(s.handleMoveSmartShelf)))
	}
	// The shelf as a file, all of it under one prefix: an export is a
	// download of the library in some other format, and it will not stay
	// at two. Each is a GET with the page's own query string and no CSRF
	// token, because they change nothing: the same rows, read the same
	// way, written as text instead of markup.
	//
	// The second is the same shelf written as the file Goodreads'
	// importer reads. It is a separate address rather than a query
	// parameter on the first, because the two files are not variations
	// of each other: one is the shelf as a table, the other is a shelf
	// going somewhere else.
	mux.Handle("GET /ui/export/library.csv", sec(s.requireAuth(s.handleLibraryCSV)))
	mux.Handle("GET /ui/export/goodreads.csv", sec(s.requireAuth(s.handleLibraryGoodreads)))
	mux.Handle("GET /ui/works/{id}", sec(s.requireAuth(s.handleWork)))
	mux.Handle("GET /ui/books/{id}", sec(s.requireAuth(s.handleBook)))
	mux.Handle("GET /ui/books/{id}/languages", sec(s.requireAuth(s.handleLanguages)))
	mux.Handle("GET /ui/books/{id}/languages/download", sec(s.requireAuth(s.handleLanguages)))
	mux.Handle("POST /ui/books/{id}/languages", sec(s.requireAuth(s.handleLanguages)))
	mux.Handle("GET /ui/books/{id}/download", sec(s.requireAuth(s.handleBookDownload)))
	mux.Handle("POST /ui/books/{id}/audiobookshelf/search", sec(s.requireAuth(s.handleBookAudiobookshelfSearch)))
	mux.Handle("POST /ui/books/{id}/audiobookshelf/link", sec(s.requireAuth(s.handleBookAudiobookshelfLink)))
	mux.Handle("POST /ui/books/{id}/audiobookshelf/action", sec(s.requireAuth(s.handleBookAudiobookshelfAction)))
	mux.Handle("GET /ui/books/{id}/audio", sec(s.requireAuth(s.handleBookAudio)))
	mux.Handle("HEAD /ui/books/{id}/audio", sec(s.requireAuth(s.handleBookAudio)))
	mux.Handle("GET /ui/books/{id}/cover", sec(s.requireAuth(s.handleBookCover)))
	mux.Handle("GET /ui/books/{id}/series",
		sec(s.requireAuth(s.handleSeriesAssignForm)))
	mux.Handle("GET /ui/books/{id}/collections",
		sec(s.requireAuth(s.handleBookCollectionsForm)))
	// Registered ahead of the {kind} pattern only for the reader's sake;
	// the router prefers the literal segment either way.
	mux.Handle("GET /ui/folders/{folder}/search", sec(s.requireAuth(s.handleSearch)))
	// Entities are library-wide (ADR-0019), so they are browsed from the
	// root rather than from inside a folder. A series is read through
	// rather than browsed by, so it has a shelf of its own (ADR-0018)
	// where contributors and tags have a listing.
	mux.Handle("GET /ui/entities/series/suggest",
		sec(s.requireAuth(s.handleSeriesSuggest)))
	mux.Handle("GET /ui/entities/series/{entity}",
		sec(s.requireAuth(s.handleSeriesShelf)))
	mux.Handle("GET /ui/entities/{kind}", sec(s.requireAuth(s.handleEntities)))
	mux.Handle("GET /ui/entities/{kind}/{entity}",
		sec(s.requireAuth(s.handleEntityBooks)))
	mux.Handle("GET /ui/search", sec(s.requireAuth(s.handleTopSearch)))
	mux.Handle("GET /ui/settings", sec(s.requireAuth(s.handleSettings)))

	mux.Handle("POST /ui/login", localOnly(s.rateLimited(s.handleLogin)))
	mux.Handle("POST /ui/logout", sec(s.handleLogout))
	mux.Handle("POST /ui/tokens", sec(s.requireAuth(s.handleCreateToken)))
	mux.Handle("POST /ui/koreader/setup", sec(s.requireAuth(s.handleKOReaderSetup)))
	mux.Handle("POST /ui/tokens/revoke", sec(s.requireAuth(s.handleRevokeAllTokens)))
	mux.Handle("POST /ui/tokens/{id}/scopes", sec(s.requireAuth(s.handleUpdateTokenScopes)))
	mux.Handle("POST /ui/tokens/{id}/revoke", sec(s.requireAuth(s.handleRevokeToken)))
	mux.Handle("POST /ui/browsers/revoke", sec(s.requireAuth(s.handleRevokeBrowsers)))
	mux.Handle("POST /ui/pairing", sec(s.requireAuth(s.handlePairing)))
	mux.Handle("POST /ui/koplugin", sec(s.requireAuth(s.handleCreateKoplugin)))
	mux.Handle("POST /ui/koplugin/{id}/revoke", sec(s.requireAuth(s.handleRevokeKoplugin)))
	mux.Handle("POST /ui/kosync/{slot}/crosspoint", sec(s.requireAuth(s.handleCrossPointPlugin)))
	mux.Handle("POST /ui/kosync/{slot}/revoke", sec(s.requireAuth(s.handleRevokeKosync)))
	mux.Handle("POST /ui/preferences", sec(s.requireAuth(s.handlePreferences)))
	mux.Handle("POST /ui/library/upload", sec(s.requireAuth(s.handleLibraryUpload)))
	mux.Handle("POST /ui/library/scan", sec(s.requireAuth(s.handleLibraryScan)))
	mux.Handle("POST /ui/books/{id}/series", sec(s.requireAuth(s.handleSeriesAssign)))
	mux.Handle("POST /ui/books/{id}/collections", sec(s.requireAuth(s.handleBookCollectionsSave)))
	mux.Handle("GET /ui/spotify", sec(s.requireAuth(s.handleSpotifyLibrary)))
	mux.Handle("POST /ui/spotify/connect", sec(s.requireAuth(s.handleSpotifyConnect)))
	mux.Handle("GET /ui/spotify/callback", sec(http.HandlerFunc(s.handleSpotifyCallback)))
	mux.Handle("POST /ui/spotify/sync", sec(s.requireAuth(s.handleSpotifySync)))
	mux.Handle("POST /ui/spotify/disconnect", sec(s.requireAuth(s.handleSpotifyDisconnect)))
	mux.Handle("POST /ui/books/{id}/spotify/action", sec(s.requireAuth(s.handleSpotifyAction)))
	mux.Handle("POST /ui/books/{id}/spotify/search", sec(s.requireAuth(s.handleBookSpotifySearch)))
	mux.Handle("POST /ui/books/{id}/spotify/link", sec(s.requireAuth(s.handleBookSpotifyLink)))
	mux.Handle("POST /ui/books/{id}/spotify/unlink", sec(s.requireAuth(s.handleBookSpotifyUnlink)))
	mux.Handle("POST /ui/books/{id}/spotify/preview", sec(s.requireAuth(s.handleBookSpotifyPreview)))
	mux.Handle("POST /ui/books/{id}/spotify/apply", sec(s.requireAuth(s.handleBookSpotifyApply)))
	mux.Handle("POST /ui/books/{id}/reading-status", sec(s.requireAuth(s.handleBookReadingStatus)))
	mux.Handle("GET /ui/books/{id}/production", sec(s.requireAuth(s.handleProduction)))
	mux.Handle("GET /ui/books/{id}/production/{job}", sec(s.requireAuth(s.handleProduction)))
	mux.Handle("POST /ui/books/{id}/production", sec(s.requireAuth(s.handleProduction)))
	mux.Handle("POST /ui/books/{id}/generate", sec(s.requireAuth(s.handleGenerate)))
	mux.Handle("GET /ui/books/{id}/generate", sec(s.requireAuth(s.handleGenerationStatus)))
	mux.Handle("GET /ui/books/{id}/recordings", sec(s.requireAuth(s.handleRecordingBrowser)))
	mux.Handle("POST /ui/admin/narrate", sec(s.requireAdminAction("narrate.save", s.handleSaveNarrate)))
	mux.Handle("POST /ui/books/{id}/transcript", sec(s.requireAuth(s.handleTranscript)))
	mux.Handle("POST /ui/books/{id}/audiobook", sec(s.requireAuth(s.handleBookAudiobookUpload)))
	// Deleting (ADR-0024). A work is the reader's own, so it is
	// requireAuth and the store checks whose it is; a catalog row is
	// shared, so retiring one is admin work.
	mux.Handle("POST /ui/works/{id}/delete", sec(s.requireAuth(s.handleDeleteWork)))
	mux.Handle("POST /ui/books/{id}/delete",
		sec(s.requireAdmin(s.handleDeleteMissingBook)))
	// Deleting a book outright (ADR-0025). Admin, because a browser
	// session carries no scopes at all — the account carries the role,
	// a token carries capabilities — so there is nothing here to check
	// library-delete against.
	mux.Handle("POST /ui/books/{id}/destroy",
		sec(s.requireAdmin(s.handleDeleteBookFile)))
	mux.Handle("POST /ui/books/{id}/series/reset",
		sec(s.requireAuth(s.handleSeriesReset)))
	// Renaming a series (ADR-0020). The reset arrives on the same route
	// as a submit button, because the form is one decision: what this
	// shelf is called.
	mux.Handle("POST /ui/entities/series/{entity}/name",
		sec(s.requireAuth(s.handleSeriesRename)))
	// Merging and splitting a shelf (ADR-0021). They are admin work and
	// everybody sees the result, so unlike a rename they have no
	// personal form; the handler says so rather than the router, which
	// is how the shelf can explain the refusal in the reader's terms.
	mux.Handle("POST /ui/entities/series/{entity}/merge",
		sec(s.requireAuth(s.handleSeriesMerge)))
	mux.Handle("POST /ui/entities/series/{entity}/split",
		sec(s.requireAuth(s.handleSeriesSplit)))
	mux.Handle("POST /ui/entities/series/{entity}/unbind",
		sec(s.requireAuth(s.handleSeriesUnbind)))
	mux.Handle("POST /ui/settings", sec(s.requireAuth(s.handleSaveSettings)))
	mux.Handle("POST /ui/admin/mirror", sec(s.requireAdminAction("mirror.save", s.handleSaveMirror)))
	mux.Handle("POST /ui/admin/mirror/delete", sec(s.requireAdminAction("mirror.delete", s.handleDeleteMirror)))
	mux.Handle("POST /ui/admin/audiobookshelf",
		sec(s.requireAdminAction("audiobookshelf.save", s.handleSaveAudiobookshelf)))
	mux.Handle("POST /ui/admin/spotify",
		sec(s.requireAdminAction("spotify.save", s.handleSaveSpotifyAdmin)))
	mux.Handle("POST /ui/settings/password", localOnly(s.requireAuth(s.handleChangePassword)))
	mux.Handle("GET /ui/books/{id}/read", sec(s.handleReaderRoute))
	mux.Handle("POST /ui/reader/token", sec(s.requireAuth(s.handleReaderToken)))
	mux.Handle("POST /ui/admin/users", sec(s.requireAdmin(s.handleAdminCreateUser)))
	mux.Handle("POST /ui/admin/users/{id}/password",
		localOnly(s.requireAdmin(s.handleAdminSetPassword)))
	mux.Handle("POST /ui/admin/users/{id}/admin",
		sec(s.requireAdmin(s.handleAdminSetRole)))
	mux.Handle("POST /ui/admin/users/{id}/disabled",
		sec(s.requireAdmin(s.handleAdminSetDisabled)))
	mux.Handle("POST /ui/admin/users/{id}/folders",
		sec(s.requireAdmin(s.handleAdminSetFolders)))
	mux.Handle("POST /ui/admin/users/{id}/credentials/revoke",
		sec(s.requireAdmin(s.handleAdminRevokeCredentials)))
	mux.Handle("POST /ui/admin/users/{id}/tokens/{tokenID}/revoke",
		sec(s.requireAdmin(s.handleAdminRevokeToken)))
	mux.Handle("POST /ui/admin/users/{id}/kosync/{slot}/revoke",
		sec(s.requireAdmin(s.handleAdminRevokeKosync)))
	mux.Handle("POST /ui/admin/users/{id}/koplugin/{deviceID}/revoke",
		sec(s.requireAdmin(s.handleAdminRevokeKoplugin)))
	mux.Handle("POST /ui/admin/users/{id}/tokens",
		sec(s.requireAdmin(s.handleAdminMintToken)))
	mux.Handle("POST /ui/admin/users/{id}/pairing",
		sec(s.requireAdmin(s.handleAdminPairingCode)))
	mux.Handle("POST /ui/admin/users/{id}/koplugin",
		sec(s.requireAdmin(s.handleAdminCreateKoplugin)))
	mux.Handle("POST /ui/admin/users/{id}/backfill",
		sec(s.requireAdmin(s.handleAdminBackfillWorks)))
	mux.Handle("POST /ui/admin/folders", sec(s.requireAdmin(s.handleAdminCreateFolder)))
	mux.Handle("POST /ui/admin/folders/scan-all",
		sec(s.requireAdmin(s.handleAdminScanAllFolders)))
	mux.Handle("POST /ui/admin/folders/{id}/scan",
		sec(s.requireAdmin(s.handleAdminScanFolder)))
	mux.Handle("POST /ui/admin/folders/{id}/uploads",
		sec(s.requireAdmin(s.handleAdminSetFolderUploads)))
	mux.Handle("POST /ui/admin/folders/{id}/delete",
		sec(s.requireAdmin(s.handleAdminDeleteFolder)))
	// The consent GET resolves its session by hand because an assistant's
	// link arrives cross-site without the cookie.
	if s.OAuth != nil {
		mux.Handle("GET /ui/oauth/authorize", sec(s.handleOAuthAuthorize))
		mux.Handle("POST /ui/oauth/authorize", sec(s.requireAuth(s.handleOAuthDecision)))
		mux.Handle("POST /ui/oauth/grants/{id}/revoke", sec(s.requireAuth(s.handleRevokeOAuthGrant)))
		mux.Handle("POST /ui/admin/oauth/chatgpt",
			sec(s.requireAdminAction("oauth.chatgpt", s.handleAdminChatGPT)))
		mux.Handle("POST /ui/admin/oauth/clients",
			sec(s.requireAdminAction("oauth.client.create", s.handleAdminCreateOAuthClient)))
		mux.Handle("POST /ui/admin/oauth/clients/delete",
			sec(s.requireAdminAction("oauth.client.delete", s.handleAdminDeleteOAuthClient)))
		mux.Handle("POST /ui/admin/oauth/grants/{id}/revoke",
			sec(s.requireAdminAction("oauth.grant.revoke", s.handleAdminRevokeOAuthGrant)))
	}
	mux.Handle("POST /ui/admin/invites", localOnly(s.requireAdmin(s.handleCreateInvite)))
	mux.Handle("POST /ui/admin/invites/{id}/revoke", localOnly(s.requireAdmin(s.handleRevokeInvite)))
}

// requireAuth redirects to the canonical login page when
// unauthenticated, via a relative Location so the browser stays under
// the proxy prefix.
func (s *Server) requireAuth(next func(http.ResponseWriter, *http.Request, store.AuthSession, *store.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, u, ok := s.session(r)
		if !ok {
			redirectRel(w, relPrefix(r.URL.Path)+"login", http.StatusSeeOther)
			return
		}
		s.renewSession(w, r, a)
		r = r.WithContext(context.WithValue(r.Context(), audiobookNavKey{}, s.audiobookAccess(u)))
		r = r.WithContext(context.WithValue(r.Context(), spotifyNavKey{}, s.spotifyEnabled()))
		r = r.WithContext(context.WithValue(r.Context(), smartShelvesNavKey{}, s.SmartShelves))
		next(w, withAdmin(r, s.adminFlag(r, u)), a, u)
	}
}

// adminFlag resolves the signed-in user's admin rights once per
// request, so the shell can decide whether to draw the Admin rail entry
// and requireAdmin can gate on the same answer without asking twice. A
// store failure is nil rather than false: "we could not tell" is a 500
// on an admin route, not a silent denial.
func (s *Server) adminFlag(r *http.Request, u *store.User) *bool {
	isAdmin, err := s.Auth.IsAdmin(r.Context(), u.ID)
	if err != nil {
		return nil
	}
	return &isAdmin
}

// requireAdmin additionally demands admin rights, per the single
// definition in auth.Service.IsAdmin (an active admin-scope token,
// which only the admin CLI or an existing admin can mint). A user
// without them never sees a link here, so arriving is either a typed
// URL or a stale bookmark: both deserve a page that says what happened.
func (s *Server) requireAdmin(next func(http.ResponseWriter, *http.Request, store.AuthSession, *store.User)) http.HandlerFunc {
	return s.requireAdminAction("", next)
}

// requireAdminAction is requireAdmin for a route whose refusals have to leave
// an audit line. An empty action keeps the silent refusal every other admin
// route has always had: a forged or non-administrator mirror mutation is the
// one case the audit trail is asked to record even when nothing was written.
func (s *Server) requireAdminAction(
	action string, next func(http.ResponseWriter, *http.Request, store.AuthSession, *store.User),
) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
		isAdmin := adminFromContext(r)
		if isAdmin == nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		if !*isAdmin {
			if action != "" && r.Method != http.MethodGet {
				logAdminAction(r, u, action, "", errNotAdmin)
			}
			if r.Method == http.MethodGet {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				forbiddenPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a)).
					Render(r.Context(), w)
				return
			}
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r, a, u)
	})
}

// rateLimited throttles a credential-verifying handler per client IP
// (the forwarded client when behind a trusted proxy, never the proxy
// itself). It renders the login page with a message rather than the
// API's JSON 429, since the only caller is a browser form.
func (s *Server) rateLimited(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.LoginLimiter != nil {
			if !s.LoginLimiter.Allow(auth.ClientRateKey(r, s.Cfg)) {
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(http.StatusTooManyRequests)
				loginPage(relPrefix(r.URL.Path), uiCtx(r, nil), "too many attempts, try again later",
					oauthNext(r.FormValue("next"))).
					Render(r.Context(), w)
				return
			}
		}
		next(w, r)
	}
}

// errPasswordBusy is what a browser form shows when the shared password
// capacity is full. The form is rendered again, never the API's JSON.
const errPasswordBusy = "the server is busy, try again in a moment"

// passwordBusy writes the status line for a form refused because the
// shared password capacity is full; the caller renders the page.
func passwordBusy(w http.ResponseWriter) {
	w.Header().Set("Retry-After", auth.PasswordBusyRetryAfter)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusTooManyRequests)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	prefix := relPrefix(r.URL.Path)
	username, password := r.FormValue("username"), r.FormValue("password")
	next := oauthNext(r.FormValue("next"))
	release := auth.BeginPasswordRequest()
	if release == nil {
		passwordBusy(w)
		loginPage(prefix, uiCtx(r, nil), errPasswordBusy, next).Render(r.Context(), w)
		return
	}
	defer release()
	u, err := s.St.UserByName(r.Context(), username)
	if err != nil {
		// Same work as a real check, so an unknown username cannot be
		// told apart from a wrong password by response time.
		auth.CheckDummyPassword(password)
		loginPage(prefix, uiCtx(r, nil), "invalid credentials", next).Render(r.Context(), w)
		return
	}
	ok, err := auth.CheckPassword(password, u.Argon2Hash)
	if err != nil || !ok {
		loginPage(prefix, uiCtx(r, nil), "invalid credentials", next).Render(r.Context(), w)
		return
	}
	if err := s.startSession(w, r, u, ""); err != nil {
		loginPage(prefix, uiCtx(r, nil), "internal error", next).Render(r.Context(), w)
		return
	}
	if next != "" {
		redirectRel(w, next, http.StatusSeeOther)
		return
	}
	redirectRel(w, "./", http.StatusSeeOther)
}

// startSession mints a web session for u and sets the cookie. Sign-in
// and first-run setup share it so that an account created by setup is
// signed in on exactly the same terms as one that typed its password.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u store.User, idPrefix string) error {
	secret, err := auth.NewSecret()
	if err != nil {
		return err
	}
	csrf, err := auth.NewSecret()
	if err != nil {
		return err
	}
	id, err := auth.NewSecret()
	if err != nil {
		return err
	}
	s.oidc.saveMu.RLock()
	defer s.oidc.saveMu.RUnlock()
	now := time.Now()
	session := store.AuthSession{
		ID: idPrefix + id, UserID: u.ID, SHA256: auth.HashSecret(secret), Kind: "web",
		CSRFHash: auth.HashSecret(csrf), CreatedAt: now,
		ExpiresAt: now.Add(s.Cfg.WebSessionTTL()),
	}
	if !s.sessionMatchesProvider(session) {
		return store.ErrConflict
	}
	if err := s.St.CreateAuthSession(r.Context(), session); err != nil {
		return err
	}
	s.setSessionCookie(w, secret, now.Add(s.Cfg.WebSessionTTL()))
	return nil
}

// setSessionCookie is the one place the cookie's attributes are
// written, so minting a session and extending one cannot drift apart in
// how the browser is told to keep it.
//
// Path remains at the UI root even when a nested page renews it. Without
// this, the browser gives the renewed cookie the nested request's
// directory, leaving the original /ui/ cookie to expire.
func (s *Server) setSessionCookie(w http.ResponseWriter, secret string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: secret,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure:  !s.Cfg.InsecureHTTP,
		Path:    s.sessionCookiePath(),
		Expires: expires,
	})
}

// renewalFloor is how far the expiry must move before a request is
// worth a write. The window is measured in months, so refreshing it at
// most once a day per session costs nothing a reader would notice and
// keeps a busy tab from writing a row on every page.
const renewalFloor = 24 * time.Hour

// renewSession slides a live session's expiry forward, so that a
// browser somebody actually reads in is never signed out while a
// browser left alone still lapses. It is deliberately best-effort:
// a store that refuses the update leaves the session exactly as valid
// as it was, and a page must not fail over a housekeeping write.
func (s *Server) renewSession(w http.ResponseWriter, r *http.Request, a store.AuthSession) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return
	}
	now := time.Now()
	want := now.Add(s.Cfg.WebSessionTTL())
	floor := renewalFloor
	if ttl := s.Cfg.WebSessionTTL(); ttl <= floor {
		floor = ttl / 2
	}
	if err := s.St.ExtendAuthSession(r.Context(), a.UserID, a.ID, want, want.Add(-floor), now); err != nil {
		return
	}
	s.setSessionCookie(w, c.Value, want)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	a, _, ok := s.session(r)
	if ok && s.checkCSRF(r, a) {
		// Reader tokens are derived from the session, so they end with
		// it. This revokes them for every session the user has open,
		// not just this one: a tab still signed in re-mints on its next
		// call, whereas a token left alive after a sign-out elsewhere
		// would be exactly the access the user thought they revoked.
		_ = s.Auth.RevokeReaderTokens(r.Context(), a.UserID)
		_ = s.St.RevokeAuthSession(r.Context(), a.UserID, a.ID)
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: "", Path: s.sessionCookiePath(), MaxAge: -1,
	})
	redirectRel(w, "./", http.StatusSeeOther)
}
