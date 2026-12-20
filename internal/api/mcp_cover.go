package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/cover"
	"github.com/chmouel/liseur-sync/internal/epub"
	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func (m *mcpService) coverTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "lookup_metadata", Title: "Look up a book on Open Library", Scope: oauth.ScopeExternal, Requires: oauth.ScopeLibrary, External: true,
			Description: "Find candidate editions and covers on Open Library by ISBN alone or title with optional author. Send only reader-approved queries. Never crawl or bulk query.",
			InputSchema: objectSchema(map[string]any{"isbn": strProp("ISBN-10 or ISBN-13.", 32), "title": strProp("Title instead of ISBN.", 512), "author": strProp("Optional author with title.", 512)}), Call: m.lookupMetadata},
		{Name: "inspect_covers", Title: "Check current book covers", Scope: oauth.ScopeLibrary,
			Description: "Check local covers for missing or low-resolution images. Supply book_id for a thumbnail or omit it to browse eight books per page. Personal covers require mcp:library-write.",
			InputSchema: objectSchema(map[string]any{"book_id": strProp("Inspect one book.", maxIDLen), "cursor": strProp("next_cursor from preceding page. Omit with book_id.", 512), "minimum": intProp("Minimum longest edge in pixels (default 600).", 1, 1000)}), Call: m.inspectCovers},
		{Name: "set_book_cover", Title: "Set a personal cover", Scope: oauth.ScopeLibraryWrite, Requires: oauth.ScopeLibrary, External: true, Write: true,
			Description: "Replace or reset a cover for this reader only. Choose exactly one of url, image_base64 or reset=true. Previewing a URL downloads the image and requires mcp:external.",
			InputSchema: objectSchema(map[string]any{
				"book_id":      strProp("Book ID.", maxIDLen),
				"url":          strProp("Reader-approved public HTTPS image URL without credentials.", 4096),
				"image_base64": strProp("Small JPEG, GIF or PNG encoded as base64.", 60000),
				"reset":        map[string]any{"type": "boolean", "description": "Set true to remove the personal cover and restore the catalog image."},
				"confirm":      confirmProp(),
			}, "book_id"), Call: m.setBookCover},
	}
}

func validBookURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") || strings.Contains(u.Hostname(), "%") {
		return false
	}
	ip, err := netip.ParseAddr(u.Hostname())
	return err != nil || oauth.PublicAddr(ip)
}

func publicBookClient() *http.Client {
	client := oauth.NewPublicClient()
	client.Timeout = 12 * time.Second
	// Open Library hosts cover bytes on archive.org. Apply the same network
	// policy on every hop and never send a previous URL as a referrer.
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || !validBookURL(r.URL) {
			return errors.New("invalid redirect")
		}
		r.Header.Del("Referer")
		return nil
	}
	return client
}

