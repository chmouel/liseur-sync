package narrate

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func TestWorkerCredentialBinding(t *testing.T) {
	dst := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("contacted another worker") }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL, http.StatusTemporaryRedirect)
	}))
	defer src.Close()
	c := config.NarrateConfig{RemoteURL: src.URL, TokenURL: src.URL, RemoteToken: "key"}
	worker := WorkerFor(c)
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerUnavailable) {
		t.Fatal(err)
	}
	c.RemoteURL = dst.URL
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerChanged) {
		t.Fatal(err)
	}
	if err := WorkerFor(c).Ready(t.Context(), c); !errors.Is(err, ErrWorkerChanged) {
		t.Fatal(err)
	}
	c.RemoteURL = src.URL
	c.RemoteToken = "new"
	if err := worker.Ready(t.Context(), c); !errors.Is(err, ErrWorkerChanged) {
		t.Fatal(err)
	}
}
