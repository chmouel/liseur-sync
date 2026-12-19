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
	"github.com/chmouel/liseur-sync/internal/store"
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
			server, err := Discover(t.Context(), config.TranscribeConfig{URL: tcp.URL, Socket: socket}, nil)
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

type memTokens map[string]string

func (m memTokens) TranscribeToken(_ context.Context, url string) (string, error) {
	if tok, ok := m[url]; ok {
		return tok, nil
	}
	return "", store.ErrNotFound
}

func (m memTokens) PutTranscribeToken(_ context.Context, url, token string) error {
	m[url] = token
	return nil
}

func TestDiscoverPairsOnFirstContact(t *testing.T) {
	const secret = "s3cret"
	var paired atomic.Bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			fmt.Fprintf(w, `{"service":"liseur-transcribe","status":"ok","api_version":1,"instance_id":"x","transfers":["upload"],"paired":%t}`, paired.Load())
		case r.URL.Path == "/pair":
			if !paired.CompareAndSwap(false, true) {
				w.WriteHeader(http.StatusConflict)
				return
			}
			fmt.Fprintf(w, `{"token":%q}`, secret)
		case paired.Load() && r.Header.Get("Authorization") != "Bearer "+secret:
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/jobs/0123456789abcdef0123456789abcdef":
			fmt.Fprint(w, `{"id":"0123456789abcdef0123456789abcdef","state":"running"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	cfg := config.TranscribeConfig{URL: ts.URL}

	tokens := memTokens{}
	server, err := Discover(t.Context(), cfg, tokens)
	if err != nil || server.Token != secret || tokens[ts.URL] != secret {
		t.Fatalf("first contact must pair and save the token: %+v %v %v", server, tokens, err)
	}
	if job, err := server.Status(t.Context(), "0123456789abcdef0123456789abcdef"); err != nil || job.State != "running" {
		t.Fatalf("requests must carry the token: %+v %v", job, err)
	}

	again, err := Discover(t.Context(), cfg, tokens)
	if err != nil || again.Token != secret {
		t.Fatalf("a paired server must reuse the saved token: %+v %v", again, err)
	}

	if _, err := Discover(t.Context(), cfg, memTokens{}); !errors.Is(err, ErrPairedElsewhere) {
		t.Fatalf("another client must be told the server is taken, got %v", err)
	}
	stale := memTokens{ts.URL: "old"}
	if _, err := Discover(t.Context(), cfg, stale); !errors.Is(err, ErrPairedElsewhere) {
		t.Fatalf("a rejected saved token must be reported, got %v", err)
	}
	if _, err := (Server{URL: ts.URL}).Status(t.Context(), "0123456789abcdef0123456789abcdef"); !errors.Is(err, ErrPairedElsewhere) {
		t.Fatalf("a request without the token must say so, got %v", err)
	}
}

func TestDiscoverWorksWithServersThatPredatePairing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			fmt.Fprint(w, `{"service":"liseur-transcribe","status":"ok","api_version":1,"instance_id":"x","transfers":["upload"]}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()
	tokens := memTokens{}
	server, err := Discover(t.Context(), config.TranscribeConfig{URL: ts.URL}, tokens)
	if err != nil || server.Token != "" || len(tokens) != 0 {
		t.Fatalf("an old server must be used without a token: %+v %v %v", server, tokens, err)
	}
}
