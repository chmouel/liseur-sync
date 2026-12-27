package generate

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Package a second of silence so the test reads the MP4 muxer's actual tags.
func probeBook(t *testing.T, path, chapter string, cover bool) map[string]string {
	t.Helper()
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	b, err := readBook(t.Context(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pcm := make([]byte, 1000*bytesPerMS)
	if err := os.WriteFile(filepath.Join(dir, "book.pcm"), pcm, 0600); err != nil {
		t.Fatal(err)
	}
	if err := packageBook(t.Context(), dir, b, []int64{int64(len(pcm))}); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-of", "json",
		"-show_entries", "format_tags:stream=codec_name:stream_disposition=attached_pic:chapter=start_time,end_time:chapter_tags=title",
		filepath.Join(dir, "book.m4b")).Output()
	if err != nil {
		t.Fatal(err)
	}
	var probe struct {
		Format  struct{ Tags map[string]string }
		Streams []struct {
			Codec       string `json:"codec_name"`
			Disposition struct {
				Attached int `json:"attached_pic"`
			}
		}
		Chapters []struct {
			Start string `json:"start_time"`
			End   string `json:"end_time"`
			Tags  struct{ Title string }
		}
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		t.Fatal(err)
	}
	var aac, artwork bool
	for _, stream := range probe.Streams {
		if stream.Codec == "aac" {
			aac = true
		}
		if stream.Codec == "png" && stream.Disposition.Attached == 1 {
			artwork = true
		}
	}
	if !aac || artwork != cover {
		t.Errorf("unexpected streams: %+v", probe.Streams)
	}
	if len(probe.Chapters) != 1 || probe.Chapters[0].Tags.Title != chapter ||
		probe.Chapters[0].Start != "0.000000" || probe.Chapters[0].End != "1.000000" {
		t.Errorf("unexpected chapters: %+v", probe.Chapters)
	}
	if got := probe.Format.Tags["comment"]; got != "AI-generated audiobook narration." {
		t.Errorf("narration disclosure = %q", got)
	}
	return probe.Format.Tags
}

func TestM4BMetadata(t *testing.T) {
	var cover bytes.Buffer
	if err := png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	const metadata = `
		<dc:title>Other title</dc:title>
		<dc:title id="main">Été #2; A=B\C\</dc:title>
		<meta refines="#main" property="title-type">main</meta>
		<dc:creator>Zoë</dc:creator>
		<dc:creator id="ed">Editor</dc:creator><meta refines="#ed" property="role">edt</meta>
		<dc:contributor id="au">李明</dc:contributor><meta refines="#au" property="role">aut</meta>
		<dc:description><![CDATA[<p>A <em>story</em> &amp; a secret.</p><p>#1; x=y\z</p><p>title=spoof</p>]]></dc:description>
		<dc:date>2025-03-04</dc:date>
		<dc:subject>Fiction</dc:subject><dc:subject>Été</dc:subject>
		<meta name="calibre:series" content="Série"/>
		<meta name="calibre:series_index" content="2.5"/>
		<meta property="belongs-to-collection" id="cycle">Cycle</meta>
		<meta refines="#cycle" property="collection-type">series</meta>`
	const chapter = `Début #1; A=B\C\`
	path := testEPUBWithAssets(t, metadata, "<h1>"+chapter+"</h1><p>Hello.</p>", "", cover.Bytes())
	tags := probeBook(t, path, chapter, true)
	const description = "A story & a secret.\n#1; x=y\\z\ntitle=spoof"
	for key, want := range map[string]string{
		"title": `Été #2; A=B\C\`, "album": `Été #2; A=B\C\`,
		"artist": "Zoë, 李明", "album_artist": "Zoë, 李明",
		"description": description, "synopsis": description,
		"date": "2025-03-04", "genre": "Fiction, Été", "grouping": "Série #2.5, Cycle",
	} {
		if got := tags[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestM4BWithoutMetadata(t *testing.T) {
	tags := probeBook(t, testEPUB(t, "", "<p>Hello.</p>"), "Chapter 1", false)
	for _, key := range []string{"title", "album", "artist", "album_artist", "description", "synopsis", "date", "genre", "grouping"} {
		if got, ok := tags[key]; ok {
			t.Errorf("unexpected %s = %q", key, got)
		}
	}
}
