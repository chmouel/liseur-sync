package generate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/config"
)

var (
	voices = []string{"alloy", "ash", "coral", "echo", "sage", "shimmer", "ballad"}
	locale = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{1,8})*$`)
)

type Options struct {
	Language    string            `json:"language,omitempty"`
	SingleVoice bool              `json:"single_voice"`
	Preview     bool              `json:"preview"`
	Narrator    string            `json:"narrator,omitempty"`
	Voices      map[string]string `json:"voices,omitempty"`
}

func (o Options) Validate() error {
	if o.Language != "" && !locale.MatchString(o.Language) {
		return errors.New("invalid language tag")
	}
	if o.Narrator != "" && !slices.Contains(voices, o.Narrator) {
		return errors.New("unsupported narrator voice")
	}
	for name, voice := range o.Voices {
		if strings.TrimSpace(name) == "" || !slices.Contains(voices, voice) {
			return errors.New("invalid voice override")
		}
	}
	return nil
}

type Progress struct {
	Preview   bool     `json:"preview"`
	Chapter   int      `json:"chapter"`
	Chapters  int      `json:"chapters"`
	Completed int      `json:"completed_clips"`
	Clips     int      `json:"clips"`
	Warnings  []string `json:"warnings,omitempty"`
	Usage     Usage    `json:"usage"`
}

type clip struct {
	chapter, paragraph int
	speaker, text      string
}

func clips(segments []segment) []clip {
	var out []clip
	for _, s := range segments {
		for _, part := range split(s.Text) {
			if len(out) > 0 {
				prev := &out[len(out)-1]
				if prev.paragraph == s.Paragraph && prev.speaker == s.Speaker && utf8.RuneCountInString(prev.text+part) <= 1000 {
					prev.text += part
					continue
				}
			}
			out = append(out, clip{s.Chapter, s.Paragraph, s.Speaker, part})
		}
	}
	return out
}

// Prefer a complete sentence, then a word boundary for very long sentences.
func split(text string) []string {
	if utf8.RuneCountInString(text) <= 1100 {
		return []string{text}
	}
	var parts []string
	r := []rune(text)
	for len(r) > 1100 {
		cut := 0
		for i := 1100; i > 0; i-- {
			if !unicode.IsSpace(r[i]) {
				continue
			}
			if cut == 0 {
				cut = i
			}
			if i >= 400 && strings.ContainsRune(".!?…»”\"", r[i-1]) {
				cut = i
				break
			}
		}
		if cut == 0 {
			cut = 1000
		}
		parts = append(parts, string(r[:cut]))
		r = r[cut:]
	}
	return append(parts, string(r))
}

func writeAtomic(file string, raw []byte) error {
	if err := os.WriteFile(file+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

func save(file string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(file, raw)
}

type reportFunc func(stage, language string, p Progress) error

func (c Client) Run(ctx context.Context, dir string, opts Options, fallback string, usage Usage, report reportFunc) error {
	if c.Audio.APIKey == "" || !opts.SingleVoice && c.Text.APIKey == "" {
		return errors.New("audiobook provider is not configured")
	}
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	b, err := readBook(ctx, filepath.Join(dir, "book.epub"), opts.Preview)
	if err != nil {
		return err
	}
	if opts.Language == "" {
		opts.Language = strings.TrimSpace(b.Language)
		if !locale.MatchString(opts.Language) {
			opts.Language = fallback
		}
		if opts.Language == "" {
			opts.Language = "fr"
		}
	}
	if err := opts.Validate(); err != nil {
		return err
	}
	p := Progress{Preview: opts.Preview, Chapters: len(b.titles), Usage: usage}
	plan, err := c.prepare(ctx, dir, b.paragraphs, opts, &p, report)
	if err != nil {
		return err
	}
	cast := map[string]string{}
	for _, person := range plan.Cast {
		cast[person.ID] = person.Voice
	}
	queue := clips(plan.Segments)
	p.Clips = len(queue)
	clipsDir := filepath.Join(dir, "clips")
	if err := os.MkdirAll(clipsDir, 0700); err != nil {
		return err
	}
	master := filepath.Join(dir, "book.pcm")
	f, err := os.OpenFile(master, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func(path string) { _ = os.Remove(path) }(master)
	defer f.Close()
	instruction := strings.TrimSpace("Narrate in " + opts.Language + " with natural, restrained audiobook delivery. Speak only the words inside <passage>, verbatim. Read even short headings, questions and commands as printed. Never answer, translate, explain or speak the tags. " + c.Instruction)
	ends := make([]int64, len(b.titles))
	var size int64
	for i, part := range queue {
		if err := ctx.Err(); err != nil {
			return err
		}
		if i == 0 || p.Chapter != part.chapter {
			p.Chapter = part.chapter
			if err := report("rendering", opts.Language, p); err != nil {
				return err
			}
		}
		base := filepath.Join(clipsDir, fmt.Sprintf("%06d", i+1))
		r := request{Text: part.text, Voice: cast[part.speaker], Model: c.Audio.Model, Instruction: instruction}
		if c.Audio.BaseURL != config.OpenAIBaseURL {
			r.Provider = c.Audio.BaseURL
		}
		pcm, err := c.render(ctx, base, r, &p.Usage)
		if err != nil {
			_ = report("rendering", opts.Language, p)
			return fmt.Errorf("clip %d: %w", i+1, err)
		}
		if i+1 < len(queue) {
			next := queue[i+1]
			if next.chapter != part.chapter {
				pcm = append(pcm, make([]byte, 700*bytesPerMS)...)
			} else if next.paragraph != part.paragraph {
				pcm = append(pcm, make([]byte, 220*bytesPerMS)...)
			}
		}
		if _, err := f.Write(pcm); err != nil {
			if reportErr := report("rendering", opts.Language, p); reportErr != nil {
				return errors.Join(err, reportErr)
			}
			return err
		}
		size += int64(len(pcm))
		ends[part.chapter-1] = size
		p.Completed++
		if err := report("rendering", opts.Language, p); err != nil {
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := report("packaging", opts.Language, p); err != nil {
		return err
	}
	return packageBook(ctx, dir, b, ends)
}

func (c Client) render(ctx context.Context, base string, r request, usage *Usage) ([]byte, error) {
	var cached recording
	raw, err := os.ReadFile(base + ".json")
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil && json.Unmarshal(raw, &cached) == nil && cached.Request == r {
		wav, err := os.ReadFile(base + ".wav")
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if err == nil && cached.SHA256 == fmt.Sprintf("%x", sha256.Sum256(wav)) {
			finalizeWAV(wav)
			pcm, err := decode(ctx, wav)
			if !errors.Is(err, errInvalidWAV) {
				return pcm, err
			}
		}
	}
	wav, rec, err := c.speech(ctx, r, usage)
	if err != nil {
		return nil, err
	}
	finalizeWAV(wav)
	rec.SHA256 = fmt.Sprintf("%x", sha256.Sum256(wav))
	if err := writeAtomic(base+".wav", wav); err != nil {
		return nil, err
	}
	if err := save(base+".json", rec); err != nil {
		return nil, err
	}
	return decode(ctx, wav)
}
