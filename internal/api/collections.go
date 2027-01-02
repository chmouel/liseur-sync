package api

import (
	"errors"
	"net/http"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) handleCollections(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	if r.Method == http.MethodPut {
		var next store.Collections
		if decodeBatch(w, r, 8<<20, &next) {
			return
		}
		if next.Version == "" || next.Items == nil {
			writeError(w, http.StatusBadRequest, "version and collections are required")
			return
		}
		err := s.St.SaveCollections(r.Context(), tok.UserID, next, nil)
		switch {
		case errors.Is(err, store.ErrInvalidCollection):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "work not found")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, "collections changed, reload before saving")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not save collections")
		default:
			writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
		}
		return
	}
	result, err := s.St.Collections(r.Context(), tok.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load collections")
		return
	}
	writeJSON(w, http.StatusOK, result)
}
