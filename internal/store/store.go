// Package store defines the storage interface for liseur-sync, with
// SQLite and PostgreSQL backends.
//
// Per-user reading state — ops, sessions, works, editions, aliases and
// the user_book_works bridge — is scoped by user_id in every query, and
// no caller constructs a cross-user one. Catalog rows are shared, but
// catalog visibility is filtered through explicit per-user folder
// grants. An empty viewer id is reserved for trusted internal and
// administrative work.
package store

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/reading"
)

// Common sentinel errors.
var (
	ErrNotFound            = errors.New("store: not found")
	ErrEditionNotFound     = errors.New("store: edition not found")
	ErrInvalidInput        = errors.New("store: invalid input")
	ErrConflict            = errors.New("store: conflict") // uniqueness or state conflict
	ErrIDMismatch          = errors.New("store: idempotent id reused with different payload")
	ErrIdempotencyConflict = errors.New("store: idempotency key reused with different request")
	ErrInvalidTransition   = errors.New("store: invalid state transition")
	ErrStaleRevision       = errors.New("store: stale revision")
	ErrQuotaExceeded       = errors.New("store: quota exceeded")
	ErrContentMismatch     = errors.New("store: content mismatch")
	ErrPromotionConflict   = errors.New("store: promotion conflict")
	ErrInvariantViolation  = errors.New("store: invariant violation")
	// ErrLastAdmin refuses the demotion or disabling that would leave
	// the instance with no enabled administrator. The CLI is the
	// recovery path, so the panel must never be able to close it.
	ErrLastAdmin = errors.New("store: last enabled admin")
	// ErrAdminGrantRequiresAdmin refuses an admin-scoped token to an
	// account that is not an enabled admin. It is enforced inside the
	// transaction that writes the token, so it cannot race a demotion.
	ErrAdminGrantRequiresAdmin = errors.New("store: admin scope requires an admin account")
	// ErrRefreshLeaseLost refuses a write from a worker that no longer
	// holds the library it is refreshing: the lease expired and somebody
	// else took it, or a second worker was already there. The refresh is
	// convergent, so the answer is to stop, not to retry — the holder
	// finishes what this worker started.
	ErrRefreshLeaseLost = errors.New("store: refresh lease lost")

	// ErrSlotTaken is PairKosyncDevice refusing a device slot the
	// code's account already has paired. The code is left unspent.
	ErrSlotTaken = errors.New("store: kosync device slot already paired")
)

// ItemError names which item of a batch a refusal is about. Batches are
// appended atomically, so a client that is told "no" needs to know which
// record to fix or set aside before sending the rest again; a bare
// sentinel cannot tell it, and searching the batch for the id would pick
// the wrong occurrence when the same id appears twice.
type ItemError struct {
	// Kind is "op" or "session".
	Kind string
	// ID is the item's op_id or session_id; empty if the item had none.
	ID string
	// Index is the item's zero-based position in the batch.
	Index int
	// WorkID is set when the refusal is about the work the item names.
	WorkID string
	// Err is the sentinel this wraps: ErrIDMismatch or ErrNotFound.
	Err error
}

func (e *ItemError) Error() string {
	return fmt.Sprintf("%s %q (item %d): %v", e.Kind, e.ID, e.Index, e.Err)
}

// Unwrap keeps errors.Is(err, ErrIDMismatch) and errors.Is(err,
// ErrNotFound) true for callers that only care which rule was broken.
func (e *ItemError) Unwrap() error { return e.Err }

// IDMismatch is the item-level form of ErrIDMismatch.
func IDMismatch(kind, id string, index int) error {
	return &ItemError{Kind: kind, ID: id, Index: index, Err: ErrIDMismatch}
}

// UnknownWork is a new op or session naming a work this user does not
// have. Decided inside the append transaction, so a work deleted between
// a handler's check and the insert is still this and never a foreign-key
// failure. A replay of an already accepted item is judged before this,
// so a duplicate stays a duplicate even after its work is gone.
func UnknownWork(kind, id string, index int, workID string) error {
	return &ItemError{Kind: kind, ID: id, Index: index, WorkID: workID, Err: ErrNotFound}
}

// UnknownEdition is a new op or session naming an edition_sha that does
// not belong to the item's work for this user. Checked inside the append
// transaction so a stale client pairing (work_id, edition_sha) fails with
// a structured item refusal rather than a deferred FK error on commit.
func UnknownEdition(kind, id string, index int, workID string) error {
	return &ItemError{Kind: kind, ID: id, Index: index, WorkID: workID, Err: ErrEditionNotFound}
}

// TokenPurgeGrace is how long expired or revoked tokens remain listed
// (for the UI) before Housekeep deletes them.
const TokenPurgeGrace = 30 * 24 * time.Hour

// OAuth client kinds (ADR-0069). A metadata client is identified by
// the HTTPS URL of its Client ID Metadata Document, which the admin
// allowlisted; a registered client was created by an admin with fixed
// redirect URIs and, if confidential, a hashed secret.
const (
	OAuthClientMetadata   = "metadata"
	OAuthClientRegistered = "registered"
)

// OAuth token kinds.
const (
	OAuthTokenAccess  = "access"
	OAuthTokenRefresh = "refresh"
)

// OAuthTouchInterval throttles last-used writes on an OAuth grant.
const OAuthTouchInterval = 5 * time.Minute

type OAuthClient struct {
	ID           string
	Generation   string
	Kind         string
	Name         string
	RedirectURIs []string
	// SecretSHA256 is set only for a confidential registered client.
	SecretSHA256 string
	CreatedAt    time.Time
}

type OAuthCode struct {
	SHA256           string
	UserID           string
	ClientID         string
	ClientGeneration string
	ClientName       string
	RedirectURI      string
	CodeChallenge    string
	Resource         string
	Scopes           []string
	CreatedAt        time.Time
	ExpiresAt        time.Time
}

// OAuthCodeRedemption is a token request against an authorization code.
// The code row is matched against these fields inside the transaction
// that spends it, so a request that does not match never consumes a
// code.
type OAuthCodeRedemption struct {
	SHA256   string
	ClientID string
	// RedirectURI is optional but must match when supplied. CodeChallenge
	// is the S256 digest of the verifier, so the store never sees it.
	RedirectURI   string
	CodeChallenge string
	// Resource is the expected audience, including when omitted by the client.
	Resource string
	// GrantID and Tokens describe what the redemption should leave
	// behind; the grant's user, client, scopes and resource come from
	// the code, and its CreatedAt is the exchange time.
	GrantID string
	Tokens  []OAuthToken
}

