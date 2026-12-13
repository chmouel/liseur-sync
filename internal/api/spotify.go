package api

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
)

func commandInRange(cmd spotify.Command) bool {
	if cmd.Offset < 0 || cmd.Index < 0 {
		return false
	}
	if r := cmd.Reading; r != nil && (*r < 0 || *r > 1 || math.IsNaN(*r) || math.IsInf(*r, 0)) {
		return false
	}
	return true
}

func (s *Server) handleSpotify(w http.ResponseWriter, r *http.Request) {
	tok, ok := auth.TokenFrom(r)
	if !ok {
		writeError(w, 401, "authentication required")
		return
	}
	var sp *spotify.Service
	if s.Spotify != nil {
		sp = s.Spotify()
	}
	if sp == nil {
		writeError(w, 404, "Spotify unavailable")
		return
	}
	cmd := spotify.Command{Action: "status"}
	if r.Method == http.MethodPost {
		cmd.Action = ""
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&cmd) != nil || d.Decode(new(any)) != io.EOF || cmd.Action == "status" || cmd.Action == "poll" || cmd.Action == "" || !commandInRange(cmd) {
			writeError(w, 400, "invalid Spotify request")
			return
		}
	}
	st, err := sp.Run(r.Context(), tok.UserID, r.PathValue("id"), cmd)
	var limit spotify.RateLimitError
	switch {
	case err == nil:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, st)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, 404, "no Spotify link")
	case errors.Is(err, store.ErrConflict):
		writeError(w, 409, "refresh positions and retry")
	case errors.Is(err, spotify.ErrAction), errors.Is(err, spotify.ErrAnchor):
		writeError(w, 400, err.Error())
	case errors.As(err, &limit):
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(limit.RetryAfter/time.Second))))
		writeError(w, 429, "Spotify rate limited")
	case errors.Is(err, spotify.ErrUnauthorized):
		writeError(w, 403, "reconnect Spotify or check app permissions")
	default:
		writeError(w, 502, "could not sync Spotify audiobook")
	}
}
