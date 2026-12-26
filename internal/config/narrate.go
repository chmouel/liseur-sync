package config

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

type NarrateConfig struct {
	Enabled        bool            `toml:"enabled"`
	AcceptIncoming bool            `toml:"accept_incoming"`
	AllowDownload  bool            `toml:"allow_download"`
	Verbose        bool            `toml:"verbose"`
	Language       string          `toml:"language"`
	Threads        int             `toml:"threads"`
	ChunkSeconds   int             `toml:"chunk_seconds"`
	CPULimit       int             `toml:"cpu_limit"`
	Retention      Duration        `toml:"retention"`
	OpenAIKey      string          `toml:"openai_key" json:"-"`
	TextModel      string          `toml:"text_model"`
	AudioModel     string          `toml:"audio_model"`
	Instruction    string          `toml:"instruction"`
	Workers        []NarrateWorker `toml:"workers"`
	ModelDir       string          `toml:"model_dir"`
	ORTLib         string          `toml:"ort_lib"`
	AudioRoots     []string        `toml:"audio_roots"`
	Paths          []AudioPath     `toml:"audiobookshelf_paths"`
}

func defaultNarrate() NarrateConfig {
	return NarrateConfig{Enabled: true, AllowDownload: true, Threads: max(1, runtime.NumCPU()/2), ChunkSeconds: 30, CPULimit: 90, Retention: Duration(24 * time.Hour), TextModel: "gpt-6-luna", AudioModel: "gpt-audio-1.5"}
}

type NarrateWorker struct {
	URL   string `toml:"url"`
	Token string `toml:"token" json:"-"`
}

type AudioPath struct {
	From string `toml:"from"`
	To   string `toml:"to"`
}

func (c NarrateConfig) Validate(insecure bool) error {
	if c.Threads < 1 || c.Threads > 1024 || c.ChunkSeconds < 10 || c.ChunkSeconds > 300 || c.CPULimit < 0 || c.CPULimit > 100 || c.Retention <= 0 {
		return errors.New("check threads (1–1024), chunk seconds (10–300), CPU limit (0–100) and positive retention")
	}
	if c.TextModel == "" || c.AudioModel == "" {
		return errors.New("text and audio model names are required")
	}
	seen := make(map[string]bool)
	for _, worker := range c.Workers {
		base := strings.TrimRight(worker.URL, "/")
		u, err := url.Parse(base)
		if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(base, "?#") || (u.Scheme != "https" && (!insecure || u.Scheme != "http")) {
			return errors.New("use a secure Sync base URL without credentials, query or fragment")
		}
		if worker.Token == "" || strings.ContainsAny(worker.Token, " \t\n\r") {
			return errors.New("enter a new worker token for this URL")
		}
		if seen[base] {
			return errors.New("each worker URL must be unique")
		}
		seen[base] = true
	}
	for _, root := range c.AudioRoots {
		if !filepath.IsAbs(root) {
			return errors.New("audio roots must be absolute")
		}
	}
	for _, p := range c.Paths {
		if !filepath.IsAbs(p.From) || !filepath.IsAbs(p.To) {
			return errors.New("folder mappings need absolute paths")
		}
	}
	return nil
}

// RestrictMappings permits the web form to select only mounted audio trees.
// Paths from TOML are themselves operator grants.
func (c NarrateConfig) RestrictMappings(old NarrateConfig) error {
	for _, p := range c.Paths {
		ok := false
		for _, o := range old.Paths {
			if o.To == p.To {
				ok = true
			}
		}
		for _, root := range old.AudioRoots {
			rel, err := filepath.Rel(root, p.To)
			if err == nil && rel == "." {
				ok = true
			}
		}
		if !ok {
			return errors.New("choose a configured audio root as the local mount")
		}
	}
	return nil
}

func NarrateLocked(key string) bool {
	if key == "workers" {
		return NarrateLocked("remote_url") || NarrateLocked("remote_token")
	}
	name := "LISEUR_NARRATE_" + strings.ToUpper(key)
	if key == "openai_key" {
		name = "OPENAI_API_KEY"
	}
	_, ok := os.LookupEnv(name)
	return ok
}