type OAuthGrant struct {
	ID         string
	UserID     string
	UserName   string
	ClientID   string
	ClientName string
	Scopes     []string
	Resource   string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

type OAuthToken struct {
	SHA256    string
	Kind      string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// OAuthAccess is what a live access token proves.
type OAuthAccess struct {
	GrantID   string
	UserID    string
	ClientID  string
	Scopes    []string
	Resource  string
	ExpiresAt time.Time
}

// Scope is a token scope.
type Scope string

const (
	ScopeSync         Scope = "sync"
	ScopeReadInsights Scope = "read-insights"
	ScopeLibraryRead  Scope = "library-read"
	// ScopeLibraryManage permits stating series claims (ADR-0018). It
	// shapes how the catalog reads; it never writes to a watched folder.
	ScopeLibraryManage Scope = "library-manage"
	// ScopeLibraryUpload permits putting a book into a folder that
	// accepts uploads (ADR-0023). It is separate from library-manage
	// because tidying your own shelves and writing to the server's disk
	// are different questions, and one token should not answer both.
	ScopeLibraryUpload Scope = "library-upload"
	// ScopeLibraryDelete permits deleting a book out of a folder that
	// accepts uploads (ADR-0025). Separate from library-upload for the
	// reason that one is separate from library-manage: adding your own
	// book and removing one every account can see are different
	// questions. It bounds a token rather than dividing users — any
	// account may mint it — so its job is to stop a sync token from
	// deleting a library by accident or by compromise.
	ScopeLibraryDelete   Scope = "library-delete"
	ScopeAdmin           Scope = "admin"
	ScopeNarrate         Scope = "narrate"
	ScopeNarrateGenerate Scope = "narrate-generate"
)

var scopeOrder = map[Scope]int{
	ScopeSync:          0,
	ScopeReadInsights:  1,
	ScopeLibraryRead:   2,
	ScopeLibraryManage: 3,
	ScopeLibraryUpload: 4,
	ScopeLibraryDelete: 5,
	ScopeAdmin:         6,
	ScopeNarrate:       7, ScopeNarrateGenerate: 8,
}

// ScopeSet is the canonical, duplicate-free set of capabilities on a token.
type ScopeSet []Scope

// NormalizeScopes validates, deduplicates, and orders a scope set.
func NormalizeScopes(scopes []Scope) (ScopeSet, error) {
	if len(scopes) == 0 {
		return nil, errors.New("at least one scope is required")
	}
	seen := make(map[Scope]bool, len(scopes))
	out := make(ScopeSet, 0, len(scopes))
	for _, scope := range scopes {
		if _, ok := scopeOrder[scope]; !ok {
			return nil, fmt.Errorf("invalid scope %q", scope)
		}
		if !seen[scope] {
			seen[scope] = true
			out = append(out, scope)
		}
	}
	if len(out) > 1 && out.IsNarration() {
		return nil, errors.New("a narration token must have one scope only")
	}
	sort.Slice(out, func(i, j int) bool {
		return scopeOrder[out[i]] < scopeOrder[out[j]]
	})
	return out, nil
}

// Contains reports whether a scope is explicitly present.
func (s ScopeSet) Contains(scope Scope) bool {
	for _, candidate := range s {
		if candidate == scope {
			return true
		}
	}
	return false
}

func (s ScopeSet) IsNarration() bool {
	return s.Contains(ScopeNarrate) || s.Contains(ScopeNarrateGenerate)
}

func (s ScopeSet) RequiresAdmin() bool {
	return s.Contains(ScopeAdmin) || s.IsNarration()
}

// Narration jobs require a dedicated credential even for administrators.
func (s ScopeSet) Allows(scope Scope) bool {
	return s.Contains(scope) || (s.Contains(ScopeAdmin) && !(ScopeSet{scope}).IsNarration())
}

// Legacy returns the deprecated scalar representation for singleton sets.
func (s ScopeSet) Legacy() (Scope, bool) {
	if len(s) != 1 {
		return "", false
	}
	return s[0], true
}

func (s ScopeSet) String() string {
	values := make([]string, len(s))
	for i, scope := range s {
		values[i] = string(scope)
	}
	return strings.Join(values, ",")
}

// Origin of a record: which protocol it arrived on.
type Origin string

const (
	OriginNative   Origin = "native"
	OriginKosync   Origin = "kosync"
	OriginKoplugin Origin = "koplugin"
	OriginInferred Origin = "inferred"
	// OriginAudiobookshelf is listening imported from an Audiobookshelf
	// server (ADR-0055): positions mapped onto the ebook through chapter
	// anchors, and listening sessions.
	OriginAudiobookshelf Origin = "audiobookshelf"
	// OriginAudiobook is listening in the integrated audiobook player
	// (ADR-0057): positions and sessions recorded against a watched-folder
	// .m4b aligned with a catalog book.
	OriginAudiobook Origin = "audiobook"
)

// MeasuresReadingPace reports whether a session of this origin is
// evidence of how fast the reader reads. Inferred sessions are guessed
// from position gaps, and listening runs at whatever speed the player
// was set to, so both count toward time and progress but never toward
// measured pace. Every place that splits measured from total asks this.
func MeasuresReadingPace(o Origin) bool {
	return o != OriginInferred && o != OriginAudiobookshelf && o != OriginAudiobook
}

// User is an account.
type User struct {
	ID              string
	Name            string
	Argon2Hash      string
	Timezone        string // IANA
	KosyncEnabled   bool
	KopluginEnabled bool
	// IsAdmin is the single definition of an administrator (ADR-0013).
	// It is a property of the account, not of a credential: a token
	// carries capabilities, the account carries the role.
	IsAdmin bool
	// DisabledAt stops every credential the account holds. Nil is an
	// active account.
	DisabledAt *time.Time
	CreatedAt  time.Time
	// ReaderPromptTemplate is the prompt the browser reader copies for
	// a highlighted passage, with {placeholders} the reader fills in.
	// The server stores it and never interprets it. Empty — which is
	// what every account starts with — means the reader offers nothing,
	// so the feature is off until somebody writes one. Only
	// UpdateUserSettings writes it; creating an account never does.
	ReaderPromptTemplate string
}

// Enabled reports whether the account may authenticate at all.
func (u User) Enabled() bool { return u.DisabledAt == nil }

// UserSettings is everything the account's own settings form writes. It
// is a struct rather than a parameter list because two strings and two
// bools in a row is a call somebody eventually gets the wrong way
// round.
type UserSettings struct {
	Timezone             string // IANA; empty becomes UTC
	KosyncEnabled        bool
	KopluginEnabled      bool
	ReaderPromptTemplate string
}

// DeviceSetting is one key/value pair a device keeps on the server. It
// belongs to the device that wrote it and is never shown to another one
// (ADR-0050). The server never interprets Value; both sides agree only
// on Key. UpdatedAt is supplied by the client so a retry that arrives
// late cannot undo a newer write from the same device — the API bounds
// how far into the future it may sit.
type DeviceSetting struct {
	Key       string
	Value     string
	UpdatedAt time.Time
}

// AdminCounts is the whole aggregate state the admin panel reports:
// integers and timestamps, no identifying strings (ADR-0013). It is one
// round trip because an overview that issues fifteen queries is an
// overview somebody eventually stops loading.
type AdminCounts struct {
	Users         int
	AdminUsers    int
	DisabledUsers int

	// Folders and FoldersByKind describe what the server is reflecting.
	// There is nothing to report about *how* books got there, because
	// there is no longer a pipeline they came through.
	Folders       int
	FoldersByKind map[string]int

	// BooksByStatus is keyed by the two values books.status allows:
	// active and missing. A run of missing books is the one catalog
	// number worth an administrator's attention, because it usually
	// means a disk is not where it was.
	BooksByStatus map[string]int
}

// Token is a per-device API token. Hash is SHA-256 of the secret.
type Token struct {
	ID        string
	UserID    string
	DeviceID  string
	Name      string
	Scopes    ScopeSet
	SHA256    string
	CreatedAt time.Time
	ExpiresAt *time.Time
	LastUsed  *time.Time
	RevokedAt *time.Time
}

// ---------------------------------------------------------------------
// The catalog
// ---------------------------------------------------------------------

// FolderKind decides how a folder's books are discovered and where their
// metadata comes from.
//
// The two kinds are not two configurations of one scanner; they key
// books differently, and that difference is load-bearing (ADR-0017). A
// plain folder is a tree of files and a book is identified by where it
// sits. A Calibre folder is a database that happens to have files next
// to it, and a book is identified by its Calibre id — because Calibre
// rewrites a book's directory name whenever its title or author changes,
// and a server that keyed on the path would read every such edit as one
// book vanishing and another appearing, losing the reading position each
// time.
type FolderKind string

const (
	// FolderPlain is a directory tree that is walked for EPUBs.
	FolderPlain FolderKind = "plain"
	// FolderCalibre is a directory with a metadata.db at its root, read
	// as the curator's own catalog.
	FolderCalibre FolderKind = "calibre"
)

func (k FolderKind) Valid() bool {
	return k == FolderPlain || k == FolderCalibre
}

// Folder is a directory this server reflects.
//
// It has no owner or quota principal. Readers see it through explicit
// folder grants; only an administrator sees RootPath, which is a
// filesystem oracle and not a reader's business. Nothing beneath
// RootPath is written unless AcceptsUploads says somebody asked for it.
type Folder struct {
	ID       string
	Name     string
	RootPath string
	Kind     FolderKind
	// AcceptsUploads is the one place the server is allowed to write
	// under a folder root (ADR-0023, ADR-0025). It is false unless an
	// administrator set it, and it is the amendment to ADR-0017's rule
	// 3: writes happen only where somebody asked for them — creating a
	// file that was not there, or deleting one this server could have
	// created. Never modifying or renaming one.
	AcceptsUploads bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// DeleteBookOptions tunes deleting a catalog book (ADR-0025).
type DeleteBookOptions struct {
	// ForgetReadingFor is the reader whose work goes with the book, or
	// empty to leave every reader's reading behind. It is only ever one
	// reader — the one who asked — because a work is per-user and the
	// caller has no standing to forget anybody else's (ADR-0024).
	ForgetReadingFor string
}

// DeleteBookResult reports what happened to the caller's reading, which
// they cannot infer from success alone.
type DeleteBookResult struct {
	// ReadingForgotten is true when the caller's work went with the
	// book.
	ReadingForgotten bool
	// ReadingKept is true when forgetting was asked for and declined
	// because another catalog book still maps that work — a second copy
	// of the same book, which the reading now belongs to. Not a failure:
	// the reader asked to forget a book they still have.
	ReadingKept bool
}

// FolderCursor is the opaque pagination cursor of the folder list,
// ordered by name then id. The id comes first because it cannot contain
// a space and a folder name can contain anything, so cutting at the
// first space is unambiguous.
func FolderCursor(f Folder) string { return f.ID + " " + f.Name }

// SplitFolderCursor undoes FolderCursor. An unparseable cursor reads as
// "start from the beginning": it can only come from a URL somebody
// edited, and a first page is a better answer than a 400.
func SplitFolderCursor(c string) (name, id string) {
	id, name, _ = strings.Cut(c, " ")
	return name, id
}

// BookStatus is the catalog lifecycle state, and it has exactly two
// values. A book is either something a scan can see or something it
// could not find. There is no trash, because the server does not own
// the file and deleting one is not its business; there is no review
// queue, because nothing here asks a person a question.
type BookStatus string

const (
	BookActive  BookStatus = "active"
	BookMissing BookStatus = "missing"
)

func (s BookStatus) Valid() bool {
	return s == BookActive || s == BookMissing
}

// CatalogBook is one publication in one folder: one row, one file.
//
// The metadata carries no per-field source and no lock. Both existed to
// rank competing claims — a filename guess against an EPUB against a
// network lookup against a human edit — and with editing and external
// providers gone there is one source per folder kind and nothing to
// rank. A pass states what the folder says.
type CatalogBook struct {
	ID       string
	FolderID string
	Status   BookStatus

	// RelativePath is slash-separated and relative to the folder root,
	// so it is the same string on every platform and is what an open is
	// rooted at. It never escapes to a non-admin caller: joined to the
	// root it would name a path on the server's disk.
	RelativePath string
	SizeBytes    int64
	// MTime is the modification time the last scan saw. With SizeBytes
	// it is the change gate of a plain folder.
	MTime time.Time
	// ContentSHA256 is the publication's digest: what a client matches
	// its own copy against, and what the cover cache is keyed by.
	ContentSHA256 string
	// PartialMD5 is KOReader's fingerprint of the same bytes: the name
	// every KOReader-speaking client and peer server calls this
	// document by. It is empty for a book catalogued before the pass
	// computed it and for one whose file the last pass could not read.
	PartialMD5       string
	OriginalFilename string
	MediaType        string
	// CalibreID identifies this book in its folder's metadata.db, and is
	// nil in a plain folder.
	CalibreID *int64
	// CoverRelativePath is a cover the curator chose, sitting beside the
	// publication rather than inside it — Calibre's cover.jpg.
	// CoverSHA256 proves it has not been replaced under a cache key that
	// names the old image.
	CoverRelativePath *string
	CoverSHA256       string

	Title         string
	Subtitle      string
	Description   string
	Publisher     string
	PublishedDate string

	CreatedAt time.Time
	UpdatedAt time.Time
	// SeenAt is when a scan last found this file, and AbsentAt when one
	// last proved it gone. Only a completed scan may set AbsentAt.
	SeenAt   *time.Time
	AbsentAt *time.Time
}

// SmartShelf is an account-owned saved filter. Deleted rows are retained as
// tombstones so a delayed offline write cannot recreate the same shelf ID.
type SmartShelf struct {
	ID           string
	Name         string
	Icon         string
	Definition   string
	DisplayOrder int
	Revision     int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

// SameContent reports whether an idempotent retry carries the same saved
// shelf payload, ignoring server timestamps and revision.
func (s SmartShelf) SameContent(other SmartShelf) bool {
	return s.ID == other.ID && s.Name == other.Name && s.Icon == other.Icon &&
		canonicalShelfDefinition(s.Definition) == canonicalShelfDefinition(other.Definition) &&
		s.DisplayOrder == other.DisplayOrder
}

func canonicalShelfDefinition(definition string) string {
	decoder := json.NewDecoder(bytes.NewReader([]byte(definition)))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return definition
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return definition
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return definition
	}
	return string(canonical)
}

// BookIdentifier is one publication identifier. Values are compared
// verbatim; only the scheme is folded, because identifier values are
// case-sensitive in general.
type BookIdentifier struct {
	Scheme string
	Value  string
}

// BookTaxon is one tag membership. ID and NormalizedName identify the
// shared library-wide entity; Name is its display spelling.
type BookTaxon struct {
	ID             string
	Name           string
	NormalizedName string
}

// SeriesSource says which layer a membership came from (ADR-0018). A
// client shows it so a reader can tell what the folder said from what
// somebody claimed, and knows whether a reset is on offer.
type SeriesSource string

const (
	// SeriesSourceFolder is what the last reconcile pass observed.
	SeriesSourceFolder SeriesSource = "folder"
	// SeriesSourceShared is an administrator's claim, seen by everyone
	// who has not made a personal one.
	SeriesSourceShared SeriesSource = "shared"
	// SeriesSourcePersonal is one reader's own claim, seen by nobody
	// else.
	SeriesSourcePersonal SeriesSource = "personal"
)

// SharedSeriesScope is the scope_user value of the shared override
// layer. It is the empty string because no user id is empty, so the
// shared claim and a personal one can share a primary key without a
// nullable column, and the empty string sorts below every real id.
const SharedSeriesScope = ""

// NoReaderScope stands in for a caller with no user id when resolving
// series layers. It cannot be the empty string, which is the shared
// layer's own sentinel — using it would make every shared claim look
// personal — and it must match no account, so it is a value NewID
// cannot produce: ids are hex, and this is not.
//
// It is not a NUL byte, though that would also be unmintable: PostgreSQL
// text rejects NUL outright, and SQLite's tolerance of it made the
// difference invisible until the suite ran against both.
const NoReaderScope = "-"

// Writable reports whether a source names a layer somebody can claim.
// The folder layer is not one: it is what the disk said, and the only
// way to change it is to change the disk.
func (s SeriesSource) Writable() bool {
	return s == SeriesSourceShared || s == SeriesSourcePersonal
}

// ScopeUser maps a writable layer to the scope_user value that stores
// it. It refuses the folder layer rather than defaulting, because
// silently writing a claim to the wrong layer is the one mistake this
// type exists to prevent.
func (s SeriesSource) ScopeUser(userID string) (string, error) {
	switch s {
	case SeriesSourceShared:
		return SharedSeriesScope, nil
	case SeriesSourcePersonal:
		if userID == "" {
			return "", fmt.Errorf("%w: a personal series claim needs a user",
				ErrInvalidInput)
		}
		return userID, nil
	default:
		return "", fmt.Errorf("%w: series claim scope %q", ErrInvalidInput, s)
	}
}

// BookSeries is one series membership. Position is absent when the
// source named a series without a place in it; a missing position is
// never invented.
type BookSeries struct {
	SeriesID       string
	Name           string
	NormalizedName string
	Position       *float64
	// Source is the layer this membership was resolved from.
	Source SeriesSource
}

// ContributorRoleAuthor is the role a person holds when they wrote the
// book. Roles are normalized on the way in (MARC's "aut" and the word
// "author" are the same role), so a reader of the catalog compares
// against this rather than against whatever the file said.
const ContributorRoleAuthor = "author"

// BookContributor is one contributor in one role. A person credited
// twice in different roles is two rows over one contributor entity.
type BookContributor struct {
	ContributorID  string
	Name           string
	NormalizedName string
	Role           string
	Position       int
}

// CatalogBookRelations holds the relationship rows a catalog payload is
// drawn from, for a whole page of books at once, keyed by book id. It
// answers "what does a shelf need to show these books".
type CatalogBookRelations struct {
	Contributors         map[string][]BookContributor
	Series               map[string][]BookSeries
	SeriesSource         map[string]SeriesSource
	SeriesClaimUpdatedAt map[string]*time.Time
	// Tags are the book's subjects, by display name.
	Tags               map[string][]string
	Identifiers        map[string][]BookIdentifier
	Languages          map[string][]string
	Libraries          map[string]string
	AudiobookAvailable map[string]bool
}

// CatalogSeriesVolume is one active book in the primary series the
// catalog presents for it. A book may claim several series, but Liseur's
// shelf files it under the first effective membership, ordered by the
// resolved normalized name and then id. The web shelf uses the same rule
// so the two clients never group one book differently.
type CatalogSeriesVolume struct {
	SeriesID   string
	SeriesName string
	BookID     string
	FolderID   string
	Title      string
	MediaType  string
	Position   *float64
	CreatedAt  time.Time
}

// SeriesClaimItem is one membership in a claim. Exactly one of SeriesID
// and Name identifies the series: an id points at one that exists, a
// name creates it if it does not. Position is absent when the claimant
// says a book belongs to a series without saying where in it.
type SeriesClaimItem struct {
	SeriesID string
	Name     string
	Position *float64
}

// SeriesPlacement is where one book sits in one series, for a bulk
// renumbering.
type SeriesPlacement struct {
	BookID   string
	Position *float64
}

// BookSeriesLayers is one book's series seen at every layer at once
// (ADR-0018). Folder is what the last pass observed. Shared and Personal
// are nil when that layer holds no claim, which is what distinguishes
// "nobody said" from the empty claim "in no series". Effective is the
// one in force, and is what every other read returns.
type BookSeriesLayers struct {
	Folder            []BookSeries
	Shared            []BookSeries
	Personal          []BookSeries
	Effective         []BookSeries
	SharedUpdatedAt   *time.Time
	PersonalUpdatedAt *time.Time
	// Source names the layer Effective came from.
	Source SeriesSource
}

// SeriesClaimOutcome says whether a timestamped claim mutation changed the
// current layer. A duplicate is the retry of an already deleted revision;
// a stale mutation does not supersede the current revision and changes
// nothing.
type SeriesClaimOutcome string

const (
	SeriesClaimApplied   SeriesClaimOutcome = "applied"
	SeriesClaimStale     SeriesClaimOutcome = "stale"
	SeriesClaimDuplicate SeriesClaimOutcome = "duplicate"
)

// SeriesClaimMutation is what a claim write carries besides the claim
// itself: when it happened, which revision the writer had seen, and the
// key that makes a retry recognisable as one.
//
// A struct rather than three trailing parameters, so that a caller with
// nothing to say about idempotency writes SeriesClaimMutation{At: now}
// and still gets told by the compiler when the contract changes.
type SeriesClaimMutation struct {
	// ClientTS is the writer's own name for this mutation. Replaying it
	// with the same claim is a duplicate, not a second write; reusing it
	// for a different claim is a conflict.
	ClientTS string
	// IfUpdatedAt is the revision the writer had seen. A mutation made
	// against an older revision than the one stored is stale and changes
	// nothing. Nil means the writer had seen no revision at all.
	IfUpdatedAt *time.Time
	// At is the server's clock reading for this write.
	At time.Time
}

// ClaimRevision rounds a revision to the precision the protocol
// promises. A revision is quoted back by a client as a precondition, and
// a client that keeps it as milliseconds since the epoch — which an
// Android reader storing it in a database column does — cannot quote a
// microsecond back. Left finer, every precondition would miss and every
// writer would be told it was stale forever.
func ClaimRevision(at time.Time) time.Time {
	return at.UTC().Truncate(time.Millisecond)
}

// SameClaimRevision says whether a quoted revision names the stored one.
// It compares at the protocol's precision rather than exactly, so a row
// written before revisions were rounded still answers to the
// millisecond a client can hold.
func SameClaimRevision(stored, quoted time.Time) bool {
	return ClaimRevision(stored).Equal(ClaimRevision(quoted))
}

// SeriesClaimRequestHash identifies the stable state stated by one
// idempotent claim request. A client_ts may only be reused for this same
// state; the server rejects a reuse that would mean something different.
func SeriesClaimRequestHash(deleted bool, items []SeriesClaimItem) string {
	if items == nil {
		items = []SeriesClaimItem{}
	}
	raw, _ := json.Marshal(struct {
		Deleted bool              `json:"deleted"`
		Items   []SeriesClaimItem `json:"items"`
	}{deleted, items})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// UserBookWork is the privacy boundary between a shared catalog book and
// a reader's own history. The catalog is deliberately shared; a reading
// position never is.
type UserBookWork struct {
	UserID    string
	FolderID  string
	BookID    string
	WorkID    string
	CreatedAt time.Time
}

// WorkBookLink describes the first active book a reader can open for a
// mapped work. The zero value means every copy is missing or hidden.
type WorkBookLink struct {
	OtherBookIDs []string // remaining active copies visible to this reader
	BookID       string
	Title        string
	MediaType    string
	CreatedAt    time.Time
}

// CatalogBookCursor is the exclusive cursor for catalog listings. It
// pairs the sort key with the id so that books created in the same
// instant still page deterministically.
type CatalogBookCursor struct {
	CreatedAt time.Time
	ID        string
	// SeriesPosition is the leading sort key for a series listing, whose
	// order is the series' own rather than the order books were
	// scanned. It is nil for every other listing, and for a book with no
	// place in the series — which sorts last, because an unplaced book
	// is an unanswered question rather than book zero.
	//
	// It is in the cursor because it is in the ORDER BY: one
	// reconciliation pass stamps a whole folder with the same
	// created_at, so a cursor that named only (created_at, id) would
	// filter on a key the rows are not ordered by and silently skip
	// volumes on the second page.
	SeriesPosition *float64
}

// EntityKind names one of the three library-wide metadata entity tables.
// It is a closed set because it selects a table: a caller cannot ask for
// a kind the schema does not have, and the store never interpolates a
// caller's string into SQL.
type EntityKind string

const (
	EntitySeries      EntityKind = "series"
	EntityContributor EntityKind = "contributor"
	EntityTag         EntityKind = "tag"
)

// Valid reports whether the kind names a table the store knows.
func (k EntityKind) Valid() bool {
	return k == EntitySeries || k == EntityContributor || k == EntityTag
}

// CatalogEntity is one library-wide series, contributor or tag, together
// with how many of the library's active books claim it.
//
// Name is what the asking reader sees. For a series that can be a
// rename (ADR-0020), in which case ScannedName still holds what the last
// pass observed and NameSource names the layer the display name came
// from — the two things a client needs to offer a revert. For every
// other kind the two names are equal and the source is the folder.
type CatalogEntity struct {
	ID             string
	Kind           EntityKind
	Name           string
	NormalizedName string
	ScannedName    string
	SharedRename   string // Shared override, when present, on a series detail read.
	NameSource     SeriesSource
	BookCount      int
	CreatedAt      time.Time
}

// MaxSeriesNameBytes bounds a series name, whether a pass observed it or
// a reader typed it: a renamed series and a scanned one are the same
// kind of thing.
const MaxSeriesNameBytes = 512

// SeriesBinding is one answer to "what does this observed name mean"
// (ADR-0021). A merge writes one with no folder, so the absorbed name
// resolves to the survivor everywhere; a folder-wise split writes one
// scoped to the folder whose books left.
//
// FolderID is empty when the binding applies everywhere. FolderName is
// filled in for display and is empty for a global binding; it is a
// folder's name, never its path, which never reaches a listing.
type SeriesBinding struct {
	ID             string
	FolderID       string
	FolderName     string
	Name           string
	NormalizedName string
	SeriesID       string
	CreatedAt      time.Time
	CreatedBy      string
}

// SeriesFolderCount is one folder's contribution to a shelf: the unit a
// folder-wise split moves.
type SeriesFolderCount struct {
	FolderID  string
	Name      string
	BookCount int
}

// MaxEntityListLimit bounds one entity listing. Entity lists are browsed
// by a person, and a folder with more distinct tags than this has a
// problem no page size can fix.
const MaxEntityListLimit = 500

// SearchQuery asks one folder for the books matching some words.
//
// It carries no reading-state filter, and that is a rule rather than an
// omission (ADR-0004): a catalog-only credential must not be able to
// observe reading state, and the surest way to keep that true is for the
// catalog's search to have no vocabulary for it.
type SearchQuery struct {
	FolderID string
	// UserID is the catalog viewer. Empty is reserved for trusted
	// internal work; a real user sees only explicitly granted folders.
	// Series filters and series facets resolve
	// through that reader's override layers (ADR-0018); the full-text
	// index is deliberately shared and keeps indexing what the folder
	// observed.
	UserID string
	// Personal matches this reader's title and author edits. Catalog-only
	// callers leave it off. Books and facet names still come from the catalog.
	Personal bool
	// Text is what the person typed. It is treated as words to match,
	// never as index syntax, so no character in it can change how the
	// query is read.
	Text string
	// Entities narrows to books claiming all of these, whatever their
	// kind. Facets are how a caller learns which ids are worth sending.
	Entities []string
	Limit    int
}

// MaxSearchLimit bounds one search. Search answers "where is that book",
// which is a question with a short answer; browsing a whole folder is
// what the paged listings are for.
const MaxSearchLimit = 100

// MaxSearchFacets bounds how many values of each kind a result
// describes. A facet list is a set of suggestions, and a suggestion
// nobody will read is only a bigger response.
const MaxSearchFacets = 20

// SearchResult is one folder's answer: the matching books, best first,
// and what those books have in common.
type SearchResult struct {
	Books  []CatalogBook
	Facets []SearchFacet
	// Truncated says the answer was cut at the limit, so a caller can
	// say "narrow this" rather than implying it found everything.
	Truncated bool
}

// SearchFacet is one entity the matching books share, with how many of
// them claim it. Counts are over the matched set rather than the folder,
// because a facet's job is to describe the answer.
type SearchFacet struct {
	Kind      EntityKind
	ID        string
	Name      string
	BookCount int
}

// ---------------------------------------------------------------------
// Reconciliation
// ---------------------------------------------------------------------

// ObservedBook is one publication a scan saw, described completely
// enough to write a catalog row from it. A pass builds these and hands
// the whole set to ReconcileFolder; there is no intermediate job, no
// staging state and nothing persisted between the two.
type ObservedBook struct {
	EmbeddedSeriesOnly bool // directory series were excluded on the last metadata read
	// RelativePath and CalibreID are the two identity keys. Exactly one
	// of them is used, decided by the folder's kind — path for a plain
	// folder, Calibre id for a Calibre one.
	RelativePath string
	CalibreID    *int64

	SizeBytes         int64
	MTime             time.Time
	ContentSHA256     string
	PartialMD5        string
	OriginalFilename  string
	MediaType         string
	CoverRelativePath *string
	CoverSHA256       string

	Title         string
	Subtitle      string
	Description   string
	Publisher     string
	PublishedDate string

	Identifiers  []BookIdentifier
	Languages    []string
	Tags         []string
	Series       []ObservedSeries
	Contributors []ObservedContributor

	// Replaces says the bytes at this identity changed, so the existing
	// row is not this book. Rule 4 of ADR-0017: content change is not
	// identity transfer. The old row is deleted — taking its
	// identifiers, its relations and its user_book_works mapping with it
	// — and a new one inserted, in the same transaction, so no two rows
	// ever claim the same path.
	//
	// It is never set for a Calibre folder: there the curator's database
	// is the identity, not the bytes, so a changed file is an update.
	Replaces bool

	// Unchanged says the pass recognised this file by its stat and did
	// not re-read it, so the metadata fields above are empty rather than
	// blank. The store refreshes only the stat and the status; it must
	// not overwrite a book's title with the nothing that is here.
	//
	// This is why an unchanged file still produces an observation: being
	// seen is what keeps a book out of the missing list, and a pass that
	// skipped its unchanged files entirely would mark the whole folder
	// gone on its second run.
	Unchanged bool

	// Unservable says the folder's own catalog still holds this book but
	// this server has no file it can serve for it — a Calibre book whose
	// only remaining format is one this server does not read.
	//
	// It exists to keep that case apart from deletion. A Calibre folder
	// purges what its metadata.db no longer lists (ADR-0022), and a book
	// converted to another format is still listed: it is marked missing,
	// its row and every reader's mapping to it are kept, and the file
	// coming back restores it. Only the identity key is read from such an
	// observation; the metadata fields are empty and nothing is written
	// from them.
	Unservable bool
}

// ObservedSeries is a series a scan attributed to a book, by display
// name. The store resolves it to a library-wide entity, so the same
// series observed in two folders is one row (ADR-0019).
type ObservedSeries struct {
	Name     string
	Position *float64
}

// ObservedContributor is a person a scan attributed to a book, by
// display name and normalized role.
type ObservedContributor struct {
	Name     string
	Role     string
	Position int
}

// ReconcileResult counts what one pass changed, for the log. It is not
// persisted: a pass holds no state, and running it twice is running it
// once.
type ReconcileResult struct {
	Added int
	// Updated counts books whose stored facts or relations materially
	// changed, not books a pass merely re-read. A Calibre pass re-reads
	// every row of metadata.db every time (ADR-0022), so counting
	// writes would report the whole library as updated twice an hour;
	// counting differences is what lets a pass over an untouched folder
	// say, honestly, that nothing happened.
	Updated  int
	Replaced int
	Missing  int
	Returned int
	// Purged counts books deleted because the folder's own catalog no
	// longer lists them (ADR-0022). It is only ever non-zero for a
	// Calibre folder: elsewhere absence is evidence about a disk, and a
	// book that vanished is marked missing and kept.
	Purged int
	// Rekeyed counts readers whose work graph followed a book whose bytes
	// changed. A Calibre metadata edit rewrites the publication, so the
	// digest a reader's device will report next is not the one their work
	// was resolved from; registering the new one keeps the position with
	// the book instead of minting a second work for it.
	Rekeyed int
}

// Changed reports whether the pass wrote anything, so a caller can log a
// no-op quietly.
func (r ReconcileResult) Changed() bool {
	return r.Added+r.Updated+r.Replaced+r.Missing+
		r.Returned+r.Purged+r.Rekeyed > 0
}

// BookFacts is the material state of one catalog row: the columns a
// pass writes that are about the book rather than about the pass
// (seen_at, updated_at and status are about the pass). A backend
// compares them with an observation to tell a write that changed the
// book from one that merely refreshed it, which is the difference
// ReconcileResult.Updated reports.
type BookFacts struct {
	RelativePath      string
	SizeBytes         int64
	MTime             time.Time
	ContentSHA256     string
	OriginalFilename  string
	MediaType         string
	CoverRelativePath string // empty when the row has none
	CoverSHA256       string
	Title             string
	Subtitle          string
	Description       string
	Publisher         string
	PublishedDate     string
}

// DiffersFrom reports whether writing this observation would change the
// row's material columns. MTime is compared at microsecond precision,
// the finest both backends round-trip.
func (f BookFacts) DiffersFrom(obs ObservedBook) bool {
	cover := ""
	if obs.CoverRelativePath != nil {
		cover = *obs.CoverRelativePath
	}
	mediaType := obs.MediaType
	if mediaType == "" {
		mediaType = "application/epub+zip"
	}
	sameMTime := f.MTime.UTC().Truncate(time.Microsecond).
		Equal(obs.MTime.UTC().Truncate(time.Microsecond))
	return f.RelativePath != obs.RelativePath ||
		f.SizeBytes != obs.SizeBytes ||
		!sameMTime ||
		f.ContentSHA256 != obs.ContentSHA256 ||
		f.OriginalFilename != obs.OriginalFilename ||
		f.MediaType != mediaType ||
		f.CoverRelativePath != cover ||
		f.CoverSHA256 != obs.CoverSHA256 ||
		f.Title != obs.Title ||
		f.Subtitle != obs.Subtitle ||
		f.Description != obs.Description ||
		f.Publisher != obs.Publisher ||
		f.PublishedDate != obs.PublishedDate
}

// KnownBook is what ReconcileFolder's caller already has on record for
// one book, which is all a diff needs: enough to decide unchanged,
// changed or gone without reading a file.
type KnownBook struct {
	EmbeddedSeriesOnly bool // directory series were excluded on the last metadata read
	ID                 string
	Status             BookStatus
	RelativePath       string
	SizeBytes          int64
	MTime              time.Time
	ContentSHA256      string
	// PartialMD5 is empty for a book catalogued before the pass
	// computed it. A backfill fills those in; a pass on its own will
	// not, because it recognises an unchanged file by its stat and
	// never opens it again.
	PartialMD5  string
	CalibreID   *int64
	CoverSHA256 string
}

// Work is the abstract book positions and statistics attach to.
type Work struct {
	ID        string
	UserID    string
	Title     string
	Author    string
	Pending   bool
	CreatedAt time.Time
}

// Edition is one concrete file of a work.
type Edition struct {
	UserID    string
	SHA256    string // hex, lowercase
	WorkID    string
	PageCount *int64
	CharCount *int64
	MetaJSON  []byte
}

// Alias maps an observed identifier to a work.
type Alias struct {
	UserID string
	Kind   string // sha256 | partial-md5 | dc | ta
	Value  string
	WorkID string
}

// WorkResolution is the atomic result of resolving ordered identifiers.
// ConflictingWorkIDs is non-empty when the identifiers name multiple works;
// in that case no work-graph mutation is committed.
type WorkResolution struct {
	WorkID             string
	Confidence         string // "high" | "low"
	Created            bool
	ConflictingWorkIDs []string
}

// DecideWorkResolution applies the protocol decision to identifiers already
// ordered strongest-first. matches is keyed by "kind:value".
func DecideWorkResolution(ids []Identifier, matches map[string]string, confirmed bool) WorkResolution {
	var result WorkResolution
	seen := make(map[string]bool)
	firstKind := ""
	for _, id := range ids {
		workID, ok := matches[id.Kind+":"+id.Value]
		if !ok {
			continue
		}
		if firstKind == "" {
			firstKind = id.Kind
			result.WorkID = workID
		}
		if !seen[workID] {
			seen[workID] = true
			result.ConflictingWorkIDs = append(result.ConflictingWorkIDs, workID)
		}
	}
	if len(result.ConflictingWorkIDs) > 1 {
		result.WorkID = ""
		return result
	}
	result.ConflictingWorkIDs = nil
	result.Confidence = "high"
	if firstKind == "ta" && !confirmed {
		result.Confidence = "low"
	}
	return result
}

// OpKind tells a position from an explicit reading-status act
// (ADR-0066). Both live in the same append-only log, and only position
// ops answer a position query.
type OpKind string

const (
	OpKindPosition OpKind = "position"
	OpKindStatus   OpKind = "status"
)

// ReadingStatus is what a status act says. Automatic withdraws an
// earlier choice, so the position decides again.
type ReadingStatus string

const (
	ReadingStatusWantToRead   ReadingStatus = "want_to_read"
	ReadingStatusReading      ReadingStatus = "reading"
	ReadingStatusPaused       ReadingStatus = "paused"
	ReadingStatusDidNotFinish ReadingStatus = "did_not_finish"
	ReadingStatusFinished     ReadingStatus = "finished"
	ReadingStatusUnread       ReadingStatus = "unread"
	ReadingStatusAutomatic    ReadingStatus = "automatic"
)

// Coverage reports whether the recording a position was mapped from
// covers the whole narrative. Empty means unknown, which is every
// ebook position and every position recorded before ADR-0066.
type Coverage string

const (
	CoverageFull    Coverage = "full"
	CoveragePartial Coverage = "partial"
)

// Op is one operation in the append-only per-user log: a position, or
// an explicit reading-status act riding beside the positions.
type Op struct {
	ExpectedSeq *int64 // Optional write precondition on the work’s newest op. Never stored.
	UserID      string
	Seq         int64
	OpID        string // client-generated deterministic opaque id
	WorkID      string
	EditionSHA  *string
	DeviceID    string // server-side, from the token
	ClientTS    time.Time
	Progression float64
	LocatorJSON []byte
	ForeignPos  *string
	Origin      Origin
	OriginAlias *string
	ReceivedAt  time.Time
	// Kind is empty for a position op, which is how every op written
	// before ADR-0066 reads back.
	Kind OpKind
	// ReadingStatus is set exactly when Kind is [OpKindStatus].
	ReadingStatus ReadingStatus
	// Coverage is set on a position op only, and only by a writer
	// that knows the recording's span.
	Coverage Coverage
}

// IsPosition reports whether the op may answer a position query.
func (o Op) IsPosition() bool { return StoredKind(o.Kind) == OpKindPosition }

// StoredKind is the kind an op is written and compared as: an op that
// names none is a position op, which is what the column defaults to.
// Every writer that predates ADR-0066 names none.
func StoredKind(k OpKind) OpKind {
	if k == "" {
		return OpKindPosition
	}
	return k
}

// Validate enforces the shape ADR-0066 gives an op: one of two kinds,
// a reading status present exactly on a status act, and coverage only
// on a position. A status act carries the sender's own progression,
// and a status act is not a move.
func (o Op) Validate() error {
	switch {
	case o.Kind != "" && o.Kind != OpKindPosition && o.Kind != OpKindStatus:
		return fmt.Errorf("%w: unknown op kind %q", ErrInvalidInput, o.Kind)
	case o.Kind == OpKindStatus:
		switch o.ReadingStatus {
		case ReadingStatusFinished, ReadingStatusUnread, ReadingStatusAutomatic, ReadingStatusWantToRead, ReadingStatusReading, ReadingStatusPaused, ReadingStatusDidNotFinish:
		default:
			return fmt.Errorf("%w: reading_status required on a status op", ErrInvalidInput)
		}
		if o.Coverage != "" {
			return fmt.Errorf("%w: coverage belongs to a position op", ErrInvalidInput)
		}
	case o.ReadingStatus != "":
		return fmt.Errorf("%w: reading_status belongs to a status op", ErrInvalidInput)
	case o.Coverage != "" && o.Coverage != CoverageFull && o.Coverage != CoveragePartial:
		return fmt.Errorf("%w: unknown coverage %q", ErrInvalidInput, o.Coverage)
	}
	return nil
}

// WorkReading is one work's newest status act and newest position,
// which is everything the resolution rule needs.
type WorkReading struct {
	WorkID string
	// Choice is the reading status of the newest status act, empty
	// when the reader never made one.
	Choice ReadingStatus
	// ChoiceAt is the client timestamp of that act. Seq still determines which act wins.
	ChoiceAt time.Time
	// PositionAt is the client timestamp of the newest position act.
	PositionAt time.Time
	// Progression and Coverage come from the newest position op.
	// HasPosition is false for a work whose only op is a status act.
	HasPosition bool
	Progression float64
	Coverage    Coverage
	// PositionSeq and ChoiceSeq are the seq of the newest op of each
	// kind, zero when there is none. A writer that has to notice a
	// status act (Audiobookshelf's change detection, ADR-0066) needs
	// the newest seq of either kind, not just of the position.
	PositionSeq int64
	ChoiceSeq   int64
}

// NewestSeq is the seq of the newest op of either kind, which is what a
// partner compares to tell whether anything moved.
func (r WorkReading) NewestSeq() int64 {
	if r.PositionSeq > r.ChoiceSeq {
		return r.PositionSeq
	}
	return r.ChoiceSeq
}

// Resolve applies the one resolution rule (ADR-0066) to these facts.
// Every server surface asks this, so a book cannot be finished on one
// page and half-read on another.
func (r WorkReading) Resolve() reading.Status {
	var position *float64
	if r.HasPosition {
		position = &r.Progression
	}
	return reading.Resolve(reading.Override(r.Choice), position, r.Coverage == CoveragePartial)
}

// Session is one reading session fact.
type Session struct {
	UserID        string
	SessionID     string
	WorkID        string
	EditionSHA    *string
	DeviceID      string
	StartedAt     time.Time
	EndedAt       time.Time
	StartProg     float64
	EndProg       float64
	IdleMs        int64
	ActiveMs      *int64
	ReportedPages *float64
	Origin        Origin
	OriginAlias   *string
	SourceKey     *string // koplugin legacy upsert key
	ReceivedAt    time.Time
}

// SessionNeedsEditionPages reports whether counting a session's pages
// has to read its edition row. It is the single definition of that
// question: insights.Pages and the backends' rollup page lookups both
// short-circuit before touching an edition when the session reports its
// own page count, names no edition, or made no forward progress. A
// preload that asks for more editions than this is stricter than the
// code it feeds, and refuses sessions that would have counted fine.
func SessionNeedsEditionPages(s Session) bool {
	if s.ReportedPages != nil || s.EditionSHA == nil {
		return false
	}
	return s.EndProg-s.StartProg > 0
}

// EditionSHAsNeedingPages lists the distinct editions a batch actually
// has to read, in first-seen order.
func EditionSHAsNeedingPages(sessions []Session) []string {
	seen := make(map[string]bool, len(sessions))
	var out []string
	for _, s := range sessions {
		if !SessionNeedsEditionPages(s) || seen[*s.EditionSHA] {
			continue
		}
		seen[*s.EditionSHA] = true
		out = append(out, *s.EditionSHA)
	}
	return out
}

// SessionFingerprint identifies the immutable client payload. It is
// retained after rollup so old inferred/native sessions remain
// idempotent without keeping their full rows.
func SessionFingerprint(s Session) string {
	edition, alias, source := "", "", ""
	if s.EditionSHA != nil {
		edition = *s.EditionSHA
	}
	if s.OriginAlias != nil {
		alias = *s.OriginAlias
	}
	if s.SourceKey != nil {
		source = *s.SourceKey
	}
	// Inferred-session provenance may be backfilled after deployment.
	// It does not change the immutable reading fact.
	if s.Origin == OriginInferred {
		alias = ""
		source = ""
	}
	raw := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%s\x00%s\x00%.17g\x00%.17g\x00%d\x00%s\x00%s\x00%s",
		s.WorkID, edition, s.DeviceID, s.StartedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
		s.EndedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano), s.SessionID, s.StartProg, s.EndProg,
		s.IdleMs, s.Origin, alias, source)
	if s.ActiveMs != nil || s.ReportedPages != nil {
		active, pages := "", ""
		if s.ActiveMs != nil {
			active = fmt.Sprintf("%d", *s.ActiveMs)
		}
		if s.ReportedPages != nil {
			pages = fmt.Sprintf("%.17g", *s.ReportedPages)
		}
		raw += fmt.Sprintf("\x00v2\x00%s\x00%s", active, pages)
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// SessionRollup is a per-(work, tz-local day) aggregate of sessions
// older than the retention window. Raw session rows past the horizon
// are reduced to these daily totals; days are fixed in the user's
// timezone at rollup time and are not re-bucketed if the user later
// changes timezone.
type SessionRollup struct {
	UserID                string
	WorkID                string
	Day                   string // YYYY-MM-DD
	ActiveSeconds         float64
	Pages                 float64
	ProgDelta             float64
	SessionCount          int64
	Timezone              string
	AttributionVersion    int
	MeasuredActiveSeconds float64
	MeasuredProgDelta     float64
	ComparisonActiveMs    *int64
}

// OpResult is the per-item outcome of a batch push.
// ArchivedSession is retained contribution proof for a compacted session.
type ArchivedSession struct {
	Fingerprint           string
	WorkID                string
	Day                   string
	Timezone              string
	AttributionVersion    int
	Present               bool
	ActiveSeconds         float64
	Pages                 float64
	ProgDelta             float64
	MeasuredActiveSeconds float64
	MeasuredProgDelta     float64
	ComparisonActiveMs    *int64
}

// StatsSnapshot is the coherent store input for statistics aggregation.
type StatsSnapshot struct {
	Timezone  string
	Revision  int64
	Sessions  []Session
	Rollups   []SessionRollup
	Works     []Work
	Positions map[string]Op
	// Readings carries each work's explicit status act beside its
	// newest position, so the aggregate resolves a status the same way
	// every other surface does (ADR-0066).
	Readings map[string]WorkReading
	Editions map[string]Edition
	Archived map[string]ArchivedSession
}

type OpResult struct {
	OpID   string
	Status string // "applied" | "duplicate" | "conflict" | "invalid"
	Seq    int64  // when applied or duplicate
	Reason string // when conflict or invalid
}

// InferredSessionGroup is one closed kosync op group and the session
// derived from that exact snapshot.
type InferredSessionGroup struct {
	Session Session
	Ops     []Op
}

// InferenceOpFingerprint captures the fields used to group and
// materialize one position op.
func InferenceOpFingerprint(o Op) string {
	edition, alias := "", ""
	if o.EditionSHA != nil {
		edition = *o.EditionSHA
	}
	if o.OriginAlias != nil {
		alias = *o.OriginAlias
	}
	raw := fmt.Sprintf("%d\x00%s\x00%s\x00%s\x00%s\x00%.17g\x00%s\x00%s\x00%s",
		o.Seq, o.OpID, o.WorkID, edition, o.DeviceID, o.Progression, o.Origin, alias,
		o.ReceivedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ValidInferredSessionGroup verifies that the session was derived from
// the exact ordered kosync snapshot supplied with it.
func ValidInferredSessionGroup(group InferredSessionGroup) bool {
	if len(group.Ops) == 0 || group.Session.SessionID == "" ||
		group.Session.Origin != OriginInferred {
		return false
	}
	first, last := group.Ops[0], group.Ops[len(group.Ops)-1]
	for i, op := range group.Ops {
		if op.Origin != OriginKosync || op.WorkID != last.WorkID ||
			op.DeviceID != last.DeviceID ||
			!equalOptionalString(op.EditionSHA, last.EditionSHA) ||
			!equalOptionalString(op.OriginAlias, last.OriginAlias) ||
			(i > 0 && op.ReceivedAt.Before(group.Ops[i-1].ReceivedAt)) {
			return false
		}
	}
	ses := group.Session
	return ses.WorkID == last.WorkID && ses.DeviceID == last.DeviceID &&
		ses.StartedAt.Equal(first.ReceivedAt) && ses.EndedAt.Equal(last.ReceivedAt) &&
		ses.StartProg == first.Progression && ses.EndProg == last.Progression &&
		equalOptionalString(ses.EditionSHA, last.EditionSHA) &&
		equalOptionalString(ses.OriginAlias, last.OriginAlias)
}

func equalOptionalString(a, b *string) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// ChangesPage is one page of the delta-sync stream.
type ChangesPage struct {
	Ops          []Op
	HighWater    int64 // current max seq for the user
	HasMore      bool
	ResyncNeeded bool // since < compaction horizon
	// FurthestFloors maps each work with a forgotten furthest floor to
	// it (ADR-0054). Forgetting appends no op, so a client caught up on
	// the feed learns a new floor only from here.
	FurthestFloors map[string]int64
}

// PositionSnapshot keeps recent history and retained furthest candidates
// in one read snapshot. Furthest is independent of the history limit.
// FurthestFloor is the work's forgotten floor (ADR-0054): candidates at
// or below it are excluded from Furthest. Zero when nothing was forgotten.
type PositionSnapshot struct {
	Ops           []Op
	Furthest      []Op
	FurthestFloor int64
	// Status is the work's newest status act, empty when the reader
	// never made one. A reader that seeds a book from this snapshot
	// learns the explicit choice in the same read as the positions
	// (ADR-0066), so it knows whether resuming withdraws one.
	Status []Op
}

// Heads is the recovery snapshot: newest op per (work, device), plus
// furthest candidates per (work, edition, origin alias) and the
// forgotten floor of every work that has one (ADR-0054).
type Heads struct {
	Ops            []Op // newest op per (work_id, device_id)
	Furthest       []Op
	FurthestFloors map[string]int64 // work_id -> floor, only floors > 0
	SnapshotSeq    int64
}

// AnnotationKind is what an annotation record is (ADR-0028). One
// table, one API shape; kind is a column, not a schema.
type AnnotationKind string

const (
	// AnnotationHighlight anchors to a range and may carry a body —
	// that body is the attached note, not a second record.
	AnnotationHighlight AnnotationKind = "highlight"
	// AnnotationNote is a body with no anchor.
	AnnotationNote AnnotationKind = "note"
	// AnnotationBookmark is an anchor with no body.
	AnnotationBookmark AnnotationKind = "bookmark"
)

// Valid reports whether k is a known annotation kind.
func (k AnnotationKind) Valid() bool {
	switch k {
	case AnnotationHighlight, AnnotationNote, AnnotationBookmark:
		return true
	}
	return false
}

// AnnotationColors is the fixed highlight palette. A color is a token
// from this list, validated at the edge — never an arbitrary string a
// page would hand to CSS.
var AnnotationColors = []string{"yellow", "green", "blue", "pink", "purple", "orange"}

// ValidAnnotationColor reports whether c is empty or a palette token.
func ValidAnnotationColor(c string) bool {
	if c == "" {
		return true
	}
	for _, known := range AnnotationColors {
		if c == known {
			return true
		}
	}
	return false
}

// Annotation is one per-user annotation record (ADR-0028): the third
// kind of reading state, and the first mutable one. It is a small
// document the reader edits, not an observation, so it lives beside
// the append-only op log rather than inside it: server-assigned rev
// for compare-and-set, per-user annotation seq for the delta feed,
// and a bounded tombstone when deleted.
type Annotation struct {
	UserID      string
	ID          string // client-generated, opaque, deterministic (the op_id convention)
	Seq         int64  // per-user annotation counter; stamped on every accepted write
	Rev         int64  // server-assigned, incremented on every accepted write
	WorkID      string
	EditionSHA  *string
	Kind        AnnotationKind
	LocatorJSON []byte   // opaque envelope, same shape as ops.locator_json
	Progression *float64 // 0..1; read by the server only to sort a list
	Excerpt     string
	Color       string
	Body        string
	DeviceID    string
	ClientTS    time.Time // display metadata only; never decides a winner
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// Deleted reports whether the record is a tombstone.
func (a Annotation) Deleted() bool { return a.DeletedAt != nil }

// AnnotationWrite is one item of a batched annotation push. BaseRev is
// the rev the client last saw; 0 means create.
type AnnotationWrite struct {
	ID          string
	BaseRev     int64
	WorkID      string
	EditionSHA  *string
	Kind        AnnotationKind
	LocatorJSON []byte
	Progression *float64
	Excerpt     string
	Color       string
	Body        string
	ClientTS    time.Time
}

// AnnotationResult is the per-item outcome of an annotation write.
type AnnotationResult struct {
	ID     string
	Status string // "applied" | "duplicate" | "conflict" | "invalid"
	Rev    int64  // when applied or duplicate
	Seq    int64  // when applied or duplicate
	Reason string // when invalid
	// Server is the server's current copy, carried on a conflict so
	// the client resolves: the server orders, it never merges.
	Server *Annotation
}

// SameAnnotationPayload reports whether an incoming write is
// byte-identical to a stored record's content — the retry comparison:
// an accepted write pushed again must be acknowledged, not conflicted.
func SameAnnotationPayload(stored Annotation, w AnnotationWrite, deviceID string) bool {
	if stored.Deleted() {
		return false
	}
	if stored.WorkID != w.WorkID || stored.Kind != w.Kind ||
		stored.DeviceID != deviceID ||
		stored.Excerpt != w.Excerpt || stored.Color != w.Color ||
		stored.Body != w.Body ||
		// Compared at microsecond precision: Postgres timestamptz
		// truncates nanoseconds on write, and a retry must still match.
		!stored.ClientTS.UTC().Truncate(time.Microsecond).
			Equal(w.ClientTS.UTC().Truncate(time.Microsecond)) {
		return false
	}
	if !equalOptionalString(stored.EditionSHA, w.EditionSHA) {
		return false
	}
	if (stored.Progression == nil) != (w.Progression == nil) ||
		(stored.Progression != nil && *stored.Progression != *w.Progression) {
		return false
	}
	return string(stored.LocatorJSON) == string(w.LocatorJSON)
}

// AnnotationChangesPage is one page of the annotation delta feed. It
// is a state feed, not history: an edited record moves to the head of
// the stream with its current content, and may appear on two pages of
// one pull — harmless, the client keys by id and the newest rev wins.
type AnnotationChangesPage struct {
	Annotations []Annotation
	HighWater   int64 // current annotation counter high-water for the user
	HasMore     bool
}

// ---------------------------------------------------------------------
// Vocabulary Builder (ADR-0068)
// ---------------------------------------------------------------------

// VocabularyOccurrence is one place in the library a word was seen. It
// is part of a word's payload, not a record of its own: editing a
// sentence is a write to the word and moves the word to the head of
// the feed.
type VocabularyOccurrence struct {
	OccurrenceKey     string          `json:"occurrence_key"`
	WorkID            *string         `json:"work_id,omitempty"`
	BookTitle         string          `json:"book_title,omitempty"`
	LocationKey       string          `json:"location_key,omitempty"`
	LocatorJSON       json.RawMessage `json:"locator,omitempty"`
	Sentence          *string         `json:"sentence,omitempty"`
	SentenceEdited    bool            `json:"sentence_edited,omitempty"`
	SentenceUpdatedAt *time.Time      `json:"sentence_updated_at,omitempty"`
	LastSeenAt        time.Time       `json:"last_seen_at"`
	Encounters        int             `json:"encounters"`
}

// VocabularyBaseline is an imported spaced-repetition schedule: the
// review state a word carried when it was added, before this account
// had reviewed it here. It travels with the word, not the review feed.
type VocabularyBaseline struct {
	DueAt           time.Time
	ReviewedAt      *time.Time
	Streak          int
	IntervalMinutes int
	Repetitions     int
}

// VocabularyWord is one per-user vocabulary entry, keyed by
// (language, normalized). It carries a rev for compare-and-set, a
// per-user vocabulary seq for the delta feed, and a generation that
// bumps on every resurrection — a review written against an older
// generation is stale and refused.
type VocabularyWord struct {
	UserID              string
	Language            string
	Normalized          string
	Seq                 int64
	Rev                 int64
	Generation          int64
	Word                string
	Definition          *string
	TranslationLanguage *string
	Notes               string
	DefinitionEdited    bool
	DefinitionUpdatedAt *time.Time
	NotesUpdatedAt      *time.Time
	AddedAt             time.Time
	Baseline            *VocabularyBaseline
	Occurrences         []VocabularyOccurrence
	OccurrencesJSON     []byte // canonical JSON as stored
	DeviceID            string
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

// Deleted reports whether the word is a tombstone.
func (w VocabularyWord) Deleted() bool { return w.DeletedAt != nil }

// VocabularyWordWrite is one item of a batched word push. BaseRev is
// the rev the client last saw; 0 means create. OccurrencesJSON is the
// canonical JSON of the occurrences array.
type VocabularyWordWrite struct {
	Language            string
	Normalized          string
	BaseRev             int64
	Deleted             bool
	Word                string
	Definition          *string
	TranslationLanguage *string
	Notes               string
	DefinitionEdited    bool
	DefinitionUpdatedAt *time.Time
	NotesUpdatedAt      *time.Time
	AddedAt             time.Time
	Baseline            *VocabularyBaseline
	OccurrencesJSON     []byte
}

// VocabularyWordResult is the per-item outcome of a word write.
type VocabularyWordResult struct {
	Language   string
	Normalized string
	Status     string // "applied" | "duplicate" | "conflict" | "invalid"
	Rev        int64
	Generation int64
	Seq        int64
	Reason     string
	Server     *VocabularyWord
}

// VocabularyReview is one review event for a word. ReviewID is a
// client-generated idempotency key; word_generation pins the review to
// the word generation it was written against. A delete is a tombstone.
type VocabularyReview struct {
	UserID          string
	ReviewID        string
	Language        string
	Normalized      string
	WordGeneration  int64
	Seq             int64
	Rating          string
	ReviewedAt      time.Time
	IntervalMinutes int
	DueAt           time.Time
	DeviceID        string
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

// Deleted reports whether the review is a tombstone.
func (r VocabularyReview) Deleted() bool { return r.DeletedAt != nil }

// VocabularyReviewWrite is one item of a batched review push.
type VocabularyReviewWrite struct {
	ReviewID        string
	Language        string
	Normalized      string
	WordGeneration  int64
	Deleted         bool
	Rating          string
	ReviewedAt      time.Time
	IntervalMinutes int
	DueAt           time.Time
}

// VocabularyReviewResult is the per-item outcome of a review write.
type VocabularyReviewResult struct {
	ReviewID string
	Status   string // "applied" | "duplicate" | "conflict" | "invalid"
	Seq      int64
	Reason   string
}

// VocabularyChangesPage is one page of the vocabulary delta feed: words
// and reviews interleaved by seq, tombstones included.
type VocabularyChangesPage struct {
	Words      []VocabularyWord
	Reviews    []VocabularyReview
	HighWater  int64
	NextCursor int64
	HasMore    bool
}

// SameVocabularyWordPayload reports whether an incoming write is
// byte-identical to a stored word's content — the retry comparison.
func SameVocabularyWordPayload(stored VocabularyWord, w VocabularyWordWrite, deviceID string) bool {
	if stored.Deleted() {
		return false
	}
	if stored.Word != w.Word || stored.Notes != w.Notes ||
		stored.DefinitionEdited != w.DefinitionEdited ||
		stored.DeviceID != deviceID {
		return false
	}
	if !equalOptionalString(stored.Definition, w.Definition) ||
		!equalOptionalString(stored.TranslationLanguage, w.TranslationLanguage) {
		return false
	}
	if !equalTimePtr(stored.DefinitionUpdatedAt, w.DefinitionUpdatedAt) ||
		!equalTimePtr(stored.NotesUpdatedAt, w.NotesUpdatedAt) ||
		!stored.AddedAt.UTC().Truncate(time.Microsecond).Equal(w.AddedAt.UTC().Truncate(time.Microsecond)) {
		return false
	}
	if !sameVocabularyOccurrences(stored.OccurrencesJSON, w.OccurrencesJSON) {
		return false
	}
	return equalVocabularyBaseline(stored.Baseline, w.Baseline)
}

// sameVocabularyOccurrences compares two occurrence payloads by decoded
// value rather than by bytes: a jsonb column re-serializes whitespace and
// object-key order, and a retry must still recognise its own write.
func sameVocabularyOccurrences(a, b []byte) bool {
	av, aok := decodeVocabularyJSON(a)
	bv, bok := decodeVocabularyJSON(b)
	if !aok || !bok {
		return string(a) == string(b)
	}
	return equalVocabularyJSON(av, bv)
}

// decodeVocabularyJSON parses a payload with numbers kept exact. An empty
// payload is treated as absent.
func decodeVocabularyJSON(raw []byte) (any, bool) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, true
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	return v, true
}

func equalVocabularyJSON(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			other, ok := bv[k]
			if !ok || !equalVocabularyJSON(v, other) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !equalVocabularyJSON(av[i], bv[i]) {
				return false
			}
		}
		return true
	case json.Number:
		bv, ok := b.(json.Number)
		if !ok {
			return false
		}
		// Numeric value, not spelling: a retry may spell 1e2 as 100, and a
		// float64 round-trip would lose large integers. The comparison never
		// expands the exponent, so 1e999999 costs as little as 1.
		na, aok := normalizeJSONNumber(av.String())
		nb, bok := normalizeJSONNumber(bv.String())
		if aok && bok {
			return na == nb
		}
		return av.String() == bv.String()
	default:
		return a == b
	}
}

// normalizedNumber is a JSON number as sign, significant digits with no
// leading or trailing zeros, and the power of ten applied to them. Zero
// is the empty digit string with no sign and no exponent.
type normalizedNumber struct {
	neg    bool
	digits string
	exp    string
}

func normalizeJSONNumber(s string) (normalizedNumber, bool) {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	mant, expPart := s, "0"
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mant, expPart = s[:i], s[i+1:]
	}
	intPart, frac, _ := strings.Cut(mant, ".")
	exp, ok := new(big.Int).SetString(strings.TrimPrefix(expPart, "+"), 10)
	if !ok || intPart == "" {
		return normalizedNumber{}, false
	}
	digits := intPart + frac
	for _, r := range digits {
		if r < '0' || r > '9' {
			return normalizedNumber{}, false
		}
	}
	exp.Sub(exp, big.NewInt(int64(len(frac))))
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return normalizedNumber{}, true
	}
	trimmed := strings.TrimRight(digits, "0")
	exp.Add(exp, big.NewInt(int64(len(digits)-len(trimmed))))
	return normalizedNumber{neg: neg, digits: trimmed, exp: exp.String()}, true
}

// SameVocabularyReviewPayload reports whether an incoming review write
// matches a stored one. A retry compares the payload only; whether the
// stored row is already a tombstone is handled by the caller.
func SameVocabularyReviewPayload(stored VocabularyReview, w VocabularyReviewWrite) bool {
	if stored.Language != w.Language || stored.Normalized != w.Normalized ||
		stored.WordGeneration != w.WordGeneration || stored.Rating != w.Rating ||
		stored.IntervalMinutes != w.IntervalMinutes {
		return false
	}
	return stored.ReviewedAt.UTC().Truncate(time.Microsecond).Equal(w.ReviewedAt.UTC().Truncate(time.Microsecond)) &&
		stored.DueAt.UTC().Truncate(time.Microsecond).Equal(w.DueAt.UTC().Truncate(time.Microsecond))
}

func equalTimePtr(a, b *time.Time) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	if a == nil {
		return true
	}
	return a.UTC().Truncate(time.Microsecond).Equal(b.UTC().Truncate(time.Microsecond))
}

func equalVocabularyBaseline(a, b *VocabularyBaseline) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	if a == nil {
		return true
	}
	return a.Streak == b.Streak && a.IntervalMinutes == b.IntervalMinutes &&
		a.Repetitions == b.Repetitions &&
		equalTimePtr(a.ReviewedAt, b.ReviewedAt) &&
		a.DueAt.UTC().Truncate(time.Microsecond).Equal(b.DueAt.UTC().Truncate(time.Microsecond))
}

// VocabularyWordEncodedSize is how many bytes a word occupies in a JSON
// response body. Both backends share it so a feed page splits at the
// same point on either.
func VocabularyWordEncodedSize(w VocabularyWord) int {
	const fixed = 768 // keys, rev, seq, generation, flags, timestamps, baseline
	size := fixed + vocabularyJSONStringLen(w.Language) +
		vocabularyJSONStringLen(w.Normalized) + vocabularyJSONStringLen(w.Word) +
		vocabularyJSONStringLen(w.Notes) + vocabularyJSONStringLen(w.DeviceID)
	if w.Definition != nil {
		size += vocabularyJSONStringLen(*w.Definition)
	}
	if w.TranslationLanguage != nil {
		size += vocabularyJSONStringLen(*w.TranslationLanguage)
	}
	return size + vocabularyOccurrencesEncodedSize(w)
}

// VocabularyReviewEncodedSize is the review analogue.
func VocabularyReviewEncodedSize(r VocabularyReview) int {
	const fixed = 384 // keys, seq, generation, interval, flags, timestamps
	return fixed + vocabularyJSONStringLen(r.ReviewID) +
		vocabularyJSONStringLen(r.Language) + vocabularyJSONStringLen(r.Normalized) +
		vocabularyJSONStringLen(r.Rating)
}

// vocabularyOccurrencesEncodedSize re-marshals the decoded occurrences,
// which is exact: that array is what the response carries, escapes and
// all. A payload that did not decode falls back to its stored length.
func vocabularyOccurrencesEncodedSize(w VocabularyWord) int {
	if len(w.Occurrences) > 0 {
		if b, err := json.Marshal(w.Occurrences); err == nil {
			return len(b)
		}
	}
	return len(w.OccurrencesJSON)
}

// vocabularyJSONStringLen counts the bytes s occupies inside a JSON
// string, excluding the quotes, escaping as encoding/json does. Raw
// byte length undercounts " and control characters, so an escape-heavy
// page would slip past the budget.
func vocabularyJSONStringLen(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			n += 2
		case r < 0x20:
			n += 6 // \u00XX
		case r == '<' || r == '>' || r == '&' || r == '\u2028' || r == '\u2029':
			n += 6 // HTML-safe escapes and the two JS line separators
		default:
			n += utf8.RuneLen(r)
		}
	}
	return n
}

