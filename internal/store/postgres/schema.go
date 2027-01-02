package postgres

import "github.com/chmouel/liseur-sync/internal/store"

// schema is the whole database, in one migration.
//
// It is a baseline rather than a history, for the reason the SQLite copy
// gives: the project has never shipped, so ADR-0017 replaces
// twenty-two migrations with one description of the database as it
// should have been. The two backends are kept deliberately in step —
// same tables, same columns, same constraints — so that behaviour never
// depends on which database somebody picked.
//
// Composite, database-enforced FKs; the edition<->record FK is
// DEFERRABLE INITIALLY DEFERRED so split/merge stay single transactions.
const schema = `
-- ---------------------------------------------------------------------
-- Accounts and credentials
-- ---------------------------------------------------------------------

CREATE TABLE users (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    argon2_hash       TEXT NOT NULL,
    timezone          TEXT NOT NULL DEFAULT 'UTC',
    kosync_enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    koplugin_enabled  BOOLEAN NOT NULL DEFAULT TRUE,
    is_admin          BOOLEAN NOT NULL DEFAULT FALSE,
    disabled_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL
);

CREATE TABLE tokens (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id   TEXT NOT NULL,
    name        TEXT NOT NULL,
    scope       TEXT NOT NULL,
    sha256      TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ,
    last_used   TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ
);
CREATE INDEX tokens_user ON tokens(user_id);
CREATE UNIQUE INDEX tokens_id_user ON tokens(id, user_id);

CREATE TABLE token_scopes (
    token_id TEXT NOT NULL,
    user_id  TEXT NOT NULL,
    scope    TEXT NOT NULL,
    PRIMARY KEY (token_id, scope),
    FOREIGN KEY (token_id, user_id)
        REFERENCES tokens(id, user_id) ON DELETE CASCADE
);
CREATE INDEX token_scopes_user ON token_scopes(user_id, token_id);

CREATE OR REPLACE FUNCTION sync_legacy_token_scope()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.scope <> '' THEN
        INSERT INTO token_scopes (token_id, user_id, scope)
        VALUES (NEW.id, NEW.user_id, NEW.scope)
        ON CONFLICT (token_id, scope) DO NOTHING;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER tokens_scope_legacy_insert
AFTER INSERT ON tokens
FOR EACH ROW EXECUTE FUNCTION sync_legacy_token_scope();

CREATE TABLE auth_sessions (
    id                 TEXT PRIMARY KEY,
    user_id            TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sha256             TEXT NOT NULL UNIQUE,
    kind               TEXT NOT NULL,
    csrf_token_sha256  TEXT,
    created_at         TIMESTAMPTZ NOT NULL,
    expires_at         TIMESTAMPTZ NOT NULL,
    revoked_at         TIMESTAMPTZ
);
CREATE INDEX auth_sessions_user ON auth_sessions(user_id);

CREATE TABLE invites (
    id           TEXT PRIMARY KEY,
    code_sha256  TEXT NOT NULL UNIQUE,
    created_by   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at   TIMESTAMPTZ NOT NULL,
    used_by      TEXT,
    used_at      TIMESTAMPTZ
);

CREATE TABLE pairing_codes (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_sha256 TEXT NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ
);

CREATE TABLE kosync_devices (
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_slot TEXT NOT NULL,
    key_sha256  TEXT NOT NULL UNIQUE,
    label       TEXT NOT NULL DEFAULT '',
    revoked_at  TIMESTAMPTZ,
    PRIMARY KEY (user_id, device_slot)
);

CREATE TABLE koplugin_devices (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_sha256 TEXT NOT NULL UNIQUE,
    label        TEXT NOT NULL DEFAULT '',
    device_id    TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL,
    revoked_at   TIMESTAMPTZ
);

-- ---------------------------------------------------------------------
-- Reading identity and position sync
-- ---------------------------------------------------------------------

CREATE TABLE seq_counters (
    user_id  TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    next_seq BIGINT NOT NULL DEFAULT 1
);

CREATE TABLE works (
    id         TEXT NOT NULL,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    pending    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, id)
);

CREATE TABLE editions (
    user_id    TEXT NOT NULL,
    sha256     TEXT NOT NULL,
    work_id    TEXT NOT NULL,
    page_count BIGINT,
    char_count BIGINT,
    meta_json  BYTEA,
    PRIMARY KEY (user_id, sha256),
    UNIQUE (user_id, sha256, work_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);

CREATE TABLE aliases (
    user_id TEXT NOT NULL,
    kind    TEXT NOT NULL,
    value   TEXT NOT NULL,
    work_id TEXT NOT NULL,
    PRIMARY KEY (user_id, kind, value),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);

CREATE TABLE ops (
    user_id             TEXT NOT NULL,
    seq                 BIGINT NOT NULL,
    op_id               TEXT NOT NULL,
    work_id             TEXT NOT NULL,
    edition_sha         TEXT,
    device_id           TEXT NOT NULL,
    client_ts           TIMESTAMPTZ NOT NULL,
    progression         DOUBLE PRECISION NOT NULL,
    locator_json        BYTEA,
    foreign_pos         TEXT,
    origin              TEXT NOT NULL,
    origin_alias        TEXT,
    received_at         TIMESTAMPTZ NOT NULL,
    inferred_session_id TEXT,
    PRIMARY KEY (user_id, seq),
    UNIQUE (user_id, op_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, edition_sha, work_id)
        REFERENCES editions(user_id, sha256, work_id)
        DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX ops_work_seq ON ops(user_id, work_id, seq);
CREATE INDEX ops_device_received ON ops(user_id, device_id, received_at);
CREATE INDEX idx_ops_inference_pending
    ON ops(user_id, received_at)
    WHERE origin = 'kosync' AND inferred_session_id IS NULL;

CREATE TABLE sessions (
    user_id      TEXT NOT NULL,
    session_id   TEXT NOT NULL,
    work_id      TEXT NOT NULL,
    edition_sha  TEXT,
    device_id    TEXT NOT NULL,
    started_at   TIMESTAMPTZ NOT NULL,
    ended_at     TIMESTAMPTZ NOT NULL,
    start_prog   DOUBLE PRECISION NOT NULL,
    end_prog     DOUBLE PRECISION NOT NULL,
    idle_ms      BIGINT NOT NULL DEFAULT 0,
    origin       TEXT NOT NULL,
    origin_alias TEXT,
    source_key   TEXT,
    received_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, session_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, edition_sha, work_id)
        REFERENCES editions(user_id, sha256, work_id)
        DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX sessions_work_started ON sessions(user_id, work_id, started_at);

CREATE TABLE session_supersessions (
    user_id     TEXT NOT NULL,
    source_key  TEXT NOT NULL,
    revision    BIGINT NOT NULL,
    session_id  TEXT NOT NULL,
    received_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, source_key, revision),
    FOREIGN KEY (user_id, session_id)
        REFERENCES sessions(user_id, session_id) ON DELETE CASCADE
);
CREATE INDEX supersessions_latest
    ON session_supersessions(user_id, source_key, revision DESC);

CREATE TABLE session_rollups (
    user_id        TEXT NOT NULL,
    work_id        TEXT NOT NULL,
    day            TEXT NOT NULL,
    active_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    pages          DOUBLE PRECISION NOT NULL DEFAULT 0,
    prog_delta     DOUBLE PRECISION NOT NULL DEFAULT 0,
    session_count  BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, work_id, day),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);

CREATE TABLE session_tombstones (
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id  TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    PRIMARY KEY (user_id, session_id)
);

CREATE TABLE compaction_state (
    user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    horizon BIGINT NOT NULL DEFAULT 0
);

-- ---------------------------------------------------------------------
-- The catalog: folders on disk, reflected
-- ---------------------------------------------------------------------

CREATE TABLE folders (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    root_path  TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('plain', 'calibre')),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX folders_root ON folders(root_path);

CREATE TABLE books (
    id                  TEXT PRIMARY KEY,
    folder_id           TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    status              TEXT NOT NULL CHECK (status IN ('active', 'missing')),

    relative_path       TEXT NOT NULL,
    size_bytes          BIGINT NOT NULL CHECK (size_bytes >= 0),
    mtime               TIMESTAMPTZ NOT NULL,
    content_sha256      TEXT NOT NULL,
    original_filename   TEXT NOT NULL DEFAULT '',
    media_type          TEXT NOT NULL DEFAULT 'application/epub+zip',
    calibre_id          BIGINT,
    cover_relative_path TEXT,
    cover_sha256        TEXT,

    title               TEXT NOT NULL DEFAULT '',
    subtitle            TEXT NOT NULL DEFAULT '',
    description         TEXT NOT NULL DEFAULT '',
    publisher           TEXT NOT NULL DEFAULT '',
    published_date      TEXT NOT NULL DEFAULT '',

    search_vector       tsvector,

    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    seen_at             TIMESTAMPTZ,
    absent_at           TIMESTAMPTZ,
    UNIQUE (folder_id, id)
);
CREATE INDEX books_folder_status ON books(folder_id, status, created_at);
CREATE INDEX books_content ON books(content_sha256);
CREATE INDEX books_search_idx ON books USING GIN (search_vector);
CREATE UNIQUE INDEX books_folder_path ON books(folder_id, relative_path);
CREATE UNIQUE INDEX books_folder_calibre
    ON books(folder_id, calibre_id) WHERE calibre_id IS NOT NULL;

-- Series, tags and contributors belong to the library rather than to a
-- folder (ADR-0019); see the SQLite copy for why.
CREATE TABLE series (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    UNIQUE (normalized_name)
);

CREATE TABLE tags (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    UNIQUE (normalized_name)
);

CREATE TABLE contributors (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    UNIQUE (normalized_name)
);

-- Membership keeps its folder_id for the composite key to books; only
-- the entity side is library-wide (ADR-0019).
CREATE TABLE book_series (
    folder_id TEXT NOT NULL,
    book_id   TEXT NOT NULL,
    series_id TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    position  DOUBLE PRECISION,
    PRIMARY KEY (book_id, series_id),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);

CREATE TABLE book_tags (
    folder_id TEXT NOT NULL,
    book_id   TEXT NOT NULL,
    tag_id    TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, tag_id),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);

-- A series claim (ADR-0018); see the SQLite copy for why the claim is a
-- row of its own and why scope_user carries no foreign key.
CREATE TABLE book_series_overrides (
    folder_id  TEXT NOT NULL,
    book_id    TEXT NOT NULL,
    scope_user TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    updated_by TEXT NOT NULL,
    PRIMARY KEY (book_id, scope_user),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);
CREATE INDEX book_series_overrides_scope
    ON book_series_overrides(scope_user, folder_id);

CREATE TABLE book_series_override_items (
    folder_id  TEXT NOT NULL,
    book_id    TEXT NOT NULL,
    scope_user TEXT NOT NULL,
    series_id  TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    position   DOUBLE PRECISION,
    PRIMARY KEY (book_id, scope_user, series_id),
    FOREIGN KEY (book_id, scope_user)
        REFERENCES book_series_overrides(book_id, scope_user) ON DELETE CASCADE
);
CREATE INDEX book_series_override_items_series
    ON book_series_override_items(series_id, scope_user);

-- A renamed series (ADR-0020); see the SQLite copy for why the scanned
-- name stays the fold key and why normalized_name is stored.
CREATE TABLE series_name_overrides (
    series_id       TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    scope_user      TEXT NOT NULL,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    updated_by      TEXT NOT NULL,
    PRIMARY KEY (series_id, scope_user)
);
CREATE INDEX series_name_overrides_scope
    ON series_name_overrides(scope_user, normalized_name);

-- Where an observed series name is bound (ADR-0021); see the SQLite copy
-- for why a merge is a binding rather than a delete, and why a binding
-- outlives the name that produced it.
CREATE TABLE series_bindings (
    id              TEXT PRIMARY KEY,
    folder_id       TEXT REFERENCES folders(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    series_id       TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL,
    created_by      TEXT NOT NULL
);
CREATE UNIQUE INDEX series_bindings_key
    ON series_bindings(COALESCE(folder_id, ''), normalized_name);
CREATE INDEX series_bindings_series ON series_bindings(series_id);

CREATE TABLE book_contributors (
    folder_id      TEXT NOT NULL,
    book_id        TEXT NOT NULL,
    contributor_id TEXT NOT NULL REFERENCES contributors(id) ON DELETE CASCADE,
    role           TEXT NOT NULL,
    position       INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (book_id, contributor_id, role),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);

CREATE TABLE book_identifiers (
    folder_id TEXT NOT NULL,
    book_id   TEXT NOT NULL,
    scheme    TEXT NOT NULL,
    value     TEXT NOT NULL,
    PRIMARY KEY (book_id, scheme, value),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);
CREATE INDEX book_identifiers_lookup
    ON book_identifiers(folder_id, scheme, value);

CREATE TABLE book_languages (
    folder_id TEXT NOT NULL,
    book_id   TEXT NOT NULL,
    language  TEXT NOT NULL,
    PRIMARY KEY (book_id, language),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE
);

CREATE TABLE user_book_works (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    folder_id  TEXT NOT NULL,
    book_id    TEXT NOT NULL,
    work_id    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, book_id),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, work_id)
        REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX user_book_works_work ON user_book_works(user_id, work_id);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL
);
`

