package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestEncryptDecryptToken(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 7)
	}
	ct, err := EncryptToken(key, "refresh-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ct), "refresh-secret-value") {
		t.Fatal("ciphertext contains plaintext")
	}
	got, err := DecryptToken(key, ct)
	if err != nil {
		t.Fatal(err)
	}
	if got != "refresh-secret-value" {
		t.Fatalf("got %q, want refresh-secret-value", got)
	}

	// Wrong key fails.
	badKey := append([]byte(nil), key...)
	badKey[0] ^= 0xff
	if _, err := DecryptToken(badKey, ct); err == nil {
		t.Fatal("expected error with wrong key")
	}
	// Tampered ciphertext fails.
	tampered := append([]byte(nil), ct...)
	tampered[len(tampered)-1] ^= 0x01
	if _, err := DecryptToken(key, tampered); err == nil {
		t.Fatal("expected error with tampered ciphertext")
	}
}

func TestParseAudiobookID(t *testing.T) {
	const id = "2PrNvlto13ivFjDSF0ltuI"
	valid := []string{
		id,
		"spotify:audiobook:" + id,
		"spotify:show:" + id,
		"https://open.spotify.com/audiobook/" + id,
		"https://open.spotify.com/audiobook/" + id + "?si=abcdef",
		"https://open.spotify.com/intl-fr/audiobook/" + id + "?si=123",
		"https://open.spotify.com/show/" + id,
	}
	for _, in := range valid {
		got, err := ParseAudiobookID(in)
		if err != nil || got != id {
			t.Fatalf("ParseAudiobookID(%q) = %q, %v; want %q", in, got, err, id)
		}
	}
	invalid := []string{
		"",
		"not-an-id",
		"https://evil.example.com/audiobook/" + id,
		"https://open.spotify.com/track/" + id,
		"https://open.spotify.com/audiobook/too-short",
		"spotify:track:" + id,
	}
	for _, in := range invalid {
		if got, err := ParseAudiobookID(in); err == nil {
			t.Fatalf("ParseAudiobookID(%q) succeeded with %q, want error", in, got)
		}
	}
}

