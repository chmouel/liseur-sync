//go:build unix

package webui_test

// A book's audiobook outside the reader (ADR-0058): the mark in the
// library, the player on the details page, and the form that adds one.
// The transfer itself is the API's and is tested there.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/webui"
	"github.com/klauspost/compress/zstd"
)

// seedAudiobook pairs bookID with an audiobook in a second folder only
// alice holds, without an .m4b on disk: the folder is never scanned, so
// nothing marks it missing. mapped decides whether the link lines up.
func seedAudiobook(t *testing.T, f *booksFixture, bookID string, mapped bool) {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC()
	root := filepath.Join(t.TempDir(), "audio")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := f.st.CreateFolder(ctx, store.Folder{
		ID: "folder-audio", Name: "Audio", RootPath: root,
		Kind: store.FolderPlain, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.AssignUserFolder(ctx, "u1", "folder-audio"); err != nil {
		t.Fatal(err)
	}
	chapters, _ := json.Marshal([]map[string]any{
		{"title": "Track 01", "start": 0, "end": 30},
		{"title": "Closing", "start": 30, "end": 60},
	})
	if _, err := f.st.ReconcileFolderAudiobooks(ctx, "folder-audio", []store.ObservedAudiobook{{
		RelativePath: "moby.m4b", SizeBytes: 10, MTime: now,
		ContentSHA256: strings.Repeat("a", 64), Title: "Moby Audio", DurationSeconds: 60,
		NarratorsJSON: []byte(`["Nell Narrator"]`), ChaptersJSON: chapters,
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	known, err := f.st.AudiobooksInFolder(ctx, "folder-audio")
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
	link := store.BookAudiobook{
		BookID: bookID, AudiobookID: ab.ID,
		EditionSHA: book.ContentSHA256, AudiobookSHA: ab.ContentSHA256,
		Source: "filename", State: store.BookAudiobookUnmapped,
		MappingKey: audiomap.CatalogMappingKey(book, ab),
	}
	if mapped {
		link.State = store.BookAudiobookActive
		link.MappingJSON, _ = json.Marshal(audiomap.Mapping{
			Duration: 60,
			Segments: []audiomap.Segment{{Label: "Track 01", Title: "Loomings", AudioEnd: 60, BookEnd: 1}},
		})
	}
	if err := f.st.UpsertBookAudiobook(ctx, link, now); err != nil {
		t.Fatal(err)
	}
}

func TestBookPageOffersAudiobookFormOnlyWhereAllowed(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))
	page := "/ui/books/" + bookID

	if _, body := f.get(t, page, f.cookie); strings.Contains(body, "data-audiobook-upload") {
		t.Fatal("a folder that never asked for uploads offered the audiobook form")
	}
	allowUploads(t, f)
	if _, body := f.get(t, page, f.cookie); !strings.Contains(body, "data-audiobook-upload") {
		t.Fatal("a folder that accepts uploads did not offer the audiobook form")
	}
	seedAudiobook(t, f, bookID, true)
	if _, body := f.get(t, page, f.cookie); strings.Contains(body, "data-audiobook-upload") {
		t.Fatal("a book that already has an audiobook offered the form")
	}
}

func TestPlayableAudiobookShowsInLibraryAndOnItsPage(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))
	silentID := f.addBook(t, "quiet", []byte(strings.Repeat("quiet-epub", 50)))
	seedAudiobook(t, f, bookID, true)

	_, body := f.get(t, "/ui/books/"+bookID, f.cookie)
	for _, want := range []string{
		`id="listen"`, `data-book-audio="` + bookID + `"`, "Nell Narrator", "Closing", "listen-btn",
		// A numbered track is named after the book chapter it was paired with.
		"0:00 · Loomings",
		`class="reader-audio-bar reader-audio-inline"`, `books/` + bookID + `/audio"></audio>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("details page lacks %q", want)
		}
	}
	// The reader's player, without what needs the text on screen.
	for _, reader := range []string{`id="reader-audio-follow"`, `id="reader-audio-to-audio"`, "data-audio-dock", "data-audio-handle"} {
		if strings.Contains(body, reader) {
			t.Errorf("details page player has the reader-only %q", reader)
		}
	}
	if _, body := f.get(t, "/ui/books/"+silentID, f.cookie); strings.Contains(body, `id="listen"`) {
		t.Error("a book with no audiobook has a listen section")
	}

	if _, body := f.get(t, "/ui/library", f.cookie); !strings.Contains(body, "audio-badge") {
		t.Error("library shows no audiobook badge")
	}
	_, body = f.get(t, "/ui/library?filter=audio", f.cookie)
	if !strings.Contains(body, "books/"+bookID) || strings.Contains(body, "books/"+silentID) {
		t.Error("the audiobooks filter did not list exactly the book with one")
	}

	// bob reads the same book but holds no grant on the audiobook's folder.
	bob := f.login(t, "bob")
	if _, body := f.get(t, "/ui/library", bob); strings.Contains(body, "audio-badge") {
		t.Error("an audiobook in an ungranted folder was badged")
	}
	if _, body := f.get(t, "/ui/books/"+bookID, bob); strings.Contains(body, `id="listen"`) {
		t.Error("an audiobook in an ungranted folder reached the details page")
	}
}

func TestUnmappedAudiobookIsNamedButNotPlayed(t *testing.T) {
	f := newBooksFixture(t)
	bookID := f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))
	seedAudiobook(t, f, bookID, false)

	_, body := f.get(t, "/ui/books/"+bookID, f.cookie)
	if !strings.Contains(body, "could not be") || strings.Contains(body, "<audio") {
		t.Error("an unmapped audiobook should be explained, not played")
	}
	if _, body := f.get(t, "/ui/library", f.cookie); strings.Contains(body, "audio-badge") {
		t.Error("an unmapped audiobook was badged as playable")
	}
}

func TestAudiobookUploadRefusesAPostWithoutTheFormToken(t *testing.T) {
	f := newBooksFixture(t)
	allowUploads(t, f)
	bookID := f.addBook(t, "moby", []byte(strings.Repeat("web-epub", 50)))

	req, _ := http.NewRequest(http.MethodPost,
		f.ts.URL+"/ui/books/"+bookID+"/audiobook?csrf=forged", strings.NewReader("x"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	req.AddCookie(f.cookie)
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusSeeOther || !strings.Contains(loc, "problem=") {
		t.Fatalf("forged post: %d %q", resp.StatusCode, loc)
	}
	if back, err := req.URL.Parse(loc); err != nil || back.Path != "/ui/books/"+bookID {
		t.Fatalf("redirect %q does not lead back to the book's page", loc)
	}
	if entries, _ := os.ReadDir(f.root); len(entries) != 1 {
		t.Fatalf("a forged post wrote into the folder: %v", entries)
	}
}

func TestBookAudioMapsAudioTimeToTheBook(t *testing.T) {
	runNodeTests(t, "bookaudio.test.mjs")
}

// The audiobooks shelf pages over playable books only, so a pile has to
// stand where its playable volume is, not where its newest one is.
func TestAudiobooksShelfKeepsASeriesWithOnePlayableVolume(t *testing.T) {
	f := newBooksFixture(t)
	now := time.Now().UTC()
	one := observeSeriesBook(t, f, "one.epub", "Volume One", "The Run", 1, now)
	_ = observeSeriesBook(t, f, "two.epub", "Volume Two", "The Run", 2, now.Add(time.Second))
	seedAudiobook(t, f, one, true)

	_, page := f.get(t, "/ui/library?folder="+f.folder+"&filter=audio", f.cookie)
	if body := grid(page); strings.Count(body, `class="bookcard seriescard"`) != 1 {
		t.Fatalf("the audiobooks shelf lost the series with a playable volume:\n%s", body)
	}
}

func TestBookTranscriptUpload(t *testing.T) {
	f := newBooksFixture(t)
	id := f.addBook(t, "moby", browserTestEPUB(t))
	seedAudiobook(t, f, id, false)
	allowUploads(t, f)
	ctx := t.Context()
	link, _, err := f.st.BookAudiobookByBookID(ctx, "u1", id)
	if err != nil {
		t.Fatal(err)
	}
	csrf := csrfOnLibrary(t, f)
	target := "local"
	filename := "book.transcribe"
	var encoder *zstd.Encoder
	upload := func(hash, quote string, omit ...string) string {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		file, err := writer.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		data := fmt.Sprintf(`{"format":"liseur-transcribe","version":1,"epub_sha256":%q,"audio_sha256":%q,"duration_ms":60000,"alignment":{"passages":1}}
{"start_ms":0,"end_ms":60000,"passages":[{"href":"OEBPS/pagetitre.xhtml","start_offset":0,"end_offset":12,"text":%q,"start_ms":10000,"end_ms":20000,"match":1}]}
`, link.EditionSHA, hash, quote)
		for _, field := range omit {
			data = strings.Replace(data, field, "", 1)
		}
		payload := []byte(data)
		if encoder != nil {
			payload = encoder.EncodeAll(payload, nil)
		}
		if _, err := file.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest(http.MethodPost, f.ts.URL+"/ui/books/"+id+"/transcript?provider="+target+"&csrf="+csrf, &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.AddCookie(f.cookie)
		resp, err := noRedirectClient().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.Header.Get("Location")
	}
	if loc := upload(link.AudiobookSHA, "A title page"); loc != "" {
		t.Fatal("read-only audio folder accepted transcript", loc)
	}
	if err := f.st.SetFolderUploads(ctx, "folder-audio", true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if loc := upload(strings.Repeat("b", 64), "A title page"); !strings.Contains(loc, "problem=") {
		t.Fatal(loc)
	}
	for _, field := range []string{`"start_ms":0,`, `"start_offset":0,`, `"start_ms":10000,`} {
		if loc := upload(link.AudiobookSHA, "A title page", field); !strings.Contains(loc, "problem=") {
			t.Fatalf("accepted transcript without %s: %s", field, loc)
		}
	}
	if loc := upload(link.AudiobookSHA, "Wrong quote!"); !strings.Contains(loc, "problem=") {
		t.Fatal(loc)
	}
	if loc := upload(link.AudiobookSHA, "A title page"); !strings.Contains(loc, "notice=") {
		t.Fatal(loc)
	}
	link, _, err = f.st.BookAudiobookByBookID(ctx, "u1", id)
	var m audiomap.Mapping
	if err != nil || link.State != store.BookAudiobookActive || json.Unmarshal(link.MappingJSON, &m) != nil || !m.Transcribed {
		t.Fatal(err, link.State)
	}
	p, seg, ok := m.ToBook(15)
	at, back := m.ToAudio(p)
	if !ok || !back || seg.Quote != "A title page" || at != 15 {
		t.Fatal(p, seg, at)
	}
	if _, _, ok = m.ToBook(20); ok {
		t.Fatal("mapped past end of passage")
	}
	_, page := f.get(t, "/ui/books/"+id, f.cookie)
	if !strings.Contains(page, "Transcript attached") || !strings.Contains(page, "1 synced passage") || !strings.Contains(page, "Replace transcript") || !strings.Contains(page, `id="listen"`) {
		t.Fatal("missing player or transcript form")
	}

	if !strings.Contains(page, `accept=".transcribe,.zst"`) {
		t.Fatal("compressed transcripts missing from file picker")
	}
	filename = "book.transcribe.zst"
	if loc := upload(link.AudiobookSHA, "A title page"); !strings.Contains(loc, "problem=") {
		t.Fatal("accepted uncompressed data as zstd", loc)
	}
	encoder, err = zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := encoder.Close(); err != nil {
			t.Error(err)
		}
	}()
	if loc := upload(link.AudiobookSHA, "Wrong quote!"); !strings.Contains(loc, "problem=") {
		t.Fatal("accepted mismatched compressed transcript", loc)
	}
	if loc := upload(link.AudiobookSHA, "A title page"); !strings.Contains(loc, "notice=") {
		t.Fatal("compressed replacement failed", loc)
	}

	filename = "book.zst"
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
	f.ui.Cfg.Audiobookshelf.Enabled = true
	f.ui.Cfg.Audiobookshelf.Account = "alice"
	f.ui.Audiobookshelf = transcriptShelf{link: links[0]}
	target = "audiobookshelf&generation=stale"
	if loc := upload(link.AudiobookSHA, "A title page"); !strings.Contains(loc, "problem=") {
		t.Fatal(loc)
	}
	target = "audiobookshelf&generation=" + links[0].Generation
	if loc := upload(link.AudiobookSHA, "A title page"); !strings.Contains(loc, "notice=") {
		t.Fatal(loc)
	}
	links, err = f.st.AudiobookLinks(ctx, "u1", "peer")
	var remote audiobookshelf.Mapping
	if err != nil || len(links) != 1 || links[0].State != store.AudiobookLinkActive || json.Unmarshal(links[0].Mapping, &remote) != nil || !remote.Transcribed {
		t.Fatal("missing account mapping", err)
	}
	if got, ok := remote.ToAudio(p); !ok || got != 15 {
		t.Fatal(got)
	}
}

type transcriptShelf struct {
	webui.Audiobookshelf
	link store.AudiobookLink
}

func (s transcriptShelf) BookView(context.Context, string, string) (*audiobookshelf.ItemView, error) {
	return &audiobookshelf.ItemView{Item: audiobookshelf.Item{ID: s.link.ItemID, Duration: 60}, Link: &s.link}, nil
}

func TestUnalignedRecordingPlaysOnlyOnBookPage(t *testing.T) {
	f := newBooksFixture(t)
	dir := filepath.Join(f.root, "novel")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 384)
	copy(frame, []byte{0xff, 0xfb, 0x94, 0x00})
	for _, name := range []string{"Part 10.mp3", "Part 2.mp3"} {
		if err := os.WriteFile(filepath.Join(dir, name), bytes.Repeat(frame, 100), 0600); err != nil {
			t.Fatal(err)
		}
	}
	id := f.addBook(t, "novel", browserTestEPUB(t))
	page := "/ui/books/" + id
	_, body := f.get(t, page, f.cookie)
	if !strings.Contains(body, `data-preview="true"`) || !strings.Contains(body, `data-split="true"`) ||
		!strings.Contains(body, "Part 2") || strings.Index(body, "Part 2") >= strings.Index(body, "Part 10") {
		t.Fatal("missing or unordered preview")
	}
	if resp, _ := f.get(t, page+"/audio?track=1", f.cookie); resp.StatusCode != 200 {
		t.Fatalf("track: %d", resp.StatusCode)
	}
	if resp, _ := f.get(t, page+"/audio?track=1", nil); resp.StatusCode == 200 {
		t.Fatal("anonymous track access")
	}
	if ids, err := f.st.PlayableAudiobookBookIDs(t.Context(), "u1", []string{id}, false); err != nil || ids[id] {
		t.Fatalf("unmapped recording offered for syncing: %v %v", ids, err)
	}
}
