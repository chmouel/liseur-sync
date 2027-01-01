# ADR-0080: Account-owned Smart Shelves

- **Status:** Accepted
- **Date:** 2027-01-01
- **Depends on:** [ADR-0006](0006-catalog-api-and-opds.md),
  [ADR-0016](0016-token-self-introspection.md),
  [ADR-0066](0066-explicit-reading-status.md),
  [ADR-0067](0067-richer-reading-status.md)

## Decision

A Smart Shelf is an account-owned saved query. Its definition is the same
versioned JSON consumed by Liseur and described by Liseur ADR 0084,
"Smart Shelves use a versioned filter definition."
The server stores the definition and tombstone, never a set of matching book
IDs. Results are evaluated from the caller's granted catalog and their own
reading state.

Each shelf has a stable client-generated UUID, display name, icon, position,
created/modified timestamps, modified actor, definition JSON, and optional
deletion timestamp. A migration adds one `smart_shelves` table to each store
backend, keyed by `(user_id, id)`. Upserts compare `(modified_at, actor)`;
the greatest pair wins. A deletion is an upserted tombstone and is not purged,
so stale offline writes cannot make it visible again. Repeating an accepted
write with the same pair and content is idempotent. Equal pairs with different
content return a conflict and leave the stored row unchanged.

CRUD, reorder, preview, and paginated result routes live below
`/v1/smart-shelves`. Reads require `library-read`; writes require
`library-manage`. Filtering or sorting by reading status, progress, rating,
last-read date, completion date, or next unread in a series also requires
`sync`. The same check applies before returning a definition whose conditions
or sort expose those private fields. Folder visibility is always constrained
by the existing `user_folders` grants. Catalog-only tokens cannot infer or
filter private reading state. The browser uses its existing authenticated
account session.

## Evaluation and query execution

The portable v1 format supports nested ALL/ANY groups with bounded depth and
condition count. Fields and operators are validated against an explicit
allowlist; SQL values remain parameters, while SQL identifiers are selected
only from that allowlist. Device-local download conditions are rejected by
the server with a precise client error. Unknown definition versions or
conditions are never stripped.

The server compiles conditions into SQL expressions over catalog relations,
personal overrides, and per-user reading state. The filter is applied before
ordering and pagination. Count and preview queries use SQL aggregates rather
than loading the full catalog. Reading status uses `internal/reading` and
`WorkReading.Resolve`, and series membership uses the existing effective
personal/shared/folder resolution. The matching book list uses a stable sort
key plus book ID as a tie-breaker.

MCP may expose read-only shelf listing and preview to `mcp:library`. Reading
conditions and sorts require `mcp:reading`; personal ratings additionally
require `mcp:reading-write`, and any personal metadata override requires
`mcp:library-write`. Tool results are restricted by the same account and
folder-grant rules as native routes.

## Synchronization and compatibility

`GET /v1/token` advertises `smart_shelves` only after the store and handlers
are available. Liseur keeps local edits and tombstones queued while the
capability is absent, and leaves standalone local shelves independent of any
server account. On a capable server, it pulls and pushes definitions by UUID
using the modified-time/actor conflict rule. Definitions containing local-only
fields remain local-only. Older clients ignore the additive capability and
routes; they do not have to parse or rewrite shelf records.

The account ID is part of every store lookup and primary key. Reordering
updates positions only within the authenticated account and does not change
the definition's filter or sorting. Deleting a shelf does not delete books
or reading state.

## Verification

Both implementations run the same v1 JSON fixture set. Store tests cover
SQLite and PostgreSQL, account isolation, deleted-record ordering, query
limits, status privacy, and pagination after filtering. The fixture set pins
nested groups, missing values, multilingual fields, rating scale, reading
status, and relative-date boundaries.
