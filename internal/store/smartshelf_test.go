package store

import "testing"

func TestSmartShelfSameContentCanonicalizesDefinition(t *testing.T) {
	base := SmartShelf{
		ID: "shelf", Name: "Shelf", Icon: "book", DisplayOrder: 2,
		Definition: `{"version":1,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}}`,
	}
	reordered := base
	reordered.Definition = `{ "sort": {"direction":"ascending","field":"title"}, "filter": {"conditions": [], "match":"all"}, "version": 1 }`
	if !base.SameContent(reordered) {
		t.Fatal("equivalent definition JSON was treated as different content")
	}

	reordered.Definition = `{"version":1,"filter":{"match":"all","conditions":[{"field":"publication_year","operator":"equals","value":9007199254740993}]},"sort":{"field":"title","direction":"ascending"}}`
	base.Definition = `{"version":1,"filter":{"match":"all","conditions":[{"field":"publication_year","operator":"equals","value":9007199254740992}]},"sort":{"field":"title","direction":"ascending"}}`
	if base.SameContent(reordered) {
		t.Fatal("distinct numeric definition values were treated as equal")
	}
}
