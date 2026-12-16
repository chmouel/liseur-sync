//go:build unix

package content

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/chmouel/liseur-sync/internal/m4b"
	"github.com/chmouel/liseur-sync/internal/metadata"
	"github.com/chmouel/liseur-sync/internal/store"
)

func scanRecording(dir string, tracks []ScannedFile) ScannedAudiobook {
	order := collate.New(language.Und, collate.Numeric)
	slices.SortStableFunc(tracks, func(a, b ScannedFile) int { return order.CompareString(a.RelativePath, b.RelativePath) })
	return ScannedAudiobook{RelativePath: dir, Tracks: tracks}
}

func readRecording(ctx context.Context, root string, recording ScannedAudiobook, prior store.KnownAudiobook) (store.ObservedAudiobook, error) {
	var cached []store.AudiobookTrack
	if len(prior.TracksJSON) > 0 {
		if err := json.Unmarshal(prior.TracksJSON, &cached); err != nil {
			return store.ObservedAudiobook{}, err
		}
	}
	obs := store.ObservedAudiobook{RelativePath: recording.RelativePath}
	tracks := make([]store.AudiobookTrack, 0, len(recording.Tracks))
	chapters := make([]m4b.Chapter, 0, len(recording.Tracks))
	digest := sha256.New()
	for i, file := range recording.Tracks {
		name := path.Base(file.RelativePath)
		if !utf8.ValidString(name) {
			return store.ObservedAudiobook{}, ErrUnsafePath
		}
		track := store.AudiobookTrack{Name: name, Size: file.SizeBytes, MTime: file.ModifiedAt}
		if i < len(cached) && cached[i].Name == name && cached[i].Size == track.Size && cached[i].MTime.Equal(track.MTime) {
			track = cached[i]
		} else if err := readTrack(ctx, root, file.RelativePath, &track); err != nil {
			return store.ObservedAudiobook{}, err
		}
		// Transcribe identifies a recording by hashing the ordered binary digests.
		hash, err := hex.DecodeString(track.SHA256)
		if err != nil {
			return store.ObservedAudiobook{}, err
		}
		digest.Write(hash)
		tracks = append(tracks, track)
		start := obs.DurationSeconds
		obs.DurationSeconds += track.Duration
		obs.SizeBytes += track.Size
		if track.MTime.After(obs.MTime) {
			obs.MTime = track.MTime
		}
		chapters = append(chapters, m4b.Chapter{Title: strings.TrimSuffix(name, path.Ext(name)), Start: start, End: obs.DurationSeconds})
	}
	obs.ContentSHA256 = hex.EncodeToString(digest.Sum(nil))
	obs.TracksJSON, _ = json.Marshal(tracks)
	obs.ChaptersJSON = mustJSONChapters(chapters)
	cand := metadata.ParsePath(recording.RelativePath+".epub", metadata.DefaultPathPatterns())
	obs.Title = cand.Title
	if obs.Title == "" {
		obs.Title = path.Base(recording.RelativePath)
		author, title, ok := strings.Cut(obs.Title, " - ")
		if !ok && strings.Count(obs.Title, "-") == 1 {
			author, title, ok = strings.Cut(obs.Title, "-")
		}
		if ok && strings.TrimSpace(title) != "" {
			cand.Author, obs.Title = strings.TrimSpace(author), strings.TrimSpace(title)
		}
	}
	if cand.Author != "" {
		obs.AuthorsJSON = mustJSONSlice([]string{cand.Author})
	}
	return obs, nil
}

func readTrack(ctx context.Context, root, relative string, track *store.AudiobookTrack) error {
	f, _, err := OpenAudiobook(ctx, root, store.CatalogAudiobook{RelativePath: relative, SizeBytes: track.Size, MTime: track.MTime})
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	reader := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, track.Size), h), 64<<10)
	if strings.EqualFold(path.Ext(relative), ".mp3") {
		track.Duration, err = mp3Duration(ctx, reader)
	} else {
		track.Duration, err = oggDuration(ctx, reader)
	}
	if err != nil {
		return err
	}
	after, err := f.Stat()
	if err != nil {
		return err
	}
	if after.Size() != track.Size || !after.ModTime().Equal(track.MTime) {
		return ErrSourceChanged
	}
	track.SHA256 = hex.EncodeToString(h.Sum(nil))
	return nil
}

// RecordingFiles returns the individual file snapshots used for both
// playback and transcription, in the same order as the recording digest.
func RecordingFiles(ab store.CatalogAudiobook) ([]store.CatalogAudiobook, error) {
	if !ab.Split() {
		return []store.CatalogAudiobook{ab}, nil
	}
	var tracks []store.AudiobookTrack
	if err := json.Unmarshal(ab.TracksJSON, &tracks); err != nil || len(tracks) == 0 {
		return nil, errInvalidTrack
	}
	files := make([]store.CatalogAudiobook, len(tracks))
	for i, t := range tracks {
		if path.Base(t.Name) != t.Name || !IsAudioTrack(t.Name) || !SafeRelativePath(t.Name) {
			return nil, ErrUnsafePath
		}
		files[i] = store.CatalogAudiobook{FolderID: ab.FolderID, RelativePath: path.Join(ab.RelativePath, t.Name), SizeBytes: t.Size, MTime: t.MTime, ContentSHA256: t.SHA256, UpdatedAt: ab.UpdatedAt}
	}
	return files, nil
}
