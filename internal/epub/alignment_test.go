package epub

import "testing"

func TestAlignmentCanonicalText(t *testing.T) {
	text, err := alignmentText("<html><head><title>Title</title></head><body><p>  Cafe<em>\u0301</em>   😀.<a epub:type='noteref'>1</a></p><div hidden>no</div><p>Oui. Non.</p><aside epub:type='footnote'>Note</aside></body></html>")
	if err != nil || text != "Café 😀.\nOui. Non." {
		t.Fatal(text, err)
	}
	var m SentenceManifest
	if err = m.appendResource("part.xhtml", text); err != nil {
		t.Fatal(err)
	}
	if len(m.Sentences) != 3 || m.Sentences[1].Start != 9 || m.Sentences[1].End != 13 || m.Sentences[1].Before != "Café 😀.\n" || m.Sentences[1].After != " Non." {
		t.Fatalf("unexpected UTF-16 offsets or context: %+v", m)
	}
}
