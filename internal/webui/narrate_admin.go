package webui

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

type narrateAdminView struct {
	Config           config.NarrateConfig
	View             string
	Status, ReadOnly string
}

func narrateTitle(view string) string {
	switch view {
	case settingsAdminTranslation:
		return "Translation"
	case settingsAdminAudiobooks:
		return "Audiobooks"
	case settingsAdminNarrate:
		return "Narration"
	}
	return ""
}

func (s *Server) narrateConfig() config.NarrateConfig {
	if e, ok := s.Narration.Backend.(*narrate.Engine); ok {
		return e.Settings()
	}
	return s.Cfg.Narrate
}

func (s *Server) narrateView(view string) narrateAdminView {
	v := narrateAdminView{View: view, Config: s.narrateConfig(), Status: "Disabled"}
	if e, ok := s.Narration.Backend.(*narrate.Engine); ok && v.Config.Enabled {
		_, busy, queued := e.Health()
		state := "Idle"
		if busy {
			state = "Processing"
		}
		v.Status = fmt.Sprintf("%s · %d queued", state, queued)
		if view == settingsAdminNarrate && !e.CanAlign() {
			v.Status += " · Alignment requires ONNX Runtime, FFmpeg and ffprobe"
		}
		if view == settingsAdminAudiobooks && len(v.Config.Workers) == 0 && v.Config.AudioProvider().APIKey != "" && !e.Media {
			v.Status += " · Speech requires FFmpeg and ffprobe"
		}
	}
	if s.ConfigPath == "" {
		v.ReadOnly = "No configuration file."
	} else if saved, err := config.ReadNarrate(s.ConfigPath); err != nil {
		v.ReadOnly = "Cannot read configuration."
	} else {
		v.Config = saved.Effective()
	}
	return v
}

