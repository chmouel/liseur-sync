package alignment

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/google/uuid"
)

var ErrNoPosition = errors.New("no recent position")

func href(s string) string {
	s = audiomap.CleanLocatorHref(s)
	if decoded, e := url.PathUnescape(s); e == nil {
		return decoded
	}
	return s
}

type location struct {
	Href      string
	Locations struct{ Progression, TotalProgression *float64 }
	Text      struct{ Highlight, Before, After string }
}

func sentenceAt(m epub.SentenceManifest, mapping audiomap.Mapping, raw []byte) (int, float64, bool) {
	var loc location
	if json.Unmarshal(raw, &loc) != nil {
		return 0, 0, false
	}
	for _, f := range []*float64{loc.Locations.Progression, loc.Locations.TotalProgression} {
		if f != nil && (*f < 0 || *f > 1) {
			return 0, 0, false
		}
	}
	for _, r := range mapping.Resources {
		if r.End <= r.Start {
			continue
		}
		if loc.Href != "" && href(loc.Href) != href(r.Href) {
			continue
		}
		f := -1.
		if loc.Href != "" && loc.Locations.Progression != nil {
			f = *loc.Locations.Progression
		} else if p := loc.Locations.TotalProgression; p != nil && *p >= r.Start && (*p < r.End || *p == 1 && r.End == 1) {
			f = (*p - r.Start) / (r.End - r.Start)
		}
		if loc.Href == "" && f < 0 {
			continue
		}
		first, last, match := -1, -1, -1
		quote := strings.Join(strings.Fields(loc.Text.Highlight), " ")
		key := href(r.Href)
		for i, s := range m.Sentences {
			if href(s.Href) != key {
				continue
			}
			if first < 0 {
				first = i
			}
			last = i
			if quote != "" && strings.Contains(s.Text, quote) {
				if match == -1 {
					match = i
				} else {
					match = -2
				}
			}
		}
		if first < 0 || m.Sentences[last].End == 0 {
			return 0, 0, false
		}
		if match >= 0 {
			f = float64(m.Sentences[match].Start) / float64(m.Sentences[last].End)
		} else if f >= 0 {
			match = first
			for match < last && float64(m.Sentences[match].End) <= f*float64(m.Sentences[last].End) {
				match++
			}
		} else {
			return 0, 0, false
		}
		return match, r.Start + f*(r.End-r.Start), true
	}
	return 0, 0, false
}

func passage(m epub.SentenceManifest, c [4]int64, mapping audiomap.Mapping) (*Passage, float64) {
	if c[0] < 0 || c[0] >= int64(len(m.Sentences)) {
		return nil, 0
	}
	s := m.Sentences[c[0]]
	p := &Passage{s, c[0], c[1], c[2], c[3]}
	last := int(c[0])
	for last+1 < len(m.Sentences) && m.Sentences[last+1].Href == s.Href {
		last++
	}
	for _, r := range mapping.Resources {
		if href(s.Href) == href(r.Href) {
			return p, r.Start + (r.End-r.Start)*float64(s.Start)/float64(m.Sentences[last].End)
		}
	}
	return p, -1
}

func findHit(cues [][4]int64, w *store.Window) *[4]int64 {
	var hit *[4]int64
	for _, c := range cues {
		if w.Sentence != nil && c[0] == int64(*w.Sentence) || w.Sentence == nil && c[1] <= w.Center && w.Center < c[2] {
			if hit != nil && hit[0] != c[0] {
				return nil
			}
			hit = &c
		}
	}
	return hit
}

func (s *Service) windowPassage(ctx context.Context, j store.AlignmentJob, v Source) *Passage {
	data, e := s.St.AlignmentQueue().Result(ctx, j.ID, j.Spec.User)
	var cues [][4]int64
	if e != nil || json.Unmarshal([]byte(data), &cues) != nil {
		return nil
	}
	hit := findHit(cues, j.Spec.Window)
	if hit == nil {
		return nil
	}
	m, e := s.manifest(ctx, v)
	if e != nil || m.Digest != j.Spec.Manifest {
		return nil
	}
	p, _ := passage(m, *hit, v.mapping)
	return p
}

