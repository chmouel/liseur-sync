package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

// TestMigrateUpgradesAnOlderDatabase. The case a fresh-database test
// cannot see: a database that applied the baseline before a column
// existed must gain it on the next start, or the deployment comes back
// up and answers reads with an error about a missing column.
func TestMigrateUpgradesAnOlderDatabase(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	ctx := context.Background()
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	reset(t, s)

	// Stand the database up as an older release left it.
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO schema_migrations(version, applied_at) VALUES (1, $1)`,
		time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	created := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO users
		(id, name, argon2_hash, created_at) VALUES ('old-user', 'old-user', 'x', $1)`, created); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO folders
		(id, name, root_path, kind, created_at, updated_at)
		VALUES ('old-folder', 'Old', '/old', 'plain', $1, $1)`, created); err != nil {
		t.Fatal(err)
	}

	if _, err := s.db.ExecContext(ctx, q(`INSERT INTO books
		(id, folder_id, status, relative_path, size_bytes, mtime, content_sha256, created_at, updated_at)
		VALUES ('old-book', 'old-folder', 'active', 'a/b.epub', 1, ?, 'sha', ?, ?)`), created, created, created); err != nil {
		t.Fatal(err)
	}

	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating an older database: %v", err)
	}

	books, err := s.BooksInFolder(ctx, "old-folder")
	if err != nil || len(books) != 1 || books[0].ID != "old-book" || books[0].EmbeddedSeriesOnly {
		t.Fatalf("directory series must remain enabled on upgrade: %+v, %v", books, err)
	}

	for _, column := range []string{"deleted_at", "client_ts", "request_hash"} {
		var count int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM information_schema.columns
			 WHERE table_name = 'book_series_overrides' AND column_name = $1`,
			column).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("book_series_overrides.%s is missing after the upgrade", column)
		}
	}
	var grants int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_folders`).Scan(&grants); err != nil {
		t.Fatal(err)
	}
	if grants != 1 {
		t.Fatalf("migration 6 granted %d folders, want the one it found "+
			"(one account, one folder, no grants: issue #13's state)", grants)
	}

	// Idempotent: a second start must not try to add the columns again.
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating an already-current database: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_folders`).Scan(&grants); err != nil {
		t.Fatal(err)
	}
	if grants != 1 {
		t.Fatalf("a second migration changed the grants to %d, want 1", grants)
	}
}

// TestBackfillLeavesAConfiguredServerAlone. See the SQLite copy for the
// argument: migration 6 repairs a server with no grants at all and has
// no opinion about one somebody has configured.
func TestBackfillLeavesAConfiguredServerAlone(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	ctx := context.Background()
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	for _, tc := range []struct {
		name string
		seed string
		want int
	}{
		{name: "nothing assigned is the broken state and is repaired", want: 4},
		{
			name: "one deliberate grant means hands off",
			seed: `INSERT INTO user_folders VALUES ('u1', 'f1')`,
			want: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reset(t, s)
			// Everything up to but not including the backfill, which is
			// where a server running the broken image sits. Named, not
			// counted back from the end: appending a migration must not
			// quietly move this boundary.
			through, ok := migrationsThrough("folderBackfill")
			if !ok {
				t.Fatal("folderBackfill is no longer a known migration")
			}
			for i, m := range through {
				if _, err := s.db.ExecContext(ctx, m); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx,
					`INSERT INTO schema_migrations(version, applied_at) VALUES ($1, $2)`,
					i+1, time.Now().UTC()); err != nil {
					t.Fatal(err)
				}
			}
			now := time.Now().UTC()
			for _, id := range []string{"u1", "u2"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO users
					(id, name, argon2_hash, created_at) VALUES ($1, $1, 'x', $2)`,
					id, now); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx,
				`UPDATE users SET disabled_at = $1 WHERE id = 'u2'`, now); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"f1", "f2"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO folders
					(id, name, root_path, kind, created_at, updated_at)
					VALUES ($1, $1, $2, 'plain', $3, $3)`, id, "/"+id, now); err != nil {
					t.Fatal(err)
				}
			}
			if tc.seed != "" {
				if _, err := s.db.ExecContext(ctx, tc.seed); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			var grants int
			if err := s.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM user_folders`).Scan(&grants); err != nil {
				t.Fatal(err)
			}
			if grants != tc.want {
				t.Fatalf("after the backfill there are %d grants, want %d", grants, tc.want)
			}
		})
	}
}

// TestDeviceSettingsDropsAccountWideRows. See the SQLite copy: the
// account-wide rows name no device, so the upgrade drops them and the
// table that replaces them takes writes straight away.
func TestDeviceSettingsDropsAccountWideRows(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	ctx := context.Background()
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	reset(t, s)
	through, ok := migrationsThrough("deviceSettings")
	if !ok {
		t.Fatal("deviceSettings is no longer a known migration")
	}
	now := time.Now().UTC()
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO schema_migrations(version, applied_at) VALUES ($1, $2)`, i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO users
		(id, name, argon2_hash, created_at) VALUES ('u1', 'u1', 'x', $1)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO user_settings
		(user_id, key, value, updated_at) VALUES ('u1', 'reader.font', 'literata', $1)`, now); err != nil {
		t.Fatal(err)
	}

	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var old bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT to_regclass('user_settings') IS NOT NULL`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if old {
		t.Fatal("user_settings survived the upgrade")
	}
	got, err := s.GetDeviceSettings(ctx, "u1", "any-device")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("account-wide settings leaked to a device: %v", got)
	}
	if err := s.PutDeviceSettings(ctx, "u1", "phone", []store.DeviceSetting{
		{Key: "reader.font", Value: "inter", UpdatedAt: time.Now().UTC()},
	}, 256); err != nil {
		t.Fatalf("writing after the upgrade: %v", err)
	}
}

