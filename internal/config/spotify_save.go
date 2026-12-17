package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"
)

var spotifyEnvKeys = []string{"LISEUR_SPOTIFY_CLIENT_ID", "LISEUR_SPOTIFY_REDIRECT_URL"}

// SpotifyEnvironmentManaged names the non-secret LISEUR_SPOTIFY_*
// variables that own a setting the admin page exposes.
func SpotifyEnvironmentManaged() []string {
	var names []string
	for _, key := range spotifyEnvKeys {
		if _, ok := os.LookupEnv(key); ok {
			names = append(names, key)
		}
	}
	return names
}

// GenerateSpotifyTokenKey mints a random 32-byte base64 key suitable
// for [spotify].token_key.
func GenerateSpotifyTokenKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func normalizedSpotify(s SpotifyConfig) SpotifyConfig {
	s.ClientID = strings.TrimSpace(s.ClientID)
	s.RedirectURL = strings.TrimSpace(s.RedirectURL)
	s.TokenKey = strings.TrimSpace(s.TokenKey)
	return s
}

// EffectiveSpotify is the entry a start would read from saved.
func EffectiveSpotify(saved SpotifyConfig) SpotifyConfig {
	c := Default()
	c.Spotify = saved
	c.ApplySpotifyEnvironment()
	return normalizedSpotify(c.Spotify)
}

// ReadSpotify reads the [spotify] entry out of the file at path,
// without the environment.
func ReadSpotify(path string) (SpotifyConfig, error) {
	c, err := readConfigFile(path)
	return c.Spotify, err
}

// SpotifyCandidate is the entry a start would use: saved with the
// environment overlaid and validated.
func SpotifyCandidate(saved SpotifyConfig) (SpotifyConfig, error) {
	c := Default()
	c.Spotify = saved
	c.ApplySpotifyEnvironment()
	err := c.validateSpotify()
	return c.Spotify, err
}

// UpdateSpotify rewrites the [spotify] table of the file at path with
// whatever apply leaves in the entry.
func UpdateSpotify(path string, apply func(*SpotifyConfig) error) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("the server was not started with a writable config file")
	}
	configWriteMu.Lock()
	defer configWriteMu.Unlock()

	target, err := resolveConfigPath(path)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read config: %w", err)
	}
	before := string(body)

	current, err := ReadSpotify(target)
	if err != nil {
		return fmt.Errorf("%w; fix it before editing Spotify settings", err)
	}
	want := current
	if err := apply(&want); err != nil {
		return err
	}
	want = normalizedSpotify(want)
	if want == normalizedSpotify(current) {
		return enforceConfigMode(target)
	}
	rendered := rewriteTable(before, "spotify", false, spotifyTableBlocks(want))
	if err := verifySpotifyRewrite(before, rendered, want); err != nil {
		return err
	}
	return writeConfigAtomically(target, []byte(rendered))
}

func verifySpotifyRewrite(before, rendered string, want SpotifyConfig) error {
	var updated Config
	meta, err := toml.Decode(rendered, &updated)
	if err != nil {
		return safeConfigParseError("rewritten config would not parse", err)
	}
	if len(undecodedUnknown(meta)) > 0 {
		return errors.New("rewritten config carries unknown key(s)")
	}
	got := Default()
	if _, err := toml.Decode(rendered, &got); err != nil {
		return safeConfigParseError("rewritten config would not parse", err)
	}
	if normalizedSpotify(got.Spotify) != want {
		return errors.New("rewritten config does not hold the Spotify entry it was given")
	}
	got.ApplySpotifyEnvironment()
	if err := got.validateSpotify(); err != nil {
		return fmt.Errorf("the rewritten config would not start: %w; nothing was saved", err)
	}
	var original Config
	if _, err := toml.Decode(before, &original); err != nil {
		return safeConfigParseError("original config does not parse", err)
	}
	original.Spotify, updated.Spotify = SpotifyConfig{}, SpotifyConfig{}
	if !reflect.DeepEqual(original, updated) {
		return errors.New("rewriting spotify would change other settings; nothing was saved")
	}
	return nil
}

func spotifyTableBlocks(s SpotifyConfig) []string {
	return []string{
		"[spotify]\n",
		fmt.Sprintf("personal = %t\n", s.Personal),
		fmt.Sprintf("client_id = %q\n", s.ClientID),
		fmt.Sprintf("redirect_url = %q\n", s.RedirectURL),
		fmt.Sprintf("token_key = %q\n", s.TokenKey),
		"\n",
	}
}
