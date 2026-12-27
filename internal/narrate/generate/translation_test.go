package generate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

func TestTranslationRoundTrip(t *testing.T) {
	path := testEPUBWithNavigation(t, `<title>Rain</title><creator>Jane</creator><language>en</language>`,
		`<p xml:lang="en" id="start">A <em>quiet</em> day.</p><code>skip</code><span translate="no">Jane</span>`,
		`<html lang='en'><nav><a href='ch.xhtml#start'>One</a></nav></html>`)
	a, err := epub.OpenArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	b, err := a.PrepareTranslation("fr", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Paragraphs) != 3 || b.Paragraphs[1].Text != "A ⟦1⟧quiet⟦2⟧ day." {
		t.Fatalf("%+v", b.Paragraphs)
	}
	lines := []string{"Pluie & <vent>", "Une journée calme.", "Un"}
	if b.Write(a, io.Discard, lines) == nil {
		t.Fatal("accepted missing emphasis")
	}
	lines[1] = "Une journée ⟦1⟧calme⟦2⟧."
	var out bytes.Buffer
	if err := b.Write(a, &out, lines); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "translated.epub")
	if err := os.WriteFile(dest, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	translated, err := epub.OpenArchive(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = translated.Close() }()
	for file, want := range map[string]string{
		"package.opf": `<title>Pluie &amp; &lt;vent&gt;</title><creator>Jane</creator><language>fr</language>`,
		"ch.xhtml":    `<p xml:lang="fr" id="start">Une journée <em>calme</em>.</p><code>skip</code><span translate="no">Jane</span>`,
		"nav.xhtml":   `<html lang='fr'><nav><a href='ch.xhtml#start'>Un</a>`,
	} {
		got, err := translated.Read(file)
		if err != nil || !strings.Contains(string(got), want) {
			t.Fatalf("%s: %s (%v)", file, got, err)
		}
	}
}

