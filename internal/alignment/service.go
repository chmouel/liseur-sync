// Package alignment coordinates private, user-requested audiobook preparation.
package alignment

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/google/uuid"
)

const Algorithm = "small-int8-v1"

var ErrChanged = errors.New("source changed")
var ErrTemporary = errors.New("recording unavailable")

type Files interface {
	OpenBook(context.Context, store.CatalogBook) (*os.File, int64, error)
	OpenAudiobook(context.Context, store.CatalogAudiobook) (*os.File, int64, error)
}

type Service struct {
	St    store.Store
	Files Files
	ABS   *audiobookshelf.Service
	seen  atomic.Int64
	page  atomic.Pointer[resultCache]
}

func (s *Service) Online() bool { return time.Now().Unix()-s.seen.Load() < 90 }

type Source struct {
	Name             string              `json:"source"`
	ID               string              `json:"recording_id"`
	Revision         string              `json:"source_revision"`
	Duration         int64               `json:"duration_ms"`
	Language         string              `json:"language"`
	Job              *store.AlignmentJob `json:"job,omitempty"`
	Prepared         *store.AlignmentJob `json:"prepared,omitempty"`
	Problem          string              `json:"unavailable,omitempty"`
	book             store.CatalogBook
	native           store.CatalogAudiobook
	tracks           []audiobookshelf.AudioFile
	peer, generation string
}

type Request struct {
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
	switch name {
	case "native":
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
		v.tracks = []audiobookshelf.AudioFile{{Size: a.SizeBytes, Duration: a.DurationSeconds}}
	case "audiobookshelf":
		if s.ABS == nil || !s.ABS.Cfg.Enabled {
			return v, store.ErrNotFound
		}
		u, e := s.St.UserByName(ctx, s.ABS.Cfg.Account)
		if e != nil || u.ID != user || u.DisabledAt != nil {
			return v, store.ErrNotFound
		}
		me, e := s.ABS.Client.Me(ctx)
		if e != nil {
			return v, ErrTemporary
		}
		v.peer = audiobookshelf.PeerIdentity(s.ABS.Cfg.BaseURL, me.ID)
		links, e := s.St.AudiobookLinks(ctx, user, v.peer)
		if e != nil {
			return v, e
		}
		for _, l := range links {
			if l.BookID != book {
				continue
			}
			if l.State != "active" || l.EditionSHA != b.ContentSHA256 {
				v.Problem = "Confirm the link in Audiobookshelf settings"
				return v, ErrChanged
			}
			v.ID = l.ItemID
			v.generation = l.Generation
			break
		}
		if v.ID == "" {
			return v, store.ErrNotFound
		}
		item, e := s.ABS.Client.Item(ctx, v.ID)
		if e != nil || item.ID != v.ID {
			return v, ErrTemporary
		}
		if item.IncompleteAudio {
			return v, ErrChanged
		}
		sort.SliceStable(item.AudioFiles, func(i, j int) bool { return item.AudioFiles[i].Index < item.AudioFiles[j].Index })
		h := sha256.New()
		fmt.Fprint(h, item.UpdatedAt)
		for _, f := range item.AudioFiles {
			if f.Excluded {
				continue
			}
			if _, err := strconv.ParseUint(f.Ino, 10, 64); err != nil {
				return v, ErrChanged
			}
			duration := int64(f.Duration * 1000)
			fmt.Fprintf(h, "\n%s:%d:%d:%d", f.Ino, f.Size, int64(f.MTime), duration)
			v.Duration += duration
			v.tracks = append(v.tracks, f)
		}
		v.Revision = fmt.Sprintf("%x", h.Sum(nil))
	default:
		return v, store.ErrNotFound
	}
	var size int64
	for _, f := range v.tracks {
		if f.Size <= 0 || f.Size > 32<<30 || f.Duration < 0.001 || f.Duration > 360000 {
			return v, ErrChanged
		}
		size += f.Size
	}
	if len(v.tracks) > 4096 || size > 32<<30 || v.Duration <= 0 || v.Duration > 360000000 {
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
		a.Recording == v.ID && a.Revision == v.Revision && a.Peer == v.peer &&
		(a.Generation == v.generation || j.State == "ready" || j.State == "partial")
}

func (s *Service) List(ctx context.Context, user, book, only string) []Source {
	list := []Source{}
	for _, name := range []string{"native", "audiobookshelf"} {
		if only != "" && name != only {
			continue
		}
		v, e := s.source(ctx, user, book, name)
		if errors.Is(e, store.ErrNotFound) {
			continue
		}
		if e != nil {
			if errors.Is(e, ErrTemporary) {
				j, err := s.St.AlignmentQueue().Find(ctx, user, book, name, "")
				if err == nil && (j.State == "queued" || j.State == "running") {
					v.Job = &j
				}
			}
			if v.Problem == "" {
				v.Problem = "Recording unavailable"
			}
			list = append(list, v)
			continue
		}
		j, e := s.St.AlignmentQueue().Find(ctx, user, book, name, "")
		if e == nil && v.matches(j) {
			v.Job = &j
			v.Language = j.Spec.Language
		}
		if v.Job == nil || v.Job.State != "ready" && v.Job.State != "partial" {
			ready, e := s.St.AlignmentQueue().Prepared(ctx, user, book, name, v.book.ContentSHA256, v.ID, v.Revision, v.peer)
			if e == nil && v.matches(ready) {
				v.Prepared = &ready
			}
		}
		if v.Language == "" && only == "" {
			f, size, err := s.Files.OpenBook(ctx, v.book)
			if err == nil {
				p, err := epub.OpenPublication(ctx, f, size, epub.DefaultLimits())
				if err == nil && len(p.Manifest.Metadata.Languages) > 0 {
					v.Language = strings.ToLower(strings.Split(p.Manifest.Metadata.Languages[0], "-")[0])
				}
				f.Close()
			}
		}
		list = append(list, v)
	}
	return list
}

func (s *Service) Submit(ctx context.Context, user, book string, r Request) (store.AlignmentJob, error) {
	var empty store.AlignmentJob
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
	return s.St.AlignmentQueue().Submit(ctx, uuid.NewString(), store.AlignmentSpec{
		User: user, Book: book, Source: r.Source, Recording: v.ID,
		Revision: v.Revision, Peer: v.peer, Generation: v.generation,
		Edition: v.book.ContentSHA256, Duration: v.Duration, Language: r.Language,
		Manifest: m.Digest, Count: len(m.Sentences), Algorithm: Algorithm,
	})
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

type Cue [4]int64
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
