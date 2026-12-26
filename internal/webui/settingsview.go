package webui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/buildinfo"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

const (
	settingsProfile = "profile"
	settingsDevices = "devices"
	settingsAdmin   = "admin"

	settingsAdminOverview = "overview"
	settingsAdminUsers    = "users"
	settingsAdminUser     = "user"
	settingsAdminFolders  = "folders"
	settingsAdminMirror   = "mirror"

	settingsAdminAudiobookshelf = "audiobookshelf"
	settingsAdminTranslation    = "translation"
	settingsAdminAudiobooks     = "audiobooks"
	settingsAdminNarrate        = "narrate"
	settingsAdminSpotify        = "spotify"
	settingsAdminOIDC           = "oidc"
	settingsAdminAssistants     = "assistants"

	// The Devices page is three pages, so each kind of credential has
	// one place: the readers that pair with the server (KOReader,
	// CrossPoint), the apps and browsers that hold API tokens, and the
	// OPDS address. E-readers is the default, so ?section=devices alone
	// still lands somewhere sensible.
	settingsDevicesEReaders = "e-readers"
	settingsDevicesApps     = "apps"
	settingsDevicesOPDS     = "opds"
	// AI assistants connected over OAuth (ADR-0069).
	settingsDevicesAssistants = "assistants"
)

const (
	folderOnboardingQuery = "onboarding"
	folderOnboardingValue = "folder"
	folderUploadsQuery    = "folder_uploads"
)

// The create-account form's non-secret state survives a validation
// bounce: what was typed in the name field, and a bitmap of the folder
// ticks with a fingerprint of the folder list it was taken against.
//
// The ticks travel as positions rather than ids because the form may
// legitimately hold 500 folders, and 500 UUIDs in a Location header is
// ~19KB — past what a default nginx accepts, which would turn a plain
// refusal into a proxy error. A bitmap over the same 500 folders is 84
// characters, and the fingerprint is what keeps a positional replay
// from ticking a folder somebody cleared because the list shifted.
const (
	createUserNameQuery = "create_name"
	createTicksQuery    = "create_ticks"
	createShelvesQuery  = "create_shelves"
)

// The reader prompt (see static/reader-prompt.js) is the account's own
// text: the server stores it, hands it to the reader and never
// interprets it. These three constants are everything the settings form
// needs to say about it.
const (
	// readerPromptMax is what the form accepts. It is generous for a
	// prompt and small enough that the column is never a place to keep
	// a document.
	readerPromptMax = 4000

	readerPromptPlaceholders = "{title}, {author}, {series}, {chapter}, " +
		"{page}, {pages}, {percent} and {text}"

	// readerPromptExample is the suggestion behind the form's button.
	// It is a starting point, not a default: an account that has never
	// pressed it has no prompt and therefore no button in the reader.
	readerPromptExample = "I am reading {title} by {author}, chapter " +
		"{chapter}, page {page} of {pages}, {percent}% in. I have " +
		"highlighted this passage:\n\n\"{text}\"\n\nI would like to ask a " +
		"few questions about it. Please do not spoil anything past " +
		"{percent}%."
)

// readerPromptMaxLength is the cap as the maxlength attribute wants it.
func readerPromptMaxLength() string { return strconv.Itoa(readerPromptMax) }

func settingsAdminFoldersOnboardingHref(prefix string) string {
	return settingsAdminHref(prefix, settingsAdminFolders) +
		"&" + folderOnboardingQuery + "=" + folderOnboardingValue
}

func folderOnboardingRequested(r *http.Request) bool {
	return r.URL.Query().Get(folderOnboardingQuery) == folderOnboardingValue
}

type settingsDevicesView struct {
	View     string
	Tokens   []store.Token
	Browsers []browserSession
	Kosync   []store.KosyncDevice
	Koplugin []store.KopluginDevice
	Base     string

	Assistants assistantsView
}

