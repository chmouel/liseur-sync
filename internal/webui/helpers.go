package webui

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/chmouel/liseur-sync/internal/store"
)

// relPrefix returns the relative path ("", "../", "../../", ...) that
// takes a page served at request path p back to the UI root (/ui/).
// All links, form actions and redirects are rendered relative to it so
// the UI works when a reverse proxy exposes it under a stripped
// subpath (e.g. Caddy `handle_path /sync*`): the browser resolves
// relative URLs against its own (unstripped) URL.
func relPrefix(p string) string {
	if !strings.HasSuffix(p, "/") {
		p = p[:strings.LastIndex(p, "/")+1]
	}
	rest := strings.TrimSuffix(strings.TrimPrefix(p, "/ui/"), "/")
	if rest == "" {
		return ""
	}
	return strings.Repeat("../", strings.Count(rest, "/")+1)
}

// bookPagePrefix is relPrefix for the book page at /ui/books/{id}.
//
// An htmx fragment has to be rendered with the prefix of the page it is
// swapped into, not of the route that served it: the browser resolves
// the URLs inside it against the page's own URL. The series dialog is
// served from /ui/books/{id}/series and /ui/books/{id}/series/reset,
// one and two segments deeper than the page it lands on, so using its
// own request path would climb past the UI root.
func bookPagePrefix(bookID string) string {
	return relPrefix("/ui/books/" + url.PathEscape(bookID))
}

// fragmentHTML declares an htmx fragment as HTML before it is written.
//
// A full page needs no such thing: it starts with a doctype and Go
// sniffs it correctly. A fragment is a bare run of elements, and
// http.DetectContentType only recognises a short list of tags — a
// fragment opening with <div> is called text/html, one opening with
// <option> is called text/plain. The typeahead's <option> list is the
// second kind, and this UI also sends X-Content-Type-Options: nosniff,
// which makes whatever is declared the browser's final answer. So the
// fragments say what they are rather than hoping to be guessed right.
func fragmentHTML(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
}

type audiobookNavKey struct{}
type spotifyNavKey struct{}
type smartShelvesNavKey struct{}

// userCtx carries the signed-in user and everything the shell needs to
// draw itself: which palette to render, which browse view to use, which
// rail entry is the current one, and where a preference form should
// send the reader back to.
type userCtx struct {
	Audiobookshelf bool
	Spotify        bool
	SmartShelves   bool
	User           *store.User
	Prefs          prefs
	Section        string
	Back           string
	Offline        bool
	// IsAdmin decides whether the rail offers the Admin entry at all.
	// Hiding it is presentation only: requireAdmin is what enforces it.
	IsAdmin bool
}

// uiCtx assembles that from a request, so a page does not have to think
// about it and cannot forget to.
func uiCtx(r *http.Request, u *store.User) userCtx {
	abs, _ := r.Context().Value(audiobookNavKey{}).(bool)
	sp, _ := r.Context().Value(spotifyNavKey{}).(bool)
	ss, _ := r.Context().Value(smartShelvesNavKey{}).(bool)
	return userCtx{
		Spotify:        sp,
		Audiobookshelf: abs,
		SmartShelves:   ss,
		User:           u,
		Prefs:          readPrefs(r),
		Section:        sectionOf(r.URL.Path),
		Back:           backTo(r.URL),
		Offline:        offlineEnabled(r),
		IsAdmin:        isAdmin(r),
	}
}

type offlineEnabledKey struct{}

func withOfflineEnabled(r *http.Request, enabled bool) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), offlineEnabledKey{}, enabled))
}

func offlineEnabled(r *http.Request) bool {
	enabled, ok := r.Context().Value(offlineEnabledKey{}).(bool)
	return !ok || enabled
}

func pwaBase(prefix string, enabled bool) string {
	if !enabled {
		return ""
	}
	return prefix + "offline/"
}

// adminCtxKey carries the per-request answer to "is this user an
// admin", resolved once in requireAuth. It is a request-context value
// rather than another uiCtx argument so that no page has to thread it
// through, and none can forget to.
type adminCtxKey struct{}

func withAdmin(r *http.Request, v *bool) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), adminCtxKey{}, v))
}

// adminFromContext returns the resolved flag, or nil when it could not
// be resolved (or was never asked for, as on the unauthenticated pages).
func adminFromContext(r *http.Request) *bool {
	v, _ := r.Context().Value(adminCtxKey{}).(*bool)
	return v
}

