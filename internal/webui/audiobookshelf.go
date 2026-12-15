package webui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chmouel/liseur-sync/internal/audiobookshelf"
	"github.com/chmouel/liseur-sync/internal/store"
)

type Audiobookshelf interface {
	View(context.Context, string) ([]audiobookshelf.ItemView, error)
	MatchView(context.Context, string, string, bool) ([]audiobookshelf.ItemView, error)
	BookView(context.Context, string, string) (*audiobookshelf.ItemView, error)
	SearchItems(context.Context, string, string, string) ([]audiobookshelf.Item, error)
	Link(context.Context, string, string, string) error
	ReplaceLink(context.Context, string, string, string, string, string) error
	Adjust(context.Context, string, audiobookshelf.AdjustmentRequest) error
	Mutate(context.Context, string, string, string, string) error
}

type audiobookRow struct {
	audiobookshelf.ItemView
	Title, Author, State string
}

type audiobookFilterTab struct {
	Label, URL string
	Count      int
	Active     bool
}

type audiobookGroup struct {
	Key, Title string
	Items      []audiobookRow
}

type audiobookPageView struct {
	Total                         int
	Problem, Notice               string
	Groups                        []audiobookGroup
	Tabs                          []audiobookFilterTab
	Filter, Search, ItemID, Query string
	Choices                       []audiobookshelf.Suggestion
	Truncated                     bool
	Outside                       *audiobookRow
}

func (v audiobookPageView) url(item, query string) string {
	q := url.Values{}
	if v.Filter != "all" {
		q.Set("state", v.Filter)
	}
	if v.Search != "" {
		q.Set("audio", v.Search)
	}
	if item != "" {
		q.Set("item_id", item)
	}
	if query != "" {
		q.Set("q", query)
	}
	path := "audiobookshelf"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	if item != "" {
		path += "#item-" + url.PathEscape(item)
	}
	return path
}

func (s *Server) audiobookAccess(u *store.User) bool {
	return s.Audiobookshelf != nil && s.Cfg.Audiobookshelf.Enabled && u.Name == s.Cfg.Audiobookshelf.Account
}

func (s *Server) handleAudiobookshelf(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	params := r.URL.Query()
	v := audiobookPageView{
		Filter: normalizeAudiobookFilter(params.Get("state")),
		Notice: params.Get("notice"),
		Search: strings.TrimSpace(params.Get("audio")),
		ItemID: params.Get("item_id"),
		Query:  strings.TrimSpace(params.Get("q")),
	}
	if utf8.RuneCountInString(v.Query) > 256 || utf8.RuneCountInString(v.Search) > 256 {
		http.Error(w, "search is too long", http.StatusBadRequest)
		return
	}
	w.Header().Add("Vary", "HX-Request, HX-Target")
	if v.ItemID != "" && isHTMX(r) && r.Header.Get("HX-Target") == "abs-ebook-results" {
		s.renderAudiobookSearch(w, r, a, u, v)
		return
	}
	s.renderAudiobookMatches(w, r, a, u, v, http.StatusOK)
}

func (s *Server) renderAudiobookSearch(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v audiobookPageView) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	var row audiobookRow
	rows, err := s.Audiobookshelf.MatchView(ctx, u.ID, v.ItemID, v.Query == "")
	switch {
	case errors.Is(err, audiobookshelf.ErrNotFound), errors.Is(err, store.ErrNotFound), err == nil && len(rows) == 0:
		v.Problem = "This recording is no longer available."
	case err != nil:
		v.Problem = "Audiobookshelf is unavailable. Try again."
	case rows[0].Link != nil:
		v.Problem = "This recording is already linked. Reload to review its ebook."
	default:
		row.ItemView = rows[0]
		if v.Query != "" {
			if err := s.searchAudioEbooks(ctx, u.ID, &v, rows); err != nil {
				v.Problem = "Could not search the library. Try again."
			}
		}
	}
	fragmentHTML(w)
	audiobookPickerResults(relPrefix(r.URL.Path), csrfFor(a), v, row).Render(r.Context(), w)
}