type settingsAdminView struct {
	Audiobookshelf audiobookshelf.Status
	View           string

	Counts store.AdminCounts
	Build  buildinfo.Info
	Config configFacts

	HasFolders     bool
	Folders        []adminFolderView
	FoldersNext    string
	Roots          []string
	OpenFolderForm bool

	Users     []store.User
	UsersNext string
	Invites   []store.Invite

	User    adminUserView
	HasUser bool

	Create adminCreateView

	Kinds  []countRow
	Books  []countRow
	Mirror mirrorView

	AudiobookshelfPanel audiobookshelfAdminView
	Narrate             narrateAdminView
	Spotify             spotifyAdminView
	OIDC                oidcAdminView
	Assistants          adminAssistantsView
}

type mirrorView struct {
	Entries []mirrorEntryView
	Users   []store.User
	// Edit is the entry the form is open for, or nil when the page is
	// only the list and the offer to add one.
	Edit *mirrorEditView
	// CanAdd is false when the page cannot offer a new entry at all:
	// the mirrors list cannot be written to a file that does not parse.
	CanAdd  bool
	AddHref string
	// FileError is why the config file could not be read, which leaves
	// the page showing what the running process started with and the
	// single entry repairable by saving it again.
	FileError string
}

// mirrorEntryView is one row: what the page can say about an entry
// without ever rendering its credential.
type mirrorEntryView struct {
	Name          string
	ProtocolLabel string
	URL           string
	Account       string
	// Credential says where the secret comes from — the file, a named
	// environment variable, or nowhere yet — because who owns it is the
	// one thing an editor must not get wrong.
	Credential string
	Enabled    bool
	Legacy     bool
	// ReadOnly is set when the environment owns the entry's non-secret
	// settings: the form would save values the next start overrides.
	ReadOnly bool
	EditHref string
}

// mirrorEditView is the add/edit form. The credential fields of Config
// are cleared before it is built: a page must never carry a secret, and
// the form has no field that could show one back.
type mirrorEditView struct {
	Config    config.MirrorConfig
	Original  string
	Legacy    bool
	BookOrbit bool
	HasKey    bool
	// CredentialFromEnv names the environment variable the credential
	// comes from, empty when it comes from the file.
	CredentialFromEnv string
	Remove            bool
}

// BookOrbit reports whether the peer is spoken to over its own API
// rather than over KOReader sync. The two need different credentials
// and carry different fidelity, so the form says different things.
func (v mirrorEditView) BookOrbitProtocol() bool {
	return v.Config.Protocol == config.ProtocolBookOrbit
}

type settingsView struct {
	Section string
	Saved   bool
	Zones   []string

	PasswordMessage string
	PasswordError   bool

	SpotifyLastSync  string
	SpotifyCallback  string
	SpotifyEnabled   bool
	SpotifyConnected bool

	Devices settingsDevicesView
	Admin   settingsAdminView
	Flash   Flash
}

func settingsHref(prefix, section string) string {
	if section == "" || section == settingsProfile {
		return prefix + "settings"
	}
	return prefix + "settings?section=" + url.QueryEscape(section)
}

// settingsDevicesHref is a page of the Devices section. The default
// view has no query of its own, which keeps the old address working.
func settingsDevicesHref(prefix, view string) string {
	href := settingsHref(prefix, settingsDevices)
	if view = devicesView(view); view != settingsDevicesEReaders {
		href += "&view=" + url.QueryEscape(view)
	}
	return href
}

// devicesView turns whatever the query held into a view that exists.
func devicesView(view string) string {
	switch view {
	case settingsDevicesApps, settingsDevicesOPDS, settingsDevicesAssistants:
		return view
	}
	return settingsDevicesEReaders
}

func settingsAdminHref(prefix, view string) string {
	href := prefix + "settings?section=" + settingsAdmin
	if view != "" && view != settingsAdminOverview {
		href += "&view=" + url.QueryEscape(view)
	}
	return href
}