func TestClientPaginationAndErrors(t *testing.T) {
	const abID = "2PrNvlto13ivFjDSF0ltuI"

	t.Run("paginates all pages", func(t *testing.T) {
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer tok-1" {
				http.Error(w, "unauth", http.StatusUnauthorized)
				return
			}
			switch r.URL.RawQuery {
			case "limit=50":
				next := srv.URL + "/v1/audiobooks/" + abID + "/chapters?offset=2&limit=50"
				_ = json.NewEncoder(w).Encode(map[string]any{
					"total": 3,
					"next":  next,
					"items": []Chapter{
						{ID: "c1", Name: "Chapitre 1", DurationMs: 60000, ResumePoint: &ResumePoint{FullyPlayed: true}},
						{ID: "c2", Name: "Chapitre 2", DurationMs: 60000, ResumePoint: &ResumePoint{ResumePositionMs: 30000}},
					},
				})
			case "offset=2&limit=50":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"total": 3,
					"next":  nil,
					"items": []Chapter{
						{ID: "c3", Name: "Chapitre 3", DurationMs: 60000, ResumePoint: &ResumePoint{}},
					},
				})
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		c := NewClient("cid")
		c.APIBase = srv.URL
		chapters, err := c.AudiobookChapters(context.Background(), "tok-1", abID)
		if err != nil {
			t.Fatal(err)
		}
		if len(chapters) != 3 {
			t.Fatalf("len(chapters) = %d, want 3", len(chapters))
		}
	})

	t.Run("rejects incomplete pagination", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 5,
				"next":  nil,
				"items": []Chapter{{ID: "c1", Name: "Chapitre 1", DurationMs: 60000}},
			})
		}))
		defer srv.Close()

		c := NewClient("cid")
		c.APIBase = srv.URL
		if _, err := c.AudiobookChapters(context.Background(), "tok", abID); !errors.Is(err, ErrIncompletePagination) {
			t.Fatalf("got %v, want ErrIncompletePagination", err)
		}
	})

	t.Run("rejects inconsistent totals, duplicates and overshoot", func(t *testing.T) {
		pages := func(first, second map[string]any) *Client {
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RawQuery == "limit=50" {
					first["next"] = srv.URL + "/v1/audiobooks/" + abID + "/chapters?offset=1&limit=50"
					_ = json.NewEncoder(w).Encode(first)
					return
				}
				_ = json.NewEncoder(w).Encode(second)
			}))
			t.Cleanup(srv.Close)
			c := NewClient("cid")
			c.APIBase = srv.URL
			return c
		}
		item := func(id string) []Chapter { return []Chapter{{ID: id, Name: id, DurationMs: 60000}} }
		cases := map[string]*Client{
			"later page total differs": pages(
				map[string]any{"total": 2, "items": item("c1")},
				map[string]any{"total": 3, "next": nil, "items": item("c2")}),
			"duplicate chapter id": pages(
				map[string]any{"total": 2, "items": item("c1")},
				map[string]any{"total": 2, "next": nil, "items": item("c1")}),
			"more chapters than declared": pages(
				map[string]any{"total": 1, "items": item("c1")},
				map[string]any{"total": 1, "next": nil, "items": item("c2")}),
		}
		for name, c := range cases {
			if _, err := c.AudiobookChapters(context.Background(), "tok", abID); !errors.Is(err, ErrIncompletePagination) {
				t.Errorf("%s: got %v, want ErrIncompletePagination", name, err)
			}
		}
	})

	t.Run("rejects cross-host next URL", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 2,
				"next":  "https://evil.example.com/v1/audiobooks/" + abID + "/chapters?offset=1",
				"items": []Chapter{{ID: "c1", Name: "Chapitre 1", DurationMs: 60000}},
			})
		}))
		defer srv.Close()

		c := NewClient("cid")
		c.APIBase = srv.URL
		if _, err := c.AudiobookChapters(context.Background(), "tok", abID); !errors.Is(err, ErrIncompletePagination) {
			t.Fatalf("got %v, want ErrIncompletePagination", err)
		}
	})

	t.Run("handles 401, 429, and invalid_grant refresh", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/token":
				if err := r.ParseForm(); err == nil && r.FormValue("refresh_token") == "expired-rt" {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
					return
				}
				_ = json.NewEncoder(w).Encode(TokenResponse{
					AccessToken:  "fresh-at",
					RefreshToken: "rotated-rt",
					ExpiresIn:    3600,
				})
			case "/v1/audiobooks/" + abID:
				if r.Header.Get("Authorization") == "Bearer expired" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				w.Header().Set("Retry-After", "12")
				w.WriteHeader(http.StatusTooManyRequests)
			}
		}))
		defer srv.Close()

		c := NewClient("cid")
		c.AccountsBase = srv.URL
		c.APIBase = srv.URL

		if _, err := c.RefreshToken(context.Background(), "expired-rt"); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("expired refresh = %v, want ErrUnauthorized", err)
		}
		tok, err := c.RefreshToken(context.Background(), "good-rt")
		if err != nil || tok.AccessToken != "fresh-at" || tok.RefreshToken != "rotated-rt" {
			t.Fatalf("good refresh = %+v, %v", tok, err)
		}
		if _, err := c.Audiobook(context.Background(), "expired", abID); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("401 = %v, want ErrUnauthorized", err)
		}
		_, err = c.Audiobook(context.Background(), "fresh-at", abID)
		var rle RateLimitError
		if !errors.As(err, &rle) || rle.RetryAfter != 12*time.Second {
			t.Fatalf("429 = %v, want RateLimitError(12s)", err)
		}
	})
}

