package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/store"
)

// opReqJSON is the inbound shape of POST /v1/ops. It carries only the
// fields a client sends, and progression is a pointer on purpose: a
// missing or null value is a rejected request, not a silent 0. opJSON
// keeps a plain float64 because it also builds responses (opToJSON),
// where a pointer would risk emitting "progression": null to every
// existing client — a worse regression than the bug this guards. 0 is a
// legitimate position (a reader at the very start of a book still
// syncs); only null, absent, non-finite or out-of-range is refused.
type opReqJSON struct {
	OpID        string          `json:"op_id"`
	WorkID      string          `json:"work_id"`
	EditionSHA  *string         `json:"edition_sha"`
	ClientTS    string          `json:"client_ts"`
	Progression *float64        `json:"progression"`
	Locator     json.RawMessage `json:"locator"`
	ForeignPos  *string         `json:"foreign_pos"`
	// Kind is absent for a position op and "status" for an explicit
	// reading-status act (ADR-0066). Nothing else is accepted.
	Kind          *string `json:"kind"`
	ReadingStatus *string `json:"reading_status"`
	Coverage      *string `json:"coverage"`
}

// HandlePushOps implements POST /v1/ops — batch, idempotent on op_id.
// The token's server-side device_id stamps every op; a client-supplied
// device_id is ignored.
//
// Validation stops at the first bad item and refuses the whole batch:
// the append is atomic, so partial state is never an option, and the
// refusal names the item (code, item_index, op_id) so the client can
// set it aside and send the rest again. Whether the work exists is
// decided by the store inside the append transaction, not here — a
// check before the transaction could pass and the work be deleted
// before the insert, turning a recoverable refusal into a 500.
func (s *Server) HandlePushOps(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body struct {
		Ops []opReqJSON `json:"ops"`
	}
	if decodeBatch(w, r, s.Cfg.Ops.MaxBodyBytes, &body) {
		return
	}
	if len(body.Ops) == 0 {
		writeError(w, http.StatusBadRequest, "ops required")
		return
	}
	if len(body.Ops) > s.Cfg.Ops.MaxBatch {
		writeBatchTooLarge(w, s.Cfg.Ops.MaxBatch)
		return
	}

	ops := make([]store.Op, len(body.Ops))
	for i, in := range body.Ops {
		refuse := func(code, what string, limit int) {
			writeItemRefusal(w, code, "op", "op_id", in.OpID, i, what, limit)
		}
		if in.OpID == "" || len(in.OpID) > 64 {
			in.OpID = ""
			refuse(errCodeMissingField, "op_id required", 0)
			return
		}
		if in.WorkID == "" {
			refuse(errCodeMissingField, "work_id required", 0)
			return
		}
		if in.Progression == nil {
			refuse(errCodeMissingField, "progression required", 0)
			return
		}
		// Written as the negation of the in-range test so a NaN (both
		// comparisons false) is rejected rather than let through, which
		// the naive `p < 0 || p > 1` would do.
		if p := *in.Progression; !(p >= 0 && p <= 1) {
			refuse(errCodeProgression, "progression out of range [0,1]", 0)
			return
		}
		if len(in.Locator) > s.Cfg.Ops.MaxLocatorBytes {
			refuse(errCodeLocatorTooBig, "locator too large", s.Cfg.Ops.MaxLocatorBytes)
			return
		}
		ts, err := time.Parse(time.RFC3339Nano, in.ClientTS)
		if err != nil {
			refuse(errCodeBadTime, "bad client_ts", 0)
			return
		}
		if ts.After(time.Now().Add(24 * time.Hour)) {
			refuse(errCodeTimeInFuture, "client_ts in the future", 0)
			return
		}
		op := store.Op{
			OpID:        in.OpID,
			WorkID:      in.WorkID,
			EditionSHA:  in.EditionSHA,
			ClientTS:    ts,
			Progression: *in.Progression,
			LocatorJSON: in.Locator,
			ForeignPos:  in.ForeignPos,
			Origin:      store.OriginNative,
		}
		if in.Kind != nil {
			// Only "status" is a value a client may name. An empty
			// string and an explicit "position" are refused rather than
			// read as absent: the store normalises an *absent* kind for
			// every writer that predates ADR-0066, and a client that
			// spells a field out must mean what it says.
			if *in.Kind != string(store.OpKindStatus) {
				refuse(errCodeBadValue, `kind is "status" or absent`, 0)
				return
			}
			op.Kind = store.OpKindStatus
		}
		if in.ReadingStatus != nil {
			switch store.ReadingStatus(*in.ReadingStatus) {
			case store.ReadingStatusFinished, store.ReadingStatusUnread, store.ReadingStatusAutomatic, store.ReadingStatusWantToRead, store.ReadingStatusReading, store.ReadingStatusPaused, store.ReadingStatusDidNotFinish:
			default:
				refuse(errCodeBadValue, "reading_status must be finished, unread, automatic, want_to_read, reading, paused or did_not_finish", 0)
				return
			}
			if op.Kind != store.OpKindStatus {
				refuse(errCodeBadValue, "reading_status belongs to a status op", 0)
				return
			}
			op.ReadingStatus = store.ReadingStatus(*in.ReadingStatus)
		}
		if in.Coverage != nil {
			switch store.Coverage(*in.Coverage) {
			case store.CoverageFull, store.CoveragePartial:
			default:
				refuse(errCodeBadValue, "coverage must be full or partial", 0)
				return
			}
			if op.Kind == store.OpKindStatus {
				refuse(errCodeBadValue, "coverage belongs to a position op", 0)
				return
			}
			op.Coverage = store.Coverage(*in.Coverage)
		}
		if op.Kind == store.OpKindStatus && op.ReadingStatus == "" {
			refuse(errCodeMissingField, "reading_status required on a status op", 0)
			return
		}
		// One shape rule for both kinds (ADR-0066): a status act names
		// a reading status and is refused without one, and coverage
		// belongs to a position. The checks above are the wire's; this
		// is the invariant every writer shares.
		if err := op.Validate(); err != nil {
			what := strings.TrimPrefix(err.Error(), store.ErrInvalidInput.Error()+": ")
			refuse(errCodeBadValue, what, 0)
			return
		}
		ops[i] = op
	}

	results, err := s.St.AppendOps(r.Context(), tok.UserID, tok.DeviceID, ops)
	if err != nil {
		if writeStoreItemError(w, err, "op", "op_id") {
			return
		}
		slog.Error("push ops: append failed", "err", err)
		writeError(w, http.StatusInternalServerError, "append failed")
		return
	}
	type item struct {
		OpID   string `json:"op_id"`
		Status string `json:"status"`
		Seq    int64  `json:"seq,omitempty"`
		Reason string `json:"reason,omitempty"`
	}
	out := struct {
		Results []item `json:"results"`
	}{Results: make([]item, len(results))}
	for i, r := range results {
		out.Results[i] = item{OpID: r.OpID, Status: r.Status, Seq: r.Seq, Reason: r.Reason}
	}
	writeJSON(w, http.StatusOK, out)
}

