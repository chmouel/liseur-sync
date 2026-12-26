package webui

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"strings"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type oidcAdminView struct {
	Issuer, ClientID, RedirectURL string
	HasSecret, NoConfigPath       bool
}

func (s *Server) oidcAdminView(r *http.Request) oidcAdminView {
	c := s.oidcConfig()
	v := oidcAdminView{
		Issuer: c.Issuer, ClientID: c.ClientID, RedirectURL: c.RedirectURL,
		HasSecret: c.ClientSecret != "", NoConfigPath: s.ConfigPath == "",
	}
	if v.RedirectURL == "" {
		v.RedirectURL = s.serverBaseURL(r) + config.OIDCCallback
	}
	return v
}

func (s *Server) saveOIDC(ctx context.Context, current, next *config.OIDCConfig) error {
	s.oidc.saveMu.Lock()
	defer s.oidc.saveMu.Unlock()
	if current != s.oidcConfig() {
		return errors.New("sign-in settings changed, try again")
	}
	if s.ConfigPath == "" {
		return errors.New("start the server with a writable configuration file to change sign-in settings")
	}
	if err := next.Validate(s.Cfg.InsecureHTTP); err != nil {
		return err
	}
	if next.Enabled() && len(next.Subjects) == 0 {
		return errors.New("oidc: at least one linked account is required")
	}
	// Revoke before publishing either the file or the live configuration.
	// An interrupted switch can require another login, but restoring an
	// earlier link must never bring its old credentials back to life.
	var affected []string
	if current.Enabled() != next.Enabled() {
		ids, err := s.St.UserIDs(ctx)
		if err != nil {
			return errors.New("could not list accounts for sign-in change")
		}
		affected = ids
	} else {
		for id, sub := range current.Subjects {
			if next.Subjects[id] != sub {
				affected = append(affected, id)
			}
		}
	}
	for _, id := range affected {
		if err := s.St.RevokeUserSessions(ctx, id); err != nil {
			return errors.New("could not revoke existing sessions")
		}
		if err := s.Auth.RevokeReaderTokens(ctx, id); err != nil {
			return errors.New("could not revoke browser reader tokens")
		}
	}
	if err := config.SaveOIDC(s.ConfigPath, *current, *next, s.Cfg.InsecureHTTP); err != nil {
		return errors.New("could not save OpenID Connect settings. Check the configuration file and its permissions")
	}
	s.oidc.live.Store(next)
	return nil
}

func (s *Server) enableOIDC(ctx context.Context, current, next *config.OIDCConfig, id, sub string) error {
	if current.Enabled() {
		if current.Subjects[id] != sub {
			return errors.New("sign in with your linked administrator identity")
		}
		next.Subjects = current.Subjects
	} else {
		next.Subjects = map[string]string{id: sub}
	}
	return s.saveOIDC(ctx, current, next)
}

func (s *Server) handleOIDCAdmin(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	action := "oidc.save"
	if r.PostFormValue("disable") == "1" {
		action = "oidc.disable"
	}
	if !s.checkCSRF(r, a) {
		logAdminAction(r, u, action, "", errForgedCSRF)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	current := s.oidcConfig()
	refuse := func(err error) {
		logAdminAction(r, u, action, "", err)
		s.renderSettings(w, r, a, u, settingsAdmin, settingsAdminOIDC, "", Flash{Error: err.Error()}, false, "", false)
	}
	if err := s.reauth(r, a, u); err != nil {
		if errors.Is(err, errRateLimited) {
			w.Header().Set("Retry-After", "60")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
		}
		refuse(err)
		return
	}
	if s.ConfigPath == "" {
		refuse(errors.New("start the server with a writable configuration file to change sign-in settings"))
		return
	}
	if r.PostForm.Get("disable") == "1" && current.Enabled() {
		if err := s.saveOIDC(r.Context(), current, &config.OIDCConfig{}); err != nil {
			refuse(err)
			return
		}
		logAdminAction(r, u, "oidc.disable", "", nil)
		redirectRel(w, "../login", http.StatusSeeOther)
		return
	}
	next := &config.OIDCConfig{
		Issuer:       strings.TrimSpace(r.PostForm.Get("issuer")),
		ClientID:     strings.TrimSpace(r.PostForm.Get("client_id")),
		ClientSecret: strings.TrimSpace(r.PostForm.Get("client_secret")),
		RedirectURL:  strings.TrimSpace(r.PostForm.Get("redirect_url")),
	}
	if current.Enabled() {
		if current.Issuer != next.Issuer || current.ClientID != next.ClientID {
			refuse(errors.New("disable OpenID Connect before switching providers or clients"))
			return
		}
		if next.ClientSecret == "" {
			next.ClientSecret = current.ClientSecret
		}
	}
	if !next.Enabled() {
		refuse(errors.New("enter an issuer URL"))
		return
	}
	if err := next.Validate(s.Cfg.InsecureHTTP); err != nil {
		refuse(err)
		return
	}
	s.beginOIDC(w, r, oidcFlow{current: current, candidate: next, sessionID: a.ID, next: settingsAdminHref("", settingsAdminOIDC)})
}

func (s *Server) handleOIDCLink(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	s.withTarget(w, r, a, u, "oidc.link", func(target store.User) (string, error) {
		c := s.oidcConfig()
		if !c.Enabled() || target.ID == u.ID {
			return "", errors.New("only another account can be linked here")
		}
		next := *c
		next.Subjects = maps.Clone(c.Subjects)
		sub := strings.TrimSpace(r.PostForm.Get("subject"))
		if sub == "" {
			delete(next.Subjects, target.ID)
		} else {
			next.Subjects[target.ID] = sub
		}
		if err := next.Validate(s.Cfg.InsecureHTTP); err != nil {
			return "", err
		}
		if err := s.saveOIDC(r.Context(), c, &next); err != nil {
			return "", err
		}
		return "Updated OpenID Connect access for " + target.Name + ".", nil
	})
}
