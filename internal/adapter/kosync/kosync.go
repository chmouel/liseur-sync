// Package kosync implements the /adapter/kosync/* endpoints: the four
// calls stock KOReader's kosync plugin makes and CrossPoint session uploads. It translates the legacy
// wire format into native store records (design §7.1).
//
// Auth model: kosync's "username/password" is a dedicated pairing
// credential, never the account password. The user generates a pairing
// code (admin CLI / web UI) and enters it as the kosync password. The
// client never transmits that code: like KOReader's plugin, it sends
// md5(code) and presents that same digest as x-auth-key on every later
// request, so the code is stored as the hash of that derived key.
// users/create redeems it and binds a device slot. Every adapter
// request authenticates with x-auth-user / x-auth-key headers.
package kosync

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

// Server is the kosync adapter.
type Server struct {
	St          store.Store
	Cfg         config.Config // for trusted-proxy-aware rate limiting
	PairingTTL  time.Duration
	AuthRateLim *auth.RateLimiter
	PairingUser func(r *http.Request) string // reserved for future web pairing
	// Files lets GET answer with an XPath derived from a Liseur anchor;
	// nil keeps the percentage.
	Files BookOpener
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// deviceFrom authenticates x-auth-user/x-auth-key. The key is
// MD5(pairing code) as derived by KOReader, stored hashed (SHA-256);
// it globally identifies the device slot. The username must match the
// slot name (constant-time).
func (s *Server) deviceFrom(r *http.Request) (store.KosyncDevice, error) {
	user := r.Header.Get("x-auth-user")
	key := r.Header.Get("x-auth-key")
	if user == "" || key == "" {
		return store.KosyncDevice{}, errAuth
	}
	d, err := s.St.KosyncDeviceByKey(r.Context(), auth.HashSecret(strings.ToLower(key)))
	if err != nil || d.RevokedAt != nil {
		slog.Warn("kosync auth rejected", "reason", "unknown or revoked device", "slot", user, "ip", auth.ClientIP(r, s.Cfg))
		return store.KosyncDevice{}, errAuth
	}
	if subtle.ConstantTimeCompare([]byte(d.DeviceSlot), []byte(user)) != 1 {
		slog.Warn("kosync auth rejected", "reason", "slot mismatch", "slot", user, "ip", auth.ClientIP(r, s.Cfg))
		return store.KosyncDevice{}, errAuth
	}
	// Per-user adapter gate.
	u, err := s.St.UserByID(r.Context(), d.UserID)
	if err != nil || !u.KosyncEnabled {
		slog.Warn("kosync auth rejected", "reason", "user missing or adapter disabled", "slot", user, "ip", auth.ClientIP(r, s.Cfg))
		return store.KosyncDevice{}, errAuth
	}
	return d, nil
}

var errAuth = errString("invalid kosync credentials")

type errString string

func (e errString) Error() string { return string(e) }

// HandleAuth implements GET /users/auth.
func (s *Server) HandleAuth(w http.ResponseWriter, r *http.Request) {
	if _, err := s.deviceFrom(r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"authorized":"OK"}`))
}

// HandleCreateUser implements POST /users/create. The kosync "password"
// is not the pairing code the user typed: every kosync client sends
// md5(password) and then presents that same digest as x-auth-key
// forever after (KOReader's `userkey = md5(password)`, and Readest's
// KOSyncClient does likewise). So what arrives here is the derived key,
// it is matched against the stored hash of that key, and it becomes the
// device slot's credential directly. This route never creates an
// account (ADR-0026). A slot that is already paired answers 402, the
// kosync "user exists" status, and spends nothing: redeeming the code
// and creating the device are one store transaction.
func (s *Server) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	// The derived key is an opaque hex digest with no meaningful
	// surrounding whitespace; trimming is defensive against a client
	// or proxy that pads it.
	req.Password = strings.TrimSpace(req.Password)
	if req.Username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password required"})
		return
	}

	ctx := r.Context()
	now := time.Now()

	// The pairing code was stored as the hash of the key the client
	// derives, so the value received here hashes to it directly.
	userKey := strings.ToLower(req.Password)
	keySHA := auth.HashSecret(userKey)
	ip := auth.ClientIP(r, s.Cfg)

	// A device signing up again with the credential it already paired
	// with is told the account exists, kosync's 402, which every client
	// reads as "now log in". Its code was spent by the first Sign Up, so
	// without this it would be refused as an invalid code instead.
	if d, err := s.St.KosyncDeviceByKey(ctx, keySHA); err == nil && d.RevokedAt == nil &&
		subtle.ConstantTimeCompare([]byte(d.DeviceSlot), []byte(req.Username)) == 1 {
		writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "device slot already paired"})
		return
	}

	_, err := s.St.PairKosyncDevice(ctx, keySHA, store.KosyncDevice{
		DeviceSlot: req.Username, // kosync "username" names the device slot
		KeySHA256:  keySHA,
		Label:      "kosync:" + req.Username,
	}, now)
	switch {
	case err == nil:
	case errors.Is(err, store.ErrSlotTaken):
		slog.Warn("kosync registration rejected", "reason", "device slot already paired", "slot", req.Username, "ip", ip)
		writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "device slot already paired"})
		return
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrConflict):
		slog.Warn("kosync registration rejected", "reason", "invalid, expired or used pairing code", "slot", req.Username, "ip", ip)
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid or expired pairing code"})
		return
	default:
		slog.Error("kosync registration failed", "err", err, "slot", req.Username, "ip", ip)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"username": req.Username})
}

// progressRequest is kosync's PUT body.
type progressRequest struct {
	Document   string  `json:"document"`
	Progress   string  `json:"progress"`   // CRe xpointer
	Percentage float64 `json:"percentage"` // 0..1
	Device     string  `json:"device"`
	DeviceID   string  `json:"device_id"`
	Timestamp  int64   `json:"timestamp"`
}

// HandlePutProgress implements PUT /syncs/progress. Translates to a
// native op: origin=kosync, foreign_pos verbatim, progression as sent
// (0 accepted — the falsy-zero bug is a named regression test).
// Unresolvable digests create a pending work so history is not lost.
func (s *Server) HandlePutProgress(w http.ResponseWriter, r *http.Request) {
	d, err := s.deviceFrom(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var req progressRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if req.Document == "" || req.Progress == "" {
		writeError := map[string]string{"error": "document and progress required"}
		writeJSON(w, http.StatusBadRequest, writeError)
		return
	}
	if req.Percentage < 0 || req.Percentage > 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "percentage out of range"})
		return
	}
	ctx := r.Context()

	clientTS := time.Now()
	if req.Timestamp > 0 {
		clientTS = time.Unix(req.Timestamp, 0) // kosync sends unix seconds
	}
	doc := strings.ToLower(req.Document)
	if err := s.resolveDocument(ctx, d.UserID, doc); err != nil && !errors.Is(err, store.ErrNotFound) && !errors.Is(err, store.ErrConflict) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	opID, _ := auth.NewSecret()
	op := store.Op{
		OpID:        opID,
		DeviceID:    "kosync:" + d.DeviceSlot,
		ClientTS:    clientTS,
		Progression: req.Percentage,
		ForeignPos:  &req.Progress,
		Origin:      store.OriginKosync,
		OriginAlias: strPtr("partial-md5:" + doc),
	}
	res, err := s.St.AppendKosyncOp(
		ctx, d.UserID, doc, "kosync:"+d.DeviceSlot, op)
	if err != nil || res.Status == "conflict" {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"document":  req.Document,
		"timestamp": time.Now().Unix(),
	})
}

// Established aliases keep their history. For a new or pending document,
// try the same evidence as a catalog backfill. Missing, ambiguous and
// conflicting matches leave AppendKosyncOp to record progress as pending.
func (s *Server) resolveDocument(ctx context.Context, userID, doc string) error {
	id, err := s.St.WorkIDByAlias(ctx, userID, "partial-md5", doc)
	if err == nil {
		work, err := s.St.WorkByID(ctx, userID, id)
		if err != nil || !work.Pending {
			return err
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	book, err := s.St.CatalogBookByPartialMD5(ctx, userID, doc)
	if err != nil {
		return err
	}
	ids, author, err := workident.Evidence(ctx, s.St, userID, book.ID)
	if err != nil {
		return err
	}
	proposedID, err := auth.NewSecret()
	if err != nil {
		return err
	}
	proposed, editions, aliases := workident.Plan(userID, proposedID, book, ids, author)
	proposed.CreatedAt = time.Now().UTC()
	_, err = s.St.ResolveCatalogBookWork(ctx, userID, book.ID, proposed, editions, aliases, false, proposed.CreatedAt)
	return err
}

// HandleGetProgress implements GET /syncs/progress/:document. Returns
// the newest op, kosync-shaped: progress = foreign_pos verbatim when
// present, else an XPath derived from a Liseur anchor in the same file,
// else the percentage as a bare string (KOReader accepts that for
// non-CRe engines).
func (s *Server) HandleGetProgress(w http.ResponseWriter, r *http.Request) {
	d, err := s.deviceFrom(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	doc := r.PathValue("document")
	workID, err := s.St.WorkIDByAlias(r.Context(), d.UserID, "partial-md5", strings.ToLower(doc))
	if err != nil {
		// kosync returns 200 with an empty body-ish when unknown; the
		// real server returns {"error":"not found"} — mirror that.
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}
	ops, err := s.St.Positions(r.Context(), d.UserID, workID, 1)
	if err != nil || len(ops) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}
	o := ops[0]
	progress := ""
	if o.ForeignPos != nil {
		progress = *o.ForeignPos
	} else if xp := s.derivedXPath(r.Context(), d.UserID, strings.ToLower(doc), o); xp != "" {
		progress = xp
	} else {
		progress = json.Number(floatToStr(o.Progression)).String()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"document":   doc,
		"progress":   progress,
		"percentage": o.Progression,
		"device":     o.DeviceID,
		"timestamp":  o.ClientTS.Unix(),
	})
}

func floatToStr(f float64) string {
	b, _ := json.Marshal(f)
	return string(b)
}

func strPtr(s string) *string { return &s }

// Mount registers the kosync adapter routes. InsecureHTTP and trusted
// proxies are enforced by the caller's middleware chain.
func (s *Server) Mount(mux *http.ServeMux, secure func(http.Handler) http.Handler) {
	mux.Handle("POST /adapter/kosync/users/create",
		secure(auth.RateLimitIP(s.AuthRateLim, s.Cfg, http.HandlerFunc(s.HandleCreateUser))))
	mux.Handle("GET /adapter/kosync/users/auth",
		secure(auth.RateLimitIP(s.AuthRateLim, s.Cfg, http.HandlerFunc(s.HandleAuth))))
	mux.Handle("POST /adapter/kosync/sessions",
		secure(auth.RateLimitIP(s.AuthRateLim, s.Cfg, http.HandlerFunc(s.HandleSession))))
	mux.Handle("PUT /adapter/kosync/syncs/progress",
		secure(http.HandlerFunc(s.HandlePutProgress)))
	mux.Handle("GET /adapter/kosync/syncs/progress/{document}",
		secure(http.HandlerFunc(s.HandleGetProgress)))
}
