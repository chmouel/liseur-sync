package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func arrayProp(desc string, item map[string]any, maximum int) map[string]any {
	return map[string]any{"type": "array", "description": desc, "maxItems": maximum, "items": item}
}

func confirmProp() map[string]any {
	return strProp("Omit to preview. Repeat the same request with the returned digest only after the reader approves.", 64)
}

// Bind a preview to the connection, target, proposed change and observed
// state. This is a stale edit check. Authorization runs again on every call.
func editPreview(ctx context.Context, kind string, before, after any, confirm string) (map[string]any, error) {
	a, _ := oauth.AccessFrom(ctx)
	data, err := json.Marshal([]any{a.GrantID, kind, before, after})
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(data)
	revision := hex.EncodeToString(hash[:])
	if confirm != "" {
		if confirm != revision {
			return nil, mcp.Errorf("change or current state differs from preview; preview again")
		}
		return nil, nil
	}
	return map[string]any{"before": before, "after": after, "confirm": revision, "applied": false}, nil
}

func editError(err error) error {
	if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrIDMismatch) {
		return mcp.Errorf("conflicting change; check the current state")
	}
	return mcpErr(err, "edit target")
}

func (m *mcpService) seriesTool(shared bool) mcp.Tool {
	actions := []string{"set", "reset", "rename", "reset_name", "reorder"}
	scope, name, title := oauth.ScopeLibraryWrite, "edit_series", "Edit your series"
	desc := "Change series membership, order or names for this reader only."
	props := map[string]any{
		"book_id": strProp("For set or reset.", maxIDLen),
		"series": arrayProp("For set, replace all memberships on this book. Use [] for none.", objectSchema(map[string]any{
			"series_id": strProp("Existing visible series ID.", maxIDLen),
			"name":      strProp("Create or reuse by name instead of series_id.", maxSeriesNameBytes),
			"position":  map[string]any{"type": "number", "description": "Volume number, e.g. 1 or 1.5. Omit for an unnumbered book."},
		}), maxSeriesClaimItems),
		"series_id": strProp("Series for all actions except set and reset.", maxIDLen),
		"name":      strProp("New series name.", maxSeriesNameBytes),
		"order": arrayProp("For reorder, place each book once in this series, preserving other memberships.", objectSchema(map[string]any{
			"book_id":  strProp("Book ID.", maxIDLen),
			"position": map[string]any{"type": "number", "description": "New volume number, e.g. 2.5 between 2 and 3."},
		}, "book_id", "position"), maxSeriesReorderItems),
		"confirm": confirmProp(),
	}
	layer := store.SeriesSourcePersonal
	if shared {
		layer = store.SeriesSourceShared
		scope, name, title = oauth.ScopeSharedWrite, "edit_shared_series", "Change series for everyone"
		desc = "Change shared series for everyone as an administrator. Merge moves memberships to the surviving series and removes the source series. Split moves one folder's books to a new series."
		actions = append(actions, "merge", "split")
		props["into"] = strProp("For merge, the surviving series ID.", maxIDLen)
		props["folder_id"] = strProp("For split, move this folder's books into a newly named series.", maxIDLen)
	}
	props["action"] = enumProp("Operation.", actions...)
	return mcp.Tool{Name: name, Title: title, Scope: scope, Requires: oauth.ScopeLibrary, Write: true,
		Description: desc + " Reset restores inherited memberships. Rename changes the display name and reset_name restores it. Preview before applying.",
		InputSchema: objectSchema(props, "action"),
		Call:        func(ctx context.Context, raw json.RawMessage) (any, error) { return m.editSeries(ctx, layer, raw) }}
}

type seriesEdit struct {
	Action   string                `json:"action"`
	BookID   string                `json:"book_id,omitempty"`
	Series   []seriesClaimItemBody `json:"series"`
	SeriesID string                `json:"series_id,omitempty"`
	Name     string                `json:"name,omitempty"`
	Order    []struct {
		BookID   string   `json:"book_id"`
		Position *float64 `json:"position"`
	} `json:"order,omitempty"`
	Into     string `json:"into,omitempty"`
	FolderID string `json:"folder_id,omitempty"`
	Confirm  string `json:"confirm,omitempty"`
}

