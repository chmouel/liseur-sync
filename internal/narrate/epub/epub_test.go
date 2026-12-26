package epub

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestChapterTextSkipsHiddenAndNotes(t *testing.T) {
	raw := []byte(`<html xmlns:epub="http://www.idpf.org/2007/ops"><body>
<p>A <i>quiet</i> morning.<span hidden="">Ignore</span></p>
<p>Time<span epub:type="noteref">1</span> to go.</p>
<aside epub:type="footnote">Note</aside>
<script>var x = 1;</script>
<p aria-hidden="true">Hidden</p>
</body></html>`)
	got, err := ChapterText(raw)
	if err != nil {
		t.Fatalf("ChapterText: %v", err)
	}
	want := "A quiet morning.\nTime to go."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestChapterTextRejectsEntityDeclarations(t *testing.T) {
	raw := []byte(`<!DOCTYPE html [<!ENTITY x "expanded">]><html><body>&x;</body></html>`)
	if _, err := ChapterText(raw); err == nil {
		t.Fatal("expected error for entity declaration")
	}
}

func TestChapterTextEncoding(t *testing.T) {
	// ISO-8859-1 "Café !"
	raw := append([]byte(`<?xml version="1.0" encoding="iso-8859-1"?><p>Caf`), 0xe9, '&', 'n', 'b', 's', 'p', ';', '!')
	got, err := ChapterText(raw)
	if err != nil {
		t.Fatalf("ChapterText: %v", err)
	}
	if got != "Café !" {
		t.Fatalf("got %q, want %q", got, "Café !")
	}
}

func TestNormalizeForModelFrenchAndEnglish(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"L’œil éclairait déjà les collines!", "l'oeileclairaitdejalescollines"},
		{"don't stop — café", "don'tstopcafe"},
		{"« C’est l’été »", "c'estl'ete"},
		{"Æsir & Straße", "aesirstrasse"},
	}
	for _, tc := range cases {
		got := NormalizeForModel(tc.in)
		if got != tc.want {
			t.Errorf("NormalizeForModel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUTF16OffsetsWithEmojiAndAccents(t *testing.T) {
	first := "🌱 Le soleil éclairait déjà les collines."
	last := "Le ciel était bleu quand nous sommes partis."
	chText := first + "\n" + last
	book, err := BuildBook("deadbeef", "fr", []Chapter{{Href: "one.xhtml", Text: chText}})
	if err != nil {
		t.Fatalf("BuildBook: %v", err)
	}
	if len(book.Passages) != 2 {
		t.Fatalf("got %d passages, want 2", len(book.Passages))
	}
	u16 := utf16.Encode([]rune(chText))
	for _, p := range book.Passages {
		got := string(utf16.Decode(u16[p.StartOffset:p.EndOffset]))
		if got != p.Text {
			t.Fatalf("UTF-16 slice mismatch: got %q, want %q", got, p.Text)
		}
	}
	// 🌱 is 2 UTF-16 code units, followed by space (1), so "Le" starts at 3.
	if book.Words[0].Text != "Le" || book.Words[0].StartOffset != 3 || book.Words[0].EndOffset != 5 {
		t.Fatalf("unexpected first word: %+v", book.Words[0])
	}
	// Second passage starts right after first + '\n' (len(utf16(first)) + 1).
	wantSecondStart := len(utf16.Encode([]rune(first))) + 1
	if book.Passages[1].StartOffset != wantSecondStart {
		t.Fatalf("second passage start = %d, want %d", book.Passages[1].StartOffset, wantSecondStart)
	}
}

func TestReadBookSpineOrderAndRecovery(t *testing.T) {
	dir := t.TempDir()
	epubPath := filepath.Join(dir, "book.epub")
	f, err := os.Create(epubPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	writeEntry := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	writeEntry("mimetype", "application/epub+zip")
	writeEntry("META-INF/container.xml", `<container><rootfile full-path="Book/package.opf"/></container>`)
	writeEntry("Book/package.opf", `
<package><metadata><language>fr-CA</language></metadata><manifest>
  <item id="end" href="end.htm" media-type="text/html"/>
  <item id="missing" href="missing.xhtml"/>
  <item id="start" href="first%20page.xhtml#intro" media-type="application/xhtml+xml"/>
</manifest><spine>
  <itemref idref="broken"/><itemref idref="start"/>
  <itemref idref="missing"/><itemref idref="end"/>
</spine></package>`)
	writeEntry("Book/First Page.xhtml", `<html xmlns:epub="http://www.idpf.org/2007/ops"><body><p>&mdash; Café&nbsp;? Oui &amp; non.</p><aside epub:type="footnote">Skip</aside><p>Fin.</p></body></html>`)
	writeEntry("Book/end.htm", `<P>Un & deux<br>Trois<p hidden>Skip<p>Quatre`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	if err := Validate(epubPath); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	book, err := ReadBook(epubPath)
	if err != nil {
		t.Fatalf("ReadBook: %v", err)
	}
	if book.Language != "fr" {
		t.Fatalf("language = %q, want fr", book.Language)
	}
	if len(book.Chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(book.Chapters))
	}
	if book.Chapters[0].Href != "Book/First Page.xhtml" || !strings.Contains(book.Chapters[0].Text, "— Café ? Oui & non.\nFin.") {
		t.Fatalf("chapter 0 = %+v", book.Chapters[0])
	}
	if book.Chapters[1].Href != "Book/end.htm" || book.Chapters[1].Text != "Un & deux\nTrois\nQuatre" {
		t.Fatalf("chapter 1 = %+v", book.Chapters[1])
	}
}

func TestMultilingualPassageBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []string
	}{
		{"🌙「夜です。」静かですね！？次の朝。", []string{"🌙「夜です。」", "静かですね！？", "次の朝。"}},
		{"下雨了。你去哪儿？“回家！”", []string{"下雨了。", "你去哪儿？", "“回家！”"}},
		{"هل نذهب؟نعم، الآن.\nԵրևան։ Գարուն է։", []string{"هل نذهب؟", "نعم، الآن.", "Երևան։", "Գարուն է։"}},
		{"« Ça va ? » Oui…\u00a0Puis 3.14 euros.", []string{"« Ça va ? »", "Oui…", "Puis 3.14 euros."}},
		{"Er blieb stehen. »Was ist los?«", []string{"Er blieb stehen.", "»Was ist los?«"}},
	} {
		got := SplitPassages(tc.text)
		if len(got) != len(tc.want) {
			t.Errorf("%q: got %+v, want %q", tc.text, got, tc.want)
			continue
		}
		u16 := utf16.Encode([]rune(tc.text))
		for i, sp := range got {
			if sp.Text != tc.want[i] || string(utf16.Decode(u16[sp.StartOffset:sp.EndOffset])) != sp.Text {
				t.Errorf("passage %d in %q: %+v, want %q", i, tc.text, sp, tc.want[i])
			}
		}
	}
}
