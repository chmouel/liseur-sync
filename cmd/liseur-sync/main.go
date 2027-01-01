package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "time/tzdata" // IANA timezones in FROM scratch images

	"golang.org/x/term"

	"github.com/chmouel/liseur-sync/internal/adapter/koplugin"
	"github.com/chmouel/liseur-sync/internal/adapter/kosync"
	"github.com/chmouel/liseur-sync/internal/admin"
	"github.com/chmouel/liseur-sync/internal/api"
	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/live"
	"github.com/chmouel/liseur-sync/internal/mirror"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/postgres"
	"github.com/chmouel/liseur-sync/internal/store/sqlite"
	"github.com/chmouel/liseur-sync/internal/webui"
)

// maxLiveStreamsPerAccount bounds concurrent /v1/events subscriptions
// for one account: a phone, a couple of tabs and a spare, which is a
// reader rather than a way to hold file descriptors open.
const maxLiveStreamsPerAccount = 8

func openStore(cfg config.Config) (store.Store, error) {
	switch cfg.Database.Driver {
	case "sqlite":
		return sqlite.Open(cfg.Database.URL)
	case "postgres":
		return postgres.Open(cfg.Database.URL)
	}
	return nil, fmt.Errorf("unknown database driver %q", cfg.Database.Driver)
}

// cacheDirFor resolves the configured cache directory. A relative path
// is taken as relative to a SQLite database's directory, so that a
// config naming both by relative path still works whatever directory the
// server is started from.
func cacheDirFor(cfg config.Config) string {
	dir := cfg.Content.CacheDir
	if !filepath.IsAbs(dir) &&
		cfg.Database.Driver == "sqlite" &&
		filepath.IsAbs(cfg.Database.URL) {
		return filepath.Join(filepath.Dir(cfg.Database.URL), dir)
	}
	return dir
}

func main() {
	if code := runMain(os.Args[1:], os.Stderr); code != 0 {
		os.Exit(code)
	}
}

type usageExit struct {
	text string
	code int
}

func (e usageExit) Error() string {
	return e.text
}

func runMain(args []string, stderr io.Writer) int {
	if err := run(args); err != nil {
		var usage usageExit
		if errors.As(err, &usage) {
			fmt.Fprint(stderr, usage.text)
			return usage.code
		}
		slog.Error("fatal", "err", err)
		return 1
	}
	return 0
}

const topUsage = `usage: liseur-sync <command> [flags]

  serve [-config <file>]   run the sync and content server
  scan [-config <file>]    scan watched folders now
  admin [-config <file>]   manage users, tokens, and folders;
                           run "liseur-sync admin help" for subcommands
`

func run(args []string) error {
	if len(args) == 0 {
		return usageExit{text: topUsage, code: 1}
	}
	switch args[0] {
	case "help", "-h", "--help":
		return usageExit{text: topUsage, code: 0}
	case "serve":
		return cmdServe(args[1:])
	case "scan":
		return cmdTopScan(args[1:])
	case "admin":
		return cmdAdmin(args[1:])
	default:
		return usageExit{
			text: fmt.Sprintf("unknown subcommand %q (want serve|scan|admin)\n%s",
				args[0], topUsage),
			code: 1,
		}
	}
}

type mirrorWorker struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type mirrorGroup struct {
	mu     sync.Mutex
	active map[config.MirrorConfig]mirrorWorker
}

// Wait for changed workers to release their cursors and peer sessions
// before starting replacements. Unchanged peers keep their polling timers.
func (g *mirrorGroup) apply(ctx context.Context, runners []*mirror.Runner) {
	g.mu.Lock()
	defer g.mu.Unlock()
	next := make(map[config.MirrorConfig]mirrorWorker, len(runners))
	for _, r := range runners {
		if w, ok := g.active[r.Cfg]; ok {
			next[r.Cfg] = w
			delete(g.active, r.Cfg)
		}
	}
	for _, w := range g.active {
		w.cancel()
	}
	for _, w := range g.active {
		<-w.done
	}
	g.active = next
	for _, r := range runners {
		if _, ok := next[r.Cfg]; ok || ctx.Err() != nil {
			continue
		}
		child, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		next[r.Cfg] = mirrorWorker{cancel: cancel, done: done}
		go func() {
			defer close(done)
			_ = r.Run(child)
		}()
	}
}

