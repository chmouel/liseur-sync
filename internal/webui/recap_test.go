package webui

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/insights"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestRecapWindowsUseAccountDates(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, time.December, 31, 23, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		query, from, to string
	}{
		{"", "2026-01-01", "2026-01-01"},
		{"span=last_year", "2025-01-01", "2025-12-31"},
		{"span=this_month", "2026-01-01", "2026-01-01"},
		{"span=last_month", "2025-12-01", "2025-12-31"},
		{"span=365d", "2025-01-02", "2026-01-01"},
		{"span=custom&from=2024-02-29&to=2024-02-29", "2024-02-29", "2024-02-29"},
		{"span=custom&from=2026-01-02&to=2026-01-01", "", ""},
		{"span=custom&from=2026-01-01&to=2026-01-02", "", ""},
	} {
		q, err := url.ParseQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		v, win := recapWindow(q, now, loc)
		if win.FromDay() != tc.from || win.ToDay() != tc.to || (v.Problem != "") != (tc.from == "") {
			t.Errorf("%q resolved to %q through %q with problem %q", tc.query, win.FromDay(), win.ToDay(), v.Problem)
		}
	}
}

func TestRecapShowsScopedActivityWithoutDroppingArchivedBooks(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	end := time.Date(2024, time.June, 15, 0, 30, 0, 0, time.UTC)
	day := end.Format(insights.DayFormat)
	fresh := store.Edition{UserID: "u1", WorkID: "fresh-recap", SHA256: "recap-edition"}
	outside := seedWork(t, st, "outside-recap", "Outside the recap")
	book := seedFolderBook(t, st, "recap-folder", "recap.epub", "A catalog copy")
	if _, err := st.ResolveCatalogBookWork(t.Context(), "u1", book,
		store.Work{ID: fresh.WorkID, UserID: "u1", Title: "A long sitting", CreatedAt: end},
		[]store.Edition{fresh}, nil, true, end); err != nil {
		t.Fatal(err)
	}
	old := store.Edition{UserID: "u1", WorkID: "old-recap", SHA256: "old-recap-edition"}
	archivedBook := seedFolderBook(t, st, "archived-recap-folder", "archived.epub", "Archived catalog copy")
	if _, err := st.ResolveCatalogBookWork(t.Context(), "u1", archivedBook,
		store.Work{ID: old.WorkID, UserID: "u1", Title: "An archived sitting", CreatedAt: end},
		[]store.Edition{old}, nil, true, end); err != nil {
		t.Fatal(err)
	}
	seedSession(t, st, "recap-cross-midnight", fresh, end.Add(-time.Hour), end)
	seedSession(t, st, "recap-outside-day", outside, end.Add(-25*time.Hour), end.Add(-24*time.Hour))
	if _, err := st.AppendOps(t.Context(), "u1", "reader", []store.Op{
		{OpID: "recap-finished", WorkID: fresh.WorkID, ClientTS: end, Progression: 0.4,
			Origin: store.OriginNative, Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusFinished},
		{OpID: "recap-partial-audio", WorkID: old.WorkID, ClientTS: end, Progression: 0.99,
			Origin: store.OriginNative, Kind: store.OpKindPosition, Coverage: store.CoveragePartial},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.ApplyRollups(t.Context(), "u1", []store.SessionRollup{{
		UserID: "u1", WorkID: old.WorkID, Day: day, ActiveSeconds: 1800, SessionCount: 1,
	}}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(t.Context(), store.User{ID: "u2", Name: "bob", CreatedAt: end}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateWork(t.Context(), store.Work{ID: "other-work", UserID: "u2", Title: "Another account", CreatedAt: end}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.AppendSessions(t.Context(), "u2", []store.Session{{
		SessionID: "other-session", WorkID: "other-work", DeviceID: "reader",
		StartedAt: end.Add(-time.Hour), EndedAt: end, Origin: store.OriginNative,
	}}); err != nil {
		t.Fatal(err)
	}

	path := "/ui/insights/recap?span=custom&from=" + day + "&to=" + day
	resp, err := noRedirect().Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("anonymous recap returned %d", resp.StatusCode)
	}
	code, body := page(t, ts, cookie, path)
	if code != http.StatusOK {
		t.Fatalf("recap returned %d: %s", code, body)
	}
	for _, want := range []string{"1 h 30 min", "Generated with Liseur", "books/" + book + "/cover?placeholder=none"} {
		if !strings.Contains(body, want) {
			t.Errorf("recap is missing %q", want)
		}
	}
	for _, absent := range []string{"Outside the recap", "Another account"} {
		if strings.Contains(body, absent) {
			t.Errorf("recap contains %q", absent)
		}
	}
	long, archived := strings.Index(body, `class="recap-book-title">A long sitting`), strings.Index(body, `class="recap-book-title">An archived sitting`)
	if long < 0 || archived < long {
		t.Error("books should include the archived sitting and be ordered by time spent")
	} else {
		if !strings.Contains(body[long:archived], `class="recap-book-status finished">Finished</span>`) {
			t.Error("the explicitly finished book should be labeled Finished")
		}
		if !strings.Contains(body[archived:], `class="recap-book-status">Unfinished</span>`) {
			t.Error("partial audio coverage should leave the archived book Unfinished")
		}
	}
	if err := st.UnassignUserFolder(t.Context(), "u1", "recap-folder"); err != nil {
		t.Fatal(err)
	}
	_, body = page(t, ts, cookie, path)
	if strings.Contains(body, "A long sitting") || strings.Contains(body, "books/"+book+"/cover") {
		t.Error("recap shows a book whose cover is inaccessible")
	}
	if !strings.Contains(body, "1 h 30 min") || !strings.Contains(body, "An archived sitting") {
		t.Error("recap should keep the reading total and the remaining book")
	}
}

func TestRecapShowsOnlyBooksEligibleForExport(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	end := time.Date(2024, time.June, 15, 14, 0, 0, 0, time.UTC)
	day := end.Format(insights.DayFormat)
	cases := []struct {
		id, title, catalogTitle string
		active                  time.Duration
		want                    bool
	}{
		{"exact", "Exactly half an hour", "Catalog copy", 30 * time.Minute, true},
		{"short", "Short sitting", "Catalog copy", 30*time.Minute - time.Millisecond, false},
		{"untitled", " ", " ", time.Hour, false},
		{"catalog-title", "", "Title from the catalog", time.Hour, true},
		{"unlinked", "Reading without a catalog copy", "", time.Hour, false},
	}
	for _, tc := range cases {
		edition := store.Edition{UserID: "u1", WorkID: tc.id, SHA256: tc.id + "-edition"}
		if tc.catalogTitle == "" {
			edition = seedWork(t, st, tc.id, tc.title)
		} else {
			book := seedFolderBook(t, st, tc.id+"-folder", tc.id+".epub", tc.catalogTitle)
			if _, err := st.ResolveCatalogBookWork(t.Context(), "u1", book,
				store.Work{ID: tc.id, UserID: "u1", Title: tc.title, CreatedAt: end},
				[]store.Edition{edition}, nil, true, end); err != nil {
				t.Fatal(err)
			}
		}
		if tc.id == "exact" {
			start := end.Add(-tc.active)
			seedSession(t, st, "exact-first", edition, start, start.Add(time.Second))
			seedSession(t, st, "exact-second", edition, start.Add(time.Second), end.Add(-470*time.Second))
			seedSession(t, st, "exact-third", edition, end.Add(-470*time.Second), end)
		} else {
			seedSession(t, st, tc.id+"-in-range", edition, end.Add(-tc.active), end)
		}
		if tc.id == "short" {
			seedSession(t, st, tc.id+"-out-of-range", edition, end.Add(-25*time.Hour), end.Add(-24*time.Hour))
		}
	}

	code, body := page(t, ts, cookie, "/ui/insights/recap?span=custom&from="+day+"&to="+day)
	if code != http.StatusOK {
		t.Fatalf("recap returned %d: %s", code, body)
	}
	for _, tc := range cases {
		preview := `class="recap-book" href="../works/` + tc.id + `"`
		if got := strings.Contains(body, preview); got != tc.want {
			t.Errorf("%s shown in recap = %t, want %t", tc.id, got, tc.want)
		}
	}
}

func TestRecapIncludesWorkMarkedFinishedDuringTheWindow(t *testing.T) {
	ts, st := testServer(t)
	cookie := loginCookie(t, ts)
	end := time.Date(2024, time.June, 15, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		id      string
		marked  time.Time
		revoked bool
	}{
		{"in-range", end, false},
		{"earlier", end.Add(-24 * time.Hour), false},
		{"unmarked", end, true},
	} {
		book := seedFolderBook(t, st, tc.id+"-folder", tc.id+".epub", tc.id+"-catalog")
		if _, err := st.ResolveCatalogBookWork(t.Context(), "u1", book,
			store.Work{ID: tc.id, UserID: "u1", Title: tc.id + "-device", CreatedAt: end},
			nil, nil, true, end); err != nil {
			t.Fatal(err)
		}
		ops := []store.Op{{
			OpID: tc.id + "-finish", WorkID: tc.id, ClientTS: tc.marked,
			Origin: store.OriginNative, Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusFinished,
		}}
		if tc.revoked {
			ops = append(ops, store.Op{
				OpID: tc.id + "-reset", WorkID: tc.id, ClientTS: end.Add(time.Hour),
				Origin: store.OriginNative, Kind: store.OpKindStatus, ReadingStatus: store.ReadingStatusUnread,
			})
		}
		if _, err := st.AppendOps(t.Context(), "u1", "reader", ops); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.WriteWorkMetadata(t.Context(), "u1", "in-range", store.WorkMetadataWrite{
		ID: "recap-title", WriterID: "reader", Revision: 1, Field: store.MetadataTitle, Value: `"Personal title"`,
	}); err != nil {
		t.Fatal(err)
	}
	day := end.Format(insights.DayFormat)
	code, body := page(t, ts, cookie, "/ui/insights/recap?span=custom&from="+day+"&to="+day)
	if code != http.StatusOK {
		t.Fatalf("recap returned %d: %s", code, body)
	}
	for _, want := range []string{
		`class="recap-book-title">Personal title</span>`, `class="recap-book-status finished">Finished</span>`,
		"data-recap-png",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("recap is missing %q", want)
		}
	}
	for _, absent := range []string{"earlier-device", "unmarked-device", "in-range-device", "recap-book-time", "No reading activity"} {
		if strings.Contains(body, absent) {
			t.Errorf("recap contains %q", absent)
		}
	}
}
