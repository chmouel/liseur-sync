package sqlite

import "github.com/chmouel/liseur-sync/internal/store"

// schema is the whole database, in one migration.
//
// It is a baseline rather than a history. The project has never shipped,
// so there is no deployment whose data has to be carried forward, and
// ADR-0017 takes that freedom in full: a database written by an earlier
// build is deleted, not upgraded. What used to be twenty-two migrations
// — most of them undoing the ingest pipeline's own complexity — is one
// statement describing the database as it should have been.
//
// Composite, database-enforced foreign keys throughout; the
// edition<->record FK is DEFERRABLE INITIALLY DEFERRED so split/merge
// stay single transactions.
const schema = `
-- ---------------------------------------------------------------------
-- Accounts and credentials
-- ---------------------------------------------------------------------

CREATE TABLE users (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    argon2_hash       TEXT NOT NULL,
    timezone          TEXT NOT NULL DEFAULT 'UTC',
    kosync_enabled    INTEGER NOT NULL DEFAULT 1,
    koplugin_enabled  INTEGER NOT NULL DEFAULT 1,
    is_admin          INTEGER NOT NULL DEFAULT 0 CHECK (is_admin IN (0, 1)),
    disabled_at       TEXT,
    created_at        TEXT NOT NULL
);

CREATE TABLE tokens (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id   TEXT NOT NULL,
    name        TEXT NOT NULL,
    scope       TEXT NOT NULL,
    sha256      TEXT NOT NULL UNIQUE,
    created_at  TEXT NOT NULL,
    expires_at  TEXT,
    last_used   TEXT,
    revoked_at  TEXT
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

CREATE TRIGGER tokens_scope_legacy_insert
AFTER INSERT ON tokens
WHEN NEW.scope <> ''
BEGIN
    INSERT OR IGNORE INTO token_scopes (token_id, user_id, scope)
    VALUES (NEW.id, NEW.user_id, NEW.scope);
END;

CREATE TABLE auth_sessions (
    id                 TEXT PRIMARY KEY,
    user_id            TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sha256             TEXT NOT NULL UNIQUE,
    kind               TEXT NOT NULL,          -- login | web
    csrf_token_sha256  TEXT,
    created_at         TEXT NOT NULL,
    expires_at         TEXT NOT NULL,
    revoked_at         TEXT
);
CREATE INDEX auth_sessions_user ON auth_sessions(user_id);

CREATE TABLE invites (
    id           TEXT PRIMARY KEY,
    code_sha256  TEXT NOT NULL UNIQUE,
    created_by   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at   TEXT NOT NULL,
    used_by      TEXT,
    used_at      TEXT
);

CREATE TABLE pairing_codes (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_sha256 TEXT NOT NULL UNIQUE,
    expires_at  TEXT NOT NULL,
    used_at     TEXT
);

CREATE TABLE kosync_devices (
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_slot TEXT NOT NULL,
    key_sha256  TEXT NOT NULL UNIQUE,
    label       TEXT NOT NULL DEFAULT '',
    revoked_at  TEXT,
    PRIMARY KEY (user_id, device_slot)
);

CREATE TABLE koplugin_devices (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_sha256 TEXT NOT NULL UNIQUE,
    label        TEXT NOT NULL DEFAULT '',
    device_id    TEXT NOT NULL,
    created_at   TEXT NOT NULL,
    revoked_at   TEXT
);

-- ---------------------------------------------------------------------
-- Reading identity and position sync
-- ---------------------------------------------------------------------

CREATE TABLE seq_counters (
    user_id  TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    next_seq INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE works (
    id         TEXT NOT NULL,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL DEFAULT '',
    author     TEXT NOT NULL DEFAULT '',
    pending    INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, id)
);

CREATE TABLE editions (
    user_id    TEXT NOT NULL,
    sha256     TEXT NOT NULL,
    work_id    TEXT NOT NULL,
    page_count INTEGER,
    char_count INTEGER,
    meta_json  BLOB,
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
    seq                 INTEGER NOT NULL,
    op_id               TEXT NOT NULL,
    work_id             TEXT NOT NULL,
    edition_sha         TEXT,
    device_id           TEXT NOT NULL,
    client_ts           TEXT NOT NULL,
    progression         REAL NOT NULL,
    locator_json        BLOB,
    foreign_pos         TEXT,
    origin              TEXT NOT NULL,
    origin_alias        TEXT,
    received_at         TEXT NOT NULL,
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
    started_at   TEXT NOT NULL,
    ended_at     TEXT NOT NULL,
    start_prog   REAL NOT NULL,
    end_prog     REAL NOT NULL,
    idle_ms      INTEGER NOT NULL DEFAULT 0,
    origin       TEXT NOT NULL,
    origin_alias TEXT,
    source_key   TEXT,
    received_at  TEXT NOT NULL,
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
    revision    INTEGER NOT NULL,
    session_id  TEXT NOT NULL,
    received_at TEXT NOT NULL,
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
    active_seconds REAL NOT NULL DEFAULT 0,
    pages          REAL NOT NULL DEFAULT 0,
    prog_delta     REAL NOT NULL DEFAULT 0,
    session_count  INTEGER NOT NULL DEFAULT 0,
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
    horizon INTEGER NOT NULL DEFAULT 0
);

-- ---------------------------------------------------------------------
-- The catalog: folders on disk, reflected
-- ---------------------------------------------------------------------

-- A folder is a directory an administrator pointed at. It has no owner,
-- no quota principal and no access list: every signed-in account sees
-- every folder's books, and only an administrator sees the path
-- (ADR-0017). Nothing beneath root_path is ever written.
--
-- kind decides how the folder is read. 'calibre' means metadata.db sits
-- at the root and is the source of both discovery and metadata;
-- 'plain' means the tree is walked for EPUBs.
CREATE TABLE folders (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    root_path  TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('plain', 'calibre')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX folders_root ON folders(root_path);

-- One book is one file. The separate book_files table existed because a
-- book could have an uploaded copy, a content-addressed blob and a
-- source path at once; with uploads and content-addressed storage gone
-- there is exactly one publication per row and the join was pure cost.
--
-- status is 'active' or 'missing' and nothing else. A missing book is
-- one a completed scan did not find; it is kept, not deleted, because
-- the file usually comes back.
--
-- relative_path is slash-separated and relative to the folder root, so
-- it is the same string everywhere and is what an open is rooted at.
-- size_bytes and mtime are the cheap change gate for a plain folder.
-- content_sha256 is the publication's digest and is what the cover
-- cache is keyed by. calibre_id is the identity of a book in a Calibre
-- folder and is null everywhere else. cover_sha256 proves a curated
-- cover.jpg has not been replaced under a cache key naming the old one.
CREATE TABLE books (
    id                  TEXT PRIMARY KEY,
    folder_id           TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    status              TEXT NOT NULL CHECK (status IN ('active', 'missing')),

    relative_path       TEXT NOT NULL,
    size_bytes          INTEGER NOT NULL CHECK (size_bytes >= 0),
    mtime               TEXT NOT NULL,
    content_sha256      TEXT NOT NULL,
    original_filename   TEXT NOT NULL DEFAULT '',
    media_type          TEXT NOT NULL DEFAULT 'application/epub+zip',
    calibre_id          INTEGER,
    cover_relative_path TEXT,
    cover_sha256        TEXT,

    title               TEXT NOT NULL DEFAULT '',
    subtitle            TEXT NOT NULL DEFAULT '',
    description         TEXT NOT NULL DEFAULT '',
    publisher           TEXT NOT NULL DEFAULT '',
    published_date      TEXT NOT NULL DEFAULT '',

    created_at          TEXT NOT NULL,
    updated_at          TEXT NOT NULL,
    seen_at             TEXT,
    absent_at           TEXT,
    UNIQUE (folder_id, id)
);
CREATE INDEX books_folder_status ON books(folder_id, status, created_at);
CREATE INDEX books_content ON books(content_sha256);

-- The two identity keys, one per folder kind. They are unique because
-- rule 4 of ADR-0017 says replacing a file is a delete followed by an
-- insert, never two rows briefly claiming the same book.
CREATE UNIQUE INDEX books_folder_path ON books(folder_id, relative_path);
CREATE UNIQUE INDEX books_folder_calibre
    ON books(folder_id, calibre_id) WHERE calibre_id IS NOT NULL;

-- Series, tags and contributors belong to the library rather than to a
-- folder (ADR-0019). A folder is where a *book* was found; "Imperial
-- Radch" is not a fact about a disk. Two folders observing the same
-- normalized name resolve to one row, which is what lets a series split
-- across a Calibre library and a folder of loose EPUBs be one shelf.
CREATE TABLE series (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TEXT NOT NULL,
    UNIQUE (normalized_name)
);

CREATE TABLE tags (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TEXT NOT NULL,
    UNIQUE (normalized_name)
);

CREATE TABLE contributors (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    created_at      TEXT NOT NULL,
    UNIQUE (normalized_name)
);

-- The relation tables carry no source and no lock. Both existed to rank
-- competing claims about a field — a filename guess against an EPUB
-- against an external provider against a human edit. With editing and
-- providers gone there is one source per folder kind and nothing to
-- rank, so a pass simply states what the folder says.
-- Membership keeps its folder_id: it carries the composite key to
-- books(folder_id, id) and that cascade. Only the entity side of the key
-- is library-wide (ADR-0019).
CREATE TABLE book_series (
    folder_id TEXT NOT NULL,
    book_id   TEXT NOT NULL,
    series_id TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    position  REAL,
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

-- A series claim (ADR-0018): one layer's whole answer to "which series
-- is this book in", overriding what the last pass observed. scope_user
-- is '' for the shared layer an admin writes and a user id for a
-- personal one; it carries no foreign key because accounts are disabled
-- rather than deleted, so there is nothing to cascade from.
--
-- The claim is a row of its own rather than being implied by its
-- memberships, because a claim with no memberships is the meaningful
-- statement "this book is in no series" — which is how a stray volume
-- gets detached from the series its directory implied.
CREATE TABLE book_series_overrides (
    folder_id  TEXT NOT NULL,
    book_id    TEXT NOT NULL,
    scope_user TEXT NOT NULL,
    updated_at TEXT NOT NULL,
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
    position   REAL,
    PRIMARY KEY (book_id, scope_user, series_id),
    FOREIGN KEY (book_id, scope_user)
        REFERENCES book_series_overrides(book_id, scope_user) ON DELETE CASCADE
);
CREATE INDEX book_series_override_items_series
    ON book_series_override_items(series_id, scope_user);

-- A renamed series (ADR-0020). The name a reader gives a series is a
-- display layer over series.name; series.normalized_name stays what a
-- scan said and stays the only thing a pass resolves an observed name
-- against, so a rename cannot undo itself on the next pass by moving
-- the key out from under it.
--
-- normalized_name is stored rather than derived because it is what the
-- listing orders and pages by, and what a collision is checked against.
-- scope_user follows the claim layer: '' is the shared name an admin
-- writes, a user id is one reader's own.
CREATE TABLE series_name_overrides (
    series_id       TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    scope_user      TEXT NOT NULL,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    updated_by      TEXT NOT NULL,
    PRIMARY KEY (series_id, scope_user)
);
CREATE INDEX series_name_overrides_scope
    ON series_name_overrides(scope_user, normalized_name);

-- What an observed series name means, when it must not mean what the
-- fold would make it mean (ADR-0021). A merge is a global binding from
-- the absorbed name to the surviving series; a folder-wise split is a
-- binding scoped to the folder whose books left. resolveEntityTx reads
-- the folder's binding, then the global one, then series.normalized_name,
-- so a merge and a split both survive the pass that re-observes the old
-- name -- which is the whole reason this table exists rather than an
-- UPDATE and a DELETE.
--
-- A NULL folder_id means everywhere. The unique index folds that NULL to
-- '' because SQL considers two NULLs distinct, which would otherwise
-- allow a second global binding for the same name.
--
-- Never garbage-collected: this records a decision rather than caching
-- one, and it is what makes a merge stick when a curator renames the
-- series back in the library it came from.
CREATE TABLE series_bindings (
    id              TEXT PRIMARY KEY,
    folder_id       TEXT REFERENCES folders(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    series_id       TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    created_at      TEXT NOT NULL,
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

CREATE VIRTUAL TABLE book_search USING fts5(
    book_id UNINDEXED,
    folder_id UNINDEXED,
    title,
    subtitle,
    description,
    publisher,
    people,
    subjects,
    tokenize = 'unicode61 remove_diacritics 2'
);

-- The bridge between the shared catalog and per-user reading state. The
-- catalog is deliberately shared; a reading position never is.
CREATE TABLE user_book_works (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    folder_id  TEXT NOT NULL,
    book_id    TEXT NOT NULL,
    work_id    TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id),
    FOREIGN KEY (folder_id, book_id)
        REFERENCES books(folder_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, work_id)
        REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX user_book_works_work ON user_book_works(user_id, work_id);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL
);
`