func mirrorRunners(st store.Store, cfg config.Config) []*mirror.Runner {
	entries := cfg.EnabledMirrors()
	runners := make([]*mirror.Runner, 0, len(entries))
	for _, entry := range entries {
		runners = append(runners, &mirror.Runner{
			Store: st, Cfg: entry, Log: slog.Default(),
		})
	}
	return runners
}

// defaultConfigPath is the -config flag default: LISEUR_CONFIG if set,
// else the conventional file name in the working directory.
func defaultConfigPath() string {
	if p := os.Getenv("LISEUR_CONFIG"); p != "" {
		return p
	}
	return "liseur-sync.toml"
}

func flagUsage(fs *flag.FlagSet) string {
	var buf bytes.Buffer
	old := fs.Output()
	fs.SetOutput(&buf)
	fs.Usage()
	fs.SetOutput(old)
	return buf.String()
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfgPath := fs.String("config", defaultConfigPath(),
		"path to TOML config file (default liseur-sync.toml, override with LISEUR_CONFIG)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usageExit{text: flagUsage(fs), code: 0}
		}
		return usageExit{text: err.Error() + "\n" + flagUsage(fs), code: 1}
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}

	st, err := openStore(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer st.Close()
	// Migration failure = refuse to start; never run against a
	// partially migrated schema.
	if err := st.Migrate(context.Background()); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	cache, err := content.OpenCache(cacheDirFor(cfg))
	if err != nil {
		return fmt.Errorf("open cover cache: %w", err)
	}
	defer func() { _ = cache.Close() }()

	// One limiter for every path that verifies a password, so the web
	// form and /v1/login share a per-IP budget instead of each
	// offering an unthrottled way around the other.
	loginLimiter := auth.NewRateLimiter(10, time.Minute)
	// OPDS is read traffic wearing a password, not a password attempt:
	// a folder feed's covers and a download are each their own request,
	// so this budget is sized for browsing a shelf rather than for
	// guessing a secret.
	opdsLimiter := auth.NewRateLimiter(300, time.Minute)

	// The reconciler is built before the API server because an upload
	// hands its bytes straight to a pass (ADR-0023), and the watcher
	// wraps the same reconciler rather than a second one.
	reconciler := content.NewReconciler(st, content.ScanLimits{
		MaxFiles:           cfg.Content.ScanMaxFiles,
		MaxDepth:           cfg.Content.ScanMaxDepth,
		EmbeddedSeriesOnly: cfg.Content.EmbeddedSeriesOnly,
	}, cfg.EPUBLimits(), slog.Default())

	// One Ingester is both halves of ADR-0023 and ADR-0025: it is the
	// only thing that writes under a folder root, in either direction.
	ingester := content.NewIngester(reconciler)
	// Live notifications (ADR-0034). The hub is process-local, which is
	// what this deployment is; several replicas would want PostgreSQL
	// LISTEN/NOTIFY here instead. A backend that cannot take the hook
	// simply never notifies, and clients keep their own schedules.
	hub := live.NewHub(maxLiveStreamsPerAccount)
	if n, ok := st.(store.ChangeNotifying); ok {
		n.SetChangeNotifier(hub)
	}
	apiSrv := &api.Server{
		St:                 st,
		Auth:               auth.NewService(st),
		Cfg:                cfg,
		LoginLimiter:       loginLimiter,
		OPDSLimiter:        opdsLimiter,
		Files:              content.NewFiles(st),
		Covers:             cache,
		PublicationIndexes: api.NewPublicationIndexCache(0),
		Ingest:             ingester,
		Removal:            ingester,
		Live:               hub,
		Kosync: &kosync.Server{
			St:          st,
			Cfg:         cfg,
			PairingTTL:  time.Duration(cfg.PairingCodeTTLMin) * time.Minute,
			AuthRateLim: auth.NewRateLimiter(10, time.Minute),
			Files:       content.NewFiles(st),
		},
		Koplugin: &koplugin.Server{St: st},
	}
	// Assistants (ADR-0069). The token endpoint gets its own budget:
	// sharing the login limiter would let a chatty assistant lock its
	// reader out of the login form.
	var oauthSrv *oauth.Server
	if cfg.MCP.Enabled {
		oauthSrv = oauth.New(st, cfg)
		apiSrv.OAuth = oauthSrv
		apiSrv.OAuthLimiter = auth.NewRateLimiter(60, time.Minute)
		apiSrv.MCPLimiter = auth.NewRateLimiter(120, time.Minute)
		apiSrv.BookTexts = api.NewBookTextCache(0)
	}
	// One background worker, not five. The watcher runs a pass over
	// every folder at startup, whenever a tree changes, and on a slow
	// safety timer; a pass is idempotent and holds no state, so there is
	// no queue to drain and nothing to recover on restart (ADR-0017).
	watcher := content.NewWatcher(st, reconciler, slog.Default())
	absService := audiobookshelf.NewService(st, cfg.Audiobookshelf)
	absRunner := &audiobookshelf.Runner{Service: absService, Log: slog.Default()}
	apiSrv.Audiobookshelf = absRunner
	spotifySrv, err := spotify.NewService(st, cfg.Spotify)
	if err != nil {
		return fmt.Errorf("init spotify: %w", err)
	}
	// The UI delegates downloads, covers and uploads back to the API
	// server, so the two surfaces share one implementation of the rules
	// about what a stored file may claim to be, and one about what may
	// be written into a watched folder.
	uiServer := &webui.Server{
		St: st, Auth: auth.NewService(st), Cfg: cfg, ConfigPath: *cfgPath,
		SmartShelfMatcher: apiSrv,
		OAuth:             oauthSrv,
		Spotify:           spotifySrv,
		LoginLimiter:      loginLimiter,
		Downloads:         apiSrv,
		Covers:            apiSrv,
		Uploads:           apiSrv,
		Deletes:           apiSrv,
		Watching:          watcher,
		AudiobookRunner:   absRunner,
	}
	apiSrv.WebUI = uiServer
	apiSrv.Spotify = uiServer.SpotifyService
	bgCtx, bgStop := context.WithCancel(context.Background())
	defer bgStop()
	engine, err := narrate.Start(bgCtx, cfg, filepath.Join(cache.Root(), "narration"), nil)
	if err != nil {
		return fmt.Errorf("start narration engine: %w", err)
	}
	defer engine.Close()
	apiSrv.Narration = engine.Server()
	uiServer.Narration = apiSrv.Narration
	if err := uiServer.StartNarrate(bgCtx, cache.Root()); err != nil {
		return fmt.Errorf("start narration: %w", err)
	}
	if err := apiSrv.StartWorker(bgCtx); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	apiSrv.StartTranslations(bgCtx, filepath.Join(cache.Root(), "translations"))
	mux := apiSrv.Handler()
	materializerDone := make(chan struct{})
	go func() {
		defer close(materializerDone)
		apiSrv.RunMaterializer(bgCtx)
	}()

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           api.LogServerErrors(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Each producer sends at most one terminal error. Buffer all producers so
	// no goroutine can block reporting while coordinated shutdown waits for it.
	errCh := make(chan error, 2)
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		if err := watcher.Run(bgCtx); err != nil {
			errCh <- fmt.Errorf("folder watcher: %w", err)
		}
	}()
	var mirrors mirrorGroup
	uiServer.ApplyMirrors = func(c config.Config) { mirrors.apply(bgCtx, mirrorRunners(st, c)) }
	uiServer.ApplyMirrors(cfg)
	spotifyDone := make(chan struct{})
	go func() {
		defer close(spotifyDone)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-bgCtx.Done():
				return
			case <-ticker.C:
				if sp := uiServer.SpotifyService(); sp != nil {
					if err := sp.Poll(bgCtx, ""); err != nil && bgCtx.Err() == nil {
						slog.Warn("Spotify sync incomplete")
					}
				}
			}
		}
	}()
	absDone := make(chan struct{})
	go func() {
		defer close(absDone)
		_ = absRunner.Run(bgCtx)
	}()
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		slog.Info("listening", "addr", cfg.ListenAddr, "driver", cfg.Database.Driver)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("serve HTTP: %w", err)
		}
	}()

	var runErr error
	select {
	case err := <-errCh:
		runErr = err
	case <-ctx.Done():
	}

	bgStop()
	// Streams are long-lived by design, so Shutdown would wait for
	// every reader to close a tab. Ending them first is what lets the
	// ten seconds below mean anything.
	hub.Close()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	slog.Info("shutting down")
	shutdownErr := srv.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		shutdownErr = errors.Join(shutdownErr, srv.Close())
	}
	<-serverDone
	<-watcherDone
	mirrors.apply(bgCtx, nil)
	<-spotifyDone
	<-absDone
	<-materializerDone
	return errors.Join(runErr, shutdownErr)
}

