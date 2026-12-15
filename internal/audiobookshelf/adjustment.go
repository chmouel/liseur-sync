package audiobookshelf

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

const (
	maxOffset = 0.10
	edge      = 0.125
)

var (
	ErrNoAnchor         = errors.New("no reading position inside the chapter")
	ErrDifferentChapter = errors.New("audio is outside the current chapter")
	ErrOffset           = errors.New("offset exceeds ten percentage points")
)

// Fade out the shift at both ends. Keeping edge > maxOffset makes the
// mapping strictly increasing, including the first and last seconds.
func weight(f float64) float64 {
	return min(1, f/edge, (1-f)/edge)
}

func (m Mapping) audioFraction(f float64) float64 {
	return f + m.Offset*weight(f)
}

func (m Mapping) bookFraction(f float64) float64 {
	switch {
	case f < edge+m.Offset:
		return lerp(f, 0, edge+m.Offset, 0, edge)
	case f > 1-edge+m.Offset:
		return lerp(f, 1-edge+m.Offset, 1, 1-edge, 1)
	default:
		return f - m.Offset
	}
}

type AdjustmentView struct {
	Holding                   bool
	Seq                       int64
	Chapter                   string
	Start, Duration, Fraction float64
}

func adjustmentView(row ItemView, head workHead, now time.Time) AdjustmentView {
	op := head.position
	m := row.Mapping
	view := AdjustmentView{Holding: m.HoldUntil > now.UnixMilli()}
	if m.Transcribed || op.Seq == 0 || op.EditionSHA != nil && *op.EditionSHA != row.Link.EditionSHA {
		return view
	}
	// Always measure from the uncorrected reading point, even when recalibrating.
	m.Offset = 0
	at, ok, _ := m.ToAudioLocator(op.Progression, op.LocatorJSON)
	if !ok {
		return view
	}
	seg, ok := m.segmentAt(at, true)
	if !ok || seg.AudioEnd <= seg.AudioStart {
		return view
	}
	view.Start, view.Duration = seg.AudioStart, seg.AudioEnd-seg.AudioStart
	view.Chapter = seg.Label
	view.Fraction = (at - seg.AudioStart) / view.Duration
	if view.Fraction > 0 && view.Fraction < 1 {
		view.Seq = head.seq
	}
	return view
}

// SecondsPerPoint also accounts for the taper near a chapter boundary.
func (a AdjustmentView) SecondsPerPoint() float64 {
	return weight(a.Fraction) * a.Duration / 100
}

type AdjustmentRequest struct {
	Book, Item, Generation, Action string
	Seq                            int64
	Points                         float64
}

func (s *Service) Adjust(ctx context.Context, user string, r AdjustmentRequest) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	row, err := s.BookView(ctx, user, r.Book)
	if err != nil {
		return err
	}
	if row == nil || row.Link == nil || row.Link.ItemID != r.Item || row.Link.Generation != r.Generation ||
		row.Link.State != store.AudiobookLinkActive || row.AudioMissing {
		return store.ErrConflict
	}
	l, m, view := *row.Link, row.Mapping, row.Adjustment
	if m.Transcribed || len(m.Segments) == 0 || row.Item.ID != l.ItemID || l.MappingKey != ChaptersKey(l.EditionSHA, row.Item.Chapters, row.Item.Duration, l.ConfirmedLinear) {
		return store.ErrConflict
	}
	expected := int64(-1)
	switch r.Action {
	case "offset":
		if view.Holding {
			return store.ErrConflict
		}
		m.Offset = r.Points / 100
		m.HoldUntil = 0
	case "calibrate", "match":
		if view.Seq == 0 {
			return ErrNoAnchor
		}
		if r.Seq != view.Seq || view.Holding != (r.Action == "match") {
			return store.ErrConflict
		}
		expected = r.Seq
		if r.Action == "calibrate" {
			m.HoldUntil = time.Now().Add(10 * time.Minute).UnixMilli()
			break
		}
		p := row.RemoteProgress
		if p == nil || p.IsFinished || p.CurrentTime <= view.Start || p.CurrentTime >= view.Start+view.Duration {
			return ErrDifferentChapter
		}
		m.Offset = ((p.CurrentTime-view.Start)/view.Duration - view.Fraction) / weight(view.Fraction)
		m.HoldUntil = 0
	case "resume":
		m.HoldUntil = 0
	default:
		return store.ErrInvalidInput
	}
	if !finite(m.Offset) || math.Abs(m.Offset) > maxOffset+1e-12 {
		return ErrOffset
	}
	m.Offset = max(-maxOffset, min(m.Offset, maxOffset))
	if err = s.readyBook(ctx, user, l, expected, false); err != nil {
		return err
	}
	l.Mapping, err = json.Marshal(m)
	if err != nil {
		return err
	}
	return s.Store.AdjustAudiobookMapping(ctx, user, l)
}