// ---------------------------------------------------------------------
// Work translations (ADR-0052)
// ---------------------------------------------------------------------

// WorkTranslation is one cached sentence translation, keyed by the
// client's opaque content hash. The server never sees the sentence
// itself: the key is SHA-256 over the client's translation identity and
// the sentence, and the server treats it exactly as it treats an
// `op_id` — an idempotency key it does not interpret.
type WorkTranslation struct {
	Key         string // 64 hex chars, client-generated
	Translation string
	DeviceID    string // server-side, from the token
	UpdatedAt   time.Time
}

// WorkTranslationWrite is one item of a batched push. The client sends
// only the key and the translation; both stamps on the stored row are
// the server's.
type WorkTranslationWrite struct {
	Key         string
	Translation string
}

// WorkTranslationPage is one page of a work's translation feed, ordered
// by (updated_at, key) — the same order the cursor cuts at, so equal
// timestamps cannot skip or repeat a row across pages.
type WorkTranslationPage struct {
	Translations []WorkTranslation
	NextCursor   string // the cursor of the last row returned; empty when none
	HasMore      bool
}

// WorkTranslationTimeFormat is the cursor's timestamp spelling: fixed
// width, so byte order and chronological order agree and the cursor can
// be compared as a plain string by both backends.
const WorkTranslationTimeFormat = "2006-01-02T15:04:05.000000000Z07:00"

