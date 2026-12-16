package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/mcp"
	"github.com/chmouel/liseur-sync/internal/oauth"
	"github.com/chmouel/liseur-sync/internal/store"
)

func TestMCPCoverPreviewAndReset(t *testing.T) {
	f := newFolderFixture(t)
	f.enableMCP(t, nil)
	id, _ := f.writeBook(t, "book.epub", chapterEPUB(t))
	token := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary, oauth.ScopeLibraryWrite)
	get := map[string]any{"book_id": id}
	if got := f.mustCall(t, token, "inspect_covers", get); got["status"] != "missing" {
		t.Fatal(got)
	}
	args := map[string]any{"book_id": id, "url": "https://example.org/cover"}
	if _, msg := f.call(t, token, "set_book_cover", args); !strings.Contains(msg, "mcp:external") {
		t.Fatal(msg)
	}
	delete(args, "url")
	args["image_base64"] = base64.StdEncoding.EncodeToString(metadataPNG(t, 80, 100, 10))
	_, raw := f.rpc(t, token, "tools/call", map[string]any{"name": "set_book_cover", "arguments": args})
	if !bytes.Contains(raw, []byte(`"mimeType":"image/jpeg"`)) || !bytes.Contains(raw, []byte(`"type":"image"`)) {
		t.Fatal("no preview")
	}
	if got := f.mustCall(t, token, "inspect_covers", get); got["status"] != "missing" {
		t.Fatal(got)
	}
	f.applyPreview(t, token, "set_book_cover", args)
	if got := f.mustCall(t, token, "inspect_covers", get); got["status"] != "low_resolution" || got["source"] != "personal" || got["height"] != float64(100) {
		t.Fatal(got)
	}
	read := f.assistantToken(t, f.user.ID, oauth.ScopeLibrary)
	if got := f.mustCall(t, read, "inspect_covers", get); got["status"] != "missing" {
		t.Fatal(got)
	}
	for i := range 8 {
		f.publishWithAuthor(t, fmt.Sprint(i), fmt.Sprint(i), "Ada", []byte("more"))
	}
	page := f.mustCall(t, read, "inspect_covers", map[string]any{})
	if len(page["covers"].([]any)) != 8 || page["next_cursor"] == nil {
		t.Fatal(page)
	}
	last := f.mustCall(t, read, "inspect_covers", map[string]any{"cursor": page["next_cursor"]})
	if len(last["covers"].([]any)) != 1 || last["next_cursor"] != nil {
		t.Fatal(last)
	}
	other := f.assistantToken(t, f.other.ID)
	if got := f.mustCall(t, other, "inspect_covers", get); got["status"] != "missing" {
		t.Fatal(got)
	}
	f.applyPreview(t, token, "set_book_cover", map[string]any{"book_id": id, "reset": true})
	if got := f.mustCall(t, token, "inspect_covers", get); got["status"] != "missing" {
		t.Fatal(got)
	}
}

type bookTransport func(*http.Request) (*http.Response, error)

func (fn bookTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestMCPOnlineLookupAndCover(t *testing.T) {
	f := newFolderFixture(t)
	id, _ := f.writeBook(t, "book.epub", chapterEPUB(t))
	svc := f.srv.newMCPService()
	ctx := oauth.WithAccess(t.Context(), store.OAuthAccess{UserID: f.user.ID, GrantID: "g", Scopes: []string{oauth.ScopeExternal, oauth.ScopeLibrary, oauth.ScopeLibraryWrite}})
	img := metadataPNG(t, 80, 100, 5)
	svc.online.Transport = bookTransport(func(r *http.Request) (*http.Response, error) {
		data := img
		switch r.URL.Hostname() {
		case "openlibrary.org":
			if r.URL.Query().Get("q") != "isbn:9780385472579" {
				t.Fatal(r.URL)
			}
			data = []byte(`{"docs":[{"title":"Zen Speaks","editions":{"docs":[{"cover_i":240727,"isbn":["9780385472579"]}]}}]}`)
		case "covers.openlibrary.org":
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://archive.org/image.jpg"}}, Body: http.NoBody}, nil
		case "archive.org":
			if r.Referer() != "" {
				t.Fatal("redirect leaked referrer")
			}
		default:
			t.Fatalf("unexpected host %s", r.URL.Hostname())
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	matches, err := svc.lookupMetadata(ctx, json.RawMessage(`{"isbn":"978-0-385-47257-9"}`))
	if err != nil || !strings.Contains(asJSON(matches), "240727-L.jpg") {
		t.Fatal(matches, err)
	}
	args := map[string]any{"book_id": id, "url": "https://covers.openlibrary.org/b/id/240727-L.jpg"}
	run := func() (any, error) { raw, _ := json.Marshal(args); return svc.setBookCover(ctx, raw) }
	got, err := run()
	if err != nil {
		t.Fatal(err)
	}
	args["confirm"] = got.(mcp.JPEGResult).Details["confirm"]
	img = metadataPNG(t, 70, 80, 10)
	if _, err := run(); err == nil {
		t.Fatal("accepted changed image")
	}
	img = metadataPNG(t, 80, 100, 5)
	if _, err := run(); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.fetchPublic(ctx, args["url"].(string), 8); err == nil {
		t.Fatal("ignored byte limit")
	}
	for _, bad := range []string{"http://example.org/p", "https://127.0.0.1/p", "https://[::1]/p", "https://x@example.org/p", "https://10.1.1.1/p", "https://[::ffff:192.168.0.1]/p", "https://169.254.169.254/", "https://example.org:8080"} {
		u, err := url.Parse(bad)
		if err != nil {
			t.Fatal(err)
		}
		if validBookURL(u) || svc.online.CheckRedirect(&http.Request{URL: u}, nil) == nil {
			t.Fatalf("allowed %s", bad)
		}
	}
}
