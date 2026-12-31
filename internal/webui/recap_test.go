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
	old := seedWork(t, st, "old-recap", "An archived sitting")
	outside := seedWork(t, st, "outside-recap", "Outside the recap")
	book := seedFolderBook(t, st, "recap-folder", "recap.epub", "A catalog copy")
	if _, err := st.ResolveCatalogBookWork(t.Context(), "u1", book,
		store.Work{ID: fresh.WorkID, UserID: "u1", Title: "A long sitting", CreatedAt: end},
		[]store.Edition{fresh}, nil, true, end); err != nil {
		t.Fatal(err)
	}
	seedSession(t, st, "recap-cross-midnight", fresh, end.Add(-time.Hour), end)
	seedSession(t, st, "recap-outside-day", outside, end.Add(-25*time.Hour), end.Add(-24*time.Hour))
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
	}
	if err := st.UnassignUserFolder(t.Context(), "u1", "recap-folder"); err != nil {
		t.Fatal(err)
	}
	_, body = page(t, ts, cookie, path)
	if !strings.Contains(body, "A long sitting") || strings.Contains(body, "books/"+book+"/cover") {
		t.Error("recap should keep the reader's history when the catalog cover becomes inaccessible")
	}
}
