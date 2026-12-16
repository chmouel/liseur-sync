//go:build unix

package content

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestMP3TrackDuration(t *testing.T) {
	frame := func(version, bitrate byte, size int) []byte {
		data := make([]byte, size)
		copy(data, []byte{0xff, version, bitrate, 0})
		return data
	}
	// 48 kHz MPEG-1 frames at 128 and 160 kbps.
	first, second := frame(0xfb, 0x94, 384), frame(0xfb, 0xa4, 480)
	for _, tag := range []string{"Xing", "Info"} {
		seek := bytes.Clone(first)
		copy(seek[36:], tag)
		header := []byte("ID3\x04\x00\x10\x00\x00\x00\x03abc3DI\x04\x00\x10\x00\x00\x00\x03\x00\x00")
		for _, tail := range []string{"TAG123", "APETAGEX", "\x00\x00\x00\x00", "end", ""} {
			data := bytes.Join([][]byte{header, seek, first, second, []byte(tail)}, nil)
			seconds, err := mp3Duration(t.Context(), bufio.NewReader(bytes.NewReader(data)))
			if err != nil || math.Abs(seconds-0.048) > 1e-8 {
				t.Fatalf("%s tail %q: %.6f %v", tag, tail, seconds, err)
			}
		}
	}
	for _, tc := range []struct {
		version byte
		size    int
		want    float64
	}{{0xf3, 192, 0.024}, {0xe3, 384, 0.048}} {
		data := frame(tc.version, 0x84, tc.size)
		seconds, err := mp3Duration(t.Context(), bufio.NewReader(bytes.NewReader(data)))
		if err != nil || math.Abs(seconds-tc.want) > 1e-8 {
			t.Fatalf("version %x: %f %v", tc.version, seconds, err)
		}
	}
	if _, err := mp3Duration(t.Context(), bufio.NewReader(bytes.NewReader(first[:100]))); err == nil {
		t.Fatal("accepted a truncated frame")
	}
}

func TestOggTrackDuration(t *testing.T) {
	page := func(flags, serial byte, granule int64, body []byte) []byte {
		data := make([]byte, 28)
		copy(data, "OggS")
		data[5], data[14], data[26], data[27] = flags, serial, 1, byte(len(body))
		binary.LittleEndian.PutUint64(data[6:], uint64(granule))
		return append(data, body...)
	}
	opus := make([]byte, 19)
	copy(opus, "OpusHead")
	binary.LittleEndian.PutUint16(opus[10:], 312)
	vorbis := make([]byte, 30)
	copy(vorbis, "\x01vorbis")
	binary.LittleEndian.PutUint32(vorbis[12:], 44100)
	start := page(2, 1, 0, opus)
	end := page(4, 1, 105912, []byte{1})
	for _, tc := range []struct {
		name  string
		pages [][]byte
		want  float64
	}{
		{"opus with pre-skip", [][]byte{start, end}, 2.2065},
		{"empty EOS", [][]byte{page(2, 1, 0, vorbis), page(0, 1, 88200, []byte{1}), page(4, 1, -1, nil)}, 2},
		{"truncated OpusHead", [][]byte{page(2, 1, 0, opus[:18]), end}, 0},
		{"multiplexed", [][]byte{start, page(4, 2, 44100, nil)}, 0},
		{"chained", [][]byte{start, end, start, end}, 0},
		{"missing EOS", [][]byte{start}, 0},
	} {
		seconds, err := oggDuration(t.Context(), bufio.NewReader(bytes.NewReader(bytes.Join(tc.pages, nil))))
		if (err == nil) != (tc.want > 0) || seconds != tc.want {
			t.Errorf("%s: %f %v", tc.name, seconds, err)
		}
	}
}

func TestTrackScanSurvivesIncompleteSibling(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"a/too-deep", "b", "c"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"b/part10.opus", "b/part2.mp3", "c/book.m4b", "c/part.ogg", "loose.mp3"} {
		if err := os.WriteFile(filepath.Join(root, file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	report, err := ScanWatchedRoot(t.Context(), root, ScanLimits{MaxDepth: 1})
	if err != nil || report.Complete || len(report.Audiobooks) != 2 || report.Audiobooks[1].RelativePath != "c/book.m4b" {
		t.Fatalf("scan: %+v %v", report, err)
	}
	tracks := report.Audiobooks[0].Tracks
	if len(tracks) != 2 || tracks[0].RelativePath != "b/part2.mp3" {
		t.Fatalf("tracks: %+v", tracks)
	}
	report, err = ScanWatchedRoot(t.Context(), root, ScanLimits{MaxFiles: 1})
	if err != nil || report.Complete || len(report.Audiobooks) > 0 {
		t.Fatal("partial recording emitted at scan limit")
	}
}
