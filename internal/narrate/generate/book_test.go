package generate

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
	catalog "github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

func testEPUB(t *testing.T, metadata, chapter string) string {
	return testEPUBWithAssets(t, metadata, chapter, "", nil)
}

func testEPUBWithAssets(t *testing.T, metadata, chapter, nav string, cover []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.epub")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(file)
	add := func(name, content string) {
		t.Helper()
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, content); err != nil {
			t.Fatal(err)
		}
	}
	mime, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(mime, "application/epub+zip")
	add("META-INF/container.xml", "<container><rootfiles><rootfile full-path='package.opf'/></rootfiles></container>")
	extraManifest := ""
	if nav != "" {
		extraManifest = "<item id='nav' href='nav.xhtml' properties='nav' media-type='application/xhtml+xml'/>"
		add("nav.xhtml", nav)
	}
	if cover != nil {
		extraManifest += `<item id="cover" href="cover.png" properties="cover-image" media-type="image/png"/>`
		add("cover.png", string(cover))
	}
	add("package.opf", `<package version="3.0" xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata>`+metadata+"</metadata><manifest><item id='c' href='ch.xhtml' media-type='application/xhtml+xml'/>"+extraManifest+"</manifest><spine><itemref idref='c'/></spine></package>")
	add("ch.xhtml", "<html><body>"+chapter+"</body></html>")
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLegacyOPFBookPreparation(t *testing.T) {
	const declaration = `<?xml version="1.0" encoding="ISO-8859-1"?>`
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name, data string) {
		t.Helper()
		if err := epub.WriteEntry(z, name, zip.Store, strings.NewReader(data)); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", declaration+`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles>
<rootfile full-path="book.opf" media-type="application/oebps-package+xml"/>
<rootfile full-path="other.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	add("other.opf", `<package/>`)
	add("book.opf", declaration+`<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>`+"Caf\xe9"+`</dc:title><dc:language>fr</dc:language></metadata>
<manifest><item id="c" href="ch.xhtml" media-type="application/xhtml+xml"/>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest>
<spine><itemref idref="c"/></spine></package>`)
	add("nav.xhtml", declaration+`<html xmlns="http://www.w3.org/1999/xhtml"><body>
<nav><a href="ch.xhtml">`+"Entr\xe9e"+`</a></nav></body></html>`)
	add("ch.xhtml", `<html><body><p>Bonjour.</p></body></html>`)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	result, err := catalog.Validate(t.Context(), bytes.NewReader(buf.Bytes()), int64(buf.Len()), catalog.DefaultLimits())
	if err != nil || result.Metadata.Title != "Café" {
		t.Fatalf("validation title = %q, err = %v", result.Metadata.Title, err)
	}
	path := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("alignment", func(t *testing.T) {
		b, err := epub.ReadBook(path)
		if err != nil {
			t.Fatal(err)
		}
		if b.Language != "fr" || len(b.Chapters) != 1 || b.Chapters[0].Text != "Bonjour." {
			t.Fatalf("language = %q, chapters = %+v", b.Language, b.Chapters)
		}
	})
	t.Run("speech", func(t *testing.T) {
		b, err := readBook(t.Context(), path, false)
		if err != nil {
			t.Fatal(err)
		}
		if b.Title != result.Metadata.Title || len(b.paragraphs) != 1 || b.paragraphs[0].Text != "Bonjour." {
			t.Fatalf("title = %q, paragraphs = %+v", b.Title, b.paragraphs)
		}
		if len(b.titles) != 1 || b.titles[0] != "Entrée" {
			t.Fatalf("chapter titles = %q", b.titles)
		}
	})
	t.Run("translation", func(t *testing.T) {
		a, err := epub.OpenArchive(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = a.Close() }()
		b, err := a.PrepareTranslation("en", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Paragraphs) != 3 || b.Paragraphs[0].Text != "Café" || b.Paragraphs[2].Text != "Entrée" {
			t.Fatalf("translation paragraphs = %+v", b.Paragraphs)
		}
	})
}