// claimRevisions is the SQLite copy's migration 2; see it for why these
// columns arrive as a migration rather than as an edit to the baseline.
const claimRevisions = `
ALTER TABLE book_series_overrides ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE book_series_overrides ADD COLUMN client_ts TEXT;
ALTER TABLE book_series_overrides ADD COLUMN request_hash TEXT;
`

// folderUploads is the SQLite copy's migration 3 (ADR-0023).
const folderUploads = `
ALTER TABLE folders ADD COLUMN accepts_uploads BOOLEAN NOT NULL DEFAULT FALSE;
`

// folderAccess is migration 4. Grants are explicit: no account and no
// folder receives one implicitly, and administrator status confers none
// (ADR-0027). Migration 6 backfills the accounts this left stranded, and
// ADR-0029 gives a new folder a grant for the account named when it was
// created.
const folderAccess = `
CREATE TABLE user_folders (
    user_id   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, folder_id)
);

CREATE INDEX user_folders_folder ON user_folders(folder_id);
`

// annotationSync is migration 5 (ADR-0028); see the SQLite copy for
// what an annotation is and why most of its columns are nullable.
const annotationSync = `
ALTER TABLE seq_counters ADD COLUMN next_annotation_seq BIGINT NOT NULL DEFAULT 1;

CREATE TABLE annotations (
    user_id      TEXT NOT NULL,
    id           TEXT NOT NULL,
    seq          BIGINT NOT NULL,
    rev          BIGINT NOT NULL,
    work_id      TEXT NOT NULL,
    edition_sha  TEXT,
    kind         TEXT NOT NULL CHECK (kind IN ('highlight', 'note', 'bookmark')),
    locator_json BYTEA,
    progression  DOUBLE PRECISION,
    excerpt      TEXT NOT NULL DEFAULT '',
    color        TEXT NOT NULL DEFAULT '',
    body         TEXT NOT NULL DEFAULT '',
    device_id    TEXT NOT NULL DEFAULT '',
    client_ts    TIMESTAMPTZ,
    updated_at   TIMESTAMPTZ NOT NULL,
    deleted_at   TIMESTAMPTZ,
    PRIMARY KEY (user_id, id),
    UNIQUE (user_id, seq),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, edition_sha, work_id)
        REFERENCES editions(user_id, sha256, work_id)
        DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX annotations_work ON annotations(user_id, work_id, deleted_at);
CREATE INDEX annotations_tombstones ON annotations(user_id, deleted_at)
    WHERE deleted_at IS NOT NULL;
`