func TestSelectCandidates(t *testing.T) {
	t.Run("missing resume points yields no progress", func(t *testing.T) {
		sel := SelectCandidates([]Chapter{
			{ID: "c1", Name: "Chapitre 1", DurationMs: 60000},
			{ID: "c2", Name: "Chapitre 2", DurationMs: 60000, ResumePoint: &ResumePoint{}},
		})
		if sel.Kind != SelectionNoProgress {
			t.Fatalf("Kind = %s, want none", sel.Kind)
		}
	})

	t.Run("single partial chapter", func(t *testing.T) {
		sel := SelectCandidates([]Chapter{
			{ID: "c0", Name: "Prologue", DurationMs: 60000, ResumePoint: &ResumePoint{FullyPlayed: true}},
			{ID: "c1", Name: "Chapitre 1", DurationMs: 120000, ResumePoint: &ResumePoint{ResumePositionMs: 45000}},
			{ID: "c2", Name: "Chapitre 2", DurationMs: 120000, ResumePoint: &ResumePoint{}},
		})
		if sel.Kind != SelectionSinglePartial || len(sel.Candidates) != 1 {
			t.Fatalf("sel = %+v", sel)
		}
		if sel.Candidates[0].ChapterID != "c1" || sel.Candidates[0].AudioOffsetSec != 105 {
			t.Fatalf("cand = %+v", sel.Candidates[0])
		}
	})

	t.Run("multiple partial chapters defaults to furthest", func(t *testing.T) {
		sel := SelectCandidates([]Chapter{
			{ID: "c1", Name: "Chapitre 1", DurationMs: 100000, ResumePoint: &ResumePoint{ResumePositionMs: 20000}},
			{ID: "c2", Name: "Chapitre 2", DurationMs: 100000, ResumePoint: &ResumePoint{ResumePositionMs: 50000}},
		})
		if sel.Kind != SelectionMultiplePartial || len(sel.Candidates) != 2 || sel.SelectedIndex != 1 {
			t.Fatalf("sel = %+v", sel)
		}
	})

	t.Run("completed chapter resumes at start of next", func(t *testing.T) {
		sel := SelectCandidates([]Chapter{
			{ID: "c1", Name: "Chapitre 1", DurationMs: 60000, ResumePoint: &ResumePoint{FullyPlayed: true}},
			{ID: "c2", Name: "Chapitre 2", DurationMs: 60000, ResumePoint: &ResumePoint{}},
		})
		if sel.Kind != SelectionAfterCompleted || len(sel.Candidates) != 1 {
			t.Fatalf("sel = %+v", sel)
		}
		if sel.Candidates[0].ChapterID != "c2" || sel.Candidates[0].ResumePositionMs != 0 || sel.Candidates[0].AfterCompletedName != "Chapitre 1" {
			t.Fatalf("cand = %+v", sel.Candidates[0])
		}
	})
}