// A series claim carries the state that makes a write conditional and a
// retry safe: when it was withdrawn, the idempotency key of the write
// that last touched it, and a hash of what that write asked for. The
// baseline shipped without them, so they arrive as a migration rather
// than as an edit to the baseline: there are databases in the world that
// have already applied it and will never apply it again.
const claimRevisions = `
ALTER TABLE book_series_overrides ADD COLUMN deleted_at TEXT;
ALTER TABLE book_series_overrides ADD COLUMN client_ts TEXT;
ALTER TABLE book_series_overrides ADD COLUMN request_hash TEXT;
`

// folderUploads is migration 3. A folder that accepts uploads is the
// only place the server writes under a root (ADR-0023); everything else
// stays read-only, so the column defaults to off.
const folderUploads = `
ALTER TABLE folders ADD COLUMN accepts_uploads BOOLEAN NOT NULL DEFAULT 0;
`

// folderAccess is migration 4. Grants are explicit: no account and no
// folder receives one implicitly, and administrator status confers none
// (ADR-0027). Migration 6 backfills the accounts this left stranded, and
// ADR-0029 gives a new folder a grant for the account named when it was
// created — neither of which changes the rule that a grant is written on
// purpose or not at all.
const folderAccess = `
CREATE TABLE user_folders (
    user_id   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, folder_id)
);

CREATE INDEX user_folders_folder ON user_folders(folder_id);
`

