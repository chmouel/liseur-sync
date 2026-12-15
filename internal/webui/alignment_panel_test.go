package webui

import (
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestAlignmentPanelSeparatesPassageAndBook(t *testing.T) {
	v := alignment.Source{Name: "native", ID: "recording", Language: "fr", Window: &store.AlignmentJob{ID: "clip", State: "running"}}
	render := func() string {
		var b strings.Builder
		if err := alignmentPanel("book", "token", "native", []alignment.Source{v}, true, alignmentBusy(v.Window), "").Render(t.Context(), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	page := render()
	if !strings.Contains(page, "Matching narration") || !strings.Contains(page, `name="cancel" value="clip"`) || !strings.Contains(page, "every 10s") {
		t.Fatal(page)
	}
	v.Window.State = "ready"
	v.Window.Updated = time.Now().UnixMilli()
	v.Match = &alignment.Passage{Sentence: epub.Sentence{Text: "Near the river."}, StartMS: 6831642}
	page = render()
	for _, want := range []string{"Sync now", "Advanced", "01:53:51", "Near the river.", `name="mode" value="window"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(page, "every 10s") || strings.Contains(page, "% of sentences") {
		t.Fatal(page)
	}
}
