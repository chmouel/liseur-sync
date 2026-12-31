package webui

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/insights"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

const customRecapSpan = "custom"
const recapMinMinutes = 30

var recapPresets = []struct{ Value, Label string }{
	{string(insights.SpanThisYear), "This year"},
	{"last_year", "Last year"},
	{string(insights.Span365Days), "Last 365 days"},
	{string(insights.SpanThisMonth), "This month"},
	{"last_month", "Last month"},
}

type recapView struct {
	Span, From, To, Today string
	Title, Dates, Problem string
	Time                  string
	ActiveDays, Streak    int
	Rhythm                barChart
	Books                 []recapBook
}

type recapBook struct {
	Title, Author string
	Href, Cover   string
	Time          string
	Finished      bool
}

func recapWindow(q url.Values, now time.Time, loc *time.Location) (recapView, insights.Window) {
	today := now.In(loc)
	v := recapView{Span: q.Get("span"), Today: today.Format(insights.DayFormat)}
	var win insights.Window
	switch v.Span {
	case customRecapSpan:
		v.From, v.To = q.Get("from"), q.Get("to")
		from, errFrom := time.Parse(insights.DayFormat, v.From)
		to, errTo := time.Parse(insights.DayFormat, v.To)
		if errFrom != nil || errTo != nil || from.Year() < 1 || to.Before(from) || v.To > v.Today {
			v.Problem = "Choose a start and end date in order, through today."
			return v, win
		}
		win = insights.DayWindow(from, to, loc)
		if win.Days() > insights.MaxRangeDays {
			v.Problem = "Choose a range of up to ten years."
			return v, insights.Window{}
		}
	case "last_year":
		first := time.Date(today.Year()-1, 1, 1, 0, 0, 0, 0, loc)
		win = insights.DayWindow(first, first.AddDate(1, 0, -1), loc)
		v.Title = fmt.Sprintf("Books read in %d", first.Year())
	case "last_month":
		month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
		first := month.AddDate(0, -1, 0)
		win = insights.DayWindow(first, month.AddDate(0, 0, -1), loc)
		v.Title = "Books read in " + first.Format("January 2006")
	case string(insights.SpanThisMonth):
		win = insights.SpanThisMonth.Window(now, loc)
		v.Title = "Books read in " + today.Format("January 2006")
	case string(insights.Span365Days):
		win = insights.Span365Days.Window(now, loc)
	default:
		v.Span = string(insights.SpanThisYear)
		win = insights.SpanThisYear.Window(now, loc)
		v.Title = fmt.Sprintf("Books read in %d", today.Year())
	}
	if v.Title == "" {
		v.Title = "Books read"
	}
	v.From, v.To = win.FromDay(), win.ToDay()
	from, _ := time.Parse(insights.DayFormat, v.From)
	to, _ := time.Parse(insights.DayFormat, v.To)
	v.Dates = from.Format("2 January 2006")
	if v.From != v.To {
		if from.Year() == to.Year() {
			v.Dates = from.Format("2 January")
		}
		v.Dates += " – " + to.Format("2 January 2006")
	}
	return v, win
}

func (s *Server) handleRecap(w http.ResponseWriter, r *http.Request, a store.AuthSession, u *store.User) {
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, now := r.Context(), time.Now()
	snapshot, err := s.St.StatisticsSnapshot(ctx, u.ID, nil)
	if err != nil {
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	loc := userLoc(&store.User{Timezone: snapshot.Timezone})
	v, win := recapWindow(r.URL.Query(), now, loc)
	if v.Problem != "" {
		fragmentHTML(w)
		w.WriteHeader(http.StatusBadRequest)
	} else {
		stats, err := insights.Build(snapshot, win, now)
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		links, err := s.St.WorkBookLinks(ctx, u.ID)
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		var works []insights.Work
		var bookIDs []string
		for _, work := range stats.ByWork {
			link := links[work.WorkID]
			if link.BookID == "" {
				continue
			}
			choice := snapshot.Readings[work.WorkID]
			markedFinished := choice.Choice == store.ReadingStatusFinished &&
				!choice.ChoiceAt.IsZero() && win.HoldsDay(choice.ChoiceAt.In(loc).Format(insights.DayFormat))
			// Adding sessions in fractional minutes can leave a 30-minute total just below 30.
			if !markedFinished && work.TotalActiveMinutes < recapMinMinutes-1e-9 {
				continue
			}
			works = append(works, work)
			bookIDs = append(bookIDs, link.BookID)
		}
		slices.SortFunc(works, func(a, b insights.Work) int {
			return cmp.Or(cmp.Compare(b.TotalActiveMinutes, a.TotalActiveMinutes), cmp.Compare(a.WorkID, b.WorkID))
		})
		edits := s.personalEdits(ctx, u.ID, bookIDs)
		for _, work := range works {
			link := links[work.WorkID]
			title := cmp.Or(strings.TrimSpace(work.Title), strings.TrimSpace(link.Title))
			title = strings.TrimSpace(store.OverrideTitle(edits[link.BookID], title))
			if title == "" {
				continue
			}
			book := recapBook{
				Title: title, Author: work.Author,
				Href:     "works/" + url.PathEscape(work.WorkID),
				Cover:    "books/" + url.PathEscape(link.BookID) + "/cover?placeholder=none",
				Finished: work.Status == reading.StatusFinished,
			}
			if work.TotalActiveMinutes > 0 {
				book.Time = readingMinutes(work.TotalActiveMinutes)
			}
			v.Books = append(v.Books, book)
		}
		if stats.Summary.TotalActiveMinutes > 0 {
			v.Time = readingMinutes(stats.Summary.TotalActiveMinutes)
			v.Rhythm = recapRhythm(stats.Days, win, now, loc)
		}
		v.ActiveDays, v.Streak = recapActivity(stats.Days)
	}
	recapPage(relPrefix(r.URL.Path), uiCtx(r, u), csrfFor(a), v).Render(ctx, w)
}

func recapRhythm(days []insights.Day, win insights.Window, now time.Time, loc *time.Location) barChart {
	bucket := insights.BucketDay
	switch n := win.Days(); {
	case n > 730:
		bucket = insights.BucketYear
	case n > 93:
		bucket = insights.BucketMonth
	case n > insights.MaxBarDays:
		bucket = insights.BucketWeek
	}
	minutes := make(map[string]float64, len(days))
	for _, day := range days {
		minutes[day.Date] = day.Minutes
	}
	return layOutBars(daySeries(win, minutes, now, loc), bucket)
}

// Only days inside the recap count toward its longest streak.
func recapActivity(days []insights.Day) (active, longest int) {
	var next time.Time
	run := 0
	for _, day := range days {
		if day.Minutes <= 0 && day.Pages <= 0 {
			continue
		}
		date, _ := time.Parse(insights.DayFormat, day.Date)
		if !date.Equal(next) {
			run = 0
		}
		run++
		active++
		longest = max(run, longest)
		next = date.AddDate(0, 0, 1)
	}
	return active, longest
}
