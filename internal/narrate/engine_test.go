package narrate

import (
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"os"
	"strings"
	"testing"
)

func TestEngineOptInAndInvalidUpload(t *testing.T) {
	dir := t.TempDir()
	c := config.Default()
	if e, err := Start(t.Context(), c, dir, nil); e != nil || err != nil {
		t.Fatal("engine enabled by default")
	}
	c.Narrate.Embedded = true
	e, err := Start(t.Context(), c, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.CanGenerate() {
		t.Fatal("generation without a key")
	}
	for _, id := range []string{"../bad", jobs.NewHexID()} {
		if _, err := e.Stage(t.Context(), Input{ID: id, Book: strings.NewReader("invalid")}); err == nil {
			t.Fatal("accepted invalid upload")
		}
	}
	entries, err := os.ReadDir(e.DataDir())
	if err != nil || len(entries) != 1 || entries[0].Name() != ".lock" {
		t.Fatal("leaked upload", entries, err)
	}
}