func cmdAdmin(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			return usageExit{text: admin.Usage, code: 0}
		}
	}
	fs := flag.NewFlagSet("admin", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfgPath := fs.String("config", defaultConfigPath(),
		"path to TOML config file (default liseur-sync.toml, override with LISEUR_CONFIG)")
	// Standard flag parsing: flags must precede the subcommand.
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usageExit{text: admin.Usage, code: 0}
		}
		return usageExit{text: err.Error() + "\n" + admin.Usage, code: 1}
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return usageExit{text: admin.Usage, code: 1}
	}
	// Help must not need a working database: an operator who cannot
	// connect still has to be able to find out what the commands are.
	switch rest[0] {
	case "help", "-h", "--help":
		return usageExit{text: admin.Usage, code: 0}
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	st, err := openStore(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer st.Close()
	if err := st.Migrate(context.Background()); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	// scan and scan-folder need the reconciler, which lives in internal/content
	// and is Linux-only; internal/admin is not, so it is wired here.
	if rest[0] == "scan" || rest[0] == "scan-folder" {
		return cmdScan(cfg, st, "liseur-sync admin "+rest[0], rest[1:])
	}
	if err := admin.Run(st, rest); err != nil {
		var usage admin.UsageError
		if errors.As(err, &usage) {
			return usageExit{text: usage.Error(), code: usage.ExitCode}
		}
		return err
	}
	return nil
}

type cliSpinner struct {
	msg    string
	stopCh chan struct{}
	doneCh chan struct{}
	isTerm bool
}

func startSpinner(msg string, isTerm bool) *cliSpinner {
	s := &cliSpinner{
		msg:    msg,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
		isTerm: isTerm,
	}
	if !isTerm {
		fmt.Printf("%s...\n", msg)
		close(s.doneCh)
		return s
	}
	go func() {
		defer close(s.doneCh)
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		i := 0
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopCh:
				fmt.Print("\r\033[K")
				return
			case <-ticker.C:
				fmt.Printf("\r\033[K%s %s...", frames[i%len(frames)], s.msg)
				i++
			}
		}
	}()
	return s
}

