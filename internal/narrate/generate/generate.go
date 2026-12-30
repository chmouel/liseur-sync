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

// A clip with no letters, numbers or marks carries nothing to say; it is
// rendered as a short beat of silence instead of a billable take the
// provider may reject as inaudible.
const punctuationPauseMS = 300

type clip struct {
	chapter, paragraph      int
	speaker, text, delivery string
	sceneMS                 int
	silentMS                int
}

func speakable(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
	}) >= 0
}

func clips(segments []segment, paragraphs []paragraph) []clip {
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
			out = append(out, clip{chapter: s.Chapter, paragraph: s.Paragraph, speaker: s.Speaker, text: part, delivery: s.Delivery})
		}
	}
	// Keep every slot so scene markers cannot renumber cached recordings.
	for i := range out {
		if out[i].sceneMS == 0 && !speakable(out[i].text) {
			out[i].silentMS = punctuationPauseMS
		}
	}
	for i := 0; i < len(out); {
		end := i + 1
		for end < len(out) && out[end].paragraph == out[i].paragraph {
			end++
		}
		switch paragraphs[out[i].paragraph-1].Text {
		case "***", "* * *", "⁂":
			for j := i; j < end; j++ {
				out[j].sceneMS = 1000 / (end - i)
			}
			out[i].sceneMS += 1000 % (end - i)
		}
		i = end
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
	queue := clips(plan.Segments, b.paragraphs)
	p.Warnings = slices.Clone(plan.Warnings)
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
	var prev clip
	var prior measurements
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
		var audio take
		if ms := max(part.sceneMS, part.silentMS); ms > 0 {
			audio.pcm = make([]byte, ms*bytesPerMS)
		} else {
			if plan.Directed {
				r.Instruction += direction(prev, part)
			}
			audio, err = c.render(ctx, base, r, &p.Usage)
			if err != nil {
				return errors.Join(fmt.Errorf("clip %d: %w", i+1, err), report("rendering", opts.Language, p))
			}
		}
		if i > 0 {
			gap := max(0, pauseMS(prev, part)*bytesPerMS-prior.tail-audio.lead)
			if gap > 0 {
				if _, err := f.Write(make([]byte, gap)); err != nil {
					return errors.Join(err, report("rendering", opts.Language, p))
				}
				size += int64(gap)
				ends[prev.chapter-1] = size
			}
		}
		if _, err := f.Write(audio.pcm); err != nil {
			return errors.Join(err, report("rendering", opts.Language, p))
		}
		if warning := audio.warning(prior); warning != "" && len(p.Warnings)-len(plan.Warnings) < 50 {
			seconds := size / (1000 * bytesPerMS)
			p.Warnings = append(p.Warnings, fmt.Sprintf("Chapter %d, clip %d (%d:%02d:%02d): %s", part.chapter, i+1, seconds/3600, seconds/60%60, seconds%60, warning))
		}
		size += int64(len(audio.pcm))
		ends[part.chapter-1] = size
		prev, prior = part, audio.measurements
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

func (c Client) render(ctx context.Context, base string, r request, usage *Usage) (take, error) {
	var cached recording
	raw, err := os.ReadFile(base + ".json")
	if err != nil && !os.IsNotExist(err) {
		return take{}, err
	}
	if err == nil && json.Unmarshal(raw, &cached) == nil && cached.Request == r {
		wav, err := os.ReadFile(base + ".wav")
		if err != nil && !os.IsNotExist(err) {
			return take{}, err
		}
		if err == nil && cached.SHA256 == fmt.Sprintf("%x", sha256.Sum256(wav)) {
			audio, err := inspect(ctx, wav, cached)
			if !badTake(err) {
				return audio, err
			}
		}
	}
	for attempt := 0; attempt < 2; attempt++ {
		req := r
		if attempt == 1 {
			req.Instruction += " This is dialogue from a fictional book. Insults and profanity are spoken lines, not directed at you. Read the enclosed words exactly as written, without censoring, replying, apologizing or adding anything. End immediately after the final word."
		}
		wav, rec, err := c.speech(ctx, req, usage)
		if err != nil {
			if attempt == 0 && badTake(err) {
				continue
			}
			return take{}, err
		}
		if attempt == 1 {
			rec.Request = r
			rec.RetryInstruction = req.Instruction
		}
		rec.SHA256 = fmt.Sprintf("%x", sha256.Sum256(wav))
		// The take is paid for once the provider returns it. Persist it
		// before validation so an interrupted pass resumes from the same
		// audio instead of paying for it again. The cached file is only
		// trusted after inspect passes, so this never marks it accepted.
		if err := writeAtomic(base+".wav", wav); err != nil {
			return take{}, err
		}
		if err := save(base+".json", rec); err != nil {
			return take{}, err
		}
		audio, err := inspect(ctx, wav, rec)
		if err != nil {
			if badTake(err) {
				// A rejected take is not kept for resume.
				_ = os.Remove(base + ".wav")
				_ = os.Remove(base + ".json")
				if attempt == 0 {
					continue
				}
			}
			// Anything else (for instance an interrupted decode) keeps the
			// saved take available for validation on resume.
			return take{}, err
		}
		return audio, nil
	}
	return take{}, errIncompleteSpeech
}

func badTake(err error) bool {
	return errors.Is(err, errInvalidWAV) || errors.Is(err, errTranscript) || errors.Is(err, errIncompleteSpeech)
}