func isAdmin(r *http.Request) bool {
	v := adminFromContext(r)
	return v != nil && *v
}

// sectionOf names the rail entry a path belongs to. The rail is short
// and the paths are stable, so a switch says it more plainly than a
// table would.
func sectionOf(path string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(path, "/ui"), "/")
	head, _, _ := strings.Cut(rest, "/")
	switch head {
	// The front door redirects to the library, so nothing renders at
	// the bare path; naming it library keeps the rail steady during the
	// hop rather than lighting nothing at all.
	case "", "library":
		return "library"
	case "insights":
		return "insights"
	// A single book or work is still the library, as far as the rail is
	// concerned: there is nowhere else those pages could belong.
	case "works", "books":
		return "library"
	case "offline":
		return "offline"
	case "devices", "settings", "admin", "tokens", "pairing", "koplugin", "kosync", "browsers":
		return "settings"
	case "libraries":
		if strings.Contains(rest, "/search") {
			return "search"
		}
		return "browse"
	default:
		return head
	}
}

func offlineAccount(u userCtx) string {
	if u.User == nil {
		return ""
	}
	return u.User.ID
}

// backTo renders a URL as a path relative to the UI root, which is what
// a Location resolves against after a POST to /ui/preferences.
func backTo(u *url.URL) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(u.Path, "/ui"), "/")
	if rest == "" {
		return "."
	}
	if u.RawQuery != "" {
		return rest + "?" + u.RawQuery
	}
	return rest
}

// SessionRow is one recent session for the insights page.
type SessionRow struct {
	When          string
	WorkID        string
	WorkTitle     string
	DeviceID      string
	DeviceName    string
	DeviceIDShort string
	Minutes       int
	// Duration is the sitting written out the way the rest of the
	// statistics are, so a table cell and a headline are in the same
	// units.
	Duration  string
	StartProg float64
	EndProg   float64
}

// pct formats a progression fraction as a whole percentage, e.g. "42%".
func pct(f float64) string { return pctNum(f) + "%" }

// pctProgression formats progress as a percentage. When a book has
// been started but progress is under 1%, it reports "< 1%" rather than
// "0%" so the started state is obvious.
func pctProgression(f float64) string {
	if f > 0 && f < 0.01 {
		return "< 1%"
	}
	return pct(f)
}

// pctNum is the same figure without the sign, for the places that want a
// number rather than something to read: aria-valuenow is measured
// against aria-valuemin and aria-valuemax, so "42%" is not a value.
func pctNum(f float64) string { return strconv.Itoa(int(f * 100)) }
func f0(f float64) string     { return strconv.FormatFloat(f, 'f', 0, 64) }
func i2s(i int) string        { return strconv.Itoa(i) }

// plural counts things in words, because "1 books" reads as a bug even
// when the number is right.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// orDash is orPlaceholder for a table cell, where an empty string is
// not a missing title but a thing that has not happened yet.
func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func orPlaceholder(s string) string {
	if s == "" {
		return "(untitled)"
	}
	return s
}

// pctClass rounds a progression to the nearest twentieth and names the
// stylesheet rule that draws it. A class rather than a style attribute:
// a per-card number is the one thing that would force
// style-src 'unsafe-inline' on a UI that does not need it, and five
// percentage points is finer than a 4mm bar can show anyway.
func pctClass(f float64) string {
	switch {
	case f <= 0:
		return "p0"
	case f >= 1:
		return "p100"
	}
	step := int(math.Round(f*20)) * 5
	if step == 0 && f > 0 {
		return "p5"
	}
	return "p" + strconv.Itoa(step)
}

// cellClass buckets minutes for the heatmap.
func cellClass(minutes float64) string {
	switch {
	case minutes <= 0:
		return "cell c0"
	case minutes < 15:
		return "cell c1"
	case minutes < 45:
		return "cell c2"
	case minutes < 90:
		return "cell c3"
	default:
		return "cell c4"
	}
}

// credit is how a list names a book's authors in one line. Three is
// where it stops: a card is one line of small type, and an anthology
// with nineteen contributors would push the title off it. The rest are
// counted rather than elided, because "and 16 others" says how much is
// missing where an ellipsis does not.
func credit(names []string) string {
	const shown = 3
	if len(names) <= shown {
		return strings.Join(names, ", ")
	}
	rest := len(names) - shown
	if rest == 1 {
		return strings.Join(names[:shown], ", ") + " and one other"
	}
	return strings.Join(names[:shown], ", ") +
		" and " + strconv.Itoa(rest) + " others"
}