// annotationSync is migration 5 (ADR-0028). Annotations are the third
// kind of reading state and the first mutable one: rev-based
// compare-and-set rather than append-only, a per-user annotation
// counter beside — never shared with — the op counter, and a bounded
// tombstone when deleted. Content columns are cleared on the
// tombstone, which is why most of them are nullable.
const annotationSync = `
ALTER TABLE seq_counters ADD COLUMN next_annotation_seq INTEGER NOT NULL DEFAULT 1;

CREATE TABLE annotations (
    user_id      TEXT NOT NULL,
    id           TEXT NOT NULL,
    seq          INTEGER NOT NULL,
    rev          INTEGER NOT NULL,
    work_id      TEXT NOT NULL,
    edition_sha  TEXT,
    kind         TEXT NOT NULL CHECK (kind IN ('highlight', 'note', 'bookmark')),
    locator_json BLOB,
    progression  REAL,
    excerpt      TEXT NOT NULL DEFAULT '',
    color        TEXT NOT NULL DEFAULT '',
    body         TEXT NOT NULL DEFAULT '',
    device_id    TEXT NOT NULL DEFAULT '',
    client_ts    TEXT,
    updated_at   TEXT NOT NULL,
    deleted_at   TEXT,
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

// folderBackfill is migration 6 (ADR-0029). Migration 4 gave nobody a
// grant, so every account on an upgraded server woke up to an empty
// library and a page telling them this server watched no folders. This
// gives those accounts back what they could see before.
//
// The guard is the whole design. It fires only when no grant exists
// anywhere, so an installation where somebody has assigned anything —
// one account, a deliberate split between two readers, a revocation that
// left others alone — is not touched, and no account gains access it was
// not already meant to have. Running the slice twice is a no-op for the
// same reason.
//
// One state it cannot distinguish: an operator who revoked every grant
// on purpose gets them all back. That is an accepted security risk
// rather than an oversight, argued in ADR-0029 and warned about in
// docs/deployment.md before the upgrade. Gating on the version the
// upgrade started from would close it and would also skip every server
// already broken by migration 4, which is every server this repairs.
//
// Disabled accounts are included. A disabled account is refused every
// credential it holds, so the grant grants nothing while it stays
// disabled, and leaving it out would mean re-enabling an account
// produced an empty library months later for no visible reason. Folders
// created after this runs are not covered: they get the grant their
// creator asked for and nothing more.
const folderBackfill = `
INSERT INTO user_folders (user_id, folder_id)
SELECT u.id, f.id FROM users u CROSS JOIN folders f
WHERE NOT EXISTS (SELECT 1 FROM user_folders);
`

const statisticsStorage = `
ALTER TABLE sessions ADD COLUMN active_ms INTEGER;
ALTER TABLE sessions ADD COLUMN reported_pages REAL;

CREATE TABLE stats_revisions (
    user_id  TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    revision INTEGER NOT NULL DEFAULT 0
);
INSERT OR IGNORE INTO stats_revisions (user_id, revision)
SELECT id, 0 FROM users;

CREATE TABLE session_rollups_v2 (
    user_id                 TEXT NOT NULL,
    work_id                 TEXT NOT NULL,
    day                     TEXT NOT NULL,
    timezone                TEXT NOT NULL,
    attribution_version     INTEGER NOT NULL DEFAULT 2 CHECK (attribution_version = 2),
    active_seconds          REAL NOT NULL DEFAULT 0,
    pages                   REAL NOT NULL DEFAULT 0,
    prog_delta              REAL NOT NULL DEFAULT 0,
    session_count           INTEGER NOT NULL DEFAULT 0,
    measured_active_seconds REAL NOT NULL DEFAULT 0,
    measured_prog_delta     REAL NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, work_id, day, timezone),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX session_rollups_v2_user_day ON session_rollups_v2(user_id, day);

ALTER TABLE session_tombstones ADD COLUMN work_id TEXT;
ALTER TABLE session_tombstones ADD COLUMN day TEXT;
ALTER TABLE session_tombstones ADD COLUMN timezone TEXT;
ALTER TABLE session_tombstones ADD COLUMN attribution_version INTEGER NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN present INTEGER NOT NULL DEFAULT 0 CHECK (present IN (0, 1));
ALTER TABLE session_tombstones ADD COLUMN active_seconds REAL NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN pages REAL NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN prog_delta REAL NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN measured_active_seconds REAL NOT NULL DEFAULT 0;
ALTER TABLE session_tombstones ADD COLUMN measured_prog_delta REAL NOT NULL DEFAULT 0;
CREATE INDEX session_tombstones_user_work ON session_tombstones(user_id, work_id);