// folderBackfill is migration 6 (ADR-0029); see the SQLite copy for the
// argument. The guard fires only when no grant exists anywhere, so a
// server where anybody has assigned anything is left alone.
const folderBackfill = `
INSERT INTO user_folders (user_id, folder_id)
SELECT u.id, f.id FROM users u CROSS JOIN folders f
WHERE NOT EXISTS (SELECT 1 FROM user_folders);
`

const statisticsStorage = `
ALTER TABLE sessions ADD COLUMN active_ms BIGINT;
ALTER TABLE sessions ADD COLUMN reported_pages DOUBLE PRECISION;

CREATE TABLE stats_revisions (
    user_id  TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    revision BIGINT NOT NULL DEFAULT 0
);
INSERT INTO stats_revisions (user_id, revision)
SELECT id, 0 FROM users
ON CONFLICT (user_id) DO NOTHING;

CREATE TABLE session_rollups_v2 (
    user_id                 TEXT NOT NULL,
    work_id                 TEXT NOT NULL,
    day                     TEXT NOT NULL,
    timezone                TEXT NOT NULL,
    attribution_version     BIGINT NOT NULL DEFAULT 2 CHECK (attribution_version = 2),
    active_seconds          DOUBLE PRECISION NOT NULL DEFAULT 0,
    pages                   DOUBLE PRECISION NOT NULL DEFAULT 0,
    prog_delta              DOUBLE PRECISION NOT NULL DEFAULT 0,
    session_count           BIGINT NOT NULL DEFAULT 0,
    measured_active_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    measured_prog_delta     DOUBLE PRECISION NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, work_id, day, timezone),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX session_rollups_v2_user_day ON session_rollups_v2(user_id, day);

ALTER TABLE session_tombstones ADD COLUMN work_id TEXT;
ALTER TABLE session_tombstones ADD COLUMN day TEXT;
ALTER TABLE session_tombstones ADD COLUMN timezone TEXT;
ALTER TABLE session_tombstones ADD COLUMN attribution_version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN present BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE session_tombstones ADD COLUMN active_seconds DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN pages DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN prog_delta DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN measured_active_seconds DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN measured_prog_delta DOUBLE PRECISION NOT NULL DEFAULT 0;
CREATE INDEX session_tombstones_user_work ON session_tombstones(user_id, work_id);

CREATE OR REPLACE FUNCTION ensure_stats_revision_row()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO stats_revisions (user_id, revision) VALUES (NEW.id, 0)
    ON CONFLICT (user_id) DO NOTHING;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION bump_stats_revision(p_user_id TEXT)
RETURNS VOID
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT p_user_id, 1 WHERE EXISTS (SELECT 1 FROM users WHERE id = p_user_id)
    ON CONFLICT (user_id) DO UPDATE SET revision = stats_revisions.revision + 1;
END;
$$;

CREATE OR REPLACE FUNCTION bump_stats_revision_new()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM bump_stats_revision(NEW.user_id);
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION bump_stats_revision_old()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM bump_stats_revision(OLD.user_id);
    RETURN OLD;
END;
$$;

CREATE OR REPLACE FUNCTION bump_stats_revision_user_timezone()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM bump_stats_revision(NEW.id);
    RETURN NEW;
END;
$$;

CREATE TRIGGER stats_revisions_users_insert
AFTER INSERT ON users
FOR EACH ROW EXECUTE FUNCTION ensure_stats_revision_row();
CREATE TRIGGER stats_revisions_users_timezone_update
AFTER UPDATE OF timezone ON users
FOR EACH ROW WHEN (OLD.timezone IS DISTINCT FROM NEW.timezone)
EXECUTE FUNCTION bump_stats_revision_user_timezone();

CREATE TRIGGER stats_revisions_sessions_insert AFTER INSERT ON sessions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_sessions_update AFTER UPDATE ON sessions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_sessions_delete AFTER DELETE ON sessions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_supersessions_insert AFTER INSERT ON session_supersessions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_supersessions_delete AFTER DELETE ON session_supersessions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_rollups_insert AFTER INSERT ON session_rollups FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_rollups_update AFTER UPDATE ON session_rollups FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_rollups_delete AFTER DELETE ON session_rollups FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_rollups_v2_insert AFTER INSERT ON session_rollups_v2 FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_rollups_v2_update AFTER UPDATE ON session_rollups_v2 FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_rollups_v2_delete AFTER DELETE ON session_rollups_v2 FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_tombstones_insert AFTER INSERT ON session_tombstones FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_tombstones_update AFTER UPDATE ON session_tombstones FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_tombstones_delete AFTER DELETE ON session_tombstones FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_ops_insert AFTER INSERT ON ops FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_ops_update AFTER UPDATE ON ops FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_ops_delete AFTER DELETE ON ops FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_works_insert AFTER INSERT ON works FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_works_update AFTER UPDATE ON works FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_works_delete AFTER DELETE ON works FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
CREATE TRIGGER stats_revisions_editions_insert AFTER INSERT ON editions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_editions_update AFTER UPDATE ON editions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_new();
CREATE TRIGGER stats_revisions_editions_delete AFTER DELETE ON editions FOR EACH ROW EXECUTE FUNCTION bump_stats_revision_old();
`

