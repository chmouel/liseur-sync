package transcript

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/chmouel/liseur-sync/internal/narrate/alignment"
	"github.com/chmouel/liseur-sync/internal/narrate/audio"
	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
)

func TestPublishRoundTrip(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "book.narrate")
	lang := "fr"
	hdr := Header{
		AudioSHA256:  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		EPUBSHA256:   "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
		DurationMS:   4000,
		Chapters:     []audio.Chapter{{Title: "Ch 1", StartMS: 0, EndMS: 4000}},
		Language:     &lang,
		Engines:      []string{"quartznet15x5-fr-fp32"},
		ChunkSeconds: 30,
		Alignment: &alignment.Summary{
			Passages:        1,
			MatchedText:     1.0,
			MatchedSpeech:   0.95,
			PassageCoverage: 1.0,
		},
	}
	chunks := []ChunkLine{
		{StartMS: 0, EndMS: 2000, Engine: "quartznet15x5-fr-fp32", Words: []ctc.GreedyWord{{Text: "bonjour", StartMS: 100, EndMS: 600, Confidence: 0.9}}},
		{StartMS: 2000, EndMS: 4000, Engine: "quartznet15x5-fr-fp32"},
	}
	passages := []alignment.AlignedPassage{
		{
			Href:        "ch1.xhtml",
			StartOffset: 0,
			EndOffset:   8,
			Text:        "Bonjour.",
			StartMS:     100,
			EndMS:       600,
			Match:       0.98,
			Words:       [][4]int64{{0, 8, 100, 600}},
		},
	}
	if err := Publish(hdr, chunks, passages, outPath); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	gotHdr, err := ReadHeader(outPath)
	if err != nil {
		t.Fatalf("ReadHeader: %v", err)
	}
	if gotHdr.Format != "liseur-narrate" || gotHdr.Version != 1 || gotHdr.Alignment.Passages != 1 {
		t.Fatalf("unexpected header: %+v", gotHdr)
	}
	readHdr, readPassages, err := Read(outPath)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if readHdr.DurationMS != 4000 || len(readPassages) != 1 || readPassages[0].Words[0] != [4]int64{0, 8, 100, 600} {
		t.Fatalf("Read: %+v %+v", readHdr, readPassages)
	}

	f, err := os.Open(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	var c0, c1 ChunkLine
	if err := json.Unmarshal([]byte(lines[1]), &c0); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(lines[2]), &c1); err != nil {
		t.Fatal(err)
	}
	if len(c0.Passages) != 1 || len(c1.Passages) != 0 {
		t.Fatalf("unexpected passage placement: c0=%d c1=%d", len(c0.Passages), len(c1.Passages))
	}
}

func TestPublishAttachesTrailingPassagePastLastChunkEnd(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "trailing.narrate")
	hdr := Header{
		AudioSHA256:  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		EPUBSHA256:   "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
		DurationMS:   4050,
		ChunkSeconds: 30,
		Alignment:    &alignment.Summary{Passages: 2},
	}
	chunks := []ChunkLine{
		{StartMS: 0, EndMS: 2000, Engine: "test"},
		{StartMS: 2000, EndMS: 3980, Engine: "test"},
	}
	passages := []alignment.AlignedPassage{
		{Href: "ch1.xhtml", StartOffset: 0, EndOffset: 6, Text: "Hello.", StartMS: 100, EndMS: 600, Match: 1.0},
		// Starts right at/after last chunk EndMS (e.g. M4B decode ended slightly before meta.DurationMS).
		{Href: "ch1.xhtml", StartOffset: 7, EndOffset: 11, Text: "End.", StartMS: 3980, EndMS: 4050, Match: 1.0},
	}
	if err := Publish(hdr, chunks, passages, outPath); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	f, err := os.Open(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	var c1 ChunkLine
	if err := json.Unmarshal([]byte(lines[2]), &c1); err != nil {
		t.Fatal(err)
	}
	if len(c1.Passages) != 1 || c1.Passages[0].Text != "End." {
		t.Fatalf("expected trailing passage attached to last chunk, got %+v", c1.Passages)
	}
}