CREATE TRIGGER stats_revisions_users_insert
AFTER INSERT ON users
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.id, 0);
END;

CREATE TRIGGER stats_revisions_users_timezone_update
AFTER UPDATE OF timezone ON users
WHEN OLD.timezone IS NOT NEW.timezone
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.id;
END;

CREATE TRIGGER stats_revisions_sessions_insert AFTER INSERT ON sessions BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_sessions_update AFTER UPDATE ON sessions BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_sessions_delete AFTER DELETE ON sessions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_supersessions_insert AFTER INSERT ON session_supersessions BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_supersessions_delete AFTER DELETE ON session_supersessions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_rollups_insert AFTER INSERT ON session_rollups BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_rollups_update AFTER UPDATE ON session_rollups BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_rollups_delete AFTER DELETE ON session_rollups
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_rollups_v2_insert AFTER INSERT ON session_rollups_v2 BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_rollups_v2_update AFTER UPDATE ON session_rollups_v2 BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_rollups_v2_delete AFTER DELETE ON session_rollups_v2
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_tombstones_insert AFTER INSERT ON session_tombstones BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_tombstones_update AFTER UPDATE ON session_tombstones BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_tombstones_delete AFTER DELETE ON session_tombstones
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_ops_insert AFTER INSERT ON ops BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_ops_update AFTER UPDATE ON ops BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_ops_delete AFTER DELETE ON ops
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_works_insert AFTER INSERT ON works BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_works_update AFTER UPDATE ON works BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_works_delete AFTER DELETE ON works
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

CREATE TRIGGER stats_revisions_editions_insert AFTER INSERT ON editions BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_editions_update AFTER UPDATE ON editions BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (NEW.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;
CREATE TRIGGER stats_revisions_editions_delete AFTER DELETE ON editions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT OR IGNORE INTO stats_revisions (user_id, revision) VALUES (OLD.user_id, 0);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;
`

const comparisonRollupEvidence = `
ALTER TABLE session_rollups_v2 ADD COLUMN comparison_active_ms INTEGER;
ALTER TABLE session_tombstones ADD COLUMN comparison_active_ms INTEGER;
`

// statsRevisionUpsertSafe repairs every stats-revision trigger.
//
// SQLite overrides a trigger body's own conflict clause with the one on
// the statement that fired it, so the defensive
// "INSERT OR IGNORE INTO stats_revisions" aborted rather than ignored
// whenever an upsert took its DO UPDATE branch. The row it guards
// against is created by the users trigger and by the backfill above, so
// it always exists, and the guard fired every time: rolling a work/day
// bucket up a second time — a device uploading older sittings for a day
// already archived — failed the whole transaction, and those sittings
// deferred forever. Postgres was never affected; its bump function is a
// real upsert.
//
// The replacement asks whether the row exists instead of colliding with
// it, so no conflict policy applies. Every trigger is recreated, not
// only the two the rollup reaches today, because a half-fixed set is
// the same landmine for the next upsert someone writes.
const statsRevisionUpsertSafe = `
DROP TRIGGER IF EXISTS stats_revisions_users_insert;
CREATE TRIGGER stats_revisions_users_insert
AFTER INSERT ON users
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.id);
END;

DROP TRIGGER IF EXISTS stats_revisions_users_timezone_update;
CREATE TRIGGER stats_revisions_users_timezone_update
AFTER UPDATE OF timezone ON users
WHEN OLD.timezone IS NOT NEW.timezone
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.id;
END;

DROP TRIGGER IF EXISTS stats_revisions_sessions_insert;
CREATE TRIGGER stats_revisions_sessions_insert AFTER INSERT ON sessions BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_sessions_update;
CREATE TRIGGER stats_revisions_sessions_update AFTER UPDATE ON sessions BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_sessions_delete;
CREATE TRIGGER stats_revisions_sessions_delete AFTER DELETE ON sessions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_supersessions_insert;
CREATE TRIGGER stats_revisions_supersessions_insert AFTER INSERT ON session_supersessions BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_supersessions_delete;
CREATE TRIGGER stats_revisions_supersessions_delete AFTER DELETE ON session_supersessions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_insert;
CREATE TRIGGER stats_revisions_rollups_insert AFTER INSERT ON session_rollups BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_update;
CREATE TRIGGER stats_revisions_rollups_update AFTER UPDATE ON session_rollups BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_delete;
CREATE TRIGGER stats_revisions_rollups_delete AFTER DELETE ON session_rollups
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_v2_insert;
CREATE TRIGGER stats_revisions_rollups_v2_insert AFTER INSERT ON session_rollups_v2 BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_v2_update;
CREATE TRIGGER stats_revisions_rollups_v2_update AFTER UPDATE ON session_rollups_v2 BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_rollups_v2_delete;
CREATE TRIGGER stats_revisions_rollups_v2_delete AFTER DELETE ON session_rollups_v2
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_tombstones_insert;
CREATE TRIGGER stats_revisions_tombstones_insert AFTER INSERT ON session_tombstones BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_tombstones_update;
CREATE TRIGGER stats_revisions_tombstones_update AFTER UPDATE ON session_tombstones BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_tombstones_delete;
CREATE TRIGGER stats_revisions_tombstones_delete AFTER DELETE ON session_tombstones
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_ops_insert;
CREATE TRIGGER stats_revisions_ops_insert AFTER INSERT ON ops BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_ops_update;
CREATE TRIGGER stats_revisions_ops_update AFTER UPDATE ON ops BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_ops_delete;
CREATE TRIGGER stats_revisions_ops_delete AFTER DELETE ON ops
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_works_insert;
CREATE TRIGGER stats_revisions_works_insert AFTER INSERT ON works BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_works_update;
CREATE TRIGGER stats_revisions_works_update AFTER UPDATE ON works BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_works_delete;
CREATE TRIGGER stats_revisions_works_delete AFTER DELETE ON works
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_editions_insert;
CREATE TRIGGER stats_revisions_editions_insert AFTER INSERT ON editions BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_editions_update;
CREATE TRIGGER stats_revisions_editions_update AFTER UPDATE ON editions BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT NEW.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = NEW.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = NEW.user_id;
END;