const comparisonRollupEvidence = `
ALTER TABLE session_rollups_v2 ADD COLUMN comparison_active_ms BIGINT;
ALTER TABLE session_tombstones ADD COLUMN comparison_active_ms BIGINT;
`

// rollupOldestPageIndex serves the rollup job's bounded oldest-first
// read. sessions_work_started leads with work_id, so it cannot answer
// "the oldest sittings across every work" without scanning and sorting
// the account's whole eligible history every hour.
const rollupOldestPageIndex = `
CREATE INDEX IF NOT EXISTS sessions_rollup_page
    ON sessions(user_id, started_at, session_id)
    WHERE source_key IS NULL;
`

// readerPromptTemplate holds the prompt the browser reader copies to
// the clipboard for a highlighted passage, for the reason the SQLite
// copy gives.
const readerPromptTemplate = `
ALTER TABLE users ADD COLUMN reader_prompt_template TEXT NOT NULL DEFAULT '';
`

const userSettingsTable = `
CREATE TABLE IF NOT EXISTS user_settings (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, key)
);
`

// bookPartialMD5 adds KOReader's document fingerprint beside the
// publication's SHA-256, for the reason the SQLite copy gives.
const bookPartialMD5 = `
ALTER TABLE books ADD COLUMN partial_md5 TEXT NOT NULL DEFAULT '';
CREATE INDEX books_partial_md5 ON books(partial_md5) WHERE partial_md5 <> '';
`

// mirrorCursors remembers what has already crossed to a KOReader peer,
// for the reason the SQLite copy gives.
const mirrorCursors = `
CREATE TABLE IF NOT EXISTS mirror_cursors (
    user_id       TEXT NOT NULL,
    work_id       TEXT NOT NULL,
    peer          TEXT NOT NULL,
    document      TEXT NOT NULL DEFAULT '',
    pushed_seq    BIGINT NOT NULL DEFAULT 0,
    pushed_at     TIMESTAMPTZ,
    remote_ts     BIGINT NOT NULL DEFAULT 0,
    pulled_at     TIMESTAMPTZ,
    last_error    TEXT NOT NULL DEFAULT '',
    last_error_at TIMESTAMPTZ,
    PRIMARY KEY (user_id, peer, work_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX mirror_cursors_document ON mirror_cursors(user_id, peer, document);
`

// mirrorPeerFiles widens that bookkeeping for a peer spoken to over its
// own API (ADR-0048), for the reason the SQLite copy gives.
const mirrorPeerFiles = `
ALTER TABLE mirror_cursors ADD COLUMN remote_file_id TEXT NOT NULL DEFAULT '';
ALTER TABLE mirror_cursors ADD COLUMN remote_checked_at TIMESTAMPTZ;
ALTER TABLE mirror_cursors ADD COLUMN pushed_mark TEXT NOT NULL DEFAULT '';
ALTER TABLE mirror_cursors ADD COLUMN peer_identity TEXT NOT NULL DEFAULT '';
`

// deviceSettings keys synced settings by device, for the reason the
// SQLite copy gives.
const deviceSettings = `
DROP TABLE IF EXISTS user_settings;
CREATE TABLE IF NOT EXISTS device_settings (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id  TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, device_id, key)
);
CREATE INDEX IF NOT EXISTS tokens_user_device ON tokens(user_id, device_id);
`

const furthestPositions = `
CREATE INDEX ops_furthest ON ops(user_id, work_id, edition_sha, origin_alias, progression DESC, seq);
`

// workTranslations is the SQLite copy's migration 17 (ADR-0052): the
// per-user, per-work sentence translation cache, keyed by the client's
// opaque content hash.
const workTranslations = `
CREATE TABLE work_translations (
    user_id     TEXT NOT NULL,
    work_id     TEXT NOT NULL,
    key         TEXT NOT NULL,
    translation TEXT NOT NULL,
    device_id   TEXT NOT NULL DEFAULT '',
    updated_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, work_id, key),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX work_translations_eviction ON work_translations(user_id, updated_at);
`

// workTranslationStamps is the SQLite copy's migration 18 (ADR-0052):
// the per-user high-water mark a translation stamp is allocated above.
const workTranslationStamps = `
CREATE TABLE work_translation_stamps (
    user_id TEXT NOT NULL PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    high    TIMESTAMPTZ NOT NULL
);
`

// furthestFloor is the SQLite copy's migration 19 (ADR-0054): the op
// sequence at or below which a work's furthest candidates are forgotten.
const furthestFloor = `
ALTER TABLE works ADD COLUMN furthest_floor BIGINT NOT NULL DEFAULT 0;
`

