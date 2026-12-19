package audiobookshelf

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type absFixture struct {
	*fixture
	service        *Service
	mu             sync.Mutex
	progress       *Progress
	sessions       []Session
	openSessionIDs []string
	closedSessions []string
	patches        int
	hideItem       bool
	failPage       int
	bookID         string
	audio          []Chapter
	files          []AudioFile
}

func newABSFixture(t *testing.T, bookTitles, audioTitles []string) *absFixture {
	t.Helper()
	f := &absFixture{fixture: newFixture(t), failPage: -1, audio: evenAudio(audioTitles...)}
	f.bookID = f.book(t, "f-main", "book", "The Book", "An Author")
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		write := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}
		switch r.URL.Path {
		case "/status":
			write(map[string]any{"serverVersion": "test"})
		case "/api/me":
			var ps []Progress
			if f.progress != nil {
				ps = append(ps, *f.progress)
			}
			write(Me{ID: "remote-user", MediaProgress: ps})
		case "/api/libraries":
			fmt.Fprint(w, `{"libraries":[{"id":"l","mediaType":"book"}]}`)
		case "/api/libraries/l/items":
			if f.hideItem {
				fmt.Fprint(w, `{"total":0,"results":[]}`)
				return
			}
			fmt.Fprint(w, `{"total":1,"results":[{"id":"item","mediaType":"book","media":{"duration":300,"metadata":{"title":"The Book","authorName":"An Author"}}}]}`)
		case "/api/items/item":
			write(map[string]any{"id": "item", "mediaType": "book", "media": map[string]any{
				"duration": float64(len(f.audio) * 100), "chapters": f.audio, "audioFiles": f.files,
				"metadata": map[string]any{"title": "The Book", "authorName": "An Author"}}})
		case "/api/me/progress/item":
			if r.Method == http.MethodPatch {
				var update ProgressUpdate
				if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
					t.Error(err)
				}
				f.patches++
				f.progress = &Progress{LibraryItemID: "item", Duration: update.Duration, CurrentTime: update.CurrentTime,
					IsFinished: update.IsFinished, LastUpdate: time.Now().UnixMilli()}
			} else if f.progress == nil {
				http.NotFound(w, r)
			} else {
				write(f.progress)
			}
		case "/api/sessions/open":
			var open []map[string]any
			for _, id := range f.openSessionIDs {
				userID := "remote-user"
				if strings.HasPrefix(id, "other:") {
					userID = "other-user"
				}
				open = append(open, map[string]any{"id": id, "userId": userID, "libraryItemId": "item"})
			}
			write(map[string]any{"sessions": open})
		case "/api/me/item/listening-sessions/item":
			if r.URL.Query().Get("page") == fmt.Sprint(f.failPage) {
				http.Error(w, "retry", http.StatusServiceUnavailable)
				return
			}
			page := 0
			_, _ = fmt.Sscan(r.URL.Query().Get("page"), &page)
			start := min(page*100, len(f.sessions))
			end := min(start+100, len(f.sessions))
			write(SessionPage{Total: len(f.sessions), NumPages: (len(f.sessions) + 99) / 100, Page: page, Sessions: f.sessions[start:end]})
		default:
			if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/close") {
				id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/close")
				f.closedSessions = append(f.closedSessions, id)
				w.WriteHeader(http.StatusOK)
				return
			}
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	cfg := config.Default().Audiobookshelf
	cfg.Enabled, cfg.Account, cfg.BaseURL = true, f.user.Name, client.BaseURL()
	f.service = NewService(f.st, cfg)
	f.service.Client = client
	f.service.loadBook = func(context.Context, store.CatalogBook) ([]BookChapter, []Resource, error) {
		chapters, resources := evenBook(bookTitles...)
		return chapters, resources, nil
	}
	return f
}

func (f *absFixture) link(t *testing.T) store.AudiobookLink {
	t.Helper()
	f.pending(t)
	return f.attach(t)
}

