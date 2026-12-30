package webui

import (
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
)

func TestDiscardProductionAfterWorkerChange(t *testing.T) {
	s := Server{productions: &productions{}}
	for _, cleanup := range []bool{false, true} {
		v := production{Worker: narrate.Worker{Base: "https://former.example"}, RemoteID: "old", State: "done", Cleanup: cleanup, Expires: time.Now().Add(-time.Hour)}
		if !s.pollProduction(t.Context(), &v) {
			t.Fatalf("expired local copy retained (cleanup %v)", cleanup)
		}
	}
}

func TestRecordingSummaryShowsFirstWarnings(t *testing.T) {
	g := &generate.Progress{Clips: 5, Completed: 5, Warnings: []string{"Chapter 1, clip 1 (0:00:00): check speech transcript", "second", "third", "fourth", "fifth"}}
	summary := jobSummary(jobs.Snapshot{State: jobs.StateDone, Generation: g})
	if !strings.Contains(summary, g.Warnings[0]) || !strings.Contains(summary, "2 more") || strings.Contains(summary, "fourth") {
		t.Fatal(summary)
	}
}