DROP TRIGGER IF EXISTS stats_revisions_editions_delete;
CREATE TRIGGER stats_revisions_editions_delete AFTER DELETE ON editions
WHEN EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id)
BEGIN
    INSERT INTO stats_revisions (user_id, revision)
    SELECT OLD.user_id, 0 WHERE NOT EXISTS (
        SELECT 1 FROM stats_revisions WHERE user_id = OLD.user_id);
    UPDATE stats_revisions SET revision = revision + 1 WHERE user_id = OLD.user_id;
END;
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
// the clipboard for a highlighted passage. It is the account's own
// text, stored and never interpreted here; an empty one — which is what
// every existing account gets — means the reader shows no button at
// all, so this column changes nothing about a deployment that has not
// asked for it.
const readerPromptTemplate = `
ALTER TABLE users ADD COLUMN reader_prompt_template TEXT NOT NULL DEFAULT '';
`

const userSettingsTable = `
CREATE TABLE IF NOT EXISTS user_settings (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, key)
);
`

// bookPartialMD5 adds KOReader's document fingerprint beside the
// publication's SHA-256. It is additive and defaults to empty, so no
// existing row changes meaning and nothing a deployment could see
// before becomes invisible: a book without a fingerprint resolves on
// exactly the evidence it always did. Filling the column for books
// already catalogued is a backfill, not a migration, because a pass
// recognises an unchanged file by its stat and never opens it again.
const bookPartialMD5 = `
ALTER TABLE books ADD COLUMN partial_md5 TEXT NOT NULL DEFAULT '';
CREATE INDEX books_partial_md5 ON books(partial_md5) WHERE partial_md5 <> '';
`

// mirrorCursors remembers, per reader and per work, what has already
// crossed to a peer that speaks KOReader (ADR-0047). It is bookkeeping
// about a conversation, not reading: dropping the whole table costs one
// redundant exchange per book and nothing else, which is why it carries
// no history and is safe to cascade away with its reader.
//
// It is additive and nothing reads it but the mirror, so no existing
// deployment sees anything differently after it is applied.
const mirrorCursors = `
CREATE TABLE IF NOT EXISTS mirror_cursors (
    user_id       TEXT NOT NULL,
    work_id       TEXT NOT NULL,
    peer          TEXT NOT NULL,
    document      TEXT NOT NULL DEFAULT '',
    pushed_seq    INTEGER NOT NULL DEFAULT 0,
    pushed_at     TEXT,
    remote_ts     INTEGER NOT NULL DEFAULT 0,
    pulled_at     TEXT,
    last_error    TEXT NOT NULL DEFAULT '',
    last_error_at TEXT,
    PRIMARY KEY (user_id, peer, work_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX mirror_cursors_document ON mirror_cursors(user_id, peer, document);
`

// mirrorPeerFiles widens that bookkeeping for a peer spoken to over its
// own API rather than over KOReader's (ADR-0048).
//
// Two things a kosync peer never needed. remote_file_id is what the
// peer calls this book, because a protocol that is not joined on the
// document fingerprint has to look the book up and would otherwise do
// it again on every pass; remote_checked_at dates that lookup, so a
// book the peer does not hold is not searched for every few minutes.
// pushed_mark is the content of the last position sent, for a peer
// whose reply carries no device to recognise this server's own writing
// by. peer_identity is which peer all three are about: the mirror is
// keyed by the name an operator gave it, and that name survives a
// change of URL or account, so a remembered file id has to say which
// installation it came from or it will one day be sent to a stranger's
// book of the same number.
//
// Additive, and read by nothing but the mirror: an existing deployment
// sees nothing differently after it is applied, and a kosync mirror
// leaves all three empty.
const mirrorPeerFiles = `
ALTER TABLE mirror_cursors ADD COLUMN remote_file_id TEXT NOT NULL DEFAULT '';
ALTER TABLE mirror_cursors ADD COLUMN remote_checked_at TEXT;
ALTER TABLE mirror_cursors ADD COLUMN pushed_mark TEXT NOT NULL DEFAULT '';
ALTER TABLE mirror_cursors ADD COLUMN peer_identity TEXT NOT NULL DEFAULT '';
`

// deviceSettings keys synced settings by the device that wrote them
// (ADR-0050). Settings no longer travel between devices, so the
// account-wide rows have no owner to hand them to and are dropped: every
// device uploads its own settings again on its next sync.
const deviceSettings = `
DROP TABLE IF EXISTS user_settings;
CREATE TABLE IF NOT EXISTS device_settings (
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id  TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, device_id, key)
);
CREATE INDEX IF NOT EXISTS tokens_user_device ON tokens(user_id, device_id);
`

const furthestPositions = `
CREATE INDEX ops_furthest ON ops(user_id, work_id, edition_sha, origin_alias, progression DESC, seq);
`

// workTranslations is migration 17 (ADR-0052): the per-user, per-work
// sentence translation cache. Rows are keyed by the client's opaque
// content hash — the sentence itself never reaches the server — and
// both stamps on a row are the server's. The eviction index is
// deliberately on the user rather than the work: the byte budget the
// push enforces is per user, so that is the set an eviction has to walk.
const workTranslations = `
CREATE TABLE work_translations (
    user_id     TEXT NOT NULL,
    work_id     TEXT NOT NULL,
    key         TEXT NOT NULL,
    translation TEXT NOT NULL,
    device_id   TEXT NOT NULL DEFAULT '',
    updated_at  TEXT NOT NULL,
    PRIMARY KEY (user_id, work_id, key),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX work_translations_eviction ON work_translations(user_id, updated_at);
`

// workTranslationStamps is migration 18 (ADR-0052): the per-user
// high-water mark a translation stamp is allocated above. The rows
// themselves are a cache that eviction and work deletion take freely;
// the mark is what a clock stepped back cannot get under, because a
// stamp behind one a pull already returned hides its row behind that
// pull's cursor for good.
const workTranslationStamps = `
CREATE TABLE work_translation_stamps (
    user_id TEXT NOT NULL PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    high    TEXT NOT NULL
);
`

