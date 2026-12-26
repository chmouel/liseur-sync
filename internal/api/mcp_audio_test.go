package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPLinkAudiobook(t *testing.T) {
	f := newFolderFixture(t)
	var duration, requests atomic.Int64
	duration.Store(3600)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		item := fmt.Sprintf(`{"id":"audio","mediaType":"book","media":{"duration":%d,"metadata":{"title":"Moby-Dick","authorName":"Herman Melville"},"audioFiles":[{"metadata":{"path":"/private/path"}}]}}`, duration.Load())
		switch r.URL.Path {
		case "/api/me":
			fmt.Fprint(w, `{"id":"listener"}`)
		case "/api/libraries":
			fmt.Fprint(w, `{"libraries":[{"id":"library","mediaType":"book"}]}`)
		case "/api/libraries/library/items":
			fmt.Fprintf(w, `{"total":1,"results":[%s]}`, item)
		case "/api/items/audio":
			fmt.Fprint(w, item)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	f.srv.Audiobookshelf = &audiobookshelf.Runner{Service: audiobookshelf.NewService(f.st, config.AudiobookshelfConfig{Enabled: true, BaseURL: server.URL, Account: f.user.Name})}
	f.enableMCP(t, nil)
	id, _ := f.writeBook(t, "book.epub", chapterEPUB(t))
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeAudio)
	other := f.assistantToken(t, f.other.ID)
	search := map[string]any{"query": "moby"}
	if _, msg := f.call(t, other, "search_audiobooks", search); !strings.Contains(msg, "unavailable") {
		t.Fatal(msg)
	}
	if _, msg := f.call(t, f.assistantToken(t, f.user.ID, oauth.ScopeLibrary), "search_audiobooks", search); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	got := f.mustCall(t, token, "search_audiobooks", search)
	if len(got["recordings"].([]any)) != 1 || strings.Contains(fmt.Sprint(got), "/private") {
		t.Fatal(got)
	}
	args := map[string]any{"book_id": id, "item_id": "audio"}
	count := requests.Load()
	if _, msg := f.call(t, other, "link_audiobook", args); msg == "" {
		t.Fatal("unconfigured listener")
	}
	if _, msg := f.call(t, f.assistantToken(t, f.user.ID, oauth.ScopeAudio), "link_audiobook", args); !strings.Contains(msg, "unknown tool") {
		t.Fatal(msg)
	}
	now := time.Now()
	if _, err := f.st.ReconcileFolder(t.Context(), f.folder.ID, []store.ObservedBook{{RelativePath: "other.pdf", SizeBytes: 1, MTime: now, ContentSHA256: "pdf", MediaType: "application/pdf", Title: "Other"}}, false, now); err != nil {
		t.Fatal(err)
	}
	pdf, err := f.st.CatalogBookByDigest(t.Context(), f.user.ID, "pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, msg := f.call(t, token, "link_audiobook", map[string]any{"book_id": pdf.ID, "item_id": "audio"}); !strings.Contains(msg, "EPUB") {
		t.Fatal(msg)
	}
	if requests.Load() != count {
		t.Fatal("invalid link contacted listening account")
	}
	preview := f.mustCall(t, token, "link_audiobook", args)
	if _, err := f.st.UserBookWork(t.Context(), f.user.ID, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatal(err)
	}
	duration.Store(3900)
	args["confirm"] = preview["confirm"]
	if _, msg := f.call(t, token, "link_audiobook", args); !strings.Contains(msg, "preview again") {
		t.Fatal(msg)
	}
	delete(args, "confirm")
	f.applyPreview(t, token, "link_audiobook", args)
	links, err := f.st.AudiobookLinks(t.Context(), f.user.ID, audiobookshelf.PeerIdentity(server.URL, "listener"))
	if err != nil || len(links) != 1 || links[0].BookID != id || links[0].ItemID != "audio" || links[0].State != store.AudiobookLinkNeedsMapping {
		t.Fatal(links, err)
	}
	if _, msg := f.call(t, token, "link_audiobook", args); !strings.Contains(msg, "already linked") {
		t.Fatal(msg)
	}

	count = requests.Load()
	if err := f.st.UnassignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, msg := f.call(t, token, "link_audiobook", args); !strings.Contains(msg, "not found") || requests.Load() != count {
		t.Fatal(msg, requests.Load(), count)
	}
}
