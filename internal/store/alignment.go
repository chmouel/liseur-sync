package store

const AlignmentSchema = `
CREATE TABLE alignment_lock (id INTEGER PRIMARY KEY);
INSERT INTO alignment_lock VALUES(1);
CREATE TABLE alignment_jobs (
 id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 edition TEXT NOT NULL, recording TEXT NOT NULL, revision TEXT NOT NULL, generation TEXT NOT NULL, peer TEXT NOT NULL,
 source TEXT NOT NULL, cache_key TEXT NOT NULL, spec TEXT NOT NULL,
 state TEXT NOT NULL, stage TEXT NOT NULL DEFAULT '', percent INTEGER NOT NULL DEFAULT 0,
 attempt INTEGER NOT NULL DEFAULT 0, lease TEXT NOT NULL DEFAULT '', deadline BIGINT NOT NULL DEFAULT 0,
 created BIGINT NOT NULL, updated BIGINT NOT NULL, result TEXT NOT NULL DEFAULT '',
 coverage INTEGER NOT NULL DEFAULT 0);
CREATE UNIQUE INDEX alignment_user_active ON alignment_jobs(user_id) WHERE state IN ('queued','running');
CREATE INDEX alignment_lookup ON alignment_jobs(user_id,book_id,source,updated);
`

const AlignmentWindowsSchema = `
ALTER TABLE alignment_jobs ADD COLUMN clips INTEGER NOT NULL DEFAULT 0;
ALTER TABLE alignment_jobs ADD COLUMN priority INTEGER NOT NULL DEFAULT 0;
DROP INDEX alignment_user_active;
CREATE UNIQUE INDEX alignment_user_full ON alignment_jobs(user_id) WHERE priority=0 AND state IN ('queued','running');
CREATE INDEX alignment_history ON alignment_jobs(user_id,book_id,source,revision,state);
CREATE TABLE alignment_activity (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 source TEXT NOT NULL, generation TEXT NOT NULL, observed BIGINT NOT NULL,
 due BIGINT NOT NULL, payload TEXT NOT NULL, PRIMARY KEY(user_id,book_id,source));
CREATE INDEX alignment_due ON alignment_activity(due);
CREATE INDEX alignment_recent_positions ON ops(received_at) WHERE kind='position';
`