func settingsAdminUserHref(prefix, userID string) string {
	return settingsAdminHref(prefix, settingsAdminUser) +
		"&user=" + url.QueryEscape(userID)
}

func settingsOIDCReauthHref(prefix string, a settingsAdminView) string {
	href := prefix + "oidc/login?reauth=1&view=" + url.QueryEscape(a.View)
	if a.View == settingsAdminUser && a.HasUser && a.User.User.ID != "" {
		href += "&user=" + url.QueryEscape(a.User.User.ID)
	}
	return href
}

func settingsBack(section, view, userID string) string {
	if section == settingsDevices {
		return settingsDevicesHref("", view)
	}
	if section != settingsAdmin {
		return settingsHref("", section)
	}
	if view == settingsAdminUser && userID != "" {
		return settingsAdminUserHref("", userID)
	}
	return settingsAdminHref("", view)
}

// settingsTarget is the settings page a mutation belongs to, relative to
// the URL the browser posted to.
func settingsTarget(r *http.Request, section, view, userID string) string {
	prefix := relPrefix(r.URL.Path)
	if section == settingsDevices {
		return settingsDevicesHref(prefix, view)
	}
	if section != settingsAdmin {
		return settingsHref(prefix, section)
	}
	if view == settingsAdminUser && userID != "" {
		return settingsAdminUserHref(prefix, userID)
	}
	return settingsAdminHref(prefix, view)
}

// settingsRedirect finishes a settings mutation with Post/Redirect/Get,
// and says whether it did.
//
// Rendering the page under the URL a form posted to leaves the browser
// somewhere the page was never meant to live: /ui/admin/folders/{id}/uploads
// is three segments deeper than /ui/settings, so every relative link on
// it — the stylesheet first of all — resolves against the wrong
// directory, and a refresh is a GET that route does not answer. The
// notice travels in the query string instead, which is also what makes
// the reload harmless.
//
// A flash carrying a one-time secret is the exception: a token or a
// pairing code goes in a page, never in a URL that lands in history, a
// proxy log and the next request's Referer. Those render in place.
func settingsRedirect(
	w http.ResponseWriter, r *http.Request,
	section, view, userID string, flash Flash,
) bool {
	if r.Method != http.MethodPost || flash.Secret != "" {
		return false
	}
	target := settingsTarget(r, section, view, userID)
	if q := flashQuery(flash); q != "" {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + q
	}
	redirectRel(w, target, http.StatusSeeOther)
	return true
}

// flashQuery encodes what a redirect has to carry across. It uses the
// same notice/problem pair the library and reader pages already use,
// plus the folder dialog marker when a folder form needs reopening.
func flashQuery(flash Flash) string {
	var query []string
	switch {
	case flash.Error != "":
		query = append(query, "problem="+url.QueryEscape(flash.Error))
	case flash.Notice != "":
		query = append(query, "notice="+url.QueryEscape(flash.Notice))
	}
	if flash.OpenFolderForm {
		query = append(query, folderOnboardingQuery+"="+folderOnboardingValue)
	}
	if flash.CreateName != "" {
		query = append(query, createUserNameQuery+"="+url.QueryEscape(flash.CreateName))
	}
	if sel := flash.CreateSelection; sel != nil {
		query = append(query,
			createTicksQuery+"="+url.QueryEscape(sel.Ticked),
			createShelvesQuery+"="+url.QueryEscape(sel.Folders))
	}
	if flash.FolderUploads != nil {
		value := "0"
		if *flash.FolderUploads {
			value = "1"
		}
		query = append(query, folderUploadsQuery+"="+value)
	}
	return strings.Join(query, "&")
}

