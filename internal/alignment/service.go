// Package alignment coordinates private audiobook preparation.
package alignment

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/google/uuid"
)

const Algorithm = "small-int8-v1"

var ErrChanged = errors.New("source changed")

type Files interface {
	OpenBook(context.Context, store.CatalogBook) (*os.File, int64, error)
	OpenAudiobook(context.Context, store.CatalogAudiobook) (*os.File, int64, error)
}

type Service struct {
	St      store.Store
	Files   Files
	seen    atomic.Int64
	windows atomic.Int64
	page    atomic.Pointer[resultCache]
}

func (s *Service) WindowOnline() bool { return time.Now().Unix()-s.windows.Load() < 90 }
func (s *Service) Online() bool       { return time.Now().Unix()-s.seen.Load() < 90 }

type Source struct {
	Window     *store.AlignmentJob `json:"window,omitempty"`
	Match      *Passage            `json:"match,omitempty"`
	mapping    audiomap.Mapping
	Name       string              `json:"source"`
	ID         string              `json:"recording_id"`
	Revision   string              `json:"source_revision"`
	Duration   int64               `json:"duration_ms"`
	Language   string              `json:"language"`
	Job        *store.AlignmentJob `json:"job,omitempty"`
	Prepared   *store.AlignmentJob `json:"prepared,omitempty"`
	Problem    string              `json:"unavailable,omitempty"`
	book       store.CatalogBook
	native     store.CatalogAudiobook
	generation string
}

type Request struct {
	Mode      string          `json:"mode"`
	AudioMS   *int64          `json:"audio_ms"`
	Locator   json.RawMessage `json:"locator"`
	automatic bool

	Source    string `json:"source"`
	Recording string `json:"recording_id"`
	Revision  string `json:"source_revision"`
	Language  string `json:"language"`
}

func (s *Service) source(ctx context.Context, user, book, name string) (Source, error) {
	b, e := s.St.CatalogBookByID(ctx, user, book)
	v := Source{Name: name, book: b}
	if e != nil || b.Status != store.BookActive {
		return v, store.ErrNotFound
	}
	if name != "native" {
		return v, store.ErrNotFound
	}
	l, a, e := s.St.BookAudiobookByBookID(ctx, user, book)
	if e != nil {
		return v, e
	}
	var mapping audiomap.Mapping
	if json.Unmarshal(l.MappingJSON, &mapping) != nil || len(mapping.Segments) == 0 ||
		a.Status != store.BookActive || l.State != store.BookAudiobookActive ||
		l.EditionSHA != b.ContentSHA256 || l.AudiobookSHA != a.ContentSHA256 ||
		l.MappingKey != audiomap.CatalogMappingKey(b, a) {
		v.Problem = "No active chapter mapping"
		return v, ErrChanged
	}
	f, _, err := s.Files.OpenAudiobook(ctx, a)
	if err != nil {
		return v, ErrChanged
	}
	f.Close()
	v.ID = a.ID
	v.Revision = a.ContentSHA256
	v.Duration = int64(a.DurationSeconds * 1000)
	v.generation = l.MappingKey
	v.native = a
	v.mapping = mapping
	if a.SizeBytes <= 0 || a.SizeBytes > 32<<30 || v.Duration <= 0 || v.Duration > 360000000 {
		return v, ErrChanged
	}
	return v, nil
}

func (s *Service) manifest(ctx context.Context, v Source) (epub.SentenceManifest, error) {
	f, size, e := s.Files.OpenBook(ctx, v.book)
	if e != nil {
		return epub.SentenceManifest{}, ErrChanged
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, io.NewSectionReader(f, 0, size)); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != v.book.ContentSHA256 {
		return epub.SentenceManifest{}, ErrChanged
	}
	p, e := epub.OpenPublication(ctx, f, size, epub.DefaultLimits())
	if e != nil {
		return epub.SentenceManifest{}, ErrChanged
	}
	return p.Sentences(ctx)
}

func (v Source) matches(j store.AlignmentJob) bool {
	a := j.Spec
	return a.Algorithm == Algorithm && a.Edition == v.book.ContentSHA256 &&
		a.Recording == v.ID && a.Revision == v.Revision && a.Peer == "" &&
		(a.Generation == v.generation || a.Window == nil && (j.State == "ready" || j.State == "partial"))
}

func (s *Service) List(ctx context.Context, user, book, only string) []Source {
	const name = "native"
	if only != "" && only != name {
		return []Source{}
	}
	v, e := s.source(ctx, user, book, name)
	if errors.Is(e, store.ErrNotFound) {
		return []Source{}
	}
	if e != nil {
		if v.Problem == "" {
			v.Problem = "Recording unavailable"
		}
		return []Source{v}
	}
	j, e := s.St.AlignmentQueue().Find(ctx, user, book, name, "")
	if e == nil && v.matches(j) {
		v.Job = &j
		v.Language = j.Spec.Language
	}
	if v.Job == nil || v.Job.State != "ready" && v.Job.State != "partial" {
		ready, e := s.St.AlignmentQueue().Prepared(ctx, user, book, name, v.book.ContentSHA256, v.ID, v.Revision, "")
		if e == nil && v.matches(ready) {
			v.Prepared = &ready
		}
	}
	if w, err := s.St.AlignmentQueue().LastWindow(ctx, user, book, name); err == nil && v.matches(w) {
		v.Window = &w
		if v.Job == nil || w.Updated > v.Job.Updated {
			v.Language = w.Spec.Language
		}
		if w.State == "ready" {
			v.Match = s.windowPassage(ctx, w, v)
		}
	}
	if v.Language == "" {
		f, size, err := s.Files.OpenBook(ctx, v.book)
		if err == nil {
			p, err := epub.OpenPublication(ctx, f, size, epub.DefaultLimits())
			if err == nil && len(p.Manifest.Metadata.Languages) > 0 {
				v.Language = strings.ToLower(strings.Split(p.Manifest.Metadata.Languages[0], "-")[0])
			}
			f.Close()
		}
	}
	return []Source{v}
}

