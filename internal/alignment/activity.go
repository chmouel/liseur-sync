package alignment

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/store"
)

type activity struct {
	AudioMS              *int64
	Locator              json.RawMessage `json:",omitempty"`
	Progress             float64
	Chapter              string
	Observed, Since, Due int64
}

func (a activity) advance(prev activity) activity {
	listening := a.AudioMS != nil && prev.AudioMS != nil
	readingBook := a.AudioMS == nil && prev.AudioMS == nil
	if a.Observed <= prev.Observed || listening && *a.AudioMS == *prev.AudioMS || readingBook && a.Progress == prev.Progress && string(a.Locator) == string(prev.Locator) {
		return prev
	}
	a.Since = prev.Since
	if a.Since == 0 || a.Observed-prev.Observed >= 90000 {
		a.Since = a.Observed
	}
	a.Due = min(a.Since+300000, a.Observed+90000)
	if prev.Due > 0 && prev.Due <= prev.Observed {
		a.Due = a.Observed
	}
	if prev.Observed > 0 && (a.Chapter != prev.Chapter || listening && math.Abs(float64(*a.AudioMS-*prev.AudioMS)) >= 120000 || readingBook && math.Abs(a.Progress-prev.Progress) >= 0.02) {
		a.Due = a.Observed
	}
	return a
}

func (s *Service) previous(ctx context.Context, user, book, source, generation string) activity {
	data, err := s.St.AlignmentQueue().LastActivity(ctx, user, book, source, generation)
	var a activity
	if err == nil {
		_ = json.Unmarshal([]byte(data), &a)
	}
	return a
}

func (s *Service) observe(ctx context.Context, user, book, source, generation string, a activity) error {
	prev := s.previous(ctx, user, book, source, generation)
	a = a.advance(prev)
	if a.Observed == prev.Observed {
		return nil
	}
	data, _ := json.Marshal(a)
	return s.St.AlignmentQueue().Observe(ctx, store.AlignmentActivity{
		User: user, Book: book, Source: source, Generation: generation, Observed: a.Observed, Due: a.Due, Payload: string(data),
	})
}

func (s *Service) ObserveAudio(ctx context.Context, user, book, source, generation string, ms int64, mapping audiomap.Mapping) error {
	_, seg, ok := mapping.ToBook(float64(ms) / 1000)
	if !ok {
		return store.ErrInvalidInput
	}
	return s.observe(ctx, user, book, source, generation, activity{Observed: time.Now().UnixMilli(), AudioMS: &ms, Chapter: seg.Href + seg.Label})
}

func (s *Service) NativeTime(ctx context.Context, user, book, id, revision string, ms int64) error {
	v, e := s.source(ctx, user, book, "native")
	if e != nil {
		return e
	}
	if id != v.ID || revision != v.Revision || ms < 0 || ms >= v.Duration {
		return store.ErrInvalidInput
	}
	return s.ObserveAudio(ctx, user, book, v.Name, v.generation, ms, v.mapping)
}

func reading(op store.Op) activity {
	if op.Origin == store.OriginAudiobookshelf || op.Origin == store.OriginAudiobook || op.Coverage != "" {
		return activity{}
	}
	var l location
	raw := op.LocatorJSON
	if json.Unmarshal(raw, &l) != nil || l.Href == "" && l.Locations.TotalProgression == nil {
		l.Locations.TotalProgression = &op.Progression
		raw, _ = json.Marshal(l)
	}
	return activity{Observed: op.ReceivedAt.UnixMilli(), Locator: raw, Chapter: l.Href, Progress: op.Progression}
}

func (s *Service) current(ctx context.Context, user, book string, v Source) activity {
	a := s.previous(ctx, user, book, v.Name, v.generation)
	if uw, e := s.St.UserBookWork(ctx, user, book); e == nil {
		if ops, e := s.St.Positions(ctx, user, uw.WorkID, 1); e == nil && len(ops) > 0 && (ops[0].EditionSHA == nil || *ops[0].EditionSHA == v.book.ContentSHA256) {
			if b := reading(ops[0]); b.Observed > a.Observed {
				a = b
			}
		}
	}
	return a
}

// Observe committed ebook positions from all sync clients. Audio imports and
// player-generated positions are handled by their exact time reports instead.
func (s *Service) recent(ctx context.Context, now time.Time) error {
	entries, e := s.St.AlignmentQueue().RecentReading(ctx, now.Add(-time.Minute))
	if e != nil {
		return e
	}
	for _, v := range entries {
		ops, e := s.St.Positions(ctx, v.User, v.Work, 1)
		if e != nil || len(ops) == 0 || ops[0].EditionSHA != nil && *ops[0].EditionSHA != v.Edition {
			continue
		}
		a := reading(ops[0])
		if a.Observed <= 0 {
			continue
		}
		if e = s.observe(ctx, v.User, v.Book, "native", v.Native, a); e != nil {
			return e
		}
	}
	return nil
}

// Schedule enqueues due searches without changing reading positions.
func (s *Service) Schedule(ctx context.Context, now time.Time) error {
	if e := s.recent(ctx, now); e != nil {
		return e
	}
	// Only a worker that can align an excerpt may be given one. With none
	// connected the activity keeps its due time, so the next worker to
	// appear picks the work up instead of losing it.
	if !s.WindowOnline() {
		return nil
	}
	q := s.St.AlignmentQueue()
	due, e := q.Due(ctx, now)
	if e != nil {
		return e
	}
	for _, p := range due {
		var a activity
		if e = json.Unmarshal([]byte(p.Payload), &a); e != nil {
			return e
		}
		e = nil
		for _, v := range s.List(ctx, p.User, p.Book, p.Source) {
			if v.Problem != "" || v.generation != p.Generation || v.Language != "en" && v.Language != "fr" {
				continue
			}
			_, e = s.Submit(ctx, p.User, p.Book, Request{Source: p.Source, Recording: v.ID, Revision: v.Revision, Language: v.Language, Mode: "window", AudioMS: a.AudioMS, Locator: a.Locator, automatic: true})
			if e != nil && !errors.Is(e, store.ErrQueueFull) {
				slog.Warn("automatic alignment unavailable", "source", p.Source)
			}
		}
		if errors.Is(e, store.ErrQueueFull) {
			continue
		}
		a.Due = 0
		if now.UnixMilli() < a.Observed+90000 {
			a.Due = a.Observed + 90000
		}
		a.Since = now.UnixMilli()
		data, _ := json.Marshal(a)
		p.Due, p.Payload = a.Due, string(data)
		if e = q.Scheduled(ctx, p); e != nil {
			return e
		}
	}
	return nil
}