func TestTranslateReviewResume(t *testing.T) {
	path := testEPUB(t, "<language>en</language>", "<p>Green <em>light</em></p><p>Again.</p>")
	dir := filepath.Dir(path)
	out := filepath.Join(dir, "translated.epub")
	var stages []string
	var progress TranslationProgress
	report := func(_ string, p TranslationProgress) error { progress = p; return nil }
	api := responseTransport(func(r *http.Request) *http.Response {
		var req struct {
			Input string
			Text  struct{ Format struct{ Name string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		stage := req.Text.Format.Name
		stages = append(stages, stage)
		var data string
		switch stage {
		case "studying":
			data = `{"style":"short sentences","characters":"","terms":[{"source":"Green","target":"vert"}]}`
		case "translating":
			if !strings.Contains(req.Input, "short sentences") || !strings.Contains(req.Input, "vert") {
				t.Fatal("missing guide or terms")
			}
			data = `{"paragraphs":[{"id":1,"text":"Feu ⟦1⟧vert"},{"id":2,"text":"À nouveau."}]}`
		case "reviewing":
			if len(stages) == 3 {
				return &http.Response{StatusCode: 429, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"insufficient_quota"}}`))}
			}
			data = `{"corrections":[{"id":2,"text":"Encore.","reason":"tone"}]}`
		default:
			t.Fatalf("unexpected stage %q", stage)
		}
		body := fmt.Sprintf(`{"status":"completed","output":[{"content":[{"type":"output_text","text":%q}]}],"usage":{"input_tokens":2}}`, data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
	})
	c := Client{Text: config.NarrateProvider{APIKey: "test", Model: "text", BaseURL: config.OpenAIBaseURL}, Transport: api}
	opts := TranslationOptions{Language: "fr"}
	if err := c.Translate(t.Context(), dir, out, opts, Usage{}, report); err == nil || !strings.Contains(err.Error(), "quota") {
		t.Fatalf("expected quota failure: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("published incomplete output")
	}
	if err := c.Translate(t.Context(), dir, out, opts, progress.Usage, report); err != nil {
		t.Fatal(err)
	}
	if strings.Join(stages, ",") != "studying,translating,reviewing,reviewing" || progress.Usage.Input != 6 || progress.Completed != 2 {
		t.Fatalf("calls=%v progress=%+v", stages, progress)
	}
	b, err := epub.ReadBook(out)
	if err != nil || b.Language != "fr" || b.Chapters[0].Text != "Feu vert\nEncore." {
		t.Fatalf("translated book: %+v: %v", b, err)
	}
}

func TestTranslateSplitResume(t *testing.T) {
	dir := filepath.Dir(testEPUB(t, "<language>en</language>", "<p>First.</p><p>Second.</p>"))
	out := filepath.Join(dir, "result.epub")
	calls := 0
	api := responseTransport(func(r *http.Request) *http.Response {
		calls++
		var data string
		switch calls {
		case 1, 2:
			data = `{"paragraphs":[{"id":2,"text":"Missing first paragraph"}]}`
		case 3:
			data = `{"paragraphs":[{"id":1,"text":"Premier."}]}`
		case 4:
			data = `{"paragraphs":[{"id":2,"text":"Deuxième."}]}`
		default:
			t.Fatal("retried a paid request")
		}
		body := fmt.Sprintf(`{"status":"completed","output":[{"content":[{"type":"output_text","text":%q}]}],"usage":{"input_tokens":1}}`, data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
	})
	c := Client{Text: config.NarrateProvider{APIKey: "test", Model: "text", BaseURL: config.OpenAIBaseURL}, Transport: api}
	opts := TranslationOptions{Language: "fr", Quality: "fast", Glossary: map[string]string{}}
	err := c.Translate(t.Context(), dir, out, opts, Usage{}, func(_ string, p TranslationProgress) error {
		if p.Usage.Input == 3 {
			return io.ErrShortWrite
		}
		return nil
	})
	if err == nil || calls != 3 {
		t.Fatalf("expected interrupted progress report, got %v after %d requests", err, calls)
	}
	opts.Glossary = nil
	if err := c.Translate(t.Context(), dir, out, opts, Usage{Input: 3}, func(_ string, p TranslationProgress) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if calls != 4 {
		t.Fatalf("expected split and resume, got %d calls", calls)
	}
}

func TestTranslatePreview(t *testing.T) {
	dir := filepath.Dir(testEPUB(t, "<language>en</language>", "<p>First.</p><p>"+strings.Repeat("Unsent ", 400)+"</p>"))
	out := filepath.Join(dir, "preview.epub")
	api := responseTransport(func(r *http.Request) *http.Response {
		body, err := io.ReadAll(r.Body)
		if err != nil || bytes.Contains(body, []byte("Unsent")) {
			t.Fatal("included text beyond preview in request")
		}
		data := `{"paragraphs":[{"id":1,"text":"Premier."}]}`
		if bytes.Contains(body, []byte(`"name":"studying"`)) {
			data = `{"style":"plain"}`
		}
		resp := fmt.Sprintf(`{"status":"completed","output":[{"content":[{"type":"output_text","text":%q}]}]}`, data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(resp))}
	})
	c := Client{Text: config.NarrateProvider{APIKey: "test", Model: "text", BaseURL: config.OpenAIBaseURL}, Transport: api}
	opts := TranslationOptions{Language: "fr", Quality: "standard", Preview: true}
	if err := c.Translate(t.Context(), dir, out, opts, Usage{}, func(string, TranslationProgress) error { return nil }); err != nil {
		t.Fatal(err)
	}
	b, err := epub.ReadBook(out)
	if err != nil || !strings.HasPrefix(b.Chapters[0].Text, "Premier.\nUnsent ") {
		t.Fatalf("bad preview: %v", err)
	}
}

func TestAddRenditions(t *testing.T) {
	src := testEPUBWithNavigation(t, "<language>en</language>", `<p id="one">Hello</p><p>Again</p>`, `<html><body><a href="ch.xhtml#one">Hello</a></body></html>`)
	for _, lang := range []string{"fr", "es"} {
		a, err := epub.OpenArchive(src)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = a.Close() }()
		b, err := a.PrepareTranslation(lang, true)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, p := range b.Paragraphs {
			lines = append(lines, lang+p.Text)
		}
		f, err := os.CreateTemp(t.TempDir(), "book*.epub")
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Write(a, f, lines); err != nil {
			t.Fatal(err)
		}
		f.Close()
		src = f.Name()
	}
	a, err := epub.OpenArchive(src)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	for file, want := range map[string]string{"ch.xhtml": `id="one">Hello`, "liseur-fr-ch.xhtml": "frHello", "liseur-es-ch.xhtml": "esHello", "liseur-es-nav.xhtml": "liseur-es-ch.xhtml#one", "liseur-fr-package.opf": "liseur-fr-ch.xhtml", "liseur-renditions.xhtml": "liseur-es-ch.xhtml#liseur-p2"} {
		raw, err := a.Read(file)
		if err != nil || !strings.Contains(string(raw), want) {
			t.Fatalf("%s: %s %v", file, raw, err)
		}
	}
	if _, err := a.PrepareTranslation("fr", true); err == nil {
		t.Fatal("duplicate language")
	}
}
