package webui

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

type narrateAdminView struct {
	Config           config.NarrateConfig
	Status, ReadOnly string
	Restart          bool
}

func connectionStatus(r *http.Request, c config.NarrateConfig, tokens narrate.Tokens) (string, error) {
	server, err := narrate.Discover(r.Context(), c, tokens)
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

func (s *Server) narrateView(r *http.Request) narrateAdminView {
	v := narrateAdminView{Config: s.Cfg.Narrate, Status: "Disabled"}
	if v.Config.Enabled {
		status, err := connectionStatus(r, v.Config, s.St)
		switch {
		case errors.Is(err, narrate.ErrPairedElsewhere):
			status = "The narration server is paired with another client. Delete its pairing-token file and restart it."
		case err != nil:
			status = "No narration server available."
		}
		v.Status = status
	}
	switch {
	case config.NarrateManaged():
		v.ReadOnly = "Managed by LISEUR_NARRATE environment variables."
	case s.ConfigPath == "":
		v.ReadOnly = "No configuration file."
	default:
		saved, err := config.ReadNarrate(s.ConfigPath)
		if err != nil {
			v.ReadOnly = "Cannot read the configuration file."
		} else {
			v.Restart = !reflect.DeepEqual(saved, v.Config)
			v.Config = saved
		}
	}
	return v
}

func (s *Server) handleSaveNarrate(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		logAdminAction(r, u, "narrate.save", "narrate", errForgedCSRF)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	notice, err := s.saveNarrate(r)
	flash := Flash{Notice: notice}
	logAdminAction(r, u, "narrate.save", "narrate", err)
	if err != nil {
		flash.Error = err.Error()
	}
	if settingsRedirect(w, r, settingsAdmin, settingsAdminNarrate, "", flash) {
		return
	}
	s.renderSettings(w, r, a, u, settingsAdmin, settingsAdminNarrate, "", flash, false, "", false)
}

func (s *Server) saveNarrate(r *http.Request) (string, error) {
	if config.NarrateManaged() || s.ConfigPath == "" {
		return "", errors.New("narration settings are read-only")
	}
	c := config.NarrateConfig{Enabled: r.FormValue("enabled") == "on", URL: strings.TrimSpace(r.FormValue("url")), Socket: strings.TrimSpace(r.FormValue("socket"))}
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
	if err := config.SaveNarrate(s.ConfigPath, c); err != nil {
		return "", err
	}
	return "Narration settings saved. Restart liseur-sync to apply them.", nil
}
