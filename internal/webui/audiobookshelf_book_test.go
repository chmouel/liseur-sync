package webui

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type bookPageABSFake struct {
	adjustment   audiobookshelf.AdjustmentRequest
	linked       *audiobookshelf.ItemView
	searchItems  []audiobookshelf.Item
	linkCalls    []string
	replaceCalls []string
	replaceErr   error
	mutateCalls  []string
}

func (f *bookPageABSFake) View(context.Context, string) ([]audiobookshelf.ItemView, error) {
	return nil, nil
}
func (f *bookPageABSFake) MatchView(context.Context, string, string, bool) ([]audiobookshelf.ItemView, error) {
	return nil, store.ErrNotFound
}
func (f *bookPageABSFake) BookView(_ context.Context, _, bookID string) (*audiobookshelf.ItemView, error) {
	if f.linked != nil && f.linked.Link != nil && f.linked.Link.BookID == bookID {
		cp := *f.linked
		return &cp, nil
	}
	return nil, nil
}
func (f *bookPageABSFake) SearchItems(_ context.Context, _, _, query string) ([]audiobookshelf.Item, error) {
	terms := store.SearchTerms(query)
	var out []audiobookshelf.Item
	for _, it := range f.searchItems {
		hay := store.FoldForSearch(it.Title + " " + strings.Join(it.Narrators, " ") + " " + strings.Join(it.Authors, " "))
		ok := true
		for _, term := range terms {
			if !strings.Contains(hay, term) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, it)
		}
	}
	return out, nil
}
func (f *bookPageABSFake) Link(_ context.Context, _, itemID, bookID string) error {
	f.linkCalls = append(f.linkCalls, itemID+":"+bookID)
	for _, it := range f.searchItems {
		if it.ID == itemID {
			f.linked = &audiobookshelf.ItemView{
				Item: it,
				Link: &store.AudiobookLink{
					BookID:     bookID,
					ItemID:     itemID,
					Generation: "g-new",
					State:      store.AudiobookLinkActive,
				},
			}
			break
		}
	}
	return nil
}
func (f *bookPageABSFake) ReplaceLink(_ context.Context, _, oldItemID, oldGeneration, newItemID, bookID string) error {
	f.replaceCalls = append(f.replaceCalls, oldItemID+":"+oldGeneration+":"+newItemID)
	if f.replaceErr != nil {
		return f.replaceErr
	}
	for _, it := range f.searchItems {
		if it.ID == newItemID {
			f.linked = &audiobookshelf.ItemView{
				Item: it,
				Link: &store.AudiobookLink{
					BookID:     bookID,
					ItemID:     newItemID,
					Generation: "g-new",
					State:      store.AudiobookLinkActive,
				},
			}
			return nil
		}
	}
	return store.ErrNotFound
}
func (f *bookPageABSFake) Adjust(_ context.Context, _ string, r audiobookshelf.AdjustmentRequest) error {
	f.adjustment = r
	return nil
}

func (f *bookPageABSFake) Mutate(_ context.Context, _, itemID, gen, action string) error {
	f.mutateCalls = append(f.mutateCalls, action+":"+itemID+":"+gen)
	if action == "unlink" && f.linked != nil && f.linked.Link != nil && f.linked.Link.ItemID == itemID {
		f.linked = nil
	}
	return nil
}