func TestReadBookDeepNavigationFallsBackToHeading(t *testing.T) {
	nav := "<nav>" + strings.Repeat("<div>", 600) + "<a href='ch.xhtml'>Broken navigation</a>" + strings.Repeat("</div>", 600) + "</nav>"
	path := testEPUBWithAssets(t, "<title>Test</title><language>en</language>", "<h1>Chapter heading</h1><p>Text.</p>", nav, nil)
	book, err := readBook(t.Context(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	if book.titles[0] != "Chapter heading" {
		t.Fatalf("chapter title = %q", book.titles[0])
	}
}

func TestReadBookPreviewLimitAndRepeatedMetadata(t *testing.T) {
	path := testEPUB(t,
		"<title>Main title</title><title>Subtitle</title><creator>Alice</creator><creator>Bob</creator><language>fr-FR</language><language>en-GB</language>",
		"<p>"+strings.Repeat("語", 3500)+"</p>")
	full, err := readBook(t.Context(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	if full.Title != "Main title" || full.Author != "Alice, Bob" || full.Language != "fr-FR" {
		t.Fatalf("unexpected metadata title=%q author=%q language=%q", full.Title, full.Author, full.Language)
	}
	preview, err := readBook(t.Context(), path, true)
	if err != nil {
		t.Fatal(err)
	}
	var runes int
	for _, p := range preview.paragraphs {
		runes += len([]rune(p.Text))
	}
	if runes != 2500 {
		t.Fatalf("preview kept %d runes, want 2500", runes)
	}
}

type responseTransport func(*http.Request) *http.Response

func (f responseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func testWAV() []byte {
	data := make([]byte, 2400*2)
	for i := 0; i < len(data); i += 2 {
		binary.LittleEndian.PutUint16(data[i:], uint16((i%96-48)*200))
	}
	wav := new(bytes.Buffer)
	wav.WriteString("RIFF")
	_ = binary.Write(wav, binary.LittleEndian, uint32(36+len(data)))
	wav.WriteString("WAVEfmt ")
	_ = binary.Write(wav, binary.LittleEndian, uint32(16))
	_ = binary.Write(wav, binary.LittleEndian, uint16(1))
	_ = binary.Write(wav, binary.LittleEndian, uint16(1))
	_ = binary.Write(wav, binary.LittleEndian, uint32(24000))
	_ = binary.Write(wav, binary.LittleEndian, uint32(48000))
	_ = binary.Write(wav, binary.LittleEndian, uint16(2))
	_ = binary.Write(wav, binary.LittleEndian, uint16(16))
	wav.WriteString("data")
	_ = binary.Write(wav, binary.LittleEndian, uint32(len(data)))
	wav.Write(data)
	return wav.Bytes()
}

func TestWriteFailurePersistsSpeechUsage(t *testing.T) {
	dir := t.TempDir()
	epubPath := testEPUB(t, "<title>Test</title><language>en</language>", "<p>Hello there.</p>")
	if err := os.Rename(epubPath, filepath.Join(dir, "book.epub")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/full", filepath.Join(dir, "book.pcm")); err != nil {
		t.Skipf("cannot create /dev/full symlink: %v", err)
	}
	wav := base64.StdEncoding.EncodeToString(testWAV())
	api := responseTransport(func(*http.Request) *http.Response {
		body := fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"audio":{"transcript":"Hello there.","data":%q}}}],"usage":{"completion_tokens":9,"completion_tokens_details":{"audio_tokens":3}}}`, wav)
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
	})
	var updates []Progress
	err := (Client{Audio: config.NarrateProvider{APIKey: "test", Model: "audio", BaseURL: config.OpenAIBaseURL}, Transport: api}).Run(
		context.Background(), dir, Options{Language: "en", SingleVoice: true}, "", Usage{},
		func(_ string, _ string, progress Progress) error { updates = append(updates, progress); return nil })
	if err == nil || !strings.Contains(err.Error(), "no space left on device") {
		t.Fatalf("expected /dev/full write failure, got %v", err)
	}
	if len(updates) == 0 {
		t.Fatal("write failure did not report progress")
	}
	last := updates[len(updates)-1]
	if last.Completed != 0 || last.Usage.Audio != 3 || last.Usage.Output != 9 {
		t.Fatalf("paid usage was not reported on failed write: %+v", last)
	}
	if _, err := os.Stat(filepath.Join(dir, "clips", "000001.wav")); err != nil {
		t.Fatalf("successful clip was not saved: %v", err)
	}
}
