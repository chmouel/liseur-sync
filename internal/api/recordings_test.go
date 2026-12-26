package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/store"
)

func recordingRequest(t *testing.T, url, token string, status int) []byte {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if strings.Contains(url, "/tracks/") || strings.Contains(url, "/stream/") {
		req.Header.Set("Range", "bytes=1-3")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != status {
		t.Fatalf("status %d, want %d: %.200s %v", res.StatusCode, status, body, err)
	}
	return body
}

func TestRecordingSnapshot(t *testing.T) {
	f := newFolderFixture(t)
	ctx := t.Context()
	audio := buildSliceableTestM4B("Story", "Writer")
	if err := os.WriteFile(filepath.Join(f.root, "Story.m4b"), audio, 0600); err != nil {
		t.Fatal(err)
	}
	data := buildTestAudioEPUB(t, "Story", "Writer", "<html><body><p>Go.</p><p>Go.</p></body></html>", "<html><body>End.</body></html>")
	id, sha := f.writeBook(t, "Story.epub", data)
	link, ab, err := f.st.BookAudiobookByBookID(ctx, f.user.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := epub.OpenPublication(ctx, bytes.NewReader(data), int64(len(data)), epub.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	defer pub.Close()
	transcript := fmt.Sprintf(`{"format":"liseur-narrate","version":1,"epub_sha256":%q,"audio_sha256":%q,"duration_ms":120000,"alignment":{"passages":1}}
{"start_ms":0,"end_ms":120000,"passages":[{"href":"OEBPS/ch1.xhtml","start_offset":4,"end_offset":7,"text":"Go.","start_ms":21000,"end_ms":22000,"match":1,"words":[[4,7,21000,21700]]}]}`, sha, ab.ContentSHA256)
	read := func(data string) (audiomap.Mapping, error) {
		return audiomap.ReadTranscript(ctx, strings.NewReader(data), pub, sha, ab.ContentSHA256, 120)
	}
	if _, err := read(strings.ReplaceAll(transcript, "21700", "24000")); err == nil {
		t.Fatal("word outside passage")
	}
	mapping, err := read(transcript)
	if err != nil {
		t.Fatal(err)
	}
	// A 49 ms difference per file exceeds one second over a long recording.
	var chapters []string
	var durations []float64
	for i := range 60 {
		chapters = append(chapters, fmt.Sprintf(`{"start_ms":%d}`, i*2000))
		durations = append(durations, 2.049)
	}
	split := strings.Replace(transcript, `"alignment":`, `"chapters":[`+strings.Join(chapters, ",")+`],"alignment":`, 1)
	aligned, err := audiomap.ReadTranscript(ctx, strings.NewReader(split), pub, sha, ab.ContentSHA256, 122.94, durations...)
	if err != nil || aligned.Duration != 120 || len(aligned.TrackStarts) != 60 || aligned.TrackStarts[59] != 118000 {
		t.Fatal(aligned.Duration, err)
	}
	durations[59] += 2
	if _, err := audiomap.ReadTranscript(ctx, strings.NewReader(split), pub, sha, ab.ContentSHA256, 124.94, durations...); err == nil {
		t.Fatal("wrong last track accepted")
	}
	raw, _ := json.Marshal(mapping)
	base := f.ts.URL + "/v1/books/" + id + "/audio/recordings"
	snapshot := func() string {
		_, out := get(t, base, f.token)
		if out["edition_sha256"] != sha {
			t.Fatal(out)
		}
		rec := out["recordings"].([]any)[0].(map[string]any)
		if rec["size_bytes"] != float64(len(audio)) {
			t.Fatal(rec)
		}
		return base + "/local/" + rec["snapshot"].(string)
	}
	old := snapshot()
	recordingRequest(t, old+"/map", f.token, 404)
	if err := f.st.SetBookAudiobookTranscript(ctx, f.user.ID, true, link, raw, time.Now()); err != nil {
		t.Fatal(err)
	}
	recordingRequest(t, old+"/tracks/0", f.token, 404)
	current := snapshot()
	var cues []recordingCue
	if err := json.Unmarshal(recordingRequest(t, current+"/map", f.token, 200), &cues); err != nil || len(cues) != 1 || cues[0].Start != 4 || cues[0].Words[0][3] != 21700 {
		t.Fatal(cues, err)
	}
	checkReaderPassage(t, recordingRequest(t, f.ts.URL+"/v1/books/"+id+"/audio/info", f.token, 200))
	if got := recordingRequest(t, current+"/tracks/0", f.token, 206); !bytes.Equal(got, audio[1:4]) {
		t.Fatal(got)
	}
	if err := f.st.UnassignUserFolder(ctx, f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	recordingRequest(t, current+"/map", f.token, 404)
	recordingRequest(t, current+"/tracks/0", f.token, 404)
}

func checkReaderPassage(t *testing.T, data []byte) {
	t.Helper()
	var info struct{ Mapping audiomap.Mapping }
	if err := json.Unmarshal(data, &info); err != nil || len(info.Mapping.Segments) != 1 {
		t.Fatalf("reader mapping: %s %v", data, err)
	}
	seg := info.Mapping.Segments[0]
	if seg.Quote != "Go." || seg.AudioEnd <= seg.AudioStart || seg.Href == "" ||
		seg.Words != nil || seg.StartOffset != 0 || seg.EndOffset != 0 {
		t.Fatalf("unexpected reader passage: %+v", seg)
	}
}

func TestRecordingMillisecondBounds(t *testing.T) {
	m := audiomap.Mapping{
		Resources: []audiomap.Resource{{Href: "a", End: 1}},
		Segments:  []audiomap.Segment{{Href: "a", Quote: "a", EndOffset: 1, AudioStart: 100, AudioEnd: 100.0004}},
	}
	if verifiedCues(m, 100000) != nil {
		t.Fatal("empty interval after rounding")
	}
	m.Segments[0].AudioEnd = 100.001
	if verifiedCues(m, 100000) != nil || len(verifiedCues(m, 100001)) != 1 {
		t.Fatal("recording duration is the last allowed boundary")
	}
}

type countingPlaybackStore struct {
	store.Store
	reads atomic.Int32
}

func (s *countingPlaybackStore) AudiobookLinkByItem(ctx context.Context, userID, peer, itemID string) (store.AudiobookLink, error) {
	s.reads.Add(1)
	return s.Store.AudiobookLinkByItem(ctx, userID, peer, itemID)
}

func TestShelfRecordingRangesAndIsolation(t *testing.T) {
	f := newFolderFixture(t)
	id, _ := f.writeBook(t, "book.epub", chapterEPUB(t))
	var changed atomic.Bool
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("wrong credentials")
		}
		switch r.URL.Path {
		case "/api/me":
			fmt.Fprint(w, `{"id":"listener"}`)
		case "/api/items/audio":
			ino := "42"
			if changed.Load() {
				ino = "43"
			}
			fmt.Fprintf(w, `{"id":"audio","mediaType":"book","media":{"duration":60,"chapters":[{"start":0,"end":30},{"start":30,"end":60}],"metadata":{"title":"Story"},"audioFiles":[{"index":2,"ino":"2","duration":40,"metadata":{"size":20}},{"exclude":true,"metadata":{"size":50}},{"index":1,"ino":%q,"duration":20,"metadata":{"path":"/private/story.mp3","size":10}}]}}`, ino)
		case "/api/items/audio/file/42/download":
			if r.Header.Get("Range") == "" {
				fmt.Fprint(w, "0abc456789")
				return
			}
			if r.Header.Get("Range") != "bytes=1-3" {
				t.Error("lost range")
			}
			w.Header().Set("Content-Range", "bytes 1-3/10")
			w.Header().Set("Content-Disposition", "attachment; filename=hidden")
			w.WriteHeader(206)
			fmt.Fprint(w, "abc")
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer peer.Close()
	tracked := &countingPlaybackStore{Store: f.st}
	service := audiobookshelf.NewService(tracked, config.AudiobookshelfConfig{Enabled: true, BaseURL: peer.URL, APIKey: "fixture", Account: f.user.Name})
	f.srv.Audiobookshelf = &audiobookshelf.Runner{Service: service}
	ctx := t.Context()
	if err := service.Link(ctx, f.user.ID, "audio", id); err != nil {
		t.Fatal(err)
	}
	book := f.ts.URL + "/v1/books/" + id
	// The catalog includes links awaiting a transcript. It never needs a live peer.
	if code, card := getJSON(t, book, f.token); code != 200 || card["has_audiobook"] != true {
		t.Fatalf("unmapped link: %d %v", code, card)
	}
	if code, card := getJSON(t, book, f.mintToken(t, f.other.ID, store.ScopeLibraryRead)); code != 200 || card["has_audiobook"] != false {
		t.Fatalf("other reader: %d %v", code, card)
	}
	infoURL := book + "/audio/info?source=audiobookshelf"
	checkHint := func(token string, want bool) {
		t.Helper()
		code, out := post(t, book+"/resolve", token, map[string]any{})
		if (code != 200 && code != 201) || (out["has_audiobookshelf"] == true) != want || out["has_audio"] == true {
			t.Fatalf("resolve before playback: %d %v", code, out)
		}
	}
	checkHint(f.token, false)
	recordingRequest(t, infoURL, f.token, 404)
	row, err := service.BookView(ctx, f.user.ID, id)
	if err != nil || row == nil {
		t.Fatal(err)
	}
	base := book + "/audio/recordings"
	discover := func() listedRecording {
		t.Helper()
		body := recordingRequest(t, base, f.token, 200)
		var list struct {
			Edition    string `json:"edition_sha256"`
			Recordings []listedRecording
		}
		if err := json.Unmarshal(body, &list); err != nil || len(list.Recordings) != 1 || strings.Contains(string(body), "private") {
			t.Fatalf("%s %v", body, err)
		}
		if list.Edition != row.Link.EditionSHA || list.Recordings[0].Source != "audiobookshelf" {
			t.Fatal("discovery changed the edition or source")
		}
		return list.Recordings[0]
	}
	checkDownload := func(before, after listedRecording) {
		t.Helper()
		if after.Revision != before.Revision || after.Duration != before.Duration || !slices.Equal(after.Starts, before.Starts) {
			t.Fatal("transcript edit would offer the same audio as a new download")
		}
		if after.Snapshot == before.Snapshot {
			t.Fatal("transcript edit kept the old snapshot")
		}
	}
	// Reproduce the identifiers issued before the upgrade. The fixture
	// assigns a fresh peer address and link generation on every run.
	link := *row.Link
	fields := []string{f.user.ID, link.PeerIdentity, link.Generation, row.Item.ID, link.MappingKey, row.Item.RecordingRevision()}
	revision := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
	payload := fmt.Sprintf(`[1,%q,{"source":"audiobookshelf","title":"Story","revision":%q,"snapshot":"","duration_ms":60000,"track_starts":[0,20000],"chapter_starts":[0,30000],"normalization":0}]`+"\n", link.EditionSHA, revision)
	snapshot := fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
	before := discover()
	if before.Revision != revision || before.Snapshot != snapshot {
		t.Fatalf("download changed on upgrade: revision %s, snapshot %s", before.Revision, before.Snapshot)
	}
	changed.Store(true)
	if discover().Revision == before.Revision {
		t.Fatal("replaced audio file kept the same revision")
	}
	changed.Store(false)
	link.State = store.AudiobookLinkActive
	mapping := audiomap.Mapping{
		Duration: 60, TrackStarts: []int64{0, 20000}, Normalization: 1, Transcribed: true,
		RecordingRevision: row.Item.RecordingRevision(),
		Resources:         []audiomap.Resource{{Href: "a.xhtml", End: 1}},
		Segments:          []audiomap.Segment{{Href: "a.xhtml", Quote: "Go.", EndOffset: 3, Words: [][4]int64{{0, 3, 0, 900}}, AudioEnd: 1, BookEnd: 0.1}},
	}
	link.Mapping, err = json.Marshal(mapping)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.UpdateAudiobookLink(ctx, f.user.ID, link); err != nil {
		t.Fatal(err)
	}
	first := discover()
	checkDownload(before, first)

	// A split transcript can refine the boundaries reported by the peer.
	link, err = f.st.AudiobookLinkByItem(ctx, f.user.ID, link.PeerIdentity, link.ItemID)
	if err != nil {
		t.Fatal(err)
	}
	mapping.TrackStarts[1] = 19970
	link.Mapping, err = json.Marshal(mapping)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.AdjustAudiobookMapping(ctx, f.user.ID, link); err != nil {
		t.Fatal(err)
	}
	tracked.reads.Store(0)
	rec := discover()
	if rec.SizeBytes != 30 {
		t.Fatal(rec.SizeBytes)
	}
	if len(rec.Starts) != 2 || rec.Starts[1] != 19970 || len(rec.Chapters) != 2 || rec.Chapters[1] != 30000 {
		t.Fatal(rec.Starts)
	}
	recordingRequest(t, base+"/audiobookshelf/"+rec.Snapshot+"/map", f.token, 200)
	stream := base + "/audiobookshelf/" + rec.Snapshot + "/tracks/0"
	other := f.mintToken(t, f.other.ID, store.ScopeLibraryRead)
	recordingRequest(t, stream, other, 404)
	if string(recordingRequest(t, stream, f.token, 206)) != "abc" {
		t.Fatal("wrong bytes")
	}
	checkHint(f.token, true)
	checkHint(f.mintToken(t, f.other.ID, store.ScopeLibraryRead, store.ScopeSync), false)
	recordingRequest(t, infoURL, other, 404)
	var info struct {
		Audiobook readerAudiobook
		Mapping   audiomap.Mapping
	}
	raw := recordingRequest(t, infoURL, f.token, 200)
	checkReaderPassage(t, raw)
	if err := json.Unmarshal(raw, &info); err != nil || strings.Contains(string(raw), "private") {
		t.Fatalf("reader metadata: %s %v", raw, err)
	}
	audio := info.Audiobook
	if !audio.Split || audio.Snapshot != rec.Snapshot || len(audio.TrackStarts) != 2 || audio.TrackStarts[1] != 19970 ||
		len(audio.Chapters) != 2 || audio.Chapters[1].Start != 30 || !info.Mapping.Transcribed || len(info.Mapping.Segments) != 1 {
		t.Fatalf("reader lost the recording timeline: %s", raw)
	}
	for _, wantGzip := range []bool{true, false} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, infoURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+f.token)
		if !wantGzip {
			req.Header.Set("Accept-Encoding", "gzip;q=0")
		}
		// The default transport negotiates and decodes gzip unless the caller
		// supplied Accept-Encoding itself.
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(res.Body)
		res.Body.Close()
		if total := res.Header.Get("X-Uncompressed-Content-Length"); total != strconv.Itoa(len(got)) {
			t.Fatalf("declared transcript size %q, read %d bytes", total, len(got))
		}
		if res.Uncompressed != wantGzip {
			t.Fatalf("decoded gzip = %v, want %v", res.Uncompressed, wantGzip)
		}
		if err != nil || !bytes.Equal(got, raw) {
			t.Fatalf("transcript mismatch with gzip=%v: %v", wantGzip, err)
		}
	}
	pin := "?source=audiobookshelf&snapshot=" + audio.Snapshot
	locate := book + "/audio/locate" + pin
	position := map[string]any{"progression": 0.05}
	if code, out := post(t, locate, f.token, position); code != 200 || out["audio_time"] != 0.5 {
		t.Fatalf("seek: %d %v", code, out)
	}
	ticketURL := book + "/audio/ticket" + pin
	if code, _ := post(t, ticketURL, f.token, map[string]any{"locator": "bad"}); code != 400 {
		t.Fatalf("invalid ticket locator: %d", code)
	}
	gap := map[string]any{"locations": map[string]any{"totalProgression": 0.8}}
	if code, out := post(t, ticketURL, f.token, map[string]any{"locator": gap}); code != 200 || out["audio_time"] != nil {
		t.Fatalf("unmapped page should still receive a ticket without a seek: %d %v", code, out["audio_time"])
	}
	page := map[string]any{"href": "a.xhtml", "locations": map[string]any{"totalProgression": 0.05}}
	mintTicket := func(url string) string {
		t.Helper()
		code, ticket := post(t, url, f.token, map[string]any{"locator": page})
		if code != 200 || ticket["audio_time"] != 0.5 {
			t.Fatalf("mint ticket: %d, position %v", code, ticket["audio_time"])
		}
		return f.ts.URL + "/" + ticket["stream_url"].(string)
	}
	play := mintTicket(ticketURL)
	recordingRequest(t, play, "", 400)
	recordingRequest(t, play+"?track=2", "", 400)
	if string(recordingRequest(t, play+"?track=0", "", 206)) != "abc" {
		t.Fatal("wrong bytes through the reader ticket")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, play+"?track=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=1-3")
	req.Header.Set("If-Range", `"old-recording"`)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	full, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 || string(full) != "0abc456789" {
		t.Fatalf("unverifiable If-Range: %d %q %v", resp.StatusCode, full, err)
	}

	for _, target := range []string{ticketURL, locate} {
		if code, _ := post(t, strings.TrimSuffix(target, "&snapshot="+audio.Snapshot), f.token, position); code != 400 {
			t.Fatalf("missing recording snapshot: %d", code)
		}
		stale := strings.Replace(target, audio.Snapshot, strings.Repeat("0", 64), 1)
		if code, _ := post(t, stale, f.token, position); code != 404 {
			t.Fatalf("accepted a different snapshot: %d", code)
		}
	}
	if got := tracked.reads.Load(); got != 1 {
		t.Fatalf("read unchanged transcript %d times, want one", got)
	}
	var cues []recordingCue
	if err := json.Unmarshal(recordingRequest(t, base+"/audiobookshelf/"+rec.Snapshot+"/map", f.token, 200), &cues); err != nil ||
		len(cues) != 1 || len(cues[0].Words) != 1 || cues[0].End != 3 {
		t.Fatalf("web playback changed native timings: %+v %v", cues, err)
	}
	changed.Store(true)
	recordingRequest(t, stream, f.token, 404)
	recordingRequest(t, infoURL, f.token, 404)
	recordingRequest(t, play+"?track=0", "", 404)

	changed.Store(false)
	if err := f.st.UnassignUserFolder(ctx, f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	recordingRequest(t, play+"?track=0", "", 404)
	if err := f.st.AssignUserFolder(ctx, f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	recordingRequest(t, play+"?track=0", "", 206)
	// Even an identical reimport invalidates the old playback URLs.
	for _, edit := range []bool{false, true} {
		current, err := f.st.AudiobookLinkByItem(ctx, f.user.ID, link.PeerIdentity, link.ItemID)
		if err != nil {
			t.Fatal(err)
		}
		if edit {
			current.Mapping = bytes.ReplaceAll(current.Mapping, []byte("Go."), []byte("Up."))
		}
		if err := f.st.AdjustAudiobookMapping(ctx, f.user.ID, current); err != nil {
			t.Fatal(err)
		}
		old := base + "/audiobookshelf/" + rec.Snapshot
		checkExpired := func() {
			t.Helper()
			recordingRequest(t, old+"/tracks/0", f.token, 404)
			recordingRequest(t, old+"/map", f.token, 404)
			recordingRequest(t, play+"?track=0", "", 404)
		}
		checkExpired()
		f.srv.shelfPlayback.Store(nil)
		checkExpired()
		if code, _ := post(t, ticketURL, f.token, map[string]any{}); code != 404 {
			t.Fatalf("accepted stale transcript: %d", code)
		}
		next := discover()
		checkDownload(rec, next)
		rec = next
		ticketURL = book + "/audio/ticket?source=audiobookshelf&snapshot=" + rec.Snapshot
		play = mintTicket(ticketURL)
		recordingRequest(t, play+"?track=0", "", 206)
	}
	if data := recordingRequest(t, infoURL, f.token, 200); !bytes.Contains(data, []byte("Up.")) {
		t.Fatal("reader did not pick up replacement transcript")
	}
}

func TestRecordingSizeRequiresEveryTrack(t *testing.T) {
	rec := recording{
		Starts: []int64{0, 1000},
		local:  []store.CatalogAudiobook{{SizeBytes: 1 << 32}, {SizeBytes: 123}},
	}
	if got := rec.audioSize(); got != 1<<32+123 {
		t.Fatal(got)
	}
	rec.local[1].SizeBytes = 0
	if got := rec.audioSize(); got != 0 {
		t.Fatalf("partial total %d", got)
	}
}
