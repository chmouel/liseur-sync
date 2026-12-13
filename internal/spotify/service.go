package spotify

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

// CandidatePreview pairs a Spotify resume candidate with its mapped
// ebook destination (or the reason it could not be mapped).
type CandidatePreview struct {
	Candidate Candidate
	Mapped    *MappedPosition
	MapError  error
}

// SyncPreview is the full preview computed for the "Sync from Spotify"
// UI before the reader confirms updating their ebook position.
type SyncPreview struct {
	AudiobookID   string
	SelectionKind SelectionKind
	Candidates    []CandidatePreview
	SelectedIndex int
	FullNarrative bool
	Linear        bool
	AlignError    error
}

// Service coordinates Spotify OAuth tokens, book pairings, and
// on-demand chapter alignment for the web UI.
type Service struct {
	Store  store.Store
	Client *Client
	Cfg    config.SpotifyConfig
	key    []byte
	// tokenMu serialises credential writes (connect, refresh rotation,
	// disconnect) so a slow refresh cannot resurrect a token a reader
	// just disconnected or overwrite one they just reconnected with.
	tokenMu sync.Mutex
	// refreshLocks holds one mutex per user so concurrent refreshes of
	// the same credential run one after another and the later one reads
	// the token the earlier one rotated to.
	refreshLocks sync.Map // userID -> *sync.Mutex
	pauses       sync.Map // clientID -> *atomic.Int64
	loadBook     func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error)
}

// NewService creates a Spotify Service when cfg is enabled. Returns nil
// when Spotify is disabled.
func NewService(st store.Store, cfg config.SpotifyConfig) (*Service, error) {
	if !cfg.Enabled() {
		return nil, nil
	}
	key, err := cfg.KeyBytes()
	if err != nil {
		return nil, err
	}
	return &Service{
		Store:  st,
		Client: NewClient(cfg.ClientID),
		Cfg:    cfg,
		key:    key,
	}, nil
}

// SetBookLoader overrides EPUB anchor loading for tests.
func (s *Service) SetBookLoader(fn func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error)) {
	s.loadBook = fn
}

