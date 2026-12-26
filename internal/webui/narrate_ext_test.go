//go:build unix

package webui_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/chmouel/liseur-sync/internal/narrate/narratetest"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type streamingShelf struct {
	transcriptShelf
	tracks bool
}

func (s streamingShelf) BookView(ctx context.Context, user, book string) (*audiobookshelf.ItemView, error) {
	row, err := s.transcriptShelf.BookView(ctx, user, book)
	track := audiobookshelf.AudioFile{Ino: "42"}
	track.Metadata.Path = "/abs/moby.m4b"
	track.Metadata.Size = 10
	row.Item.AudioFiles = []audiobookshelf.AudioFile{track}
	if s.tracks {
		track.Duration = 30
		track.Index, track.Metadata.Path = 2, "/abs/Parts/A.ogg"
		first := track
		first.Index, first.Ino, first.Metadata.Path = 1, "41", "/abs/Parts/Z.MP3"
		row.Item.AudioFiles = []audiobookshelf.AudioFile{track, {Exclude: true}, first}
	}
	return row, err
}

type retryTranscriptStore struct {
	store.Store
	saves atomic.Int32
}

func (s *retryTranscriptStore) SetBookAudiobookTranscript(ctx context.Context, user string, admin bool, link store.BookAudiobook, data []byte, at time.Time) error {
	if s.saves.Add(1) == 1 {
		return errors.New("database is locked")
	}
	return s.Store.SetBookAudiobookTranscript(ctx, user, admin, link, data, at)
}