// audiobookLinks joins Audiobookshelf library items to works (ADR-0055).
//
// A link is unique on both sides per peer, in every state, so a paused
// link still reserves its work and its item. book_id is deliberately not
// a foreign key: a replaced or deleted catalog book suspends the link
// rather than taking it away. Rejections are the pairs a reader unlinked,
// which automatic matching must not propose again.
//
// session_supersessions gains the remote server's own revision time, so
// an Audiobookshelf revision that arrives late can be recognised as older
// than the one already current. Koplugin rows leave it NULL.
const audiobookLinks = `
CREATE TABLE IF NOT EXISTS audiobook_links (
    user_id               TEXT NOT NULL,
    peer_identity         TEXT NOT NULL,
    abs_item_id           TEXT NOT NULL,
    work_id               TEXT NOT NULL,
    book_id               TEXT NOT NULL DEFAULT '',
    edition_sha           TEXT NOT NULL DEFAULT '',
    generation            TEXT NOT NULL,
    source                TEXT NOT NULL,
    state                 TEXT NOT NULL,
    confirmed_linear      BOOLEAN NOT NULL DEFAULT FALSE,
    mapping               TEXT NOT NULL DEFAULT '',
    mapping_key           TEXT NOT NULL DEFAULT '',
    pushed_seq            BIGINT NOT NULL DEFAULT 0,
    pushed_mark           TEXT NOT NULL DEFAULT '',
    remote_updated_ms     BIGINT NOT NULL DEFAULT 0,
    sessions_watermark_ms BIGINT NOT NULL DEFAULT 0,
    last_error            TEXT NOT NULL DEFAULT '',
    created_at            TIMESTAMPTZ NOT NULL,
    updated_at            TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, peer_identity, abs_item_id),
    UNIQUE (user_id, peer_identity, work_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS audiobook_link_rejections (
    user_id       TEXT NOT NULL,
    peer_identity TEXT NOT NULL,
    work_id       TEXT NOT NULL,
    abs_item_id   TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, peer_identity, work_id, abs_item_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS audiobook_mappings (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mapping_key TEXT NOT NULL,
    mapping TEXT NOT NULL,
    PRIMARY KEY (user_id, mapping_key)
);
CREATE TABLE IF NOT EXISTS audiobook_session_imports (
    user_id TEXT NOT NULL,
    source_key TEXT NOT NULL,
    mapping_key TEXT NOT NULL,
    first_imported_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, source_key),
    FOREIGN KEY (user_id, mapping_key) REFERENCES audiobook_mappings(user_id, mapping_key) ON DELETE CASCADE
);
ALTER TABLE session_supersessions ADD COLUMN remote_updated_at TIMESTAMPTZ;
`

// watchedFolderAudiobooks is migration 20 in Postgres (ADR-0057): watched-folder
// .m4b audiobooks and their catalog-level alignment with books.
const watchedFolderAudiobooks = `
CREATE TABLE IF NOT EXISTS catalog_audiobooks (
    id               TEXT NOT NULL PRIMARY KEY,
    folder_id        TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    status           TEXT NOT NULL CHECK (status IN ('active', 'missing')),
    relative_path    TEXT NOT NULL,
    calibre_id       BIGINT,
    size_bytes       BIGINT NOT NULL,
    mtime            TIMESTAMPTZ NOT NULL,
    content_sha256   TEXT NOT NULL,
    cue_mtime        TIMESTAMPTZ,
    cue_size_bytes   BIGINT NOT NULL DEFAULT 0,
    title            TEXT NOT NULL,
    authors_json     TEXT NOT NULL DEFAULT '[]',
    narrators_json   TEXT NOT NULL DEFAULT '[]',
    series_name      TEXT NOT NULL DEFAULT '',
    asin             TEXT NOT NULL DEFAULT '',
    isbn             TEXT NOT NULL DEFAULT '',
    duration_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    chapters_json    TEXT NOT NULL DEFAULT '[]',
    seen_at          TIMESTAMPTZ,
    absent_at        TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    UNIQUE (folder_id, relative_path)
);
CREATE UNIQUE INDEX IF NOT EXISTS catalog_audiobooks_calibre_id
    ON catalog_audiobooks(folder_id, calibre_id) WHERE calibre_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS catalog_audiobooks_folder_status
    ON catalog_audiobooks(folder_id, status);

CREATE TABLE IF NOT EXISTS book_audiobooks (
    book_id       TEXT NOT NULL PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    audiobook_id  TEXT NOT NULL UNIQUE REFERENCES catalog_audiobooks(id) ON DELETE CASCADE,
    edition_sha   TEXT NOT NULL,
    audiobook_sha TEXT NOT NULL,
    source        TEXT NOT NULL,
    state         TEXT NOT NULL CHECK (state IN ('active', 'unmapped')),
    mapping_key   TEXT NOT NULL,
    mapping_json  TEXT NOT NULL DEFAULT '',
    updated_at    TIMESTAMPTZ NOT NULL
);
`

const crosspointSessions = `
ALTER TABLE kosync_devices ADD COLUMN measured_sessions_from TIMESTAMPTZ;
CREATE TABLE crosspoint_session_receipts (
    user_id TEXT NOT NULL,
    device_slot TEXT NOT NULL,
    event_id TEXT NOT NULL,
    payload_hash TEXT NOT NULL,
    outcome TEXT NOT NULL CHECK (outcome IN ('stored', 'ignored')),
    work_id TEXT,
    session_id TEXT,
    PRIMARY KEY (user_id, device_slot, event_id),
    FOREIGN KEY (user_id, device_slot) REFERENCES kosync_devices(user_id, device_slot) ON DELETE CASCADE,
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX crosspoint_receipts_work ON crosspoint_session_receipts(user_id, work_id);
`

// opKinds is the SQLite copy's migration (ADR-0066): an explicit
// reading status beside the position, and a furthest index that knows
// the difference.
const opKinds = `
ALTER TABLE ops ADD COLUMN kind TEXT NOT NULL DEFAULT 'position';
ALTER TABLE ops ADD COLUMN reading_status TEXT;
ALTER TABLE ops ADD COLUMN coverage TEXT;
DROP INDEX IF EXISTS ops_furthest;
CREATE INDEX ops_furthest ON ops(user_id, work_id, edition_sha, origin_alias, kind, progression DESC, seq);
`

const workEvaluations = `
CREATE TABLE work_evaluations (
 user_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('rating', 'review')),
 value TEXT NOT NULL,
 write_id TEXT NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL,
 PRIMARY KEY (user_id, work_id, field),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE evaluation_receipts (
 user_id TEXT NOT NULL,
 write_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 fingerprint TEXT NOT NULL,
 writer_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('rating', 'review')),
 revision BIGINT NOT NULL CHECK (revision > 0),
 PRIMARY KEY (user_id, write_id),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX evaluation_receipts_revision ON evaluation_receipts(user_id, work_id, writer_id, field, revision);
`

// workMetadataOverrides is the SQLite copy's migration: a reader's own
// title, author, description and cover for a work.
const workMetadataOverrides = `
CREATE TABLE work_metadata_overrides (
 user_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('title', 'author', 'description')),
 value TEXT NOT NULL,
 write_id TEXT NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL,
 PRIMARY KEY (user_id, work_id, field),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE metadata_override_receipts (
 user_id TEXT NOT NULL,
 write_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 fingerprint TEXT NOT NULL,
 writer_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('title', 'author', 'description')),
 revision BIGINT NOT NULL CHECK (revision > 0),
 PRIMARY KEY (user_id, write_id),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX metadata_override_receipts_revision ON metadata_override_receipts(user_id, work_id, writer_id, field, revision);
CREATE TABLE work_cover_overrides (
 user_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 sha256 TEXT,
 data BYTEA,
 updated_at TIMESTAMPTZ NOT NULL,
 PRIMARY KEY (user_id, work_id),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
`

