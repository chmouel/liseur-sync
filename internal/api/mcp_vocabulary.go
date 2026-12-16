package api

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (m *mcpService) vocabularyTool() mcp.Tool {
	return mcp.Tool{Name: "edit_vocabulary", Title: "Edit saved words", Scope: oauth.ScopeVocabularyWrite, Requires: oauth.ScopeVocabulary, Write: true,
		Description: "Add a word, edit its definition or notes, or delete it together with its examples and reviews. Use the exact language and normalized key from list_vocabulary. Omit unchanged fields and use an empty string to clear a definition or notes. Preview before applying.",
		InputSchema: objectSchema(map[string]any{
			"action":               enumProp("Operation.", "add", "edit", "delete"),
			"language":             strProp("Language of the word.", 80),
			"normalized":           strProp("Word key in this language.", 512),
			"word":                 strProp("Display spelling. Required for add.", 512),
			"definition":           strProp("Meaning or translation.", 24576),
			"translation_language": strProp("Language of the translation.", 80),
			"notes":                strProp("Personal notes.", 12288),
			"confirm":              strProp("Omit to preview. Repeat with the returned digest after approval.", 64),
		}, "action", "language", "normalized"), Call: m.editVocabulary}
}

type vocabularyFields struct {
	Word                string  `json:"word"`
	Definition          *string `json:"definition"`
	TranslationLanguage *string `json:"translation_language"`
	Notes               string  `json:"notes"`
}

func (m *mcpService) editVocabulary(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Action, Language, Normalized, Confirm string
		Word, Definition, Notes               *string
		TranslationLanguage                   *string `json:"translation_language"`
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if vocabTextReason("language", in.Language, 1, 80) != "" || vocabTextReason("normalized", in.Normalized, 1, 512) != "" || strings.TrimSpace(in.Language) == "" || strings.TrimSpace(in.Normalized) == "" {
		return nil, mcp.Errorf("invalid language or normalized key")
	}
	a, _ := oauth.AccessFrom(ctx)
	current, found, err := m.s.St.VocabularyWord(ctx, a.UserID, in.Language, in.Normalized)
	if err != nil {
		return nil, err
	}
	live := found && !current.Deleted()
	changed := in.Word != nil || in.Definition != nil || in.Notes != nil || in.TranslationLanguage != nil
	switch in.Action {
	case "add":
		if live || in.Word == nil {
			return nil, mcp.Errorf("add requires a new key and a word")
		}
	case "edit":
		if !live || !changed {
			return nil, mcp.Errorf("edit requires an existing word and changes")
		}
	case "delete":
		if !live || changed {
			return nil, mcp.Errorf("delete requires an existing word and no changes")
		}
	default:
		return nil, mcp.Errorf("invalid action")
	}
	before := map[string]any{"language": in.Language, "normalized": in.Normalized, "revision": current.Rev, "generation": current.Generation}
	var fields vocabularyFields
	now := m.now().UTC().Format(time.RFC3339Nano)
	input := vocabularyWordWriteJSON{Language: in.Language, Normalized: in.Normalized, BaseRev: current.Rev, Deleted: in.Action == "delete", AddedAt: now}
	if live {
		fields = vocabularyFields{Word: current.Word, Definition: current.Definition, TranslationLanguage: current.TranslationLanguage, Notes: current.Notes}
		before["fields"] = fields
		before["examples"] = len(current.Occurrences)
		input.AddedAt = current.AddedAt.UTC().Format(time.RFC3339Nano)
	}
	if in.Word != nil {
		fields.Word = *in.Word
	}
	if in.Definition != nil {
		fields.Definition = in.Definition
		if *in.Definition == "" {
			fields.Definition = nil
		}
	}
	if in.TranslationLanguage != nil {
		fields.TranslationLanguage = in.TranslationLanguage
		if *in.TranslationLanguage == "" {
			fields.TranslationLanguage = nil
		}
	}
	if in.Notes != nil {
		fields.Notes = *in.Notes
	}
	if !input.Deleted && strings.TrimSpace(fields.Word) == "" {
		return nil, mcp.Errorf("word required")
	}
	input.Word, input.Definition, input.TranslationLanguage, input.Notes = fields.Word, fields.Definition, fields.TranslationLanguage, fields.Notes
	write, reason := m.s.validateVocabularyWordWrite(input)
	if reason != "" {
		return nil, mcp.Errorf("%s", reason)
	}
	after := map[string]any{"action": in.Action}
	if input.Deleted {
		after["deletes_examples_and_reviews"] = true
	} else {
		// Preserve the reader's exact anchors and imported schedule across text edits.
		if live {
			write.Baseline, write.OccurrencesJSON = current.Baseline, current.OccurrencesJSON
			write.DefinitionEdited, write.DefinitionUpdatedAt, write.NotesUpdatedAt = current.DefinitionEdited, current.DefinitionUpdatedAt, current.NotesUpdatedAt
		}
		if in.Definition != nil || in.TranslationLanguage != nil {
			write.DefinitionEdited = true
			stamp := m.now().UTC()
			write.DefinitionUpdatedAt = &stamp
		}
		if in.Notes != nil {
			stamp := m.now().UTC()
			write.NotesUpdatedAt = &stamp
		}
		size := store.VocabularyWordEncodedSize(store.VocabularyWord{DeviceID: "mcp:" + a.GrantID, Language: write.Language, Normalized: write.Normalized, Word: write.Word, Definition: write.Definition, TranslationLanguage: write.TranslationLanguage, Notes: write.Notes, OccurrencesJSON: write.OccurrencesJSON})
		if size > vocabularyMaxPerItemBytes {
			return nil, mcp.Errorf("word with its examples is too large")
		}
		after["fields"] = fields
	}
	if preview, err := editPreview(ctx, "vocabulary", before, after, in.Confirm); preview != nil || err != nil {
		return preview, err
	}
	results, err := m.s.St.PushVocabularyWords(ctx, a.UserID, "mcp:"+a.GrantID, []store.VocabularyWordWrite{write}, m.s.Cfg.Ops.VocabularyMaxWords)
	if err != nil {
		return nil, editError(err)
	}
	if len(results) != 1 || results[0].Status != "applied" {
		return nil, mcp.Errorf("word changed or word limit reached; preview again")
	}
	return map[string]any{"applied": true, "revision": results[0].Rev, "generation": results[0].Generation}, nil
}