func TestGenerateTranscript(t *testing.T) {
	for _, source := range []string{"local", "stream", "file", "browse", "auto", "folder", "stream-tracks", "auto-tracks", "revoked", "retry"} {
		t.Run(source, func(t *testing.T) {
			tracks := source == "folder" || strings.HasSuffix(source, "-tracks")
			f := newBooksFixture(t)
			ctx := t.Context()
			id := f.addBook(t, "moby", browserTestEPUB(t))
			seedAudiobook(t, f, id, false)
			allowUploads(t, f)
			if err := f.st.SetFolderUploads(ctx, "folder-audio", true, time.Now()); err != nil {
				t.Fatal(err)
			}
			link, ab, err := f.st.BookAudiobookByBookID(ctx, "u1", id)
			if err != nil {
				t.Fatal(err)
			}
			folder, err := f.st.FolderByID(ctx, "u1", ab.FolderID)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(folder.RootPath, ab.RelativePath)
			const recording = "audio data"
			if err := os.WriteFile(path, []byte(recording), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(path, ab.MTime, ab.MTime); err != nil {
				t.Fatal(err)
			}
			form := url.Values{"csrf": {csrfOnLibrary(t, f)}, "provider": {"local"}}
			retry := &retryTranscriptStore{Store: f.st}
			if source == "retry" {
				f.ui.St = retry
			}
			if source != "local" && source != "revoked" && source != "retry" {
				now := time.Now().UTC()
				work, err := f.st.ResolveCatalogBookWork(ctx, "u1", id, store.Work{ID: "book-work", UserID: "u1", Title: "Book", CreatedAt: now}, nil, nil, true, now)
				if err != nil {
					t.Fatal(err)
				}
				abs := store.AudiobookLink{PeerIdentity: "peer", ItemID: "recording", WorkID: work.WorkID, BookID: id, EditionSHA: link.EditionSHA, State: store.AudiobookLinkNeedsMapping, Source: "manual", MappingKey: audiobookshelf.ChaptersKey(link.EditionSHA, nil, 60, false)}
				if err := f.st.CreateAudiobookLink(ctx, "u1", abs); err != nil {
					t.Fatal(err)
				}
				links, err := f.st.AudiobookLinks(ctx, "u1", "peer")
				if err != nil || len(links) != 1 {
					t.Fatal(err)
				}
				shelf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if source == "stream-tracks" && r.Header.Get("Authorization") == "Bearer key" {
						switch r.URL.Path {
						case "/api/items/recording/file/41/download":
							fmt.Fprint(w, "first part")
							return
						case "/api/items/recording/file/42/download":
							fmt.Fprint(w, "other part")
							return
						}
					}
					if source != "stream" || r.URL.Path != "/api/items/recording/file/42/download" || r.Header.Get("Authorization") != "Bearer key" {
						t.Errorf("unexpected Audiobookshelf request %s", r.URL)
					}
					fmt.Fprint(w, recording)
				}))
				defer shelf.Close()
				f.ui.Cfg.Audiobookshelf = config.AudiobookshelfConfig{Enabled: true, Account: "alice", APIKey: "key", BaseURL: shelf.URL}
				f.ui.Audiobookshelf = streamingShelf{transcriptShelf{link: links[0]}, tracks}
				form.Set("provider", "audiobookshelf")
				form.Set("generation", links[0].Generation)
				form.Set("source", source)
				form.Set("path", path)
				if tracks {
					form.Set("source", strings.TrimSuffix(source, "-tracks"))
				}
			}
			var resumed atomic.Bool
			deleted := make(chan struct{})
			const jobID = "0123456789abcdef0123456789abcdef"
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" {
					t.Error("forwarded Audiobookshelf credential")
				}
				switch r.Method + " " + r.URL.Path {
				case "POST /pair":
					http.NotFound(w, r) // a server that predates pairing
				case "GET /healthz":
					fmt.Fprint(w, `{"service":"liseur-narrate","api_version":1,"status":"ok","instance_id":"test","transfers":["upload","tracks"]}`)
				case "POST /jobs":
					if tracks {
						if err := r.ParseMultipartForm(1 << 20); err != nil {
							t.Error(err)
							return
						}
						parts := r.MultipartForm.File["tracks"]
						if len(parts) != 2 || parts[0].Filename != "0000.mp3" || parts[1].Filename != "0001.ogg" {
							t.Error("expected ordered tracks with anonymous filenames")
							return
						}
						for i, want := range []string{"first part", "other part"} {
							part, err := parts[i].Open()
							if err != nil {
								t.Error(err)
								return
							}
							data, err := io.ReadAll(part)
							part.Close()
							if err != nil || string(data) != want {
								t.Errorf("track %d = %q, %v", i, data, err)
							}
						}
						w.WriteHeader(202)
						fmt.Fprintf(w, `{"id":%q,"state":"queued"}`, jobID)
						return
					}
					audio, _, err := r.FormFile("m4b")
					if err != nil {
						t.Error(err)
						return
					}
					defer audio.Close()
					data, err := io.ReadAll(audio)
					if string(data) != recording || err != nil {
						t.Error("missing recording", err)
					}
					w.WriteHeader(202)
					fmt.Fprintf(w, `{"id":%q,"state":"queued"}`, jobID)
				case "POST /jobs/" + jobID + "/resume":
					resumed.Store(true)
					w.WriteHeader(202)
				case "GET /jobs/" + jobID:
					if source == "stream" && !resumed.Load() {
						fmt.Fprintf(w, `{"id":%q,"state":"failed","progress_percent":67.5,"expires_at":%f}`, jobID, float64(time.Now().Add(time.Hour).Unix())+0.3)
						return
					}
					if source == "revoked" {
						if err := f.st.SetFolderUploads(ctx, "folder-audio", false, time.Now()); err != nil {
							t.Error(err)
						}
					}
					fmt.Fprintf(w, `{"id":%q,"state":"done"}`, jobID)
				case "GET /jobs/" + jobID + "/result":
					fmt.Fprintf(w, `{"format":"liseur-narrate","version":1,"epub_sha256":%q,"audio_sha256":%q,"duration_ms":60000,"chapters":[{"start_ms":0},{"start_ms":30000}],"alignment":{"passages":1}}
{"start_ms":0,"end_ms":60000,"passages":[{"href":"OEBPS/pagetitre.xhtml","start_offset":0,"end_offset":12,"text":"A title page","words":[[2,7,11000,13000]],"start_ms":10000,"end_ms":20000,"match":1}]}
`, link.EditionSHA, link.AudiobookSHA)
				case "DELETE /jobs/" + jobID:
					if source == "retry" && retry.saves.Load() != 2 {
						t.Error("deleted transcript before a successful retry")
					}
					w.WriteHeader(204)
					close(deleted)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			}))
			defer peer.Close()
			f.ui.Narration = narratetest.Server(peer.URL)
			f.ui.Cfg.Narrate = config.NarrateConfig{Enabled: true, Paths: []config.AudioPath{{From: "/abs", To: folder.RootPath}}}
			jobCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			cache := t.TempDir()
			if err := f.ui.StartNarrate(jobCtx, cache); err != nil {
				t.Fatal(err)
			}
			if source == "folder" || source == "auto-tracks" {
				dir := "Parts"
				if source == "folder" {
					dir = "Hypérion"
				}
				root := filepath.Join(folder.RootPath, dir)
				if err := os.Mkdir(root, 0700); err != nil {
					t.Fatal(err)
				}
				for name, body := range map[string]string{"A.ogg": "other part", "Z.MP3": "first part", "bonus.mp3": "ignored"} {
					if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if source == "folder" {
					url := "/ui/books/" + id + "/recordings?generation=" + url.QueryEscape(form.Get("generation")) + "&root=0&dir=" + url.QueryEscape(dir)
					_, listing := f.get(t, url, f.cookie)
					if strings.Contains(listing, folder.RootPath) || !strings.Contains(listing, `data-recording-file="Hypérion" data-mapping="0"`) || !strings.Contains(listing, "Use this folder (2 tracks)") {
						t.Fatal(listing)
					}
					form.Set("source", "file")
					form.Set("path", dir)
					form.Set("mapping", "0")
				}
			}
			if source == "browse" {
				testRecordingBrowser(t, f, id, path, form)
			}
			endpoint := "/ui/books/" + id + "/generate"
			if resp := f.postForm(t, endpoint, f.cookie, form); resp.StatusCode != 303 {
				t.Fatal(resp.StatusCode)
			}
			if source == "stream" {
				deadline := time.Now().Add(5 * time.Second)
				for {
					_, body := f.get(t, endpoint+"?provider=audiobookshelf", f.cookie)
					if strings.Contains(body, ">Retry</button>") {
						if !strings.Contains(body, "67.5%") || !strings.Contains(body, "Saved progress expires") || strings.Contains(body, jobID) {
							t.Fatal("expected saved progress and expiry without the server job ID")
						}
						_, tail, _ := strings.Cut(body, `name="job" value="`)
						token, _, _ := strings.Cut(tail, `"`)
						control := url.Values{"provider": {"audiobookshelf"}, "generation": {form.Get("generation")}, "job": {token}, "action": {"resume"}, "csrf": {csrfFrom(t, body)}}
						if r := f.postForm(t, endpoint, f.cookie, control); r.StatusCode != 303 || !resumed.Load() {
							t.Fatalf("retry failed: %d", r.StatusCode)
						}
						break
					}
					if time.Now().After(deadline) {
						t.Fatalf("no retry offered: %.200s", body)
					}
					time.Sleep(25 * time.Millisecond)
				}
			}
			select {
			case <-deleted:
			case <-time.After(8 * time.Second):
				_, page := f.get(t, "/ui/books/"+id, f.cookie)
				_, tail, _ := strings.Cut(page, `role="status"`)
				t.Fatalf("no cleanup: %.200s", tail)
			}
			if source == "revoked" {
				got, _, err := f.st.BookAudiobookByBookID(ctx, "u1", id)
				if err != nil || got.State != store.BookAudiobookUnmapped {
					t.Fatal("imported after access was revoked", err)
				}
				return
			}
			var mapping audiomap.Mapping
			if source == "local" || source == "retry" {
				got, _, err := f.st.BookAudiobookByBookID(ctx, "u1", id)
				if err != nil || json.Unmarshal(got.MappingJSON, &mapping) != nil {
					t.Fatal(err)
				}
			} else {
				got, err := f.st.AudiobookLinks(ctx, "u1", "peer")
				if err != nil || len(got) != 1 || json.Unmarshal(got[0].Mapping, &mapping) != nil {
					t.Fatal(err)
				}
			}
			if tracks && (len(mapping.TrackStarts) != 2 || mapping.TrackStarts[1] != 30000 || mapping.RecordingRevision == "") {
				t.Fatal("missing split recording metadata")
			}
			if !mapping.Transcribed || mapping.Normalization != 1 || mapping.Segments[0].EndOffset != 12 || len(mapping.Segments[0].Words) != 1 {
				t.Fatal("transcript not imported")
			}
		})
	}
}