// WorkTranslationCursor is the opaque pagination cursor of a work's
// translation feed: the row's (updated_at, key) sort key. The timestamp
// is first and contains no space, so cutting at the first space is
// unambiguous — the same bargain FolderCursor makes.
func WorkTranslationCursor(t WorkTranslation) string {
	return t.UpdatedAt.UTC().Format(WorkTranslationTimeFormat) + " " + t.Key
}

// SplitWorkTranslationCursor undoes WorkTranslationCursor. An
// unparseable cursor is refused by the caller rather than read as "start
// over": unlike a folder list, a translation feed cursor names rows a
// client has already merged, and silently re-reading from the beginning
// is the one failure the protocol works to avoid.
func SplitWorkTranslationCursor(c string) (at time.Time, key string, ok bool) {
	stamp, key, found := strings.Cut(c, " ")
	if !found {
		return time.Time{}, "", false
	}
	at, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil || key == "" {
		return time.Time{}, "", false
	}
	return at, key, true
}

// Store is the storage contract. Implementations: SQLite and Postgres.
// All methods take a userID; cross-user access is impossible by
// construction.
type Store interface {
	CollectionBooks(ctx context.Context, userID string, query CollectionBookQuery) ([]CollectionBook, error)
	Collections(ctx context.Context, userID string) (Collections, error)
	SaveCollections(ctx context.Context, userID string, next Collections, additions []CollectionAddition) error

	// Smart shelves are account-owned saved filters. Save uses optimistic
	// revisions; a deleted ID is terminal and can never be recreated.
	SaveSmartShelf(ctx context.Context, userID string, shelf SmartShelf, expectedRevision int64) (SmartShelf, error)
	SmartShelf(ctx context.Context, userID, shelfID string) (SmartShelf, error)
	ListSmartShelves(ctx context.Context, userID string) ([]SmartShelf, error)
	DeleteSmartShelf(ctx context.Context, userID, shelfID string, expectedRevision int64) (SmartShelf, error)
	ReorderSmartShelves(ctx context.Context, userID string, shelfIDs []string, revisions map[string]int64) ([]SmartShelf, error)

	// Evaluation values are canonical JSON. Null is a permanent deletion marker.
	// Reusing a write ID with different content is ErrIDMismatch; replay never
	// changes a newer field. Fields are independent and ordered by server receipt.
	WriteEvaluation(ctx context.Context, userID, workID string, item EvaluationWrite) error
	CatalogChanges(ctx context.Context, userID, epoch string, since int64, limit int) (CatalogChanges, error)
	MetadataHeads(ctx context.Context, userID string) (map[string]map[string]string, error)
	EvaluationHeads(ctx context.Context, userID string) (map[string]map[string]string, error)
	ReadEvaluation(ctx context.Context, userID, workID string) ([]EvaluationField, error)
	ReadEvaluations(ctx context.Context, userID string) (map[string]map[string]string, error)

	// Metadata overrides are a reader's private book details and
	// cover for one work. Values are canonical JSON: null unsets a field, so
	// a cleared field retains its change marker. Reusing a write ID with
	// different content is ErrIDMismatch and never rewrites a newer field.
	WriteWorkMetadata(ctx context.Context, userID, workID string, item WorkMetadataWrite) error
	EditCatalogMetadata(ctx context.Context, userID string, edits []CatalogMetadataEdit) error
	// WorkDisplayOverrides returns private title and author edits keyed by work, including works with no catalog book.
	WorkDisplayOverrides(ctx context.Context, userID string) (map[string]map[string]string, error)
	CatalogMetadataForBooks(ctx context.Context, userID string, bookIDs []string) (map[string]map[string]string, error)
	ReadWorkMetadata(ctx context.Context, userID, workID string) (WorkMetadata, error)
	// PutWorkCover stores an already-rendered image and returns the stamp
	// the row carries. DeleteWorkCover leaves a tombstone rather than no
	// row, so a reader's "no cover" is a decision a merge cannot undo;
	// WorkCover answers ErrNotFound for it exactly as for a cover that
	// never existed.
	PutWorkCover(ctx context.Context, userID, workID, sha256 string, data []byte) (time.Time, error)
	DeleteWorkCover(ctx context.Context, userID, workID string) (time.Time, error)
	WorkCover(ctx context.Context, userID, workID string) (WorkCoverOverride, error)

	// Lifecycle.
	Migrate(ctx context.Context) error
	Close() error

	// Users.
	CreateUser(ctx context.Context, u User) error
	UserByName(ctx context.Context, name string) (User, error)
	UserByID(ctx context.Context, userID string) (User, error)
	UserIDs(ctx context.Context) ([]string, error)
	ListUsers(ctx context.Context) ([]User, error)
	// ListUsersPage is the admin panel's user list: cursor-paginated by
	// name, because the list grows with the instance. Ask for one row
	// more than you display and the extra row is the answer to "is
	// there another page", with no second counting query.
	ListUsersPage(ctx context.Context, afterName string, limit int) ([]User, error)
	// SetUserAdmin moves the admin flag. It is the only way the flag
	// moves, and it does three things in one locked transaction so that
	// nothing can interleave: it applies the last-enabled-admin guard
	// (ErrLastAdmin), it writes the flag, and on demotion it revokes
	// every unrevoked admin-scoped token the account holds — ScopeAdmin
	// implies every other scope, so a token outliving the role would
	// keep full API authority.
	SetUserAdmin(ctx context.Context, userID string, admin bool) error
	// SetUserDisabled stops an account, or starts it again. Disabling
	// applies the last-enabled-admin guard, sets disabled_at and
	// revokes every web and login session, in one transaction — there
	// is no moment where the account is disabled but a session
	// survives, and a failure is a failure rather than a half-done
	// disable.
	//
	// Enabling clears the flag and nothing else. API tokens, kosync
	// slots and koplugin capabilities resume working, because they were
	// never revoked; sessions do not, because they were.
	//
	// The refusal that matters is not here: the credential lookups
	// themselves (AuthSessionByHash, TokenByHashGlobal,
	// KosyncDeviceByKey, RedeemPairingCode, KopluginDeviceByToken) all
	// join against users and behave as if the credential did not exist
	// while its owner is disabled, so no handler can forget a check it
	// does not make.
	SetUserDisabled(ctx context.Context, userID string, disabled bool, at time.Time) error
	// CreateFirstAdmin creates an account with the admin flag already
	// set, but only while the instance holds no users at all;
	// otherwise it returns ErrConflict. It exists for the web UI's
	// first-run setup, which is the one place an unauthenticated caller
	// may make an administrator, and the emptiness check has to be
	// inside the same locked transaction as the insert or two people
	// opening the page at once both become one.
	CreateFirstAdmin(ctx context.Context, u User) error
	// AdminCounts is the one aggregate read the admin panel makes. It
	// crosses users deliberately and is listed here beside ListUsers
	// for the same reason: it is instance administration, not access to
	// anybody's data. It returns integers and timestamps only — never a
	// title, a path, an error string or another user's id — which is
	// what lets the overview and maintenance pages exist without
	// weakening a single tenant-isolation guarantee.
	AdminCounts(ctx context.Context) (AdminCounts, error)

	// Tokens.
	CreateToken(ctx context.Context, t Token) error
	TokenByHash(ctx context.Context, userID, sha256 string) (Token, error)
	// TokenAllows rechecks the owner, expiry, revocation and scope of a
	// previously authenticated token without loading other credentials.
	TokenAllows(ctx context.Context, userID, tokenID string, scope Scope, now time.Time) (bool, error)
	ListTokens(ctx context.Context, userID string) ([]Token, error)
	UpdateTokenScopes(ctx context.Context, userID, tokenID string, scopes ScopeSet) error
	RevokeToken(ctx context.Context, userID, tokenID string) error
	// DeleteToken removes a token outright, for credentials the server
	// issued to itself and nobody ever asked to see. A revoked row is a
	// record that someone's device was cut off and is worth keeping; an
	// expired browser-reader token is neither, and keeping it would let
	// the tokens table grow by one row an hour for as long as a person
	// reads. Returns ErrNotFound if the token is not this user's.
	DeleteToken(ctx context.Context, userID, tokenID string) error
	TouchToken(ctx context.Context, userID, tokenID string, at time.Time) error

	// -----------------------------------------------------------------
	// Folders.
	//
	// A folder has no owner. Catalog-facing reads take a viewer id and
	// require an explicit grant. The empty viewer id is the trusted path
	// used by reconciliation, watchers and folder administration.
	// -----------------------------------------------------------------

	CreateFolder(ctx context.Context, folder Folder) error
	// CreateFolderGranting inserts a folder and, when grantUserID is not
	// empty, the grant that makes it visible to that one account — both
	// in one transaction (ADR-0029). A folder created without a grant is
	// a folder nobody can read, which is how this bug happened; the
	// grantee is named rather than implied, because the CLI's -assign may
	// name somebody other than the operator running it. An unknown
	// grantee is ErrNotFound and leaves no folder behind.
	CreateFolderGranting(ctx context.Context, folder Folder, grantUserID string) error
	FolderByID(ctx context.Context, viewerID, folderID string) (Folder, error)
	// SetFolderUploads turns a folder's upload permission on or off
	// (ADR-0023). Returns ErrNotFound if the folder is gone.
	SetFolderUploads(ctx context.Context, folderID string, accepts bool, at time.Time) error
	// ListFolders pages folders ordered by name then id. after is a
	// FolderCursor, empty for the first page.
	ListFolders(ctx context.Context, viewerID, after string, limit int) ([]Folder, error)
	// HasAnyFolder reports whether this server watches anything at all.
	//
	// One global bit, and deliberately nothing else: it is what lets the
	// library tell a reader with no grant that the folders exist but are
	// not theirs, instead of the falsehood that the server watches none
	// (ADR-0029). No name, root path, id or count crosses with it.
	HasAnyFolder(ctx context.Context) (bool, error)
	// FoldersWithGrants reports, for the folders on one administration
	// page, which are granted to at least one account. It answers in one
	// grouped query and returns existence booleans only — never a count,
	// never a user id. A folder nobody granted and a folder that does not
	// exist both answer false.
	FoldersWithGrants(ctx context.Context, folderIDs []string) (map[string]bool, error)
	AssignUserFolder(ctx context.Context, userID, folderID string) error
	UnassignUserFolder(ctx context.Context, userID, folderID string) error
	ListUserFolders(ctx context.Context, userID, after string, limit int) ([]Folder, error)
	ReplaceUserFolders(ctx context.Context, userID string, folderIDs []string) error
	// DeleteFolder removes a folder and, by cascade, every catalog row
	// that hung off it. Nothing beneath its root path is touched: the
	// files were never this server's to delete.
	DeleteFolder(ctx context.Context, folderID string) error
	// DeleteMissingBook removes one catalog book a pass has already
	// marked missing, with the same cascade and the same entity
	// collection a pass that dropped it would run. It is how an
	// administrator retires a file that is not coming back.
	//
	// A book that is still active is ErrInvalidInput: an active book is
	// re-added by the next pass, so deleting one would be theatre. A
	// book that does not exist is ErrNotFound. Readers' works are not
	// deleted with it — a work with reading history survives its book
	// and becomes an entry only its own reader can remove.
	DeleteMissingBook(ctx context.Context, bookID string) error
	// DeleteCatalogBook removes one catalog book whose file this server
	// has just deleted (ADR-0025), with the same cascade and the same
	// entity collection DeleteMissingBook runs.
	//
	// It is the counterpart of an upload, and bounded the same way: a
	// book whose folder does not accept uploads is ErrInvalidInput, and
	// that is re-read inside the transaction rather than trusted from a
	// check the caller made earlier. Unlike DeleteMissingBook it does
	// not require the book to be marked missing — the file is already
	// gone by the time this is called, so no pass will put it back.
	//
	// ForgetReadingFor names the one reader whose work goes with it, and
	// only ever theirs.
	DeleteCatalogBook(
		ctx context.Context, bookID string, opts DeleteBookOptions,
	) (DeleteBookResult, error)

	// -----------------------------------------------------------------
	// Reconciliation.
	// -----------------------------------------------------------------

	// BooksInFolder returns what the catalog already records for one
	// folder — enough to decide unchanged, changed or gone without
	// reading a file. It includes missing books, because a missing book
	// that reappears must be recognised rather than added again.
	BooksInFolder(ctx context.Context, folderID string) ([]KnownBook, error)
	// ReconcileFolder writes one pass's findings in a single
	// transaction: observed books are inserted or updated with their
	// relations, and books the pass did not observe are marked missing.
	//
	// complete is the caller's honest answer to "did I see the whole
	// folder". It is a parameter rather than a comment because two of
	// ADR-0017's four rules live here and a caller must not be able to
	// forget them:
	//
	//   - An incomplete pass never marks anything missing. Any per-file
	//     read or parse failure, and any hit against a scan bound, makes
	//     a pass incomplete. It may still record what it saw.
	//   - A pass that observed nothing at all never marks anything
	//     missing either, whatever it claims about completeness. An
	//     unmounted mount point is usually still readable and empty,
	//     which is indistinguishable from a folder somebody emptied —
	//     and hiding a whole catalog is the worse of the two errors.
	//
	// An observation whose Replaces is set deletes the existing row and
	// its cascade before inserting, so identity is never transferred to
	// bytes that merely arrived at the same path.
	//
	// In a Calibre folder the two guards above gate a deletion rather
	// than a flag (ADR-0022): metadata.db is a catalog somebody curates,
	// so a book a complete pass no longer finds there was removed, and
	// the row goes with the reader mappings that hung off it. A book
	// metadata.db still lists but no longer offers a servable file is
	// observed as Unservable and is marked missing, not purged.
	ReconcileFolder(ctx context.Context, folderID string, observed []ObservedBook, complete bool, at time.Time) (ReconcileResult, error)

	// -----------------------------------------------------------------
	// Catalog reads.
	// -----------------------------------------------------------------

	CatalogBookByID(ctx context.Context, viewerID, bookID string) (CatalogBook, error)
	// CatalogBookByDigest finds an active book by its content digest.
	//
	// It is what makes an upload idempotent (ADR-0023): the bytes are
	// the key, so a client that retries a transfer costs one indexed
	// lookup and creates nothing. It is also how an upload finds the
	// book its own reconcile pass just made, which is why it does not
	// take a folder id — the same file may already be somewhere else,
	// and that copy is the answer.
	CatalogBookByDigest(ctx context.Context, viewerID, sha string) (CatalogBook, error)
	// CatalogBookByPartialMD5 finds the active book a KOReader
	// fingerprint names, for translating a position inside it
	// (ADR-0059). A partial MD5 can collide, so it answers only when
	// every matching book is the same file; two different files under
	// one fingerprint are ErrNotFound, like none.
	CatalogBookByPartialMD5(ctx context.Context, viewerID, partialMD5 string) (CatalogBook, error)
	// ListCatalogBooks pages one folder's books, oldest first.
	ListCatalogBooks(ctx context.Context, viewerID, folderID string, after *CatalogBookCursor, limit int) ([]CatalogBook, error)
	// ListRecentCatalogBooks pages the same books newest first, for the
	// "recently added" shelf and the OPDS feed of the same name.
	ListRecentCatalogBooks(ctx context.Context, viewerID, folderID string, before *CatalogBookCursor, limit int) ([]CatalogBook, error)
	// ListRecentLibraryBooks pages the active books of every folder the
	// viewer is granted, newest first, for the OPDS root feed a syncing
	// reader walks until it meets the last book it took.
	ListRecentLibraryBooks(ctx context.Context, viewerID string, before *CatalogBookCursor, limit int) ([]CatalogBook, error)
	// CatalogBookRelationsForBooks reads the contributors and series of a
	// whole page of books at once, so that rendering a shelf costs one
	// query rather than one per book (ADR-0015).
	//
	// userID is who is asking, because series memberships resolve
	// through that reader's override layers (ADR-0018). Contributors and
	// every other relation stay shared.
	CatalogBookRelationsForBooks(ctx context.Context, userID string, bookIDs []string) (CatalogBookRelations, error)
	// CatalogSeriesVolumesForBooks returns every visible active primary-series
	// volume across the library for the series named by bookIDs. folderID
	// identifies the selected shelf containing the seeds. It is the
	// batched expansion a mixed shelf needs: one book on the current page
	// can stand for its whole library-wide pile without an entity lookup
	// per card. Series membership and display names resolve for userID.
	CatalogSeriesVolumesForBooks(ctx context.Context, userID, folderID string, bookIDs []string) ([]CatalogSeriesVolume, error)
	// SeriesCoverBooks returns up to three active, granted book IDs per
	// requested series in the reader's effective volume order.
	SeriesCoverBooks(ctx context.Context, userID string, seriesIDs []string) (map[string][]string, error)

	// ListCatalogEntities pages the library's entities of one kind by
	// normalized name, with the number of books claiming each. Series
	// counts are resolved for userID; the other kinds ignore it.
	ListCatalogEntities(ctx context.Context, userID string, kind EntityKind, after string, limit int) ([]CatalogEntity, error)
	// CatalogEntityByID reads one entity, so a page can name what it is
	// listing without scanning for it.
	CatalogEntityByID(ctx context.Context, userID, entityID string, kind EntityKind) (CatalogEntity, error)
	// ListBooksByEntity pages the books claiming one entity, oldest
	// first, across every folder they were found in (ADR-0019).
	//
	// It returns the cursor for the next page itself, because the sort
	// key depends on the kind and only the store knows it. The cursor is
	// nil when the page is the last one.
	ListBooksByEntity(ctx context.Context, userID, entityID string, kind EntityKind, after *CatalogBookCursor, limit int) ([]CatalogBook, *CatalogBookCursor, error)
	// SearchCatalogBooks answers one folder's search, best first, with
	// facets describing the answer.
	SearchCatalogBooks(ctx context.Context, query SearchQuery) (SearchResult, error)
	// AvailableBookMediaTypes reports the distinct media types a folder's
	// books carry, so a feed can advertise what it actually holds.
	AvailableBookMediaTypes(ctx context.Context, viewerID, folderID string) ([]string, error)
	// CatalogBookIdentifiers reads one book's publication identifiers,
	// which are the evidence a work resolution runs on.
	CatalogBookIdentifiers(ctx context.Context, viewerID, bookID string) ([]BookIdentifier, error)
	// CatalogAuthorsForBooks maps book id to author display names, for
	// the identity backfill that links a catalog book to a sync work.
	CatalogAuthorsForBooks(ctx context.Context, viewerID string, bookIDs []string) (map[string][]string, error)

	// -----------------------------------------------------------------
	// Series claims (ADR-0018).
	//
	// A claim is one layer's whole answer to "which series is this book
	// in", overriding what the last pass observed. The shared layer is
	// written by administrators and seen by everyone without a personal
	// claim; a personal claim is seen by its author alone. Nothing here
	// touches book_series, which keeps meaning what the folder said.
	// -----------------------------------------------------------------

	// SetBookSeriesOverride replaces one layer's claim about one book.
	// An empty items slice is the claim "this book is in no series",
	// which is different from having no claim at all. Items naming a
	// series that does not exist create it, folding by normalized name
	// exactly as a pass would.
	//
	// userID is the writer; it is also the layer for a personal claim.
	SetBookSeriesOverride(
		ctx context.Context, userID, bookID string, scope SeriesSource,
		items []SeriesClaimItem, mutation SeriesClaimMutation,
	) (SeriesClaimOutcome, error)
	// ClearBookSeriesOverride drops one layer's claim, so the book falls
	// back to the layer beneath. Clearing a claim that is not there is
	// not an error: the caller asked for an absence and got one.
	ClearBookSeriesOverride(
		ctx context.Context, userID, bookID string, scope SeriesSource,
		mutation SeriesClaimMutation,
	) (SeriesClaimOutcome, error)
	// ReorderSeries restates the positions of books within one series in
	// one layer, in one transaction.
	//
	// It writes a claim per book, preserving each book's other series
	// memberships in the target layer: renumbering a trilogy must
	// not silently drop a volume's membership of an omnibus.
	ReorderSeries(ctx context.Context, userID, seriesID string, scope SeriesSource, order []SeriesPlacement, at time.Time) error
	// BookSeriesLayers reads all three layers for one book, so an editor
	// can show what the folder said, what was claimed, and which of them
	// is in force.
	BookSeriesLayers(ctx context.Context, userID, bookID string) (BookSeriesLayers, error)

	// -----------------------------------------------------------------
	// Series names (ADR-0020).
	//
	// A rename is a display layer, in the same two scopes a claim uses.
	// It never touches series.normalized_name, which stays what a scan
	// observed and stays the only thing a pass resolves against: a
	// rename that moved the fold key would be undone by the next pass.
	// -----------------------------------------------------------------

	// SetSeriesName renames one series in one layer. It returns
	// ErrConflict when the name already belongs to another series in
	// that layer's view — which is a request to merge two shelves, and
	// merging is not a thing this store can do.
	SetSeriesName(ctx context.Context, userID, seriesID string, scope SeriesSource, name string, at time.Time) error
	// ClearSeriesName drops one layer's rename, so the series falls back
	// to the layer beneath and ultimately to what the scan said.
	// Clearing a name that is not there is not an error.
	ClearSeriesName(ctx context.Context, userID, seriesID string, scope SeriesSource) error

	// -----------------------------------------------------------------
	// Merging and splitting a series (ADR-0021).
	//
	// A merge is not a delete and a split is not an insert. The fold key
	// belongs to the disk: resolveEntityTx turns an observed name into a
	// series, so a shelf rearranged only in the database is rearranged
	// back by the next pass that observes the old name. Both operations
	// therefore write a binding — what an observed name means, here or
	// everywhere — and the resolver reads it first.
	//
	// Both are shared and admin-written. A merge states the library's
	// shape, not one reader's view of it, and it is the only version of
	// the operation a future Calibre write-back could ever act on.
	// -----------------------------------------------------------------

	// MergeSeries folds one series into another, in one transaction:
	// memberships and claims are repointed, a global binding keeps the
	// absorbed name resolving to the survivor, and the absorbed row is
	// deleted. Positions are left alone — inventing an order across two
	// shelves is a guess, and ReorderSeries already exists.
	//
	// Merging a series into itself is ErrInvalidInput; either series
	// missing is ErrNotFound, which is also how merging into a series
	// that has itself been absorbed is refused.
	MergeSeries(ctx context.Context, userID, seriesID, intoID string, at time.Time) (string, error)
	// SplitSeriesFolder takes one folder's books off a shelf onto a new
	// series of its own and binds that folder's observed names to it, so
	// the next pass over the folder agrees. It returns the new series id.
	//
	// Splitting a shelf every one of whose books came from that folder
	// is ErrInvalidInput: that is a rename. Splitting off a folder with
	// no books on the shelf is ErrNotFound. A name another series
	// already holds is ErrConflict.
	SplitSeriesFolder(ctx context.Context, userID, seriesID, folderID, name string, at time.Time) (string, error)
	// SeriesBindings lists the names that fold into one series, so a
	// shelf can show what it absorbed and offer to undo it.
	SeriesBindings(ctx context.Context, seriesID string) ([]SeriesBinding, error)
	// DeleteSeriesBinding removes one binding. The next pass observing
	// that name resolves it afresh, which is how a merge is undone and
	// how a split is put back.
	DeleteSeriesBinding(ctx context.Context, bindingID string) error
	// SeriesFolders names the folders whose books are on one shelf, most
	// books first, so a page can offer a split only where there is
	// something to split and can say how much would move.
	SeriesFolders(ctx context.Context, seriesID string) ([]SeriesFolderCount, error)

	// -----------------------------------------------------------------
	// The bridge to per-user reading state.
	// -----------------------------------------------------------------

	// ResolveCatalogBookWork joins one catalog book to one of the
	// caller's own works and records the mapping, in one transaction.
	// The catalog is shared; this mapping never is. A low-confidence or
	// conflicting resolution links nothing.
	ResolveCatalogBookWork(ctx context.Context, userID, bookID string, proposed Work, editions []Edition, ids []Identifier, confirmed bool, at time.Time) (WorkResolution, error)
	// UserBookWork reads the caller's own link for one book.
	UserBookWork(ctx context.Context, userID, bookID string) (UserBookWork, error)
	// WorkBookIDs lists the caller's books mapped to one work.
	WorkBookIDs(ctx context.Context, userID, workID string) ([]string, error)
	// WorkBookLinks returns one entry per mapped work for this account.
	// The lowest active book ID visible through a folder grant wins.
	// Presence alone blocks deletion (ADR-0024), even when the entry
	// reveals no book because all copies are missing or hidden.
	WorkBookLinks(ctx context.Context, userID string) (map[string]WorkBookLink, error)

	// Works / editions / aliases.
	// ResolveWork atomically resolves identifiers ordered strongest-first,
	// creates the proposed work when none match, and promotes missing aliases
	// only for a high-confidence result.
	ResolveWork(ctx context.Context, userID string, proposed Work, editions []Edition, ids []Identifier, confirmed bool) (WorkResolution, error)
	// ResolveAliases reports the current alias graph without mutation.
	ResolveAliases(ctx context.Context, userID string, ids []Identifier) (map[string]string, error)
	CreateWork(ctx context.Context, w Work, e *Edition, ids []Identifier) error
	AddAliases(ctx context.Context, userID, workID string, ids []Identifier) error
	ClearPending(ctx context.Context, userID, workID string) error
	WorkByID(ctx context.Context, userID, workID string) (Work, error)
	WorkSummaryByID(ctx context.Context, userID, workID string) (WorkSummary, error)
	ListWorks(ctx context.Context, userID string) ([]WorkSummary, error)
	SplitWork(ctx context.Context, userID, workID, editionSHA string, aliasValues []Identifier, newWork Work) error
	MergeWorks(ctx context.Context, userID, fromWorkID, intoWorkID string) error
	// DeleteWork removes one of the caller's works and everything that
	// hangs off it — ops, sessions, rollups, editions, aliases and the
	// book mapping — in one transaction. It is the reader's own
	// decision to forget a book, and the deliberate exception to the
	// append-only rule (ADR-0024); it is not a way to edit history,
	// because the unit is the whole work or nothing.
	//
	// Only a work no book on this server backs can be deleted:
	// ErrInvalidInput when a mapping still names a catalog book, so
	// that a file this server currently holds — or holds and cannot
	// find today — never loses its reading state by a click. It returns
	// ErrNotFound when the work is not this user's.
	DeleteWork(ctx context.Context, userID, workID string) error

	// User settings.
	UpdateUserSettings(ctx context.Context, userID string, settings UserSettings) error

	// Device settings: each device's own key set, never readable by
	// another device of the same account (ADR-0050).
	GetDeviceSettings(ctx context.Context, userID, deviceID string) ([]DeviceSetting, error)
	// PutDeviceSettings upserts each pair, keeping whichever side carries
	// the newer UpdatedAt. A pair whose timestamp is not newer than the
	// stored one is dropped, so a caller must read the result back
	// rather than assume its write landed. maxPerDevice bounds the
	// device's whole key set and is checked inside the transaction,
	// which is the only place the count cannot race; exceeding it
	// returns ErrQuotaExceeded and writes nothing.
	PutDeviceSettings(ctx context.Context, userID, deviceID string, settings []DeviceSetting, maxPerDevice int) error
	// SetUserPassword writes the argon2id hash and revokes the
	// account's auth sessions — web and login both — in one
	// transaction, so there is no moment where the password has changed
	// and a session opened with the old one still works. keepSessionID
	// spares one session: the self-service form passes the caller's own
	// so that changing your password does not sign you out of the tab
	// you did it in, and an administrator's reset passes "" so that
	// nothing survives.
	SetUserPassword(ctx context.Context, userID, argon2Hash, keepSessionID string) error
	// RevokeAllUserCredentials revokes, in one transaction, every way
	// the account can authenticate: API tokens, kosync device slots,
	// koplugin capabilities, auth sessions, OAuth grants and the
	// unspent authorization codes that would mint a new one, and
	// unredeemed pairing codes. The codes are the reason this is one
	// method rather than a handful of calls — a code left behind mints a
	// fresh credential minutes after the operator was told everything
	// was gone.
	RevokeAllUserCredentials(ctx context.Context, userID string, at time.Time) error

	// OAuth (ADR-0069). The assistant endpoint's credentials live in
	// their own tables, so no lookup over tokens can ever accept one.
	CreateOAuthClient(ctx context.Context, c OAuthClient) error
	OAuthClient(ctx context.Context, id string) (OAuthClient, error)
	ListOAuthClients(ctx context.Context) ([]OAuthClient, error)
	// DeleteOAuthClient removes a client and, by cascade, every grant
	// and token issued to it.
	DeleteOAuthClient(ctx context.Context, id string) error
	CreateOAuthCode(ctx context.Context, c OAuthCode, sessionID string) error
	// ExchangeOAuthCode spends an authorization code and stores the
	// grant, its first access and refresh tokens and the code's
	// back-reference to it, all in one transaction. An unknown, expired
	// or non-matching code is ErrNotFound and writes nothing. A code
	// already spent is ErrConflict, and the grant it produced is
	// revoked in that same transaction (RFC 9700 §4.5: a replayed code
	// means it leaked). One transaction is the point: split in two, a
	// replay in the gap revokes nothing while the original exchange
	// still gets a live grant.
	ExchangeOAuthCode(ctx context.Context, r OAuthCodeRedemption, now time.Time) (OAuthGrant, error)
	// OAuthAccess resolves a live access token. A token that is
	// expired, revoked through its grant, or held by a disabled account
	// is ErrNotFound.
	OAuthAccess(ctx context.Context, sha256 string, now time.Time) (OAuthAccess, error)
	// RotateOAuthRefresh spends a refresh token issued to clientID and resource and
	// stores its replacements. A refresh token presented twice is
	// ErrConflict and revokes the whole grant; anything else that is not
	// a live refresh token for that client and resource is ErrNotFound.
	RotateOAuthRefresh(ctx context.Context, sha256, clientID, resource string, now time.Time, tokens []OAuthToken) (OAuthGrant, error)
	// TouchOAuthGrant records use, at most once per OAuthTouchInterval.
	TouchOAuthGrant(ctx context.Context, grantID string, at time.Time) error
	// ListOAuthGrants lists one account's grants, or every grant when
	// userID is empty (admin).
	ListOAuthGrants(ctx context.Context, userID string) ([]OAuthGrant, error)
	// RevokeOAuthGrant revokes a grant. A non-empty userID bounds it to
	// that account's own grants.
	RevokeOAuthGrant(ctx context.Context, userID, grantID string, at time.Time) error

	// Invites (admin).
	CreateInvite(ctx context.Context, inv Invite) error
	ListInvites(ctx context.Context, userID string) ([]Invite, error)
	RevokeInvite(ctx context.Context, userID, inviteID string) error
	RedeemInvite(ctx context.Context, codeSHA256 string, at time.Time) (Invite, error)

	// Device credentials (list/revoke for the UI).
	ListKosyncDevices(ctx context.Context, userID string) ([]KosyncDevice, error)
	RevokeKosyncDevice(ctx context.Context, userID, slot string) error
	ListKopluginDevices(ctx context.Context, userID string) ([]KopluginDevice, error)
	RevokeKopluginDevice(ctx context.Context, userID, id string) error

	// Ops.
	AppendOps(ctx context.Context, userID, deviceID string, ops []Op) ([]OpResult, error)
	Changes(ctx context.Context, userID string, since int64, limit int) (ChangesPage, error)
	Positions(ctx context.Context, userID, workID string, limit int) ([]Op, error)
	PositionSnapshot(ctx context.Context, userID, workID string, limit int) (PositionSnapshot, error)
	// WorkReadings returns, per work, the newest status act and the
	// newest position — the two facts the resolution rule needs
	// (ADR-0066), read in one transaction so they cannot disagree.
	// Work ids that are not this user's are simply absent from the
	// map. An empty workIDs reads every work of the account.
	WorkReadings(ctx context.Context, userID string, workIDs []string) (map[string]WorkReading, error)
	PendingInferenceOps(ctx context.Context, userID string) ([]Op, error)
	HeadsFor(ctx context.Context, userID string) (Heads, error)
	CompactionHorizon(ctx context.Context, userID string) (int64, error)
	Compact(ctx context.Context, userID string, olderThan time.Time) (newHorizon int64, err error)
	// ForgetFurthest raises the work's furthest floor to uptoSeq, clamped
	// to the newest op the work holds, and returns the resulting floor
	// (ADR-0054). The floor never falls and the op log is not touched.
	// A work that is not the user's is ErrNotFound; a negative uptoSeq
	// is ErrInvalidInput.
	ForgetFurthest(ctx context.Context, userID, workID string, uptoSeq int64) (floor int64, err error)

	// Annotations (ADR-0028): mutable per-user reading state, never
	// part of the op log. Every accepted write — create, edit,
	// tombstone — stamps the record with the next value of a per-user
	// annotation counter (a second counter beside the op one, never
	// shared with it). Concurrency is compare-and-set on rev; a stale
	// write is a conflict carrying the server's current copy.
	//
	// PushAnnotations is never atomic: one result per item, one bad
	// item fails alone. maxLivePerWork is the per-work live-record cap,
	// enforced inside the write transaction where two concurrent
	// creates cannot both squeeze under it.
	PushAnnotations(ctx context.Context, userID, deviceID string, items []AnnotationWrite, maxLivePerWork int) ([]AnnotationResult, error)
	// AnnotationChanges returns records (tombstones included) with
	// seq > since, in seq order, plus has_more and the high-water mark.
	AnnotationChanges(ctx context.Context, userID string, since int64, limit int, workIDs ...string) (AnnotationChangesPage, error)
	// WorkAnnotations is the live set for one work, ordered by
	// progression then client_ts.
	WorkAnnotations(ctx context.Context, userID, workID string) ([]Annotation, error)
	// DeleteAnnotation writes the tombstone iff rev matches; a stale
	// rev is a conflict with the server copy, and deleting a tombstone
	// is a duplicate (already accepted). The tombstone keeps nothing
	// but identity, rev, seq and when.
	DeleteAnnotation(ctx context.Context, userID, id string, rev int64) (AnnotationResult, error)
	// SweepAnnotationTombstones removes tombstones deleted before the
	// cutoff. After the sweep the id is simply unknown: a device
	// offline longer than the window that pushes it again creates a
	// new record, rev starting over at 1.
	SweepAnnotationTombstones(ctx context.Context, userID string, olderThan time.Time) (int64, error)

	// Vocabulary Builder (ADR-0068): per-user words and their review
	// progresses. Both feeds share one per-user vocabulary seq counter,
	// beside the op and annotation counters. A word delete tombstones
	// the word and, in the same transaction, tombstones every live
	// review for it with fresh seqs, so a synced device observes both.
	// A review pins the word generation it was written against; a
	// resurrection bumps the generation and makes older reviews stale.
	//
	// PushVocabularyWords and PushVocabularyReviews are never atomic:
	// one result per item, one bad item fails alone. maxLiveWords caps
	// the account's live words, enforced inside the write transaction.
	PushVocabularyWords(ctx context.Context, userID, deviceID string, items []VocabularyWordWrite, maxLiveWords int) ([]VocabularyWordResult, error)
	PushVocabularyReviews(ctx context.Context, userID, deviceID string, items []VocabularyReviewWrite) ([]VocabularyReviewResult, error)
	// VocabularyWord returns one word including a deletion tombstone, if any.
	VocabularyWord(ctx context.Context, userID, language, normalized string) (VocabularyWord, bool, error)

	// VocabularyChanges returns words and reviews with seq > since, in
	// seq order, tombstones included. When maxBytes > 0 the page also
	// stops at a byte budget, always emitting at least one item.
	VocabularyChanges(ctx context.Context, userID string, since int64, limit int, maxBytes int) (VocabularyChangesPage, error)

	// Work translations (ADR-0052): the per-user, per-work sentence
	// translation cache. Keys are opaque client content hashes; the
	// sentence itself never reaches the server.
	//
	// PushWorkTranslations applies one batch atomically: a row is
	// inserted if absent and updated — translation, device_id and
	// updated_at, all server-stamped — only when the text differs, so
	// an identical push is a byte-level no-op and pullers never
	// re-download what they already hold. Last write wins; there is no
	// conflict. A work the user does not have is an UnknownWork item
	// error decided inside the transaction, like an op's. Over the
	// per-user byte budget, the oldest-updated rows are evicted first,
	// in the same transaction.
	PushWorkTranslations(ctx context.Context, userID, workID, deviceID string, items []WorkTranslationWrite, budgetBytes int64) error
	TranslationHeads(ctx context.Context, userID string, workIDs ...string) (map[string]string, error)
	// PullWorkTranslations returns one page of a work's rows ordered by
	// (updated_at, key), strictly after the cursor, with the cursor of
	// the last row returned and whether more remain. A work the user
	// does not have is ErrNotFound.
	PullWorkTranslations(ctx context.Context, userID, workID, after string, limit int) (WorkTranslationPage, error)
	// DeleteWorkTranslations drops every cached translation of one work
	// and reports how many rows went. Deleting an empty cache is not an
	// error, so a retried clear is answered the same way; a work the
	// user does not have is ErrNotFound. A device that already pulled
	// the rows keeps them: the account stops serving them, nothing
	// more (ADR-0054).
	DeleteWorkTranslations(ctx context.Context, userID, workID string) (int64, error)
	// DeleteAllWorkTranslations drops the user's whole translation
	// cache, every work at once, and reports how many rows went.
	DeleteAllWorkTranslations(ctx context.Context, userID string) (int64, error)

	// Sessions.
	AppendSessions(ctx context.Context, userID string, ss []Session) error
	AppendInferredSession(ctx context.Context, userID string, group InferredSessionGroup) error
	SessionsInRange(ctx context.Context, userID string, from, to time.Time) ([]Session, error)
	SessionsForWork(ctx context.Context, userID, workID string, limit int) ([]Session, error)
	CurrentSessionsForWork(ctx context.Context, userID, workID string, limit int) ([]Session, error)
	WorkIDsWithInsights(ctx context.Context, userID string) ([]string, error)
	EditionBySHA(ctx context.Context, userID, sha256 string) (Edition, error)
	// EditionsBySHA returns the named editions, keyed by SHA256. The
	// rollup only ever looks an edition up by a session's EditionSHA, so
	// this asks for exactly those rather than every edition of a work.
	EditionsBySHA(ctx context.Context, userID string, sha256s []string) (map[string]Edition, error)
	StatisticsSnapshot(ctx context.Context, userID string, candidateIDs []string) (StatsSnapshot, error)

	// Session rollups (retention). SessionsEndedBefore feeds the rollup
	// job; ApplyRollups additively upserts daily aggregates and deletes
	// the rolled-up raw sessions in one transaction (supersession rows
	// cascade). Day bounds are inclusive YYYY-MM-DD strings.
	//
	// SessionsEndedBefore returns the oldest sessions first, ordered by
	// (started_at, session_id) so that a limited read is a stable page
	// rather than an arbitrary one when sittings share a timestamp. A
	// limit of zero or less returns every eligible session.
	SessionsEndedBefore(ctx context.Context, userID string, before time.Time, limit int) ([]Session, error)
	ApplyRollups(ctx context.Context, userID string, rollups []SessionRollup, deleteSessions []Session) error
	RollupsInRange(ctx context.Context, userID, fromDay, toDay string) ([]SessionRollup, error)
	RollupsForWork(ctx context.Context, userID, workID string) ([]SessionRollup, error)

	// ReadingLanguage returns the reader's preferred rendition, or an empty
	// string when none was chosen. Both operations require a folder grant.
	ReadingLanguage(ctx context.Context, userID, bookID string) (string, error)
	SetReadingLanguage(ctx context.Context, userID, bookID, language string) error

	// NarrateToken returns the token a liseur-narrate server gave
	// this instance when it paired, keyed by the server's base URL, or
	// ErrNotFound. PutNarrateToken replaces it.
	NarrateToken(ctx context.Context, url string) (string, error)
	PutNarrateToken(ctx context.Context, url, token string) error

	// Spotify audiobook connection and per-book pairings (per-user).
	// SpotifyBookLink and PutSpotifyBookLink enforce the reader's folder
	// grant on the catalog book.
	SpotifyToken(ctx context.Context, userID string) (SpotifyToken, error)
	PutSpotifyToken(ctx context.Context, tok SpotifyToken) error
	// RotateSpotifyToken replaces the stored refresh-token ciphertext
	// with next in one atomic update that applies only while the row
	// still holds old. It never inserts: it reports false, changing
	// nothing, when the row is missing or holds another value.
	RotateSpotifyToken(ctx context.Context, userID string, old, next []byte, at time.Time) (bool, error)
	DeleteSpotifyToken(ctx context.Context, userID string) error
	SpotifyBookLink(ctx context.Context, userID, bookID string) (SpotifyBookLink, error)
	PutSpotifyBookLink(ctx context.Context, link SpotifyBookLink) error
	SpotifyPairs(ctx context.Context, userID string) ([]SpotifyBookLink, error)
	// ListSpotifyBooks lists the reader's linked editions in folders they can still access.
	ListSpotifyBooks(ctx context.Context, userID string) ([]SpotifyBook, error)
	SaveSpotifyState(ctx context.Context, link SpotifyBookLink, sha, state string, op *Op, expectedSeq int64) error
	DeleteSpotifyBookLink(ctx context.Context, userID, bookID string) error

	// Housekeep deletes expired auth debris: expired pairing codes,
	// expired or revoked auth sessions, and tokens expired/revoked more
	// than TokenPurgeGrace ago, and the settings of any device left
	// with no token at all. Global (all users) by design, like
	// UserIDs: it runs from the background maintenance loop.
	Housekeep(ctx context.Context, now time.Time) error

	// Auth sessions (login credentials and web sessions).
	CreateAuthSession(ctx context.Context, a AuthSession) error
	AuthSessionByHash(ctx context.Context, sha256 string) (AuthSession, error)
	RevokeAuthSession(ctx context.Context, userID, id string) error
	// RevokeUserSessions permanently ends all web and login sessions for
	// one account without touching its password or device credentials.
	RevokeUserSessions(ctx context.Context, userID string) error
	// ExtendAuthSession pushes a live session's expiry out to
	// expiresAt, which is how a web session in regular use stays signed
	// in without ever being reissued. It only updates a row whose
	// current expiry is before renewBefore, making the renewal throttle
	// atomic. It refuses a session that is revoked or already lapsed at
	// now: a request racing a sign-out must not bring the session back.
	// Neither case is an error the caller can act on, so both are
	// ErrNotFound.
	ExtendAuthSession(ctx context.Context, userID, id string, expiresAt, renewBefore, now time.Time) error

	// kosync pairing codes and device credentials.
	CreatePairingCode(ctx context.Context, p PairingCode) error
	RedeemPairingCode(ctx context.Context, codeSHA256 string, at time.Time) (PairingCode, error)
	CreateKosyncDevice(ctx context.Context, d KosyncDevice) error
	// PairKosyncDevice redeems a pairing code and binds a device slot to
	// the code's account in one transaction: a code is spent only when
	// the slot is bound. d.UserID is ignored and taken from the code; the
	// returned device carries it. ErrNotFound is an unknown code,
	// ErrConflict a used or expired one, ErrSlotTaken an occupied slot.
	PairKosyncDevice(ctx context.Context, codeSHA256 string, d KosyncDevice, at time.Time) (KosyncDevice, error)
	KosyncDeviceByKey(ctx context.Context, keySHA256 string) (KosyncDevice, error)
	// A zero at captures activation under the work-graph lock.
	EnableKosyncStatistics(ctx context.Context, userID, slot string, at time.Time) (time.Time, error)
	AppendKosyncSession(ctx context.Context, userID, slot, document, eventID, payloadHash string, session Session) (string, error)
	AppendKosyncOp(ctx context.Context, userID, partialMD5, deviceID string, op Op) (OpResult, error)
	CreateKopluginDevice(ctx context.Context, d KopluginDevice) error
	KopluginDeviceByToken(ctx context.Context, tokenSHA256 string) (KopluginDevice, error)
	UpsertKopluginSession(ctx context.Context, userID string, ses Session) (status string, err error)
	UpsertKopluginSessionByAlias(ctx context.Context, userID, partialMD5 string, ses Session) (status string, err error)
	CreatePendingWork(ctx context.Context, userID string, partialMD5 string) (workID string, created bool, err error)
	WorkIDByAlias(ctx context.Context, userID, kind, value string) (string, error)

	// Mirroring reading to a peer that speaks KOReader (ADR-0047).
	//
	// MirrorCandidates is the bounded set of works a mirror could
	// exchange for one account: those carrying a KOReader fingerprint
	// and touched since the given moment, newest first, each with the
	// newest op for the work. A work with no fingerprint has no join
	// key and is not a candidate; a work outside the window is the
	// price of not asking the peer about an entire library every few
	// minutes.
	MirrorCandidates(ctx context.Context, userID string, since time.Time, limit int) ([]MirrorCandidate, error)
	// MirrorCursors is everything remembered about one peer, keyed by
	// work id. Losing it costs one redundant exchange per book.
	MirrorCursors(ctx context.Context, userID, peer string) (map[string]MirrorCursor, error)
	PutMirrorCursor(ctx context.Context, userID, peer string, c MirrorCursor) error

	// Audiobookshelf links (ADR-0055): which audiobook on one
	// Audiobookshelf server is which of the reader's works. A link is
	// unique on both sides per peer, whatever its state.
	//
	// HasActiveAudiobookLink is a discovery hint across peers. Playback
	// must still verify the current peer, recording and transcript.
	HasActiveAudiobookLink(ctx context.Context, userID, bookID string) (bool, error)
	// AudiobookLinks lists one peer's links for the account.
	AudiobookLinks(ctx context.Context, userID, peer string) ([]AudiobookLink, error)
	// AudiobookLinkHeaders omits mapping data. An empty bookID lists the peer.
	AudiobookLinkHeaders(ctx context.Context, userID, peer, bookID string) ([]AudiobookLink, error)
	// AudiobookLinkByItem reads one current link including its transcript.
	AudiobookLinkByItem(ctx context.Context, userID, peer, itemID string) (AudiobookLink, error)
	// AudiobookLinksForBook restricts the peer query to a single book so
	// a range read never loads unrelated transcripts.
	AudiobookLinksForBook(ctx context.Context, userID, peer, bookID string) ([]AudiobookLink, error)
	// CreateAudiobookLink inserts a link and clears any rejection of
	// that exact pair. ErrConflict when either the work or the item is
	// already linked for this peer; ErrNotFound when the work is gone.
	CreateAudiobookLink(ctx context.Context, userID string, l AudiobookLink) error
	// UpdateAudiobookLink requires the observed generation and replaces it
	// on success. It never writes sync cursors. A stale generation conflicts.
	UpdateAudiobookLink(ctx context.Context, userID string, l AudiobookLink) error
	// AdjustAudiobookMapping rotates the generation and preserves the sync cursors.
	AdjustAudiobookMapping(ctx context.Context, userID string, l AudiobookLink) error
	UpdateAudiobookCursor(ctx context.Context, userID string, l AudiobookLink) error
	// DeleteAudiobookLink removes one link. With reject set it also
	// records the pair as one automatic matching must never propose
	// again, in the same transaction.
	DeleteAudiobookLink(ctx context.Context, userID, peer, itemID, generation string, reject bool) error
	// ReplaceAudiobookLink deletes one link by generation and inserts its
	// replacement in the same transaction, so a replacement that fails
	// leaves the old link and its rejections untouched.
	// ErrConflict when the observed link is gone or the replacement
	// collides; ErrNotFound when the replacement's work is gone.
	ReplaceAudiobookLink(ctx context.Context, userID, peer, oldItemID, oldGeneration string, l AudiobookLink, rejectOld bool) error
	// AudiobookRejections lists the pairs automatic matching skips.
	AudiobookRejections(ctx context.Context, userID, peer string) ([]AudiobookRejection, error)
	// AppendAudiobookSession records one revision of one listening
	// session, ordered by the server's own updatedAt rather than by
	// arrival: an older revision never becomes the current one. The
	// first revision of a source key is attributed as given; every later
	// one inherits work, edition and device from the current row, so a
	// session never moves between works by being updated. Returns
	// "inserted", "superseded", "duplicate" (that revision is already
	// recorded), "stale" (older than the current one) or "conflict"
	// (same id or remote timestamp, different content; the current one stays).
	// "deleted" means an import record remains after its work was deleted.
	AppendAudiobookSession(ctx context.Context, userID string, ses Session, remoteUpdatedAt time.Time, mapping []byte) (string, error)
	AudiobookSessionImport(ctx context.Context, userID, sourceKey string) (AudiobookSessionImport, error)
	AudiobookSessionImported(ctx context.Context, userID, sourceKey, sessionID string) (bool, error)
	// CurrentSourceSession reads the current revision of one source key.
	// ErrNotFound when nothing was ever recorded under it.
	CurrentSourceSession(ctx context.Context, userID, sourceKey string) (Session, error)

	// Watched-folder audiobooks (ADR-0057).
	AudiobooksInFolder(ctx context.Context, folderID string) ([]KnownAudiobook, error)
	ReconcileFolderAudiobooks(ctx context.Context, folderID string, observed []ObservedAudiobook, complete bool, at time.Time) (ReconcileResult, error)
	CatalogAudiobookByID(ctx context.Context, viewerID, audiobookID string) (CatalogAudiobook, error)
	ActiveCatalogAudiobooks(ctx context.Context) ([]CatalogAudiobook, error)
	BookAudiobookByBookID(ctx context.Context, viewerID, bookID string) (BookAudiobook, CatalogAudiobook, error)
	// BookAudiobookHeader checks the same grants but omits the alignment JSON.
	BookAudiobookHeader(ctx context.Context, viewerID, bookID string) (BookAudiobook, CatalogAudiobook, error)
	ListBookAudiobooks(ctx context.Context) ([]BookAudiobook, error)
	SetBookAudiobookTranscript(ctx context.Context, userID string, admin bool, link BookAudiobook, mapping []byte, at time.Time) error
	UpsertBookAudiobook(ctx context.Context, link BookAudiobook, at time.Time) error
	DeleteBookAudiobook(ctx context.Context, bookID string) error
	// CatalogAudiobookByDigest finds an active audiobook by content
	// digest, oldest first; ErrNotFound when none is visible.
	CatalogAudiobookByDigest(ctx context.Context, viewerID, sha string) (CatalogAudiobook, error)
	// RecordingBookIDs includes unaligned recordings and, when enabled,
	// the reader's Audiobookshelf links for the current edition.
	RecordingBookIDs(ctx context.Context, viewerID string, bookIDs []string, includeShelf bool) (map[string]bool, error)
	// PlayableAudiobookBookIDs answers which of bookIDs this viewer can
	// listen to: an active alignment whose digests still hold, with a
	// grant on both the book's and the audiobook's folders.
	PlayableAudiobookBookIDs(ctx context.Context, viewerID string, bookIDs []string, singleFileOnly bool) (map[string]bool, error)
	// ListAudiobookCatalogBooks pages a folder's books like
	// ListCatalogBooks (ascending) or ListRecentCatalogBooks, keeping
	// only those PlayableAudiobookBookIDs would answer for.
	ListAudiobookCatalogBooks(ctx context.Context, viewerID, folderID string, cursor *CatalogBookCursor, limit int, ascending bool) ([]CatalogBook, error)
	// ListTranscribedCatalogBooks pages books with saved transcripts. An
	// empty folder means every granted folder. Audiobookshelf mappings
	// belong to viewerID and are included only when includeShelf is true.
	ListTranscribedCatalogBooks(ctx context.Context, viewerID, folderID string, cursor *CatalogBookCursor, limit int, ascending, includeShelf bool) ([]CatalogBook, error)
}

