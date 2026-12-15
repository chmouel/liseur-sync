package alignment

import (
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestActivityCadence(t *testing.T) {
	start := time.Now().UnixMilli()
	var prev activity
	for i := int64(0); i <= 300000; i += 15000 {
		ms := i
		prev = activity{Observed: start + i, AudioMS: &ms, Chapter: "One"}.advance(prev)
		if prev.Due != start+min(i+90000, 300000) {
			t.Fatal(i, prev)
		}
	}
	prev.Due = 0
	if a := (activity{Observed: start + 360000, AudioMS: prev.AudioMS, Chapter: "One"}).advance(prev); a.Due != 0 {
		t.Fatal("stationary playhead queued twice")
	}
	for _, next := range []activity{{Observed: start + 315000, Chapter: "Two", AudioMS: new(int64(310000))}, {Observed: start + 315000, Chapter: "One", AudioMS: new(int64(600000))}} {
		if a := next.advance(prev); a.Due != a.Observed {
			t.Fatal(a)
		}
	}
	if a := reading(store.Op{Origin: store.OriginAudiobookshelf, ReceivedAt: time.Now()}); a.Observed != 0 {
		t.Fatal("import echoed as reading")
	}
}

func TestWindowSentenceAndGaps(t *testing.T) {
	m := epub.SentenceManifest{Sentences: []epub.Sentence{{Href: "my file", Text: "Opening.", End: 8}, {Href: "my file", Text: "A distinctive phrase.", Start: 9, End: 30}}}
	mapping := audiomap.Mapping{Resources: []audiomap.Resource{{Href: "my%20file", Start: 0.2, End: 0.8}}}
	i, p, ok := sentenceAt(m, mapping, []byte(`{"href":"my file","locations":{"progression":0},"text":{"highlight":"distinctive phrase"}}`))
	if !ok || i != 1 || p != 0.38 {
		t.Fatal(i, p, ok)
	}
	cues := [][4]int64{{0, 100, 300, 99}, {1, 500, 700, 95}}
	if findHit(cues, &store.Window{Center: 300}) != nil {
		t.Fatal("silence is not a match")
	}
	if h := findHit(cues, &store.Window{Sentence: &i}); h == nil || h[1] != 500 {
		t.Fatal(h)
	}
}
