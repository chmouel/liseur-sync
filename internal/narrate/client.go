// Package narrate submits full-book jobs to liseur-narrate.
package narrate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type Health struct {
	Multilingual bool
	Service      string
	Status       string
	Version      int    `json:"api_version"`
	Instance     string `json:"instance_id"`
	Transfers    []string
	Busy         bool
	Queued       int
	Paired       bool
}

type Server struct {
	URL    string
	Socket string
	Health Health
	// Token is the pairing token sent on TCP requests. Empty when the
	// server predates pairing.
	Token string
}

// Tokens keeps the pairing token each server handed out, by base URL.
type Tokens interface {
	NarrateToken(ctx context.Context, url string) (string, error)
	PutNarrateToken(ctx context.Context, url, token string) error
}

type Job struct {
	ID         string
	State      string
	Stage      string
	WaitReason string   `json:"wait_reason"`
	Progress   *float64 `json:"progress_percent"`
	Position   int      `json:"queue_position"`
	ETA        *int     `json:"eta_seconds"`
	ExpiresAt  float64  `json:"expires_at"`
}

var validID = regexp.MustCompile("^[0-9a-f]{32}$")
var ErrGone = errors.New("narration job expired")
var ErrUnavailable = errors.New("liseur-narrate unavailable")
var ErrPairedElsewhere = errors.New("liseur-narrate is paired with another client: delete its pairing-token file and restart it")

// pairMu stops two discoveries in this process from racing for one token.
var pairMu sync.Mutex

// pairTimeout bounds each pairing request, since pairMu is held across it.
const pairTimeout = 5 * time.Second

func client(socket string) *http.Client {
	t := &http.Transport{DisableKeepAlives: true, ResponseHeaderTimeout: 30 * time.Second}
	if socket != "" {
		t.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}
	}
	return &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func health(ctx context.Context, base, socket string) (Health, bool) {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/healthz", nil)
	if err != nil {
		return Health{}, false
	}
	resp, err := client(socket).Do(req)
	if err != nil {
		return Health{}, false
	}
	defer resp.Body.Close()
	var h Health
	err = json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&h)
	return h, err == nil && resp.StatusCode == 200 && h.Service == "liseur-narrate" && h.Status == "ok" && h.Instance != "" && h.Version == 1 && slices.Contains(h.Transfers, "upload")
}

// Discover returns the first healthy server, pairing with it on first
// contact. With nil tokens, pairing is skipped.
func Discover(ctx context.Context, c config.NarrateConfig, tokens Tokens) (Server, error) {
	failure := ErrUnavailable
	for _, base := range c.Endpoints() {
		h, ok := health(ctx, base, "")
		if !ok {
			continue
		}
		s := Server{URL: base, Health: h}
		if tokens != nil {
			token, err := pair(ctx, base, h.Paired, tokens)
			if err != nil {
				failure = err
				continue
			}
			s.Token = token
		}
		socket := c.Socket
		if socket == "" {
			dir := os.Getenv("XDG_RUNTIME_DIR")
			if dir == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return s, nil
				}
				dir = filepath.Join(home, ".local/share")
			}
			socket = filepath.Join(dir, "liseur-narrate.sock")
		}
		if local, ok := health(ctx, "http://localhost", socket); ok && local.Instance == h.Instance && slices.Contains(local.Transfers, "local") {
			s.Socket = socket
		}
		return s, nil
	}
	return Server{}, failure
}

// pair returns the token to use with base. It asks an unpaired server
// for one and saves it, and checks a saved one against a paired server.
func pair(ctx context.Context, base string, paired bool, tokens Tokens) (string, error) {
	pairMu.Lock()
	defer pairMu.Unlock()
	if !paired {
		token, code, err := requestToken(ctx, base)
		switch {
		case err != nil:
			return "", err
		case code == http.StatusNotFound:
			return "", nil // the server predates pairing
		case code == http.StatusOK:
			// The server hands out the token once, so finish saving it
			// even if the caller has gone away.
			saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := tokens.PutNarrateToken(saveCtx, base, token); err != nil {
				return "", err
			}
			return token, nil
		case code != http.StatusConflict:
			return "", fmt.Errorf("pairing with liseur-narrate failed (HTTP %d)", code)
		}
	}
	token, err := tokens.NarrateToken(ctx, base)
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrPairedElsewhere
	}
	if err != nil {
		return "", err
	}
	if err := checkToken(ctx, base, token); err != nil {
		return "", err
	}
	return token, nil
}

