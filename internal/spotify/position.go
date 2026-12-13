package spotify

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/chmouel/liseur-sync/internal/audiomap"
	"github.com/chmouel/liseur-sync/internal/store"
)

var (
	ErrNoChapters     = errors.New("spotify audiobook has no chapters")
	ErrOutsideMapping = errors.New("selected Spotify chapter is outside the mapped range of this ebook")
)

// SelectionKind describes what listening progress was found in Spotify.
type SelectionKind string

const (
	SelectionNoProgress      SelectionKind = "none"
	SelectionSinglePartial   SelectionKind = "single_partial"
	SelectionMultiplePartial SelectionKind = "multiple_partial"
	SelectionAfterCompleted  SelectionKind = "after_completed"
	SelectionFinished        SelectionKind = "finished"
)

// Candidate is one Spotify chapter position that could be applied to the ebook.
type Candidate struct {
	ChapterIndex       int
	ChapterID          string
	ChapterName        string
	DurationMs         int64
	ResumePositionMs   int64
	AudioOffsetSec     float64
	AfterCompletedName string
	Finished           bool
}

// Selection is the set of candidate positions extracted from Spotify chapters.
type Selection struct {
	Kind          SelectionKind
	Candidates    []Candidate
	SelectedIndex int
}

// MappedPosition is the ebook destination computed from a Spotify Candidate.
type MappedPosition struct {
	Progression  float64
	LocatorJSON  []byte
	EbookChapter string
	Coverage     store.Coverage
}

// BuildAudioChapters converts Spotify chapters with durations into
// cumulative timed audiomap.Chapters and total duration in seconds.
func BuildAudioChapters(chapters []Chapter) ([]audiomap.Chapter, float64, error) {
	if len(chapters) == 0 {
		return nil, 0, ErrNoChapters
	}
	out := make([]audiomap.Chapter, 0, len(chapters))
	var cumMs int64
	for _, ch := range chapters {
		if ch.DurationMs <= 0 {
			return nil, 0, fmt.Errorf("spotify chapter %q has non-positive duration", ch.Name)
		}
		startSec := float64(cumMs) / 1000.0
		cumMs += ch.DurationMs
		endSec := float64(cumMs) / 1000.0
		out = append(out, audiomap.Chapter{
			Title: ch.Name,
			Start: startSec,
			End:   endSec,
		})
	}
	return out, float64(cumMs) / 1000.0, nil
}

// SelectCandidates inspects chapter resume_points and picks the best
// resume candidate(s) for the reader.
func SelectCandidates(chapters []Chapter) Selection {
	var partial []Candidate
	lastDone := -1
	var lastDoneStartMs int64
	var cumMs int64

	starts := make([]int64, len(chapters))
	for i, ch := range chapters {
		starts[i] = cumMs
		if ch.ResumePoint != nil {
			if ch.ResumePoint.FullyPlayed {
				lastDone = i
				lastDoneStartMs = cumMs
			} else if ch.ResumePoint.ResumePositionMs > 0 {
				pos := ch.ResumePoint.ResumePositionMs
				if ch.DurationMs > 0 && pos > ch.DurationMs {
					pos = ch.DurationMs
				}
				partial = append(partial, Candidate{
					ChapterIndex:     i,
					ChapterID:        ch.ID,
					ChapterName:      ch.Name,
					DurationMs:       ch.DurationMs,
					ResumePositionMs: pos,
					AudioOffsetSec:   float64(cumMs+pos) / 1000.0,
				})
			}
		}
		if ch.DurationMs > 0 {
			cumMs += ch.DurationMs
		}
	}

	if len(partial) == 1 {
		return Selection{
			Kind:          SelectionSinglePartial,
			Candidates:    partial,
			SelectedIndex: 0,
		}
	}
	if len(partial) > 1 {
		return Selection{
			Kind:          SelectionMultiplePartial,
			Candidates:    partial,
			SelectedIndex: len(partial) - 1, // default to furthest partial chapter
		}
	}
	if lastDone >= 0 {
		if lastDone+1 < len(chapters) {
			next := chapters[lastDone+1]
			return Selection{
				Kind: SelectionAfterCompleted,
				Candidates: []Candidate{{
					ChapterIndex:       lastDone + 1,
					ChapterID:          next.ID,
					ChapterName:        next.Name,
					DurationMs:         next.DurationMs,
					ResumePositionMs:   0,
					AudioOffsetSec:     float64(starts[lastDone+1]) / 1000.0,
					AfterCompletedName: chapters[lastDone].Name,
				}},
				SelectedIndex: 0,
			}
		}
		done := chapters[lastDone]
		return Selection{
			Kind: SelectionFinished,
			Candidates: []Candidate{{
				ChapterIndex:     lastDone,
				ChapterID:        done.ID,
				ChapterName:      done.Name,
				DurationMs:       done.DurationMs,
				ResumePositionMs: done.DurationMs,
				AudioOffsetSec:   float64(lastDoneStartMs+done.DurationMs) / 1000.0,
				Finished:         true,
			}},
			SelectedIndex: 0,
		}
	}
	return Selection{Kind: SelectionNoProgress}
}

// AlignCandidate maps one Spotify Candidate through an audiomap.Mapping
// into an ebook progression and Readium locator, preserving the
// partial-recording progression cap.
func AlignCandidate(m audiomap.Mapping, cand Candidate) (MappedPosition, error) {
	prog, seg, ok := m.ToBook(cand.AudioOffsetSec)
	if !ok {
		return MappedPosition{}, ErrOutsideMapping
	}
	if cand.Finished && m.FullNarrative {
		prog = 1.0
	}
	atHead := cand.ResumePositionMs == 0
	loc, err := m.LocatorAt(prog, seg, atHead)
	if err != nil {
		return MappedPosition{}, err
	}
	cov := store.CoveragePartial
	if m.FullNarrative {
		cov = store.CoverageFull
	}
	title := seg.Title
	if title == "" {
		title = seg.Label
	}
	return MappedPosition{
		Progression:  prog,
		LocatorJSON:  loc,
		EbookChapter: title,
		Coverage:     cov,
	}, nil
}

// DeterministicOpID derives a stable op_id for a Spotify resume write.
// previewToken identifies the preview the reader confirmed: a retry of
// the same preview is an idempotent duplicate in the op log, while a
// fresh preview of an unchanged bookmark carries a different timestamp
// and payload and so needs an op_id of its own.
func DeterministicOpID(userID, editionSHA, audiobookID, chapterID string, resumeMs int64, previewToken string) string {
	raw := fmt.Sprintf("%s:%s:%s:%s:%d:%s", userID, editionSHA, audiobookID, chapterID, resumeMs, previewToken)
	sum := sha256.Sum256([]byte(raw))
	return "spotify:" + hex.EncodeToString(sum[:16])
}