func TestBookPageUnifiedAudiobookSectionAndAudiobookshelfFlow(t *testing.T) {
	absFake := &bookPageABSFake{
		searchItems: []audiobookshelf.Item{
			{
				ID:        "abs-2",
				Title:     "The Three-Body Problem",
				Narrators: []string{"Luke Daniels"},
				Language:  "en",
				Duration:  13*3600 + 20*60,
			},
		},
	}

	ts, st := testServerCfg(t,
		func(c *config.Config) {
			c.Audiobookshelf.Enabled = true
			c.Audiobookshelf.Account = "alice"
		},
		func(s *Server) {
			s.Audiobookshelf = absFake
		},
	)

	ctx := t.Context()
	now := time.Now().UTC()
	alice, err := st.UserByName(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	bobHash, err := auth.HashPassword("bob-secret-pw")
	if err != nil {
		t.Fatal(err)
	}
	bob := store.User{ID: "u-bob", Name: "bob", Argon2Hash: bobHash, CreatedAt: now}
	if err := st.CreateUser(ctx, bob); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateFolder(ctx, store.Folder{
		ID: "f1", Name: "Books", RootPath: t.TempDir(), Kind: store.FolderPlain, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignUserFolder(ctx, alice.ID, "f1"); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignUserFolder(ctx, bob.ID, "f1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ReconcileFolder(ctx, "f1", []store.ObservedBook{{
		RelativePath:  "three-body.epub",
		SizeBytes:     1234,
		MTime:         now,
		ContentSHA256: "sha-three-body",
		MediaType:     "application/epub+zip",
		Title:         "Le Problème à trois corps",
		Description:   "A first-contact novel.",
		Contributors:  []store.ObservedContributor{{Name: "Liu Cixin", Role: "author"}},
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := st.ListCatalogBooks(ctx, alice.ID, "f1", nil, 10)
	if err != nil || len(books) != 1 {
		t.Fatalf("ListCatalogBooks: %v %+v", err, books)
	}
	bookID := books[0].ID

	absFake.linked = &audiobookshelf.ItemView{
		Item: audiobookshelf.Item{
			ID:        "abs-1",
			Title:     "Le Problème à trois corps",
			Authors:   []string{"Liu Cixin"},
			Narrators: []string{"Vincent Schmitt"},
			Language:  "fr",
			Duration:  16*3600 + 42*60,
		},
		Link: &store.AudiobookLink{
			BookID:     bookID,
			ItemID:     "abs-1",
			Generation: "g1",
			State:      store.AudiobookLinkActive,
		},
	}

	aliceCookie := loginCookie(t, ts)
	bobCookie := loginCookieAs(t, ts, "bob", "bob-secret-pw")

	// 1. Book page renders Description before Audiobook, auto-selects linked
	// Audiobookshelf tab, shows narrator/language/duration and Follow along trigger.
	code, body := page(t, ts, aliceCookie, "/ui/books/"+bookID)
	if code != http.StatusOK {
		t.Fatalf("GET book: %d", code)
	}
	aboutIdx := strings.Index(body, "<h2>About</h2>")
	audioIdx := strings.Index(body, `<details id="audiobook" class="card fold book-audiobook">`)
	if aboutIdx == -1 || audioIdx == -1 || aboutIdx > audioIdx {
		t.Fatalf("expected About before Audiobook section (about=%d audio=%d)", aboutIdx, audioIdx)
	}
	for _, want := range []string{
		`id="audiobook-tab-audiobookshelf"`,
		`aria-selected="true"`,
		`tab-indicator-linked`,
		"Liu Cixin · Read by Vincent Schmitt · French · 16h 42m",
		`aria-label="More recording actions"`,
		`aria-label="Adjustment step"`,
		`data-transcript-upload="audiobookshelf"`,
		"Change recording",
		"Positive values start the audio later in each chapter.",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("book page missing %q", want)
		}
	}

	_, opened := page(t, ts, aliceCookie, "/ui/books/"+bookID+"?tab=audiobookshelf")
	if !strings.Contains(opened, `<details id="audiobook" class="card fold book-audiobook" open`) {
		t.Fatal("an explicit audio tab should open the section")
	}
	if strings.Contains(body, "Transcript attached") || !strings.Contains(body, "Upload transcript") {
		t.Fatal("expected an empty transcript form for chapter sync")
	}
	absFake.linked.Mapping = audiobookshelf.Mapping{Transcribed: true, Segments: make([]audiobookshelf.Segment, 13881)}
	_, attached := page(t, ts, aliceCookie, "/ui/books/"+bookID)
	for _, want := range []string{"Transcript attached", "13,881 synced passages", "Replace transcript", `<details><summary class="audiobook-status-row">`} {
		if !strings.Contains(attached, want) {
			t.Fatalf("transcript status missing %q", want)
		}
	}
	absFake.linked.Mapping = audiobookshelf.Mapping{}

	csrf := extractCSRF(t, body)

	// 2. Non-Audiobookshelf user gets 404 on book Audiobookshelf endpoints.
	for _, ep := range []string{"search", "link", "action"} {
		code, _ = postForm(t, ts, bobCookie, "/ui/books/"+bookID+"/audiobookshelf/"+ep, url.Values{"csrf": {csrf}})
		if code != http.StatusNotFound {
			t.Fatalf("bob POST %s: got %d, want 404", ep, code)
		}
	}

	// 3. Missing CSRF is forbidden.
	code, _ = postForm(t, ts, aliceCookie, "/ui/books/"+bookID+"/audiobookshelf/search", url.Values{"q": {"Three-Body"}})
	if code != http.StatusForbidden {
		t.Fatalf("missing CSRF search: got %d, want 403", code)
	}

	postHTMX := func(path, target string, vals url.Values) (int, string) {
		t.Helper()
		req, err := http.NewRequest("POST", ts.URL+path, strings.NewReader(vals.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		if target != "" {
			req.Header.Set("HX-Target", target)
		}
		req.AddCookie(aliceCookie)
		resp, err := noRedirect().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	params := url.Values{"csrf": {csrf}, "item_id": {"abs-1"}, "generation": {"g1"}, "action": {"offset"}, "offset": {"NaN"}}
	path := "/ui/books/" + bookID + "/audiobookshelf/action"
	if code, b := postHTMX(path, "audiobookshelf-panel", params); code != 200 || !strings.Contains(b, "Use an offset between") || absFake.adjustment.Action != "" {
		t.Fatalf("invalid offset: %d %v", code, absFake.adjustment)
	}
	params.Set("offset", "2.25")
	if code, b := postHTMX(path, "audiobookshelf-panel", params); code != 200 || !strings.Contains(b, "Audio offset saved") ||
		absFake.adjustment != (audiobookshelf.AdjustmentRequest{Book: bookID, Item: "abs-1", Generation: "g1", Action: "offset", Points: 2.25}) {
		t.Fatalf("save offset: %d %v", code, absFake.adjustment)
	}

	// 4. HTMX search returns matching recordings inline.
	code, searchBody := postHTMX("/ui/books/"+bookID+"/audiobookshelf/search", "abs-search-results", url.Values{"csrf": {csrf}, "q": {"Three-Body"}})
	if code != http.StatusOK {
		t.Fatalf("search: got %d", code)
	}
	if !strings.Contains(searchBody, "Luke Daniels · English · 13h 20m") {
		t.Fatalf("search results missing item: %s", searchBody)
	}

	// 5. Replacing recording swaps it in one call, before the old link is
	// touched.
	code, replaceBody := postHTMX("/ui/books/"+bookID+"/audiobookshelf/link", "audiobookshelf-panel", url.Values{
		"csrf":               {csrf},
		"item_id":            {"abs-2"},
		"replace_item_id":    {"abs-1"},
		"replace_generation": {"g1"},
	})
	if code != http.StatusOK {
		t.Fatalf("replace link: got %d", code)
	}
	if !strings.Contains(replaceBody, "Luke Daniels · English · 13h 20m") || !strings.Contains(replaceBody, "Recording linked.") {
		t.Fatalf("replace link response unexpected: %s", replaceBody)
	}
	if len(absFake.replaceCalls) != 1 || absFake.replaceCalls[0] != "abs-1:g1:abs-2" {
		t.Fatalf("expected one atomic replacement of the previous recording, got %v", absFake.replaceCalls)
	}
	if len(absFake.mutateCalls) != 0 || len(absFake.linkCalls) != 0 {
		t.Fatalf("replacement must not unlink or link on its own: %v %v", absFake.mutateCalls, absFake.linkCalls)
	}

	// 6. Unlinking returns the search UI.
	code, unlinkBody := postHTMX("/ui/books/"+bookID+"/audiobookshelf/action", "audiobookshelf-panel", url.Values{
		"csrf":       {csrf},
		"item_id":    {"abs-2"},
		"generation": {"g-new"},
		"action":     {"unlink"},
	})
	if code != http.StatusOK {
		t.Fatalf("unlink: got %d", code)
	}
	if !strings.Contains(unlinkBody, "Recording unlinked.") || !strings.Contains(unlinkBody, "Search Audiobookshelf") {
		t.Fatalf("unlink response unexpected: %s", unlinkBody)
	}
}

func TestBookPageFailedRecordingReplacementKeepsTheExistingLink(t *testing.T) {
	absFake := &bookPageABSFake{replaceErr: audiobookshelf.ErrNotFound}
	ts, st := testServerCfg(t,
		func(c *config.Config) {
			c.Audiobookshelf.Enabled = true
			c.Audiobookshelf.Account = "alice"
		},
		func(s *Server) { s.Audiobookshelf = absFake },
	)

	ctx := t.Context()
	now := time.Now().UTC()
	alice, err := st.UserByName(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateFolder(ctx, store.Folder{
		ID: "f1", Name: "Books", RootPath: t.TempDir(), Kind: store.FolderPlain, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignUserFolder(ctx, alice.ID, "f1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ReconcileFolder(ctx, "f1", []store.ObservedBook{{
		RelativePath:  "three-body.epub",
		SizeBytes:     1234,
		MTime:         now,
		ContentSHA256: "sha-three-body",
		MediaType:     "application/epub+zip",
		Title:         "Le Problème à trois corps",
	}}, true, now); err != nil {
		t.Fatal(err)
	}
	books, err := st.ListCatalogBooks(ctx, alice.ID, "f1", nil, 10)
	if err != nil || len(books) != 1 {
		t.Fatalf("ListCatalogBooks: %v %+v", err, books)
	}
	bookID := books[0].ID

	absFake.linked = &audiobookshelf.ItemView{
		Item: audiobookshelf.Item{
			ID:        "abs-1",
			Title:     "Le Problème à trois corps",
			Narrators: []string{"Vincent Schmitt"},
			Language:  "fr",
			Duration:  16*3600 + 42*60,
		},
		Link: &store.AudiobookLink{
			BookID:     bookID,
			ItemID:     "abs-1",
			Generation: "g1",
			State:      store.AudiobookLinkActive,
		},
	}

	aliceCookie := loginCookie(t, ts)
	code, body := page(t, ts, aliceCookie, "/ui/books/"+bookID)
	if code != http.StatusOK {
		t.Fatalf("GET book: %d", code)
	}
	csrf := extractCSRF(t, body)

	// The replacement item cannot be fetched, so nothing must happen to
	// the recording that already works.
	req, err := http.NewRequest("POST", ts.URL+"/ui/books/"+bookID+"/audiobookshelf/link",
		strings.NewReader(url.Values{
			"csrf":               {csrf},
			"item_id":            {"abs-2"},
			"replace_item_id":    {"abs-1"},
			"replace_generation": {"g1"},
		}.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Target", "audiobookshelf-panel")
	req.AddCookie(aliceCookie)
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	panel, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("replace link: %d", resp.StatusCode)
	}
	if !strings.Contains(string(panel), "The ebook or recording is no longer available.") {
		t.Fatalf("replacement failure not reported: %s", panel)
	}
	if len(absFake.replaceCalls) != 1 || absFake.replaceCalls[0] != "abs-1:g1:abs-2" {
		t.Fatalf("expected one replacement attempt, got %v", absFake.replaceCalls)
	}
	if len(absFake.mutateCalls) != 0 || len(absFake.linkCalls) != 0 {
		t.Fatalf("a failed replacement must not unlink or relink: %v %v", absFake.mutateCalls, absFake.linkCalls)
	}
	if absFake.linked == nil || absFake.linked.Link == nil || absFake.linked.Link.ItemID != "abs-1" {
		t.Fatalf("the existing link was dropped: %+v", absFake.linked)
	}
	if !strings.Contains(string(panel), "Vincent Schmitt · French · 16h 42m") {
		t.Fatalf("the panel no longer shows the linked recording: %s", panel)
	}
}

func TestOffsetPreview(t *testing.T) {
	for seconds, want := range map[float64]string{
		0:     "No shift",
		-2.5:  "−2.5s earlier",
		59.99: "+1m 00.0s later (60.0 s)",
		542.5: "+9m 02.5s later (542.5 s)",
	} {
		if got := offsetPreview(seconds); got != want {
			t.Errorf("offsetPreview(%v) = %q, want %q", seconds, got, want)
		}
	}
}

func TestSelectAudiobookTabPrefersLinkedProvider(t *testing.T) {
	linkedABS := &BookAudiobookshelfView{Item: &audiobookshelf.ItemView{Link: &store.AudiobookLink{ItemID: "a1"}}}
	unlinkedABS := &BookAudiobookshelfView{}
	local := &BookAudioView{Title: "Local"}
	linkedSpotify := &BookSpotifyView{Link: &store.SpotifyBookLink{SpotifyAudiobookID: "sp1"}}
	unlinkedSpotify := &BookSpotifyView{}

	cases := []struct {
		name string
		req  string
		view BookView
		want string
	}{
		{
			name: "prefers linked spotify over unlinked abs and uploadable local",
			view: BookView{Audiobookshelf: unlinkedABS, CanAddAudio: true, Spotify: linkedSpotify},
			want: "spotify",
		},
		{
			name: "prefers attached local over unlinked abs and unlinked spotify",
			view: BookView{Audiobookshelf: unlinkedABS, Audio: local, Spotify: unlinkedSpotify},
			want: "local",
		},
		{
			name: "prefers linked abs when linked",
			view: BookView{Audiobookshelf: linkedABS, Audio: local, Spotify: linkedSpotify},
			want: "audiobookshelf",
		},
		{
			name: "respects explicit tab query when available",
			req:  "spotify",
			view: BookView{Audiobookshelf: linkedABS, Audio: local, Spotify: unlinkedSpotify},
			want: "spotify",
		},
		{
			name: "falls back to first available when none linked",
			view: BookView{CanAddAudio: true, Spotify: unlinkedSpotify},
			want: "local",
		},
	}
	for _, tc := range cases {
		if got := selectAudiobookTab(tc.req, tc.view); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSpotifySearchTriggerIsSubmitOnly(t *testing.T) {
	got := spotifySearchTrigger(BookSpotifyView{SearchQuery: "Dune Frank Herbert"})
	if got != "submit" {
		t.Fatalf("spotifySearchTrigger = %q, want submit", got)
	}
}
