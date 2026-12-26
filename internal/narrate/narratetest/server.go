// Package narratetest adapts HTTP fixtures to the in-process job interface.
package narratetest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"

	"github.com/chmouel/liseur-sync/internal/narrate"
)

type fixture string

func (fixture) CanGenerate() bool { return true }
func (fixture) CanAlign() bool    { return true }

func Server(base string) narrate.Server {
	return narrate.Server{Backend: fixture(base), URL: base}
}
func (f fixture) request(ctx context.Context, method, path string, body io.Reader, typ string) (io.ReadCloser, error) {
	r, err := http.NewRequestWithContext(ctx, method, string(f)+"/jobs"+path, body)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", typ)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		res.Body.Close()
		return nil, narrate.ErrGone
	}
	return res.Body, nil
}
func (f fixture) job(ctx context.Context, path string, b io.Reader, t []narrate.Track) (j narrate.Job, err error) {
	var buf bytes.Buffer
	method, typ := "GET", ""
	if b != nil {
		method = "POST"
		w := multipart.NewWriter(&buf)
		typ = w.FormDataContentType()
		file, _ := w.CreateFormFile("epub", "book.epub")
		if _, err = io.Copy(file, b); err != nil {
			return
		}
		for i, v := range t {
			r, e := v.Open(ctx)
			if e != nil {
				return j, e
			}
			key := "tracks"
			if v.Ext == ".m4b" {
				key = "m4b"
			}
			file, _ = w.CreateFormFile(key, fmt.Sprintf("%04d%s", i, v.Ext))
			_, err = io.Copy(file, r)
			r.Close()
			if err != nil {
				return
			}
		}
		w.Close()
	}
	r, err := f.request(ctx, method, path, &buf, typ)
	if err != nil {
		return
	}
	defer r.Close()
	return j, json.NewDecoder(r).Decode(&j)
}
func (f fixture) Submit(ctx context.Context, b *os.File, a io.Reader) (narrate.Job, error) {
	return f.job(ctx, "", b, []narrate.Track{{Ext: ".m4b", Open: func(context.Context) (io.ReadCloser, error) { return io.NopCloser(a), nil }}})
}
func (f fixture) SubmitTracks(ctx context.Context, b *os.File, t []narrate.Track) (narrate.Job, error) {
	return f.job(ctx, "", b, t)
}
func (f fixture) Translate(ctx context.Context, b io.Reader, l, q string) (narrate.Job, error) {
	return f.job(ctx, "/translate?output=multilingual&language="+url.QueryEscape(l)+"&quality="+q, b, nil)
}
func (f fixture) Status(ctx context.Context, id string) (narrate.Job, error) {
	return f.job(ctx, "/"+id, nil, nil)
}
func (f fixture) Result(ctx context.Context, id string) (io.ReadCloser, error) {
	return f.request(ctx, "GET", "/"+id+"/result", nil, "")
}
func (f fixture) Control(ctx context.Context, id, a string) error {
	r, err := f.request(ctx, "POST", "/"+id+"/"+a, nil, "")
	if err != nil {
		return err
	}
	return r.Close()
}
func (f fixture) Delete(ctx context.Context, id string) error {
	r, err := f.request(ctx, "DELETE", "/"+id, nil, "")
	if err != nil {
		return err
	}
	return r.Close()
}