// HandleChanges implements GET /v1/changes?since=<seq>&limit=<n>.
//
// A cursor that does not parse, or is negative, is refused rather than
// read as zero: zero means "replay everything", and a client that sent
// garbage should hear so, not silently get a full history.
func (s *Server) HandleChanges(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var since int64
	if raw := r.URL.Query().Get("since"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			writeError(w, http.StatusBadRequest, "since must be a non-negative integer")
			return
		}
		since = v
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	page, err := s.St.Changes(r.Context(), tok.UserID, since, limit)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			slog.Info("changes: client gone", "err", err, "since", since)
		} else {
			slog.Error("changes: store failed", "err", err, "since", since)
		}
		writeError(w, http.StatusInternalServerError, "changes failed")
		return
	}
	if page.ResyncNeeded {
		writeJSON(w, http.StatusGone, map[string]any{
			"error":          "resync_required",
			"high_water":     page.HighWater,
			"heads_endpoint": "/v1/heads",
			"message":        "since is below the compaction horizon; fetch /v1/heads and resume from its snapshot_seq",
		})
		return
	}
	out := struct {
		Ops            []opJSON         `json:"ops"`
		HighWater      int64            `json:"high_water"`
		HasMore        bool             `json:"has_more"`
		FurthestFloors map[string]int64 `json:"furthest_floors"`
	}{HighWater: page.HighWater, HasMore: page.HasMore, FurthestFloors: page.FurthestFloors}
	if out.FurthestFloors == nil {
		out.FurthestFloors = map[string]int64{}
	}
	derive := s.newLocatorDeriver(r)
	defer derive.close()
	for _, o := range page.Ops {
		out.Ops = append(out.Ops, derive.op(o))
	}
	if out.Ops == nil {
		out.Ops = []opJSON{}
	}
	writeJSON(w, http.StatusOK, out)
}