// vocabularySync is the Vocabulary Builder (ADR-0068); see the SQLite
// copy for what a word and a review are.
const vocabularySync = `
ALTER TABLE seq_counters ADD COLUMN next_vocabulary_seq BIGINT NOT NULL DEFAULT 1;

CREATE TABLE vocabulary_words (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 language TEXT NOT NULL,
 normalized TEXT NOT NULL,
 seq BIGINT NOT NULL,
 rev BIGINT NOT NULL,
 generation BIGINT NOT NULL DEFAULT 1,
 word TEXT NOT NULL,
 definition TEXT,
 translation_language TEXT,
 notes TEXT NOT NULL DEFAULT '',
 definition_edited BOOLEAN NOT NULL DEFAULT FALSE,
 definition_updated_at TIMESTAMPTZ,
 notes_updated_at TIMESTAMPTZ,
 added_at TIMESTAMPTZ NOT NULL,
 baseline_due_at TIMESTAMPTZ,
 baseline_reviewed_at TIMESTAMPTZ,
 baseline_streak INTEGER NOT NULL DEFAULT 0,
 baseline_interval_minutes INTEGER NOT NULL DEFAULT 0,
 baseline_repetitions INTEGER NOT NULL DEFAULT 0,
 occurrences_json BYTEA NOT NULL DEFAULT '[]'::bytea,
 device_id TEXT NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL,
 deleted_at TIMESTAMPTZ,
 PRIMARY KEY (user_id, language, normalized)
);
CREATE INDEX vocabulary_words_seq ON vocabulary_words(user_id, seq);

CREATE TABLE vocabulary_reviews (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 review_id TEXT NOT NULL,
 language TEXT NOT NULL,
 normalized TEXT NOT NULL,
 word_generation BIGINT NOT NULL DEFAULT 1,
 seq BIGINT NOT NULL,
 rating TEXT NOT NULL,
 reviewed_at TIMESTAMPTZ NOT NULL,
 interval_minutes INTEGER NOT NULL,
 due_at TIMESTAMPTZ NOT NULL,
 device_id TEXT NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL,
 deleted_at TIMESTAMPTZ,
 PRIMARY KEY (user_id, review_id)
);
CREATE INDEX vocabulary_reviews_seq ON vocabulary_reviews(user_id, seq);
CREATE INDEX vocabulary_reviews_word ON vocabulary_reviews(user_id, language, normalized, word_generation);
`

// oauthAssistants holds the assistant endpoint's OAuth credentials
// (ADR-0069). Codes and tokens are stored as SHA-256 hashes. They live
// apart from tokens on purpose: a lookup over tokens can never accept
// an OAuth token, and the reverse holds too.
const oauthAssistants = `
CREATE TABLE oauth_clients (
 id TEXT PRIMARY KEY,
 kind TEXT NOT NULL CHECK (kind IN ('metadata', 'registered')),
 name TEXT NOT NULL,
 redirect_uris TEXT NOT NULL DEFAULT '',
 secret_sha256 TEXT,
 created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE oauth_grants (
 id TEXT PRIMARY KEY,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 client_id TEXT NOT NULL REFERENCES oauth_clients(id) ON DELETE CASCADE,
 client_name TEXT NOT NULL,
 scopes TEXT NOT NULL,
 resource TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL,
 last_used_at TIMESTAMPTZ,
 revoked_at TIMESTAMPTZ
);
CREATE INDEX oauth_grants_user ON oauth_grants(user_id);
CREATE INDEX oauth_grants_client ON oauth_grants(client_id);

CREATE TABLE oauth_codes (
 sha256 TEXT PRIMARY KEY,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 client_id TEXT NOT NULL REFERENCES oauth_clients(id) ON DELETE CASCADE,
 client_name TEXT NOT NULL,
 redirect_uri TEXT NOT NULL,
 code_challenge TEXT NOT NULL,
 resource TEXT NOT NULL,
 scopes TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 used_at TIMESTAMPTZ,
 grant_id TEXT
);

CREATE TABLE oauth_tokens (
 sha256 TEXT PRIMARY KEY,
 grant_id TEXT NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK (kind IN ('access', 'refresh')),
 created_at TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 used_at TIMESTAMPTZ
);
CREATE INDEX oauth_tokens_grant ON oauth_tokens(grant_id);
`

// migrations is append-only, for the reason the SQLite copy gives.
const oauthClientGenerations = `
ALTER TABLE oauth_clients ADD COLUMN generation TEXT NOT NULL DEFAULT '';
UPDATE oauth_clients SET generation = gen_random_uuid()::text;
`

const oauthUnusedTokensIndex = `
CREATE INDEX oauth_tokens_unused_grant_expiry ON oauth_tokens(grant_id, expires_at) WHERE used_at IS NULL;
`

const translationPullIndex = `CREATE INDEX work_translation_pull ON work_translations(user_id, work_id, updated_at, key);`

