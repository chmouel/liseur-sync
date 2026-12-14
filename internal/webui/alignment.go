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
	sourceFilter := r.URL.Query().Get("source")
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := r.ParseForm(); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "malformed form", http.StatusBadRequest)
			return
		}
		if sourceFilter == "" {
			sourceFilter = r.PostFormValue("filter_source")
		}
	}
	if sourceFilter != "native" && sourceFilter != "audiobookshelf" {
		sourceFilter = ""
	}
	problem := ""
	if r.Method == "POST" {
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
			problem = "Another audiobook is being prepared right now. Try again in a moment."
		} else if e != nil {
			problem = "Could not start preparation. Choose a narration language and try again."
		}
	}
	sources := s.Alignment.List(ctx, u.ID, id, sourceFilter)
	polling := false
	for _, v := range sources {
		if v.Job != nil && (v.Job.State == "queued" || v.Job.State == "running") {
			polling = true
		}
	}
	fragmentHTML(w)
	alignmentPanel(id, csrfFor(a), sourceFilter, sources, s.Alignment.Online(), polling, problem).Render(ctx, w)
}

func alignmentPanelID(sourceFilter string) string {
	if sourceFilter != "" {
		return "alignment-panel-" + sourceFilter
	}
	return "alignment-panel"
}

func alignmentActionURL(id, sourceFilter string) string {
	if sourceFilter != "" {
		return id + "/alignment?source=" + sourceFilter
	}
	return id + "/alignment"
}

func preparationStage(stage string) string {
	switch stage {
	case "download":
		return "Loading audiobook"
	case "speech":
		return "Listening to narration"
	case "matching":
		return "Matching sentences to text"
	default:
		return "Starting"
	}
}

func preparationError(stage string) string {
	switch stage {
	case "duration":
		return "The audiobook length changed. Rescan the library and try again."
	case "no_matches":
		return "Could not match the narration to this edition. Check the narration language and try again."
	case "download":
		return "Could not read the audiobook right now. Check the file or connection and try again."
	case "timeout":
		return "Preparation timed out before finishing. Try again in a moment."
	default:
		return "Could not prepare this audiobook. Check the audio file and try again."
	}
}
