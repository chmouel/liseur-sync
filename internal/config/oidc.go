package config

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const OIDCCallback = "/ui/oidc/callback"

type OIDCConfig struct {
	Issuer       string `toml:"issuer"`
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	RedirectURL  string `toml:"redirect_url"`
	// Subjects maps local account IDs to this issuer's case-sensitive sub.
	Subjects map[string]string `toml:"subjects"`
}

func (o OIDCConfig) Enabled() bool { return o.Issuer != "" }

func (o OIDCConfig) Validate(insecure bool) error {
	if !o.Enabled() && o.ClientID == "" && o.ClientSecret == "" && o.RedirectURL == "" && len(o.Subjects) == 0 {
		return nil
	}
	if strings.TrimSpace(o.ClientID) == "" {
		return errors.New("oidc: enter a client ID")
	}
	for _, raw := range []string{o.Issuer, o.RedirectURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "?#") ||
			(u.Scheme != "https" && (!insecure || u.Scheme != "http")) {
			return errors.New("oidc: enter HTTPS issuer and callback URLs without credentials, query or fragment")
		}
	}
	if !strings.HasSuffix(o.RedirectURL, OIDCCallback) {
		return errors.New("oidc: callback URL must end in " + OIDCCallback)
	}
	seen := map[string]bool{}
	for id, sub := range o.Subjects {
		if id == "" || strings.TrimSpace(sub) == "" || len(sub) > 255 || seen[sub] {
			return errors.New("oidc: each linked account needs a unique subject of up to 255 bytes")
		}
		seen[sub] = true
	}
	return nil
}

// SaveOIDC replaces only the provider and its account links. Refuse to
// overwrite a change made outside the running server.
func SaveOIDC(path string, current, next OIDCConfig, insecure bool) error {
	if err := next.Validate(insecure); err != nil {
		return err
	}
	if next.Enabled() && len(next.Subjects) == 0 {
		return errors.New("oidc: at least one linked account is required")
	}
	if path == "" {
		return errors.New("no writable config file")
	}
	configWriteMu.Lock()
	defer configWriteMu.Unlock()
	target, err := resolveConfigPath(path)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var before, after Config
	if _, err := toml.Decode(string(body), &before); err != nil || !reflect.DeepEqual(before.OIDC, current) {
		return errors.New("check the config file and restart before editing OpenID Connect")
	}
	var blocks []string
	if next.Enabled() {
		blocks = []string{"[oidc]\n", fmt.Sprintf("issuer = %q\nclient_id = %q\nclient_secret = %q\nredirect_url = %q\n",
			next.Issuer, next.ClientID, next.ClientSecret, next.RedirectURL)}
		for _, id := range slices.Sorted(maps.Keys(next.Subjects)) {
			blocks = append(blocks, fmt.Sprintf("subjects.%q = %q\n", id, next.Subjects[id]))
		}
		blocks = append(blocks, "\n")
	}
	// A hand-written file may put the mapping under [oidc.subjects]
	// instead of using dotted keys inside [oidc].
	withoutSubjects := rewriteTable(string(body), "oidc.subjects", false, nil)
	rendered := rewriteTable(withoutSubjects, "oidc", false, blocks)
	before.OIDC = next
	meta, err := toml.Decode(rendered, &after)
	if err != nil || len(undecodedUnknown(meta)) != 0 || !reflect.DeepEqual(before, after) {
		return errors.New("cannot update OpenID Connect without changing other settings")
	}
	return writeConfigAtomically(target, []byte(rendered))
}
