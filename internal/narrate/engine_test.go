package narrate

import (
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
	"os"
	"strings"
	"testing"
)

func TestEngineDisabled(t *testing.T) {
	c := config.Default()
	c.Narrate.Enabled = false
	e, err := Start(t.Context(), c, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	n := c.Narrate
	n.OpenAIKey = "test"
	e.Configure(n)
	if e.CanGenerate() || e.CanAlign() {
		t.Fatal("disabled engine offered jobs")
	}
	n.Enabled = true
	e.Configure(n)
	if !e.CanGenerate() {
		t.Fatal("enable did not activate saved key")
	}
}

func TestEngineDefaultAndInvalidUpload(t *testing.T) {
	dir := t.TempDir()
	c := config.Default()
	e, err := Start(t.Context(), c, dir, nil)
	if err != nil || e == nil {
		t.Fatal("default engine failed to start", err)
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