// TestBaselineIsFrozen. See the SQLite copy: migration 1 has shipped, so
// a column added to it reaches new installations and no existing one.
// When this digest changes, move the change into a new entry in
// `migrations` and update the digest in the same commit.
func TestBaselineIsFrozen(t *testing.T) {
	const want = "46f6fb4468968b615052212879c831e3823a3ee28797e43b40ae35f73d5d9afd"
	got := fmt.Sprintf("%x", sha256.Sum256([]byte(schema)))
	if got != want {
		t.Fatalf("the baseline changed (%s).\n"+
			"It has shipped: append a migration instead of editing it.", got)
	}
	if migrations[0] != schema {
		t.Fatal("migrations[0] is no longer the baseline")
	}
}

func TestCrossPointUpgradeKeepsInferenceOptIn(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	reset(t, s)
	defer s.Close()
	ctx := t.Context()
	through, ok := migrationsThrough("crosspointSessions")
	if !ok {
		t.Fatal("missing migration boundary")
	}
	now := time.Now().UTC().Truncate(time.Second)
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, q(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`), i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CreateUser(ctx, store.User{ID: "u1", Name: "u1", Argon2Hash: "x", KosyncEnabled: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateKosyncDevice(ctx, store.KosyncDevice{UserID: "u1", DeviceSlot: "x3", KeySHA256: "key"}); err != nil {
		t.Fatal(err)
	}
	work, _, err := s.CreatePendingWork(ctx, "u1", "md5")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AppendSessions(ctx, "u1", []store.Session{{SessionID: "old-inferred", WorkID: work, DeviceID: "kosync:x3", StartedAt: now.Add(-time.Minute), EndedAt: now, Origin: store.OriginInferred}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	d, err := s.KosyncDeviceByKey(ctx, "key")
	if err != nil || d.MeasuredSessionsFrom != nil || d.RevokedAt != nil {
		t.Fatalf("credential changed during upgrade: %+v %v", d, err)
	}
	sessions, err := s.SessionsInRange(ctx, "u1", now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil || len(sessions) != 1 || sessions[0].Origin != store.OriginInferred {
		t.Fatalf("historical session changed: %+v %v", sessions, err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestExtendedMetadataUpgrade(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	reset(t, s)
	defer s.Close()
	ctx := t.Context()
	through, ok := migrationsThrough("extendedMetadata")
	if !ok {
		t.Fatal("missing migration boundary")
	}
	now := time.Now().UTC().Truncate(time.Second)
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, q(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`), i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CreateUser(ctx, store.User{ID: "u1", Name: "u1", Argon2Hash: "x", KosyncEnabled: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveWork(ctx, "u1", store.Work{ID: "w", UserID: "u1", Title: "Book", CreatedAt: now}, nil, []store.Identifier{{Kind: "sha256", Value: "one"}}, false); err != nil {
		t.Fatal(err)
	}
	write := store.WorkMetadataWrite{ID: "one", WriterID: "reader", Revision: 1, Field: "author", Value: `"Ada"`}
	if err := s.WriteWorkMetadata(ctx, "u1", "w", write); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadWorkMetadata(ctx, "u1", "w")
	if err != nil || len(got.Fields) != 1 || got.Fields[0].Value != write.Value {
		t.Fatalf("metadata lost: %+v %v", got, err)
	}
	write.Value = `"Eve"`
	if err := s.WriteWorkMetadata(ctx, "u1", "w", write); err != store.ErrIDMismatch {
		t.Fatalf("lost write receipt: %v", err)
	}
	write.ID = "two"
	write.Field = "subtitle"
	if err := s.WriteWorkMetadata(ctx, "u1", "w", write); err != nil {
		t.Fatal(err)
	}
}

func TestRecordingRevisionUpgrade(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	reset(t, s)
	ctx := t.Context()
	through, ok := migrationsThrough("recordingRevision")
	if !ok {
		t.Fatal("missing migration boundary")
	}
	now := time.Now().UTC()
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, q(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`), i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	u := storetest.MkUser(t, s, "listener")
	w := storetest.MkWork(t, s, u, "work", "edition")
	if _, err := s.db.ExecContext(ctx, q(`INSERT INTO audiobook_links
		(user_id, work_id, peer_identity, abs_item_id, generation, mapping_key, source, state, created_at, updated_at)
		VALUES (?, ?, 'peer', 'item', 'original', 'chapters', 'manual', 'active', ?, ?)`), u.ID, w.ID, now, now); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	link, err := s.AudiobookLinkByItem(ctx, u.ID, "peer", "item")
	if err != nil || link.RecordingGeneration != "original" || link.RecordingMappingKey != "chapters" {
		t.Fatalf("upgrade changed the download revision inputs: %+v %v", link, err)
	}
}
