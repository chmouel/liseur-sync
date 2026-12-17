package m4b

import (
	"bytes"
	"encoding/binary"

	"testing"
)

func TestReadMetadataChplAndTags(t *testing.T) {
	t.Parallel()

	// Build an M4B with mvhd (duration 3600s), udta/meta/ilst tags (with a large covr to skip),
	// and udta/chpl with FFmpeg 1-byte chapter count at offset 8.
	mvhd := makeFullBox("mvhd", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 0)
		putU32(b, 0)
		putU32(b, 1000)      // timescale = 1000
		putU32(b, 3_600_000) // duration = 3600s
	})

	dataTextAtom := func(s string) []byte {
		return makeBox("data", func(b *bytes.Buffer) {
			putU32(b, 1) // UTF-8
			putU32(b, 0)
			b.WriteString(s)
		})
	}
	ilst := makeBox("ilst", func(b *bytes.Buffer) {
		b.Write(makeBox("\xa9nam", func(ib *bytes.Buffer) { ib.Write(dataTextAtom("Disquiet Gods")) }))
		b.Write(makeBox("\xa9ART", func(ib *bytes.Buffer) { ib.Write(dataTextAtom("Christopher Ruocchio")) }))
		b.Write(makeBox("\xa9wrt", func(ib *bytes.Buffer) { ib.Write(dataTextAtom("Samuel Roukin")) }))
		b.Write(makeBox("\xa9grp", func(ib *bytes.Buffer) { ib.Write(dataTextAtom("The Sun Eater")) }))
		b.Write(makeBox("covr", func(ib *bytes.Buffer) { ib.Write(bytes.Repeat([]byte{0xff}, 1024)) }))
		b.Write(makeBox("----", func(ib *bytes.Buffer) {
			ib.Write(makeFullBox("mean", 0, 0, func(mb *bytes.Buffer) { mb.WriteString("com.apple.iTunes") }))
			ib.Write(makeFullBox("name", 0, 0, func(nb *bytes.Buffer) { nb.WriteString("ASIN") }))
			ib.Write(dataTextAtom("B0CW123456"))
		}))
	})
	metaBox := makeFullBox("meta", 0, 0, func(b *bytes.Buffer) {
		b.Write(ilst)
	})

	chpl := makeFullBox("chpl", 1, 0, func(b *bytes.Buffer) {
		putU32(b, 0)   // reserved
		b.WriteByte(2) // 1-byte FFmpeg chapter count at offset 8 of payload
		var ts [8]byte
		binary.BigEndian.PutUint64(ts[:], 0)
		b.Write(ts[:])
		b.WriteByte(uint8(len("Chapter 1")))
		b.WriteString("Chapter 1")

		binary.BigEndian.PutUint64(ts[:], 1800*10_000_000) // 1800s in 100ns units
		b.Write(ts[:])
		b.WriteByte(uint8(len("Chapter 2")))
		b.WriteString("Chapter 2")
	})

	udta := makeBox("udta", func(b *bytes.Buffer) {
		b.Write(metaBox)
		b.Write(chpl)
	})
	moov := makeBox("moov", func(b *bytes.Buffer) {
		b.Write(mvhd)
		b.Write(udta)
	})
	ftyp := makeBox("ftyp", func(b *bytes.Buffer) {
		b.WriteString("M4B ")
		putU32(b, 0)
	})
	raw := append(ftyp, moov...)

	meta, err := ReadMetadataSeeker(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("ReadMetadataSeeker: %v", err)
	}
	if meta.Title != "Disquiet Gods" {
		t.Fatalf("Title = %q, want Disquiet Gods", meta.Title)
	}
	if len(meta.Authors) != 1 || meta.Authors[0] != "Christopher Ruocchio" {
		t.Fatalf("Authors = %v", meta.Authors)
	}
	if len(meta.Narrators) != 1 || meta.Narrators[0] != "Samuel Roukin" {
		t.Fatalf("Narrators = %v", meta.Narrators)
	}
	if meta.SeriesName != "The Sun Eater" {
		t.Fatalf("SeriesName = %q", meta.SeriesName)
	}
	if meta.ASIN != "B0CW123456" {
		t.Fatalf("ASIN = %q", meta.ASIN)
	}
	if meta.Duration != 3600 {
		t.Fatalf("Duration = %v, want 3600", meta.Duration)
	}
	if len(meta.Chapters) != 2 {
		t.Fatalf("Chapters = %+v, want 2 chapters", meta.Chapters)
	}
	if meta.Chapters[0].Title != "Chapter 1" || meta.Chapters[0].Start != 0 || meta.Chapters[0].End != 1800 {
		t.Fatalf("Chapters[0] = %+v", meta.Chapters[0])
	}
	if meta.Chapters[1].Title != "Chapter 2" || meta.Chapters[1].Start != 1800 || meta.Chapters[1].End != 3600 {
		t.Fatalf("Chapters[1] = %+v", meta.Chapters[1])
	}
}