func (s *Service) Submit(ctx context.Context, user, book string, r Request) (store.AlignmentJob, error) {
	var empty store.AlignmentJob
	if string(r.Locator) == "null" {
		r.Locator = nil
	}
	if r.Mode != "" && r.Mode != "full" && r.Mode != "window" || r.Mode != "window" && (r.AudioMS != nil || len(r.Locator) > 0) {
		return empty, store.ErrInvalidInput
	}
	if r.Language != "en" && r.Language != "fr" {
		return empty, store.ErrInvalidInput
	}
	v, e := s.source(ctx, user, book, r.Source)
	if e != nil {
		return empty, e
	}
	if v.ID != r.Recording || v.Revision != r.Revision {
		return empty, ErrChanged
	}
	m, e := s.manifest(ctx, v)
	if e != nil {
		return empty, store.ErrInvalidInput
	}
	spec := store.AlignmentSpec{
		User: user, Book: book, Source: r.Source, Recording: v.ID,
		Revision: v.Revision, Generation: v.generation,
		Edition: v.book.ContentSHA256, Duration: v.Duration, Language: r.Language,
		Manifest: m.Digest, Count: len(m.Sentences), Algorithm: Algorithm,
	}
	if r.Mode == "window" {
		return s.submitWindow(ctx, v, r, m, spec)
	}
	return s.St.AlignmentQueue().Submit(ctx, uuid.NewString(), spec)
}

func (s *Service) verify(ctx context.Context, j store.AlignmentJob) (Source, error) {
	v, e := s.source(ctx, j.Spec.User, j.Spec.Book, j.Spec.Source)
	if e != nil {
		return v, e
	}
	if !v.matches(j) {
		return v, ErrChanged
	}
	return v, nil
}

// Timing pages share a single, short-lived decoded map. Each request still
// verifies the reader, grants and source before using it.
type resultCache struct {
	id       string
	manifest epub.SentenceManifest
	cues     []Cue
}

type Cue = [4]int64
type Passage struct {
	epub.Sentence
	Index      int64 `json:"sentence"`
	StartMS    int64 `json:"start_ms"`
	EndMS      int64 `json:"end_ms"`
	Confidence int64 `json:"confidence"`
}

func (s *Service) Result(ctx context.Context, j store.AlignmentJob, v Source, offset int) (any, error) {
	if j.State != "ready" && j.State != "partial" {
		return nil, ErrChanged
	}
	cached := s.page.Load()
	if cached == nil || cached.id != j.ID {
		data, e := s.St.AlignmentQueue().Result(ctx, j.ID, j.Spec.User)
		if e != nil {
			return nil, e
		}
		m, e := s.manifest(ctx, v)
		if e != nil || m.Digest != j.Spec.Manifest {
			return nil, ErrChanged
		}
		cached = &resultCache{id: j.ID, manifest: m}
		if err := json.Unmarshal([]byte(data), &cached.cues); err != nil {
			return nil, err
		}
		s.page.Store(cached)
		id := j.ID
		time.AfterFunc(time.Minute, func() {
			if v := s.page.Load(); v != nil && v.id == id {
				s.page.CompareAndSwap(v, nil)
			}
		})
	} else {
		f, _, err := s.Files.OpenBook(ctx, v.book)
		if err != nil {
			return nil, ErrChanged
		}
		f.Close()
	}
	m, cues := cached.manifest, cached.cues
	if offset < 0 || offset >= len(cues) {
		return nil, store.ErrInvalidInput
	}
	var out []Passage
	for _, c := range cues[offset:min(len(cues), offset+500)] {
		if c[0] < 0 || c[0] >= int64(len(m.Sentences)) {
			return nil, ErrChanged
		}
		sentence := m.Sentences[c[0]]
		if len(out) > 0 && sentence.Href != out[0].Href {
			break
		}
		out = append(out, Passage{sentence, c[0], c[1], c[2], c[3]})
	}
	next := offset + len(out)
	if next == len(cues) {
		next = 0
	}
	return map[string]any{
		"version": 1, "algorithm": Algorithm, "manifest": m.Digest,
		"epub": j.Spec.Edition, "source": v.Name, "recording_id": v.ID,
		"source_revision": v.Revision, "duration_ms": v.Duration,
		"coverage": float64(len(cues)) / float64(j.Spec.Count), "cues": out, "next": next,
	}, nil
}

func (s *Service) Job(ctx context.Context, user, book, id string) (store.AlignmentJob, Source, error) {
	j, e := s.St.AlignmentQueue().Find(ctx, user, book, "", id)
	if e != nil {
		return j, Source{}, e
	}
	v, e := s.verify(ctx, j)
	return j, v, e
}

func validate(j *store.AlignmentJob, cues []Cue) (string, error) {
	var end int64
	prev := int64(-1)
	if len(cues) == 0 {
		return "", store.ErrInvalidInput
	}
	for _, c := range cues {
		if c[0] <= prev || c[0] >= int64(j.Spec.Count) || c[1] < end || c[2] <= c[1] || c[2] > j.Spec.Duration || c[3] < 80 || c[3] > 100 {
			return "", store.ErrInvalidInput
		}
		prev, end = c[0], c[2]
	}
	j.Percent = 100
	j.Coverage = 100 * len(cues) / j.Spec.Count
	j.State = "ready"
	if j.Coverage < 95 {
		j.State = "partial"
	}
	data, e := json.Marshal(cues)
	return string(data), e
}
