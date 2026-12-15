//go:build unix

package webui_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestPreparationPanelRequiresSessionGrantAndCSRF(t *testing.T) {
	f := newBooksFixture(t)
	id := f.addBook(t, "novel", browserTestEPUB(t))
	seedAudiobook(t, f, id, true)
	path := "/ui/books/" + id
	_, page := f.get(t, path, f.cookie)
	if strings.Contains(page, "alignment-panel") {
		t.Fatal("preparation shown when disabled")
	}
	f.ui.Alignment = &alignment.Service{St: f.st, Files: content.NewFiles(f.st)}
	_, page = f.get(t, path, f.cookie)
	if !strings.Contains(page, id+"/alignment?source=native") {
		t.Fatal("missing panel")
	}
	if resp := f.postForm(t, path+"/alignment", f.cookie, url.Values{}); resp.StatusCode != http.StatusForbidden {
		t.Fatal(resp.Status)
	}
	if resp := f.postForm(t, path+"/alignment", f.cookie, url.Values{"csrf": {csrfFrom(t, page)}}); resp.StatusCode != http.StatusOK {
		t.Fatal(resp.Status)
	}
	if err := f.st.UnassignUserFolder(t.Context(), "u1", f.folder); err != nil {
		t.Fatal(err)
	}
	if resp, _ := f.get(t, path+"/alignment", f.cookie); resp.StatusCode != http.StatusNotFound {
		t.Fatal(resp.Status)
	}
}

// An oversized POST is refused before the form is parsed, so no
// unauthenticated handler path can be made to read an unbounded body.
func TestPreparationRejectsOversizedPOST(t *testing.T) {
	f := newBooksFixture(t)
	id := f.addBook(t, "novel", browserTestEPUB(t))
	seedAudiobook(t, f, id, true)
	f.ui.Alignment = &alignment.Service{St: f.st, Files: content.NewFiles(f.st)}

	body := url.Values{
		"source":    {"native"},
		"recording": {strings.Repeat("x", 9000)},
	}.Encode()
	req, err := http.NewRequest(http.MethodPost, f.ts.URL+"/ui/books/"+id+"/alignment", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(f.cookie)
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized POST: got %d, want 413", resp.StatusCode)
	}
}