func (s *Server) renderAudiobookMatches(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User, v audiobookPageView, status int) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if status != http.StatusServiceUnavailable {
		rows, err := s.Audiobookshelf.View(ctx, u.ID)
		if err != nil {
			status, v.Problem = http.StatusServiceUnavailable, "Audiobookshelf is unavailable. Try again later."
		} else {
			v.group(rows)
			if v.Query != "" {
				if err := s.searchAudioEbooks(ctx, u.ID, &v, rows); err != nil {
					status, v.Problem = http.StatusInternalServerError, "Could not search the library. Try again."
					v.Choices = nil
				}
			}
		}
	}
	if isHTMX(r) {
		fragmentHTML(w)
		audiobookBody(relPrefix(r.URL.Path), csrfFor(a), v).Render(r.Context(), w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	audiobookPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).Render(r.Context(), w)
}

func (s *Server) searchAudioEbooks(ctx context.Context, userID string, v *audiobookPageView, rows []audiobookshelf.ItemView) error {
	reserved := make(map[string]bool)
	open := false
	for _, row := range rows {
		if row.Link != nil {
			reserved[row.Link.WorkID] = true
		} else if row.Item.ID == v.ItemID {
			open = true
		}
	}
	if !open {
		return nil
	}
	var ids []string
	after := ""
	for {
		folders, err := s.St.ListUserFolders(ctx, userID, after, 100)
		if err != nil {
			return err
		}
		for _, folder := range folders {
			res, err := s.St.SearchCatalogBooks(ctx, store.SearchQuery{UserID: userID, FolderID: folder.ID, Text: v.Query, Limit: 30})
			if err != nil {
				return err
			}
			v.Truncated = v.Truncated || res.Truncated
			for _, b := range res.Books {
				if b.Status != store.BookActive || b.MediaType != "application/epub+zip" {
					continue
				}
				if len(ids) == 30 {
					v.Truncated = true
					break
				}
				workID, err := audiobookshelf.CandidateWork(ctx, s.St, userID, b)
				if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				if reserved[workID] {
					continue
				}
				ids = append(ids, b.ID)
				v.Choices = append(v.Choices, audiobookshelf.Suggestion{
					ID: b.ID, Title: b.Title, Subtitle: b.Subtitle, Folder: folder.Name,
				})
			}
		}
		if len(folders) < 100 {
			break
		}
		after = store.FolderCursor(folders[len(folders)-1])
	}
	authors, err := s.St.CatalogAuthorsForBooks(ctx, userID, ids)
	if err != nil {
		return err
	}
	for i, id := range ids {
		v.Choices[i].Author = strings.Join(authors[id], ", ")
	}
	return nil
}

var audiobookStates = []struct{ key, label string }{
	{"needs_mapping", "Needs review"},
	{"suggested", "Suggested"},
	{"paused", "Paused"},
	{"active", "Linked"},
	{"unmatched", "Unmatched"},
}

func normalizeAudiobookFilter(raw string) string {
	for _, state := range audiobookStates {
		if state.key == raw {
			return raw
		}
	}
	return "all"
}

func audiobookGroupKey(row audiobookshelf.ItemView) string {
	if row.Link == nil {
		if len(row.Suggestions) > 0 {
			return "suggested"
		}
		return "unmatched"
	}
	switch row.Link.State {
	case store.AudiobookLinkNeedsMapping:
		return "needs_mapping"
	case store.AudiobookLinkActive:
		return "active"
	default:
		return "paused"
	}
}

func (v *audiobookPageView) group(rows []audiobookshelf.ItemView) {
	v.Total = len(rows)
	buckets := map[string][]audiobookRow{}
	terms := store.SearchTerms(v.Search)
	count := 0
	for _, item := range rows {
		title, authors := item.Item.Credits()
		row := audiobookRow{ItemView: item, Title: orPlaceholder(title), Author: strings.Join(authors, ", "), State: audiobookGroupKey(item)}
		matches := true
		if len(terms) > 0 {
			text := store.FoldForSearch(strings.Join([]string{
				item.Item.Title, item.Item.Subtitle, row.Author, strings.Join(item.Item.Authors, " "), item.BookTitle, strings.Join(item.BookAuthors, " "),
			}, " "))
			for _, term := range terms {
				if !strings.Contains(text, term) {
					matches = false
					break
				}
			}
		}
		// A mutation can move the open row out of the current filter.
		// Keep the result visible without losing the reader's place.
		if item.Item.ID == v.ItemID && (!matches || (v.Filter != "all" && v.Filter != row.State)) {
			v.Outside = &row
		}
		if matches {
			buckets[row.State] = append(buckets[row.State], row)
			count++
		}
	}
	addTab := func(key, label string, n int) {
		tab := *v
		tab.Filter = key
		v.Tabs = append(v.Tabs, audiobookFilterTab{label, tab.url("", ""), n, v.Filter == key})
	}
	addTab("all", "All", count)
	for _, state := range audiobookStates {
		items := buckets[state.key]
		if len(items) > 0 || v.Filter == state.key {
			addTab(state.key, state.label, len(items))
		}
		if len(items) > 0 && (v.Filter == "all" || v.Filter == state.key) {
			v.Groups = append(v.Groups, audiobookGroup{state.key, state.label, items})
		}
	}
}

