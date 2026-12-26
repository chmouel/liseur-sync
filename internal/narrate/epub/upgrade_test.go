package epub

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeMultilingualEPUB2(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.epub")
	f, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	add := func(name, data string) {
		t.Helper()
		if err := WriteEntry(z, name, zip.Store, strings.NewReader(data)); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="Book/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	add("Book/content.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="2.0" unique-identifier="book">
	<metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf">
	<dc:title>Morning</dc:title><dc:language> en </dc:language><dc:identifier opf:scheme="local">original</dc:identifier>
	<dc:creator opf:role="aut">Jane</dc:creator><meta name="cover" content="art"/></metadata>
	<manifest><item id="liseur-nav" href="ch.xhtml" media-type="application/xhtml+xml"/>
	<item id="art" href="cover.jpg" media-type="image/jpeg"/>
	<item id="toc" href="nav/toc.ncx" media-type="application/x-dtbncx+xml"/></manifest>
	<spine toc="toc"><itemref idref="liseur-nav"/></spine></package>`)
	add("Book/cover.jpg", "cover")
	add("Book/ch.xhtml", `<!DOCTYPE   html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd"><html xmlns="http://www.w3.org/1999/xhtml"><head><title>Morning</title></head><body id=""><p id="one">Hello</p><p id="one">Again</p></body></html>`)
	add("Book/nav/toc.ncx", `<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/"><head><meta name="dtb:uid" content=""/></head>
	<navMap><navPoint><navLabel><text>One</text></navLabel><content src="../ch.xhtml"/>
	<navPoint><navLabel><text>Sun &amp; sky</text></navLabel><content src="../ch.xhtml#one"/></navPoint></navPoint></navMap></ncx>`)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	src := input
	for _, lang := range []string{"fr", "es"} {
		a, err := OpenArchive(src)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = a.Close() }()
		book, err := a.PrepareTranslation(lang, true)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, p := range book.Paragraphs {
			lines = append(lines, lang+" "+p.Text)
		}
		src = filepath.Join(dir, lang+".epub")
		out, err := os.Create(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := book.Write(a, out, lines); err != nil {
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
	}
	check := func(filename, name string, expected ...string) {
		t.Helper()
		a, err := OpenArchive(filename)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = a.Close() }()
		raw, err := a.Read(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range expected {
			if !strings.Contains(string(raw), want) {
				t.Errorf("%s missing %s: %s", name, want, raw)
			}
		}
	}
	check(input, "Book/content.opf", `version="2.0"`)
	check(src, "Book/content.opf", `version="3.0"`, `id="book">original`, `property="dcterms:modified"`, `properties="cover-image"`, `id="liseur-nav-2" properties="nav" href="nav/liseur-nav.xhtml"`)
	check(src, "Book/ch.xhtml", `<!DOCTYPE html>`, `id="one">Hello`, `id="liseur-p2">Again`)
	check(src, mapping, `href="Book/ch.xhtml#liseur-p2"`)
	check(src, "Book/nav/toc.ncx", `content="original"`)
	check(src, "Book/nav/liseur-nav.xhtml", `xml:lang="en"`, `epub:type="toc"`, `href="../ch.xhtml#one">Sun &amp; sky`)
	for _, lang := range []string{"fr", "es"} {
		check(src, "Book/liseur-"+lang+"-ch.xhtml", `id="liseur-p2">`+lang+` Again`)
		check(src, mapping, `href="Book/liseur-`+lang+`-ch.xhtml#liseur-p2"`)
		check(src, "Book/liseur-"+lang+"-content.opf", `version="3.0"`, `id="book">urn:uuid:`, `href="nav/liseur-`+lang+`-liseur-nav.xhtml"`)
		check(src, "Book/nav/liseur-"+lang+"-liseur-nav.xhtml", `</a><ol><li><a href="../liseur-`+lang+`-ch.xhtml#one">`+lang+` Sun &amp; sky`)
	}
}