// flashFromQuery reads back what settingsRedirect sent.
func flashFromQuery(r *http.Request) Flash {
	flash := Flash{
		Notice:         r.URL.Query().Get("notice"),
		Error:          r.URL.Query().Get("problem"),
		OpenFolderForm: folderOnboardingRequested(r),
	}
	// The name travels on its own, because an instance past the folder
	// cap sends no selection with it.
	if name := r.URL.Query().Get(createUserNameQuery); name != "" {
		flash.CreateName = name
	}
	// The fingerprint is what says a create-form selection came back: it
	// is always written with the ticks, and an empty bitmap over an empty
	// folder table looks exactly like no bitmap at all.
	if shelves, ok := r.URL.Query()[createShelvesQuery]; ok && len(shelves) == 1 {
		flash.CreateSelection = &createSelection{
			Ticked:  r.URL.Query().Get(createTicksQuery),
			Folders: shelves[0],
		}
	}
	if values, ok := r.URL.Query()[folderUploadsQuery]; ok && len(values) == 1 {
		switch values[0] {
		case "0":
			uploads := false
			flash.FolderUploads = &uploads
		case "1":
			uploads := true
			flash.FolderUploads = &uploads
		}
	}
	return flash
}

func (f Flash) folderUploadsOr(defaultValue bool) bool {
	if f.FolderUploads != nil {
		return *f.FolderUploads
	}
	return defaultValue
}

func settingsSelection(r *http.Request) (section, view, userID string) {
	section = r.URL.Query().Get("section")
	switch section {
	case settingsDevices:
		view = devicesView(r.URL.Query().Get("view"))
	case settingsAdmin:
		view = r.URL.Query().Get("view")
		switch view {
		case settingsAdminUsers, settingsAdminFolders, settingsAdminMirror,
			settingsAdminAudiobookshelf, settingsAdminTranslation, settingsAdminAudiobooks,
			settingsAdminNarrate, settingsAdminSpotify, settingsAdminOIDC, settingsAdminAssistants:
		case settingsAdminUser:
			userID = r.URL.Query().Get("user")
			if userID == "" {
				view = settingsAdminUsers
			}
		default:
			view = settingsAdminOverview
		}
	default:
		section = settingsProfile
	}
	return section, view, userID
}

func settingsContext(r *http.Request, u *store.User, section, view, userID string) userCtx {
	ctx := uiCtx(r, u)
	ctx.Section = settingsSection
	if section == settingsAdmin && view == settingsAdminFolders {
		ctx.Section = "folders"
	}
	ctx.Back = settingsBack(section, view, userID)
	return ctx
}

const settingsSection = "settings"

func (s *Server) renderSettings(
	w http.ResponseWriter,
	r *http.Request,
	a store.AuthSession,
	u *store.User,
	section string,
	adminView string,
	targetID string,
	flash Flash,
	saved bool,
	passwordMessage string,
	passwordError bool,
) {
	// A page that renders a once-shown secret must not be stored: it is a
	// working credential, and a back button or a cached copy would hand it
	// out a second time.
	if flash.Secret != "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	if section == "" {
		section = settingsProfile
	}
	if section == settingsAdmin && !isAdmin(r) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		forbiddenPage(relPrefix(r.URL.Path),
			settingsContext(r, u, section, adminView, targetID), csrfFor(a)).
			Render(r.Context(), w)
		return
	}

	view := settingsView{
		Section:         section,
		Saved:           saved,
		Zones:           commonZones,
		PasswordMessage: passwordMessage,
		PasswordError:   passwordError,
		Flash:           flash,
	}

	currentView := adminView
	switch section {
	case settingsDevices:
		currentView = devicesView(adminView)
		view.Devices = s.settingsDevices(r, u)
		view.Devices.View = currentView
		if currentView == settingsDevicesAssistants {
			view.Devices.Assistants = s.assistantsFor(r, u.ID)
		}
	case settingsAdmin:
		if adminView == "" {
			adminView = settingsAdminOverview
		}
		view.Admin.View = adminView
		currentView = adminView
		if err := s.settingsAdmin(r, u, &view.Admin, adminView, targetID, flash); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				http.Error(w, "no such user", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	default:
		view.Section = settingsProfile
		if sp := s.SpotifyService(); sp != nil {
			view.SpotifyEnabled = true
			view.SpotifyCallback = s.spotifyRedirectURI(r)
			if conn, err := sp.Connected(r.Context(), u.ID); err == nil {
				view.SpotifyConnected = conn
				if conn {
					view.SpotifyLastSync = sp.LastSync(r.Context(), u.ID)
				}
			}
		}
	}

	settingsPage(
		relPrefix(r.URL.Path),
		settingsContext(r, u, view.Section, currentView, targetID),
		csrfFor(a),
		view,
	).Render(r.Context(), w)
}