// HandlePositions implements GET /v1/works/{id}/positions?limit=50.
func (s *Server) HandlePositions(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	workID := r.PathValue("id")
	if _, err := s.St.WorkByID(r.Context(), tok.UserID, workID); err != nil {
		writeError(w, http.StatusNotFound, "work not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	switch {
	case limit <= 0:
		limit = 50
	case limit > 200:
		limit = 200
	}
	snapshot, err := s.St.PositionSnapshot(r.Context(), tok.UserID, workID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "positions failed")
		return
	}
	out := struct {
		Ops           []opJSON `json:"ops"`
		Furthest      []opJSON `json:"furthest"`
		FurthestFloor int64    `json:"furthest_floor"`
		Status        []opJSON `json:"status"`
	}{Ops: []opJSON{}, Furthest: []opJSON{}, FurthestFloor: snapshot.FurthestFloor, Status: []opJSON{}}
	derive := s.newLocatorDeriver(r)
	defer derive.close()
	for _, o := range snapshot.Ops {
		out.Ops = append(out.Ops, derive.op(o))
	}
	for _, o := range snapshot.Furthest {
		out.Furthest = append(out.Furthest, derive.op(o))
	}
	for _, o := range snapshot.Status {
		out.Status = append(out.Status, derive.op(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// HandleHeads implements GET /v1/heads — the newest op of each kind per
// (work, device), plus an atomic snapshot seq. The resync recovery
// protocol. A position and a status act are separate heads: the act is
// not a move, so it cannot stand in for the place this device is at
// (ADR-0066).
func (s *Server) HandleHeads(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	h, err := s.St.HeadsFor(r.Context(), tok.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "heads failed")
		return
	}
	out := struct {
		Ops            []opJSON         `json:"ops"`
		Furthest       []opJSON         `json:"furthest"`
		FurthestFloors map[string]int64 `json:"furthest_floors"`
		SnapshotSeq    int64            `json:"snapshot_seq"`
	}{Ops: []opJSON{}, Furthest: []opJSON{}, FurthestFloors: h.FurthestFloors, SnapshotSeq: h.SnapshotSeq}
	if out.FurthestFloors == nil {
		out.FurthestFloors = map[string]int64{}
	}
	derive := s.newLocatorDeriver(r)
	defer derive.close()
	for _, o := range h.Ops {
		out.Ops = append(out.Ops, derive.op(o))
	}
	for _, o := range h.Furthest {
		out.Furthest = append(out.Furthest, derive.op(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// HandleForgetFurthest implements POST /v1/works/{id}/furthest/forget
// (ADR-0054). It raises the work's furthest floor to upto_seq, clamped
// to the work's newest op, so every furthest candidate at or below it
// stops counting. The op log is untouched and the floor never falls,
// so a repeated request answers the same floor.
func (s *Server) HandleForgetFurthest(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var req struct {
		UptoSeq *int64 `json:"upto_seq"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, s.Cfg.Ops.MaxBodyBytes)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.UptoSeq == nil {
		writeError(w, http.StatusBadRequest, "upto_seq required")
		return
	}
	if *req.UptoSeq < 0 {
		writeError(w, http.StatusBadRequest, "upto_seq must be a non-negative integer")
		return
	}
	floor, err := s.St.ForgetFurthest(r.Context(), tok.UserID, r.PathValue("id"), *req.UptoSeq)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "work not found")
		return
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "upto_seq must be a non-negative integer")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "forget failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"furthest_floor": floor})
}