// furthestFloor is migration 19 (ADR-0054): the per-user op sequence at
// or below which a work's furthest candidates are forgotten. The op log
// itself is never touched; a candidate is only ranked when its seq is
// above the floor. Zero forgets nothing, so an existing deployment reads
// exactly what it read before.
const furthestFloor = `
ALTER TABLE works ADD COLUMN furthest_floor INTEGER NOT NULL DEFAULT 0;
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
    confirmed_linear      INTEGER NOT NULL DEFAULT 0,
    mapping               TEXT NOT NULL DEFAULT '',
    mapping_key           TEXT NOT NULL DEFAULT '',
    pushed_seq            INTEGER NOT NULL DEFAULT 0,
    pushed_mark           TEXT NOT NULL DEFAULT '',
    remote_updated_ms     INTEGER NOT NULL DEFAULT 0,
    sessions_watermark_ms INTEGER NOT NULL DEFAULT 0,
    last_error            TEXT NOT NULL DEFAULT '',
    created_at            TEXT NOT NULL,
    updated_at            TEXT NOT NULL,
    PRIMARY KEY (user_id, peer_identity, abs_item_id),
    UNIQUE (user_id, peer_identity, work_id),
    FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS audiobook_link_rejections (
    user_id       TEXT NOT NULL,
    peer_identity TEXT NOT NULL,
    work_id       TEXT NOT NULL,
    abs_item_id   TEXT NOT NULL,
    created_at    TEXT NOT NULL,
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
    first_imported_at TEXT NOT NULL,
    PRIMARY KEY (user_id, source_key),
    FOREIGN KEY (user_id, mapping_key) REFERENCES audiobook_mappings(user_id, mapping_key) ON DELETE CASCADE
);
ALTER TABLE session_supersessions ADD COLUMN remote_updated_at TEXT;
`

// watchedFolderAudiobooks is migration 21 (ADR-0057): watched-folder .m4b
// audiobooks and their catalog-level alignment with books.
const watchedFolderAudiobooks = `
CREATE TABLE IF NOT EXISTS catalog_audiobooks (
    id               TEXT NOT NULL PRIMARY KEY,
    folder_id        TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    status           TEXT NOT NULL CHECK (status IN ('active', 'missing')),
    relative_path    TEXT NOT NULL,
    calibre_id       INTEGER,
    size_bytes       INTEGER NOT NULL,
    mtime            TEXT NOT NULL,
    content_sha256   TEXT NOT NULL,
    cue_mtime        TEXT,
    cue_size_bytes   INTEGER NOT NULL DEFAULT 0,
    title            TEXT NOT NULL,
    authors_json     TEXT NOT NULL DEFAULT '[]',
    narrators_json   TEXT NOT NULL DEFAULT '[]',
    series_name      TEXT NOT NULL DEFAULT '',
    asin             TEXT NOT NULL DEFAULT '',
    isbn             TEXT NOT NULL DEFAULT '',
    duration_seconds REAL NOT NULL DEFAULT 0,
    chapters_json    TEXT NOT NULL DEFAULT '[]',
    seen_at          TEXT,
    absent_at        TEXT,
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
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
    updated_at    TEXT NOT NULL
);
`

const crosspointSessions = `
ALTER TABLE kosync_devices ADD COLUMN measured_sessions_from TEXT;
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

// opKinds (ADR-0066): an explicit reading status beside the position.
// Existing rows keep the position classification they had, and the
// furthest index is rebuilt to carry the kind, since only position ops
// may rank.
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
 updated_at TEXT NOT NULL,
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

// workMetadataOverrides is a reader's own title, author, description and
// cover for a work: opinion about a shared row, kept per account beside the
// reading state and following the work through a merge. A cover's sha256 and
// data are both NULL in the tombstone a delete leaves behind.
const workMetadataOverrides = `
CREATE TABLE work_metadata_overrides (
 user_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('title', 'author', 'description')),
 value TEXT NOT NULL,
 write_id TEXT NOT NULL,
 updated_at TEXT NOT NULL,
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
 data BLOB,
 updated_at TEXT NOT NULL,
 PRIMARY KEY (user_id, work_id),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
`

// vocabularySync is the Vocabulary Builder (ADR-0068): per-user words
// keyed by (language, normalized), each carrying a rev for
// compare-and-set and a generation that bumps on resurrection, plus the
// review events for those words. Both share a vocabulary seq counter
// beside — never shared with — the op and annotation counters.
const vocabularySync = `
ALTER TABLE seq_counters ADD COLUMN next_vocabulary_seq INTEGER NOT NULL DEFAULT 1;

CREATE TABLE vocabulary_words (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 language TEXT NOT NULL,
 normalized TEXT NOT NULL,
 seq INTEGER NOT NULL,
 rev INTEGER NOT NULL,
 generation INTEGER NOT NULL DEFAULT 1,
 word TEXT NOT NULL,
 definition TEXT,
 translation_language TEXT,
 notes TEXT NOT NULL DEFAULT '',
 definition_edited INTEGER NOT NULL DEFAULT 0,
 definition_updated_at TEXT,
 notes_updated_at TEXT,
 added_at TEXT NOT NULL,
 baseline_due_at TEXT,
 baseline_reviewed_at TEXT,
 baseline_streak INTEGER NOT NULL DEFAULT 0,
 baseline_interval_minutes INTEGER NOT NULL DEFAULT 0,
 baseline_repetitions INTEGER NOT NULL DEFAULT 0,
 occurrences_json BLOB NOT NULL DEFAULT '[]',
 device_id TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 deleted_at TEXT,
 PRIMARY KEY (user_id, language, normalized)
);
CREATE INDEX vocabulary_words_seq ON vocabulary_words(user_id, seq);

CREATE TABLE vocabulary_reviews (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 review_id TEXT NOT NULL,
 language TEXT NOT NULL,
 normalized TEXT NOT NULL,
 word_generation INTEGER NOT NULL DEFAULT 1,
 seq INTEGER NOT NULL,
 rating TEXT NOT NULL,
 reviewed_at TEXT NOT NULL,
 interval_minutes INTEGER NOT NULL,
 due_at TEXT NOT NULL,
 device_id TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 deleted_at TEXT,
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
 created_at TEXT NOT NULL
);