func (s *Service) target(ctx context.Context, v Source, user, book string, r Request, m epub.SentenceManifest) (*store.Window, error) {
	if r.AudioMS != nil && len(r.Locator) != 0 {
		return nil, store.ErrInvalidInput
	}
	if r.AudioMS == nil && len(r.Locator) == 0 {
		a := s.current(ctx, user, book, v)
		if a.AudioMS == nil && len(a.Locator) == 0 {
			return nil, ErrNoPosition
		}
		r.AudioMS, r.Locator = a.AudioMS, a.Locator
	}
	w := &store.Window{Automatic: r.automatic}
	if r.AudioMS != nil {
		if *r.AudioMS < 0 || *r.AudioMS >= v.Duration {
			return nil, store.ErrInvalidInput
		}
		w.Center = *r.AudioMS
	} else {
		i, p, ok := sentenceAt(m, v.mapping, r.Locator)
		if !ok {
			return nil, store.ErrInvalidInput
		}
		t, ok := v.mapping.ToAudio(p)
		if !ok {
			return nil, ErrNoPosition
		}
		w.Sentence = &i
		w.Center = int64(t * 1000)
	}
	return w, nil
}

func (s *Service) submitWindow(ctx context.Context, v Source, r Request, m epub.SentenceManifest, spec store.AlignmentSpec) (store.AlignmentJob, error) {
	w, e := s.target(ctx, v, spec.User, spec.Book, r, m)
	if e != nil {
		return store.AlignmentJob{}, e
	}
	spec.Window = w
	q := s.St.AlignmentQueue()
	cues, e := q.Timings(ctx, spec)
	if e != nil {
		return store.AlignmentJob{}, e
	}
	hit := findHit(cues, w)
	if hit == nil && w.Sentence != nil {
		// Use the nearest known phrase to compensate for introductions and cuts.
		distance := math.MaxInt
		var nearest [4]int64
		for _, c := range cues {
			d := int(math.Abs(float64(int(c[0]) - *w.Sentence)))
			if d < distance || d == distance && c[0] < nearest[0] {
				nearest, distance = c, d
			}
		}
		if distance < 100 {
			_, p := passage(m, nearest, v.mapping)
			if t, ok := v.mapping.ToAudio(p); ok {
				w.Center = max(0, min(v.Duration-1, w.Center+nearest[1]-int64(t*1000)))
			}
		}
	}
	return q.SubmitWithHit(ctx, uuid.NewString(), spec, hit)
}

// Lookup never starts transcription or writes a position.
func (s *Service) Lookup(ctx context.Context, user, book, source string, audio *int64, locator []byte) (*Passage, float64) {
	q := s.St.AlignmentQueue()
	j, e := q.LastWindow(ctx, user, book, source)
	full, fe := q.Find(ctx, user, book, source, "")
	if e != nil && fe != nil {
		return nil, 0
	}
	v, e := s.source(ctx, user, book, source)
	if e != nil {
		return nil, 0
	}
	if !v.matches(j) || v.matches(full) && full.Updated > j.Updated {
		j = full
	}
	if !v.matches(j) {
		return nil, 0
	}
	m, e := s.manifest(ctx, v)
	if e != nil || m.Digest != j.Spec.Manifest {
		return nil, 0
	}
	w, e := s.target(ctx, v, user, book, Request{AudioMS: audio, Locator: locator}, m)
	if e != nil {
		return nil, 0
	}
	cues, e := q.Timings(ctx, j.Spec)
	if e != nil {
		return nil, 0
	}
	if c := findHit(cues, w); c != nil {
		p, f := passage(m, *c, v.mapping)
		if f >= 0 {
			return p, f
		}
	}
	return nil, 0
}
