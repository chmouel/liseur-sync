package webui

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/transcribe"
)

type recordingEntry struct {
	Name, FolderURL, File string
}

type recordingListing struct {
	Location, Up, Mapping, Problem string
	Entries                        []recordingEntry
}

// A selected folder replaces the shared parent, preserving disc directories
// when several tracks have the same filename.
func trackPaths(files []audiobookshelf.AudioFile) []string {
	if len(files) == 0 || len(files) > transcribe.MaxTracks {
		return nil
	}
	base := filepath.Dir(files[0].Metadata.Path)
	for _, f := range files {
		name := f.Metadata.Path
		if !content.IsAudioTrack(name) || !content.SafeRelativePath(strings.TrimPrefix(name, "/")) {
			return nil
		}
		for {
			if rel, err := filepath.Rel(base, name); err == nil && filepath.IsLocal(rel) {
				break
			}
			parent := filepath.Dir(base)
			if parent == base {
				return nil
			}
			base = parent
		}
	}
	paths := make([]string, len(files))
	seen := make(map[string]bool)
	for i, f := range files {
		rel, err := filepath.Rel(base, f.Metadata.Path)
		if err != nil || !content.SafeRelativePath(rel) || seen[rel] {
			return nil
		}
		paths[i], seen[rel] = rel, true
	}
	return paths
}

func matchesTrackFolder(root, dir string, files []audiobookshelf.AudioFile) bool {
	paths := trackPaths(files)
	for i, rel := range paths {
		f, err := content.OpenMappedAudio(root, filepath.Join(dir, rel), files[i].Metadata.Size)
		if err != nil {
			return false
		}
		f.Close()
	}
	return len(paths) > 0
}

func (s *Server) handleRecordingBrowser(w http.ResponseWriter, r *http.Request, _ store.AuthSession, u *store.User) {
	book, admin := r.PathValue("id"), isAdmin(r)
	q := r.URL.Query()
	if s.jobs == nil || !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	target, err := s.transcriptTarget(r.Context(), u, admin, book, "audiobookshelf", q.Get("generation"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var roots []string
	for _, mapping := range s.Cfg.Transcribe.Paths {
		roots = append(roots, filepath.Clean(mapping.To))
	}
	if admin {
		extra := s.Cfg.Content.FolderRoots
		if len(extra) == 0 {
			folders, err := s.grantedFolders(r.Context(), u.ID)
			if err != nil {
				http.Error(w, "Cannot load library folders", http.StatusInternalServerError)
				return
			}
			for _, folder := range folders {
				extra = append(extra, folder.RootPath)
			}
		}
		for _, path := range extra {
			if !slices.Contains(roots, path) {
				roots = append(roots, path)
			}
		}
	}
	base := bookPagePrefix(book) + "books/" + url.PathEscape(book) + "/recordings?generation=" + url.QueryEscape(q.Get("generation"))
	label := func(i int) string {
		if admin {
			return roots[i]
		}
		return fmt.Sprintf("Audiobookshelf %d · %s", i+1, filepath.Base(s.Cfg.Transcribe.Paths[i].From))
	}
	v := recordingListing{Location: "Server folders"}
	if q.Get("root") == "" {
		for i := range roots {
			v.Entries = append(v.Entries, recordingEntry{Name: label(i), FolderURL: base + "&root=" + strconv.Itoa(i)})
		}
		if len(roots) == 0 {
			v.Problem = "No shared folders. Add an Audiobookshelf folder mapping in Transcription settings."
		}
	} else {
		i, err := strconv.Atoi(q.Get("root"))
		rel := q.Get("dir")
		if err != nil || i < 0 || i >= len(roots) || (rel != "" && !content.SafeRelativePath(rel)) {
			http.NotFound(w, r)
			return
		}
		v.Location, v.Up = filepath.Join(label(i), rel), base
		base += "&root=" + strconv.Itoa(i)
		if rel != "" {
			v.Up = base
			if parent := filepath.Dir(rel); parent != "." {
				v.Up += "&dir=" + url.QueryEscape(parent)
			}
		}
		if !admin {
			v.Mapping = strconv.Itoa(i)
		}
		entries, err := content.ReadAudioDir(roots[i], rel)
		if err != nil {
			v.Problem = "Cannot read this folder."
		}
		files := target.item.PlaybackFiles()
		m4b := len(files) == 1 && strings.EqualFold(filepath.Ext(files[0].Metadata.Path), ".m4b")
		for _, entry := range entries {
			name := entry.Name()
			child := filepath.Join(rel, name)
			if entry.IsDir() {
				v.Entries = append(v.Entries, recordingEntry{Name: name, FolderURL: base + "&dir=" + url.QueryEscape(child)})
			} else if m4b && entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(name), ".m4b") {
				if admin {
					child = filepath.Join(roots[i], child)
				}
				v.Entries = append(v.Entries, recordingEntry{Name: name, File: child})
			}
		}
		if err == nil && matchesTrackFolder(roots[i], rel, files) {
			dir := filepath.Clean(rel)
			if admin {
				dir = filepath.Join(roots[i], rel)
			}
			label := fmt.Sprintf("Use this folder (%d tracks)", len(files))
			if len(files) == 1 {
				label = "Use this folder (1 track)"
			}
			v.Entries = append(v.Entries, recordingEntry{Name: label, File: dir})
		}
		slices.SortFunc(v.Entries, func(a, b recordingEntry) int {
			if (a.File == "") != (b.File == "") {
				if a.File == "" {
					return -1
				}
				return 1
			}
			return strings.Compare(a.Name, b.Name)
		})
	}
	w.Header().Set("Cache-Control", "no-store")
	fragmentHTML(w)
	_ = recordingFiles(v).Render(r.Context(), w)
}
