package api

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (m *mcpService) readingTools() []mcp.Tool {
	confirm := confirmProp()
	return []mcp.Tool{
		{Name: "edit_reading", Title: "Update reading status, rating or review", Scope: oauth.ScopeReadingWrite, Requires: oauth.ScopeReading, Write: true,
			Description: "Update the reader's status, rating or review without moving their reading position. Choose exactly one of work_id or book_id. Preview one field at a time.",
			InputSchema: objectSchema(map[string]any{
				"work_id": strProp("Work ID.", maxIDLen), "book_id": strProp("Catalog book instead of work_id. Requires library access.", maxIDLen),
				"field": enumProp("Field to change.", "status", "rating", "review"),
				"value": map[string]any{
					"description": "For status use a listed choice or automatic to infer it. For rating use 2–10 half-stars (9 means 4.5 stars). For review use nonempty text. Only rating and review accept null to clear.",
					"anyOf": []any{
						enumProp("Reading status. With want_to_read, progress past 5% determines the displayed status.", "finished", "reading", "paused", "did_not_finish", "want_to_read", "automatic"),
						intProp("Rating in half-stars.", 2, 10),
						strProp("Review.", 8192),
						map[string]any{"type": "null"},
					},
				},
				"confirm": confirm}, "field", "value"), Call: m.editReading},
		{Name: "edit_annotation", Title: "Create, edit or delete an annotation", Scope: oauth.ScopeReadingWrite, Requires: oauth.ScopeReading, Write: true,
			Description: "Create, edit or delete a private annotation. Notes need body. Highlights and bookmarks need a real reader locator. Edit by annotation_id, omitting unchanged fields. Delete by ID without edits. Preview first.",
			InputSchema: objectSchema(map[string]any{"action": enumProp("Operation.", "create", "edit", "delete"), "work_id": strProp("Work ID.", maxIDLen),
				"annotation_id": strProp("Required for edit or delete. Omit on creation.", 64), "kind": enumProp("Required for creation.", "highlight", "note", "bookmark"),
				"locator":     map[string]any{"type": "object", "description": "Reader locator for a highlight or bookmark."},
				"progression": numProp("Fraction of the book from 0 to 1, e.g. 0.5 for halfway.", 0, 1),
				"edition_sha": strProp("Edition digest for creation only.", 128), "excerpt": strProp("Quoted text.", m.s.Cfg.Ops.AnnotationMaxExcerptBytes),
				"body": strProp("Note text.", m.s.Cfg.Ops.AnnotationMaxBodyBytes), "color": strProp("Highlight color token.", 32), "confirm": confirm}, "action", "work_id"), Call: m.editAnnotation},
	}
}

func (m *mcpService) editReading(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		WorkID  string `json:"work_id"`
		BookID  string `json:"book_id"`
		Field   string
		Value   json.RawMessage
		Confirm string
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if (in.WorkID == "") == (in.BookID == "") || len(in.Value) == 0 {
		return nil, mcp.Errorf("supply one work_id or book_id and a value")
	}
	a, _ := oauth.AccessFrom(ctx)
	uid := a.UserID
	st := m.s.St
	before := map[string]any{"field": in.Field}
	if in.BookID != "" {
		if !oauth.HasScope(a, oauth.ScopeLibrary) || requireID("book_id", in.BookID) != nil {
			return nil, mcp.Errorf("book_id requires library access and a valid ID")
		}
		target, _, _, err := m.metadataTarget(ctx, uid, in.BookID)
		if err != nil {
			return nil, err
		}
		in.WorkID = target.WorkID
		before["book_id"], before["edition"] = in.BookID, target.Digest
	} else {
		if err := requireID("work_id", in.WorkID); err != nil {
			return nil, err
		}
		if _, err := st.WorkByID(ctx, uid, in.WorkID); err != nil {
			return nil, editError(err)
		}
	}
	before["work_id"] = in.WorkID
	var act store.Op
	var evaluation store.EvaluationWrite
	if in.Field == "status" {
		act = store.Op{Kind: store.OpKindStatus, Origin: store.OriginNative}
		if json.Unmarshal(in.Value, &act.ReadingStatus) != nil || act.Validate() != nil || act.ReadingStatus == store.ReadingStatusUnread {
			return nil, mcp.Errorf("invalid status; use automatic to restore inferred status")
		}
		var current store.WorkReading
		if in.WorkID != "" {
			readings, err := st.WorkReadings(ctx, uid, []string{in.WorkID})
			if err != nil {
				return nil, err
			}
			current = readings[in.WorkID]
		}
		seq := current.NewestSeq()
		before["value"], before["choice"], before["seq"] = current.Resolve(), current.Choice, seq
		act.ExpectedSeq, act.Progression = &seq, current.Progression
	} else {
		value, reason := evaluationValue(in.Field, in.Value)
		if reason != "" {
			return nil, mcp.Errorf("%s", reason)
		}
		var head string
		before["value"] = nil
		if in.WorkID != "" {
			fields, err := st.ReadEvaluation(ctx, uid, in.WorkID)
			if err != nil {
				return nil, editError(err)
			}
			for _, f := range fields {
				if f.Field == in.Field {
					head = f.ID
					before["value"] = json.RawMessage(f.Value)
				}
			}
		}
		before["write_id"] = head
		evaluation = store.EvaluationWrite{ExpectedHead: &head, Field: in.Field, Value: value, ID: store.NewID(), WriterID: store.NewID(), Revision: 1}
	}
	after := map[string]any{"field": in.Field, "value": in.Value}
	if preview, err := editPreview(ctx, "reading", before, after, in.Confirm); preview != nil || err != nil {
		return preview, err
	}
	if in.BookID != "" {
		result, _, err := m.s.resolveBookWork(ctx, uid, in.BookID, false, m.now())
		if err != nil {
			return nil, editError(err)
		}
		if result.Confidence == "low" || len(result.ConflictingWorkIDs) > 0 || (!result.Created && result.WorkID != in.WorkID) || (result.Created && in.WorkID != "") {
			return nil, mcp.Errorf("work changed; preview again")
		}
		in.WorkID = result.WorkID
	}
	if in.Field == "status" {
		act.OpID, act.WorkID, act.ClientTS = store.NewID(), in.WorkID, m.now().UTC()
		results, err := st.AppendOps(ctx, uid, "mcp:"+a.GrantID, []store.Op{act})
		if err != nil {
			return nil, editError(err)
		}
		if len(results) != 1 || results[0].Status != "applied" {
			return nil, mcp.Errorf("status was not saved")
		}
	} else if err := st.WriteEvaluation(ctx, uid, in.WorkID, evaluation); err != nil {
		return nil, editError(err)
	}
	return map[string]any{"work_id": in.WorkID, "applied": true}, nil
}

