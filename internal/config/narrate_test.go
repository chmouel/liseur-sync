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
	if err := os.WriteFile(path, []byte(rest), 0600); err != nil {
		t.Fatal(err)
	}
	c := NarrateConfig{Enabled: true, URL: "http://localhost:8765", Paths: []AudioPath{{From: "/media", To: "/mnt/books"}}}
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
	if err := SaveNarrate(path, NarrateConfig{Enabled: true, URL: "http://localhost:8765"}); err != nil {
		t.Fatalf("the save was refused: %v", err)
	}
	for _, kept := range []string{"[speech_to_text]", `timeout = "30s"`, "lanes = 4"} {
		if got := readFile(t, path); !strings.Contains(got, kept) {
			t.Fatalf("the save lost %q:\n%s", kept, got)
		}
	}
}

func TestNarrateRejectsInvalidFallback(t *testing.T) {
	for _, raw := range []string{"http://first,", "http://first, ,http://last", "http://first, ftp://second", "http://first, https://user@second"} {
		if (NarrateConfig{URL: raw}).Validate() == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}
