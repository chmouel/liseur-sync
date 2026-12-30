package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type character struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	Hint    string   `json:"hint"`
	Voice   string   `json:"voice"`
}

type segment struct {
	Delivery  string `json:"delivery,omitempty"`
	ID        int    `json:"id"`
	Chapter   int    `json:"chapter"`
	Href      string `json:"href"`
	Paragraph int    `json:"paragraph"`
	Start     int    `json:"start_utf16"`
	Speaker   string `json:"speaker"`
	Text      string `json:"text"`
}

type plan struct {
	// Plans without directions must keep their original, paid speech requests.
	Directed bool        `json:"directed,omitempty"`
	Cast     []character `json:"cast"`
	Segments []segment   `json:"segments"`
	Warnings []string    `json:"warnings,omitempty"`
}

type fragment struct {
	Speaker string
	Text    string
}

type analysis struct {
	Characters []character
	Paragraphs []struct {
		ID        int
		Delivery  string
		Fragments []fragment
	}
}

func (c Client) prepare(ctx context.Context, dir string, paragraphs []paragraph, o Options, p *Progress, report reportFunc) (*plan, error) {
	file := filepath.Join(dir, "plan.json")
	pl := plan{Cast: []character{{ID: "narrator", Name: "Narrator", Voice: voices[0]}}}
	raw, err := os.ReadFile(file)
	if err == nil {
		if err := json.Unmarshal(raw, &pl); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	} else {
		pl.Directed = true
	}
	p.Warnings = pl.Warnings
	next, err := pl.checkpoint(paragraphs)
	if err != nil {
		return nil, err
	}
	if o.Narrator != "" {
		pl.Cast[0].Voice = o.Narrator
	}
	if v := o.Voices["narrator"]; v != "" {
		pl.Cast[0].Voice = v
	}
	for next < len(paragraphs) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		first := paragraphs[next]
		end := next + 1
		size := len(first.Text)
		for end < len(paragraphs) && paragraphs[end].chapter == first.chapter && size+len(paragraphs[end].Text) <= 8000 {
			size += len(paragraphs[end].Text)
			end++
		}
		block := paragraphs[next:end]
		p.Chapter = first.chapter
		var result *analysis
		if !o.SingleVoice {
			if err := report("analyzing", o.Language, *p); err != nil {
				return nil, err
			}
			var preceding, delivery string
			if next > 0 && paragraphs[next-1].chapter == first.chapter {
				delivery = pl.Segments[len(pl.Segments)-1].Delivery
				r := []rune(paragraphs[next-1].Text)
				preceding = string(r[max(0, len(r)-500):])
			}
			// A pathological single paragraph can exceed the structured output limit.
			if size <= 32000 {
				result, err = c.analyze(ctx, o.Language, preceding, delivery, pl.Cast, block, &p.Usage)
				if err != nil {
					_ = report("analyzing", o.Language, *p)
					return nil, err
				}
			}
			if result == nil {
				pl.Warnings = append(pl.Warnings, fmt.Sprintf("Chapter %d, paragraphs %d–%d: using narrator after invalid or oversized analysis", first.chapter, first.ID, end))
				p.Warnings = pl.Warnings
			}
		}
		pl.appendBlock(block, result)
		next = end
		if !o.SingleVoice {
			if err := save(file, &pl); err != nil {
				return nil, err
			}
			if err := report("analyzing", o.Language, *p); err != nil {
				return nil, err
			}
		}
	}
	for i, person := range pl.Cast {
		for _, key := range append([]string{person.ID, person.Name}, person.Aliases...) {
			if voice := o.Voices[key]; voice != "" {
				pl.Cast[i].Voice = voice
				break
			}
		}
	}
	if err := save(file, &pl); err != nil {
		return nil, err
	}
	return &pl, nil
}

// Only resume after a complete prefix of the canonical paragraphs.
func (pl *plan) checkpoint(paragraphs []paragraph) (int, error) {
	speakers := map[string]bool{}
	for _, c := range pl.Cast {
		if !slices.Contains(voices, c.Voice) {
			return 0, errors.New("invalid saved voice")
		}
		speakers[c.ID] = true
	}
	next, offset := 0, 0
	for _, s := range pl.Segments {
		if next >= len(paragraphs) || !speakers[s.Speaker] || s.Text == "" {
			return 0, errors.New("invalid segment in saved plan")
		}
		para := paragraphs[next]
		if s.Paragraph != para.ID || s.Chapter != para.chapter || s.Href != para.href || !strings.HasPrefix(para.Text[offset:], s.Text) {
			return 0, errors.New("saved plan differs from EPUB")
		}
		offset += len(s.Text)
		if offset == len(paragraphs[next].Text) {
			next++
			offset = 0
		}
	}
	if offset != 0 || len(pl.Cast) == 0 || pl.Cast[0].ID != "narrator" {
		return 0, errors.New("incomplete saved plan")
	}
	return next, nil
}

// Index zero is always the narrator, including for unresolved speakers.
func (pl *plan) updateCast(updates []character) map[string]int {
	known := map[string]int{}
	for i, person := range pl.Cast {
		for _, name := range append([]string{person.ID, person.Name}, person.Aliases...) {
			known[strings.ToLower(name)] = i
		}
	}
	pool := slices.DeleteFunc(slices.Clone(voices), func(v string) bool { return v == pl.Cast[0].Voice })
	for _, person := range updates {
		id, name := strings.ToLower(person.ID), strings.ToLower(person.Name)
		if id == "" || name == "" || id == "narrator" || id == "unknown" || name == "unknown" {
			continue
		}
		i := known[id]
		if i == 0 {
			i = known[name]
		}
		if i == 0 {
			i = len(pl.Cast)
			person.Voice = pool[(i-1)%len(pool)]
			pl.Cast = append(pl.Cast, person)
		}
		known[id] = i
		current := &pl.Cast[i]
		for _, alias := range append([]string{person.Name}, person.Aliases...) {
			if alias == "" {
				continue
			}
			known[strings.ToLower(alias)] = i
			if alias != current.Name && !slices.Contains(current.Aliases, alias) {
				current.Aliases = append(current.Aliases, alias)
			}
		}
	}
	known["narrator"] = 0
	known["unknown"] = 0
	return known
}

func (pl *plan) appendBlock(block []paragraph, a *analysis) {
	var known map[string]int
	if a != nil {
		known = pl.updateCast(a.Characters)
	}
	for i, para := range block {
		var delivery string
		frags := []fragment{{"narrator", para.Text}}
		if a != nil {
			frags = a.Paragraphs[i].Fragments
			delivery = a.Paragraphs[i].Delivery
		}
		pos := para.offset
		for _, f := range frags {
			speaker := pl.Cast[known[strings.ToLower(f.Speaker)]].ID
			pl.Segments = append(pl.Segments, segment{delivery, len(pl.Segments) + 1, para.chapter, para.href, para.ID, pos, speaker, f.Text})
			pos += utf16Length(f.Text)
		}
	}
}

func (a *analysis) valid(block []paragraph) bool {
	if len(a.Paragraphs) != len(block) {
		return false
	}
	for i, p := range a.Paragraphs {
		if p.ID != block[i].ID {
			return false
		}
		var text strings.Builder
		for _, f := range p.Fragments {
			if strings.TrimSpace(f.Text) == "" {
				return false
			}
			text.WriteString(f.Text)
		}
		if strings.ReplaceAll(text.String(), "\r\n", "\n") != block[i].Text {
			return false
		}
	}
	return true
}
