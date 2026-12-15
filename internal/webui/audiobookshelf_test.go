package webui

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/store"
)

type fakeAudiobookshelf struct {
	calls        int
	suggestionID string
	disquietID   string
	leftHandID   string
	essaysID     string
}

func (f *fakeAudiobookshelf) View(context.Context, string) ([]audiobookshelf.ItemView, error) {
	f.calls++
	localProg := 0.54
	activeLocalProg := 0.38
	disquietID := f.disquietID
	if disquietID == "" {
		disquietID = "b-disquiet"
	}
	leftHandID := f.leftHandID
	if leftHandID == "" {
		leftHandID = "b-left-hand"
	}
	essaysID := f.essaysID
	if essaysID == "" {
		essaysID = "b-essays"
	}
	return []audiobookshelf.ItemView{
		{
			Item: audiobookshelf.Item{
				ID:       "audio",
				Title:    "A Book",
				Authors:  []string{"Ursula K. Le Guin"},
				Duration: 41400,
				Chapters: make([]audiobookshelf.Chapter, 18),
			},
		},
		{
			Item:        audiobookshelf.Item{ID: "suggested", Title: "07 - The Dispossessed - Ursula K. Le Guin - 1974", Authors: []string{"Science Fiction"}, Duration: 45600},
			Suggestions: []audiobookshelf.Suggestion{{ID: f.suggestionID, Title: "The Dispossessed", Author: "Ursula K. Le Guin", Folder: "Science fiction"}},
		},
		{
			Item: audiobookshelf.Item{ID: "paused", Title: "A Wizard of Earthsea", Authors: []string{"Ursula K. Le Guin"}, Duration: 27000},
			Link: &store.AudiobookLink{BookID: "missing", WorkID: "missing", Generation: "g3", State: store.AudiobookLinkSuspended},
		},
		{
			BookTitle:        "Disquiet Gods",
			BookSubtitle:     "The Sun Eater · Book Six",
			BookAuthors:      []string{"Christopher Ruocchio"},
			BookPresent:      f.disquietID != "",
			BookCanRead:      true,
			LocalProgression: &localProg,
			RemoteProgress: &audiobookshelf.Progress{
				CurrentTime: 15000,
				Duration:    80100,
				Progress:    0.187,
			},
			Item: audiobookshelf.Item{
				ID:       "partial",
				Title:    "Les Dieux inquiets",
				Subtitle: "Le Dévoreur de soleil · Tome 6 (Partie 2)",
				Authors:  []string{"Christopher Ruocchio"},
				Duration: 80100,
				Chapters: make([]audiobookshelf.Chapter, 32),
			},
			Link: &store.AudiobookLink{BookID: disquietID, WorkID: disquietID, Generation: "g", State: store.AudiobookLinkNeedsMapping},
			Mapping: audiobookshelf.Mapping{CoversLast: true, Segments: []audiobookshelf.Segment{
				{Label: "Chapitre 37", AudioStart: 0, AudioEnd: 600, BookStart: 0.5, BookEnd: 0.6, Approx: true},
				{Label: "Chapitre 38", AudioStart: 600, AudioEnd: 1200, BookStart: 0.6, BookEnd: 0.7},
			}},
		},
		{
			BookTitle:        "The Left Hand of Darkness",
			BookAuthors:      []string{"Ursula K. Le Guin"},
			BookPresent:      f.leftHandID != "",
			BookCanRead:      true,
			LocalProgression: &activeLocalProg,
			RemoteProgress: &audiobookshelf.Progress{
				CurrentTime: 13680,
				Duration:    36000,
				Progress:    0.38,
			},
			Item: audiobookshelf.Item{
				ID:       "following",
				Title:    "The Left Hand of Darkness",
				Authors:  []string{"Ursula K. Le Guin"},
				Duration: 36000,
				Chapters: make([]audiobookshelf.Chapter, 20),
			},
			Link: &store.AudiobookLink{BookID: leftHandID, WorkID: leftHandID, Generation: "g-active", State: store.AudiobookLinkActive},
			Mapping: audiobookshelf.Mapping{FullNarrative: true, CoversFirst: true, CoversLast: true, Segments: []audiobookshelf.Segment{
				{Label: "Chapter 1", AudioStart: 0, AudioEnd: 1800, BookStart: 0.02, BookEnd: 0.08},
				{Label: "Chapter 20", AudioStart: 34200, AudioEnd: 36000, BookStart: 0.94, BookEnd: 0.99},
			}},
		},
		{
			BookTitle:   "Collected Essays",
			BookAuthors: []string{"Virginia Woolf"},
			BookPresent: f.essaysID != "",
			Item: audiobookshelf.Item{
				ID:       "linear",
				Title:    "A recording without chapter headings",
				Authors:  []string{"Virginia Woolf"},
				Duration: 19800,
			},
			Link:          &store.AudiobookLink{BookID: essaysID, WorkID: essaysID, Generation: "g2", State: store.AudiobookLinkNeedsMapping},
			LinearAllowed: true,
		},
	}, nil
}
func (f *fakeAudiobookshelf) MatchView(ctx context.Context, userID, itemID string, _ bool) ([]audiobookshelf.ItemView, error) {
	rows, err := f.View(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].Item.ID == itemID {
			rows[0], rows[i] = rows[i], rows[0]
			return rows, nil
		}
	}
	return nil, store.ErrNotFound
}