const catalogChanges = `
CREATE TABLE catalog_clock (id INTEGER PRIMARY KEY, seq BIGINT NOT NULL, epoch TEXT NOT NULL);
INSERT INTO catalog_clock VALUES (1, 0, gen_random_uuid()::text);
CREATE TABLE catalog_changed_books (folder_id TEXT NOT NULL, book_id TEXT NOT NULL, scope TEXT NOT NULL, seq BIGINT NOT NULL, PRIMARY KEY(folder_id, book_id, scope));
CREATE INDEX catalog_changed_seq ON catalog_changed_books(folder_id, seq);
CREATE TABLE catalog_reset (scope TEXT PRIMARY KEY, seq BIGINT NOT NULL);
CREATE OR REPLACE FUNCTION record_catalog_book_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    entry RECORD;
    book TEXT;
    viewer TEXT := '';
    revision BIGINT;
BEGIN
    IF TG_OP = 'DELETE' THEN entry := OLD; ELSE entry := NEW; END IF;
    IF TG_TABLE_NAME = 'books' THEN book := entry.id; ELSE book := entry.book_id; END IF;
    IF TG_TABLE_NAME IN ('book_series_overrides', 'book_series_override_items') THEN viewer := entry.scope_user; END IF;
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1 RETURNING seq INTO revision;
    INSERT INTO catalog_changed_books VALUES (entry.folder_id, book, viewer, revision)
        ON CONFLICT(folder_id,book_id,scope) DO UPDATE SET seq = excluded.seq;
    RETURN NULL;
END $$;
CREATE TRIGGER catalog_books_add_remove AFTER INSERT OR DELETE ON books FOR EACH ROW EXECUTE FUNCTION record_catalog_book_change();
CREATE TRIGGER catalog_books_update AFTER UPDATE OF updated_at ON books FOR EACH ROW
    EXECUTE FUNCTION record_catalog_book_change();
CREATE TRIGGER catalog_book_series_changed AFTER UPDATE ON book_series FOR EACH ROW EXECUTE FUNCTION record_catalog_book_change();
CREATE TRIGGER catalog_book_series_overrides_changed AFTER INSERT OR UPDATE OR DELETE ON book_series_overrides FOR EACH ROW EXECUTE FUNCTION record_catalog_book_change();
CREATE TRIGGER catalog_book_series_override_items_changed AFTER INSERT OR UPDATE OR DELETE ON book_series_override_items FOR EACH ROW EXECUTE FUNCTION record_catalog_book_change();
CREATE OR REPLACE FUNCTION reset_catalog_cursor() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    entry RECORD;
    viewer TEXT := '';
    revision BIGINT;
BEGIN
    IF TG_OP = 'DELETE' THEN entry := OLD; ELSE entry := NEW; END IF;
    IF TG_TABLE_NAME = 'user_folders' THEN viewer := entry.user_id;
    ELSIF TG_TABLE_NAME = 'series_name_overrides' THEN viewer := entry.scope_user; END IF;
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1 RETURNING seq INTO revision;
    INSERT INTO catalog_reset VALUES (viewer, revision) ON CONFLICT(scope) DO UPDATE SET seq = excluded.seq;
    RETURN NULL;
END $$;
CREATE TRIGGER catalog_series_renamed AFTER UPDATE OR DELETE ON series FOR EACH ROW EXECUTE FUNCTION reset_catalog_cursor();
CREATE TRIGGER catalog_series_name_changed AFTER INSERT OR UPDATE OR DELETE ON series_name_overrides FOR EACH ROW EXECUTE FUNCTION reset_catalog_cursor();
CREATE TRIGGER catalog_grants_changed AFTER INSERT OR UPDATE OR DELETE ON user_folders FOR EACH ROW EXECUTE FUNCTION reset_catalog_cursor();
CREATE TRIGGER catalog_series_bindings_changed AFTER UPDATE OR DELETE ON series_bindings FOR EACH ROW EXECUTE FUNCTION reset_catalog_cursor();
CREATE TRIGGER catalog_folders_changed AFTER DELETE ON folders FOR EACH ROW EXECUTE FUNCTION reset_catalog_cursor();
`

const annotationWorkSeqIndex = `
CREATE INDEX annotations_work_seq ON annotations(user_id, work_id, seq)
`

const spotifyAudiobooks = `
CREATE TABLE user_spotify_tokens (
    user_id           TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_enc BYTEA NOT NULL,
    updated_at        TIMESTAMPTZ NOT NULL
);

CREATE TABLE user_book_spotify (
    user_id              TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id              TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    spotify_audiobook_id TEXT NOT NULL,
    title                TEXT NOT NULL,
    authors              TEXT NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, book_id)
);

CREATE INDEX user_book_spotify_book ON user_book_spotify(book_id);
`

const spotifySync = `
ALTER TABLE user_spotify_tokens ADD COLUMN client_id TEXT NOT NULL DEFAULT '';
ALTER TABLE user_book_spotify ADD COLUMN sync_state TEXT NOT NULL DEFAULT '';
`

const extendedMetadata = `
ALTER TABLE work_metadata_overrides DROP CONSTRAINT work_metadata_overrides_field_check;
ALTER TABLE work_metadata_overrides ADD CHECK (field IN ('title', 'author', 'description', 'subtitle', 'publisher', 'published_date', 'language', 'isbn', 'tags', 'genres', 'collections'));
ALTER TABLE metadata_override_receipts DROP CONSTRAINT metadata_override_receipts_field_check;
ALTER TABLE metadata_override_receipts ADD CHECK (field IN ('title', 'author', 'description', 'subtitle', 'publisher', 'published_date', 'language', 'isbn', 'tags', 'genres', 'collections'));
`

// Audio can change independently of the EPUB. Same-folder local links are
// shared; cross-folder links notify only readers granted the audio folder,
// and Audiobookshelf changes belong to the reader who linked the item.
const catalogAudioChanges = `
CREATE INDEX audiobook_links_user_book ON audiobook_links(user_id, book_id);
CREATE OR REPLACE FUNCTION record_catalog_audio_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    viewer TEXT := '';
    old_book TEXT;
    new_book TEXT;
    old_audio TEXT;
    new_audio TEXT;
    audio_folder TEXT;
    revision BIGINT;
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1 RETURNING seq INTO revision;
    IF TG_TABLE_NAME = 'audiobook_links' THEN
        IF TG_OP <> 'INSERT' THEN old_book := OLD.book_id; END IF;
        IF TG_OP <> 'DELETE' THEN new_book := NEW.book_id; END IF;
        IF TG_OP = 'DELETE' THEN viewer := OLD.user_id; ELSE viewer := NEW.user_id; END IF;
        INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
            SELECT folder_id, id, viewer, revision FROM books WHERE id IN (old_book, new_book)
            ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
    ELSIF TG_TABLE_NAME = 'catalog_audiobooks' THEN
        IF TG_OP = 'DELETE' THEN
            new_audio := OLD.id;
            audio_folder := OLD.folder_id;
        ELSE
            new_audio := NEW.id;
            audio_folder := NEW.folder_id;
        END IF;
        INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
            SELECT DISTINCT b.folder_id, b.id,
                CASE WHEN audio_folder = b.folder_id THEN '' ELSE uf.user_id END,
                revision
            FROM book_audiobooks ba
            JOIN books b ON b.id = ba.book_id
            LEFT JOIN user_folders uf ON audio_folder <> b.folder_id AND uf.folder_id = audio_folder
            WHERE ba.audiobook_id = new_audio
              AND (audio_folder = b.folder_id OR uf.user_id IS NOT NULL)
            ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
    ELSE
        IF TG_OP = 'DELETE' THEN
            new_book := OLD.book_id;
            old_audio := OLD.audiobook_id;
        ELSE
            new_book := NEW.book_id;
            new_audio := NEW.audiobook_id;
            IF TG_OP = 'UPDATE' THEN old_audio := OLD.audiobook_id; END IF;
        END IF;
        INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
            SELECT DISTINCT b.folder_id, b.id,
                CASE WHEN ca.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
                revision
            FROM books b
            JOIN catalog_audiobooks ca ON ca.id IN (old_audio, new_audio)
            LEFT JOIN user_folders uf ON ca.folder_id <> b.folder_id AND uf.folder_id = ca.folder_id
            WHERE b.id = new_book
              AND (ca.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
            ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
    END IF;
    IF TG_WHEN = 'BEFORE' AND TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NULL;
END $$;
CREATE TRIGGER catalog_audio_local AFTER INSERT OR DELETE ON book_audiobooks
    FOR EACH ROW EXECUTE FUNCTION record_catalog_audio_change();
CREATE TRIGGER catalog_audio_local_update AFTER UPDATE OF audiobook_id, edition_sha, audiobook_sha ON book_audiobooks
    FOR EACH ROW WHEN (OLD.audiobook_id <> NEW.audiobook_id OR OLD.edition_sha <> NEW.edition_sha OR OLD.audiobook_sha <> NEW.audiobook_sha)
    EXECUTE FUNCTION record_catalog_audio_change();
CREATE TRIGGER catalog_audio_file_update AFTER UPDATE OF status, content_sha256 ON catalog_audiobooks
    FOR EACH ROW WHEN (OLD.status <> NEW.status OR OLD.content_sha256 <> NEW.content_sha256)
    EXECUTE FUNCTION record_catalog_audio_change();
CREATE TRIGGER catalog_audio_file_delete BEFORE DELETE ON catalog_audiobooks
    FOR EACH ROW EXECUTE FUNCTION record_catalog_audio_change();
CREATE TRIGGER catalog_audio_shelf AFTER INSERT OR DELETE ON audiobook_links
    FOR EACH ROW EXECUTE FUNCTION record_catalog_audio_change();
CREATE TRIGGER catalog_audio_shelf_update AFTER UPDATE OF book_id, edition_sha, state ON audiobook_links
    FOR EACH ROW WHEN (OLD.book_id <> NEW.book_id OR OLD.edition_sha <> NEW.edition_sha OR (OLD.state = 'suspended') <> (NEW.state = 'suspended'))
    EXECUTE FUNCTION record_catalog_audio_change();
`