func requestToken(ctx context.Context, base string) (string, int, error) {
	ctx, cancel := context.WithTimeout(ctx, pairTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/pair", nil)
	if err != nil {
		return "", 0, err
	}
	resp, err := client("").Do(req)
	if err != nil {
		return "", 0, ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, nil
	}
	var out struct{ Token string }
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out) != nil || out.Token == "" {
		return "", 0, errors.New("liseur-narrate sent an invalid pairing token")
	}
	return out.Token, http.StatusOK, nil
}

// checkToken probes a job ID that cannot exist: 404 means the token got
// past authentication, 401 means the server paired with someone else.
func checkToken(ctx context.Context, base, token string) error {
	ctx, cancel := context.WithTimeout(ctx, pairTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/jobs/00000000000000000000000000000000", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client("").Do(req)
	if err != nil {
		return ErrUnavailable
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil
	case http.StatusUnauthorized:
		return ErrPairedElsewhere
	default:
		return ErrUnavailable
	}
}

func (s Server) authorize(req *http.Request, socket string) {
	if s.Token != "" && socket == "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
}

// Multipart framing fits in memory. The two file bodies stream straight from their sources.
func upload(epub, audio io.Reader) (io.Reader, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	var parts []io.Reader
	for _, part := range []struct {
		name string
		body io.Reader
	}{{"epub", epub}, {"m4b", audio}} {
		if _, err := mw.CreateFormFile(part.name, "book."+part.name); err != nil {
			return nil, "", err
		}
		parts = append(parts, bytes.NewReader(bytes.Clone(buf.Bytes())), part.body)
		buf.Reset()
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return io.MultiReader(append(parts, &buf)...), mw.FormDataContentType(), nil
}

func (s Server) Submit(ctx context.Context, book *os.File, audio io.Reader) (Job, error) {
	if f, ok := audio.(*os.File); ok && s.Socket != "" && filepath.IsAbs(f.Name()) && filepath.IsAbs(book.Name()) {
		data, _ := json.Marshal(map[string]string{"epub": book.Name(), "m4b": f.Name()})
		j, code, err := s.submit(ctx, s.Socket, "http://localhost/jobs/local", bytes.NewReader(data), "application/json")
		if code != 422 {
			return j, err
		}
	}
	body, kind, err := upload(book, audio)
	if err != nil {
		return Job{}, err
	}
	j, _, err := s.submit(ctx, "", s.URL+"/jobs", body, kind)
	return j, err
}

func (s Server) submit(ctx context.Context, socket, url string, body io.Reader, kind string) (Job, int, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return Job{}, 0, err
	}
	req.Header.Set("Content-Type", kind)
	s.authorize(req, socket)
	resp, err := client(socket).Do(req)
	if err != nil {
		return Job{}, 0, ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return Job{}, resp.StatusCode, ErrPairedElsewhere
	}
	var j Job
	if resp.StatusCode != 202 || json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&j) != nil || !validID.MatchString(j.ID) {
		return Job{}, resp.StatusCode, fmt.Errorf("narration submission failed (HTTP %d)", resp.StatusCode)
	}
	return j, 202, nil
}

func (s Server) request(ctx context.Context, method, id, suffix string) (io.ReadCloser, error) {
	if !validID.MatchString(id) {
		return nil, ErrGone
	}
	req, err := http.NewRequestWithContext(ctx, method, s.URL+"/jobs/"+id+suffix, nil)
	if err != nil {
		return nil, err
	}
	s.authorize(req, "")
	resp, err := client("").Do(req)
	if err != nil {
		return nil, ErrUnavailable
	}
	if resp.StatusCode == 404 {
		resp.Body.Close()
		return nil, ErrGone
	}
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		return nil, ErrPairedElsewhere
	}
	accepted := method == http.MethodPost && resp.StatusCode == http.StatusAccepted
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent && !accepted {
		resp.Body.Close()
		return nil, ErrUnavailable
	}
	return resp.Body, nil
}

func (s Server) Status(ctx context.Context, id string) (Job, error) {
	body, err := s.request(ctx, "GET", id, "")
	if err != nil {
		return Job{}, err
	}
	defer body.Close()
	var job Job
	err = json.NewDecoder(io.LimitReader(body, 65536)).Decode(&job)
	return job, err
}