// Inline playback on the book page posts playhead activity to
// /v1/books/{id}/audio/activity using the reader token, which lets
// Sync now align around the listened passage without opening the reader.
func TestInlineAudioActivityDrivesBookPageSyncNow(t *testing.T) {
	f := newBooksFixture(t)
	svc := &alignment.Service{St: f.st, Files: content.NewFiles(f.st)}
	f.api.Alignment = svc
	f.ui.Alignment = svc
	apiTS := httptest.NewServer(f.api.Handler())
	t.Cleanup(apiTS.Close)

	bookID := f.addBook(t, "novel", browserTestEPUB(t))
	ctx := t.Context()
	now := time.Now().UTC()
	audioRoot := filepath.Join(t.TempDir(), "audio")
	if err := os.Mkdir(audioRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	rawAudio := []byte("0123456789")
	if err := os.WriteFile(filepath.Join(audioRoot, "novel.m4b"), rawAudio, 0o644); err != nil {
		t.Fatal(err)
	}
	audioSHA := fmt.Sprintf("%x", sha256.Sum256(rawAudio))
	if err := f.st.CreateFolder(ctx, store.Folder{
		ID: "folder-inline-audio", Name: "Inline Audio", RootPath: audioRoot,
		Kind: store.FolderPlain, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.AssignUserFolder(ctx, "u1", "folder-inline-audio"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.st.ReconcileFolderAudiobooks(ctx, "folder-inline-audio", []store.ObservedAudiobook{{
		RelativePath: "novel.m4b", SizeBytes: int64(len(rawAudio)), MTime: now,
		ContentSHA256: audioSHA, Title: "Novel Audio", DurationSeconds: 60,
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	known, err := f.st.AudiobooksInFolder(ctx, "folder-inline-audio")
	if err != nil || len(known) != 1 {
		t.Fatalf("AudiobooksInFolder: %v %+v", err, known)
	}
	book, err := f.st.CatalogBookByID(ctx, "", bookID)
	if err != nil {
		t.Fatal(err)
	}
	ab, err := f.st.CatalogAudiobookByID(ctx, "", known[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	mappingJSON, _ := json.Marshal(audiomap.Mapping{
		Duration: 60,
		Segments: []audiomap.Segment{{Label: "Track 01", Title: "Loomings", AudioEnd: 60, BookEnd: 1}},
	})
	if err := f.st.UpsertBookAudiobook(ctx, store.BookAudiobook{
		BookID: bookID, AudiobookID: ab.ID,
		EditionSHA: book.ContentSHA256, AudiobookSHA: ab.ContentSHA256,
		Source: "filename", State: store.BookAudiobookActive,
		MappingKey: audiomap.CatalogMappingKey(book, ab), MappingJSON: mappingJSON,
	}, now); err != nil {
		t.Fatal(err)
	}

	_, page := f.get(t, "/ui/books/"+bookID, f.cookie)
	csrf := csrfFrom(t, page)

	// Mint the same bearer token book-audio.js acquires via readerAuth.
	tokReq, _ := http.NewRequest(http.MethodPost, f.ts.URL+"/ui/reader/token", strings.NewReader(url.Values{"csrf": {csrf}}.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokReq.AddCookie(f.cookie)
	tokResp, err := noRedirectClient().Do(tokReq)
	if err != nil {
		t.Fatal(err)
	}
	defer tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK {
		t.Fatalf("mint reader token: %s", tokResp.Status)
	}
	var tokBody struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(tokResp.Body).Decode(&tokBody); err != nil || tokBody.Token == "" {
		t.Fatalf("decode reader token: %v %+v", err, tokBody)
	}

	// Fetch /audio/info just like book-audio.js prepare().
	infoReq, _ := http.NewRequest(http.MethodGet, apiTS.URL+"/v1/books/"+bookID+"/audio/info", nil)
	infoReq.Header.Set("Authorization", "Bearer "+tokBody.Token)
	infoResp, err := http.DefaultClient.Do(infoReq)
	if err != nil {
		t.Fatal(err)
	}
	defer infoResp.Body.Close()
	if infoResp.StatusCode != http.StatusOK {
		t.Fatalf("audio info: %s", infoResp.Status)
	}
	var info struct {
		AlignmentEnabled bool `json:"alignment_enabled"`
		Audiobook        struct {
			ID            string `json:"id"`
			ContentSHA256 string `json:"content_sha256"`
		} `json:"audiobook"`
	}
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		t.Fatal(err)
	}
	if !info.AlignmentEnabled || info.Audiobook.ID != ab.ID || info.Audiobook.ContentSHA256 != audioSHA {
		t.Fatalf("unexpected audio info: %+v", info)
	}

	// Before any activity report, Sync now has no position to align around.
	syncForm := url.Values{
		"csrf":      {csrf},
		"mode":      {"window"},
		"source":    {"native"},
		"recording": {info.Audiobook.ID},
		"revision":  {info.Audiobook.ContentSHA256},
		"language":  {"en"},
	}
	beforeResp := f.postForm(t, "/ui/books/"+bookID+"/alignment", f.cookie, syncForm)
	beforeResp.Body.Close()
	if jobs, err := f.st.AlignmentQueue().Active(ctx); err != nil || len(jobs) != 0 {
		t.Fatalf("unexpected job before inline activity: %v %+v", err, jobs)
	}

	// Report inline listening activity, then trigger Sync now on the book page.
	payload, _ := json.Marshal(map[string]any{
		"recording_id":    info.Audiobook.ID,
		"source_revision": info.Audiobook.ContentSHA256,
		"audio_ms":        42000,
	})
	actReq, _ := http.NewRequest(http.MethodPost, apiTS.URL+"/v1/books/"+bookID+"/audio/activity", bytes.NewReader(payload))
	actReq.Header.Set("Authorization", "Bearer "+tokBody.Token)
	actReq.Header.Set("Content-Type", "application/json")
	actResp, err := http.DefaultClient.Do(actReq)
	if err != nil {
		t.Fatal(err)
	}
	actResp.Body.Close()
	if actResp.StatusCode != http.StatusNoContent {
		t.Fatalf("audio activity: got %d, want 204", actResp.StatusCode)
	}

	syncResp := f.postForm(t, "/ui/books/"+bookID+"/alignment", f.cookie, syncForm)
	syncResp.Body.Close()
	if syncResp.StatusCode != http.StatusOK {
		t.Fatalf("sync now: %s", syncResp.Status)
	}
	jobs, err := f.st.AlignmentQueue().Active(ctx)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("expected 1 active window job after inline activity, got %v %+v", err, jobs)
	}
	if jobs[0].Spec.Window == nil || jobs[0].Spec.Window.Center != 42000 || jobs[0].Spec.Window.Automatic {
		t.Fatalf("unexpected window spec: %+v", jobs[0].Spec.Window)
	}
}
