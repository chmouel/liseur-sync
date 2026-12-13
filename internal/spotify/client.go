package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	DefaultAccountsBaseURL = "https://accounts.spotify.com"
	DefaultAPIBaseURL      = "https://api.spotify.com"
	OAuthScope             = "user-read-playback-position user-library-read user-read-playback-state user-modify-playback-state"

	maxResponseBytes = 2 << 20 // 2 MiB
	maxChapterPages  = 40      // up to 2,000 chapters at limit=50
)

var (
	ErrUnauthorized         = errors.New("spotify authorization expired or rejected")
	ErrRateLimited          = errors.New("spotify rate limit reached")
	ErrNotFound             = errors.New("spotify audiobook not found")
	ErrIncompletePagination = errors.New("spotify returned incomplete chapter pages")
)

// RateLimitError carries an optional Retry-After duration from Spotify.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("spotify rate limited; retry after %s", e.RetryAfter.Round(time.Second))
	}
	return ErrRateLimited.Error()
}

func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Client speaks to Spotify's Accounts and Web API hosts.
type Client struct {
	pause        *atomic.Int64
	ClientID     string
	AccountsBase string
	APIBase      string
	HTTP         *http.Client
}

// NewClient returns a Client locked to Spotify's official hosts.
func NewClient(clientID string) *Client {
	return &Client{pause: new(atomic.Int64),
		ClientID:     clientID,
		AccountsBase: DefaultAccountsBaseURL,
		APIBase:      DefaultAPIBaseURL,
		HTTP: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (c *Client) accountsBase() string {
	if c.AccountsBase != "" {
		return strings.TrimRight(c.AccountsBase, "/")
	}
	return DefaultAccountsBaseURL
}

func (c *Client) apiBase() string {
	if c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return DefaultAPIBaseURL
}

// AuthorizeURL builds the Spotify PKCE authorization URL.
func (c *Client) AuthorizeURL(redirectURI, state, codeChallenge string) string {
	q := url.Values{
		"client_id":             {c.ClientID},
		"response_type":         {"code"},
		"redirect_uri":          {redirectURI},
		"code_challenge_method": {"S256"},
		"code_challenge":        {codeChallenge},
		"state":                 {state},
		"scope":                 {OAuthScope},
	}
	return c.accountsBase() + "/authorize?" + q.Encode()
}

// TokenResponse is Spotify's OAuth token endpoint payload.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// ExchangeCode swaps an authorization code and PKCE verifier for tokens.
func (c *Client) ExchangeCode(ctx context.Context, code, redirectURI, verifier string) (TokenResponse, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {c.ClientID},
		"code_verifier": {verifier},
	}
	return c.postToken(ctx, form)
}

// RefreshToken exchanges a stored refresh token for a fresh access token.
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (TokenResponse, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {c.ClientID},
	}
	return c.postToken(ctx, form)
}

func (c *Client) postToken(ctx context.Context, form url.Values) (TokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.accountsBase()+"/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return TokenResponse{}, err
	}
	if err := c.ready(); err != nil {
		return TokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("spotify token request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return TokenResponse{}, err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return TokenResponse{}, c.rateLimit(resp)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
		var oauthErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &oauthErr) == nil && (oauthErr.Error == "invalid_grant" || oauthErr.Error == "invalid_client") {
			return TokenResponse{}, ErrUnauthorized
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return TokenResponse{}, ErrUnauthorized
		}
		return TokenResponse{}, fmt.Errorf("spotify token error (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return TokenResponse{}, fmt.Errorf("spotify token error (HTTP %d)", resp.StatusCode)
	}
	var tok TokenResponse
	if err := json.Unmarshal(body, &tok); err != nil {
		return TokenResponse{}, fmt.Errorf("spotify token decode: %w", err)
	}
	if tok.AccessToken == "" {
		return TokenResponse{}, errors.New("spotify returned empty access token")
	}
	return tok, nil
}

