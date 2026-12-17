package audiobookshelf

import (
	"testing"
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
