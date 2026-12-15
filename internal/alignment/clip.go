package alignment

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/store"
)

type clipPart struct {
	Start    int64  `json:"start_ms"`
	Duration int64  `json:"duration_ms"`
	Data     []byte `json:"data"`
}

func (s *Service) clip(ctx context.Context, v Source, center int64) ([]clipPart, error) {
	start := max(0, min(center-15000, v.Duration-30000))
	end := min(start+30000, v.Duration)
	f, size, err := s.Files.OpenAudiobook(ctx, v.native)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, _, err := m4b.SliceSnippet(ctx, m4b.SeekerRangeReader(f, size), size, float64(start)/1000, float64(end)/1000)
	if err != nil {
		return nil, err
	}
	return []clipPart{{start, end - start, data}}, nil
}

func (s *Service) serveClip(w http.ResponseWriter, r *http.Request, v Source, j store.AlignmentJob) {
	center, e := strconv.ParseInt(r.URL.Query().Get("center"), 10, 64)
	if e != nil || center < 0 || center >= v.Duration || j.Spec.Window == nil {
		w.WriteHeader(400)
		return
	}
	if s.St.AlignmentQueue().ReserveClip(r.Context(), j.ID, hash(r.Header.Get("X-Lease"))) != nil {
		w.WriteHeader(422)
		return
	}
	parts, e := s.clip(r.Context(), v, center)
	if e != nil || len(parts) == 0 {
		w.WriteHeader(422)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(parts)
}