// Audiobook is the metadata Spotify returns for an audiobook.
type Audiobook struct {
	Languages     []string
	Edition       string
	Narrators     []string
	Saved         bool
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Authors       []string `json:"authors"`
	TotalChapters int      `json:"total_chapters"`
}

// AuthorsText joins the authors for display and storage.
func (a Audiobook) AuthorsText() string {
	return strings.Join(a.Authors, ", ")
}

type apiAuthor struct {
	Name string `json:"name"`
}

type apiAudiobook struct {
	Languages     []string    `json:"languages"`
	Edition       string      `json:"edition"`
	Narrators     []apiAuthor `json:"narrators"`
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Authors       []apiAuthor `json:"authors"`
	TotalChapters int         `json:"total_chapters"`
}

func (a apiAudiobook) toModel() Audiobook {
	authors := make([]string, 0, len(a.Authors))
	for _, au := range a.Authors {
		if name := strings.TrimSpace(au.Name); name != "" {
			authors = append(authors, name)
		}
	}
	var narrators []string
	for _, n := range a.Narrators {
		narrators = append(narrators, n.Name)
	}
	return Audiobook{Edition: a.Edition, Languages: a.Languages, Narrators: narrators,
		ID:            a.ID,
		Name:          strings.TrimSpace(a.Name),
		Authors:       authors,
		TotalChapters: a.TotalChapters,
	}
}

// ResumePoint is Spotify's per-chapter bookmark.
type ResumePoint struct {
	FullyPlayed      bool  `json:"fully_played"`
	ResumePositionMs int64 `json:"resume_position_ms"`
}

// Chapter is one chapter from GET /v1/audiobooks/{id}/chapters.
type Chapter struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	ChapterNumber int          `json:"chapter_number"`
	DurationMs    int64        `json:"duration_ms"`
	ResumePoint   *ResumePoint `json:"resume_point"`
}

// Audiobook fetches metadata for one Spotify audiobook.
func (c *Client) Audiobook(ctx context.Context, accessToken, id string) (Audiobook, error) {
	if !spotifyIDRe.MatchString(id) {
		return Audiobook{}, ErrInvalidAudiobookURL
	}
	var raw apiAudiobook
	if err := c.getJSON(ctx, accessToken, c.apiBase()+"/v1/audiobooks/"+id, &raw); err != nil {
		return Audiobook{}, err
	}
	if raw.ID != id {
		return Audiobook{}, ErrNotFound
	}
	return raw.toModel(), nil
}

// SearchAudiobooks searches Spotify's catalog for audiobooks matching query.
func (c *Client) SearchAudiobooks(ctx context.Context, accessToken, query string, limit int) ([]Audiobook, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 || limit > 10 {
		limit = 5
	}
	q := url.Values{
		"q":     {query},
		"type":  {"audiobook"},
		"limit": {strconv.Itoa(limit)},
	}
	var raw struct {
		Audiobooks struct {
			Items []*apiAudiobook `json:"items"`
		} `json:"audiobooks"`
	}
	if err := c.getJSON(ctx, accessToken, c.apiBase()+"/v1/search?"+q.Encode(), &raw); err != nil {
		return nil, err
	}
	out := make([]Audiobook, 0, len(raw.Audiobooks.Items))
	for _, it := range raw.Audiobooks.Items {
		if it == nil || it.ID == "" {
			continue
		}
		out = append(out, it.toModel())
	}
	return out, nil
}