func (s Server) Control(ctx context.Context, id, action string) error {
	if action != "pause" && action != "resume" {
		return errors.New("invalid narration action")
	}
	body, err := s.request(ctx, http.MethodPost, id, "/"+action)
	if err != nil {
		return err
	}
	return body.Close()
}

func (s Server) Result(ctx context.Context, id string) (io.ReadCloser, error) {
	return s.request(ctx, "GET", id, "/result")
}

func (s Server) Delete(ctx context.Context, id string) error {
	body, err := s.request(ctx, "DELETE", id, "")
	if err != nil {
		return err
	}
	return body.Close()
}

const MaxTracks = 1000

// Track opens one file at a time, even when streaming a whole book from Audiobookshelf.
// Path is set only for files verified on a local mount.
type Track struct {
	Path string
	Ext  string
	Open func(context.Context) (io.ReadCloser, error)
}

func (s Server) SubmitTracks(ctx context.Context, book *os.File, tracks []Track) (Job, error) {
	if !slices.Contains(s.Health.Transfers, "tracks") {
		return Job{}, errors.New("update Liseur Narrate to generate transcripts from audio tracks")
	}
	if len(tracks) == 0 || len(tracks) > MaxTracks {
		return Job{}, errors.New("expected between 1 and 1000 audio tracks")
	}
	if s.Socket != "" && filepath.IsAbs(book.Name()) {
		var paths []string
		for _, track := range tracks {
			if !filepath.IsAbs(track.Path) {
				break
			}
			paths = append(paths, track.Path)
		}
		if len(paths) == len(tracks) {
			data, _ := json.Marshal(map[string]any{"epub": book.Name(), "tracks": paths})
			j, code, err := s.submit(ctx, s.Socket, "http://localhost/jobs/local", bytes.NewReader(data), "application/json")
			if code != 422 {
				return j, err
			}
		}
	}

	uploadCtx, cancel := context.WithCancel(ctx)
	reader, writer := io.Pipe()
	mw := multipart.NewWriter(writer)
	done := make(chan error, 1)
	go func() {
		err := writeTracks(uploadCtx, mw, book, tracks)
		_ = writer.CloseWithError(err)
		done <- err
	}()
	j, _, err := s.submit(ctx, "", s.URL+"/jobs", reader, mw.FormDataContentType())
	_ = reader.Close()
	cancel()
	if writeErr := <-done; writeErr != nil && (err == nil || errors.Is(err, ErrUnavailable) && !errors.Is(writeErr, io.ErrClosedPipe)) {
		return Job{}, writeErr
	}
	return j, err
}

func writeTracks(ctx context.Context, mw *multipart.Writer, book io.Reader, tracks []Track) error {
	part, err := mw.CreateFormFile("epub", "book.epub")
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, book); err != nil {
		if errors.Is(err, io.ErrClosedPipe) {
			return err
		}
		return errors.New("cannot send the EPUB")
	}
	for i, track := range tracks {
		part, err := mw.CreateFormFile("tracks", fmt.Sprintf("%04d%s", i, track.Ext))
		if err != nil {
			return err
		}
		f, err := track.Open(ctx)
		if err != nil {
			return err
		}
		_, err = io.Copy(part, f)
		f.Close()
		if err != nil {
			if errors.Is(err, io.ErrClosedPipe) {
				return err
			}
			return fmt.Errorf("cannot transfer audio track %d", i+1)
		}
	}
	return mw.Close()
}

func (s Server) Translate(ctx context.Context, book io.Reader, language, quality string) (Job, error) {
	body, writer := io.Pipe()
	done := make(chan struct{})
	defer func() { _ = body.Close(); <-done }()
	form := multipart.NewWriter(writer)
	go func() {
		defer close(done)
		part, err := form.CreateFormFile("epub", "book.epub")
		if err == nil {
			_, err = io.Copy(part, book)
		}
		if err == nil {
			err = form.Close()
		}
		writer.CloseWithError(err)
	}()
	q := url.Values{"language": {language}, "quality": {quality}, "output": {"multilingual"}}
	job, _, err := s.submit(ctx, "", s.URL+"/jobs/translate?"+q.Encode(), body, form.FormDataContentType())
	return job, err
}
