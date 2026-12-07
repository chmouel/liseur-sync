package spotify

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var spotifyIDRe = regexp.MustCompile(`^[A-Za-z0-9]{22}$`)

// ErrInvalidAudiobookURL is returned when the reader enters something
// that is not a Spotify audiobook URL, URI, or ID.
var ErrInvalidAudiobookURL = errors.New("not a valid Spotify audiobook link")

// NewPKCE generates a PKCE code verifier and its S256 challenge.
func NewPKCE() (verifier, challenge string, err error) {
	buf := make([]byte, 48)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

// ParseAudiobookID extracts a Spotify audiobook ID from a Spotify URL,
// URI (spotify:audiobook:<id>), or bare 22-character ID. It refuses
// URLs pointing to any host other than open.spotify.com.
func ParseAudiobookID(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ErrInvalidAudiobookURL
	}
	if spotifyIDRe.MatchString(s) {
		return s, nil
	}
	if strings.HasPrefix(s, "spotify:") {
		parts := strings.Split(s, ":")
		if len(parts) == 3 && (parts[1] == "audiobook" || parts[1] == "show") && spotifyIDRe.MatchString(parts[2]) {
			return parts[2], nil
		}
		return "", ErrInvalidAudiobookURL
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", ErrInvalidAudiobookURL
	}
	host := strings.ToLower(u.Hostname())
	if host != "open.spotify.com" {
		return "", ErrInvalidAudiobookURL
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	// Handle optional locale prefix like /intl-fr/audiobook/<id>.
	if len(segs) >= 3 && strings.HasPrefix(segs[0], "intl-") {
		segs = segs[1:]
	}
	if len(segs) >= 2 && (segs[0] == "audiobook" || segs[0] == "show") && spotifyIDRe.MatchString(segs[1]) {
		return segs[1], nil
	}
	return "", ErrInvalidAudiobookURL
}
