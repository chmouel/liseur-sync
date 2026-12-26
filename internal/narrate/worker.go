package narrate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/narrate/generate"
	"github.com/chmouel/liseur-sync/internal/narrate/jobs"
)

type Worker struct {
	Base       string
	Credential string
}

type WorkerStatus struct {
	jobs.Snapshot
	Digest  string `json:"digest"`
	Request string `json:"request_id"`
}

var ErrWorkerChanged = errors.New("worker or credential changed")
var ErrWorkerUnavailable = errors.New("worker unavailable")
var ErrWorkerConflict = errors.New("worker refused the request")

func workerIdentity(w config.NarrateWorker) Worker {
	return Worker{Base: strings.TrimRight(w.URL, "/"), Credential: fmt.Sprintf("%x", sha256.Sum256([]byte(w.Token)))}
}

// FirstReady probes in priority order before the job is recorded. After that
// the recorded worker owns the request, even if its POST response was lost.
func FirstReady(ctx context.Context, c config.NarrateConfig) (Worker, error) {
	for _, candidate := range c.Workers {
		if err := ctx.Err(); err != nil {
			return Worker{}, err
		}
		w := workerIdentity(candidate)
		probe, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		err := w.Ready(probe, c)
		cancel()
		if err == nil {
			return w, nil
		}
	}
	return Worker{}, ErrWorkerUnavailable
}

func (w Worker) call(ctx context.Context, c config.NarrateConfig, method, path string, body io.Reader, typ, key string) (*http.Response, error) {
	var token string
	for _, candidate := range c.Workers {
		if workerIdentity(candidate) == w {
			token = candidate.Token
			break
		}
	}
	if w.Base == "" || token == "" {
		return nil, ErrWorkerChanged
	}
	r, err := http.NewRequestWithContext(ctx, method, w.Base+"/v1/narrate/"+path, body)
	if err != nil {
		return nil, ErrWorkerChanged
	}
	r.Header.Set("Authorization", "Bearer "+token)
	if typ != "" {
		r.Header.Set("Content-Type", typ)
	}
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	res, err := WorkerClient.Do(r)
	if err != nil {
		return nil, ErrWorkerUnavailable
	}
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return res, nil
	}
	res.Body.Close()
	switch res.StatusCode {
	case 404, 410:
		return nil, ErrGone
	case 401, 403:
		return nil, ErrWorkerChanged
	case 400, 409, 413, 422:
		return nil, ErrWorkerConflict
	}
	return nil, ErrWorkerUnavailable
}

func (w Worker) Ready(ctx context.Context, c config.NarrateConfig) error {
	res, err := w.call(ctx, c, "GET", "capabilities", nil, "", "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var v struct{ Generate, Worker bool }
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&v) != nil || !v.Worker || !v.Generate {
		return ErrWorkerConflict
	}
	return nil
}

func (w Worker) Submit(ctx context.Context, c config.NarrateConfig, id string, book io.Reader, o generate.Options) error {
	q := url.Values{"language": {o.Language}, "narrator": {o.Narrator}}
	if o.Preview {
		q.Set("preview", "1")
	}
	if o.SingleVoice {
		q.Set("single_voice", "1")
	}
	body, out := io.Pipe()
	form := multipart.NewWriter(out)
	done := make(chan struct{})
	go func() {
		defer close(done)
		file, err := form.CreateFormFile("epub", "book.epub")
		if err == nil {
			_, err = io.Copy(file, book)
		}
		if err == nil && len(o.Voices) > 0 {
			file, err = form.CreateFormFile("voices", "voices.json")
			if err == nil {
				err = json.NewEncoder(file).Encode(o.Voices)
			}
		}
		if err == nil {
			err = form.Close()
		}
		_ = out.CloseWithError(err)
	}()
	res, err := w.call(ctx, c, "POST", "jobs/generate?"+q.Encode(), body, form.FormDataContentType(), id)
	_ = body.Close()
	<-done
	if err != nil {
		return err
	}
	res.Body.Close()
	return nil
}

func (w Worker) Lookup(ctx context.Context, c config.NarrateConfig, key, digest string) (WorkerStatus, error) {
	var j WorkerStatus
	res, err := w.call(ctx, c, "GET", "requests/"+key, nil, "", "")
	if err != nil {
		return j, err
	}
	defer res.Body.Close()
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&j) != nil || j.Request != key || j.Digest != digest || !jobs.IsValidJobID(j.ID) || j.Kind != jobs.KindGenerate {
		return WorkerStatus{}, ErrWorkerConflict
	}
	return j, nil
}

func (w Worker) Control(ctx context.Context, c config.NarrateConfig, id, action string) error {
	method, path := "POST", "jobs/"+id
	switch action {
	case "delete":
		method = "DELETE"
	case "resume", "lease", "pause":
		path += "/" + action
	default:
		return ErrWorkerConflict
	}
	res, err := w.call(ctx, c, method, path, nil, "", "")
	if err != nil {
		return err
	}
	res.Body.Close()
	return nil
}

func (w Worker) Fetch(ctx context.Context, c config.NarrateConfig, id, path string, e *Engine) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Hour)
	defer cancel()
	res, err := w.call(ctx, c, "GET", "jobs/"+id+"/result", nil, "", "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.ContentLength < 1 || res.ContentLength > e.MaxAudio || !e.HasSpace(res.ContentLength) {
		return errors.New("insufficient space or invalid result size")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".audio-*")
	if err != nil {
		return err
	}
	defer func() { f.Close(); _ = os.Remove(f.Name()) }()
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, res.ContentLength+1))
	if err != nil || size != res.ContentLength || fmt.Sprintf("%x", h.Sum(nil)) != res.Header.Get("X-Content-SHA256") {
		return errors.New("incomplete worker recording")
	}
	meta, err := m4b.ReadMetadataSeeker(f, size)
	if err != nil || meta.Duration <= 0 || m4b.ValidateAudio(ctx, m4b.SeekerRangeReader(f, size), size) != nil {
		return ErrWorkerConflict
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
