package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTranscribeSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sync.toml")
	const rest = "[content]\ncache_dir = 'covers'\n"
	if err := os.WriteFile(path, []byte(rest), 0600); err != nil {
		t.Fatal(err)
	}
	c := TranscribeConfig{Enabled: true, URL: "http://localhost:8765", Paths: []AudioPath{{From: "/media", To: "/mnt/books"}}}
	for range 2 {
		if err := SaveTranscribe(path, c); err != nil {
			t.Fatal(err)
		}
		got, err := ReadTranscribe(path)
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