func (f *fakeAudiobookshelf) BookView(ctx context.Context, userID, bookID string) (*audiobookshelf.ItemView, error) {
	rows, err := f.View(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].Link != nil && rows[i].Link.BookID == bookID {
			row := rows[i]
			return &row, nil
		}
	}
	return nil, nil
}

func (f *fakeAudiobookshelf) SearchItems(ctx context.Context, userID, _ string, query string) ([]audiobookshelf.Item, error) {
	rows, err := f.View(ctx, userID)
	if err != nil {
		return nil, err
	}
	terms := store.SearchTerms(query)
	var out []audiobookshelf.Item
	for _, row := range rows {
		if row.Link != nil {
			continue
		}
		hay := store.FoldForSearch(row.Item.Title + " " + strings.Join(row.Item.Authors, " "))
		ok := true
		for _, term := range terms {
			if !strings.Contains(hay, term) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, row.Item)
		}
	}
	return out, nil
}

func (f *fakeAudiobookshelf) Link(context.Context, string, string, string) error {
	f.calls++
	return nil
}
func (f *fakeAudiobookshelf) ReplaceLink(context.Context, string, string, string, string, string) error {
	f.calls++
	return store.ErrConflict
}
func (f *fakeAudiobookshelf) Adjust(context.Context, string, audiobookshelf.AdjustmentRequest) error {
	return store.ErrInvalidInput
}

func (f *fakeAudiobookshelf) Mutate(context.Context, string, string, string, string) error {
	f.calls++
	return store.ErrConflict
}

func TestAudiobookshelfPageAndMutationsRequireAccountAndCSRF(t *testing.T) {
	fake := &fakeAudiobookshelf{suggestionID: "b-dispossessed"}
	ts, st := testServerCfg(t, func(c *config.Config) { c.Audiobookshelf.Enabled = true; c.Audiobookshelf.Account = "alice" }, func(s *Server) { s.Audiobookshelf = fake })
	cookie := loginCookie(t, ts)
	code, body := page(t, ts, cookie, "/ui/audiobookshelf")
	if code != 200 || !strings.Contains(body, "A Book") || !strings.Contains(body, `href="audiobookshelf" class="on" aria-current="page"`) {
		t.Fatalf("page: %d %s", code, body)
	}
	if !strings.Contains(body, "Needs review") || !strings.Contains(body, "Linked") || !strings.Contains(body, "Unmatched") || !strings.Contains(body, "The Dispossessed") {
		t.Fatalf("missing filters or suggestion: %s", body)
	}
	csrf := extractCSRF(t, body)
	code, _ = postForm(t, ts, cookie, "/ui/audiobookshelf", url.Values{"action": {"link"}, "item_id": {"audio"}, "book_id": {"book"}})
	if code != 403 || fake.calls != 1 {
		t.Fatalf("missing csrf: %d calls=%d", code, fake.calls)
	}
	code, _ = postForm(t, ts, cookie, "/ui/audiobookshelf", url.Values{"csrf": {csrf}, "action": {"link"}, "item_id": {"audio"}, "book_id": {"book"}})
	if code != 303 || fake.calls != 2 {
		t.Fatalf("link: %d calls=%d", code, fake.calls)
	}
	code, body = postForm(t, ts, cookie, "/ui/audiobookshelf", url.Values{"csrf": {csrf}, "action": {"unlink"}, "item_id": {"audio"}, "generation": {"old"}})
	if code != 409 || !strings.Contains(body, `role="alert"`) || !strings.Contains(body, "Choose an ebook") {
		t.Fatalf("stale form: %d", code)
	}
	code, filtered := page(t, ts, cookie, "/ui/audiobookshelf?state=active")
	if code != 200 || !strings.Contains(filtered, "The Left Hand of Darkness") || strings.Contains(filtered, "Les Dieux inquiets") {
		t.Fatalf("active filter: %d %s", code, filtered)
	}
	if err := st.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	// Administrator rights do not grant access to another account's integration
	ts2, st2 := testServerCfg(t, func(c *config.Config) { c.Audiobookshelf.Enabled = true; c.Audiobookshelf.Account = "somebody-else" }, func(s *Server) { s.Audiobookshelf = fake })
	if err := st2.SetUserAdmin(t.Context(), "u1", true); err != nil {
		t.Fatal(err)
	}
	other := loginCookie(t, ts2)
	before := fake.calls
	code, body = page(t, ts2, other, "/ui/audiobookshelf")
	if code != 404 || strings.Contains(body, "A Book") || fake.calls != before {
		t.Fatalf("other account: %d calls=%d", code, fake.calls)
	}
	resp, _ := get(t, ts, nil, "/ui/audiobookshelf")
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("anonymous: %d", resp.StatusCode)
	}
}