const embeddedSeriesOnly = `ALTER TABLE books ADD COLUMN embedded_series_only BOOLEAN NOT NULL DEFAULT FALSE;`

const smartShelves = `
CREATE TABLE smart_shelves (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 name TEXT NOT NULL,
 icon TEXT NOT NULL,
 definition TEXT NOT NULL,
 display_order INTEGER NOT NULL,
 revision BIGINT NOT NULL CHECK (revision > 0),
 created_at BIGINT NOT NULL,
 updated_at BIGINT NOT NULL,
 deleted_at BIGINT,
 PRIMARY KEY (user_id, id)
);
CREATE INDEX smart_shelves_order ON smart_shelves(user_id, deleted_at, display_order, id);
`

var migrations = []string{
	schema, claimRevisions, folderUploads, folderAccess, annotationSync,
	folderBackfill, statisticsStorage, comparisonRollupEvidence,
	rollupOldestPageIndex, readerPromptTemplate,
	userSettingsTable,
	bookPartialMD5,
	mirrorCursors,
	mirrorPeerFiles,
	deviceSettings,
	furthestPositions,
	workTranslations,
	workTranslationStamps,
	furthestFloor,
	audiobookLinks,
	watchedFolderAudiobooks,
	crosspointSessions,
	opKinds,
	workEvaluations,
	workMetadataOverrides,
	vocabularySync,
	oauthAssistants,
	oauthClientGenerations,
	oauthUnusedTokensIndex,
	translationPullIndex,
	catalogChanges,
	annotationWorkSeqIndex,
	spotifyAudiobooks,
	spotifySync,
	store.AlignmentSchema,
	store.AlignmentWindowsSchema,
	extendedMetadata,
	"ALTER TABLE catalog_audiobooks ADD COLUMN tracks_json TEXT NOT NULL DEFAULT '[]';",
	catalogAudioChanges,
	store.NarratePairingSchema,
	store.RecordingRevisionSchema,
	store.ReadingLanguageSchema,
	embeddedSeriesOnly,
	smartShelves,
	store.CollectionLayoutSchema,
}

// migrationsThrough returns the migrations up to but not including the
// named one. Tests build historical databases with it: a boundary
// written as migrations[:len(migrations)-n] silently slides forward the
// next time a migration is appended, and the fixture stops reproducing
// the deployment it was written to catch.
func migrationsThrough(name string) ([]string, bool) {
	named := map[string]string{
		"schema": schema, "claimRevisions": claimRevisions,
		"folderUploads": folderUploads, "folderAccess": folderAccess,
		"annotationSync": annotationSync, "folderBackfill": folderBackfill,
		"statisticsStorage":        statisticsStorage,
		"comparisonRollupEvidence": comparisonRollupEvidence,
		"rollupOldestPageIndex":    rollupOldestPageIndex,
		"readerPromptTemplate":     readerPromptTemplate,
		"userSettingsTable":        userSettingsTable,
		"bookPartialMD5":           bookPartialMD5,
		"mirrorCursors":            mirrorCursors,
		"mirrorPeerFiles":          mirrorPeerFiles,
		"deviceSettings":           deviceSettings,
		"furthestPositions":        furthestPositions,
		"workTranslations":         workTranslations,
		"workTranslationStamps":    workTranslationStamps,
		"furthestFloor":            furthestFloor,
		"audiobookLinks":           audiobookLinks,
		"watchedFolderAudiobooks":  watchedFolderAudiobooks,
		"crosspointSessions":       crosspointSessions,
		"opKinds":                  opKinds,
		"workMetadataOverrides":    workMetadataOverrides,
		"extendedMetadata":         extendedMetadata,
		"vocabularySync":           vocabularySync,
		"oauthAssistants":          oauthAssistants,
		"oauthClientGenerations":   oauthClientGenerations,
		"oauthUnusedTokensIndex":   oauthUnusedTokensIndex,
		"translationPullIndex":     translationPullIndex,
		"catalogChanges":           catalogChanges,
		"recordingRevision":        store.RecordingRevisionSchema,
		"readingLanguage":          store.ReadingLanguageSchema,
		"embeddedSeriesOnly":       embeddedSeriesOnly,
		"catalogAudioChanges":      catalogAudioChanges,
		"workEvaluations":          workEvaluations,
		"spotifyAudiobooks":        spotifyAudiobooks,
		"spotifySync":              spotifySync,
	}
	want, ok := named[name]
	if !ok {
		return nil, false
	}
	for i, m := range migrations {
		if m == want {
			return migrations[:i], true
		}
	}
	return nil, false
}
