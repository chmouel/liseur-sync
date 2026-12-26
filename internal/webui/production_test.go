package webui

import (
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/narrate"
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
