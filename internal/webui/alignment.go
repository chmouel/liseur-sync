package webui

import (
	"errors"
	"net/http"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (s *Server) handleAlignment(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if s.Alignment == nil {
		http.NotFound(w, r)
		return
	}
	id := r.PathValue("id")
	ctx := r.Context()
	w.Header().Set("Cache-Control", "private, no-store")
	if _, e := s.St.CatalogBookByID(ctx, u.ID, id); e != nil {
		http.NotFound(w, r)
		return
	}
	problem := ""
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if !s.checkCSRF(r, a) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		var e error
		if job := r.PostFormValue("cancel"); job != "" {
			if _, e = s.St.AlignmentQueue().Find(ctx, u.ID, id, "", job); e == nil {
				e = s.St.AlignmentQueue().Cancel(ctx, job, u.ID)
			}
		} else {
			_, e = s.Alignment.Submit(ctx, u.ID, id, alignment.Request{Source: r.PostFormValue("source"), Recording: r.PostFormValue("recording"), Revision: r.PostFormValue("revision"), Language: r.PostFormValue("language")})
		}
		if errors.Is(e, store.ErrQueueFull) {
			problem = "Preparation is busy. Wait for the current job to finish."
		} else if e != nil {
			problem = "Could not prepare this edition. Check the recording and try again."
		}
	}
	sources := s.Alignment.List(ctx, u.ID, id, "")
	polling := false
	for _, v := range sources {
		if v.Job != nil && (v.Job.State == "queued" || v.Job.State == "running") {
			polling = true
		}
	}
	fragmentHTML(w)
	alignmentPanel(id, csrfFor(a), sources, s.Alignment.Online(), polling, problem).Render(ctx, w)
}

func preparationStage(stage string) string {
	switch stage {
	case "download":
		return "Receiving audio"
	case "speech":
		return "Transcribing narration"
	case "matching":
		return "Matching sentences"
	default:
		return "Starting worker"
	}
}

func preparationError(stage string) string {
	switch stage {
	case "duration":
		return "The recording length changed. Rescan the audiobook before retrying."
	case "no_matches":
		return "No sentences matched. Check the narration language and book edition."
	case "download":
		return "The worker could not read the recording. Check the file or Audiobookshelf connection."
	case "timeout":
		return "The worker stopped responding. Check that it is online before retrying."
	default:
		return "The worker could not process this recording. Check its storage and the audio format."
	}
}