// AudiobookTrack is a private file snapshot in playback order. Only
// chapter times and titles are exposed to clients.
type AudiobookTrack struct {
	Name     string
	Size     int64
	MTime    time.Time
	SHA256   string
	Duration float64
}

// CatalogAudiobook is a single M4B or a directory of audio tracks.
type CatalogAudiobook struct {
	TracksJSON      []byte
	ID              string
	FolderID        string
	Status          BookStatus
	RelativePath    string
	CalibreID       *int64
	SizeBytes       int64
	MTime           time.Time
	ContentSHA256   string
	CueMTime        *time.Time
	CueSizeBytes    int64
	Title           string
	AuthorsJSON     []byte
	NarratorsJSON   []byte
	SeriesName      string
	ASIN            string
	ISBN            string
	DurationSeconds float64
	ChaptersJSON    []byte
	CreatedAt       time.Time
	UpdatedAt       time.Time
	SeenAt          *time.Time
	AbsentAt        *time.Time
}

// Split reports whether the recording is stored as individual tracks.
func (a CatalogAudiobook) Split() bool { return len(a.TracksJSON) > 0 && string(a.TracksJSON) != "[]" }

// KnownAudiobook is what ReconcileFolderAudiobooks's caller has on record
// for one audiobook in a folder.
type KnownAudiobook struct {
	TracksJSON    []byte
	ID            string
	Status        BookStatus
	RelativePath  string
	CalibreID     *int64
	SizeBytes     int64
	MTime         time.Time
	ContentSHA256 string
	CueMTime      *time.Time
	CueSizeBytes  int64
}

