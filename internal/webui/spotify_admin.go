package webui

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/spotify"
	"github.com/chmouel/liseur-sync/internal/store"
)

type spotifyAdminView struct {
	Personal         bool
	Running          bool
	SavedClientID    string
	SavedRedirectURL string
	DefaultCallback  string
	EnvManaged       []string
	NoConfigPath     bool
	FileError        string
}

func (s *Server) spotifyAdminView(r *http.Request) spotifyAdminView {
	sp := s.SpotifyService()
	v := spotifyAdminView{
		Running:         sp != nil,
		DefaultCallback: s.serverBaseURL(r) + "/ui/spotify/callback",
	}
	saved, err := config.ReadSpotify(s.ConfigPath)
	if err != nil {
		v.FileError = err.Error()
		if sp != nil {
			saved = sp.Cfg
		}
	}
	v.Personal = saved.Personal
	v.SavedClientID = saved.ClientID
	v.SavedRedirectURL = saved.RedirectURL
	v.NoConfigPath = strings.TrimSpace(s.ConfigPath) == ""
	v.EnvManaged = config.SpotifyEnvironmentManaged()
	return v
}

// saveSpotifyAdmin persists the Spotify settings and swaps the live
// service. spotifyAdminMu spans both steps so two concurrent saves cannot
// leave the running service disagreeing with the file written last.
func (s *Server) saveSpotifyAdmin(r *http.Request) (string, error) {
	s.spotifyAdminMu.Lock()
	defer s.spotifyAdminMu.Unlock()
	var effective config.SpotifyConfig
	var generatedKey bool
	err := config.UpdateSpotify(s.ConfigPath, func(sp *config.SpotifyConfig) error {
		next := *sp
		next.Personal = r.FormValue("personal") == "on"
		next.ClientID = strings.TrimSpace(r.FormValue("client_id"))
		next.RedirectURL = strings.TrimSpace(r.FormValue("redirect_url"))
		if key := strings.TrimSpace(r.FormValue("token_key")); key != "" {
			next.TokenKey = key
		}
		// Auto-generate an encryption key on first enable when neither
		// the form, file, nor environment already provides one.
		if next.Enabled() && next.TokenKey == "" {
			if envKey, ok := os.LookupEnv("LISEUR_SPOTIFY_TOKEN_KEY"); !ok || strings.TrimSpace(envKey) == "" {
				gen, err := config.GenerateSpotifyTokenKey()
				if err != nil {
					return err
				}
				next.TokenKey = gen
				generatedKey = true
			}
		}
		cand, err := config.SpotifyCandidate(next)
		if err != nil {
			return err
		}
		*sp = next
		effective = cand
		return nil
	})
	if err != nil {
		return "", err
	}

	// Apply live without requiring a server restart.
	if !effective.Enabled() {
		s.setSpotifyService(nil)
		return "Spotify disabled.", nil
	}
	srv, err := spotify.NewService(s.St, effective)
	if err != nil {
		return "", err
	}
	s.setSpotifyService(srv)
	if generatedKey {
		return "Spotify saved and enabled (encryption key generated automatically).", nil
	}
	return "Spotify saved and enabled.", nil
}

func (s *Server) handleSaveSpotifyAdmin(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User,
) {
	const action = "spotify.save"
	if !s.checkCSRF(r, a) {
		logAdminAction(r, u, action, "spotify", errForgedCSRF)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if managed := config.SpotifyEnvironmentManaged(); len(managed) > 0 {
		err := fmt.Errorf("%s comes from the environment; change the variable and restart",
			strings.Join(managed, ", "))
		logAdminAction(r, u, action, "spotify", err)
		s.renderSpotifyAdmin(w, r, a, u, Flash{Error: err.Error()})
		return
	}
	if err := s.reauth(r, u); err != nil {
		logAdminAction(r, u, action, "spotify", err)
		if errors.Is(err, errRateLimited) {
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			s.renderSettings(w, r, a, u, settingsAdmin, settingsAdminSpotify, "",
				Flash{Error: err.Error()}, false, "", false)
			return
		}
		s.renderSpotifyAdmin(w, r, a, u, Flash{Error: err.Error()})
		return
	}
	notice, err := s.saveSpotifyAdmin(r)
	logAdminAction(r, u, action, "spotify", err)
	if err != nil {
		s.renderSpotifyAdmin(w, r, a, u, Flash{Error: err.Error()})
		return
	}
	s.renderSpotifyAdmin(w, r, a, u, Flash{Notice: notice})
}

func (s *Server) renderSpotifyAdmin(
	w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, flash Flash,
) {
	if settingsRedirect(w, r, settingsAdmin, settingsAdminSpotify, "", flash) {
		return
	}
	s.renderSettings(w, r, a, u, settingsAdmin, settingsAdminSpotify, "", flash, false, "", false)
}