func (m *mcpService) editAnnotation(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		Action               string
		WorkID               string `json:"work_id"`
		ID                   string `json:"annotation_id"`
		Kind                 string
		Edition              *string `json:"edition_sha"`
		Locator              json.RawMessage
		Progression          *float64
		Excerpt, Color, Body *string
		Confirm              string
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := requireID("work_id", in.WorkID); err != nil {
		return nil, err
	}
	a, _ := oauth.AccessFrom(ctx)
	st := m.s.St
	if _, err := st.WorkByID(ctx, a.UserID, in.WorkID); err != nil {
		return nil, editError(err)
	}
	list, err := st.WorkAnnotations(ctx, a.UserID, in.WorkID)
	if err != nil {
		return nil, err
	}
	before := map[string]any{"work_id": in.WorkID}
	item := annotationWriteJSON{WorkID: in.WorkID, Kind: in.Kind, EditionSHA: in.Edition}
	switch in.Action {
	case "create":
		if in.ID != "" {
			return nil, mcp.Errorf("omit annotation_id on creation")
		}
		var seq int64
		for _, entry := range list {
			seq = max(seq, entry.Seq)
		}
		before["latest_seq"] = seq
	case "edit", "delete":
		if in.ID == "" || in.Kind != "" || in.Edition != nil {
			return nil, mcp.Errorf("supply annotation_id and omit kind and edition_sha")
		}
		for _, entry := range list {
			if entry.ID != in.ID {
				continue
			}
			item = annotationWriteJSON{ID: entry.ID, BaseRev: entry.Rev, WorkID: entry.WorkID, Kind: string(entry.Kind), EditionSHA: entry.EditionSHA, Locator: entry.LocatorJSON, Progression: entry.Progression, Excerpt: entry.Excerpt, Body: entry.Body, Color: entry.Color}
			before["annotation"] = item
			break
		}
		if item.ID == "" {
			return nil, mcp.Errorf("annotation not found")
		}
	default:
		return nil, mcp.Errorf("unknown action")
	}
	changed := in.Progression != nil || in.Locator != nil || in.Body != nil || in.Excerpt != nil || in.Color != nil
	var write store.AnnotationWrite
	var after any
	if in.Action == "delete" {
		if changed {
			return nil, mcp.Errorf("delete accepts no edits")
		}
		after = map[string]bool{"deleted": true}
	} else {
		if !changed {
			return nil, mcp.Errorf("supply changes")
		}
		if in.Progression != nil {
			item.Progression = in.Progression
		}
		if in.Locator != nil {
			if in.Locator[0] != '{' || !locatorObject(in.Locator) {
				return nil, mcp.Errorf("supply a nonempty locator object")
			}
			item.Locator = in.Locator
		}
		if in.Body != nil {
			item.Body = *in.Body
		}
		if in.Excerpt != nil {
			item.Excerpt = *in.Excerpt
		}
		if in.Color != nil {
			item.Color = *in.Color
		}
		if strings.ContainsRune(item.Body+item.Excerpt, 0) || (item.EditionSHA != nil && strings.ContainsRune(*item.EditionSHA, 0)) {
			return nil, mcp.Errorf("invalid text")
		}
		after = item
		if item.ID == "" {
			item.ID = store.NewID()
		}
		item.ClientTS = rfc3339(m.now())
		var reason string
		write, reason = m.s.validateAnnotationWrite(item)
		if reason != "" {
			return nil, mcp.Errorf("%s", reason)
		}
	}
	if preview, err := editPreview(ctx, "annotation", before, after, in.Confirm); preview != nil || err != nil {
		return preview, err
	}
	var result store.AnnotationResult
	if in.Action == "delete" {
		result, err = st.DeleteAnnotation(ctx, a.UserID, item.ID, item.BaseRev)
	} else {
		var results []store.AnnotationResult
		results, err = st.PushAnnotations(ctx, a.UserID, "mcp:"+a.GrantID, []store.AnnotationWrite{write}, m.s.Cfg.Ops.AnnotationMaxPerWork)
		if len(results) == 1 {
			result = results[0]
		}
	}
	if err != nil {
		return nil, editError(err)
	}
	if result.Status != "applied" {
		if result.Reason != "" {
			return nil, mcp.Errorf("annotation rejected: %s", result.Reason)
		}
		return nil, mcp.Errorf("annotation changed; preview again")
	}
	return map[string]any{"applied": true, "annotation_id": item.ID, "revision": result.Rev}, nil
}

func locatorObject(raw json.RawMessage) bool {
	var obj map[string]json.RawMessage
	return json.Unmarshal(raw, &obj) == nil && len(obj) > 0
}