// ObservedAudiobook is one recording a watched-folder pass observed.
type ObservedAudiobook struct {
	TracksJSON      []byte
	RelativePath    string
	CalibreID       *int64
	SizeBytes       int64
	MTime           time.Time
	ContentSHA256   string
	CueMTime        *time.Time
	CueSizeBytes    int64
	Title           string
	AuthorsJSON     []byte
	NarratorsJSON   []byte
	SeriesName      string
	ASIN            string
	ISBN            string
	DurationSeconds float64
	ChaptersJSON    []byte
	Replaces        bool
	Unchanged       bool
	Unservable      bool
}

// BookAudiobookState is the alignment state of a catalog book's paired audiobook.
type BookAudiobookState string

const (
	BookAudiobookActive   BookAudiobookState = "active"
	BookAudiobookUnmapped BookAudiobookState = "unmapped"
)

// BookAudiobook is the catalog-level alignment between a book in `books`
// and an audiobook in `catalog_audiobooks`.
type BookAudiobook struct {
	BookID       string
	AudiobookID  string
	EditionSHA   string
	AudiobookSHA string
	Source       string
	State        BookAudiobookState
	MappingKey   string
	MappingJSON  []byte
	UpdatedAt    time.Time
}

// AudiobookLinkState is where a link stands. Only an active link
// exchanges positions or imports sessions.
type AudiobookLinkState string