func (c NarrateConfig) Effective() NarrateConfig {
	setBool(&c.Enabled, "LISEUR_NARRATE_ENABLED")
	setBool(&c.AllowDownload, "LISEUR_NARRATE_ALLOW_DOWNLOAD")
	setBool(&c.AcceptIncoming, "LISEUR_NARRATE_ACCEPT_INCOMING")
	setBool(&c.Verbose, "LISEUR_NARRATE_VERBOSE")
	setStr(&c.OpenAIKey, "OPENAI_API_KEY")
	setStr(&c.Language, "LISEUR_NARRATE_LANGUAGE")
	setStr(&c.TextModel, "LISEUR_NARRATE_TEXT_MODEL")
	setStr(&c.AudioModel, "LISEUR_NARRATE_AUDIO_MODEL")
	setStr(&c.Instruction, "LISEUR_NARRATE_INSTRUCTION")
	setStr(&c.ModelDir, "LISEUR_MODEL_DIR")
	setStr(&c.ORTLib, "LISEUR_ORT_LIB")
	if NarrateLocked("workers") {
		// Treat environment credentials as a pair. Never send a saved token
		// to a destination supplied separately by the environment.
		c.Workers = []NarrateWorker{{URL: os.Getenv("LISEUR_NARRATE_REMOTE_URL"), Token: os.Getenv("LISEUR_NARRATE_REMOTE_TOKEN")}}
	}
	if paths, ok := os.LookupEnv("LISEUR_NARRATE_AUDIOBOOKSHELF_PATHS"); ok {
		c.SetMappings(paths)
	}
	for key, dst := range map[string]*int{"THREADS": &c.Threads, "CHUNK_SECONDS": &c.ChunkSeconds, "CPU_LIMIT": &c.CPULimit} {
		if v, ok := os.LookupEnv("LISEUR_NARRATE_" + key); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				n = -1
			}
			*dst = n
		}
	}
	if v, ok := os.LookupEnv("LISEUR_NARRATE_RETENTION"); ok {
		d, _ := time.ParseDuration(v)
		c.Retention = Duration(d)
	}
	return c
}

func ReadNarrate(path string) (NarrateConfig, error) {
	c, err := readConfigFile(path)
	return c.Narrate, err
}

func SaveNarrate(path string, want NarrateConfig) error {
	if path == "" {
		return errors.New("narration settings are read-only")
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
	body := rewriteTable(string(raw), "narrate.audiobookshelf_paths", true, nil)
	body = rewriteTable(body, "narrate.workers", true, nil)
	if err := want.RestrictMappings(before.Narrate); err != nil {
		return err
	}
	insecure := before.InsecureHTTP
	setBool(&insecure, "LISEUR_INSECURE_HTTP")
	if err := want.Effective().Validate(insecure); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(struct {
		Narrate NarrateConfig `toml:"narrate"`
	}{want}); err != nil {
		return err
	}
	body = rewriteTable(body, "narrate", false, []string{buf.String() + "\n"})
	got := Default()
	meta, err := toml.Decode(body, &got)
	before.Narrate = want
	if err != nil || len(undecodedUnknown(meta)) > 0 || !reflect.DeepEqual(before, got) {
		return errors.New("could not safely rewrite narration settings")
	}
	return writeConfigAtomically(target, []byte(body))
}

// ResolveAudio returns only files under a configured local mount.
func (c NarrateConfig) ResolveAudio(path string, manual bool) (root, rel string) {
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

func (c NarrateConfig) MappingText() string {
	var lines []string
	for _, p := range c.Paths {
		lines = append(lines, p.From+" => "+p.To)
	}
	return strings.Join(lines, "\n")
}

func (c *NarrateConfig) SetMappings(text string) {
	c.Paths = nil
	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		from, to, _ := strings.Cut(line, "=>")
		c.Paths = append(c.Paths, AudioPath{From: strings.TrimSpace(from), To: strings.TrimSpace(to)})
	}
}
