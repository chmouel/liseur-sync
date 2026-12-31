package sqlite

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

// TestMigrateUpgradesAnOlderDatabase. A database that applied the
// baseline before the claim columns existed must gain them on the next
// start. This is the case a fresh-database test cannot see: every
// migration runs on a new file, so a schema change made by editing the
// baseline passes the suite and leaves a running deployment behind,
// answering every catalog read with an error about a missing column.
func TestMigrateUpgradesAnOlderDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	// Stand up the database as an older release left it: the baseline,
	// recorded as applied, and nothing after it.
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO schema_migrations(version, applied_at) VALUES (1, ?)`,
		time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	created := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO users
		(id, name, argon2_hash, created_at) VALUES ('old-user', 'old-user', 'x', ?)`, created); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO folders
		(id, name, root_path, kind, created_at, updated_at)
		VALUES ('old-folder', 'Old', '/old', 'plain', ?, ?)`, created, created); err != nil {
		t.Fatal(err)
	}

	if _, err := s.db.ExecContext(ctx, `INSERT INTO books
		(id, folder_id, status, relative_path, size_bytes, mtime, content_sha256, created_at, updated_at)
		VALUES ('old-book', 'old-folder', 'active', 'a/b.epub', 1, ?, 'sha', ?, ?)`, created, created, created); err != nil {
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
			`SELECT COUNT(*) FROM pragma_table_info('book_series_overrides')
			 WHERE name = ?`, column).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("book_series_overrides.%s is missing after the upgrade", column)
		}
	}

	var applied int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != len(migrations) {
		t.Errorf("applied migration %d, want %d", applied, len(migrations))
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
}

// TestBackfillLeavesAConfiguredServerAlone. Migration 6 repairs a server
// that migration 4 left with no grants at all. A server where somebody
// has assigned anything is somebody's decision, and the backfill must
// not have an opinion about it — least of all one that hands a second
// reader a library they were never given.
func TestBackfillLeavesAConfiguredServerAlone(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		seed  string
		want  int
		grant []string
	}{
		{
			name: "nothing assigned is the broken state and is repaired",
			want: 4, // two accounts times two folders
		},
		{
			name:  "one deliberate grant means hands off",
			seed:  `INSERT INTO user_folders VALUES ('u1', 'f1')`,
			want:  1,
			grant: []string{"u1|f1"},
		},
		{
			name: "a split library stays split",
			seed: `INSERT INTO user_folders VALUES ('u1', 'f1'), ('u2', 'f2')`,
			want: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "old.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { s.Close() })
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
					`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
					i+1, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
					t.Fatal(err)
				}
			}
			now := time.Now().UTC().Format(time.RFC3339Nano)
			for _, id := range []string{"u1", "u2"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO users
					(id, name, argon2_hash, created_at) VALUES (?, ?, 'x', ?)`,
					id, id, now); err != nil {
					t.Fatal(err)
				}
			}
			// u2 is disabled on purpose: it still gets its grants back,
			// because disabling refuses its credentials anyway and
			// leaving it out would empty its library on the day somebody
			// enables it again.
			if _, err := s.db.ExecContext(ctx,
				`UPDATE users SET disabled_at = ? WHERE id = 'u2'`, now); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"f1", "f2"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO folders
					(id, name, root_path, kind, created_at, updated_at)
					VALUES (?, ?, ?, 'plain', ?, ?)`,
					id, id, "/"+id, now, now); err != nil {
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
			for _, pair := range tc.grant {
				var one int
				if err := s.db.QueryRowContext(ctx,
					`SELECT 1 FROM user_folders WHERE user_id || '|' || folder_id = ?`,
					pair).Scan(&one); err != nil {
					t.Fatalf("the grant %q did not survive: %v", pair, err)
				}
			}
			// Running it again changes nothing, whichever branch it took.
			if err := s.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			var again int
			if err := s.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM user_folders`).Scan(&again); err != nil {
				t.Fatal(err)
			}
			if again != tc.want {
				t.Fatalf("a second migration changed the grants to %d, want %d", again, tc.want)
			}
		})
	}
}

// TestBackfillIsANoOpOnAFreshDatabase. A new installation has no
// accounts and no folders when the slice runs, so the backfill has
// nothing to find and must leave no trace. A folder added afterwards
// gets the grant its creator asked for and nothing else.
func TestBackfillIsANoOpOnAFreshDatabase(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "fresh.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var grants int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_folders`).Scan(&grants); err != nil {
		t.Fatal(err)
	}
	if grants != 0 {
		t.Fatalf("a fresh database came up with %d grants, want none", grants)
	}
}

