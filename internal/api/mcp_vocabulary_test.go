package api

import (
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPEditVocabulary(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	token := f.assistantToken(t, f.user.ID, oauth.ScopeVocabulary, oauth.ScopeVocabularyWrite)
	read := f.assistantToken(t, f.user.ID, oauth.ScopeVocabulary)
	other := f.assistantToken(t, f.other.ID)
	ctx := t.Context()
	now := time.Now().UTC()
	occ := []byte(`[{"occurrence_key":"one","sentence":"Hello","encounters":1}]`)
	word := store.VocabularyWordWrite{Word: "Hello", Language: "en", Normalized: "hello", AddedAt: now, OccurrencesJSON: occ, Baseline: &store.VocabularyBaseline{DueAt: now, Repetitions: 1}}
	if _, err := f.st.PushVocabularyWords(ctx, f.user.ID, "phone", []store.VocabularyWordWrite{word}, 100); err != nil {
		t.Fatal(err)
	}
	review := store.VocabularyReviewWrite{ReviewID: "one", Language: "en", Normalized: "hello", WordGeneration: 1, Rating: "GOOD", ReviewedAt: now, IntervalMinutes: 10, DueAt: now.Add(10 * time.Minute)}
	if _, err := f.st.PushVocabularyReviews(ctx, f.user.ID, "phone", []store.VocabularyReviewWrite{review}); err != nil {
		t.Fatal(err)
	}
	checkReview := func(deleted bool) {
		t.Helper()
		page, err := f.st.VocabularyChanges(ctx, f.user.ID, 0, 10, 1<<20)
		if err != nil || len(page.Reviews) != 1 || page.Reviews[0].Deleted() != deleted {
			t.Fatal(page, err)
		}
	}
	edit := map[string]any{"action": "edit", "language": "en", "normalized": "hello", "notes": "A greeting", "definition": "Bonjour", "translation_language": "fr"}
	del := map[string]any{"action": "delete", "language": "en", "normalized": "hello"}
	if _, msg := f.call(t, read, "edit_vocabulary", edit); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	if _, msg := f.call(t, other, "edit_vocabulary", edit); !strings.Contains(msg, "existing word") {
		t.Fatal(msg)
	}
	preview := f.mustCall(t, token, "edit_vocabulary", del)
	f.applyPreview(t, token, "edit_vocabulary", edit)
	got, ok, err := f.st.VocabularyWord(ctx, f.user.ID, "en", "hello")
	if err != nil || !ok || got.Notes != "A greeting" || got.Baseline == nil || len(got.Occurrences) != 1 || got.Definition == nil || *got.Definition != "Bonjour" {
		t.Fatal(got, err)
	}
	edit["notes"], edit["definition"], edit["translation_language"] = "", "", ""
	f.applyPreview(t, token, "edit_vocabulary", edit)
	got, ok, err = f.st.VocabularyWord(ctx, f.user.ID, "en", "hello")
	if err != nil || !ok || got.Definition != nil || got.TranslationLanguage != nil || got.Notes != "" {
		t.Fatal(got, err)
	}
	checkReview(false)
	del["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "edit_vocabulary", del); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	delete(del, "confirm")
	f.applyPreview(t, token, "edit_vocabulary", del)
	if words := f.mustCall(t, token, "list_vocabulary", map[string]any{})["words"].([]any); len(words) != 0 {
		t.Fatal(words)
	}
	checkReview(true)
	add := map[string]any{"action": "add", "language": "en", "normalized": "hello", "word": "Hello"}
	if out := f.applyPreview(t, token, "edit_vocabulary", add); out["generation"] != float64(2) {
		t.Fatal(out)
	}
}