func (m *mcpService) editSeries(ctx context.Context, layer store.SeriesSource, raw json.RawMessage) (any, error) {
	var in seriesEdit
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	uid := mcpUser(ctx)
	st := m.s.St
	if layer == store.SeriesSourceShared {
		u, err := st.UserByID(ctx, uid)
		if err != nil {
			return nil, err
		}
		if !u.IsAdmin {
			return nil, mcp.Errorf("shared changes require an administrator")
		}
	}
	if len(in.Name) > store.MaxSeriesNameBytes || strings.ContainsRune(in.Name, 0) {
		return nil, mcp.Errorf("invalid name")
	}
	before := map[string]any{"layer": layer}
	var apply func() error
	switch in.Action {
	case "set", "reset":
		if err := requireID("book_id", in.BookID); err != nil {
			return nil, err
		}
		if (in.Action == "set") != (in.Series != nil) || len(in.Series) > maxSeriesClaimItems {
			return nil, mcp.Errorf("supply a series array only for set")
		}
		layers, err := st.BookSeriesLayers(ctx, uid, in.BookID)
		if err != nil {
			return nil, editError(err)
		}
		before["memberships"] = layers
		items := make([]store.SeriesClaimItem, 0, len(in.Series))
		for _, s := range in.Series {
			if (s.SeriesID == "") == (strings.TrimSpace(s.Name) == "") || len(s.Name) > maxSeriesNameBytes || strings.ContainsRune(s.Name, 0) {
				return nil, mcp.Errorf("each series needs a name or series_id")
			}
			if s.SeriesID != "" {
				if _, err := st.CatalogEntityByID(ctx, uid, s.SeriesID, store.EntitySeries); err != nil {
					return nil, editError(err)
				}
			}
			items = append(items, store.SeriesClaimItem{SeriesID: s.SeriesID, Name: s.Name, Position: s.Position})
		}
		prior := layers.PersonalUpdatedAt
		if layer == store.SeriesSourceShared {
			prior = layers.SharedUpdatedAt
		}
		apply = func() error {
			at := time.Now()
			if prior != nil && !store.ClaimRevision(at).After(*prior) {
				at = prior.Add(time.Millisecond)
			}
			mutation := store.SeriesClaimMutation{At: at, IfUpdatedAt: prior}
			var outcome store.SeriesClaimOutcome
			var err error
			if in.Action == "set" {
				outcome, err = st.SetBookSeriesOverride(ctx, uid, in.BookID, layer, items, mutation)
			} else {
				outcome, err = st.ClearBookSeriesOverride(ctx, uid, in.BookID, layer, mutation)
			}
			if outcome == store.SeriesClaimStale {
				return store.ErrConflict
			}
			return err
		}
	default:
		if err := requireID("series_id", in.SeriesID); err != nil {
			return nil, err
		}
		entity, err := st.CatalogEntityByID(ctx, uid, in.SeriesID, store.EntitySeries)
		if err != nil {
			return nil, editError(err)
		}
		before["series"] = entityJSON(entity)
		if layer == store.SeriesSourceShared {
			before["shared_rename"] = entity.SharedRename
		}
		switch in.Action {
		case "rename", "reset_name":
			if in.Action == "rename" && strings.TrimSpace(in.Name) == "" {
				return nil, mcp.Errorf("name required")
			}
			apply = func() error {
				if in.Action == "rename" {
					return st.SetSeriesName(ctx, uid, in.SeriesID, layer, in.Name, time.Now())
				}
				return st.ClearSeriesName(ctx, uid, in.SeriesID, layer)
			}
		case "reorder":
			if len(in.Order) == 0 || len(in.Order) > maxSeriesReorderItems {
				return nil, mcp.Errorf("invalid order length")
			}
			states := map[string]store.BookSeriesLayers{}
			order := make([]store.SeriesPlacement, 0, len(in.Order))
			for _, p := range in.Order {
				if _, ok := states[p.BookID]; ok || p.Position == nil || p.BookID == "" {
					return nil, mcp.Errorf("each placement requires a unique book_id and a position")
				}
				state, err := st.BookSeriesLayers(ctx, uid, p.BookID)
				if err != nil {
					return nil, editError(err)
				}
				states[p.BookID] = state
				order = append(order, store.SeriesPlacement{BookID: p.BookID, Position: p.Position})
			}
			before["books"] = states
			apply = func() error { return st.ReorderSeries(ctx, uid, in.SeriesID, layer, order, time.Now()) }
		case "merge":
			if layer != store.SeriesSourceShared || in.Into == "" || in.Into == in.SeriesID {
				return nil, mcp.Errorf("merge requires two different shared series")
			}
			survivor, err := st.CatalogEntityByID(ctx, uid, in.Into, store.EntitySeries)
			if err != nil {
				return nil, editError(err)
			}
			before["survivor"] = entityJSON(survivor)
			apply = func() error { _, err := st.MergeSeries(ctx, uid, in.SeriesID, in.Into, time.Now()); return err }
		case "split":
			if layer != store.SeriesSourceShared || in.FolderID == "" || strings.TrimSpace(in.Name) == "" {
				return nil, mcp.Errorf("split requires shared access, folder_id and name")
			}
			if _, err := st.FolderByID(ctx, uid, in.FolderID); err != nil {
				return nil, editError(err)
			}
			apply = func() error {
				_, err := st.SplitSeriesFolder(ctx, uid, in.SeriesID, in.FolderID, in.Name, time.Now())
				return err
			}
		default:
			return nil, mcp.Errorf("invalid series action")
		}
	}
	confirm := in.Confirm
	in.Confirm = ""
	if preview, err := editPreview(ctx, "series", before, in, confirm); preview != nil || err != nil {
		return preview, err
	}
	if err := apply(); err != nil {
		return nil, editError(err)
	}
	return map[string]any{"applied": true, "layer": layer, "action": in.Action}, nil
}