CREATE TABLE oauth_grants (
 id TEXT PRIMARY KEY,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 client_id TEXT NOT NULL REFERENCES oauth_clients(id) ON DELETE CASCADE,
 client_name TEXT NOT NULL,
 scopes TEXT NOT NULL,
 resource TEXT NOT NULL,
 created_at TEXT NOT NULL,
 last_used_at TEXT,
 revoked_at TEXT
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
 created_at TEXT NOT NULL,
 expires_at TEXT NOT NULL,
 used_at TEXT,
 grant_id TEXT
);

CREATE TABLE oauth_tokens (
 sha256 TEXT PRIMARY KEY,
 grant_id TEXT NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK (kind IN ('access', 'refresh')),
 created_at TEXT NOT NULL,
 expires_at TEXT NOT NULL,
 used_at TEXT
);
CREATE INDEX oauth_tokens_grant ON oauth_tokens(grant_id);
`

const oauthClientGenerations = `
ALTER TABLE oauth_clients ADD COLUMN generation TEXT NOT NULL DEFAULT '';
UPDATE oauth_clients SET generation = lower(hex(randomblob(16)));
`

const oauthUnusedTokensIndex = `
CREATE INDEX oauth_tokens_unused_grant_expiry ON oauth_tokens(grant_id, expires_at) WHERE used_at IS NULL;
`

const translationPullIndex = `CREATE INDEX work_translation_pull ON work_translations(user_id, work_id, updated_at, key);`

// migrations is append-only: entry n is applied to a database that has
// applied n-1 of them, so an entry that has shipped is never edited
// again — the baseline included.
const catalogChanges = `
CREATE TABLE catalog_clock (id INTEGER PRIMARY KEY, seq BIGINT NOT NULL, epoch TEXT NOT NULL);
INSERT INTO catalog_clock VALUES (1, 0, hex(randomblob(16)));
CREATE TABLE catalog_changed_books (folder_id TEXT NOT NULL, book_id TEXT NOT NULL, scope TEXT NOT NULL, seq BIGINT NOT NULL, PRIMARY KEY(folder_id, book_id, scope));
CREATE INDEX catalog_changed_seq ON catalog_changed_books(folder_id, seq);
CREATE TABLE catalog_reset (scope TEXT PRIMARY KEY, seq BIGINT NOT NULL);
CREATE TRIGGER catalog_books_insert AFTER INSERT ON books BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.id AND scope='';
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.id, '', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_books_update AFTER UPDATE OF updated_at ON books BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.id AND scope='';
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.id, '', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_books_delete AFTER DELETE ON books BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=OLD.folder_id AND book_id=OLD.id AND scope='';
INSERT INTO catalog_changed_books VALUES (OLD.folder_id, OLD.id, '', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_update AFTER UPDATE ON book_series BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.book_id AND scope='';
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.book_id, '', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_overrides_insert AFTER INSERT ON book_series_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.book_id AND scope=NEW.scope_user;
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.book_id, NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_overrides_update AFTER UPDATE ON book_series_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.book_id AND scope=NEW.scope_user;
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.book_id, NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_overrides_delete AFTER DELETE ON book_series_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=OLD.folder_id AND book_id=OLD.book_id AND scope=OLD.scope_user;
INSERT INTO catalog_changed_books VALUES (OLD.folder_id, OLD.book_id, OLD.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_override_items_insert AFTER INSERT ON book_series_override_items BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.book_id AND scope=NEW.scope_user;
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.book_id, NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_override_items_update AFTER UPDATE ON book_series_override_items BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=NEW.folder_id AND book_id=NEW.book_id AND scope=NEW.scope_user;
INSERT INTO catalog_changed_books VALUES (NEW.folder_id, NEW.book_id, NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_book_series_override_items_delete AFTER DELETE ON book_series_override_items BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_changed_books WHERE folder_id=OLD.folder_id AND book_id=OLD.book_id AND scope=OLD.scope_user;
INSERT INTO catalog_changed_books VALUES (OLD.folder_id, OLD.book_id, OLD.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_name_overrides_insert AFTER INSERT ON series_name_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=NEW.scope_user;
INSERT INTO catalog_reset VALUES (NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_name_overrides_update AFTER UPDATE ON series_name_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=NEW.scope_user;
INSERT INTO catalog_reset VALUES (NEW.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_name_overrides_delete AFTER DELETE ON series_name_overrides BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=OLD.scope_user;
INSERT INTO catalog_reset VALUES (OLD.scope_user, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_update AFTER UPDATE ON series BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope='';
INSERT INTO catalog_reset VALUES ('', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_user_folders_insert AFTER INSERT ON user_folders BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=NEW.user_id;
INSERT INTO catalog_reset VALUES (NEW.user_id, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_user_folders_update AFTER UPDATE ON user_folders BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=NEW.user_id;
INSERT INTO catalog_reset VALUES (NEW.user_id, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_user_folders_delete AFTER DELETE ON user_folders BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope=OLD.user_id;
INSERT INTO catalog_reset VALUES (OLD.user_id, (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_delete AFTER DELETE ON series BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope='';
INSERT INTO catalog_reset VALUES ('', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_bindings_update AFTER UPDATE ON series_bindings BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope='';
INSERT INTO catalog_reset VALUES ('', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_series_bindings_delete AFTER DELETE ON series_bindings BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope='';
INSERT INTO catalog_reset VALUES ('', (SELECT seq FROM catalog_clock WHERE id=1));
END;
CREATE TRIGGER catalog_folders_delete AFTER DELETE ON folders BEGIN
UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
DELETE FROM catalog_reset WHERE scope='';
INSERT INTO catalog_reset VALUES ('', (SELECT seq FROM catalog_clock WHERE id=1));
END;
`

const annotationWorkSeqIndex = `
CREATE INDEX annotations_work_seq ON annotations(user_id, work_id, seq)
`

const spotifyAudiobooks = `
CREATE TABLE user_spotify_tokens (
    user_id           TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_enc BLOB NOT NULL,
    updated_at        TEXT NOT NULL
);

CREATE TABLE user_book_spotify (
    user_id              TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id              TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    spotify_audiobook_id TEXT NOT NULL,
    title                TEXT NOT NULL,
    authors              TEXT NOT NULL,
    created_at           TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id)
);

CREATE INDEX user_book_spotify_book ON user_book_spotify(book_id);
`

const spotifySync = `
ALTER TABLE user_spotify_tokens ADD COLUMN client_id TEXT NOT NULL DEFAULT '';
ALTER TABLE user_book_spotify ADD COLUMN sync_state TEXT NOT NULL DEFAULT '';
`

const extendedMetadata = `
ALTER TABLE work_metadata_overrides RENAME TO old_metadata;
ALTER TABLE metadata_override_receipts RENAME TO old_receipts;
DROP INDEX metadata_override_receipts_revision;
CREATE TABLE work_metadata_overrides (
 user_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('title', 'author', 'description', 'subtitle', 'publisher', 'published_date', 'language', 'isbn', 'tags', 'genres', 'collections')),
 value TEXT NOT NULL,
 write_id TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 PRIMARY KEY (user_id, work_id, field),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE TABLE metadata_override_receipts (
 user_id TEXT NOT NULL,
 write_id TEXT NOT NULL,
 work_id TEXT NOT NULL,
 fingerprint TEXT NOT NULL,
 writer_id TEXT NOT NULL,
 field TEXT NOT NULL CHECK (field IN ('title', 'author', 'description', 'subtitle', 'publisher', 'published_date', 'language', 'isbn', 'tags', 'genres', 'collections')),
 revision BIGINT NOT NULL CHECK (revision > 0),
 PRIMARY KEY (user_id, write_id),
 FOREIGN KEY (user_id, work_id) REFERENCES works(user_id, id) ON DELETE CASCADE
);
CREATE INDEX metadata_override_receipts_revision ON metadata_override_receipts(user_id, work_id, writer_id, field, revision);
INSERT INTO work_metadata_overrides SELECT * FROM old_metadata;
INSERT INTO metadata_override_receipts SELECT * FROM old_receipts;
DROP TABLE old_metadata;
DROP TABLE old_receipts;
`

// Audio can change independently of the EPUB. Same-folder local links are
// shared; cross-folder links notify only readers granted the audio folder,
// and Audiobookshelf changes belong to the reader who linked the item.
const catalogAudioChanges = `
CREATE INDEX audiobook_links_user_book ON audiobook_links(user_id, book_id);
CREATE TRIGGER catalog_audio_local_insert AFTER INSERT ON book_audiobooks
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT DISTINCT b.folder_id, b.id,
            CASE WHEN ca.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
            (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books b
        JOIN catalog_audiobooks ca ON ca.id = NEW.audiobook_id
        LEFT JOIN user_folders uf ON ca.folder_id <> b.folder_id AND uf.folder_id = ca.folder_id
        WHERE b.id = NEW.book_id
          AND (ca.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_local_delete AFTER DELETE ON book_audiobooks
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT DISTINCT b.folder_id, b.id,
            CASE WHEN ca.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
            (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books b
        JOIN catalog_audiobooks ca ON ca.id = OLD.audiobook_id
        LEFT JOIN user_folders uf ON ca.folder_id <> b.folder_id AND uf.folder_id = ca.folder_id
        WHERE b.id = OLD.book_id
          AND (ca.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_local_update AFTER UPDATE OF audiobook_id, edition_sha, audiobook_sha ON book_audiobooks
WHEN OLD.audiobook_id <> NEW.audiobook_id OR OLD.edition_sha <> NEW.edition_sha OR OLD.audiobook_sha <> NEW.audiobook_sha
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT DISTINCT b.folder_id, b.id,
            CASE WHEN ca.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
            (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books b
        JOIN catalog_audiobooks ca ON ca.id IN (OLD.audiobook_id, NEW.audiobook_id)
        LEFT JOIN user_folders uf ON ca.folder_id <> b.folder_id AND uf.folder_id = ca.folder_id
        WHERE b.id = NEW.book_id
          AND (ca.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_file_update AFTER UPDATE OF status, content_sha256 ON catalog_audiobooks
WHEN OLD.status <> NEW.status OR OLD.content_sha256 <> NEW.content_sha256
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT DISTINCT b.folder_id, b.id,
            CASE WHEN NEW.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
            (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM book_audiobooks ba
        JOIN books b ON b.id = ba.book_id
        LEFT JOIN user_folders uf ON NEW.folder_id <> b.folder_id AND uf.folder_id = NEW.folder_id
        WHERE ba.audiobook_id = NEW.id
          AND (NEW.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_file_delete BEFORE DELETE ON catalog_audiobooks
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT DISTINCT b.folder_id, b.id,
            CASE WHEN OLD.folder_id = b.folder_id THEN '' ELSE uf.user_id END,
            (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM book_audiobooks ba
        JOIN books b ON b.id = ba.book_id
        LEFT JOIN user_folders uf ON OLD.folder_id <> b.folder_id AND uf.folder_id = OLD.folder_id
        WHERE ba.audiobook_id = OLD.id
          AND (OLD.folder_id = b.folder_id OR uf.user_id IS NOT NULL)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_shelf_insert AFTER INSERT ON audiobook_links
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT folder_id, id, NEW.user_id, (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books WHERE id = NEW.book_id
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_shelf_delete AFTER DELETE ON audiobook_links
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT folder_id, id, OLD.user_id, (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books WHERE id = OLD.book_id
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
CREATE TRIGGER catalog_audio_shelf_update AFTER UPDATE OF book_id, edition_sha, state ON audiobook_links
WHEN OLD.book_id <> NEW.book_id OR OLD.edition_sha <> NEW.edition_sha OR (OLD.state = 'suspended') <> (NEW.state = 'suspended')
BEGIN
    UPDATE catalog_clock SET seq = seq + 1 WHERE id = 1;
    INSERT INTO catalog_changed_books (folder_id, book_id, scope, seq)
        SELECT folder_id, id, NEW.user_id, (SELECT seq FROM catalog_clock WHERE id = 1)
        FROM books WHERE id IN (OLD.book_id, NEW.book_id)
        ON CONFLICT(folder_id, book_id, scope) DO UPDATE SET seq = excluded.seq;
END;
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
	statsRevisionUpsertSafe, rollupOldestPageIndex, readerPromptTemplate,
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
		"statsRevisionUpsertSafe":  statsRevisionUpsertSafe,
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
