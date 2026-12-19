package audiobookshelf

import (
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func TestServiceEnabledFor(t *testing.T) {
	ctx := t.Context()
	f := newFixture(t)
	other := f.addUser(t, "other")

	var nilSvc *Service
	if ok, err := nilSvc.EnabledFor(ctx, f.user.ID); err != nil || ok {
		t.Fatalf("nil receiver: got %t, %v; want false, nil", ok, err)
	}

	disabledCfg := NewService(f.st, config.AudiobookshelfConfig{Enabled: false, Account: f.user.Name})
	if ok, err := disabledCfg.EnabledFor(ctx, f.user.ID); err != nil || ok {
		t.Fatalf("Cfg.Enabled=false: got %t, %v; want false, nil", ok, err)
	}

	svc := NewService(f.st, config.AudiobookshelfConfig{Enabled: true, Account: f.user.Name})
	if ok, err := svc.EnabledFor(ctx, ""); err != nil || ok {
		t.Fatalf("empty userID: got %t, %v; want false, nil", ok, err)
	}
	if ok, err := svc.EnabledFor(ctx, other.ID); err != nil || ok {
		t.Fatalf("non-matching user: got %t, %v; want false, nil", ok, err)
	}
	if ok, err := svc.EnabledFor(ctx, f.user.ID); err != nil || !ok {
		t.Fatalf("matching enabled user: got %t, %v; want true, nil", ok, err)
	}

	if err := f.st.SetUserDisabled(ctx, f.user.ID, true, f.now); err != nil {
		t.Fatal(err)
	}
	if ok, err := svc.EnabledFor(ctx, f.user.ID); err != nil || ok {
		t.Fatalf("disabled user: got %t, %v; want false, nil", ok, err)
	}
}