func (s *Server) settingsDevices(r *http.Request, u *store.User) settingsDevicesView {
	toks, _ := s.St.ListTokens(r.Context(), u.ID)
	kosyncDevs, _ := s.St.ListKosyncDevices(r.Context(), u.ID)
	kopluginDevs, _ := s.St.ListKopluginDevices(r.Context(), u.ID)
	toks, browsers := splitReaderTokens(toks)
	toks = activeTokens(toks)
	sortTokens(toks)
	kosyncDevs = activeKosyncDevices(kosyncDevs)
	sortKosyncDevices(kosyncDevs)
	kopluginDevs = activeKopluginDevices(kopluginDevs)
	sortKopluginDevices(kopluginDevs)
	return settingsDevicesView{
		Tokens: toks, Browsers: browsers,
		Kosync: kosyncDevs, Koplugin: kopluginDevs,
		Base: s.serverBaseURL(r),
	}
}

func (s *Server) settingsAdmin(
	r *http.Request,
	u *store.User,
	v *settingsAdminView,
	view string,
	targetID string,
	flash Flash,
) error {
	switch view {
	case settingsAdminFolders:
		after := r.URL.Query().Get("after")
		folders, err := s.St.ListFolders(r.Context(), "", after, adminFoldersPerPage+1)
		if err != nil {
			return err
		}
		v.HasFolders, err = s.St.HasAnyFolder(r.Context())
		if err != nil {
			return err
		}
		v.OpenFolderForm = folderOnboardingRequested(r)
		if len(folders) > adminFoldersPerPage {
			folders = folders[:adminFoldersPerPage]
			v.FoldersNext = settingsAdminHref(relPrefix("/ui/settings"), settingsAdminFolders) +
				"&after=" + url.QueryEscape(store.FolderCursor(folders[len(folders)-1]))
		}
		v.Folders = make([]adminFolderView, 0, len(folders))
		ids := make([]string, 0, len(folders))
		for _, folder := range folders {
			ids = append(ids, folder.ID)
		}
		granted, err := s.St.FoldersWithGrants(r.Context(), ids)
		if err != nil {
			return err
		}
		for _, folder := range folders {
			v.Folders = append(v.Folders, adminFolderView{
				Folder: folder, Granted: granted[folder.ID],
			})
		}
		v.Roots = s.Cfg.Content.FolderRoots
	case settingsAdminUsers:
		after := r.URL.Query().Get("after")
		users, err := s.St.ListUsersPage(r.Context(), after, adminUsersPerPage+1)
		if err != nil {
			return err
		}
		if len(users) > adminUsersPerPage {
			users = users[:adminUsersPerPage]
			v.UsersNext = settingsAdminHref(relPrefix("/ui/settings"), settingsAdminUsers) +
				"&after=" + url.QueryEscape(users[len(users)-1].Name)
		}
		v.Users = users
		v.Invites, _ = s.St.ListInvites(r.Context(), u.ID)
		create, err := s.adminCreateFolders(r, flash)
		if err != nil {
			return err
		}
		v.Create = create
	case settingsAdminUser:
		target, err := s.St.UserByID(r.Context(), targetID)
		if err != nil {
			return err
		}
		view := adminUserView{
			User: target, Self: target.ID == u.ID,
			Subject:      s.oidcConfig().Subjects[target.ID],
			NoConfigPath: s.ConfigPath == "",
			Base:         s.serverBaseURL(r),
		}
		ownTokens, browsers := splitReaderTokens(
			listOrNil(s.St.ListTokens(r.Context(), target.ID)),
		)
		view.Tokens, view.MoreTokens = capSlice(activeTokens(ownTokens))
		view.Browsers = len(browsers)
		view.Kosync, view.MoreKosync = capSlice(activeKosyncDevices(
			listOrNil(s.St.ListKosyncDevices(r.Context(), target.ID)),
		))
		view.Koplugin, view.MoreKoplugin = capSlice(activeKopluginDevices(
			listOrNil(s.St.ListKopluginDevices(r.Context(), target.ID)),
		))
		all, tooMany, err := allFolders(r.Context(), s.St, "", adminUserFoldersMax)
		if err != nil {
			return err
		}
		if tooMany {
			view.FoldersUnmanageable = true
		} else {
			granted, _, err := allFolders(r.Context(), s.St, target.ID, adminUserFoldersMax)
			if err != nil {
				return err
			}
			grantSet := make(map[string]bool, len(granted))
			for _, folder := range granted {
				grantSet[folder.ID] = true
			}
			view.Folders = make([]adminUserFolderView, 0, len(all))
			for _, folder := range all {
				view.Folders = append(view.Folders, adminUserFolderView{
					Folder: folder, Granted: grantSet[folder.ID],
				})
			}
		}
		v.User = view
		v.HasUser = true
	case settingsAdminMirror:
		users, err := s.St.ListUsersPage(r.Context(), "", 1000)
		if err != nil {
			return err
		}
		view, err := s.mirrorView(r, users)
		if err != nil {
			return err
		}
		v.Mirror = view
	case settingsAdminAudiobookshelf:
		users, err := s.St.ListUsersPage(r.Context(), "", 1000)
		if err != nil {
			return err
		}
		v.AudiobookshelfPanel = s.audiobookshelfView(users)
	case settingsAdminTranslation, settingsAdminAudiobooks, settingsAdminNarrate:
		v.Narrate = s.narrateView(view)
	case settingsAdminOIDC:
		v.OIDC = s.oidcAdminView(r)
	case settingsAdminSpotify:
		v.Spotify = s.spotifyAdminView(r)
	case settingsAdminAssistants:
		view, err := s.adminAssistants(r)
		if err != nil {
			return err
		}
		v.Assistants = view
	default:
		counts, err := s.St.AdminCounts(r.Context())
		if err != nil {
			return err
		}
		v.Counts = counts
		v.Kinds = countRows(counts.FoldersByKind, folderKindOrder)
		v.Books = countRows(counts.BooksByStatus, bookStatusOrder)
		if s.AudiobookRunner != nil {
			v.Audiobookshelf = s.AudiobookRunner.Status()
		}
		v.Audiobookshelf.Enabled = s.Cfg.Audiobookshelf.Enabled
		v.Build = buildinfo.Get()
		v.Config = describeConfig(s.Cfg)
		v.View = settingsAdminOverview
	}
	return nil
}

// allFolders walks the whole folder list a page at a time, up to max
// folders. It stops and reports the overflow rather than returning a
// prefix: every caller needs the complete set, and a silent prefix here
// would become a silent revocation on the grant form.
func allFolders(
	ctx context.Context, st store.Store, viewerID string, limit int,
) (folders []store.Folder, tooMany bool, err error) {
	var after string
	for {
		page, err := st.ListFolders(ctx, viewerID, after, adminFoldersPerPage)
		if err != nil {
			return nil, false, err
		}
		folders = append(folders, page...)
		if len(folders) > limit {
			return nil, true, nil
		}
		if len(page) < adminFoldersPerPage {
			return folders, false, nil
		}
		after = store.FolderCursor(page[len(page)-1])
	}
}