// TestDeviceSettingsDropsAccountWideRows. Settings used to be one map per
// account; from the deviceSettings migration on they belong to the
// device that wrote them (ADR-0050). The old rows name no device, so
// there is nobody to hand them to: the upgrade drops them, and the
// first device to sync uploads its own again.
func TestDeviceSettingsDropsAccountWideRows(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	through, ok := migrationsThrough("deviceSettings")
	if !ok {
		t.Fatal("deviceSettings is no longer a known migration")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO users
		(id, name, argon2_hash, created_at) VALUES ('u1', 'u1', 'x', ?)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO user_settings
		(user_id, key, value, updated_at) VALUES ('u1', 'reader.font', 'literata', ?)`, now); err != nil {
		t.Fatal(err)
	}

	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var old int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'user_settings'`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if old != 0 {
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

// TestBaselineIsFrozen. Migration 1 is the baseline, and it has shipped:
// a database that applied it will never apply it again, so a column
// added to it reaches new installations and no existing one. That is not
// a hypothetical — it is how a deployment came to answer every catalog
// read with an error about a missing column. Adding to the baseline
// changes this digest; when it does, move the change into a new entry in
// `migrations` and update the digest here in the same commit.
func TestBaselineIsFrozen(t *testing.T) {
	const want = "9127085c2e862ecaa9e4ebd335044c62c79f86691f99a1edf58e6f7f9cce479e"
	got := fmt.Sprintf("%x", sha256.Sum256([]byte(schema)))
	if got != want {
		t.Fatalf("the baseline changed (%s).\n"+
			"It has shipped: append a migration instead of editing it.", got)
	}
	if migrations[0] != schema {
		t.Fatal("migrations[0] is no longer the baseline")
	}
}

// TestMigrationBoundariesAreNamed keeps the historical fixtures honest.
// A boundary resolved by name survives an appended migration; one
// counted back from the end does not, and quietly rebuilds a different
// database than the test says it does.
func TestMigrationBoundariesAreNamed(t *testing.T) {
	through, ok := migrationsThrough("folderBackfill")
	if !ok {
		t.Fatal("folderBackfill is no longer a known migration")
	}
	if len(through) != 5 || through[len(through)-1] != annotationSync {
		t.Fatalf("the pre-backfill boundary moved: %d migrations", len(through))
	}
	if _, ok := migrationsThrough("no-such-migration"); ok {
		t.Fatal("an unknown migration name must not resolve to a boundary")
	}
	if first, ok := migrationsThrough("schema"); !ok || len(first) != 0 {
		t.Fatalf("the baseline boundary must be empty: %d", len(first))
	}
}

// TestRollupPageUsesItsIndex proves the bounded oldest-first read is
// served by the appended index rather than scanning and sorting the
// account's whole eligible history.
func TestRollupPageUsesItsIndex(t *testing.T) {
	s := openStore(t).(*Store)
	rows, err := s.db.QueryContext(t.Context(),
		`EXPLAIN QUERY PLAN SELECT session_id FROM sessions s
		 WHERE user_id = ? AND ended_at < ? AND source_key IS NULL
		 ORDER BY started_at, session_id LIMIT 500`, "u1", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		plan += detail + "\n"
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan, "sessions_rollup_page") {
		t.Fatalf("the rollup page does not use its index:\n%s", plan)
	}
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("the rollup page still sorts the whole history:\n%s", plan)
	}
}

var _ store.Store = (*Store)(nil)

func TestCrossPointUpgradeKeepsInferenceOptIn(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "upgrade.db"))
	if err != nil {
		t.Fatal(err)
	}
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
		if _, err := s.db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, i+1, formatTime(now)); err != nil {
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
	s, err := Open(filepath.Join(t.TempDir(), "upgrade.db"))
	if err != nil {
		t.Fatal(err)
	}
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
		if _, err := s.db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, i+1, formatTime(now)); err != nil {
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
	s, err := Open(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := t.Context()
	through, ok := migrationsThrough("recordingRevision")
	if !ok {
		t.Fatal("missing migration boundary")
	}
	now := formatTime(time.Now())
	for i, m := range through {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, i+1, now); err != nil {
			t.Fatal(err)
		}
	}
	u := storetest.MkUser(t, s, "listener")
	w := storetest.MkWork(t, s, u, "work", "edition")
	if _, err := s.db.ExecContext(ctx, `INSERT INTO audiobook_links
		(user_id, work_id, peer_identity, abs_item_id, generation, mapping_key, source, state, created_at, updated_at)
		VALUES (?, ?, 'peer', 'item', 'original', 'chapters', 'manual', 'active', ?, ?)`, u.ID, w.ID, now, now); err != nil {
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