func TestReadMetadataTrakChplAndTextTrack(t *testing.T) {
	t.Parallel()

	// Build a QuickTime text chapter track with 2 chapter samples in mdat.
	sample1 := append([]byte{0, 9}, []byte("Chapter 1")...)
	sample2 := append([]byte{0, 9}, []byte("Chapter 2")...)
	ftyp := makeBox("ftyp", func(b *bytes.Buffer) {
		b.WriteString("M4B ")
		putU32(b, 0)
	})
	mdatOffset := len(ftyp) + 8
	mdat := makeBox("mdat", func(b *bytes.Buffer) {
		b.Write(sample1)
		b.Write(sample2)
	})

	mvhd := makeFullBox("mvhd", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 0)
		putU32(b, 0)
		putU32(b, 1000)
		putU32(b, 120_000) // 120s
	})
	mdhd := makeFullBox("mdhd", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 0)
		putU32(b, 0)
		putU32(b, 1000)
		putU32(b, 120_000)
	})
	hdlr := makeFullBox("hdlr", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 0)
		b.WriteString("text")
		b.Write(make([]byte, 12))
	})
	stts := makeFullBox("stts", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 1)
		putU32(b, 2)
		putU32(b, 60_000) // 60s each
	})
	stsc := makeFullBox("stsc", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 1)
		putU32(b, 1)
		putU32(b, 2)
		putU32(b, 1)
	})
	stsz := makeFullBox("stsz", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 0)
		putU32(b, 2)
		putU32(b, uint32(len(sample1)))
		putU32(b, uint32(len(sample2)))
	})
	stco := makeFullBox("stco", 0, 0, func(b *bytes.Buffer) {
		putU32(b, 1)
		putU32(b, uint32(mdatOffset))
	})
	stbl := makeBox("stbl", func(b *bytes.Buffer) {
		b.Write(stts)
		b.Write(stsc)
		b.Write(stsz)
		b.Write(stco)
	})
	minf := makeBox("minf", func(b *bytes.Buffer) { b.Write(stbl) })
	mdia := makeBox("mdia", func(b *bytes.Buffer) {
		b.Write(mdhd)
		b.Write(hdlr)
		b.Write(minf)
	})
	trak := makeBox("trak", func(b *bytes.Buffer) { b.Write(mdia) })
	moov := makeBox("moov", func(b *bytes.Buffer) {
		b.Write(mvhd)
		b.Write(trak)
	})

	var file bytes.Buffer
	file.Write(ftyp)
	file.Write(mdat)
	file.Write(moov)
	raw := file.Bytes()

	meta, err := ReadMetadataSeeker(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("ReadMetadataSeeker: %v", err)
	}
	if len(meta.Chapters) != 2 {
		t.Fatalf("Chapters = %+v, want 2", meta.Chapters)
	}
	if meta.Chapters[0].Title != "Chapter 1" || meta.Chapters[0].Start != 0 || meta.Chapters[0].End != 60 {
		t.Fatalf("Chapters[0] = %+v", meta.Chapters[0])
	}
	if meta.Chapters[1].Title != "Chapter 2" || meta.Chapters[1].Start != 60 || meta.Chapters[1].End != 120 {
		t.Fatalf("Chapters[1] = %+v", meta.Chapters[1])
	}
}

func TestParseCueChapters(t *testing.T) {
	t.Parallel()

	cue := []byte(`REM GENRE Audiobook
TITLE "Shadows Upon Time"
FILE "Book 7 - Shadows upon Time.m4b" MP3
  TRACK 01 AUDIO
    TITLE "Opening Credits"
    INDEX 01 00:00:00
  TRACK 02 AUDIO
    TITLE "Chapter 1: The Quiet"
    INDEX 01 01:15:30
  TRACK 03 AUDIO
    TITLE "Chapter 2: The Loud"
    INDEX 01 125:00:00
`)
	chs := ParseCueChapters(cue, 10000)
	if len(chs) != 3 {
		t.Fatalf("len(chs) = %d, want 3", len(chs))
	}
	if chs[0].Title != "Opening Credits" || chs[0].Start != 0 || chs[0].End != 75.4 {
		t.Fatalf("chs[0] = %+v", chs[0])
	}
	if chs[1].Title != "Chapter 1: The Quiet" || chs[1].Start != 75.4 || chs[1].End != 7500 {
		t.Fatalf("chs[1] = %+v", chs[1])
	}
	if chs[2].Title != "Chapter 2: The Loud" || chs[2].Start != 7500 || chs[2].End != 10000 {
		t.Fatalf("chs[2] = %+v", chs[2])
	}
}

func TestMalformedBoxesRejected(t *testing.T) {
	t.Parallel()

	// 1. Overflowing 64-bit box size.
	var bad64 [24]byte
	binary.BigEndian.PutUint32(bad64[0:4], 1)
	copy(bad64[4:8], "moov")
	binary.BigEndian.PutUint64(bad64[8:16], ^uint64(0))
	if _, err := ReadMetadataSeeker(bytes.NewReader(bad64[:]), int64(len(bad64))); err == nil {
		t.Fatal("expected error for overflowing 64-bit box size")
	}

	// 2. Box smaller than its 8-byte header.
	var smallBox [16]byte
	binary.BigEndian.PutUint32(smallBox[0:4], 4)
	copy(smallBox[4:8], "moov")
	if _, err := ReadMetadataSeeker(bytes.NewReader(smallBox[:]), int64(len(smallBox))); err == nil {
		t.Fatal("expected error for box size < header")
	}
}

func makeBox(typ string, body func(*bytes.Buffer)) []byte {
	var payload bytes.Buffer
	body(&payload)
	var out bytes.Buffer
	putU32(&out, uint32(8+payload.Len()))
	out.WriteString(typ[:4])
	out.Write(payload.Bytes())
	return out.Bytes()
}

func makeFullBox(typ string, version byte, flags uint32, body func(*bytes.Buffer)) []byte {
	return makeBox(typ, func(b *bytes.Buffer) {
		vf := (uint32(version) << 24) | (flags & 0x00ffffff)
		putU32(b, vf)
		body(b)
	})
}

func putU32(b *bytes.Buffer, v uint32) {
	var tmp [4]byte
	binary.BigEndian.PutUint32(tmp[:], v)
	b.Write(tmp[:])
}
