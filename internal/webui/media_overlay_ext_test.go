package webui_test

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mediaOverlayEPUB(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	write := func(name string, data []byte, method uint16) {
		t.Helper()
		w, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	write("mimetype", []byte("application/epub+zip"), zip.Store)
	write("META-INF/container.xml", []byte(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OPS/book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`), zip.Deflate)
	write("OPS/book.opf", []byte(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
	  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="id">urn:example:media-overlay</dc:identifier><dc:title>Narration fixture</dc:title><dc:language>en</dc:language></metadata>
	  <manifest>
	    <item id="one" href="one.xhtml" media-type="application/xhtml+xml" media-overlay="first"/>
	    <item id="two" href="two.xhtml" media-type="application/xhtml+xml" media-overlay="second"/>
	    <item id="first" href="smil/one.smil" media-type="application/smil+xml"/>
	    <item id="second" href="smil/two.smil" media-type="application/smil+xml"/>
	    <item id="a1" href="audio/track%201.wav" media-type="audio/wav"/>
	    <item id="a2" href="audio/track2.wav" media-type="audio/wav"/>
	  </manifest><spine><itemref idref="one"/><itemref idref="two"/></spine></package>`), zip.Deflate)
	for _, chapter := range []string{"one", "two"} {
		write("OPS/"+chapter+".xhtml", fmt.Appendf(nil, `<html xmlns="http://www.w3.org/1999/xhtml"><head><title>%[1]s</title></head><body><p id="a">The first passage of chapter %[1]s.</p><p id="b">The second passage of chapter %[1]s.</p></body></html>`, chapter), zip.Deflate)
	}
	smil := func(chapter, track string) []byte {
		return fmt.Appendf(nil, `<smil xmlns="http://www.w3.org/ns/SMIL" version="3.0"><body><seq>
		  <par><text src="../%[1]s.xhtml#a"/><audio src="../audio/%[2]s.wav" clipBegin="0s" clipEnd="2s"/></par>
		  <par><audio src="../audio/%[2]s.wav" clipBegin="2s" clipEnd="3s"/></par>
		  <par><text src="../%[1]s.xhtml#b"/><audio src="../audio/%[2]s.wav" clipBegin="4s" clipEnd="8s"/></par>
		</seq></body></smil>`, chapter, track)
	}
	write("OPS/smil/one.smil", smil("one", "track%201"), zip.Deflate)
	write("OPS/smil/two.smil", smil("two", "track2"), zip.Deflate)
	// Eight seconds of unsigned 8-bit PCM, mostly silence. Add variation
	// to stay inside the EPUB validator's compression-ratio limit.
	const samples = 8000 * 8
	audio := make([]byte, 44+samples)
	copy(audio, "RIFF")
	binary.LittleEndian.PutUint32(audio[4:], uint32(len(audio)-8))
	copy(audio[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(audio[16:], 16)
	binary.LittleEndian.PutUint16(audio[20:], 1)
	binary.LittleEndian.PutUint16(audio[22:], 1)
	binary.LittleEndian.PutUint32(audio[24:], 8000)
	binary.LittleEndian.PutUint32(audio[28:], 8000)
	binary.LittleEndian.PutUint16(audio[32:], 1)
	binary.LittleEndian.PutUint16(audio[34:], 8)
	copy(audio[36:], "data")
	binary.LittleEndian.PutUint32(audio[40:], samples)
	for i := range samples {
		audio[44+i] = 128 + byte((i*i+i/29)%7)
	}
	write("OPS/audio/track 1.wav", audio, zip.Store)
	write("OPS/audio/track2.wav", audio, zip.Deflate)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestReaderPlaysEPUBMediaOverlaysInARealBrowser(t *testing.T) {
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no chromium; set LISEUR_CHROME to run the browser check")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to drive the browser with")
	}
	parallelBrowser(t)
	f := newBooksFixture(t)
	bookID := f.addBook(t, "narrated", mediaOverlayEPUB(t))
	ts := httptest.NewUnstartedServer(nil)
	wholeServer(t, f, ts, "")
	cookie := f.loginTo(t, ts, "alice")
	cmd := exec.CommandContext(t.Context(), node, filepath.Join("testdata", "readerbrowser.mjs"))
	cmd.Env = append(os.Environ(),
		"SMOKE_CHROME="+chrome,
		"SMOKE_URL="+ts.URL+"/ui/books/"+bookID+"/read",
		"SMOKE_COOKIE="+cookie.Name+"="+cookie.Value,
		"SMOKE_HOST="+strings.TrimPrefix(ts.URL, "http://"),
		"SMOKE_OVERLAY=1",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("EPUB narration in browser: %v\n%s", err, out)
	}
	page, err := f.st.Changes(t.Context(), "u1", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range page.Ops {
		var locator struct {
			Href string `json:"href"`
		}
		if json.Unmarshal(op.LocatorJSON, &locator) == nil && locator.Href == "OPS/two.xhtml" {
			return
		}
	}
	t.Fatal("following narration did not sync the second chapter")
}
