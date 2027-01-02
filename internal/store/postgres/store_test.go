package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/chmouel/liseur-sync/internal/store"
	"github.com/chmouel/liseur-sync/internal/store/storetest"
)

// TestStore runs the shared backend suite against PostgreSQL. Skipped
// unless LISEUR_PG_TEST_DSN is set (point it at a throwaway database —
// the suite drops and recreates everything).
func TestStore(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	open := func(t *testing.T) store.Store {
		t.Helper()
		s, err := Open(dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		reset(t, s)
		if err := s.Migrate(context.Background()); err != nil {
			t.Fatal(err)
		}
		return s
	}
	storetest.Run(t, open)
}

// reset drops all tables so each test starts from an empty schema.
func reset(t *testing.T, s *Store) {
	t.Helper()
	tables := []string{
		"collection_layouts",
		"smart_shelves",
		"catalog_clock", "catalog_changed_books", "catalog_reset",
		"evaluation_receipts", "work_evaluations",
		"metadata_override_receipts", "work_metadata_overrides", "work_cover_overrides",
		"book_languages", "book_tags", "tags",
		"book_contributors", "contributors",
		"book_series_override_items", "book_series_overrides",
		"series_name_overrides", "series_bindings", "book_series", "series",
		"book_identifiers", "user_book_works", "user_folders",
		"book_audiobooks", "catalog_audiobooks",
		"books", "folders",
		"audiobook_session_imports", "audiobook_mappings",
		"mirror_cursors", "audiobook_links", "audiobook_link_rejections",
		"crosspoint_session_receipts", "session_supersessions", "session_tombstones", "session_rollups_v2", "session_rollups", "sessions", "ops", "annotations", "vocabulary_words", "vocabulary_reviews", "work_translations", "work_translation_stamps", "aliases", "editions",
		"works", "seq_counters", "compaction_state", "stats_revisions", "kosync_devices",
		"koplugin_devices", "pairing_codes", "invites", "auth_sessions",
		"oauth_tokens", "oauth_codes", "oauth_grants", "oauth_clients",
		"alignment_activity", "alignment_jobs", "alignment_lock",
		"user_book_reading_languages", "user_book_spotify", "user_spotify_tokens", "narrate_pairings",
		"token_scopes", "tokens", "device_settings", "user_settings", "users", "schema_migrations",
	}
	for _, tbl := range tables {
		if _, err := s.db.ExecContext(context.Background(),
			`DROP TABLE IF EXISTS `+tbl+` CASCADE`); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResetAllowsRepeatedEvaluationMigrations(t *testing.T) {
	dsn := os.Getenv("LISEUR_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("LISEUR_PG_TEST_DSN not set")
	}
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for range 2 {
		reset(t, s)
		if err := s.Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}
