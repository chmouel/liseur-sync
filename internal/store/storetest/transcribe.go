package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
)

func testTranscribePairing(t *testing.T, open OpenFunc) {
	t.Helper()
	s := open(t)
	ctx := context.Background()
	const url = "http://transcribe:8765"

	if _, err := s.TranscribeToken(ctx, url); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing token = %v, want ErrNotFound", err)
	}
	for _, want := range []string{"first", "second"} {
		if err := s.PutTranscribeToken(ctx, url, want); err != nil {
			t.Fatal(err)
		}
		if got, err := s.TranscribeToken(ctx, url); err != nil || got != want {
			t.Fatalf("token = %q, %v; want %q", got, err, want)
		}
	}
	if _, err := s.TranscribeToken(ctx, "http://other:8765"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("token leaked across URLs: %v", err)
	}
}
