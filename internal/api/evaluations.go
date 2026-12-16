package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) HandleWriteEvaluation(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body struct {
		ID       string          `json:"write_id"`
		WriterID string          `json:"writer_id"`
		Revision int64           `json:"revision"`
		Field    string          `json:"field"`
		Value    json.RawMessage `json:"value"`
	}
	if decodeBatch(w, r, 65536, &body) {
		return
	}
	if strings.TrimSpace(body.WriterID) == "" || len(body.WriterID) > 64 || strings.ContainsRune(body.WriterID, 0) || body.Revision <= 0 || body.Revision > 9007199254740991 {
		writeError(w, http.StatusBadRequest, "writer_id and positive safe-integer revision required")
		return
	}
	if len(body.ID) == 0 || len(body.ID) > 64 || strings.ContainsRune(body.ID, 0) || len(body.Value) == 0 {
		writeError(w, http.StatusBadRequest, "write_id and value required")
		return
	}
	canonical, reason := evaluationValue(body.Field, body.Value)
	if reason != "" {
		writeError(w, http.StatusBadRequest, reason)
		return
	}
	err := s.St.WriteEvaluation(r.Context(), tok.UserID, r.PathValue("id"), store.EvaluationWrite{ID: body.ID, WriterID: body.WriterID, Revision: body.Revision, Field: body.Field, Value: canonical})
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "work not found")
	case errors.Is(err, store.ErrIDMismatch):
		writeError(w, http.StatusConflict, "write_id reused with different content")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "write failed")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
	}
}

func (s *Server) HandleReadEvaluation(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	fields, err := s.St.ReadEvaluation(r.Context(), tok.UserID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "work not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read failed")
		return
	}
	out := []map[string]any{}
	for _, field := range fields {
		out = append(out, map[string]any{"field": field.Field, "value": json.RawMessage(field.Value), "write_id": field.ID, "updated_at": field.UpdatedAt.UTC().Format(time.RFC3339Nano)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"fields": out})
}

func (s *Server) HandleEvaluationHeads(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	heads, err := s.St.EvaluationHeads(r.Context(), tok.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"heads": heads})
}

func evaluationValue(field string, value json.RawMessage) (string, string) {
	canonical := "null"
	switch field {
	case "rating":
		if string(value) != "null" {
			var rating int
			if json.Unmarshal(value, &rating) != nil || rating < 2 || rating > 10 {
				return "", "rating must be 2 through 10 half-stars, or null"
			}
			canonical = strconv.Itoa(rating)
		}
	case "review":
		if string(value) != "null" {
			var review string
			if !utf8.Valid(value) || json.Unmarshal(value, &review) != nil || strings.ContainsRune(review, 0) || len(review) > 8192 || strings.TrimSpace(review) == "" {
				return "", "review must be non-empty UTF-8, at most 8192 bytes, or null"
			}
			encoded, _ := json.Marshal(review)
			canonical = string(encoded)
		}
	default:
		return "", "field must be rating or review"
	}
	return canonical, ""
}