const (
	AudiobookLinkActive AudiobookLinkState = "active"
	// AudiobookLinkNeedsMapping is a link whose chapters could not be
	// aligned with full confidence, or whose alignment changed since it
	// was last confirmed. Nothing crosses until a reader confirms it.
	AudiobookLinkNeedsMapping AudiobookLinkState = "needs_mapping"
	// AudiobookLinkSuspended is a link whose book is no longer visible
	// to the account or no longer servable. It still reserves both
	// sides and comes back by itself when the book does.
	AudiobookLinkSuspended AudiobookLinkState = "suspended"
)

// AudiobookLink joins one Audiobookshelf library item to one work, for
// one peer. Its mapping and confirmation belong to that link.
type AudiobookLink struct {
	PeerIdentity string
	Generation   string
	ItemID       string
	WorkID       string
	// BookID is the catalog book the mapping was computed from. It is
	// not a foreign key: a replaced or deleted book suspends the link
	// rather than taking it away.
	BookID     string
	EditionSHA string
	// Source is "auto" or "manual". Automatic matching never touches a
	// manual link.
	Source string
	State  AudiobookLinkState
	// ConfirmedLinear is the reader's word that the audiobook covers the
	// whole book, so a whole-book linear mapping may stand in for
	// chapters that could not be aligned.
	ConfirmedLinear bool
	// Mapping is the alignment, opaque to the store. MappingKey names
	// the book bytes and the chapter list it was computed from, so a
	// change on either side is noticed.
	Mapping    []byte
	MappingKey string
	// These inputs to the download revision stay fixed for the life of
	// the link, even when a new transcript rotates Generation.
	RecordingGeneration string
	RecordingMappingKey string
	// PushedSeq is the newest local op already exchanged; PushedMark is
	// what was last written to the peer, to recognise it coming back.
	PushedSeq  int64
	PushedMark string
	// RemoteUpdatedMs is the peer's lastUpdate on the last remote
	// position this side has accounted for.
	RemoteUpdatedMs int64
	// SessionsWatermarkMs is the newest listening-session updatedAt
	// whose whole history below has been imported.
	SessionsWatermarkMs int64
	LastError           string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type AudiobookSessionImport struct {
	MappingKey      string
	Mapping         []byte
	FirstImportedAt time.Time
}

// AudiobookRejection is a pair automatic matching must not propose.
type AudiobookRejection struct {
	WorkID string
	ItemID string
}

// MirrorCandidate is one work a mirror may exchange with a peer: the
// join key both servers compute from the same bytes, and where this
// server currently thinks the reader is.
type MirrorCandidate struct {
	WorkID   string
	Document string // the KOReader fingerprint, lowercase hex
	Latest   Op
	// What the catalog knows about the one active book carrying this
	// fingerprint, when there is one. A peer that is not joined on the
	// fingerprint has to find the book by some other means, and these
	// are the only facts about it that two servers indexing the same
	// disk can be expected to agree on. All of them are empty when no
	// catalog book holds the fingerprint, which is an ordinary state:
	// a work can carry one because a KOReader device said so.
	//
	// RootPath is here for the same reason and stays here: it is a
	// filesystem oracle, it is used to confirm a peer's own path
	// against ours, and it reaches no response.
	Title        string
	RelativePath string
	SizeBytes    int64
	RootPath     string
}

// MirrorCursor is what a mirror remembers about one work and one peer.
// It is bookkeeping about a conversation rather than reading, so it is
// never consulted for anything a reader can see and is safe to lose.
type MirrorCursor struct {
	WorkID   string
	Document string
	// PushedSeq is the local op sequence last sent to the peer. The op
	// log is append-only and seq is never renumbered, so this is a
	// watermark rather than a guess.
	PushedSeq int64
	PushedAt  *time.Time
	// PeerIdentity is which peer the three fields above describe. A
	// mirror is keyed by the name an operator chose, and that name
	// outlives a change of URL or account, so what the peer calls a
	// book is only meaningful alongside a note of which peer said so.
	// A protocol that caches nothing leaves it empty.
	PeerIdentity string
	// PushedMark is the content of the last position sent, for a peer
	// whose replies carry no device id of ours — one that has none, or
	// one reached by a route that restamps the write and drops it.
	// Comparing it to what comes back is how such a peer's echo is
	// recognised (ADR-0048). A protocol that names devices may leave
	// it empty.
	PushedMark string
	// RemoteTS is the peer's timestamp on the last position from it
	// this side has accounted for, in unix seconds, which is the
	// resolution kosync carries. It moves when that position is taken
	// or answered with one of our own, never on a failure.
	RemoteTS    int64
	PulledAt    *time.Time
	LastError   string
	LastErrorAt *time.Time
	// RemoteFileID is what the peer calls this book, for a protocol
	// that is not joined on the document fingerprint and has to look
	// it up. RemoteCheckedAt dates that lookup, including one that
	// found nothing, so a book the peer does not hold is searched for
	// occasionally rather than on every pass.
	RemoteFileID    string
	RemoteCheckedAt *time.Time
}

// KopluginDevice is a capability-URL credential for the KOReader
// statistics plugin adapter. Upload-only; the request's device_id is
// derived from this row.
type KopluginDevice struct {
	ID          string
	UserID      string
	TokenSHA256 string
	Label       string
	DeviceID    string
	CreatedAt   time.Time
	RevokedAt   *time.Time
}

// PairingCode is a one-time code used to bind a kosync device slot.
// Stored hashed; expires; redeemed atomically single-use.
type PairingCode struct {
	ID         string
	UserID     string
	CodeSHA256 string
	ExpiresAt  time.Time
	UsedAt     *time.Time
}

// KosyncDevice is a kosync device credential slot.
type KosyncDevice struct {
	MeasuredSessionsFrom *time.Time
	UserID               string
	DeviceSlot           string
	KeySHA256            string
	Label                string
	RevokedAt            *time.Time
}

// AuthSession is a short-lived login credential (kind=login) or a web
// UI session (kind=web). Hashed at rest; revocable.
type AuthSession struct {
	ID        string
	UserID    string
	SHA256    string
	Kind      string // "login" | "web"
	CSRFHash  string // sha256 of per-session CSRF token (web only)
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// Identifier is a (kind, value) alias observed in the wild.
type Identifier struct {
	Kind  string
	Value string
}

// CatalogWorkIdentifiers adds the stable catalog source alias while
// preserving the resolver's strongest-first identifier order.
func CatalogWorkIdentifiers(bookID string, ids []Identifier) []Identifier {
	stable := Identifier{Kind: "source", Value: "liseur-sync:" + bookID}
	out := make([]Identifier, 0, len(ids)+1)
	seen := make(map[string]bool, len(ids)+1)
	appendKind := func(kind string) {
		for _, id := range ids {
			key := id.Kind + ":" + id.Value
			if id.Kind == kind && !seen[key] {
				seen[key] = true
				out = append(out, id)
			}
		}
	}
	appendKind("sha256")
	appendKind("partial-md5")
	appendKind("source")
	stableKey := stable.Kind + ":" + stable.Value
	if !seen[stableKey] {
		seen[stableKey] = true
		out = append(out, stable)
	}
	appendKind("dc")
	appendKind("ta")
	for _, id := range ids {
		key := id.Kind + ":" + id.Value
		if !seen[key] {
			seen[key] = true
			out = append(out, id)
		}
	}
	return out
}

// SpotifyToken holds a reader's encrypted Spotify refresh token.
type SpotifyToken struct {
	ClientID        string
	UserID          string
	RefreshTokenEnc []byte
	UpdatedAt       time.Time
}

// SpotifyBookLink pairs one catalog book with a Spotify audiobook for
// one reader. Title and Authors are cached at link time so rendering
// the book page does not need a live Spotify request.
type SpotifyBookLink struct {
	State              string
	UserID             string
	BookID             string
	SpotifyAudiobookID string
	Title              string
	Authors            string
	CreatedAt          time.Time
}

type SpotifyBook struct {
	BookID, WorkID, SHA256            string
	Title, AudioTitle, Authors, State string
}

// WorkSummary is a work plus its current head position for list views.
type WorkSummary struct {
	Work        Work
	Progression *float64 // newest op's progression, nil if none
	LastActive  *time.Time
	Pending     bool
}

// Invite is an admin-generated registration code (stored hashed).
type Invite struct {
	ID         string
	CodeSHA256 string
	CreatedBy  string
	ExpiresAt  time.Time
	UsedBy     *string
	UsedAt     *time.Time
}

// NewID mints an opaque row identifier. Reconciliation is the one place
// the store invents ids rather than being handed them: a pass discovers
// books, so nothing upstream of it knows which are new.
func NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand does not fail on any platform this runs on, and a
		// catalog id that is not unique is a corrupted catalog. There is
		// no sensible partial answer.
		panic("store: crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}

type CatalogChanges struct {
	Epoch    string
	Sequence int64
	Full     bool
	BookIDs  []string
}