func (s *Server) handleSaveNarrate(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.checkCSRF(r, a) {
		logAdminAction(r, u, "narrate.save", "narrate", errForgedCSRF)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	view := r.PostFormValue("view")
	if narrateTitle(view) == "" {
		http.Error(w, "unknown settings page", http.StatusBadRequest)
		return
	}
	notice, err := s.saveNarrate(r, view)
	flash := Flash{Notice: notice}
	logAdminAction(r, u, "narrate.save", "narrate", err)
	if err != nil {
		flash.Error = err.Error()
	}
	if settingsRedirect(w, r, settingsAdmin, view, "", flash) {
		return
	}
	s.renderSettings(w, r, a, u, settingsAdmin, view, "", flash, false, "", false)
}

func (s *Server) saveNarrate(r *http.Request, view string) (string, error) {
	if s.ConfigPath == "" {
		return "", errors.New("no configuration file")
	}
	testWorker := view == settingsAdminAudiobooks && r.PostFormValue("action") == "test"
	if !testWorker {
		s.narrateAdminMu.Lock()
		defer s.narrateAdminMu.Unlock()
	}
	c, err := config.ReadNarrate(s.ConfigPath)
	if err != nil {
		return "", err
	}
	old := c
	locked := config.NarrateLocked
	setCheck := func(key string, dst *bool) {
		if !locked(key) {
			*dst = r.PostFormValue(key) == "on"
		}
	}
	setText := func(key string, dst *string) {
		if !locked(key) && r.PostForm.Has(key) {
			*dst = strings.TrimSpace(r.PostFormValue(key))
		}
	}
	if view == settingsAdminNarrate {
		setCheck("enabled", &c.Enabled)
		setCheck("allow_download", &c.AllowDownload)
		setCheck("verbose", &c.Verbose)
		setText("language", &c.Language)
		for key, dst := range map[string]*int{"threads": &c.Threads, "chunk_seconds": &c.ChunkSeconds, "cpu_limit": &c.CPULimit} {
			if !locked(key) && r.PostForm.Has(key) {
				*dst, err = strconv.Atoi(r.PostFormValue(key))
				if err != nil {
					return "", errors.New("enter whole numbers for resource limits")
				}
			}
		}
		if !locked("retention") && r.PostForm.Has("retention") {
			d, err := time.ParseDuration(r.PostFormValue("retention"))
			if err != nil {
				return "", errors.New("enter a retention duration such as 24h")
			}
			c.Retention = config.Duration(d)
		}
		if !locked("audiobookshelf_paths") && r.PostForm.Has("paths") {
			c.SetMappings(r.PostFormValue("paths"))
			if err = c.RestrictMappings(old); err != nil {
				return "", err
			}
		}
	} else {
		// An older open tab must not undo a model change made on the other page.
		if r.PostFormValue("text_model") != r.PostFormValue("original_text_model") {
			setText("text_model", &c.TextModel)
		}
		if r.PostFormValue("text_api") != r.PostFormValue("original_text_api") {
			setText("text_api", &c.TextAPI)
		}
		if err := saveProvider(r, "openai_base_url", "openai_key", &c.OpenAIBaseURL, &c.OpenAIKey); err != nil {
			return "", err
		}
		if err := saveProvider(r, "text_base_url", "text_api_key", &c.TextBaseURL, &c.TextAPIKey); err != nil {
			return "", err
		}
	}
	if view == settingsAdminAudiobooks {
		if err := saveProvider(r, "audio_base_url", "audio_api_key", &c.AudioBaseURL, &c.AudioAPIKey); err != nil {
			return "", err
		}
		setCheck("accept_incoming", &c.AcceptIncoming)
		setText("audio_model", &c.AudioModel)
		setText("instruction", &c.Instruction)
		if !locked("workers") && r.PostForm.Has("worker_url") {
			c.Workers, err = workerSettings(r, old.Workers)
			if err != nil {
				return "", err
			}
		}
	}
	effective := c.Effective()
	if err := effective.Validate(s.Cfg.InsecureHTTP); err != nil {
		return "", err
	}
	if testWorker {
		if len(effective.Workers) == 0 {
			return "", errors.New("enter a worker URL and token")
		}
		worker, err := narrate.FirstReady(r.Context(), effective)
		if err != nil {
			return "", errors.New("no audiobook worker is available. Check the URLs, generation-only tokens and speech support")
		}
		return "First available audiobook worker is " + worker.Base + ".", nil
	}
	if err = config.SaveNarrate(s.ConfigPath, c); err != nil {
		return "", err
	}
	if e, ok := s.Narration.Backend.(*narrate.Engine); ok {
		e.Configure(effective)
	}
	return narrateTitle(view) + " settings saved.", nil
}

func saveProvider(r *http.Request, urlField, keyField string, base, key *string) error {
	if config.NarrateLocked(keyField) {
		return nil
	}
	url := strings.TrimSpace(r.PostFormValue(urlField))
	secret := strings.TrimSpace(r.PostFormValue(keyField))
	clearKey := r.PostFormValue("clear_"+keyField) == "on"
	original := r.PostFormValue("original_" + urlField)
	if !clearKey && secret == "" && url == original {
		return nil
	}
	if r.PostForm.Has("original_"+urlField) && original != *base {
		return errors.New("provider changed in another tab. Reload the page before changing its key")
	}
	if clearKey {
		*base, *key = "", ""
		return nil
	}
	if r.PostForm.Has(urlField) && strings.TrimRight(url, "/") != strings.TrimRight(*base, "/") {
		if secret == "" {
			return errors.New("enter a new API key when changing the provider URL")
		}
		*base = url
	}
	if secret != "" {
		*key = secret
	}
	return nil
}

func workerSettings(r *http.Request, old []config.NarrateWorker) ([]config.NarrateWorker, error) {
	urls, tokens, priorities := r.PostForm["worker_url"], r.PostForm["worker_token"], r.PostForm["worker_priority"]
	if len(urls) != len(tokens) || len(urls) != len(priorities) {
		return nil, errors.New("incomplete worker settings")
	}
	saved := make(map[string]string)
	for _, w := range old {
		saved[strings.TrimRight(w.URL, "/")] = w.Token
	}
	var workers []config.NarrateWorker
	order := make(map[string]int)
	for i, raw := range urls {
		base := strings.TrimRight(strings.TrimSpace(raw), "/")
		token := strings.TrimSpace(tokens[i])
		if base == "" && token == "" {
			continue
		}
		priority, err := strconv.Atoi(priorities[i])
		if err != nil || priority < 1 {
			return nil, errors.New("worker priorities must be positive whole numbers")
		}
		// A blank password keeps the secret for this exact destination,
		// regardless of which row the administrator put it in.
		if token == "" {
			token = saved[base]
		}
		order[base] = priority
		workers = append(workers, config.NarrateWorker{URL: base, Token: token})
	}
	sort.SliceStable(workers, func(i, j int) bool { return order[workers[i].URL] < order[workers[j].URL] })
	return workers, nil
}
