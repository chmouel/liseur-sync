package webui

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/transcribe"
)

type transcribeAdminView struct {
	Config           config.TranscribeConfig
	Status, ReadOnly string
	Restart          bool
}

func connectionStatus(r *http.Request, c config.TranscribeConfig, tokens transcribe.Tokens) (string, error) {
	server, err := transcribe.Discover(r.Context(), c, tokens)
	if err != nil {
		return "", err
	}
	mode := "streaming uploads"
	if server.Socket != "" {
		mode = "shared paths with upload fallback"
	}
	state := "idle"
	if server.Health.Busy {
		state = "busy"
	}
	return fmt.Sprintf("%s · %s · %s · %d queued", server.URL, mode, state, server.Health.Queued), nil
}

func (s *Server) transcribeView(r *http.Request) transcribeAdminView {
	v := transcribeAdminView{Config: s.Cfg.Transcribe, Status: "Disabled"}
	if v.Config.Enabled {
		status, err := connectionStatus(r, v.Config, s.St)
		switch {
		case errors.Is(err, transcribe.ErrPairedElsewhere):
			status = "The transcription server is paired with another client. Delete its pairing-token file and restart it."
		case err != nil:
			status = "No transcription server available."
		}
		v.Status = status
	}
	switch {
	case config.TranscribeManaged():
		v.ReadOnly = "Managed by LISEUR_TRANSCRIBE environment variables."
	case s.ConfigPath == "":
		v.ReadOnly = "No configuration file."
	default:
		saved, err := config.ReadTranscribe(s.ConfigPath)
		if err != nil {
			v.ReadOnly = "Cannot read the configuration file."
		} else {
			v.Restart = !reflect.DeepEqual(saved, v.Config)
			v.Config = saved
		}
	}
	return v
}

func (s *Server) handleSaveTranscribe(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		logAdminAction(r, u, "transcribe.save", "transcribe", errForgedCSRF)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	notice, err := s.saveTranscribe(r)
	flash := Flash{Notice: notice}
	logAdminAction(r, u, "transcribe.save", "transcribe", err)
	if err != nil {
		flash.Error = err.Error()
	}
	if settingsRedirect(w, r, settingsAdmin, settingsAdminTranscribe, "", flash) {
		return
	}
	s.renderSettings(w, r, a, u, settingsAdmin, settingsAdminTranscribe, "", flash, false, "", false)
}

func (s *Server) saveTranscribe(r *http.Request) (string, error) {
	if config.TranscribeManaged() || s.ConfigPath == "" {
		return "", errors.New("transcription settings are read-only")
	}
	c := config.TranscribeConfig{Enabled: r.FormValue("enabled") == "on", URL: strings.TrimSpace(r.FormValue("url")), Socket: strings.TrimSpace(r.FormValue("socket"))}
	c.SetMappings(r.FormValue("paths"))
	if err := c.Validate(); err != nil {
		return "", err
	}
	if r.FormValue("action") == "test" {
		return connectionStatus(r, c, s.St)
	}
	if c.Enabled && c.URL != "" {
		if _, err := connectionStatus(r, c, s.St); err != nil {
			return "", err
		}
	}
	if err := config.SaveTranscribe(s.ConfigPath, c); err != nil {
		return "", err
	}
	return "Transcription settings saved. Restart liseur-sync to apply them.", nil
}
