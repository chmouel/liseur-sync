//go:build linux

package api

import (
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func TestCollectionsSync(t *testing.T) {
	f := newFolderFixture(t)
	url := f.ts.URL + "/v1/collections"
	for _, tc := range []struct {
		token string
		want  int
	}{{"", 401}, {f.mintToken(t, f.user.ID, store.ScopeLibraryRead), 403}} {
		if status, _ := get(t, url, tc.token); status != tc.want {
			t.Fatal(status)
		}
		if status, _ := putJSONReq(t, url, tc.token, "{}"); status != tc.want {
			t.Fatal(status)
		}
	}
	token := f.mintToken(t, f.user.ID, store.ScopeSync)
	code, snapshot := get(t, url, token)
	if code != 200 {
		t.Fatal(code, snapshot)
	}
	body := `{"version":"` + snapshot["version"].(string) + `","collections":[{"name":"Travel","work_ids":[]}]}`
	if code, res := putJSONReq(t, url, token, body); code != 200 {
		t.Fatal(code, res)
	}
	if code, _ := putJSONReq(t, url, token, body); code != 409 {
		t.Fatal(code)
	}
	if code, other := get(t, url, f.mintToken(t, f.other.ID, store.ScopeSync)); code != 200 || len(other["collections"].([]any)) != 0 {
		t.Fatal(code, other)
	}
}
