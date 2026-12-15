package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) handleAlignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	t, ok := auth.TokenFrom(r)
	if !ok || s.Alignment == nil {
		writeError(w, 404, "alignment unavailable")
		return
	}
	user, book, id := t.UserID, r.PathValue("id"), r.PathValue("job")
	ctx := r.Context()
	var out any
	var err error
	if id == "" {
		if r.Method == "POST" {
			var req alignment.Request
			if decodeBatch(w, r, 4096, &req) {
				return
			}
			out, err = s.Alignment.Submit(ctx, user, book, req)
		} else {
			if _, e := s.St.CatalogBookByID(ctx, user, book); e != nil {
				writeError(w, 404, "book unavailable")
				return
			}
			out = map[string]any{"version": 1, "online": s.Alignment.Online(), "windows_online": s.Alignment.WindowOnline(), "languages": []string{"en", "fr"}, "sources": s.Alignment.List(ctx, user, book, r.URL.Query().Get("source"))}
		}
	} else {
		var j store.AlignmentJob
		var v alignment.Source
		var e error
		if r.Method == "DELETE" {
			if _, e := s.St.CatalogBookByID(ctx, user, book); e != nil {
				writeError(w, 404, "book unavailable")
				return
			}
			j, e = s.St.AlignmentQueue().Find(ctx, user, book, "", id)
		} else {
			j, v, e = s.Alignment.Job(ctx, user, book, id)
		}
		err = e
		if err == nil {
			switch {
			case r.Method == "DELETE":
				err = s.St.AlignmentQueue().Cancel(ctx, id, user)
				if err == nil {
					w.WriteHeader(204)
					return
				}
			case strings.HasSuffix(r.URL.Path, "/result"):
				offset := 0
				if value := r.URL.Query().Get("offset"); value != "" {
					offset, e = strconv.Atoi(value)
					if e != nil {
						writeError(w, 400, "invalid offset")
						return
					}
				}
				out, err = s.Alignment.Result(ctx, j, v, offset)
			default:
				out = j
			}
		}
	}
	switch {
	case err == nil:
		writeJSON(w, 200, out)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, 404, "recording unavailable")
	case errors.Is(err, alignment.ErrNoPosition):
		writeError(w, 409, "no mapped position")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, 400, "invalid request or unsupported book")
	case errors.Is(err, store.ErrQueueFull):
		writeError(w, 429, "preparation queue full")
	case errors.Is(err, alignment.ErrChanged):
		writeError(w, 409, "recording changed or result unavailable")
	default:
		writeError(w, 503, "preparation unavailable")
	}
}

func (s *Server) handleAudioActivity(w http.ResponseWriter, r *http.Request) {
	t, ok := auth.TokenFrom(r)
	if !ok || s.Alignment == nil {
		writeError(w, 404, "alignment unavailable")
		return
	}
	var b struct {
		Recording string `json:"recording_id"`
		Revision  string `json:"source_revision"`
		MS        *int64 `json:"audio_ms"`
	}
	if decodeBatch(w, r, 4096, &b) {
		return
	}
	if b.MS == nil {
		writeError(w, 400, "missing audio time")
		return
	}
	e := s.Alignment.NativeTime(r.Context(), t.UserID, r.PathValue("id"), b.Recording, b.Revision, *b.MS)
	switch {
	case e == nil:
		w.WriteHeader(204)
	case errors.Is(e, store.ErrInvalidInput):
		writeError(w, 400, "invalid recording or time")
	default:
		writeError(w, 404, "recording unavailable")
	}
}
