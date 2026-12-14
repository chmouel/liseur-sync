package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

func checkAlignment(t *testing.T, s *Server, url, book, user, reader, other string, audio []byte) {
	base := url + "/v1/books/" + book + "/audio/alignments"
	manager, _, err := s.Auth.MintToken(t.Context(), user, "prepare", store.ScopeSet{store.ScopeLibraryRead, store.ScopeLibraryManage}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if code, v := get(t, base, other); code != 200 || len(v["sources"].([]any)) != 0 {
		t.Fatalf("book-only grant: %d %v", code, v)
	}
	code, v := get(t, base, reader)
	if code != 200 || len(v["sources"].([]any)) != 1 {
		t.Fatalf("discovery: %d %v", code, v)
	}
	req := v["sources"].([]any)[0].(map[string]any)
	req["language"] = "en"
	if code, _ := post(t, base, reader, req); code != 403 {
		t.Fatalf("read-only submission: %d", code)
	}
	code, j := post(t, base, manager, req)
	if code != 200 || j["state"] != "queued" {
		t.Fatalf("submission: %d %v %v", code, j, req)
	}
	id := j["id"].(string)
	if code, v := post(t, base, manager, req); code != 200 || v["id"] != id {
		t.Fatalf("duplicate: %d %v", code, v)
	}
	handler := s.Alignment.WorkerHandler("test")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/claim", nil))
	if w.Code != 401 {
		t.Fatalf("anonymous claim: %d", w.Code)
	}
	lease := ""
	call := func(method, path, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer test")
		r.Header.Set("X-Lease", lease)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d want %d", path, w.Code, want)
		}
		return w.Body.Bytes()
	}
	claim := func() {
		var task map[string]string
		if err := json.Unmarshal(call("POST", "/claim", "", 200), &task); err != nil || task["id"] != id {
			t.Fatalf("claim: %v %v", err, task)
		}
		lease = task["lease"]
	}
	claim()
	path := "/jobs/" + id
	if !bytes.Contains(call("GET", path+"/input", "", 200), []byte("morning sun")) {
		t.Fatal("missing text")
	}
	if !bytes.Equal(call("GET", path+"/tracks/0", "", 200), audio) {
		t.Fatal("wrong audio")
	}
	call("POST", path+"/heartbeat", `{"stage":"speech","percent":24}`, 204)
	call("POST", path+"/publish", `{"cues":[[0,0,500,99],[1,300,800,99]]}`, 422)
	const publish = `{"cues":[[0,0,500,99],[3,1700,2200,96]]}`
	call("POST", path+"/publish", publish, 204)
	call("POST", path+"/publish", publish, 409)
	result := base + "/" + id + "/result"
	if c, m := get(t, result, reader); c != 200 || m["next"] != float64(1) || len(m["cues"].([]any)) != 1 {
		t.Fatalf("result %d %v", c, m)
	}
	if c, m := get(t, result+"?offset=1", reader); c != 200 || m["next"] != float64(0) || m["cues"].([]any)[0].(map[string]any)["href"] != "OEBPS/ch2.xhtml" {
		t.Fatalf("second page %d %v", c, m)
	}
	if c, _ := get(t, result+"?offset=2", reader); c != 400 {
		t.Fatalf("invalid offset: %d", c)
	}
	if c, _ := get(t, result, other); c != 404 {
		t.Fatalf("foreign result %d", c)
	}
	req["language"] = "fr"
	code, j = post(t, base, manager, req)
	if code != 200 {
		t.Fatal(code, j)
	}
	id = j["id"].(string)
	claim()
	if c, _ := requestJSON(t, "DELETE", base+"/"+id, manager, nil); c != 204 {
		t.Fatalf("cancel: %d", c)
	}
	call("POST", "/jobs/"+id+"/publish", publish, 409)

	var revision atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer abs-key" {
			t.Error("wrong request to Audiobookshelf")
			w.WriteHeader(403)
			return
		}
		switch r.URL.Path {
		case "/api/me":
			fmt.Fprint(w, `{"id":"owner"}`)
		case "/api/items/recording":
			fmt.Fprintf(w, `{"id":"recording","updatedAt":%d,"media":{"audioFiles":[{"index":2,"ino":"12","duration":4,"metadata":{"size":3}},{"exclude":true},{"index":1,"ino":"11","duration":2,"metadata":{"size":3}}]}}`, revision.Load())
		case "/api/items/recording/file/11":
			fmt.Fprint(w, "one")
		case "/api/items/recording/file/12":
			fmt.Fprint(w, "two")
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	cfg := config.AudiobookshelfConfig{Enabled: true, BaseURL: upstream.URL, Account: "alice", APIKey: "abs-key"}
	s.Alignment.ABS = audiobookshelf.NewService(s.St, cfg, config.SpeechToTextConfig{})
	ctx := t.Context()
	work := storetest.MkWork(t, s.St, store.User{ID: user}, "linked-abs", "linked-sha")
	b, err := s.St.CatalogBookByID(ctx, user, book)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.St.CreateAudiobookLink(ctx, user, store.AudiobookLink{PeerIdentity: audiobookshelf.PeerIdentity(upstream.URL, "owner"), ItemID: "recording", WorkID: work.ID, BookID: book, EditionSHA: b.ContentSHA256, Source: "manual", State: store.AudiobookLinkActive}); err != nil {
		t.Fatal(err)
	}
	code, v = get(t, base+"?source=audiobookshelf", reader)
	if code != 200 || len(v["sources"].([]any)) != 1 {
		t.Fatal(code, v)
	}
	req = v["sources"].([]any)[0].(map[string]any)
	if req["duration_ms"] != float64(6000) {
		t.Fatal(req)
	}
	req["language"] = "fr"
	code, j = post(t, base, manager, req)
	if code != 200 {
		t.Fatal(code, j)
	}
	id = j["id"].(string)
	claim()
	path = "/jobs/" + id
	if string(call("GET", path+"/tracks/0", "", 200)) != "one" || string(call("GET", path+"/tracks/1", "", 200)) != "two" {
		t.Fatal("incorrect track order")
	}
	revision.Add(1)
	call("POST", path+"/publish", publish, 409)
	if c, _ := post(t, base, manager, req); c != 409 {
		t.Fatalf("submitted stale revision: %d", c)
	}

	// A revoked grant hides the book, so cancelling a preparation through
	// it is a 404 even for the account that owns the job.
	folders, err := s.St.ListUserFolders(ctx, user, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	granted := make([]string, 0, len(folders))
	for _, f := range folders {
		granted = append(granted, f.ID)
	}
	if err := s.St.ReplaceUserFolders(ctx, user, nil); err != nil {
		t.Fatal(err)
	}
	if c, _ := requestJSON(t, "DELETE", base+"/"+id, manager, nil); c != 404 {
		t.Fatalf("cancel without a grant: %d", c)
	}
	if err := s.St.ReplaceUserFolders(ctx, user, granted); err != nil {
		t.Fatal(err)
	}
}
