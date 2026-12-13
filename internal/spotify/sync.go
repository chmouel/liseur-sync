package spotify

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/auth"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/workident"
)

var ErrAnchor = errors.New("choose a time between the surrounding corrections")
var ErrAction = errors.New("invalid Spotify action or position")

type Anchor struct {
	Text  float64 `json:"text"`
	Audio int64   `json:"audio_ms"`
	Seq   int64   `json:"position_seq"`
}

type Timeline struct {
	Total   int64    `json:"total_ms"`
	Anchors []Anchor `json:"anchors,omitempty"`
}

func (t *Timeline) set(a Anchor) error {
	if !(a.Text >= 0 && a.Text <= 1) || a.Audio < 0 || a.Audio > t.Total {
		return ErrAnchor
	}
	i, found := slices.BinarySearchFunc(t.Anchors, a.Text, func(x Anchor, y float64) int { return cmp.Compare(x.Text, y) })
	end := i
	if found {
		end++
	}
	if i > 0 && t.Anchors[i-1].Audio >= a.Audio || end < len(t.Anchors) && t.Anchors[end].Audio <= a.Audio {
		return ErrAnchor
	}
	t.Anchors = slices.Replace(t.Anchors, i, end, a)
	return nil
}

// An explicit endpoint can trim an introduction or credits. Outside
// the corrected range clamp to the nearest mapped position.
func (t Timeline) interpolate(x float64, inverse bool) float64 {
	x0, y0 := 0., 0.
	for i := 0; i <= len(t.Anchors); i++ {
		a := Anchor{Text: 1, Audio: t.Total}
		if i < len(t.Anchors) {
			a = t.Anchors[i]
		} else if i > 0 && (t.Anchors[i-1].Text == 1 || t.Anchors[i-1].Audio == t.Total) {
			break
		}
		x1, y1 := a.Text, float64(a.Audio)
		if inverse {
			x1, y1 = y1, x1
		}
		if i == 0 && (x1 == 0 || y1 == 0) && x <= x1 {
			return y1
		}
		if x <= x1 {
			return y0 + (y1-y0)*(max(x, x0)-x0)/(x1-x0)
		}
		x0, y0 = x1, y1
	}
	return y0
}

func (t Timeline) TextToAudio(text float64) int64 {
	return int64(math.Round(t.interpolate(text, false)))
}

func (t Timeline) AudioToText(ms int64) float64 { return t.interpolate(float64(ms), true) }

type Place struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Offset   int64  `json:"offset_ms"`
	Absolute int64  `json:"absolute_ms"`
	URL      string `json:"url"`
}

type Snapshot struct {
	Timeline
	Edition              string    `json:"edition"`
	Chapters             []Chapter `json:"chapters,omitempty"`
	Listening            *Place    `json:"listening,omitempty"`
	Baseline             *Place    `json:"baseline,omitempty"`
	BaselineObservedOnly bool      `json:"baseline_observed_only,omitempty"`
	Synced               string    `json:"synced,omitempty"`
	Checked              string    `json:"checked,omitempty"`
	Problem              string    `json:"problem,omitempty"`
}

type Status struct {
	Snapshot
	Reading float64 `json:"reading"`
	Target  *Place  `json:"target,omitempty"`
	Played  bool    `json:"played"`
	Updated bool    `json:"updated"`
}

func Cached(link store.SpotifyBookLink, sha string, p float64) Status {
	var st Snapshot
	if json.Unmarshal([]byte(link.State), &st) != nil || st.Edition != sha {
		st = Snapshot{Edition: sha}
	}
	return Status{Snapshot: st, Reading: p, Target: st.at(st.TextToAudio(p))}
}

// ReadingPlace is the EPUB position in audio, even when Resume chose a later Spotify bookmark.
func (s Status) ReadingPlace() *Place {
	return s.at(s.TextToAudio(s.Reading))
}

func (s Snapshot) at(ms int64) *Place {
	var start int64
	for i, ch := range s.Chapters {
		if ms < start+ch.DurationMs || i == len(s.Chapters)-1 {
			offset := ms - start
			return &Place{ch.ID, ch.Name, offset, ms, fmt.Sprintf("https://open.spotify.com/episode/%s?t=%d", url.PathEscape(ch.ID), offset/1000)}
		}
		start += ch.DurationMs
	}
	return nil
}

type player struct {
	Item     struct{ ID, URI string }
	Progress *int64 `json:"progress_ms"`
}