// AudiobookChapters fetches every page of chapters for an audiobook.
func (c *Client) AudiobookChapters(ctx context.Context, accessToken, id string) ([]Chapter, error) {
	if !spotifyIDRe.MatchString(id) {
		return nil, ErrInvalidAudiobookURL
	}
	baseURL, err := url.Parse(c.apiBase())
	if err != nil {
		return nil, err
	}
	nextURL := c.apiBase() + "/v1/audiobooks/" + id + "/chapters?limit=50"
	var all []Chapter
	expectedTotal := -1
	seen := make(map[string]bool)
	seenChapters := make(map[string]bool)

	for pageNum := 0; nextURL != ""; pageNum++ {
		if pageNum >= maxChapterPages {
			return nil, ErrIncompletePagination
		}
		if seen[nextURL] {
			return nil, ErrIncompletePagination
		}
		seen[nextURL] = true

		u, err := url.Parse(nextURL)
		if err != nil || !strings.EqualFold(u.Scheme, baseURL.Scheme) || !strings.EqualFold(u.Host, baseURL.Host) {
			return nil, ErrIncompletePagination
		}

		var page struct {
			Items []*Chapter `json:"items"`
			Total int        `json:"total"`
			Next  *string    `json:"next"`
		}
		if err := c.getJSON(ctx, accessToken, nextURL, &page); err != nil {
			return nil, err
		}
		if expectedTotal < 0 {
			expectedTotal = page.Total
		} else if page.Total != expectedTotal {
			return nil, ErrIncompletePagination
		}
		for _, ch := range page.Items {
			if ch == nil {
				continue
			}
			if seenChapters[ch.ID] {
				return nil, ErrIncompletePagination
			}
			seenChapters[ch.ID] = true
			all = append(all, *ch)
		}
		if page.Next != nil && strings.TrimSpace(*page.Next) != "" {
			nextURL = strings.TrimSpace(*page.Next)
		} else {
			nextURL = ""
		}
	}
	if len(all) != expectedTotal {
		return nil, ErrIncompletePagination
	}
	return all, nil
}

func (c *Client) getJSON(ctx context.Context, accessToken, rawURL string, dst any) error {
	return c.request(ctx, http.MethodGet, accessToken, rawURL, nil, dst)
}
func (c *Client) request(ctx context.Context, method, accessToken, rawURL string, data []byte, dst any) error {
	if err := c.ready(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("spotify request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return err
	}
	switch resp.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusOK:
		if dst == nil {
			return nil
		}
		if err := json.Unmarshal(body, dst); err != nil {
			return fmt.Errorf("spotify response decode: %w", err)
		}
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return c.rateLimit(resp)
	default:
		return fmt.Errorf("spotify API error (HTTP %d)", resp.StatusCode)
	}
}

func (c *Client) rateLimit(resp *http.Response) error {
	var wait time.Duration
	if raw := strings.TrimSpace(resp.Header.Get("Retry-After")); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			wait = time.Duration(secs) * time.Second
		}
	}
	if c.pause != nil {
		deadline := time.Now().Add(max(time.Second, wait)).UnixNano()
		// Two 429s from the same application race here; the longest
		// cooldown is the one Spotify asked for, so never shorten it.
		for {
			old := c.pause.Load()
			if old >= deadline || c.pause.CompareAndSwap(old, deadline) {
				break
			}
		}
	}
	return RateLimitError{RetryAfter: wait}
}

func (c *Client) ready() error {
	if c.pause != nil {
		if d := time.Until(time.Unix(0, c.pause.Load())); d > 0 {
			return RateLimitError{RetryAfter: d}
		}
	}
	return nil
}

func (c *Client) play(ctx context.Context, token string, p Place) error {
	body, err := json.Marshal(map[string]any{"uris": []string{"spotify:episode:" + p.ID}, "position_ms": p.Offset})
	if err != nil {
		return err
	}
	endpoint := c.apiBase() + "/v1/me/player/play"
	err = c.request(ctx, http.MethodPut, token, endpoint, body, nil)
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	// A device may have just come online. Never transfer playback or
	// start it later from a detached worker.
	var available struct {
		Devices []struct {
			Active     bool `json:"is_active"`
			Restricted bool `json:"is_restricted"`
		}
	}
	if e := c.getJSON(ctx, token, c.apiBase()+"/v1/me/player/devices", &available); e != nil {
		return e
	}
	for _, d := range available.Devices {
		if d.Active && !d.Restricted {
			return c.request(ctx, http.MethodPut, token, endpoint, body, nil)
		}
	}
	return err
}
