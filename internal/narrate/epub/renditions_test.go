package epub

import (
	"slices"
	"testing"
)

func TestRenditionRepairsEmptyAndDuplicateIDs(t *testing.T) {
	const chapter = `<html id=""><body xml:id=' '><p class="lead" id='' title="first">Hello</p><p id="note">Note</p><p xml:id="note"><a id="note" href="ch.xhtml#note">Back</a></p><span xmlns:x="urn:custom" x:id="note" id="liseur-p1"/><p xml:id="end"/></body></html>`
	docs := map[string][]byte{"ch.xhtml": []byte(chapter)}
	a := new(Archive)
	for _, lang := range []string{"", "fr"} {
		raw, ids, err := a.renditionDoc(docs["ch.xhtml"], "ch.xhtml", lang, true, docs)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids, []string{"liseur-p1x", "note", "liseur-p3", "end"}) {
			t.Fatalf("unexpected block IDs: %v", ids)
		}
		href := "ch.xhtml#note"
		if lang != "" {
			href = "liseur-fr-ch.xhtml#note"
		}
		want := `<html><body><p class="lead" title="first" id="liseur-p1x">Hello</p><p id="note">Note</p><p id="liseur-p3"><a href="` + href + `">Back</a></p><span xmlns:x="urn:custom" x:id="note" id="liseur-p1"/><p xml:id="end"/></body></html>`
		if string(raw) != want {
			t.Errorf("unexpected chapter: %s", raw)
		}
		again, next, err := a.renditionDoc(raw, "ch.xhtml", "", true, docs)
		if err != nil || !slices.Equal(ids, next) || string(again) != string(raw) {
			t.Fatalf("adding another language changed repaired IDs: %v %v", next, err)
		}
	}
}

func TestRenditionRejectsAmbiguousAttributeOffsets(t *testing.T) {
	chapter := []byte(`<p class="a"id=""data-x=" b='1' id='2'">Text</p>`)
	if _, _, err := new(Archive).renditionDoc(chapter, "ch.xhtml", "", true, nil); err == nil {
		t.Fatal("malformed tag was rewritten inside a quoted value")
	}
}
