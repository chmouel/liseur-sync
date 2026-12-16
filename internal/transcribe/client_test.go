package transcribe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func TestVerifiedSocketOrUpload(t *testing.T) {
	for _, test := range []struct {
		name, instance        string
		localCode             int
		wantLocal, wantUpload int32
	}{
		{"shared", "same", 202, 1, 0}, {"forward", "other", 202, 0, 1}, {"missing mount", "same", 422, 1, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			socket := filepath.Join(dir, "service.sock")
			var local, upload atomic.Int32
			paths := []string{filepath.Join(dir, "book.mp3"), filepath.Join(dir, "book.ogg")}
			const accepted = `{"id":"0123456789abcdef0123456789abcdef","state":"queued"}`
			handler := func(unix bool, instance string) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					switch {
					case r.URL.Path == "/healthz":
						fmt.Fprintf(w, `{"service":"liseur-transcribe","api_version":1,"status":"ok","instance_id":%q,"transfers":["local","upload","tracks"]}`, instance)
					case unix && r.URL.Path == "/jobs/local":
						if local.Add(1) == 2 {
							var payload struct{ Tracks []string }
							if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !slices.Equal(payload.Tracks, paths) {
								t.Errorf("local track list: %v, %v", payload.Tracks, err)
							}
						}
						w.WriteHeader(test.localCode)
						fmt.Fprint(w, accepted)
					case !unix && r.URL.Path == "/jobs":
						fields := []string{"epub", "m4b"}
						if upload.Add(1) == 2 {
							fields = []string{"epub", "mp3", "ogg"}
						}
						parts, err := r.MultipartReader()
						if err != nil {
							t.Error(err)
							return
						}
						for _, name := range fields {
							part, err := parts.NextPart()
							if err != nil {
								t.Error(err)
								return
							}
							body, err := io.ReadAll(part)
							field := name
							if name == "mp3" || name == "ogg" {
								field = "tracks"
							}
							if err != nil || part.FormName() != field || string(body) != name {
								t.Errorf("part %s: %q, %v", name, body, err)
							}
						}
						w.WriteHeader(202)
						fmt.Fprint(w, accepted)
					default:
						t.Errorf("unexpected endpoint %s", r.URL)
					}
				})
			}
			tcp := httptest.NewServer(handler(false, "same"))
			defer tcp.Close()
			unix := httptest.NewUnstartedServer(handler(true, test.instance))
			_ = unix.Listener.Close()
			var err error
			unix.Listener, err = net.Listen("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			unix.Start()
			defer unix.Close()
			server, err := Discover(t.Context(), config.TranscribeConfig{URL: tcp.URL, Socket: socket})
			if err != nil {
				t.Fatal(err)
			}
			open := func(ext string) *os.File {
				path := filepath.Join(dir, "book."+ext)
				if err := os.WriteFile(path, []byte(ext), 0600); err != nil {
					t.Fatal(err)
				}
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { f.Close() })
				return f
			}
			if _, err := server.Submit(t.Context(), open("epub"), open("m4b")); err != nil {
				t.Fatal(err)
			}
			var tracks []Track
			for _, ext := range []string{"mp3", "ogg"} {
				f := open(ext)
				tracks = append(tracks, Track{Ext: "." + ext, Path: f.Name(), Open: func(context.Context) (io.ReadCloser, error) { return os.Open(f.Name()) }})
			}
			if _, err := server.SubmitTracks(t.Context(), open("epub"), tracks); err != nil {
				t.Fatal(err)
			}
			if local.Load() != 2*test.wantLocal || upload.Load() != 2*test.wantUpload {
				t.Fatalf("local %d, uploads %d", local.Load(), upload.Load())
			}
		})
	}
}

func TestTrackSourceError(t *testing.T) {
	tcp := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer tcp.Close()
	book, err := os.CreateTemp(t.TempDir(), "*.epub")
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	server := Server{URL: tcp.URL, Health: Health{Transfers: []string{"tracks"}}}
	want := errors.New("cannot open recording")
	track := Track{Ext: ".mp3", Open: func(context.Context) (io.ReadCloser, error) { return nil, want }}
	if _, err := server.SubmitTracks(t.Context(), book, []Track{track}); !errors.Is(err, want) {
		t.Fatalf("source error masked: %v", err)
	}
}
