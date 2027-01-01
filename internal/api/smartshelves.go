package api

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/smartshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

var smartShelfIcons = []string{"book", "bookmark", "clock", "headphones", "heart", "star", "tag"}

type smartShelfRequest struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Icon             string          `json:"icon"`
	Definition       json.RawMessage `json:"definition"`
	DisplayOrder     int             `json:"display_order"`
	ExpectedRevision int64           `json:"expected_revision"`
}

type smartShelfReorderRequest struct {
	Items []struct {
		ID       string `json:"id"`
		Revision int64  `json:"revision"`
	} `json:"items"`
}

type smartShelfResponse struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Icon         string          `json:"icon"`
	Definition   json.RawMessage `json:"definition"`
	DisplayOrder int             `json:"display_order"`
	Revision     int64           `json:"revision"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty"`
}

func smartShelfJSON(shelf store.SmartShelf) smartShelfResponse {
	return smartShelfResponse{
		ID: shelf.ID, Name: shelf.Name, Icon: shelf.Icon,
		Definition: json.RawMessage(shelf.Definition), DisplayOrder: shelf.DisplayOrder,
		Revision: shelf.Revision, CreatedAt: shelf.CreatedAt,
		UpdatedAt: shelf.UpdatedAt, DeletedAt: shelf.DeletedAt,
	}
}

func smartShelvesJSON(shelves []store.SmartShelf) []smartShelfResponse {
	out := make([]smartShelfResponse, 0, len(shelves))
	for _, shelf := range shelves {
		out = append(out, smartShelfJSON(shelf))
	}
	return out
}

func decodeSmartShelfRequest(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return false
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "trailing JSON")
		return false
	}
	return true
}

func validateSmartShelfRequest(body smartShelfRequest) (string, error) {
	name := strings.TrimSpace(body.Name)
	if name == "" || len(name) > 80 || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return "", errors.New("name must be UTF-8 text between 1 and 80 bytes")
	}
	if !slices.Contains(smartShelfIcons, body.Icon) {
		return "", errors.New("unknown icon")
	}
	if body.DisplayOrder < 0 || int64(body.DisplayOrder) > math.MaxInt32 {
		return "", errors.New("display_order is out of range")
	}
	if body.ExpectedRevision < 0 || body.ExpectedRevision > 9007199254740991 {
		return "", errors.New("expected_revision is out of range")
	}
	if len(body.Definition) == 0 {
		return "", errors.New("definition is required")
	}
	if _, err := smartshelf.Decode(body.Definition, false); err != nil {
		return "", err
	}
	return name, nil
}

func writeSmartShelfError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "smart shelf not found")
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusGone, "deleted smart shelf IDs cannot be reused")
	case errors.Is(err, store.ErrStaleRevision):
		writeError(w, http.StatusConflict, "smart shelf revision is stale")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid smart shelf request")
	case errors.Is(err, errSmartShelfUnavailable):
		writeError(w, http.StatusUnprocessableEntity, "smart shelf uses fields not stored by this server")
	default:
		writeError(w, http.StatusInternalServerError, "smart shelf operation failed")
	}
}

func writeSmartShelfPage(w http.ResponseWriter, count, offset int, books []smartShelfMatchedBook) {
	response := map[string]any{"count": count, "offset": offset, "books": books}
	next := offset + len(books)
	if next < count && next <= maxSmartShelfOffset {
		response["next_offset"] = next
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) HandlePreviewSmartShelf(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body smartShelfPreviewRequest
	if !decodeSmartShelfRequest(w, r, &body) {
		return
	}
	limit := 50
	if body.Limit != nil {
		limit = *body.Limit
	}
	if body.Offset < 0 || body.Offset > maxSmartShelfOffset || limit < 1 || limit > 100 {
		writeError(w, http.StatusBadRequest, "invalid preview page")
		return
	}
	definition, err := smartshelf.Decode(body.Definition, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid smart shelf definition")
		return
	}
	count, books, err := s.matchSmartShelf(r.Context(), tok.UserID, definition, body.Offset, limit, true)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeSmartShelfPage(w, count, body.Offset, books)
}

func (s *Server) HandleSmartShelfBooks(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	id := r.PathValue("id")
	if !validSmartShelfID(id) {
		writeError(w, http.StatusBadRequest, "invalid smart shelf id")
		return
	}
	offset, limit, ok := parseSmartShelfPage(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid smart shelf page")
		return
	}
	shelf, err := s.St.SmartShelf(r.Context(), tok.UserID, id)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	if shelf.DeletedAt != nil {
		writeError(w, http.StatusGone, "smart shelf was deleted")
		return
	}
	definition, err := smartshelf.Decode([]byte(shelf.Definition), false)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "stored smart shelf definition is unsupported")
		return
	}
	count, books, err := s.matchSmartShelf(r.Context(), tok.UserID, definition, offset, limit, true)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeSmartShelfPage(w, count, offset, books)
}

