package api

import (
	"net/http"
	"strings"
)

func readSyncWorkIDs(w http.ResponseWriter, r *http.Request) ([]string, bool) {
	if r.Method == http.MethodGet {
		return nil, true
	}

	var body struct {
		WorkIDs []string `json:"work_ids"`
	}
	if decodeBatch(w, r, 2<<20, &body) {
		return nil, false
	}
	if len(body.WorkIDs) == 0 || len(body.WorkIDs) > 20000 {
		writeError(w, http.StatusBadRequest, "expected 1 to 20000 work ids")
		return nil, false
	}
	for _, id := range body.WorkIDs {
		if id == "" || len(id) > 128 || strings.ContainsRune(id, 0) {
			writeError(w, http.StatusBadRequest, "invalid work id")
			return nil, false
		}
	}
	return body.WorkIDs, true
}