// Only changes to a bookmark are evidence of listening. A stale,
// previously completed chapter must not win over a new partial one.
func (s *Snapshot) observe(chs []Chapter, live player) error {
	if len(chs) == 0 {
		return ErrNoChapters
	}
	var total, furthest, changed, current int64
	changed, current = -1, -1
	known := false
	same := len(chs) == len(s.Chapters)
	for i, c := range chs {
		if c.ID == "" || c.DurationMs <= 0 || c.DurationMs > math.MaxInt64-total {
			return ErrIncompletePagination
		}
		if same && (s.Chapters[i].ID != c.ID || s.Chapters[i].DurationMs != c.DurationMs) {
			same = false
		}
		if live.Progress != nil && (live.Item.ID == c.ID || live.Item.URI == "spotify:episode:"+c.ID || live.Item.URI == "spotify:chapter:"+c.ID) {
			current = total + min(c.DurationMs, max(0, *live.Progress))
		}
		if r := c.ResumePoint; r != nil {
			known = true
			pos := min(c.DurationMs, max(0, r.ResumePositionMs))
			if r.FullyPlayed {
				pos = c.DurationMs
			}
			if pos > 0 {
				furthest = total + pos
				if same {
					prev := s.Chapters[i].ResumePoint
					if prev == nil || *prev != *r {
						changed = furthest
					}
				}
			}
		}
		total += c.DurationMs
	}
	if !same {
		*s = Snapshot{Edition: s.Edition}
	}
	s.Total, s.Chapters = total, chs
	switch {
	case current >= 0:
		s.Listening = s.at(current)
	case !known:
		s.Listening = nil
	case same && changed >= 0:
		s.Listening = s.at(changed)
	case !same || s.Listening == nil:
		s.Listening = s.at(furthest)
	}
	return nil
}

func (s *Snapshot) moved() bool {
	p, b := s.Listening, s.Baseline
	if p == nil {
		return false
	}
	if b == nil || p.Absolute < b.Absolute {
		s.Baseline = p
		s.BaselineObservedOnly = b == nil
		return false
	}
	if p.Absolute > b.Absolute && (p.ID != b.ID || p.Absolute-b.Absolute >= 180000 || p.Absolute == s.Total) {
		s.Baseline = p
		return true
	}
	return false
}

type Command struct {
	Action  string   `json:"action"`
	Checked string   `json:"checked,omitempty"`
	Chapter string   `json:"chapter,omitempty"`
	Offset  int64    `json:"offset_ms,omitempty"`
	Index   int      `json:"index,omitempty"`
	Reading *float64 `json:"reading,omitempty"`
}

func (s *Status) correct(cmd Command, seq int64) error {
	if cmd.Checked == "" || cmd.Checked != s.Checked {
		return store.ErrConflict
	}
	switch cmd.Action {
	case "reset":
		s.Anchors = nil
	case "delete":
		if cmd.Index < 0 || cmd.Index >= len(s.Anchors) {
			return ErrAction
		}
		s.Anchors = slices.Delete(s.Anchors, cmd.Index, cmd.Index+1)
	case "align":
		if cmd.Reading == nil || *cmd.Reading != s.Reading {
			return store.ErrConflict
		}
		p := s.Listening
		if cmd.Chapter != "" {
			p = nil
			var start int64
			for _, c := range s.Chapters {
				if c.ID == cmd.Chapter && cmd.Offset >= 0 && cmd.Offset <= c.DurationMs {
					p = s.at(start + cmd.Offset)
					break
				}
				start += c.DurationMs
			}
		}
		if p == nil {
			return ErrAction
		}
		if err := s.set(Anchor{s.Reading, p.Absolute, seq}); err != nil {
			return err
		}
	}
	s.Baseline = s.Listening
	s.BaselineObservedOnly = false
	return nil
}

