package alignment

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

func hash(key string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(key))) }

// Listen starts a separate worker-only listener. It is never mounted on the public router.
func (s *Service) Listen(ctx context.Context) error {
	addr := os.Getenv("LISEUR_ALIGNMENT_LISTEN")
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return e
	}
	cert, key := os.Getenv("LISEUR_ALIGNMENT_CERT"), os.Getenv("LISEUR_ALIGNMENT_KEY")
	if cert == "" && !net.ParseIP(host).IsLoopback() && os.Getenv("LISEUR_ALIGNMENT_PRIVATE_NETWORK") != "true" {
		return errors.New("alignment listener needs TLS or a private network")
	}
	secret, e := os.ReadFile(os.Getenv("LISEUR_ALIGNMENT_SECRET_FILE"))
	if e != nil {
		return e
	}
	token := strings.TrimSpace(string(secret))
	if len(token) < 32 {
		return errors.New("alignment secret must have at least 32 characters")
	}
	listener, e := net.Listen("tcp", addr)
	if e != nil {
		return e
	}
	srv := &http.Server{Handler: s.WorkerHandler(token), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 90 * time.Second, IdleTimeout: 90 * time.Second}
	if cert != "" {
		pair, err := tls.LoadX509KeyPair(cert, key)
		if err != nil {
			_ = listener.Close()
			return err
		}
		listener = tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12})
	}
	go func() {
		err := srv.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("alignment listener stopped")
		}
	}()
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			if e := s.St.AlignmentQueue().Maintain(ctx); e != nil && ctx.Err() == nil {
				slog.Warn("alignment queue maintenance failed")
			}
			select {
			case <-ctx.Done():
				_ = srv.Close()
				return
			case <-ticker.C:
			}
		}
	}()
	return nil
}

func (s *Service) WorkerHandler(secret string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /claim", s.claim)
	mux.HandleFunc("GET /jobs/{id}/input", s.work)
	mux.HandleFunc("GET /jobs/{id}/tracks/{track}", s.work)
	mux.HandleFunc("POST /jobs/{id}/{action}", s.work)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) != 1 {
			w.WriteHeader(401)
			return
		}
		s.seen.Store(time.Now().Unix())
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (s *Service) claim(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := s.St.AlignmentQueue()
	token := rand.Text()
	j, e := q.Claim(ctx, hash(token))
	if errors.Is(e, store.ErrNotFound) {
		w.WriteHeader(204)
		return
	}
	if e != nil {
		w.WriteHeader(503)
		return
	}
	if _, e = s.verify(ctx, j); e != nil {
		s.reject(ctx, j, hash(token), e)
		w.WriteHeader(409)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"id": j.ID, "lease": token})
}

func (s *Service) reject(ctx context.Context, j store.AlignmentJob, lease string, e error) {
	q := s.St.AlignmentQueue()
	if errors.Is(e, ErrTemporary) {
		j.State = "failed"
		if j.Attempt < 3 {
			j.State = "queued"
		}
		j.Stage = "download"
		_ = q.Update(ctx, j, lease, "")
		return
	}
	_ = q.Reject(ctx, j.ID, lease)
}

func (s *Service) work(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := s.St.AlignmentQueue()
	lease := hash(r.Header.Get("X-Lease"))
	j, e := q.Leased(ctx, r.PathValue("id"), lease)
	if e != nil {
		w.WriteHeader(409)
		return
	}
	action := r.PathValue("action")
	var body struct {
		Percent int
		Stage   string
		Cues    [][]int64
	}
	if r.Method == "POST" {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&body) != nil {
			w.WriteHeader(400)
			return
		}
	}
	data := ""
	switch action {
	case "heartbeat", "fail":
		switch body.Stage {
		case "loading", "download", "speech", "matching", "duration", "no_matches", "processing":
		default:
			w.WriteHeader(400)
			return
		}
		j.Stage = body.Stage
		j.Percent = max(j.Percent, min(body.Percent, 99))
		if action == "fail" {
			j.State = "failed"
			if body.Stage == "download" && j.Attempt < 3 {
				j.State = "queued"
			}
		}
	case "", "publish":
		v, err := s.verify(ctx, j)
		if err != nil {
			s.reject(ctx, j, lease, err)
			w.WriteHeader(409)
			return
		}
		if action == "publish" {
			cues := make([]Cue, len(body.Cues))
			for i, tuple := range body.Cues {
				if len(tuple) != 4 {
					w.WriteHeader(422)
					return
				}
				cues[i] = Cue(tuple)
			}
			data, e = validate(&j, cues)
			if e != nil {
				w.WriteHeader(422)
				return
			}
			j.Stage = "complete"
		} else if index := r.PathValue("track"); index != "" {
			n, err := strconv.Atoi(index)
			if err != nil || n < 0 || n >= len(v.tracks) {
				w.WriteHeader(404)
				return
			}
			track := v.tracks[n]
			w.Header().Set("Content-Length", strconv.FormatInt(track.Size, 10))
			w.Header().Set("Content-Type", "application/octet-stream")
			if v.Name == "native" {
				f, size, err := s.Files.OpenAudiobook(ctx, v.native)
				if err != nil {
					w.WriteHeader(409)
					return
				}
				defer f.Close()
				if size != track.Size {
					w.WriteHeader(409)
					return
				}
				sum := sha256.New()
				if _, err = io.CopyN(io.MultiWriter(w, sum), f, size); err != nil {
					panic(http.ErrAbortHandler)
				}
				if fmt.Sprintf("%x", sum.Sum(nil)) != v.Revision {
					_ = q.Reject(ctx, j.ID, lease)
					panic(http.ErrAbortHandler)
				}
			} else if err = s.ABS.Client.StreamTrack(ctx, v.ID, track.Ino, track.Size, w); err != nil {
				panic(http.ErrAbortHandler)
			}
			return
		} else {
			m, err := s.manifest(ctx, v)
			if err != nil || m.Digest != j.Spec.Manifest {
				_ = q.Reject(ctx, j.ID, lease)
				w.WriteHeader(409)
				return
			}
			var texts []string
			var durations []int64
			for _, p := range m.Sentences {
				texts = append(texts, p.Text)
			}
			for _, t := range v.tracks {
				durations = append(durations, int64(t.Duration*1000))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"sentences": texts, "language": j.Spec.Language, "tracks": durations, "algorithm": Algorithm})
			return
		}
	default:
		w.WriteHeader(404)
		return
	}
	if e = q.Update(ctx, j, lease, data); e != nil {
		w.WriteHeader(409)
		return
	}
	w.WriteHeader(204)
}
