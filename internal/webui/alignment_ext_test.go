//go:build unix

package webui_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/alignment"
	"github.com/chmouel/liseur-sync/internal/content"
)

func TestPreparationPanelRequiresSessionGrantAndCSRF(t *testing.T) {
	f := newBooksFixture(t)
	id := f.addBook(t, "novel", browserTestEPUB(t))
	seedAudiobook(t, f, id, true)
	path := "/ui/books/" + id
	_, page := f.get(t, path, f.cookie)
	if strings.Contains(page, "alignment-panel") {
		t.Fatal("preparation shown when disabled")
	}
	f.ui.Alignment = &alignment.Service{St: f.st, Files: content.NewFiles(f.st)}
	_, page = f.get(t, path, f.cookie)
	if !strings.Contains(page, id+"/alignment?source=native") {
		t.Fatal("missing panel")
	}
	if resp := f.postForm(t, path+"/alignment", f.cookie, url.Values{}); resp.StatusCode != http.StatusForbidden {
		t.Fatal(resp.Status)
	}
	if resp := f.postForm(t, path+"/alignment", f.cookie, url.Values{"csrf": {csrfFrom(t, page)}}); resp.StatusCode != http.StatusOK {
		t.Fatal(resp.Status)
	}
	if err := f.st.UnassignUserFolder(t.Context(), "u1", f.folder); err != nil {
		t.Fatal(err)
	}
	if resp, _ := f.get(t, path+"/alignment", f.cookie); resp.StatusCode != http.StatusNotFound {
		t.Fatal(resp.Status)
	}
}