func testRecordingBrowser(t *testing.T, f *booksFixture, id, audio string, form url.Values) {
	t.Helper()
	root := filepath.Dir(audio)
	const author = "Zoë & René + 100% #1"
	const title = `L'été "bleu" ?  (édition 2).M4B`
	rel := filepath.Join(author, title)
	if err := os.Mkdir(filepath.Join(root, author), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(audio, filepath.Join(root, rel)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, author, "notes.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(root, author, "link")); err != nil {
		t.Fatal(err)
	}
	endpoint := "/ui/books/" + id + "/recordings?generation="
	base := endpoint + url.QueryEscape(form.Get("generation"))
	_, listing := f.get(t, base+"&root=0", f.cookie)
	if strings.Contains(listing, root) || !strings.Contains(listing, url.QueryEscape(author)) {
		t.Fatalf("unexpected root listing: %s", listing)
	}
	dir := base + "&root=0&dir=" + url.QueryEscape(author)
	_, listing = f.get(t, dir, f.cookie)
	if strings.Contains(listing, root) || strings.Contains(listing, "notes.txt") || strings.Contains(listing, ">link<") {
		t.Fatalf("unrelated entries in %s", listing)
	}
	_, tail, ok := strings.Cut(listing, `data-recording-file="`)
	file, _, _ := strings.Cut(tail, `"`)
	if !ok || html.UnescapeString(file) != rel || !strings.Contains(listing, `data-mapping="0"`) {
		t.Fatalf("wrong recording in %s", listing)
	}
	for _, invalid := range []string{endpoint + "stale", base + "&root=1", base + "&root=0&dir=.."} {
		if resp, _ := f.get(t, invalid, f.cookie); resp.StatusCode != 404 {
			t.Errorf("unexpected access to %q", invalid)
		}
	}
	if _, body := f.get(t, dir+"/link", f.cookie); !strings.Contains(body, "Cannot read this folder") {
		t.Fatalf("followed directory symlink: %s", body)
	}
	if resp, _ := f.get(t, dir, f.login(t, "bob")); resp.StatusCode != 404 {
		t.Error("other reader could browse recording folders")
	}
	form.Set("source", "file")
	form.Set("mapping", "0")
	form.Set("path", html.UnescapeString(file))
}
