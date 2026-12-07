package spotify

import (
	"context"
	"errors"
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
	AlignError    error
}

// Service coordinates Spotify OAuth tokens, book pairings, and
// on-demand chapter alignment for the web UI.
type Service struct {
	Store    store.Store
	Client   *Client
	Cfg      config.SpotifyConfig
	key      []byte
	loadBook func(context.Context, store.CatalogBook) ([]audiomap.BookChapter, []audiomap.Resource, error)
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
	enc, err := EncryptToken(s.key, refreshToken)
	if err != nil {
		return err
	}
	return s.Store.PutSpotifyToken(ctx, store.SpotifyToken{
		UserID:          userID,
		RefreshTokenEnc: enc,
		UpdatedAt:       time.Now().UTC(),
	})
}

// Disconnect removes the reader's stored Spotify credential.
func (s *Service) Disconnect(ctx context.Context, userID string) error {
	return s.Store.DeleteSpotifyToken(ctx, userID)
}

// AccessToken refreshes and returns a short-lived Spotify access token
// for userID, persisting any rotated refresh token Spotify returns.
func (s *Service) AccessToken(ctx context.Context, userID string) (string, error) {
	tokRow, err := s.Store.SpotifyToken(ctx, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", ErrUnauthorized
		}
		return "", err
	}
	refresh, err := DecryptToken(s.key, tokRow.RefreshTokenEnc)
	if err != nil {
		return "", ErrUnauthorized
	}
	res, err := s.Client.RefreshToken(ctx, refresh)
	if err != nil {
		return "", err
	}
	if res.RefreshToken != "" && res.RefreshToken != refresh {
		if saveErr := s.SaveRefreshToken(ctx, userID, res.RefreshToken); saveErr != nil {
			return "", saveErr
		}
	}
	return res.AccessToken, nil
}

// Search searches Spotify audiobooks using the reader's connection.
func (s *Service) Search(ctx context.Context, userID, query string) ([]Audiobook, error) {
	access, err := s.AccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.Client.SearchAudiobooks(ctx, access, query, 5)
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
	access, err := s.AccessToken(ctx, userID)
	if err != nil {
		return store.SpotifyBookLink{}, err
	}
	ab, err := s.Client.Audiobook(ctx, access, abID)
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
// candidate(s) for confirmation.
func (s *Service) PreviewSync(ctx context.Context, userID string, book store.CatalogBook, link store.SpotifyBookLink) (SyncPreview, error) {
	access, err := s.AccessToken(ctx, userID)
	if err != nil {
		return SyncPreview{}, err
	}
	chapters, err := s.Client.AudiobookChapters(ctx, access, link.SpotifyAudiobookID)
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
	mapping, err := audiomap.Align(bookChaps, resources, audioChapters, durationSec)
	if err != nil {
		preview.AlignError = err
		for _, c := range sel.Candidates {
			preview.Candidates = append(preview.Candidates, CandidatePreview{Candidate: c, MapError: err})
		}
		return preview, nil
	}
	preview.FullNarrative = mapping.FullNarrative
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