func TestAlignChaptersMappingAndCaps(t *testing.T) {
	bookChaps := []audiomap.BookChapter{
		{Title: "Chapter 1", Href: "ch1.xhtml", Start: 0.1, End: 0.4},
		{Title: "Chapter 2", Href: "ch2.xhtml", Start: 0.4, End: 0.7},
		{Title: "Chapter 3", Href: "ch3.xhtml", Start: 0.7, End: 1.0},
	}
	resources := []audiomap.Resource{
		{Href: "intro.xhtml", Start: 0.0, End: 0.1},
		{Href: "ch1.xhtml", Start: 0.1, End: 0.4},
		{Href: "ch2.xhtml", Start: 0.4, End: 0.7},
		{Href: "ch3.xhtml", Start: 0.7, End: 1.0},
	}

	t.Run("intro chapter outside range and matched chapter produces locator", func(t *testing.T) {
		spChaps := []Chapter{
			{ID: "c0", Name: "Introduction", DurationMs: 60000, ResumePoint: &ResumePoint{ResumePositionMs: 30000}},
			{ID: "c1", Name: "Chapter 1", DurationMs: 100000},
			{ID: "c2", Name: "Chapter 2", DurationMs: 100000, ResumePoint: &ResumePoint{ResumePositionMs: 50000}},
			{ID: "c3", Name: "Chapter 3", DurationMs: 100000},
		}
		audioChaps, dur, err := BuildAudioChapters(spChaps)
		if err != nil {
			t.Fatal(err)
		}
		m, err := audiomap.Align(bookChaps, resources, audioChaps, dur)
		if err != nil {
			t.Fatal(err)
		}
		sel := SelectCandidates(spChaps)
		if len(sel.Candidates) != 2 {
			t.Fatalf("candidates = %d, want 2", len(sel.Candidates))
		}
		// Intro is outside mapped range.
		if _, err := AlignCandidate(m, sel.Candidates[0]); !errors.Is(err, ErrOutsideMapping) {
			t.Fatalf("intro alignment = %v, want ErrOutsideMapping", err)
		}
		// Halfway through Chapter 2 -> 0.55 totalProgression in ch2.xhtml.
		mp, err := AlignCandidate(m, sel.Candidates[1])
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(mp.Progression-0.55) > 0.001 {
			t.Fatalf("progression = %v, want ~0.55", mp.Progression)
		}
		if mp.Coverage != store.CoverageFull || !strings.Contains(string(mp.LocatorJSON), "ch2.xhtml") {
			t.Fatalf("mapped = %+v, loc=%s", mp, string(mp.LocatorJSON))
		}
	})

	t.Run("partial recording preserves 0.998 cap", func(t *testing.T) {
		// Recording only covers Chapters 2 and 3.
		spChaps := []Chapter{
			{ID: "c2", Name: "Chapter 2", DurationMs: 100000, ResumePoint: &ResumePoint{FullyPlayed: true}},
			{ID: "c3", Name: "Chapter 3", DurationMs: 100000, ResumePoint: &ResumePoint{FullyPlayed: true}},
		}
		audioChaps, dur, err := BuildAudioChapters(spChaps)
		if err != nil {
			t.Fatal(err)
		}
		m, err := audiomap.Align(bookChaps, resources, audioChaps, dur)
		if err != nil {
			t.Fatal(err)
		}
		if m.FullNarrative {
			t.Fatal("expected partial recording (FullNarrative == false)")
		}
		sel := SelectCandidates(spChaps)
		mp, err := AlignCandidate(m, sel.Candidates[0])
		if err != nil {
			t.Fatal(err)
		}
		if mp.Progression > 0.998 {
			t.Fatalf("partial recording progression %v exceeded 0.998 cap", mp.Progression)
		}
		if mp.Coverage != store.CoveragePartial {
			t.Fatalf("coverage = %q, want partial", mp.Coverage)
		}
	})

	t.Run("unmatched chapters fail alignment cleanly", func(t *testing.T) {
		spChaps := []Chapter{
			{ID: "c1", Name: "Track Alpha", DurationMs: 100000},
			{ID: "c2", Name: "Track Beta", DurationMs: 100000},
		}
		audioChaps, dur, err := BuildAudioChapters(spChaps)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := audiomap.Align(bookChaps, resources, audioChaps, dur); !errors.Is(err, audiomap.ErrNoAlignment) {
			t.Fatalf("got %v, want ErrNoAlignment", err)
		}
	})
}

func TestDeterministicOpID(t *testing.T) {
	a := DeterministicOpID("u1", "sha1", "ab1", "ch1", 12345, "tok1")
	b := DeterministicOpID("u1", "sha1", "ab1", "ch1", 12345, "tok1")
	c := DeterministicOpID("u1", "sha1", "ab1", "ch1", 12346, "tok1")
	d := DeterministicOpID("u1", "sha1", "ab1", "ch1", 12345, "tok2")
	if a != b {
		t.Fatalf("same inputs produced different op IDs: %q vs %q", a, b)
	}
	if a == c {
		t.Fatalf("different inputs collided: %q", a)
	}
	if a == d {
		t.Fatalf("a fresh preview of the same bookmark reused op id %q", a)
	}
	if !strings.HasPrefix(a, "spotify:") {
		t.Fatalf("unexpected prefix: %q", a)
	}
}