// Connected reports whether userID has a stored Spotify refresh token.
func (s *Service) Connected(ctx context.Context, userID string) (bool, error) {
	_, err := s.Store.SpotifyToken(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// SaveRefreshToken encrypts and stores a reader's Spotify refresh token.
func (s *Service) SaveRefreshToken(ctx context.Context, userID, refreshToken string) error {
	return s.Connect(ctx, userID, refreshToken, s.Client.ClientID)
}

func (s *Service) Connect(ctx context.Context, userID, refreshToken, clientID string) error {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	return s.putRefreshToken(ctx, userID, refreshToken, clientID)
}
func (s *Service) putRefreshToken(ctx context.Context, userID, refreshToken, clientID string) error {
	enc, err := EncryptToken(s.key, refreshToken)
	if err != nil {
		return err
	}
	return s.Store.PutSpotifyToken(ctx, store.SpotifyToken{
		UserID:          userID,
		RefreshTokenEnc: enc,
		ClientID:        clientID,
		UpdatedAt:       time.Now().UTC(),
	})
}

// Disconnect removes the reader's stored Spotify credential.
func (s *Service) Disconnect(ctx context.Context, userID string) error {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	return s.Store.DeleteSpotifyToken(ctx, userID)
}

// AccessToken refreshes and returns a short-lived Spotify access token
// for userID. A rotated refresh token is persisted only if the stored
// credential is still the one the refresh started from: a disconnect or
// reconnect that happened while Spotify was answering wins.
func (s *Service) AccessToken(ctx context.Context, userID string) (string, error) {
	access, _, err := s.accessToken(ctx, userID)
	return access, err
}

func (s *Service) clientForID(id string) *Client {
	client := *s.Client
	if id == "" {
		id = client.ClientID
	}
	client.ClientID = id
	if id != s.Client.ClientID {
		pause, _ := s.pauses.LoadOrStore(id, new(atomic.Int64))
		client.pause = pause.(*atomic.Int64)
	}
	return &client
}

// ExchangeCode uses the same client and rate-limit state as subsequent
// requests from this Spotify application.
func (s *Service) ExchangeCode(ctx context.Context, clientID, code, redirectURI, verifier string) (TokenResponse, error) {
	return s.clientForID(clientID).ExchangeCode(ctx, code, redirectURI, verifier)
}

func (s *Service) accessToken(ctx context.Context, userID string) (string, *Client, error) {
	lock, _ := s.refreshLocks.LoadOrStore(userID, new(sync.Mutex))
	mu := lock.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	tokRow, err := s.Store.SpotifyToken(ctx, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", nil, ErrUnauthorized
		}
		return "", nil, err
	}
	refresh, err := DecryptToken(s.key, tokRow.RefreshTokenEnc)
	if err != nil {
		return "", nil, ErrUnauthorized
	}
	client := s.clientForID(tokRow.ClientID)
	res, err := client.RefreshToken(ctx, refresh)
	if err != nil {
		return "", nil, err
	}
	if res.RefreshToken != "" && res.RefreshToken != refresh {
		if err := s.rotateRefreshToken(ctx, userID, tokRow.RefreshTokenEnc, res.RefreshToken); err != nil {
			return "", nil, err
		}
	}
	return res.AccessToken, client, nil
}

// rotateRefreshToken stores next only when the credential row still
// holds original; it never inserts.
func (s *Service) rotateRefreshToken(ctx context.Context, userID string, original []byte, next string) error {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	enc, err := EncryptToken(s.key, next)
	if err != nil {
		return err
	}
	// The store applies this only while the row still holds original,
	// atomically. The mutexes above are per Service, and a replaced
	// Service has its own, so they cannot guard against that.
	_, err = s.Store.RotateSpotifyToken(ctx, userID, original, enc, time.Now().UTC())
	return err
}

// Search searches Spotify audiobooks using the reader's connection.
func (s *Service) Search(ctx context.Context, userID, query, title string) ([]Audiobook, error) {
	access, client, err := s.accessToken(ctx, userID)
	if err != nil {
		return nil, err
	}
	var saved []Audiobook
	if title != "" {
		saved, err = client.saved(ctx, access, title)
		if errors.Is(err, ErrRateLimited) {
			return nil, err
		}
	}
	results, err := client.SearchAudiobooks(ctx, access, query, 10)
	if len(saved) == 0 {
		return results, err
	}
	for _, ab := range results {
		if !slices.ContainsFunc(saved, func(other Audiobook) bool { return ab.ID == other.ID }) {
			saved = append(saved, ab)
		}
	}
	return saved, nil
}

// LinkBook validates a Spotify audiobook URL/ID, fetches its metadata,
// and saves the per-user pairing for bookID (enforcing folder grants).
func (s *Service) LinkBook(ctx context.Context, userID, bookID, rawInput string) (store.SpotifyBookLink, error) {
	abID, err := ParseAudiobookID(rawInput)
	if err != nil {
		return store.SpotifyBookLink{}, err
	}
	// Verify folder grant before calling Spotify.
	if _, err := s.Store.CatalogBookByID(ctx, userID, bookID); err != nil {
		return store.SpotifyBookLink{}, err
	}
	access, client, err := s.accessToken(ctx, userID)
	if err != nil {
		return store.SpotifyBookLink{}, err
	}
	ab, err := client.Audiobook(ctx, access, abID)
	if err != nil {
		return store.SpotifyBookLink{}, err
	}
	link := store.SpotifyBookLink{
		UserID:             userID,
		BookID:             bookID,
		SpotifyAudiobookID: ab.ID,
		Title:              ab.Name,
		Authors:            ab.AuthorsText(),
		CreatedAt:          time.Now().UTC(),
	}
	if err := s.Store.PutSpotifyBookLink(ctx, link); err != nil {
		return store.SpotifyBookLink{}, err
	}
	return link, nil
}

// PreviewSync fetches all chapters of the linked Spotify audiobook,
// aligns them against the EPUB via audiomap, and returns mapped resume
// candidate(s) for confirmation. When linear is true, whole-book linear
// mapping is used instead of chapter-number alignment (only after the
// reader explicitly confirms the recording covers the whole book).
func (s *Service) PreviewSync(ctx context.Context, userID string, book store.CatalogBook, link store.SpotifyBookLink, linear bool) (SyncPreview, error) {
	access, client, err := s.accessToken(ctx, userID)
	if err != nil {
		return SyncPreview{}, err
	}
	chapters, err := client.AudiobookChapters(ctx, access, link.SpotifyAudiobookID)
	if err != nil {
		return SyncPreview{}, err
	}
	audioChapters, durationSec, err := BuildAudioChapters(chapters)
	if err != nil {
		return SyncPreview{}, err
	}
	sel := SelectCandidates(chapters)
	preview := SyncPreview{
		AudiobookID:   link.SpotifyAudiobookID,
		SelectionKind: sel.Kind,
		SelectedIndex: sel.SelectedIndex,
	}
	if sel.Kind == SelectionNoProgress {
		return preview, nil
	}

	bookChaps, resources, err := s.bookAnchors(ctx, book)
	if err != nil {
		return SyncPreview{}, err
	}
	var mapping audiomap.Mapping
	if linear {
		mapping = audiomap.LinearMapping(resources, durationSec)
	} else {
		mapping, err = audiomap.Align(bookChaps, resources, audioChapters, durationSec)
		if err != nil {
			preview.AlignError = err
			for _, c := range sel.Candidates {
				preview.Candidates = append(preview.Candidates, CandidatePreview{Candidate: c, MapError: err})
			}
			return preview, nil
		}
	}
	preview.FullNarrative = mapping.FullNarrative
	preview.Linear = mapping.Linear
	for _, c := range sel.Candidates {
		mp, mapErr := AlignCandidate(mapping, c)
		cp := CandidatePreview{Candidate: c, MapError: mapErr}
		if mapErr == nil {
			cp.Mapped = &mp
		}
		preview.Candidates = append(preview.Candidates, cp)
	}
	return preview, nil
}

func (s *Service) bookAnchors(ctx context.Context, book store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error) {
	if s.loadBook != nil {
		return s.loadBook(ctx, book)
	}
	f, size, err := content.NewFiles(s.Store).OpenBook(ctx, book)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	pub, err := epub.OpenPublication(ctx, f, size, epub.DefaultLimits())
	if err != nil {
		return nil, nil, err
	}
	return audiomap.BookAnchors(pub.Index(ctx, 100000), func(href string) ([]byte, error) {
		return pub.Resource(ctx, href)
	})
}