func (m *mcpService) fetchPublic(ctx context.Context, raw string, limit int64) ([]byte, error) {
	a, _ := oauth.AccessFrom(ctx)
	if !oauth.HasScope(a, oauth.ScopeExternal) {
		return nil, mcp.Errorf("requires mcp:external")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil || len(raw) > 4096 || !validBookURL(req.URL) {
		return nil, mcp.Errorf("a public HTTPS address is required")
	}
	if !m.downloads.Allow(a.GrantID) {
		return nil, mcp.Errorf("download limit reached; try later")
	}
	req.Header.Set("User-Agent", "LiseurSync/1 (+https://github.com/chmouel/liseur-sync)")
	resp, err := m.online.Do(req)
	if err != nil {
		return nil, mcp.Errorf("could not fetch public resource")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit {
		return nil, mcp.Errorf("resource unavailable or too large")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, mcp.Errorf("resource unreadable or too large")
	}
	return data, nil
}

var isbnPattern = regexp.MustCompile(`^([0-9]{9}[0-9X]|[0-9]{13})$`)

type editionMatch struct {
	Key       string   `json:"key"`
	Title     string   `json:"title"`
	Subtitle  string   `json:"subtitle,omitempty"`
	ISBN      []string `json:"isbn,omitempty"`
	Language  []string `json:"language,omitempty"`
	Publisher []string `json:"publisher,omitempty"`
	Published []string `json:"publish_date,omitempty"`
	Cover     int64    `json:"cover_i,omitempty"`
	CoverURL  string   `json:"cover_url,omitempty"`
}

func (m *mcpService) lookupMetadata(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct{ ISBN, Title, Author string }
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	in.Title = strings.TrimSpace(in.Title)
	if (in.ISBN == "") == (in.Title == "") || len(in.Title) > 512 || len(in.Author) > 512 || len(in.ISBN) > 32 {
		return nil, mcp.Errorf("provide one ISBN or title")
	}
	q := url.Values{"limit": {"5"}, "fields": {"key,title,author_name,first_publish_year,editions,editions.key,editions.title,editions.subtitle,editions.isbn,editions.language,editions.publisher,editions.publish_date,editions.cover_i"}}
	if in.ISBN != "" {
		isbn := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(in.ISBN))
		if !isbnPattern.MatchString(isbn) || in.Author != "" {
			return nil, mcp.Errorf("supply only an ISBN-10 or ISBN-13")
		}
		q.Set("q", "isbn:"+isbn)
	} else {
		q.Set("title", in.Title)
		if in.Author != "" {
			q.Set("author", in.Author)
		}
	}
	if !m.lookups.Allow("openlibrary") {
		return nil, mcp.Errorf("wait one second between lookups")
	}
	data, err := m.fetchPublic(ctx, "https://openlibrary.org/search.json?"+q.Encode(), 512<<10)
	if err != nil {
		return nil, err
	}
	var result struct {
		Docs []struct {
			Key      string   `json:"key"`
			Title    string   `json:"title"`
			Authors  []string `json:"author_name"`
			First    int      `json:"first_publish_year"`
			Editions struct {
				Docs []editionMatch `json:"docs"`
			} `json:"editions"`
		} `json:"docs"`
	}
	if json.Unmarshal(data, &result) != nil {
		return nil, mcp.Errorf("invalid Open Library response")
	}
	for _, work := range result.Docs {
		for i := range work.Editions.Docs {
			ed := &work.Editions.Docs[i]
			ed.CoverURL = ""
			if ed.Cover > 0 {
				ed.CoverURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg?default=false", ed.Cover)
			}
		}
	}
	return map[string]any{"source": "Open Library", "matches": result.Docs}, nil
}

func coverInfo(data []byte) map[string]any {
	if len(data) == 0 {
		return map[string]any{"status": "missing"}
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return map[string]any{"status": "unreadable"}
	}
	sum := sha256.Sum256(data)
	return map[string]any{"width": c.Width, "height": c.Height, "sha256": hex.EncodeToString(sum[:]), "status": "available"}
}

func coverPreview(details map[string]any, data []byte) (any, error) {
	if len(data) == 0 {
		return details, nil
	}
	thumb, err := cover.Render(data, cover.SizeThumbnail, cover.DefaultLimits())
	if err != nil {
		return nil, mcp.Errorf("invalid image")
	}
	return mcp.JPEGResult{Details: details, Data: thumb}, nil
}

func (m *mcpService) currentCover(ctx context.Context, b store.CatalogBook, personal bool) ([]byte, string, error) {
	uid := mcpUser(ctx)
	if personal {
		work, err := m.readerWork(ctx, uid, b)
		if err == nil {
			c, err := m.s.St.WorkCover(ctx, uid, work)
			if err == nil {
				return c.Data, "personal", nil
			}
			if !errors.Is(err, store.ErrNotFound) {
				return nil, "", err
			}
		} else if !errors.Is(err, store.ErrNotFound) {
			return nil, "", err
		}
	}
	if m.s.Files == nil {
		return nil, "", mcp.Errorf("content unavailable")
	}
	data, _, err := m.s.renderCover(ctx, b, cover.SizeFull)
	if errors.Is(err, epub.ErrNoCover) || errors.Is(err, cover.ErrUnsupported) || isValidationFailure(err) {
		return nil, "catalog", nil
	}
	return data, "catalog", err
}

func (m *mcpService) inspectCovers(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		BookID  string `json:"book_id"`
		Cursor  string
		Minimum int
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	minimum, err := limitOr(in.Minimum, 600, 1000)
	if err != nil {
		return nil, err
	}
	a, _ := oauth.AccessFrom(ctx)
	personal := oauth.HasScope(a, oauth.ScopeLibraryWrite)
	var page []store.CatalogBook
	const n = 8
	if in.BookID != "" {
		if in.Cursor != "" {
			return nil, mcp.Errorf("specify book_id or cursor")
		}
		b, err := m.s.St.CatalogBookByID(ctx, a.UserID, in.BookID)
		if err != nil {
			return nil, mcpErr(err, "book")
		}
		page = []store.CatalogBook{b}
	} else {
		cursor, err := decodeCatalogCursor(in.Cursor)
		if err != nil || len(in.Cursor) > 512 {
			return nil, mcp.Errorf("invalid cursor")
		}
		page, err = m.s.St.ListRecentLibraryBooks(ctx, a.UserID, cursor, n+1)
		if err != nil {
			return nil, err
		}
	}
	out := map[string]any{}
	if len(page) > n {
		page = page[:n]
		last := page[n-1]
		out["next_cursor"] = encodeCatalogCursor(store.CatalogBookCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	rows := []map[string]any{}
	for _, b := range page {
		data, source, err := m.currentCover(ctx, b, personal)
		info := coverInfo(data)
		if err != nil {
			info["status"] = "unavailable"
			data = nil
		}
		info["book_id"], info["source"] = b.ID, source
		if width, ok := info["width"].(int); ok && max(width, info["height"].(int)) < minimum {
			info["status"] = "low_resolution"
		}
		if in.BookID != "" {
			return coverPreview(info, data)
		}
		rows = append(rows, info)
	}
	out["covers"] = rows
	return out, nil
}

func (m *mcpService) setBookCover(ctx context.Context, raw json.RawMessage) (any, error) {
	var in struct {
		BookID  string `json:"book_id"`
		URL     string
		Data    string `json:"image_base64"`
		Reset   bool
		Confirm string
	}
	if err := mcp.DecodeArgs(raw, &in); err != nil {
		return nil, err
	}
	if err := requireID("book_id", in.BookID); err != nil {
		return nil, err
	}
	if in.Reset != (in.URL == "" && in.Data == "") || (in.URL != "" && in.Data != "") {
		return nil, mcp.Errorf("choose one of url, image_base64 or reset")
	}
	uid := mcpUser(ctx)
	edit, current, _, err := m.metadataTarget(ctx, uid, in.BookID)
	if err != nil {
		return nil, err
	}
	edit.Cover = &store.WorkCoverOverride{}
	var data []byte
	if !in.Reset {
		var source []byte
		if in.URL != "" {
			source, err = m.fetchPublic(ctx, in.URL, maxCoverSourceBytes)
			if err != nil {
				return nil, err
			}
		} else {
			source, err = base64.StdEncoding.DecodeString(in.Data)
			if err != nil || len(in.Data) > 60000 {
				return nil, mcp.Errorf("invalid inline image")
			}
		}
		data, err = cover.Render(source, cover.SizeFull, cover.DefaultLimits())
		if err != nil {
			return nil, mcp.Errorf("invalid cover image")
		}
		sum := sha256.Sum256(data)
		edit.Cover.Data, edit.Cover.SHA256 = data, hex.EncodeToString(sum[:])
	} else {
		b, err := m.s.St.CatalogBookByID(ctx, uid, in.BookID)
		if err != nil {
			return nil, editError(err)
		}
		data, _, err = m.currentCover(ctx, b, false)
		if err != nil {
			data = nil
		}
	}
	before := map[string]any{"book_id": in.BookID, "edition": edit.Digest, "cover_revision": current.Heads["cover"]}
	after := coverInfo(data)
	if in.Reset && err != nil {
		after["status"] = "unavailable"
	}
	after["reset"] = in.Reset
	preview, err := editPreview(ctx, "cover", before, after, in.Confirm)
	if err != nil {
		return nil, err
	}
	if preview != nil {
		return coverPreview(preview, data)
	}
	if err := m.s.St.EditCatalogMetadata(ctx, uid, []store.CatalogMetadataEdit{edit}); err != nil {
		return nil, editError(err)
	}
	return map[string]any{"applied": true, "cover": after}, nil
}