func (s *Server) HandleSmartShelves(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	shelves, err := s.St.ListSmartShelves(r.Context(), tok.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "smart shelf list failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shelves": smartShelvesJSON(shelves)})
}

func (s *Server) HandleCreateSmartShelf(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body smartShelfRequest
	if !decodeSmartShelfRequest(w, r, &body) {
		return
	}
	name, err := validateSmartShelfRequest(body)
	if err != nil || body.ExpectedRevision != 0 {
		writeError(w, http.StatusBadRequest, "invalid smart shelf definition or create revision")
		return
	}
	if !validSmartShelfID(body.ID) {
		writeError(w, http.StatusBadRequest, "a valid smart shelf id is required")
		return
	}
	shelf, err := s.St.SaveSmartShelf(r.Context(), tok.UserID, store.SmartShelf{
		ID: body.ID, Name: name, Icon: body.Icon, Definition: string(body.Definition), DisplayOrder: body.DisplayOrder,
	}, 0)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, smartShelfJSON(shelf))
}

func (s *Server) HandleUpdateSmartShelf(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body smartShelfRequest
	if !decodeSmartShelfRequest(w, r, &body) {
		return
	}
	name, err := validateSmartShelfRequest(body)
	if err != nil || body.ExpectedRevision <= 0 {
		writeError(w, http.StatusBadRequest, "invalid smart shelf definition or update revision")
		return
	}
	id := r.PathValue("id")
	if !validSmartShelfID(id) {
		writeError(w, http.StatusBadRequest, "invalid smart shelf id")
		return
	}
	if body.ID != id {
		writeError(w, http.StatusBadRequest, "body id does not match path id")
		return
	}
	shelf, err := s.St.SaveSmartShelf(r.Context(), tok.UserID, store.SmartShelf{
		ID: id, Name: name, Icon: body.Icon, Definition: string(body.Definition), DisplayOrder: body.DisplayOrder,
	}, body.ExpectedRevision)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, smartShelfJSON(shelf))
}

func validSmartShelfID(id string) bool {
	if id == "" || len(id) > 128 || !utf8.ValidString(id) {
		return false
	}
	if !((id[0] >= 'a' && id[0] <= 'z') || (id[0] >= 'A' && id[0] <= 'Z') ||
		(id[0] >= '0' && id[0] <= '9')) {
		return false
	}
	for _, char := range id {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}

func (s *Server) HandleDeleteSmartShelf(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	id := r.PathValue("id")
	if !validSmartShelfID(id) {
		writeError(w, http.StatusBadRequest, "invalid smart shelf id")
		return
	}
	revision, ok := parseNonNegativeInt64(r.URL.Query().Get("expected_revision"))
	if !ok || revision == 0 {
		writeError(w, http.StatusBadRequest, "expected_revision is required")
		return
	}
	shelf, err := s.St.DeleteSmartShelf(r.Context(), tok.UserID, id, revision)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, smartShelfJSON(shelf))
}

func parseNonNegativeInt64(raw string) (int64, bool) {
	if raw == "" || strings.HasPrefix(raw, "+") || strings.TrimSpace(raw) != raw {
		return 0, false
	}
	var value int64
	for _, digit := range raw {
		if digit < '0' || digit > '9' {
			return 0, false
		}
		if value > (9007199254740991-int64(digit-'0'))/10 {
			return 0, false
		}
		value = value*10 + int64(digit-'0')
	}
	return value, true
}

func (s *Server) HandleReorderSmartShelves(w http.ResponseWriter, r *http.Request) {
	tok, _ := auth.TokenFrom(r)
	var body smartShelfReorderRequest
	if !decodeSmartShelfRequest(w, r, &body) {
		return
	}
	ids := make([]string, 0, len(body.Items))
	revisions := make(map[string]int64, len(body.Items))
	for _, item := range body.Items {
		if !validSmartShelfID(item.ID) || item.Revision <= 0 || item.Revision > 9007199254740991 {
			writeError(w, http.StatusBadRequest, "invalid shelf id or revision")
			return
		}
		ids = append(ids, item.ID)
		revisions[item.ID] = item.Revision
	}
	ordered, err := s.St.ReorderSmartShelves(r.Context(), tok.UserID, ids, revisions)
	if err != nil {
		writeSmartShelfError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shelves": smartShelvesJSON(ordered)})
}
