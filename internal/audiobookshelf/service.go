package audiobookshelf

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/config"
	"github.com/chmouel/liseur-sync/internal/content"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/reading"
	"github.com/chmouel/liseur-sync/internal/store"
)

type Service struct {
	Store    store.Store
	Client   *Client
	Cfg      config.AudiobookshelfConfig
	gate     chan struct{}
	loadBook func(context.Context, store.CatalogBook) ([]BookChapter, []Resource, error)
}

type ItemView struct {
	Suggestions      []Suggestion
	AudioMissing     bool
	BookTitle        string
	BookSubtitle     string
	BookAuthors      []string
	BookCanRead      bool
	BookPresent      bool
	Item             Item
	Link             *store.AudiobookLink
	Mapping          Mapping
	RemoteProgress   *Progress
	LocalProgression *float64
}

func NewService(st store.Store, cfg config.AudiobookshelfConfig) *Service {
	return &Service{Store: st, Client: NewClient(cfg), Cfg: cfg, gate: make(chan struct{}, 1)}
}

func (s *Service) account(ctx context.Context, userID string) (store.User, error) {
	if !s.Cfg.Enabled {
		return store.User{}, store.ErrNotFound
	}
	u, err := s.Store.UserByName(ctx, s.Cfg.Account)
	if err != nil {
		return u, err
	}
	if u.DisabledAt != nil || (userID != "" && userID != u.ID) {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

// EnabledFor checks the configured local account without contacting Audiobookshelf.
func (s *Service) EnabledFor(ctx context.Context, userID string) (bool, error) {
	if s == nil || userID == "" {
		return false, nil
	}
	_, err := s.account(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) links(ctx context.Context, userID, peer string) (map[string]store.AudiobookLink, error) {
	list, err := s.Store.AudiobookLinks(ctx, userID, peer)
	out := make(map[string]store.AudiobookLink, len(list))
	for _, l := range list {
		out[l.ItemID] = l
	}
	return out, err
}

func (s *Service) chapters(ctx context.Context, book store.CatalogBook) ([]BookChapter, []Resource, error) {
	if s.loadBook != nil {
		return s.loadBook(ctx, book)
	}
	f, size, err := content.NewFiles(s.Store).OpenBook(ctx, book)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	pub, err := epub.OpenPublication(ctx, f, size, epub.DefaultLimits())
	if err != nil {
		return nil, nil, err
	}
	return BookAnchors(pub.Index(ctx, 100000), func(href string) ([]byte, error) { return pub.Resource(ctx, href) })
}

func (s *Service) validatePair(ctx context.Context, book store.CatalogBook, item Item, validated bool) error {
	if !finite(item.Duration) || item.Duration <= 0 {
		return store.ErrInvalidInput
	}
	// An unchanged edition already passed anchor validation. Still open the
	// rooted file on every poll to catch missing or replaced publications.
	if validated && s.loadBook == nil {
		f, _, err := content.NewFiles(s.Store).OpenBook(ctx, book)
		if err != nil {
			return err
		}
		return f.Close()
	}
	_, _, err := s.chapters(ctx, book)
	return err
}

// Show older chapter and percentage links as pending even before the next poll.
func transcriptMapping(l *store.AudiobookLink) Mapping {
	var m Mapping
	if l.State == store.AudiobookLinkActive {
		if json.Unmarshal(l.Mapping, &m) == nil && m.Transcribed && len(m.Segments) > 0 {
			return m
		}
		l.State = store.AudiobookLinkNeedsMapping
		l.Mapping = nil
	}
	return Mapping{}
}

func (s *Service) View(ctx context.Context, userID string) ([]ItemView, error) {
	if _, err := s.account(ctx, userID); err != nil {
		return nil, err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return nil, err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	out, err := s.itemViews(ctx, userID, peer, me)
	if err != nil {
		return nil, err
	}
	// Looking for suggestions across the library must not block the runner.
	if err := s.suggest(ctx, userID, peer, out); err != nil {
		return nil, err
	}
	return out, nil
}

// MatchView returns the selected recording followed by the other occupied
// works. Live search only needs this recording, not the remote library.
func (s *Service) MatchView(ctx context.Context, userID, itemID string, suggestions bool) ([]ItemView, error) {
	if _, err := s.account(ctx, userID); err != nil {
		return nil, err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return nil, err
	}
	item, err := s.Client.Item(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item.ID != itemID || !storable(item.ID) || item.MediaType != "book" || !finite(item.Duration) || item.Duration <= 0 {
		return nil, store.ErrNotFound
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	links, err := s.Store.AudiobookLinks(ctx, userID, peer)
	if err != nil {
		return nil, err
	}
	rows := []ItemView{{Item: item}}
	for _, link := range links {
		if link.ItemID == itemID {
			rows[0].Link = &link
			rows[0].Mapping = transcriptMapping(&link)
		} else {
			rows = append(rows, ItemView{Link: &link})
		}
	}
	if suggestions {
		if err := s.suggest(ctx, userID, peer, rows); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// BookView returns the Audiobookshelf recording linked to one catalog book,
// or nil when no recording is linked. It fetches only the linked item instead
// of enumerating the entire remote library.
func (s *Service) BookView(ctx context.Context, userID, bookID string) (*ItemView, error) {
	return s.bookView(ctx, userID, bookID, false)
}

// PlaybackItem revalidates the account and files without loading the transcript.
func (s *Service) PlaybackItem(ctx context.Context, userID, bookID string) (*ItemView, error) {
	return s.bookView(ctx, userID, bookID, true)
}

func (s *Service) bookView(ctx context.Context, userID, bookID string, playback bool) (*ItemView, error) {
	if _, err := s.account(ctx, userID); err != nil {
		return nil, err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return nil, err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	query := s.Store.AudiobookLinksForBook
	if playback {
		query = s.Store.AudiobookLinkHeaders
	}
	links, err := query(ctx, userID, peer, bookID)
	if err != nil || len(links) == 0 || links[0].BookID != bookID {
		return nil, err
	}
	found := &links[0]
	row := ItemView{Link: found}
	if playback {
		if found.State == store.AudiobookLinkSuspended {
			return nil, nil
		}
		row.Item, err = s.Client.Item(ctx, found.ItemID)
		return &row, err
	}
	row.Mapping = transcriptMapping(found)
	now := time.Now().UTC()
	for _, p := range me.MediaProgress {
		if p.LibraryItemID == found.ItemID && p.Validate(now) == nil {
			pCopy := p
			row.RemoteProgress = &pCopy
			break
		}
	}
	item, err := s.Client.Item(ctx, found.ItemID)
	if errors.Is(err, ErrNotFound) {
		row.AudioMissing = true
		row.Item = Item{ID: found.ItemID, Title: "Unavailable audiobook"}
		return &row, nil
	}
	if err != nil {
		return nil, err
	}
	row.Item = item
	return &row, nil
}

// SearchItems searches unlinked Audiobookshelf recordings matching query.
// Items already linked to another book are excluded; the item currently
// linked to bookID (if any) is also excluded.
func (s *Service) SearchItems(ctx context.Context, userID, bookID, query string) ([]Item, error) {
	if _, err := s.account(ctx, userID); err != nil {
		return nil, err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return nil, err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	links, err := s.Store.AudiobookLinkHeaders(ctx, userID, peer, "")
	if err != nil {
		return nil, err
	}
	items, err := s.Client.Items(ctx)
	if err != nil {
		return nil, err
	}
	taken := make(map[string]bool, len(links))
	for _, link := range links {
		taken[link.ItemID] = true
	}
	terms := store.SearchTerms(query)
	var out []Item
	for _, item := range items {
		if taken[item.ID] {
			continue
		}
		if len(terms) > 0 {
			title, authors := item.Credits()
			haystack := store.FoldForSearch(strings.Join([]string{
				title, item.Title, item.Subtitle,
				strings.Join(authors, " "),
				strings.Join(item.Authors, " "),
				strings.Join(item.Narrators, " "),
				item.Language,
			}, " "))
			matched := true
			for _, term := range terms {
				if !strings.Contains(haystack, term) {
					matched = false
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, item)
		if len(out) >= 25 {
			break
		}
	}
	return out, nil
}

func (s *Service) itemViews(ctx context.Context, userID, peer string, me Me) ([]ItemView, error) {
	if err := s.lock(ctx); err != nil {
		return nil, err
	}
	defer s.unlock()
	links, err := s.links(ctx, userID, peer)
	if err != nil {
		return nil, err
	}
	items, err := s.Client.Items(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	progressByItem := make(map[string]Progress, len(me.MediaProgress))
	for _, p := range me.MediaProgress {
		if p.Validate(now) == nil {
			progressByItem[p.LibraryItemID] = p
		}
	}
	out := make([]ItemView, 0, len(items))
	seen := make(map[string]bool)
	var bookIDs []string
	for _, item := range items {
		seen[item.ID] = true
		row := ItemView{Item: item}
		if p, ok := progressByItem[item.ID]; ok {
			pCopy := p
			row.RemoteProgress = &pCopy
		}
		if l, ok := links[item.ID]; ok {
			row.Link = &l
			if local, err := s.head(ctx, userID, l.WorkID); err == nil && local.position.Seq > 0 {
				prog := local.position.Progression
				row.LocalProgression = &prog
			}
			if book, err := s.Store.CatalogBookByID(ctx, userID, l.BookID); err == nil {
				row.BookTitle = book.Title
				row.BookSubtitle = book.Subtitle
				row.BookPresent = book.Status == store.BookActive
				row.BookCanRead = book.Status == store.BookActive && book.MediaType == "application/epub+zip"
				bookIDs = append(bookIDs, book.ID)
			}
			row.Mapping = transcriptMapping(&l)
		}
		out = append(out, row)
	}
	for id, l := range links {
		if !seen[id] {
			l.State = store.AudiobookLinkSuspended
			row := ItemView{Item: Item{ID: id, Title: "Unavailable audiobook"}, Link: &l, AudioMissing: true}
			if local, err := s.head(ctx, userID, l.WorkID); err == nil && local.position.Seq > 0 {
				prog := local.position.Progression
				row.LocalProgression = &prog
			}
			if book, err := s.Store.CatalogBookByID(ctx, userID, l.BookID); err == nil {
				row.BookTitle = book.Title
				row.BookSubtitle = book.Subtitle
				row.BookPresent = book.Status == store.BookActive
				row.BookCanRead = book.Status == store.BookActive && book.MediaType == "application/epub+zip"
				bookIDs = append(bookIDs, book.ID)
			}
			out = append(out, row)
		}
	}
	if len(bookIDs) > 0 {
		if rel, err := s.Store.CatalogBookRelationsForBooks(ctx, userID, bookIDs); err == nil {
			for i := range out {
				if out[i].Link == nil {
					continue
				}
				for _, c := range rel.Contributors[out[i].Link.BookID] {
					if c.Name != "" {
						out[i].BookAuthors = append(out[i].BookAuthors, c.Name)
					}
				}
			}
		}
	}
	return out, nil
}

func (s *Service) Link(ctx context.Context, userID, itemID, bookID string) error {
	return s.LinkIf(ctx, userID, itemID, bookID, nil)
}

// LinkIf checks the proposed recording under the sync lock, before any
// work resolution. Returning false from approve leaves the book untouched.
func (s *Service) LinkIf(ctx context.Context, userID, itemID, bookID string, approve func(string, store.CatalogBook, Item) (bool, error)) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return err
	}
	item, err := s.Client.Item(ctx, itemID)
	if err != nil {
		return err
	}
	if item.ID != itemID || !storable(item.ID) || item.MediaType != "book" || !finite(item.Duration) || item.Duration <= 0 {
		return store.ErrInvalidInput
	}
	book, err := s.Store.CatalogBookByID(ctx, userID, bookID)
	if err != nil {
		return err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	if approve != nil {
		ok, err := approve(peer, book, item)
		if err != nil || !ok {
			return err
		}
	}
	l, err := s.newLink(ctx, userID, peer, book, item, "manual")
	if err != nil {
		return err
	}
	// Recheck the grant after opening the publication and resolving its work
	if _, err := s.Store.CatalogBookByID(ctx, userID, book.ID); err != nil {
		return err
	}
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	return s.Store.CreateAudiobookLink(ctx, userID, l)
}

// ReplaceLink swaps one recording for another in one store transaction.
// Everything the new link needs — the server, the item, the book and its
// alignment — is resolved before anything touches the old link, so a
// failure here leaves the reader's working link in place.
func (s *Service) ReplaceLink(ctx context.Context, userID, oldItemID, oldGeneration, newItemID, bookID string) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return err
	}
	item, err := s.Client.Item(ctx, newItemID)
	if err != nil {
		return err
	}
	if item.ID != newItemID || !storable(item.ID) || item.MediaType != "book" || !finite(item.Duration) || item.Duration <= 0 {
		return store.ErrInvalidInput
	}
	book, err := s.Store.CatalogBookByID(ctx, userID, bookID)
	if err != nil {
		return err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	l, err := s.newLink(ctx, userID, peer, book, item, "manual")
	if err != nil {
		return err
	}
	// Recheck the grant after opening the publication and resolving its work
	if _, err := s.Store.CatalogBookByID(ctx, userID, book.ID); err != nil {
		return err
	}
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	return s.Store.ReplaceAudiobookLink(ctx, userID, peer, oldItemID, oldGeneration, l, true)
}

func (s *Service) newLink(ctx context.Context, userID, peer string, book store.CatalogBook, item Item, source string) (store.AudiobookLink, error) {
	if book.Status != store.BookActive || book.MediaType != "application/epub+zip" {
		return store.AudiobookLink{}, store.ErrNotFound
	}
	if err := s.validatePair(ctx, book, item, false); err != nil {
		return store.AudiobookLink{}, err
	}
	work, err := ResolveWork(ctx, s.Store, userID, book, time.Now().UTC())
	if err != nil {
		return store.AudiobookLink{}, err
	}
	return store.AudiobookLink{PeerIdentity: peer, ItemID: item.ID, WorkID: work, BookID: book.ID,
		EditionSHA: book.ContentSHA256, Source: source, State: store.AudiobookLinkNeedsMapping,
		MappingKey: ChaptersKey(book.ContentSHA256, item.Chapters, item.Duration, false)}, nil
}

func (s *Service) Mutate(ctx context.Context, userID, itemID, generation, action string) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	me, err := s.Client.Me(ctx)
	if err != nil {
		return err
	}
	peer := PeerIdentity(s.Cfg.BaseURL, me.ID)
	l, err := s.Store.AudiobookLinkByItem(ctx, userID, peer, itemID)
	if err != nil {
		return err
	}
	if l.Generation != generation {
		return store.ErrConflict
	}
	if action == "unlink" {
		return s.Store.DeleteAudiobookLink(ctx, userID, peer, itemID, generation, true)
	}
	return store.ErrInvalidInput
}

func (s *Service) ready(ctx context.Context, userID string, l store.AudiobookLink, expectedSeq int64) error {
	return s.readyBook(ctx, userID, l, expectedSeq, true)
}

// readyBook rechecks everything a write depends on. Opening the ebook to
// re-derive its anchors is only needed before a position exchange; a session
// import already used the mapping validated earlier in the pass.
func (s *Service) readyBook(ctx context.Context, userID string, l store.AudiobookLink, expectedSeq int64, anchors bool) error {
	if _, err := s.account(ctx, userID); err != nil {
		return err
	}
	links, err := s.Store.AudiobookLinkHeaders(ctx, userID, l.PeerIdentity, l.BookID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(links, func(current store.AudiobookLink) bool {
		return current.ItemID == l.ItemID && current.Generation == l.Generation && current.State == store.AudiobookLinkActive
	}) {
		return store.ErrConflict
	}
	book, err := s.Store.CatalogBookByID(ctx, userID, l.BookID)
	if err != nil {
		return err
	}
	if book.Status != store.BookActive || book.ContentSHA256 != l.EditionSHA {
		return store.ErrConflict
	}
	if anchors {
		if _, _, err := s.chapters(ctx, book); err != nil {
			return err
		}
	}
	if expectedSeq >= 0 {
		local, err := s.head(ctx, userID, l.WorkID)
		if err != nil {
			return err
		}
		if local.seq != expectedSeq {
			return store.ErrConflict
		}
	}
	return nil
}

// workHead is what an exchange compares: the work's newest position, the
// status the reader resolved to, and the newest seq of either kind — a
// status act's seq none of the position fields carry (ADR-0066).
type workHead struct {
	position store.Op
	seq      int64
	status   reading.Status
}

// head reads a work's newest position and newest status act. A work
// whose only op is a status act has no position, and still gets its
// status.
func (s *Service) head(ctx context.Context, userID, workID string) (workHead, error) {
	out := workHead{}
	ops, err := s.Store.Positions(ctx, userID, workID, 1)
	if err != nil {
		return out, err
	}
	if len(ops) > 0 {
		out.position = ops[0]
		out.seq = ops[0].Seq
	}
	readings, err := s.Store.WorkReadings(ctx, userID, []string{workID})
	if err != nil {
		return out, err
	}
	r, ok := readings[workID]
	if !ok {
		return out, nil
	}
	switch newest := r.NewestSeq(); {
	case newest > out.seq:
		out.seq = newest
	}
	out.status = r.Resolve()
	return out, nil
}

func (s *Service) revalidate(ctx context.Context, userID string, l store.AudiobookLink, item Item) (store.AudiobookLink, Mapping, error) {
	book, err := s.Store.CatalogBookByID(ctx, userID, l.BookID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && book.Status != store.BookActive) {
		ids, e := s.Store.WorkBookIDs(ctx, userID, l.WorkID)
		if e != nil {
			return l, Mapping{}, e
		}
		for _, id := range ids {
			candidate, e := s.Store.CatalogBookByID(ctx, userID, id)
			if e == nil && candidate.Status == store.BookActive {
				book, err = candidate, nil
				break
			}
		}
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return l, Mapping{}, err
	}
	original := l.State
	var m Mapping
	changed := false
	if err != nil || book.Status != store.BookActive {
		l.State = store.AudiobookLinkSuspended
	} else {
		key := ChaptersKey(book.ContentSHA256, item.Chapters, item.Duration, l.ConfirmedLinear)
		editionChanged := book.ID != l.BookID || book.ContentSHA256 != l.EditionSHA
		validated := !editionChanged && l.State != store.AudiobookLinkSuspended
		if e := s.validatePair(ctx, book, item, validated); e != nil {
			l.State = store.AudiobookLinkSuspended
		} else {
			if l.State != store.AudiobookLinkNeedsMapping {
				l.State = store.AudiobookLinkActive
				m = transcriptMapping(&l)
			}
			// A chapter edit alone leaves verified passage timings intact.
			// Split transcripts use their own timeline. The revision covers
			// every playable track's duration, including rounding differences.
			sameRecording := m.RecordingRevision != "" && m.RecordingRevision == item.RecordingRevision() &&
				(m.Duration == item.Duration || len(item.PlaybackFiles()) > 1)
			if editionChanged || key != l.MappingKey || m.RecordingRevision != "" && !sameRecording {
				changed = true
				l.BookID, l.EditionSHA, l.MappingKey = book.ID, book.ContentSHA256, key
				if editionChanged || !sameRecording {
					l.Mapping = nil
					l.State = store.AudiobookLinkNeedsMapping
				}
			}
		}
	}
	if l.State == store.AudiobookLinkNeedsMapping && l.ConfirmedLinear {
		l.ConfirmedLinear = false
		l.MappingKey = ChaptersKey(l.EditionSHA, item.Chapters, item.Duration, false)
		changed = true
	}
	if l.State != original || changed {
		update := s.Store.UpdateAudiobookLink
		if original == store.AudiobookLinkActive && l.State == original {
			update = s.Store.AdjustAudiobookMapping
		}
		if err := update(ctx, userID, l); err != nil {
			return l, Mapping{}, err
		}
		l, err = s.Store.AudiobookLinkByItem(ctx, userID, l.PeerIdentity, l.ItemID)
		if err != nil {
			return l, Mapping{}, err
		}
		m = transcriptMapping(&l)
	}
	return l, m, nil
}

func (s *Service) lock(ctx context.Context) error {
	select {
	case s.gate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (s *Service) unlock() { <-s.gate }