func (s *cliSpinner) stop() {
	if !s.isTerm {
		return
	}
	close(s.stopCh)
	<-s.doneCh
}

func cmdTopScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfgPath := fs.String("config", defaultConfigPath(),
		"path to TOML config file (default liseur-sync.toml, override with LISEUR_CONFIG)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usageExit{text: flagUsage(fs), code: 0}
		}
		return usageExit{text: err.Error() + "\n" + flagUsage(fs), code: 1}
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	st, err := openStore(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer st.Close()
	if err := st.Migrate(context.Background()); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return cmdScan(cfg, st, "liseur-sync scan", fs.Args())
}

// cmdScan runs a reconcile pass on demand over one folder or all of
// them. It is the same code path the watcher runs, so it can do nothing
// the watcher could not, and it is the only way to reconcile from a
// shell or a cron job (the other triggers are the web UI's scan
// buttons).
//
// invocation is how the caller spelled it, so that the usage a mistake
// prints is the command the person actually typed.
// reconcileCounts renders what a pass changed. Every counter is named,
// including the zeroes, so the per-folder lines and the total below them
// say the same thing in the same order and one of them cannot quietly
// fall behind the other when a counter is added.
func reconcileCounts(res store.ReconcileResult) string {
	return fmt.Sprintf(
		"added=%d updated=%d replaced=%d missing=%d returned=%d purged=%d rekeyed=%d",
		res.Added, res.Updated, res.Replaced,
		res.Missing, res.Returned, res.Purged, res.Rekeyed)
}

