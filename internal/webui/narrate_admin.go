package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/narrate"
	"github.com/chmouel/liseur-sync/internal/store"
)

type narrateAdminView struct {
	Config           config.NarrateConfig
	Status, ReadOnly string
	Restart          bool
}

func (s *Server) narrateView(_ *http.Request) narrateAdminView {
	v := narrateAdminView{Config: s.Cfg.Narrate, Status: "Disabled"}
	if e, ok := s.Narration.Backend.(*narrate.Engine); ok {
		_, busy, queued := e.Health()
		state := "Idle"
		if busy {
			state = "Processing"
		}
		v.Status = fmt.Sprintf("%s · %d queued", state, queued)
		if !e.Alignment {
			v.Status += " · Alignment requires ONNX Runtime, FFmpeg and ffprobe"
		}
		if !e.CanGenerate() {
			v.Status += " · No local OpenAI key"
		} else if !e.Speech {
			v.Status += " · Speech requires FFmpeg and ffprobe"
		}
	}
	if s.ConfigPath == "" {
		v.ReadOnly = "No configuration file."
	} else if saved, err := config.ReadNarrate(s.ConfigPath); err != nil {
		v.ReadOnly = "Cannot read configuration."
	} else {
		v.Config = saved.Effective()
		v.Restart = !reflect.DeepEqual(v.Config, s.Cfg.Narrate)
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
	if s.ConfigPath == "" {
		return "", errors.New("no configuration file")
	}
	c, err := config.ReadNarrate(s.ConfigPath)
	if err != nil {
		return "", err
	}
	old := c
	locked := config.NarrateLocked
	for key, dst := range map[string]*bool{"allow_download": &c.AllowDownload, "accept_incoming": &c.AcceptIncoming, "verbose": &c.Verbose} {
		if !locked(key) {
			*dst = r.PostFormValue(key) == "on"
		}
	}
	if !locked("active") {
		on := r.PostFormValue("enabled") == "on"
		if !locked("enabled") {
			c.Enabled = on
		}
		if !locked("embedded") {
			c.Embedded = on
		}
	}
	for key, dst := range map[string]*string{"language": &c.Language, "text_model": &c.TextModel, "audio_model": &c.AudioModel, "instruction": &c.Instruction, "remote_url": &c.RemoteURL} {
		if !locked(key) && r.PostForm.Has(key) {
			*dst = strings.TrimSpace(r.PostFormValue(key))
		}
	}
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
	if !locked("audiobookshelf_paths") {
		c.SetMappings(r.PostFormValue("paths"))
	}
	if err = c.RestrictMappings(old); err != nil {
		return "", err
	}
	c.RemoteURL = strings.TrimRight(c.RemoteURL, "/")
	for key, dst := range map[string]*string{"openai_key": &c.OpenAIKey, "remote_token": &c.RemoteToken} {
		if locked(key) {
			continue
		}
		if r.PostFormValue("clear_"+key) == "on" {
			*dst = ""
		} else if secret := strings.TrimSpace(r.PostFormValue(key)); secret != "" {
			*dst = secret
			if key == "remote_token" {
				c.TokenURL = c.Effective().RemoteURL
			}
		}
	}
	if !locked("remote_token") && c.RemoteToken == "" {
		c.TokenURL = ""
	}
	effective := c.Effective()
	if err := effective.Validate(s.Cfg.InsecureHTTP); err != nil {
		return "", err
	}
	if r.PostFormValue("action") == "test" {
		if effective.RemoteURL == "" {
			return "", errors.New("enter a worker URL and token")
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "GET", effective.RemoteURL+"/v1/narrate/capabilities", nil)
		if err != nil {
			return "", errors.New("invalid worker URL")
		}
		req.Header.Set("Authorization", "Bearer "+effective.RemoteToken)
		resp, err := narrate.WorkerClient.Do(req)
		if err != nil {
			return "", errors.New("cannot reach worker")
		}
		defer resp.Body.Close()
		var capabilities struct{ Generate bool }
		if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&capabilities) != nil || !capabilities.Generate {
			return "", errors.New("worker refused connection or is missing speech support")
		}
		return "Worker ready for audiobook generation.", nil
	}
	if err = config.SaveNarrate(s.ConfigPath, c); err != nil {
		return "", err
	}
	return "Narration settings saved. Restart liseur-sync to apply them.", nil
}
