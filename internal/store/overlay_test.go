package store

import (
	"reflect"
	"testing"
)

func TestOverrideTextAndHelpers(t *testing.T) {
	raw := map[string]string{"author": `"Gabriel García Márquez"`, "title": `""`}

	if v, ok := OverrideText(raw, "author"); !ok || v != "Gabriel García Márquez" {
		t.Fatalf("author = %q, %v", v, ok)
	}
	if _, ok := OverrideText(raw, "description"); ok {
		t.Fatal("a field the reader never set reported an override")
	}
	if _, ok := OverrideText(map[string]string{"author": `{"not":"text"}`}, "author"); ok {
		t.Fatal("a non-text value was read as an override")
	}

	// An empty title is never drawn: the reader restores the catalog value
	// with null instead.
	if got := OverrideTitle(raw, "Catalog"); got != "Catalog" {
		t.Fatalf("empty title override replaced the catalog title: %q", got)
	}
	if got := OverrideTitle(nil, "Catalog"); got != "Catalog" {
		t.Fatalf("no override: %q", got)
	}

	catalog := []string{"Inconnu(e)", "Second"}
	if got := OverrideAuthors(raw, catalog); !reflect.DeepEqual(got, []string{"Gabriel García Márquez"}) {
		t.Fatalf("authors = %v", got)
	}
	if got := OverrideAuthors(map[string]string{"author": `""`}, catalog); len(got) != 0 {
		t.Fatalf("an empty author override should remove the credit, got %v", got)
	}
	if got := OverrideAuthors(nil, catalog); !reflect.DeepEqual(got, catalog) {
		t.Fatalf("no override should keep the catalog list, got %v", got)
	}
}

func TestApplyMetadataOverrides(t *testing.T) {
	book := CatalogBook{ID: "b1", Title: "Old", Description: "Old text"}
	rel := CatalogBookRelations{
		Contributors: map[string][]BookContributor{"b1": {
			{ContributorID: "c1", Name: "Inconnu(e)", Role: ContributorRoleAuthor},
			{ContributorID: "c2", Name: "A Translator", Role: "translator"},
		}},
	}
	raw := map[string]string{
		"title":    `"New"`,
		"author":   `"Gabriel García Márquez"`,
		"language": `"fr\nfr\n  es "`,
		"isbn":     `"080442957X"`,
	}
	values, err := ApplyMetadataOverrides(&book, &rel, raw)
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "New" || book.Description != "Old text" {
		t.Fatalf("book = %+v", book)
	}
	if values["author"] != "Gabriel García Márquez" {
		t.Fatalf("values = %v", values)
	}
	if got := rel.Contributors["b1"]; len(got) != 2 || got[0].Name != "A Translator" ||
		got[1].Name != "Gabriel García Márquez" || got[1].Role != ContributorRoleAuthor {
		t.Fatalf("contributors = %+v", got)
	}
	if !reflect.DeepEqual(rel.Languages["b1"], []string{"fr", "es"}) {
		t.Fatalf("languages = %v", rel.Languages["b1"])
	}
	if got := rel.Identifiers["b1"]; len(got) != 1 || got[0].Value != "080442957X" {
		t.Fatalf("identifiers = %+v", got)
	}

	// A book page reads its row before its relations: nil relations only
	// touch the row, and bare maps are allocated rather than panicking.
	row := CatalogBook{ID: "b2", Title: "Old"}
	if _, err := ApplyMetadataOverrides(&row, nil, raw); err != nil || row.Title != "New" {
		t.Fatalf("%+v: %v", row, err)
	}
	var empty CatalogBookRelations
	if _, err := ApplyMetadataOverrides(&row, &empty, raw); err != nil || len(empty.Contributors["b2"]) != 1 {
		t.Fatalf("%+v: %v", empty, err)
	}

	values, err = ApplyMetadataOverrides(&row, nil, map[string]string{"title": `""`})
	if value, ok := values[MetadataTitle]; err != nil || row.Title != "New" || !ok || value != "" {
		t.Fatalf("blank title: display %q, overrides %v, error %v", row.Title, values, err)
	}

	if _, err := ApplyMetadataOverrides(&row, nil, map[string]string{"title": `not json`}); err == nil {
		t.Fatal("corrupt stored JSON was accepted")
	}
}