func cmdScan(cfg config.Config, st store.Store, invocation string, args []string) error {
	needsFolder := strings.HasSuffix(invocation, "scan-folder")
	usage := invocation + " [name|folder-id]"
	if needsFolder {
		usage = invocation + " <name|folder-id>"
	}
	if needsFolder && len(args) != 1 {
		return usageExit{text: "usage: " + usage + "\n" + admin.Usage, code: 2}
	}
	if len(args) > 1 {
		return usageExit{text: "usage: " + usage + "\n" + admin.Usage, code: 2}
	}
	ctx := context.Background()
	var allFolders []store.Folder
	cursor := ""
	for {
		page, err := st.ListFolders(ctx, "", cursor, 200)
		if err != nil {
			return fmt.Errorf("list folders: %w", err)
		}
		allFolders = append(allFolders, page...)
		if len(page) < 200 {
			break
		}
		cursor = store.FolderCursor(page[len(page)-1])
	}

	var targets []store.Folder
	if len(args) == 1 {
		targetName := args[0]
		var byID *store.Folder
		var byName []store.Folder
		for i := range allFolders {
			switch targetName {
			case allFolders[i].ID:
				byID = &allFolders[i]
			case allFolders[i].Name:
				byName = append(byName, allFolders[i])
			}
		}
		switch {
		case byID != nil:
			targets = []store.Folder{*byID}
		case len(byName) == 1:
			targets = []store.Folder{byName[0]}
		case len(byName) > 1:
			ids := make([]string, 0, len(byName))
			for _, f := range byName {
				ids = append(ids, f.ID)
			}
			return fmt.Errorf("%d folders are named %q; use an id: %s",
				len(byName), targetName, strings.Join(ids, " "))
		default:
			return fmt.Errorf("no folder named %q", targetName)
		}
	} else {
		targets = allFolders
		if len(targets) == 0 {
			fmt.Println("no watched folders found to scan")
			return nil
		}
	}

	isTerm := term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("TERM") != "dumb"
	reconciler := content.NewReconciler(st, content.ScanLimits{
		MaxFiles:           cfg.Content.ScanMaxFiles,
		MaxDepth:           cfg.Content.ScanMaxDepth,
		EmbeddedSeriesOnly: cfg.Content.EmbeddedSeriesOnly,
	}, cfg.EPUBLimits(), slog.Default())

	start := time.Now()
	var total store.ReconcileResult
	var scanErrors []string

	for _, folder := range targets {
		sp := startSpinner(fmt.Sprintf("Scanning folder %q", folder.Name), isTerm)
		result, err := reconciler.Reconcile(ctx, folder)
		sp.stop()

		if err != nil {
			scanErrors = append(scanErrors, fmt.Sprintf("%s: %v", folder.Name, err))
			if isTerm {
				fmt.Printf("\033[31m✖\033[0m folder %s (%s) failed: %v\n", folder.Name, folder.ID, err)
			} else {
				fmt.Printf("folder %s (%s) failed: %v\n", folder.Name, folder.ID, err)
			}
			continue
		}

		total.Added += result.Added
		total.Updated += result.Updated
		total.Replaced += result.Replaced
		total.Missing += result.Missing
		total.Returned += result.Returned
		total.Purged += result.Purged
		total.Rekeyed += result.Rekeyed

		if isTerm {
			fmt.Printf("\033[32m✔\033[0m folder %s (%s) reconciled: %s\n",
				folder.Name, folder.ID, reconcileCounts(result))
		} else {
			fmt.Printf("folder %s (%s) reconciled: %s\n",
				folder.Name, folder.ID, reconcileCounts(result))
		}
	}

	if len(targets) > 1 {
		elapsed := time.Since(start).Round(time.Millisecond)
		if isTerm {
			fmt.Printf("\033[32m✔\033[0m Scanned %d folder(s) in %s: %s\n",
				len(targets), elapsed, reconcileCounts(total))
		} else {
			fmt.Printf("Scanned %d folder(s) in %s: %s\n",
				len(targets), elapsed, reconcileCounts(total))
		}
	}

	if len(scanErrors) > 0 {
		return fmt.Errorf("%d scan(s) failed: %s", len(scanErrors), strings.Join(scanErrors, "; "))
	}
	return nil
}
