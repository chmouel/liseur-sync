package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNarrateSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sync.toml")
	const rest = "[content]\ncache_dir = 'covers'\n"
	if err := os.WriteFile(path, []byte(rest+"[narrate]\naudio_roots=['/mnt/books','/data']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c, _ := ReadNarrate(path)
	c.Paths = []AudioPath{{From: "/media", To: "/mnt/books"}}
	for range 2 {
		if err := SaveNarrate(path, c); err != nil {
			t.Fatal(err)
		}
		got, err := ReadNarrate(path)
		if err != nil || !reflect.DeepEqual(got, c) {
			t.Fatal(got, err)
		}
		c.Paths = append(c.Paths, AudioPath{From: "/media/audio", To: "/data"})
	}
	if root, rel := c.ResolveAudio("/media/audio/a.m4b", false); root != "/data" || rel != "a.m4b" {
		t.Fatal(root, rel)
	}
	if root, _ := c.ResolveAudio("/media/../etc/a.m4b", false); root != "" {
		t.Fatal(root)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), rest) {
		t.Fatal(string(data), err)
	}
}

// TestANarrateSaveAcceptsAnyRetiredSpeechToTextKey: an opaque retired
// table is no business of a narration save, whatever keys it holds
// (ADR-0075).
func TestANarrateSaveAcceptsAnyRetiredSpeechToTextKey(t *testing.T) {
	path := writeMirrorConfig(t, "[speech_to_text]\ntimeout = \"30s\"\nlanes = 4\n\n[content]\ncache_dir = \"covers\"\n")
	if err := SaveNarrate(path, defaultNarrate()); err != nil {
		t.Fatalf("the save was refused: %v", err)
	}
	for _, kept := range []string{"[speech_to_text]", `timeout = "30s"`, "lanes = 4"} {
		if got := readFile(t, path); !strings.Contains(got, kept) {
			t.Fatalf("the save lost %q:\n%s", kept, got)
		}
	}
}

func TestNarrateUpgrade(t *testing.T) {
	path := writeMirrorConfig(t, "[narrate]\nenabled=true\nurl='http://old'\nsocket='/tmp/s'\n")
	c, err := Load(path)
	if err != nil || !c.Narrate.Enabled || len(c.Narrate.Workers) != 0 {
		t.Fatal("old endpoints changed narration settings", err)
	}
	n := c.Narrate
	n.Workers = []NarrateWorker{{URL: "https://worker", Token: "test"}}
	if err := SaveNarrate(path, n); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LISEUR_NARRATE_REMOTE_URL", "https://other")
	if _, err := Load(path); err == nil {
		t.Fatal("redirected stored token")
	}
}

func TestNarrateWorkers(t *testing.T) {
	path := writeMirrorConfig(t, "[narrate]\n[[narrate.audiobookshelf_paths]]\nfrom='/remote'\nto='/mnt'\n")
	c, err := ReadNarrate(path)
	if err != nil {
		t.Fatal(err)
	}
	c.Workers = []NarrateWorker{{URL: "https://one", Token: "first"}, {URL: "https://two/path", Token: "second"}}
	for range 2 {
		if err := SaveNarrate(path, c); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err != nil || !reflect.DeepEqual(got.Narrate, c) {
			t.Fatal("worker list or mappings lost", err)
		}
		c.Workers[0], c.Workers[1] = c.Workers[1], c.Workers[0]
	}
	c.Workers[1].URL = c.Workers[0].URL + "/"
	if err := SaveNarrate(path, c); err == nil {
		t.Fatal("accepted duplicate worker URL")
	}
	t.Setenv("LISEUR_NARRATE_REMOTE_URL", "https://override")
	t.Setenv("LISEUR_NARRATE_REMOTE_TOKEN", "override")
	got, err := Load(path)
	if err != nil || len(got.Narrate.Workers) != 1 || got.Narrate.Workers[0].Token != "override" || !NarrateLocked("workers") {
		t.Fatal("worker environment override failed", err)
	}
}
