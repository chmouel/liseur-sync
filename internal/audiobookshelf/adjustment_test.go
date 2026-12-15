package audiobookshelf

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestOffsetRoundTrip(t *testing.T) {
	m := Mapping{FullNarrative: true, Segments: []Segment{
		{BookStart: .1, BookEnd: .4, AudioStart: 60, AudioEnd: 1860},
		{BookStart: .4, BookEnd: .85, AudioStart: 1860, AudioEnd: 2460},
	}}
	for _, d := range []float64{-.1, -.02, 0, .02, .1} {
		m.Offset = d
		for _, s := range m.Segments {
			last := s.AudioStart - 1
			for i := 0; i <= 1000; i++ {
				p := lerp(float64(i), 0, 1000, s.BookStart, s.BookEnd)
				at, ok := m.ToAudio(p)
				if !ok || at <= last || at < s.AudioStart || at > s.AudioEnd {
					t.Fatalf("offset %v, progress %v: %v", d, p, at)
				}
				last = at
				back, _, ok := m.ToBook(at)
				if !ok || !near(back, p) {
					t.Fatalf("round trip %v: %v -> %v -> %v", d, p, at, back)
				}
			}
		}
		if at, ok := m.ToAudio(.25); !ok || !near(at, 960+d*1800) {
			t.Fatalf("middle with offset %v: %v", d, at)
		}
	}
}

func TestAdjustmentSync(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Minute)
	f.read(t, l, .2, now)
	f.remote(now.Add(-time.Second), .2, false)
	f.pass(t)
	ctx := t.Context()
	request := func(action string, points float64) AdjustmentRequest {
		row, err := f.service.BookView(ctx, f.user.ID, l.BookID)
		if err != nil {
			t.Fatal(err)
		}
		return AdjustmentRequest{Book: l.BookID, Item: l.ItemID, Generation: row.Link.Generation, Seq: row.Adjustment.Seq, Action: action, Points: points}
	}
	adjust := func(action string, points float64) error {
		return f.service.Adjust(ctx, f.user.ID, request(action, points))
	}
	for _, x := range []float64{11, -10.01, math.NaN(), math.Inf(1)} {
		if err := adjust("offset", x); !errors.Is(err, ErrOffset) {
			t.Fatalf("accepted %v: %v", x, err)
		}
	}
	stale := request("offset", 0)
	if err := adjust("offset", 2); err != nil {
		t.Fatal(err)
	}
	if err := f.service.Adjust(ctx, f.user.ID, stale); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	if rep := f.pass(t); rep.Pushed+rep.Pulled != 0 {
		t.Fatal("saving moved the playhead", rep)
	}
	f.read(t, l, .3, now.Add(time.Second))
	if rep := f.pass(t); rep.Pushed != 1 || !near(f.progress.CurrentTime, 62) {
		t.Fatal(rep, f.progress)
	}
	f.remote(time.Now().Add(time.Second), .36, false)
	if rep := f.pass(t); rep.Pulled != 1 {
		t.Fatal(rep)
	}
	head, err := f.service.head(ctx, f.user.ID, l.WorkID)
	if err != nil || !near(head.position.Progression, .35) {
		t.Fatal(head, err)
	}
	if err := adjust("offset", 0); err != nil {
		t.Fatal(err)
	}
	if rep := f.pass(t); rep.Pushed+rep.Pulled != 0 {
		t.Fatal("reset replayed the previous position", rep)
	}
}

func TestCalibrationHoldsExchange(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Minute)
	ctx := t.Context()
	adjust := func(action string) error {
		row, err := f.service.BookView(ctx, f.user.ID, l.BookID)
		if err != nil {
			t.Fatal(err)
		}
		return f.service.Adjust(ctx, f.user.ID, AdjustmentRequest{Book: l.BookID, Item: l.ItemID, Generation: row.Link.Generation, Seq: row.Adjustment.Seq, Action: action})
	}
	if err := adjust("calibrate"); !errors.Is(err, ErrNoAnchor) {
		t.Fatal(err)
	}
	f.read(t, l, .25, now)
	if err := adjust("calibrate"); err != nil {
		t.Fatal(err)
	}
	f.remote(now.Add(time.Second), .8, false)
	if rep := f.pass(t); rep.Pushed+rep.Pulled != 0 {
		t.Fatal("moved during calibration")
	}
	if err := adjust("match"); !errors.Is(err, ErrDifferentChapter) {
		t.Fatal(err)
	}
	f.remote(now.Add(2*time.Second), .26, false)
	if err := adjust("match"); err != nil {
		t.Fatal(err)
	}
	row, err := f.service.BookView(ctx, f.user.ID, l.BookID)
	if err != nil || row.Adjustment.Holding || !near(row.Mapping.Offset, .02) {
		t.Fatal(row, err)
	}
	if rep := f.pass(t); rep.Pushed+rep.Pulled != 0 {
		t.Fatal("calibration replayed either position")
	}
	if err := adjust("calibrate"); err != nil {
		t.Fatal(err)
	}
	f.remote(now.Add(3*time.Second), .31, false)
	if err := adjust("resume"); err != nil {
		t.Fatal(err)
	}
	if rep := f.pass(t); rep.Pulled != 1 {
		t.Fatal(rep)
	}
	head, err := f.service.head(ctx, f.user.ID, l.WorkID)
	if err != nil || !near(head.position.Progression, .3) {
		t.Fatal(head, err)
	}
}