func TestAudiobookshelfPickerSearchAndAlignment(t *testing.T) {
	ts, st := testServerCfg(t, func(c *config.Config) {
		c.Audiobookshelf.Enabled, c.Audiobookshelf.Account = true, "alice"
	}, func(s *Server) {
		s.Audiobookshelf = &fakeAudiobookshelf{suggestionID: "b-dispossessed", disquietID: "b-disquiet", essaysID: "b-essays"}
	})
	cookie := loginCookie(t, ts)
	id := seedFolderBook(t, st, "visible", "visible.epub", "A Different Edition")
	seedFolderBook(t, st, "private", "private.epub", "A Hidden Edition")
	if err := st.UnassignUserFolder(t.Context(), "u1", "private"); err != nil {
		t.Fatal(err)
	}
	check := func(path string, want ...string) string {
		t.Helper()
		code, body := page(t, ts, cookie, "/ui/audiobookshelf?"+path)
		if code != 200 {
			t.Fatalf("%s: %d", path, code)
		}
		for _, text := range want {
			if !strings.Contains(body, text) {
				t.Fatalf("%s: missing %q", path, text)
			}
		}
		return body
	}
	check("state=suggested&audio=le+guin+dispossessed", "View match")
	check("audio=science+fiction", "The Dispossessed")
	check("item_id=suggested", "Science fiction", `value="b-dispossessed"`, "Link ebook")
	body := check("state=unmatched&audio=le+guin&item_id=audio&q=edition",
		"A Different Edition", id, `name="audio" value="le guin"`, `name="state" value="unmatched"`, "#item-audio")
	if strings.Contains(body, "A Hidden Edition") || strings.Contains(body, "Disquiet Gods") {
		t.Fatal("picker ignored grant or state filter")
	}
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/ui/audiobookshelf?state=unmatched&item_id=audio&q=edition", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Target", "abs-ebook-results")
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	fragment, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || !strings.Contains(string(fragment), "A Different Edition") ||
		strings.Contains(string(fragment), "A Hidden Edition") || strings.Contains(string(fragment), "<html") {
		t.Fatalf("unexpected live picker result: %d %s", resp.StatusCode, fragment)
	}
	if err := st.CreateWork(t.Context(), store.Work{ID: "b-disquiet", UserID: "u1", Title: "A Different Edition"},
		&store.Edition{UserID: "u1", WorkID: "b-disquiet", SHA256: strings.Repeat("a", 64)}, nil); err != nil {
		t.Fatal(err)
	}
	body = check("state=unmatched&item_id=audio&q=edition", "No available ebooks found")
	if strings.Contains(body, "A Different Edition") {
		t.Fatal("picker offered an unmapped edition of a reserved work")
	}
	check("state=unmatched&audio=le+guin&item_id=partial", "Outside this filter",
		"50.0%–70.0%", "Chapitre 37", "partial recording", `value="confirm"`, `value="g"`)
	check("item_id=linear", "entire ebook", `value="linear"`)
	check("state=paused", "Ebook unavailable", `hx-confirm="Unlink this ebook?`, `name="generation" value="g3"`, `name="action" value="unlink"`)
	check("state=paused&item_id=paused", "Restore access", "Your reading history stays intact", `name="generation" value="g3"`, `name="action" value="unlink"`, "Unlink ebook")
	body = check("state=active&item_id=following", "Ebook unavailable", "Unlink ebook")
	if strings.Contains(body, "Chapter alignment") || strings.Contains(body, "Sync by chapter") {
		t.Fatal("unavailable ebook still offers sync controls")
	}
	check("state=active&audio=unfindable", "No audiobooks match", "Clear search")
}

type disappearingPickerStore struct {
	store.Store
	bookID string
}

func (s *disappearingPickerStore) CatalogBookIdentifiers(ctx context.Context, userID, bookID string) ([]store.BookIdentifier, error) {
	if bookID == s.bookID {
		return nil, store.ErrNotFound
	}
	return s.Store.CatalogBookIdentifiers(ctx, userID, bookID)
}

