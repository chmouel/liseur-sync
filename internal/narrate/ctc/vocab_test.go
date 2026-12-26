package ctc

import "testing"

func TestNormalizeWordPreservesVocabAccents(t *testing.T) {
	fr := DefaultFrenchVocab()
	if got := fr.NormalizeWord("L’éclair"); got != "l'éclair" {
		t.Fatalf("FR NormalizeWord = %q, want l'éclair", got)
	}
	if got := fr.NormalizeWord("cœur"); got != "coeur" {
		t.Fatalf("FR NormalizeWord(cœur) = %q, want coeur", got)
	}
	en := DefaultEnglishVocab()
	if got := en.NormalizeWord("Café"); got != "cafe" {
		t.Fatalf("EN NormalizeWord(Café) = %q, want cafe", got)
	}
}
