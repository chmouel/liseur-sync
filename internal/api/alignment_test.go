package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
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
	windows := false
	call := func(method, path, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer test")
		r.Header.Set("X-Lease", lease)
		if windows {
			r.Header.Set("X-Alignment-Windows", "1")
		}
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

	// A window worker cannot download whole tracks or publish a nearby guess.
	handler = (&alignment.Service{St: s.St, Files: s.Alignment.Files}).WorkerHandler("test")
	req["mode"] = "window"
	req["audio_ms"] = 45000
	if c, _ := post(t, base, reader, req); c != 403 {
		t.Fatalf("read-only window %d", c)
	}
	code, j = post(t, base, manager, req)
	if code != 200 || j["mode"] != "window" {
		t.Fatal(code, j)
	}
	id = j["id"].(string)
	call("POST", "/claim", "", 204)
	windows = true
	claim()
	path = "/jobs/" + id
	call("GET", path+"/tracks/0", "", 404)
	var clips []struct {
		Start    int64 `json:"start_ms"`
		Duration int64 `json:"duration_ms"`
		Data     []byte
	}
	if err = json.Unmarshal(call("GET", path+"/clip?center=45000", "", 200), &clips); err != nil || len(clips) != 1 || clips[0].Start != 30000 || clips[0].Duration != 30000 || len(clips[0].Data) >= len(audio) {
		t.Fatal(err, len(clips))
	}
	call("POST", path+"/publish", publish, 422)
	call("POST", path+"/publish", `{"cues":[[1,44000,46000,98]]}`, 204)
	if c, d := get(t, base+"?source=native", reader); c != 200 || d["sources"].([]any)[0].(map[string]any)["match"] == nil {
		t.Fatal(c, d)
	}
	delete(req, "audio_ms")
	req["locator"] = map[string]any{"href": "OEBPS/ch1.xhtml", "text": map[string]string{"highlight": "By noon the travelers"}}
	if c, d := post(t, base, manager, req); c != 200 || d["stage"] != "cached" {
		t.Fatal(c, d)
	}
	locate := url + "/v1/books/" + book + "/audio/locate"
	if c, d := post(t, locate, reader, map[string]any{"audio_time": 45}); c != 200 || d["stt_matched"] != true {
		t.Fatal(c, d)
	}
	if c, d := post(t, locate, reader, map[string]any{"locator": map[string]any{"href": "OEBPS/ch1.xhtml", "locations": map[string]float64{"progression": .5}}}); c != 200 || d["audio_time"] != float64(44) {
		t.Fatal(c, d)
	}
	delete(req, "locator")
	activityURL := url + "/v1/books/" + book + "/audio/activity"
	signal := map[string]any{"recording_id": req["recording_id"], "source_revision": req["source_revision"], "audio_ms": 45001}
	if c, _ := post(t, activityURL, other, signal); c != 404 {
		t.Fatalf("foreign activity %d", c)
	}
	if c, _ := post(t, activityURL, reader, signal); c != 204 {
		t.Fatalf("activity %d", c)
	}
	if c, d := post(t, base, manager, req); c != 200 || d["stage"] != "cached" {
		t.Fatal(c, d)
	}
	signal["audio_ms"] = 51000
	time.Sleep(2 * time.Millisecond)
	if c, _ := post(t, activityURL, reader, signal); c != 204 {
		t.Fatalf("activity %d", c)
	}
	// Automatic windows wait for a worker that can align an excerpt: with
	// none seen, a due activity queues nothing and keeps its due time.
	scheduler := &alignment.Service{St: s.St, Files: s.Alignment.Files}
	if err := scheduler.Schedule(t.Context(), time.Now().Add(91*time.Second)); err != nil {
		t.Fatal(err)
	}
	if jobs, err := s.St.AlignmentQueue().Active(t.Context()); err != nil || len(jobs) != 0 {
		t.Fatalf("scheduled without a window worker: %v %v", jobs, err)
	}
	if due, err := s.St.AlignmentQueue().Due(t.Context(), time.Now().Add(10*time.Minute)); err != nil || len(due) != 1 {
		t.Fatalf("due activity lost: %v %v", due, err)
	}
	windowWorker := scheduler.WorkerHandler("test")
	mark := httptest.NewRequest("POST", "/claim", nil)
	mark.Header.Set("Authorization", "Bearer test")
	mark.Header.Set("X-Alignment-Windows", "1")
	windowWorker.ServeHTTP(httptest.NewRecorder(), mark)
	if !scheduler.WindowOnline() {
		t.Fatal("window worker not registered")
	}
	now := time.Now()
	for _, after := range []time.Duration{80 * time.Second, 91 * time.Second, 10 * time.Minute} {
		if err := scheduler.Schedule(t.Context(), now.Add(after)); err != nil {
			t.Fatal(err)
		}
		jobs, err := s.St.AlignmentQueue().Active(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if after < 90*time.Second {
			if len(jobs) != 0 {
				t.Fatal("scheduled too early")
			}
			continue
		}
		if after > 2*time.Minute {
			if len(jobs) != 0 {
				t.Fatal("repeated inactive job")
			}
			continue
		}
		if len(jobs) != 1 || jobs[0].Spec.Window == nil || jobs[0].Spec.Window.Center != 51000 || !jobs[0].Spec.Window.Automatic {
			t.Fatal(jobs)
		}
		if err = s.St.AlignmentQueue().Cancel(t.Context(), jobs[0].ID, user); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	work := storetest.MkWork(t, s.St, store.User{ID: user}, "linked-abs", "linked-sha")
	b, err := s.St.CatalogBookByID(ctx, user, book)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.St.CreateAudiobookLink(ctx, user, store.AudiobookLink{PeerIdentity: audiobookshelf.PeerIdentity("https://abs.example", "owner"), ItemID: "recording", WorkID: work.ID, BookID: book, EditionSHA: b.ContentSHA256, Source: "manual", State: store.AudiobookLinkActive}); err != nil {
		t.Fatal(err)
	}
	code, v = get(t, base+"?source=audiobookshelf", reader)
	if code != 200 || len(v["sources"].([]any)) != 0 {
		t.Fatalf("Audiobookshelf should have no preparation sources: %d %v", code, v)
	}
	for _, mode := range []string{"full", "window"} {
		body := map[string]any{"source": "audiobookshelf", "mode": mode, "recording_id": "recording", "language": "fr"}
		if c, _ := post(t, base, manager, body); c != 404 {
			t.Fatalf("Audiobookshelf %s preparation: got %d", mode, c)
		}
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