func TestAudiobookshelfPickerSkipsDisappearedBook(t *testing.T) {
	var server *Server
	_, st := testServerCfg(t, func(c *config.Config) {
		c.Audiobookshelf.Enabled, c.Audiobookshelf.Account = true, "alice"
	}, func(s *Server) { server = s })
	missing := seedFolderBook(t, st, "first", "missing.epub", "First Edition")
	visible := seedFolderBook(t, st, "second", "visible.epub", "Second Edition")
	server.St = &disappearingPickerStore{Store: st, bookID: missing}
	v := audiobookPageView{ItemID: "audio", Query: "edition"}
	rows := []audiobookshelf.ItemView{{Item: audiobookshelf.Item{ID: "audio"}}}
	if err := server.searchAudioEbooks(t.Context(), "u1", &v, rows); err != nil {
		t.Fatal(err)
	}
	if len(v.Choices) != 1 || v.Choices[0].ID != visible {
		t.Fatalf("picker choices: %+v", v.Choices)
	}
}

func TestAudiobookshelfLinkRedirectKeepsSearchAndTarget(t *testing.T) {
	ts, _ := testServerCfg(t, func(c *config.Config) {
		c.Audiobookshelf.Enabled, c.Audiobookshelf.Account = true, "alice"
	}, func(s *Server) { s.Audiobookshelf = &fakeAudiobookshelf{} })
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/audiobookshelf")
	form := url.Values{"csrf": {extractCSRF(t, body)}, "action": {"link"}, "item_id": {"audio"}, "book_id": {"book"}, "audio": {"Le Guin"}, "state": {"unmatched"}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/ui/audiobookshelf", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if loc := resp.Header.Get("Location"); resp.StatusCode != 303 || loc != "audiobookshelf?audio=Le+Guin&item_id=audio&notice=Ebook+linked.&state=unmatched#item-audio" {
		t.Fatalf("link redirect: %d %q", resp.StatusCode, loc)
	}
}

func TestAudiobookshelfHTMXUnlinkSwapsInPlace(t *testing.T) {
	fake := &bookPageABSFake{}
	ts, _ := testServerCfg(t, func(c *config.Config) {
		c.Audiobookshelf.Enabled, c.Audiobookshelf.Account = true, "alice"
	}, func(s *Server) { s.Audiobookshelf = fake })
	cookie := loginCookie(t, ts)
	_, body := page(t, ts, cookie, "/ui/audiobookshelf")
	form := url.Values{
		"csrf":       {extractCSRF(t, body)},
		"action":     {"unlink"},
		"item_id":    {"paused"},
		"generation": {"g3"},
		"state":      {"paused"},
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/ui/audiobookshelf", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.AddCookie(cookie)
	resp, err := noRedirect().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	frag := string(raw)
	if resp.StatusCode != http.StatusOK || strings.Contains(frag, "<html") || !strings.Contains(frag, `id="abs-body"`) || !strings.Contains(frag, "Ebook unlinked.") {
		t.Fatalf("unexpected HTMX unlink response: %d %s", resp.StatusCode, frag)
	}
}

func TestAudiobookshelfScreenshot(t *testing.T) {
	out := os.Getenv("LISEUR_ABS_SCREENSHOT")
	if out == "" {
		t.Skip("set LISEUR_ABS_SCREENSHOT for visual verification")
	}
	chrome := os.Getenv("LISEUR_CHROME")
	if chrome == "" {
		t.Fatal("LISEUR_CHROME is required")
	}
	fake := &fakeAudiobookshelf{}
	ts, _ := testServerCfg(t, func(c *config.Config) { c.Audiobookshelf.Enabled = true; c.Audiobookshelf.Account = "alice" }, func(s *Server) {
		fake.suggestionID = seedFolderBook(t, s.St, "f-suggestion", "dispossessed.epub", "The Dispossessed")
		fake.disquietID = seedFolderBook(t, s.St, "f-disquiet", "disquiet.epub", "Disquiet Gods")
		fake.leftHandID = seedFolderBook(t, s.St, "f-lefthand", "lefthand.epub", "The Left Hand of Darkness")
		fake.essaysID = seedFolderBook(t, s.St, "f-essays", "essays.epub", "Collected Essays")
		s.Audiobookshelf = fake
	})
	cookie := loginCookie(t, ts)
	cmd := exec.Command("node", filepath.Join("testdata", "uishots.mjs"))
	cmd.Env = append(os.Environ(), "SHOT_CHROME="+chrome, "SHOT_URL="+ts.URL, "SHOT_COOKIE="+cookie.Name+"="+cookie.Value,
		"SHOT_DIR="+out, "SHOT_PATHS=/ui/audiobookshelf,/ui/audiobookshelf?item_id=suggested,/ui/audiobookshelf?item_id=partial", "SHOT_NAMES=audiobookshelf,audiobook-picker,audiobook-review", "SHOT_WIDTHS=1440,420")
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("screenshot: %v\n%s", err, data)
	}
}