func (f *absFixture) attach(t *testing.T) store.AudiobookLink {
	t.Helper()
	l := f.linked(t)
	chapters, resources, err := f.service.loadBook(t.Context(), store.CatalogBook{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := Align(chapters, resources, f.audio, float64(len(f.audio)*100))
	if err != nil {
		t.Fatal(err)
	}
	m.Transcribed = true
	m.RecordingRevision = Item{AudioFiles: f.files}.RecordingRevision()
	l.Mapping, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	l.State = store.AudiobookLinkActive
	if err := f.st.UpdateAudiobookLink(t.Context(), f.user.ID, l); err != nil {
		t.Fatal(err)
	}
	return f.linked(t)
}

func (f *absFixture) pending(t *testing.T) store.AudiobookLink {
	t.Helper()
	if err := f.service.Link(t.Context(), f.user.ID, "item", f.bookID); err != nil {
		t.Fatal(err)
	}
	return f.linked(t)
}
func (f *absFixture) linked(t *testing.T) store.AudiobookLink {
	t.Helper()
	links, err := f.st.AudiobookLinks(t.Context(), f.user.ID, PeerIdentity(f.service.Cfg.BaseURL, "remote-user"))
	if err != nil || len(links) != 1 {
		t.Fatalf("links: %+v %v", links, err)
	}
	return links[0]
}
func (f *absFixture) read(t *testing.T, l store.AudiobookLink, p float64, at time.Time) {
	t.Helper()
	_, err := f.st.AppendOps(t.Context(), f.user.ID, "phone", []store.Op{{OpID: fmt.Sprintf("local:%v:%v", p, at),
		WorkID: l.WorkID, EditionSHA: &l.EditionSHA, Progression: p, ClientTS: at, Origin: store.OriginNative}})
	if err != nil {
		t.Fatal(err)
	}
}
func (f *absFixture) pass(t *testing.T) Report {
	t.Helper()
	rep, err := f.service.Pass(t.Context())
	if err != nil || rep.FirstError != nil {
		t.Fatalf("pass: %+v %v", rep, err)
	}
	return rep
}
func (f *absFixture) remote(at time.Time, p float64, finished bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	duration := float64(len(f.audio) * 100)
	f.progress = &Progress{LibraryItemID: "item", Duration: duration, CurrentTime: p * duration, IsFinished: finished, LastUpdate: at.UnixMilli()}
}

func TestPositionExchange(t *testing.T) {
	for _, tc := range []struct {
		name            string
		local, remote   float64
		newer, finished bool
		pushed, pulled  int
		want            float64
	}{
		{"pull newer", .2, .6, true, false, 0, 1, .6},
		{"push newer", .6, .2, false, false, 1, 0, .6},
		{"zero guard", .6, 0, true, false, 0, 0, .6},
		{"finished zero guard", .6, 0, true, true, 0, 0, .6},
		{"agreement", .6, .6, true, false, 0, 0, .6},
		{"finish", .6, .6, true, true, 0, 1, 1},
		{"local finish", .999, .8, false, false, 1, 0, .999},
		{"unfinish", 1, .5, true, false, 0, 1, .5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
			f := newABSFixture(t, titles, titles)
			l := f.link(t)
			now := time.Now().Add(-time.Minute).Truncate(time.Millisecond)
			f.read(t, l, tc.local, now)
			remoteAt := now.Add(-time.Second)
			if tc.newer {
				remoteAt = now.Add(time.Second)
			}
			f.remote(remoteAt, tc.remote, tc.finished)
			rep := f.pass(t)
			if rep.Pushed != tc.pushed || rep.Pulled != tc.pulled {
				t.Fatalf("report: %+v", rep)
			}
			head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
			if err != nil || !nearProgress(head.position.Progression, tc.want) {
				t.Fatalf("head: %+v %v", head, err)
			}
			before := f.patches
			f.pass(t)
			if f.patches != before {
				t.Fatal("repeated pass wrote an echo")
			}
		})
	}
	t.Run("edition mismatch is not pushed", func(t *testing.T) {
		f, _, at := editionMismatch(t)
		f.remote(at.Add(-time.Second), .2, false)
		rep := f.pass(t)
		if rep.Pushed != 0 || rep.Pulled != 0 || rep.Skipped != 1 || f.patches != 0 {
			t.Fatalf("edition mismatch: %+v patches=%d", rep, f.patches)
		}
	})
	t.Run("edition mismatch still pulls", func(t *testing.T) {
		f, l, at := editionMismatch(t)
		f.remote(at.Add(time.Minute), .2, false)
		rep := f.pass(t)
		if rep.Pushed != 0 || rep.Pulled != 1 || f.patches != 0 {
			t.Fatalf("edition mismatch pull: %+v patches=%d", rep, f.patches)
		}
		head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
		if err != nil || !nearProgress(head.position.Progression, .2) {
			t.Fatalf("head: %+v %v", head, err)
		}
	})
}

func TestPullUsesUnroundedChapterPercentage(t *testing.T) {
	f := newABSFixture(t, []string{"Preface", "Chapter 1", "Chapter 2", "Notes"}, []string{"Chapter 1", "Chapter 2", "Credits"})
	l := f.link(t)
	const fraction = 0.173456789
	f.remote(time.Now().Add(-time.Minute), (1+fraction)/3, false)
	if report := f.pass(t); report.Pulled != 1 {
		t.Fatal(report)
	}
	head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
	if err != nil {
		t.Fatal(err)
	}
	var loc locator
	if err := json.Unmarshal(head.position.LocatorJSON, &loc); err != nil {
		t.Fatal(err)
	}
	want := (2 + fraction) / 4
	if loc.Href != "c02.xhtml" || !near(loc.Locations.Progression, fraction) ||
		!near(loc.Locations.TotalProgression, want) || !near(head.position.Progression, want) {
		t.Fatalf("unexpected position: %+v, %v", loc, head.position.Progression)
	}
	if report := f.pass(t); report.Pulled != 0 || report.Pushed != 0 {
		t.Fatalf("replayed the same position: %+v", report)
	}
}

func TestPartialRecordingNeverCompletesEbook(t *testing.T) {
	for _, backMatter := range []bool{false, true} {
		t.Run(fmt.Sprint(backMatter), func(t *testing.T) {
			book := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
			if backMatter {
				book = append(book, "Credits")
			}
			f := newABSFixture(t, book, []string{"Chapter 2", "Chapter 3"})
			l := f.link(t)
			f.read(t, l, .1, time.Now().Add(-time.Hour))
			f.remote(time.Now().Add(-time.Minute), 1, true)
			if rep := f.pass(t); rep.Pulled != 0 {
				t.Fatalf("end outside verified passages moved the ebook: %+v", rep)
			}
			head, _ := f.service.head(t.Context(), f.user.ID, l.WorkID)
			if head.position.Progression != .1 {
				t.Fatalf("partial completion: %v", head.position.Progression)
			}
			f.pass(t)
			if f.patches != 0 {
				t.Fatal("unmapped end pushed back")
			}
		})
	}
}

type lostABSCursor struct {
	store.Store
	fail bool
}

func (s *lostABSCursor) UpdateAudiobookCursor(ctx context.Context, u string, l store.AudiobookLink) error {
	if s.fail {
		s.fail = false
		return errors.New("lost cursor write")
	}
	return s.Store.UpdateAudiobookCursor(ctx, u, l)
}
func TestAgreementSurvivesLostCursorWrite(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	f.read(t, l, .6, time.Now().Add(-time.Minute))
	f.remote(time.Now().Add(-time.Hour), .2, false)
	f.service.Store = &lostABSCursor{Store: f.st, fail: true}
	rep, err := f.service.Pass(t.Context())
	if err != nil || rep.Failed != 1 || f.patches != 1 {
		t.Fatalf("first pass: %+v %v", rep, err)
	}
	f.pass(t)
	if f.patches != 1 {
		t.Fatal("agreement did not suppress repeated PATCH")
	}
}

func TestSessionImportKeepsMappingAndAttribution(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Hour).Truncate(time.Millisecond)
	remote := Session{ID: "session", LibraryItemID: "item", TimeListening: 60, StartTime: 30, CurrentTime: 90,
		StartedAt: now.Add(-time.Minute).UnixMilli(), UpdatedAt: now.UnixMilli()}
	f.sessions = []Session{remote}
	rep := f.pass(t)
	if rep.Imported != 1 {
		t.Fatalf("import: %+v", rep)
	}
	key, id := sessionRevision(l.PeerIdentity, remote)
	ledger, err := f.st.AudiobookSessionImport(t.Context(), f.user.ID, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.DeleteAudiobookLink(t.Context(), f.user.ID, l.PeerIdentity, l.ItemID, l.Generation, false); err != nil {
		t.Fatal(err)
	}
	otherBook := f.book(t, "f-main", "other", "Another Book", "Another Author")
	if err := f.service.Link(t.Context(), f.user.ID, "item", otherBook); err != nil {
		t.Fatal(err)
	}
	f.attach(t)
	if rep = f.pass(t); rep.Imported != 0 {
		t.Fatal("relink replay imported again")
	}
	remote.UpdatedAt = now.Add(time.Minute).UnixMilli()
	remote.CurrentTime = 120
	remote.TimeListening = 120
	f.sessions = []Session{remote}
	if rep = f.pass(t); rep.Imported != 1 {
		t.Fatalf("revision: %+v", rep)
	}
	current, err := f.st.CurrentSourceSession(t.Context(), f.user.ID, key)
	if err != nil || current.WorkID != l.WorkID || current.ReportedPages != nil || current.SessionID == id {
		t.Fatalf("revision: %+v %v", current, err)
	}
	still, err := f.st.AudiobookSessionImport(t.Context(), f.user.ID, key)
	if err != nil || still.MappingKey != ledger.MappingKey {
		t.Fatal("relink lost original mapping")
	}
}

func TestPausedLinkIsNotReplacedByAutomaticMatch(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Unnumbered Track"})
	l := f.pending(t)
	if l.State != store.AudiobookLinkNeedsMapping {
		t.Fatalf("state: %+v", l)
	}
	f.pass(t)
	after := f.linked(t)
	if after.Generation != l.Generation || after.Source != "manual" {
		t.Fatal("automatic match rewrote paused link")
	}
	other := f.addUser(t, "other")
	if _, err := f.service.View(t.Context(), other.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("other reader: %v", err)
	}
	for _, action := range []string{"linear", "confirm"} {
		if err := f.service.Mutate(t.Context(), f.user.ID, l.ItemID, l.Generation, action); !errors.Is(err, store.ErrInvalidInput) {
			t.Fatal(action, err)
		}
	}
}

func TestSessionTraversalRetriesAfterAnInterruptedPage(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Hour).Truncate(time.Millisecond)
	for i := 0; i < 101; i++ {
		at := now.Add(-time.Duration(i) * 24 * time.Hour)
		f.sessions = append(f.sessions, Session{ID: fmt.Sprint("session-", i), LibraryItemID: "item", TimeListening: 30,
			StartedAt: at.Add(-time.Minute).UnixMilli(), UpdatedAt: at.UnixMilli(), StartTime: 10, CurrentTime: 20})
	}
	f.failPage = 1
	var m Mapping
	if err := json.Unmarshal(l.Mapping, &m); err != nil {
		t.Fatal(err)
	}
	var rep Report
	if err := f.service.importSessions(t.Context(), f.user.ID, &l, m, now.Add(time.Hour), &rep); err == nil {
		t.Fatal("interrupted traversal succeeded")
	}
	if l.SessionsWatermarkMs != 0 || rep.Imported != 100 {
		t.Fatalf("interrupted traversal advanced: %+v %+v", l, rep)
	}
	f.failPage = -1
	rep = Report{}
	if err := f.service.importSessions(t.Context(), f.user.ID, &l, m, now.Add(time.Hour), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || l.SessionsWatermarkMs != now.UnixMilli() {
		t.Fatalf("retry: %+v %+v", l, rep)
	}
}

func TestMalformedSessionOutsideOverlapStopsWarning(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1"}, []string{"Chapter 1"})
	f.link(t)
	now := time.Now()
	old := now.Add(-time.Hour)
	f.sessions = []Session{
		{ID: "latest", LibraryItemID: "item", StartedAt: now.Add(-time.Minute).UnixMilli(), UpdatedAt: now.UnixMilli(), TimeListening: 30},
		{ID: "old", LibraryItemID: "item", StartedAt: old.Add(-time.Minute).UnixMilli(), UpdatedAt: old.UnixMilli(), TimeListening: 121},
	}
	if rep := f.pass(t); rep.Malformed != 1 || rep.Imported != 1 {
		t.Fatalf("initial import: %+v", rep)
	}
	if rep := f.pass(t); rep.Malformed != 0 || rep.Imported != 0 {
		t.Fatalf("historical session reported again: %+v", rep)
	}
}

func TestFutureSessionIsRetriedAcrossRestart(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Truncate(time.Millisecond)
	f.sessions = []Session{
		{ID: "future", LibraryItemID: "item", TimeListening: 30, StartedAt: now.UnixMilli(), UpdatedAt: now.Add(2 * time.Hour).UnixMilli(), StartTime: 10, CurrentTime: 50},
		{ID: "past", LibraryItemID: "item", TimeListening: 30, StartedAt: now.Add(-2*time.Hour - time.Minute).UnixMilli(), UpdatedAt: now.Add(-2 * time.Hour).UnixMilli(), StartTime: 10, CurrentTime: 20},
	}
	var m Mapping
	if err := json.Unmarshal(l.Mapping, &m); err != nil {
		t.Fatal(err)
	}
	var rep Report
	if err := f.service.importSessions(t.Context(), f.user.ID, &l, m, now, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || l.SessionsWatermarkMs != f.sessions[1].UpdatedAt {
		t.Fatalf("future advanced watermark: %+v %+v", l, rep)
	}
	if err := f.st.UpdateAudiobookCursor(t.Context(), f.user.ID, l); err != nil {
		t.Fatal(err)
	}
	restarted := NewService(f.st, f.service.Cfg)
	restarted.Client = f.service.Client
	restarted.loadBook = f.service.loadBook
	l = f.linked(t)
	rep = Report{}
	if err := restarted.importSessions(t.Context(), f.user.ID, &l, m, now.Add(3*time.Hour), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || l.SessionsWatermarkMs != f.sessions[0].UpdatedAt {
		t.Fatalf("future session lost on restart: %+v %+v", l, rep)
	}
}

func TestMissingItemPreservesTranscript(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	f.hideItem = true
	f.pass(t)
	if got := f.linked(t); got.State != store.AudiobookLinkSuspended || string(got.Mapping) != string(l.Mapping) {
		t.Fatal("suspending the missing recording lost its transcript")
	}
	f.hideItem = false
	f.pass(t)
	if got := f.linked(t); got.State != store.AudiobookLinkActive || string(got.Mapping) != string(l.Mapping) {
		t.Fatal("the restored recording lost its transcript")
	}
}

func TestRevokedGrantPausesLinkWithoutWrites(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	f.read(t, l, .5, time.Now().Add(-time.Minute))
	f.remote(time.Now().Add(-time.Hour), .1, false)
	if err := f.st.UnassignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	rep := f.pass(t)
	if rep.Pushed != 0 || rep.Pulled != 0 || f.linked(t).State != store.AudiobookLinkSuspended {
		t.Fatalf("revoked grant: %+v", rep)
	}
}

// editionMismatch returns a linked fixture whose newest local op comes from
// another edition of the same work.
func editionMismatch(t *testing.T) (*absFixture, store.AudiobookLink, time.Time) {
	t.Helper()
	titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Minute).Truncate(time.Millisecond)
	otherWork := "work-other"
	otherSHA := strings.Repeat("b", 64)
	if err := f.st.CreateWork(t.Context(),
		store.Work{ID: otherWork, UserID: f.user.ID, Title: "The Book", Author: "An Author", CreatedAt: now},
		&store.Edition{UserID: f.user.ID, SHA256: otherSHA, WorkID: otherWork},
		[]store.Identifier{{Kind: "sha256", Value: otherSHA}},
	); err != nil {
		t.Fatal(err)
	}
	if err := f.st.MergeWorks(t.Context(), f.user.ID, otherWork, l.WorkID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.st.AppendOps(t.Context(), f.user.ID, "phone", []store.Op{{
		OpID:        "local:edition-mismatch",
		WorkID:      l.WorkID,
		EditionSHA:  &otherSHA,
		Progression: .6,
		ClientTS:    now,
		Origin:      store.OriginNative,
	}}); err != nil {
		t.Fatal(err)
	}
	return f, l, now
}

func TestRemoteSeekBackIsNotAnEcho(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Minute).Truncate(time.Millisecond)
	f.read(t, l, .5, now)
	f.remote(now.Add(-time.Second), .2, false)
	if rep := f.pass(t); rep.Pushed != 1 {
		t.Fatalf("push: %+v", rep)
	}
	// The reader moves on locally, then seeks back on the phone. The mark
	// matches the pushed value, but the remote timestamp is newer.
	f.read(t, l, .7, now.Add(time.Second))
	f.remote(time.Now().Add(2*time.Second), .5, false)
	rep := f.pass(t)
	if rep.Pulled != 1 || f.patches != 1 {
		t.Fatalf("seek back: %+v patches=%d", rep, f.patches)
	}
	head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
	if err != nil || !nearProgress(head.position.Progression, .5) {
		t.Fatalf("head: %+v %v", head, err)
	}
}

func TestChangedRecordingStillNeedsTranscriptAfterSuspension(t *testing.T) {
	f := newABSFixture(t,
		[]string{"Chapter 1", "Chapter 2", "Chapter 3"},
		[]string{"Chapter 1", "Chapter 2"})
	l := f.link(t)
	if l.State != store.AudiobookLinkActive {
		t.Fatalf("link: %+v", l)
	}
	// The recording now covers the whole book, so the alignment moves.
	f.audio = evenAudio("Chapter 1", "Chapter 2", "Chapter 3")
	f.pass(t)
	l = f.linked(t)
	if l.State != store.AudiobookLinkNeedsMapping || len(l.Mapping) != 0 {
		t.Fatalf("remap: %+v", l)
	}
	if err := f.st.UnassignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	if rep := f.pass(t); f.linked(t).State != store.AudiobookLinkSuspended {
		t.Fatalf("suspended: %+v", rep)
	}
	if err := f.st.AssignUserFolder(t.Context(), f.user.ID, f.folder.ID); err != nil {
		t.Fatal(err)
	}
	f.pass(t)
	if got := f.linked(t); got.State != store.AudiobookLinkNeedsMapping {
		t.Fatalf("suspension confirmed an unaccepted preview: %+v", got)
	}
}

func TestTranscriptSurvivesOnlyMetadataEdits(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2"}
	f := newABSFixture(t, titles, titles)
	f.files = []AudioFile{{Ino: "file1", Duration: 200}}
	l := f.link(t)
	f.remote(time.Now().Add(-time.Minute), .25, false)
	if rep := f.pass(t); rep.Pulled != 1 {
		t.Fatal(rep)
	}
	before := f.linked(t)
	before.SessionsWatermarkMs = time.Now().Add(-time.Hour).UnixMilli()
	if err := f.st.UpdateAudiobookCursor(t.Context(), f.user.ID, before); err != nil {
		t.Fatal(err)
	}
	f.audio[0].Title = "Introduction"
	if rep := f.pass(t); rep.Pushed != 0 || rep.Pulled != 0 {
		t.Fatal(rep)
	}
	got := f.linked(t)
	if got.PushedSeq != before.PushedSeq || got.RemoteUpdatedMs != before.RemoteUpdatedMs || got.SessionsWatermarkMs != before.SessionsWatermarkMs {
		t.Fatal("chapter edit reset sync cursors")
	}
	if got.State != store.AudiobookLinkActive || string(got.Mapping) != string(l.Mapping) || got.MappingKey == l.MappingKey {
		t.Fatal("chapter edit lost transcript or did not refresh the key")
	}
	f.files[0].Ino = "replacement"
	f.pass(t)
	if got := f.linked(t); got.State != store.AudiobookLinkNeedsMapping || len(got.Mapping) != 0 {
		t.Fatal("replacement reused the old transcript")
	}
}

func TestExistingLinksRequireTranscript(t *testing.T) {
	for _, linear := range []bool{false, true} {
		titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
		f := newABSFixture(t, titles, titles)
		l := f.pending(t)
		if l.State != store.AudiobookLinkNeedsMapping {
			t.Fatal("matched chapters activated sync")
		}
		l.State = store.AudiobookLinkActive
		l.ConfirmedLinear = linear
		l.MappingKey = ChaptersKey(l.EditionSHA, f.audio, 300, linear)
		l.Mapping = []byte(fmt.Sprintf(`{"linear":%t,"segments":[{"a0":0,"a1":300,"b0":0,"b1":1}]}`, linear))
		if err := f.st.UpdateAudiobookLink(t.Context(), f.user.ID, l); err != nil {
			t.Fatal(err)
		}
		row, err := f.service.BookView(t.Context(), f.user.ID, f.bookID)
		if err != nil || row.Link.State != store.AudiobookLinkNeedsMapping {
			t.Fatal(row, err)
		}
		f.remote(time.Now().Add(-time.Minute), .5, false)
		if rep := f.pass(t); rep.Pulled != 0 || rep.Pushed != 0 || f.linked(t).State != store.AudiobookLinkNeedsMapping {
			t.Fatal(rep)
		}
		if got := f.linked(t); got.ConfirmedLinear || got.MappingKey != ChaptersKey(l.EditionSHA, f.audio, 300, false) || len(got.Mapping) != 0 {
			t.Fatal("obsolete alignment survived demotion")
		}
		f.attach(t)
		if rep := f.pass(t); rep.Pulled != 1 {
			t.Fatal(rep)
		}
	}
}

func TestPushUsesIntraChapterLocatorAndClosesOpenSessions(t *testing.T) {
	f := newABSFixture(t, []string{"Chapter 1", "Chapter 2", "Chapter 3"}, []string{"Chapter 1", "Chapter 2", "Chapter 3"})
	l := f.link(t)
	f.openSessionIDs = []string{"sess-android", "other:sess-bob", "sess-web"}

	// Simulate a phone op in Chapter 2 (c1.xhtml, audio 100s..200s, book 1/3..2/3)
	// where the phone's whole-book totalProgression (0.45) differs from the
	// Readium block boundary plus intra-chapter progression (0.175 -> 117.5s).
	locJSON := []byte(`{"href":"c01.xhtml","type":"application/xhtml+xml","locations":{"progression":0.175,"totalProgression":0.45}}`)
	op := store.Op{
		OpID:        "op-locator",
		WorkID:      l.WorkID,
		EditionSHA:  &l.EditionSHA,
		ClientTS:    time.Now(),
		Progression: 0.45,
		LocatorJSON: locJSON,
		Origin:      store.OriginNative,
	}
	if _, err := f.st.AppendOps(t.Context(), f.user.ID, "phone", []store.Op{op}); err != nil {
		t.Fatal(err)
	}

	rep, err := f.service.Pass(t.Context())
	if err != nil || rep.Pushed != 1 {
		t.Fatalf("Pass: %+v %v", rep, err)
	}
	if f.progress == nil || math.Abs(f.progress.CurrentTime-117.5) > 0.01 {
		t.Fatalf("pushed CurrentTime = %+v, want 117.5 (from intra-chapter locator 0.175, not whole-book 0.45 -> 135)", f.progress)
	}
	if len(f.closedSessions) != 2 || f.closedSessions[0] != "sess-android" || f.closedSessions[1] != "sess-web" {
		t.Fatalf("closedSessions = %v, want [sess-android sess-web] (never other:sess-bob)", f.closedSessions)
	}
}

// TestFinishedAtTheSharedThreshold: 0.97 is where a position alone
// finishes a book (ADR-0066), so a full recording at 0.98 is over on
// both sides — pushed as finished, and recognised as finished on the
// next pass instead of being pushed again.
func TestFinishedAtTheSharedThreshold(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	now := time.Now().Add(-time.Minute).Truncate(time.Millisecond)
	f.read(t, l, .98, now)
	f.remote(now.Add(-time.Second), .5, false)
	if rep := f.pass(t); rep.Pushed != 1 || rep.Pulled != 0 {
		t.Fatalf("pass: %+v", rep)
	}
	f.mu.Lock()
	pushed := f.progress
	f.mu.Unlock()
	if pushed == nil || !pushed.IsFinished {
		t.Fatalf("a book at 0.98 was pushed as unfinished: %+v", pushed)
	}
	before := f.patches
	if rep := f.pass(t); rep.Pushed != 0 || f.patches != before {
		t.Fatalf("the finished mark was not recognised as agreed: %+v patches=%d", rep, f.patches)
	}
}

func TestTranscriptExchange(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
	f := newABSFixture(t, titles, titles)
	// Overlapping chapter timestamps do not affect verified passages.
	f.audio[1].Start = f.audio[0].End - 1
	l := f.pending(t)
	l.State = store.AudiobookLinkActive
	l.Mapping = []byte(`{"duration":300,"transcribed":true,"resources":[{"href":"one.xhtml","start":0,"end":1}],"segments":[{"href":"one.xhtml","quote":"A timed passage","a0":20,"a1":40,"b0":0.5,"b1":0.7}]}`)
	if err := f.st.UpdateAudiobookLink(t.Context(), f.user.ID, l); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(-time.Minute)
	f.remote(now, .1, false)
	if rep := f.pass(t); rep.Pulled != 1 {
		t.Fatal(rep)
	}
	head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
	if err != nil || !nearProgress(head.position.Progression, .6) || !strings.Contains(string(head.position.LocatorJSON), "A timed passage") {
		t.Fatal(err, head.position)
	}
	f.remote(now.Add(time.Second), .3, false)
	if rep := f.pass(t); rep.Pulled != 0 {
		t.Fatal("unmapped audio moved reading position")
	}
	f.read(t, l, .55, now.Add(2*time.Second))
	if rep := f.pass(t); rep.Pushed != 1 || math.Abs(f.progress.CurrentTime-25) > .001 {
		t.Fatal(rep, f.progress)
	}
}

func TestTranscriptNearEndDoesNotFinishBook(t *testing.T) {
	titles := []string{"Chapter 1", "Chapter 2", "Chapter 3"}
	f := newABSFixture(t, titles, titles)
	l := f.link(t)
	l.Mapping = []byte(`{"duration":300,"transcribed":true,"resources":[{"href":"first","start":0,"end":0.999},{"href":"last","start":0.999,"end":1}],"segments":[{"href":"last","quote":"The end.","a0":290,"a1":300,"b0":0.999,"b1":1}]}`)
	if err := f.st.AdjustAudiobookMapping(t.Context(), f.user.ID, l); err != nil {
		t.Fatal(err)
	}
	f.remote(time.Now().Add(-time.Minute), 295.0/300, false)
	if rep := f.pass(t); rep.Pulled != 1 {
		t.Fatal(rep)
	}
	head, err := f.service.head(t.Context(), f.user.ID, l.WorkID)
	if err != nil || head.status != "reading" || math.Abs(head.position.Progression-.9995) > 1e-8 || !strings.Contains(string(head.position.LocatorJSON), `"href":"last"`) {
		t.Fatal(err, head.status, head.position.Progression, string(head.position.LocatorJSON))
	}
}