func (s *Service) Run(ctx context.Context, user, bookID string, cmd Command) (Status, error) {
	var st Status
	link, err := s.Store.SpotifyBookLink(ctx, user, bookID)
	if err != nil {
		return st, err
	}
	book, err := s.Store.CatalogBookByID(ctx, user, bookID)
	if err != nil {
		return st, err
	}
	if cmd.Action == "sync" || cmd.Action == "refresh" || cmd.Action == "import" {
		if _, err := workident.Ensure(ctx, s.Store, user, book, auth.NewSecret); err != nil {
			return st, err
		}
	}
	var rd store.WorkReading
	work, err := s.Store.UserBookWork(ctx, user, bookID)
	if err == nil {
		rows, err := s.Store.WorkReadings(ctx, user, []string{work.WorkID})
		if err != nil {
			return st, err
		}
		rd = rows[work.WorkID]
	} else if !errors.Is(err, store.ErrNotFound) {
		return st, err
	}
	st = Cached(link, book.ContentSHA256, rd.Progression)
	if cmd.Action == "status" || cmd.Action == "poll" && rd.Resolve() != reading.StatusReading {
		return st, nil
	}
	if cmd.Action == "import" {
		if cmd.Checked == "" || cmd.Checked != st.Checked || cmd.Reading == nil || *cmd.Reading != rd.Progression || st.Listening == nil {
			return st, store.ErrConflict
		}
	}
	var op *store.Op
	save := func() error {
		data, err := json.Marshal(st.Snapshot)
		if err != nil {
			return err
		}
		return s.Store.SaveSpotifyState(ctx, link, book.ContentSHA256, string(data), op, rd.NewestSeq())
	}
	switch cmd.Action {
	case "align", "delete", "reset":
		if err := st.correct(cmd, rd.PositionSeq); err != nil {
			return st, err
		}
		st.Checked = time.Now().UTC().Format(time.RFC3339Nano)
	case "import":
		op, err = s.position(ctx, book, link, work.WorkID, &st, true)
		if err != nil {
			return st, err
		}
		st.Baseline = st.Listening
		st.BaselineObservedOnly = false
		st.Checked = time.Now().UTC().Format(time.RFC3339Nano)
		st.Synced = st.Checked
	case "check", "sync", "poll", "refresh", "resume", "resume-reading":
		token, client, err := s.accessToken(ctx, user)
		var chs []Chapter
		if err == nil {
			chs, err = client.AudiobookChapters(ctx, token, link.SpotifyAudiobookID)
		}
		if err == nil {
			var live player
			liveErr := client.getJSON(ctx, token, client.apiBase()+"/v1/me/player?additional_types=episode", &live)
			if errors.Is(liveErr, ErrRateLimited) {
				err = liveErr
			} else {
				err = st.observe(chs, live)
			}
		}
		if err != nil {
			st.Problem = "Cannot read Spotify chapters. Check access and reconnect."
			if errors.Is(err, ErrRateLimited) {
				st.Problem = err.Error()
			}
			_ = save()
			return st, err
		}
		st.Checked = time.Now().UTC().Format(time.RFC3339Nano)
		st.Problem = ""
		if st.Listening == nil {
			st.Problem = "No bookmark available. Choose a chapter and time to align."
		}
		if cmd.Action == "poll" || cmd.Action == "sync" || cmd.Action == "refresh" {
			st.Synced = st.Checked
			shouldImport := cmd.Action == "sync" || cmd.Action == "poll" && st.moved()
			if cmd.Action == "refresh" && st.Listening != nil {
				// The first hourly observation remembers the bookmark without applying it.
				// After reconciliation, an unchanged bookmark must not undo an EPUB rewind.
				shouldImport = st.Baseline == nil || st.BaselineObservedOnly || st.Listening.Absolute > st.Baseline.Absolute
			}
			if shouldImport || cmd.Action == "refresh" && st.Listening != nil {
				st.Baseline = st.Listening
				st.BaselineObservedOnly = false
			}
			if shouldImport {
				op, err = s.position(ctx, book, link, work.WorkID, &st, false)
				if err != nil {
					return st, err
				}
			}
		}
		st.Target = st.ReadingPlace()
		if strings.HasPrefix(cmd.Action, "resume") {
			if cmd.Action == "resume" && st.Listening != nil && st.Listening.Absolute > st.Target.Absolute {
				st.Target = st.Listening
			}
			if err := save(); err != nil {
				return st, err
			}
			st.Played = client.play(ctx, token, *st.Target) == nil
			return st, nil
		}
	default:
		return st, ErrAction
	}
	st.Target = st.ReadingPlace()
	return st, save()
}

func (s *Service) LastSync(ctx context.Context, user string) string {
	pairs, err := s.Store.SpotifyPairs(ctx, user)
	if err != nil {
		return ""
	}
	var last string
	for _, pair := range pairs {
		var info struct{ Synced string }
		if json.Unmarshal([]byte(pair.State), &info) == nil {
			last = max(last, info.Synced)
		}
	}
	return last
}

func (s *Service) Poll(ctx context.Context, user string) error {
	pairs, err := s.Store.SpotifyPairs(ctx, user)
	if err != nil {
		return err
	}
	var last error
	for _, pair := range pairs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, err := s.Run(ctx, pair.UserID, pair.BookID, Command{Action: "poll"}); err != nil {
			// A rate limit belongs to one Spotify application, not
			// to the poll: that client's ready() already holds back
			// its own requests, so other readers can still sync.
			last = err
		}
	}
	return last
}

func (s *Service) position(ctx context.Context, book store.CatalogBook, link store.SpotifyBookLink, workID string, st *Status, back bool) (*store.Op, error) {
	p := st.Listening
	if p == nil {
		return nil, nil
	}
	progress := st.AudioToText(p.Absolute)
	if progress == st.Reading || progress < st.Reading && !back {
		return nil, nil
	}
	_, resources, err := s.bookAnchors(ctx, book)
	if err != nil {
		return nil, err
	}
	mapping := audiomap.LinearMapping(resources, 1)
	_, seg, ok := mapping.ToBook(progress)
	if !ok {
		return nil, ErrOutsideMapping
	}
	loc, err := mapping.LocatorAt(progress, seg, false)
	if err != nil {
		return nil, err
	}
	st.Reading = progress
	st.Updated = true
	return &store.Op{
		OpID:   DeterministicOpID(link.UserID, book.ContentSHA256, link.SpotifyAudiobookID, p.ID, p.Offset, st.Checked),
		WorkID: workID, EditionSHA: &book.ContentSHA256, ClientTS: time.Now().UTC(),
		Progression: progress, LocatorJSON: loc, Origin: store.OriginNative, Coverage: store.CoverageFull,
	}, nil
}
