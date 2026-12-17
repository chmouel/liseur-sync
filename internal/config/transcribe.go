package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"
)

type TranscribeConfig struct {
	Enabled bool        `toml:"enabled"`
	URL     string      `toml:"url"`
	Socket  string      `toml:"socket"`
	Paths   []AudioPath `toml:"audiobookshelf_paths"`
}

type AudioPath struct {
	From string `toml:"from"`
	To   string `toml:"to"`
}

// Endpoints lists the servers in discovery order, including the defaults.
func (c TranscribeConfig) Endpoints() []string {
	if c.URL == "" {
		return []string{"http://127.0.0.1:8765", "http://liseur-transcribe:8765"}
	}
	bases := strings.Split(c.URL, ",")
	for i, base := range bases {
		bases[i] = strings.TrimRight(strings.TrimSpace(base), "/")
	}
	return bases
}

func (c TranscribeConfig) Validate() error {
	for _, base := range c.Endpoints() {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(base, "?#") {
			return errors.New("each transcribe.url entry must be an HTTP or HTTPS base URL without credentials, query or fragment")
		}
	}
	if c.Socket != "" && !filepath.IsAbs(c.Socket) {
		return errors.New("transcribe.socket must be an absolute path")
	}
	for _, p := range c.Paths {
		if !filepath.IsAbs(p.From) || !filepath.IsAbs(p.To) {
			return errors.New("folder mappings for Audiobookshelf need two absolute paths")
		}
	}
	return nil
}

func TranscribeManaged() bool {
	for _, key := range []string{"LISEUR_TRANSCRIBE_ENABLED", "LISEUR_TRANSCRIBE_URL", "LISEUR_TRANSCRIBE_SOCKET", "LISEUR_TRANSCRIBE_AUDIOBOOKSHELF_PATHS"} {
		if _, ok := os.LookupEnv(key); ok {
			return true
		}
	}
	return false
}

func ReadTranscribe(path string) (TranscribeConfig, error) {
	c, err := readConfigFile(path)
	return c.Transcribe, err
}

func SaveTranscribe(path string, want TranscribeConfig) error {
	if path == "" || TranscribeManaged() {
		return errors.New("transcription settings are read-only")
	}
	if err := want.Validate(); err != nil {
		return err
	}
	configWriteMu.Lock()
	defer configWriteMu.Unlock()
	target, err := resolveConfigPath(path)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	before, err := readConfigFile(target)
	if err != nil {
		return err
	}
	body := rewriteTable(string(raw), "transcribe.audiobookshelf_paths", true, nil)
	blocks := []string{fmt.Sprintf("[transcribe]\nenabled = %t\nurl = %q\nsocket = %q\n\n", want.Enabled, want.URL, want.Socket)}
	for _, p := range want.Paths {
		blocks = append(blocks, fmt.Sprintf("[[transcribe.audiobookshelf_paths]]\nfrom = %q\nto = %q\n\n", p.From, p.To))
	}
	body = rewriteTable(body, "transcribe", false, blocks)
	got := Default()
	meta, err := toml.Decode(body, &got)
	before.Transcribe = want
	if err != nil || len(undecodedUnknown(meta)) > 0 || !reflect.DeepEqual(before, got) {
		return errors.New("could not safely rewrite transcription settings")
	}
	return writeConfigAtomically(target, []byte(body))
}

// ResolveAudio returns only files under a configured local mount.
func (c TranscribeConfig) ResolveAudio(path string, manual bool) (root, rel string) {
	longest := 0
	for _, p := range c.Paths {
		base := p.From
		if manual {
			base = p.To
		}
		r, err := filepath.Rel(base, path)
		if err == nil && filepath.IsLocal(r) && len(base) > longest {
			longest = len(base)
			root, rel = p.To, r
		}
	}
	return root, rel
}

func (c TranscribeConfig) MappingText() string {
	var lines []string
	for _, p := range c.Paths {
		lines = append(lines, p.From+" => "+p.To)
	}
	return strings.Join(lines, "\n")
}

func (c *TranscribeConfig) SetMappings(text string) {
	c.Paths = nil
	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		from, to, _ := strings.Cut(line, "=>")
		c.Paths = append(c.Paths, AudioPath{From: strings.TrimSpace(from), To: strings.TrimSpace(to)})
	}
}