func (s *Server) handleAudiobookMutation(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	if !s.audiobookAccess(u) {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if !s.checkCSRF(r, a) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var err error
	if r.FormValue("action") == "link" {
		err = s.Audiobookshelf.Link(ctx, u.ID, r.FormValue("item_id"), r.FormValue("book_id"))
	} else {
		err = s.Audiobookshelf.Mutate(ctx, u.ID, r.FormValue("item_id"), r.FormValue("generation"), r.FormValue("action"))
	}
	v := audiobookPageView{
		Filter: normalizeAudiobookFilter(r.FormValue("state")), Search: r.FormValue("audio"),
		ItemID: r.FormValue("item_id"), Query: r.FormValue("q"),
	}
	var status int
	switch {
	case err == nil:
		action := r.FormValue("action")
		notice := map[string]string{
			"link": "Ebook linked.", "confirm": "Chapter sync confirmed.",
			"linear": "Percentage sync enabled.", "unlink": "Ebook unlinked.",
		}[action]
		if isHTMX(r) {
			v.Notice = notice
			if action == "unlink" {
				v.ItemID = ""
			}
			s.renderAudiobookMatches(w, r, a, u, v, http.StatusOK)
			return
		}
		s.redirectWithFlash(w, r, v.url(v.ItemID, ""), notice, "")
		return
	case errors.Is(err, store.ErrNotFound), errors.Is(err, audiobookshelf.ErrNotFound):
		status, v.Problem = http.StatusNotFound, "The ebook or recording is no longer available."
	case errors.Is(err, store.ErrConflict):
		status, v.Problem = http.StatusConflict, "The link changed or that ebook is already linked. Check the current link before trying again."
	case errors.Is(err, store.ErrInvalidInput), errors.Is(err, audiobookshelf.ErrNoAlignment):
		status, v.Problem = http.StatusBadRequest, "These chapters cannot be confirmed. Choose another ebook."
	default:
		status, v.Problem = http.StatusServiceUnavailable, "Audiobookshelf is unavailable. Try again later."
	}
	s.renderAudiobookMatches(w, r, a, u, v, status)
}

func audioClock(seconds float64) string {
	total := int(seconds)
	if total < 0 {
		total = 0
	}
	if total >= 3600 {
		h := total / 3600
		m := (total % 3600) / 60
		s := total % 60
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", total/60, total%60)
}

func audioDuration(seconds float64) string {
	total := int(math.Round(seconds))
	if total <= 0 {
		return ""
	}
	h := total / 3600
	m := (total % 3600) / 60
	if h > 0 && m > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh", h)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%ds", total)
}

func audioCoverage(m audiobookshelf.Mapping) string {
	_, _, start, end := m.Coverage()
	return fmt.Sprintf("%.1f%%–%.1f%% of the ebook", 100*start, 100*end)
}

func audioSegmentBookSpan(seg audiobookshelf.Segment) string {
	return fmt.Sprintf("%.0f%%–%.0f%%", 100*seg.BookStart, 100*seg.BookEnd)
}

func audioSearchable(value string) bool {
	return value != "" && utf8.RuneCountInString(value) <= 256
}

func audioListeningSummary(p *audiobookshelf.Progress) string {
	if p == nil {
		return ""
	}
	if p.IsFinished {
		return "Finished"
	}
	if p.CurrentTime <= 0 && p.Progress <= 0 {
		return "Not started"
	}
	return fmt.Sprintf("%s (%s listened)", audioClock(p.CurrentTime), pctProgression(p.Progress))
}
