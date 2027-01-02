# Integrating with liseur-sync

This guide is for client authors: Liseur first, any reading app after.
The machine-readable contract is [openapi.yaml](openapi.yaml); this
document explains the flows and the rules that make sync correct.

The design rationale is in [DESIGN.md](DESIGN.md). You do not need it to
integrate.

## Concepts

- **Work**: the abstract book. Positions and sessions attach to works.
  You get a `work_id` from `/v1/works/resolve`; everything else
  references it.
- **Op**: one position event in an append-only, per-user log. Every op
  gets a server-side monotonic `seq` per user. Sync is a cursor over
  that sequence.
- **Session**: one reading session, a measured fact with progression
  fractions. Sessions feed the statistics endpoints.
- **Folder**: a watched server-side directory of books. An administrator
  explicitly grants it to accounts; its filesystem path is never returned to
  a non-admin client. Administrator status does not itself add the folder to
  that account's library.
- **Device token**: a scoped bearer token per physical device. The
  server stamps ops and sessions with the token's `device_id`; you do
  not send one. A token may carry several scopes.

## Setup

When [OpenID Connect](deployment.md#openid-connect) is active, both
`/v1/login` and `/v1/register` return `403`. Readers sign in on the
web and create a device token under **Settings → Devices & integrations
→ Apps**. Accept that token directly in your client. Existing device
tokens continue to work.

On servers with local passwords, clients can create a token directly.

1. Create an account (invite-only): `POST /v1/register` with the invite
   code, or an admin runs `liseur-sync admin create-user <name>`.
2. Log in once: `POST /v1/login` returns an `auth_token` valid for one
   hour and usable only for token management.
3. Create a device token: `POST /v1/tokens` with
   `{"name": "Boox Palma", "scopes": ["sync", "read-insights"]}`.
   Store the returned `secret`; it is shown once. Legacy clients may
   continue sending `"scope": "sync"`. Responses always include
   `scopes` and include the deprecated scalar `scope` only for
   singleton sets.

Login and registration can return `429` when the per-IP limit or the
shared password-processing capacity is reached. Respect `Retry-After`
(seconds) and retry with backoff and jitter. A registration refused with
`429` has not consumed its invite.

Use `PATCH /v1/tokens/{id}` with the same `scope`/`scopes` shape to
change capabilities without changing the token secret, device id, or
retry identity.

### Keeping one device identity across reconnects

Every mint draws a fresh `device_id`, and the server compares
`device_id` when it decides whether a replayed `op_id` or `session_id`
is a duplicate. So a client that reconnects with a new token after a
lost acknowledgement would replay its stored records as `conflict`
(ops) or `409` (sessions), not `duplicate`.

To stay one device, store the `device_id` the first mint returned and
send it back on every later mint for the same server:

```json
POST /v1/tokens
{"name": "Boox Palma", "scopes": ["sync"], "device_id": "dev_9c21"}
```

The server honours it when any token of the same account — live,
expired or revoked — already carries that id. If none does (the
predecessor was deleted, or the id belongs to another account) it
answers `400` with `code: unknown_device`; retry once without the field
and store the fresh id. A `name` of `Web reader` is reserved for the
credential the browser reader mints for itself; it is refused with `400`
and `code: reserved_name`, so pick any other name.

An older server ignores the `device_id` field and mints a
new id: compare the `device_id` in the response with the one you sent,
and treat a mismatch as "not inherited", nothing more. Never offer a
device id to a different server.

A device id is a label in the op log, not a credential: two live tokens
that share one are one device in `GET /v1/heads` and in the statistics.
Only a mint through `/v1/login` can ask for one; a bearer secret pasted
from elsewhere carries whatever device id it was minted with.

The scopes are `sync`, `read-insights`, `library-read`,
`library-manage`, `library-upload`, `library-delete`, `admin`, `narrate` and
`narrate-generate`. The last three require an administrator account.
Each narration credential has a single explicit scope. Use `narrate`
for scripts or `narrate-generate` for a Sync worker. The `admin` scope
implies all ordinary reader and library scopes. Clients normally need only `sync`; add
`library-read` to browse and download books, `read-insights` to show
statistics, and `library-manage` only when the client lets readers state
series claims. `library-manage` does not grant catalog reads, so a
series editor usually asks for both `library-read` and `library-manage`.
Add `library-upload` to send a book up to a folder that accepts them
(ADR-0023); a client that holds it should still read `accepts_uploads`
from `GET /v1/folders`, because the right and the folder are two
separate answers and an account can hold the first with no folder
giving the second.

Add `library-delete` to take a book back out of such a folder
(ADR-0025). It is deliberately not implied by `library-upload`: that
one adds your own book, this one destroys everyone's, and the file is
gone with no trash behind it. The same `accepts_uploads` caveat
applies, and for the same reason; it is the flag that decides where
this server may write at all.

All API calls then use `Authorization: Bearer <secret>`.

Folder grants and token scopes are independent. A catalog list contains only
the caller's granted folders. Direct access to another folder or one of its
books returns `404`; lacking the scope for the attempted operation returns
`403`. A newly created account has no folder grants.

### Finding out what your token can do

A client is usually handed a secret it did not mint (pasted into a
settings field, copied from another device, restored from a backup) and
has no idea what it is allowed to do. Ask:

```
GET /v1/token
```

```json
{
  "id": "tok_7f3a",
  "account_id": "usr_31b0",
  "session_active_ms": true,
  "device_id": "dev_9c21",
  "name": "Boox Palma",
  "scopes": ["sync", "library-read"]
}
```

Call this once at startup and draw the interface from the answer: show
the catalog browser when `library-read` is present, the series editor
when `library-manage` is present, and the reading statistics when
`read-insights` is. Probing routes and reading `403`s works, but it
means the first thing the user sees is an error the client could have
avoided.

`account_id` is the stable name of the account. Every token minted on
the account carries the same value, so when the user pastes a new
secret or reconnects, compare it with the one you stored: equal means
the same account, keep your catalog mirror, aliases and sync cursor;
different means an account switch, clear them. Neither `id` nor
`device_id` is suitable for that comparison: both change with every
minted token.

The route needs no particular scope (the narrowest token can ask about
itself) but it is still authenticated: an absent, revoked or expired
credential gets `401`. Treating that `401` as "this secret is no longer
good, ask the user for a new one" is the correct reaction, and it is the
cheapest way to check that a stored credential is still live.

`HEAD /v1/token` is the same check without the body. It returns `200` if
the secret is still good and `401` if it is not.

`session_active_ms: true` advertises explicit measured duration on
`POST /v1/sessions`. Missing or false means send the legacy payload
without `active_ms`. This flag needs no `read-insights` scope, so the
browser reader can negotiate duration while keeping its restricted
`sync` and `library-read` scopes.

### Reading the account behind the token

`GET /v1/token` describes the *credential*. `GET /v1/me` describes the
*account*, and it needs `library-read`:

```json
{
  "id": "usr_31b0",
  "name": "chmouel",
  "timezone": "Europe/Paris",
  "reader_prompt_template": "I am reading {title} by {author}, {percent}% in. …"
}
```

`timezone` is the IANA name statistics are attributed to, so a client
drawing its own day boundaries can agree with the server's.

`reader_prompt_template` is a piece of text the account keeps and the
server never interprets. The built-in reader uses it for one button:
highlight a passage, press it, and the filled-in text is on the
clipboard, ready to paste into whatever assistant the reader uses. The
placeholders are `{title}`, `{author}`, `{series}`, `{chapter}`,
`{page}`, `{pages}`, `{percent}` and `{text}`; a placeholder with
nothing behind it becomes an empty string, and an unrecognized `{word}`
is left exactly as written so the reader's own braces survive. An empty
template means the reader shows no button at all — that is how the
feature is turned off, and it is off until somebody writes one on the
settings page.

There is nothing reader-specific about any of it, so a client on another
platform is welcome to offer the same button from the same text. Nothing
is sent anywhere: the prompt is text on a clipboard.

### A credential for code running in the browser

A reader or dashboard running as a page inside the web UI does not go
through the two steps above; it already has the user's session cookie.
`POST /ui/reader/token`, sent with that cookie and the page's `csrf`
field, returns a token to use as an ordinary bearer credential:

```json
{
  "token": "...",
  "device_id": "...",
  "expires_at": "2026-08-13T18:21:00Z",
  "scopes": ["sync", "library-read"]
}
```

The scopes are fixed. It can read the catalog and sync positions,
whatever else its owner is allowed to do. It expires in an hour and
there is no refresh token; ask for another the same way. The device id
is stable, so all browser reading is one device in the op log rather
than one per tab. Signing out revokes it.

This is the credential the built-in web reader uses, at
`/ui/books/{id}/read`. That reader fetches the Readium manifest and then
asks for the position list, package document, and individual resources as
it needs them. The publication responses are versioned by the book's
content digest, so a reader can keep its in-memory publication stable
while the watched folder is reconciled. Publisher markup is rendered in
sandboxed frames and is never given the web UI's session cookie.

### Opening a publication

After obtaining the browser token, request:

```
GET /v1/books/{id}/publication/manifest.json
```

For a multilingual book, `GET /v1/books/{id}/translations` lists the
original language first in `languages` and returns the account’s
`reading_language`. To remember a choice across devices, send
`{"language":"fr"}` to `PUT /v1/books/{id}/reading-language` with
`library-read` and `sync`. This selects an existing language without
starting a translation. Request `manifest.json?language=fr` to read
the French translation. Omit the query to read the original. Use the
links as returned, since each translation has its own version.

The manifest contains a Readium position-list link and a package link.
Fetch both with the same bearer token. The package and reading-order
links point below `/v1/books/{id}/publication/{sha256}/resources/` and
are valid only for that content digest. Resource requests return the
declared bytes on demand; they do not expose the watched-folder path.
The manifest and position list are private and must not be cached across
credentials. If the digest changes, discard the old publication and fetch
the manifest again.

## Position sync

### Resolving books

Before pushing or pulling for a file, resolve it:

```json
POST /v1/works/resolve
{
  "identifiers": [
    {"kind": "sha256",      "value": "…"},
    {"kind": "partial-md5", "value": "…"},
    {"kind": "dc",          "value": "urn:isbn:…"},
    {"kind": "ta",          "value": "…"}
  ],
  "title": "A Memory Called Empire",
  "author": "Arkady Martine"
}
```

Send every identifier you can compute. The server tries them in priority
order (`sha256`, `partial-md5`, `source`, `dc`, `ta`), and registers all
of them on whichever work matches, so next time any variant of the file
resolves directly. Compute `partial-md5` exactly like KOReader
(`util.partialMD5`: 1024-byte samples at offsets 1024<<2i for i =
-1..10) if you want to share identity with KOReader devices.

In LuaJIT the first of those offsets is not 256 but 0: `lshift(1024,
-2)` is masked to a shift of 30, which overflows 32 bits to zero. So the
first sample is the head of the file. Reproduce the overflow rather than
the formula, or your hashes will not match KOReader's.

`ta` values must be normalised identically by every client. The server
compares them as exact strings and computes nothing itself, so a client
that normalises differently will silently never match another client's
books. The normalisation is:

    fold(title) + "|" + fold(author)

where `fold` is NFKD decomposition, Unicode mark characters (`\p{Mn}`)
stripped, lowercased, every run of non-alphanumeric characters replaced
with a single space, and the result trimmed. Send `ta` only when both a
title and an author are known; a title alone matches far too much.

Two responses need care:

- `confidence: "low"` means only a title+author match was found. Show a
  "same book?" confirmation before merging reading state. Nothing was
  registered on a low match; once the user says yes, resolve again with
  `confirmed: true` and the same identifiers.
- `409` with a `works` array means your identifiers map to two different
  works. Nothing was changed. Ask the user, then either resolve with a
  narrower identifier set or call `POST /v1/works/merge`.

### Pushing

Batch position updates; replay is safe:

```json
POST /v1/ops
{
  "ops": [{
    "op_id": "018e6f1a-…",
    "work_id": "…",
    "edition_sha": "…",
    "client_ts": "2026-08-10T12:58:04Z",
    "progression": 0.4137,
    "locator": { "…" }
  }]
}
```

`op_id` is the idempotency key: generate it once per position event and
keep it until the server acknowledges it. A network retry then reports
the original `seq` instead of writing twice. Never reuse an `op_id` for
a different position; the server rejects it as a conflict. The device
is part of what "the same op" means: a replay from a token with a
different `device_id` is a `conflict`, which is why a reconnecting
client should keep its device identity (see *Keeping one device
identity across reconnects*).

The per-item `results` are `applied`, `duplicate` or `conflict`. A
`conflict` is a result, not a refusal: the other items in the batch are
stored. Treat it as a permanent answer for that `op_id` — report it and
send that position again under a fresh id; sending the same op again
will only conflict again.

#### When a batch is refused

The batch is appended atomically, so a `400` means nothing in it was
stored. The body names the first item that caused it:

```json
{ "error": "op <op-id>: locator too large", "code": "locator_too_large",
  "item_index": 3, "op_id": "…", "limit": 16384 }
```

`item_index` is always present for an item-level refusal; `op_id` when
the item had one (a `missing_field` about the id itself cannot name
it). Key the recovery off `code`, never off the message text:

- `unknown_work` (with `work_id`): orphan cleanup deleted a work that
  had no catalog mapping and no reading history. Re-resolve the book
  (`POST /v1/works/resolve`, or `/v1/books/{id}/resolve` for a catalog
  book), reseed from the fresh work's positions, rebuild the batch under
  the new `work_id` and retry.
- `unknown_edition` (with `work_id`): the item carried an `edition_sha`
  that does not belong to its `work_id` (for example after a work split
  or a stale cached alias). Recover the same way as `unknown_work`:
  re-resolve the book, rebuild the batch with the refreshed
  `(work_id, edition_sha)` pair, and retry.
- `locator_too_large` (with `limit`): the server's `ops.max_locator_bytes`
  is configurable and may be smaller than you assumed. Retry that op
  under the same `op_id` without its locator; the progression still
  syncs.
- `batch_too_large` (with `limit`, no `item_index`): split the batch.
- Anything else (`missing_field`, `bad_time`, `time_in_future`,
  `progression_out_of_range`) is malformed input and will never be
  accepted as is. Set that item aside and send the rest.

A body over `ops.max_body_bytes` is `413`; halve the batch and retry.

`POST /v1/sessions` answers the same shape keyed by `session_id`, plus
`409 {"code": "id_reused", "session_id": …, "item_index": …}` when a
session id was already accepted with a different payload. Never mark a
whole refused batch as sent: only the named item is the problem, and
an hour of reading dropped because a neighbour was malformed is an hour
that never happened.

`progression` is the lingua franca every device understands. `locator`
is your reader's exact position: a Readium locator, a CFI, whatever
your engine uses. The server stores and replays it verbatim and never
reads it.

#### Reading status is an act, not a threshold

An op is one of two kinds ([ADR-0066](adr/0066-explicit-reading-status.md)).
A position, which is everything above:

```json
{ "op_id": "…", "work_id": "…", "client_ts": "…", "progression": 0.4137, "locator": { "…": "…" } }
```

and a status act, which says what the reader decided about the book:

```json
{ "op_id": "…", "work_id": "…", "client_ts": "…", "progression": 0.4137,
  "kind": "status", "reading_status": "finished" }
```

- `kind` is absent for a position and `"status"` for an act. No other
  value is accepted (`400`, `code: bad_value`).
- `reading_status` is `finished`, `unread`, `automatic`, `want_to_read`,
  `reading`, `paused` or `did_not_finish`, and is
  present exactly when `kind` is `status` — a status act without one is
  `400`, `code: missing_field`. `finished` is "the book is read, at
  whatever position I am at"; `unread` is "back on the pile";
  `automatic` withdraws an earlier choice, so the position decides
  again. Position updates preserve the stored choice. Send `automatic`
  when the reader withdraws that choice.
- A status act still carries your own current `progression`, and it is
  required and stored. **No position query reads it.** Furthest
  ranking, `/v1/works/{id}/positions`, the "newest position" in
  `/v1/heads`, the `current_progression` of the statistics and the
  session inference look at position ops only. A status act is not a
  move.
- `coverage` is optional on a position op: `"full"` or `"partial"`.
  It reports whether the recording the position came from covers the
  whole narrative, so only an audiobook writer sets it. Absent means
  unknown, which is every ebook position and every position recorded
  before ADR-0066.

Status acts travel in `changes` and `heads` like any other op, so a
resync recovers a choice; only `/v1/works/{id}/positions` leaves them
out. Idempotency covers the new fields: the same `op_id` with a
different `kind`, `reading_status` or `coverage` is a `conflict`, not a
`duplicate`. Derive a status act's `op_id` from the status revision it
records, not from the position revision, or two acts collide.

Resolve a book's status in this order; the automatic threshold is `0.97`:

```
choice = reading_status of the newest status act (highest seq)
position, coverage = newest position op (highest seq)

want_to_read  -> derive when position > 0.05, otherwise want_to_read
reading       -> reading
paused        -> paused
did_not_finish -> did_not_finish
finished      -> finished          # the choice wins, wherever the position is
unread        -> unread            # put back on the pile
automatic     -> derive
no choice     -> derive

derive:  no position or <= 0 -> ready to read
         partial coverage    -> reading   # a partial recording never finishes the book
         position >= 0.97    -> finished
         otherwise           -> reading
```

`0.97` replaced this server's old `0.999`, so a book at `0.98` is no
longer finished in the browser and unfinished on the phone. The two
unread outcomes are one shelf but two values: `unread` is what the
reader said and `ready_to_read` what an absent or zero position says, so
the insights snapshot and the OPDS "Unread" shelf put both there while
reporting the one that actually applies. The newest status act by `seq`
supplies the stored choice, so an act queued offline and sent later takes
precedence over earlier acts. `client_ts` stays a claim and is never an
ordering key.

#### Which shelf each value belongs to

The surfaces this server renders resolve a book in one place, so a client
that mirrors them cannot disagree with the browser:

- `ready_to_read` (derived: no position), `unread` and `want_to_read` are
  on the unread shelf. A book waiting to be read is unstarted, not
  started, and a shelf that held only `unread` would lose it.
- `reading` is on the reading shelf, and is the book to offer next — even
  when the reader chose it before recording any position.
- `paused` and `did_not_finish` have a shelf of their own and are on no
  other. They are a deliberate "not now" and "never", so they are never
  offered as the next thing to open.
- `finished` is on the finished shelf only.

#### Rollout

Ship client support before using the four additional values. Today's
released client cannot parse them: an unrecognised `reading_status` is
dropped, and a client that substitutes a status of its own overwrites what
the reader said on its next pull, because the substitute becomes the
newest act and wins by `seq`. **A client must never write back a guessed
status for one it cannot read.** Ignoring an op is recoverable; guessing
is not. Emit the new values for an account only once every client that
account syncs understands them.

Deploy the server before the clients that write them, too: an older
server refuses the whole batch with `400` and `code: bad_value`. That
refusal appends nothing, so the reader's existing choice survives and the
client can retry with one of `finished`, `unread` or `automatic`, or wait
for the upgrade. The enum needs no migration in either direction:
`reading_status` already stores whatever this edge accepted.

#### Writing a locator another reader can use

A whole-book `progression` is a poor address. Two engines compute it
from different things — one interpolates a position list by byte
weight, another interpolates its own synthetic pagination — so the same
page is a slightly different number in each, and on a book with a few
large chapters that difference is pages of drift. Send it, because it
is what every client understands; do not expect anyone to land on your
paragraph with it.

What does travel is the resource and how far into it you were. Send a
Readium-shaped locator with:

- `href` — the reading-order resource, spelled as the manifest spells
  it. A reader receiving it should tolerate an equivalent
  percent-encoding or a leading slash rather than reject the chapter.
- `locations.progression` — the fraction **within that resource**.
  Between 0 and 1. Zero is a real place: the top of the chapter.
- `locations.totalProgression` — the whole-book fraction, as the
  fallback.
- Optionally an anchor your reader can verify after the chapter has
  laid out: `locations.cssSelector` with `text.before` / `text.highlight`
  / `text.after`. Liseur marks its own with `locations.liseurAnchor: 1`
  and only trusts a marked one, because unmarked engine text may
  describe the *next* position rather than the visible one. This
  server's own browser reader writes them too, from the first visible
  word of the page on screen: 32 characters of context before, up to 64
  of the word itself, 32 after, and the block's selector. It writes none
  when the quote appears more than once in its block, since an anchor
  that names two places names neither.

Send `edition_sha` — the file's SHA-256, which the catalog reports as a
`sha256` identifier — alongside it. Anything below the whole-book
fraction only means something in the bytes it was written against, and
a reader that cannot confirm it is looking at those bytes should use
the fraction alone. An op that names no edition is read as an edition
nobody vouched for; that is what every op said before this field
existed, and old ops keep working.

Do not send another engine's pagination as if it were your own.
`locations.position` in particular means different things in different
readers — a spine index in one, a count of pages through the whole book
in another — so a receiver should drop one it cannot account for rather
than index into it.

### Pulling

Keep a cursor: the highest `seq` you have reconciled, starting at 0.

```
GET /v1/changes?since=<cursor>&limit=500
-> { "ops": [...], "high_water": 1234, "has_more": false }
```

Apply the ops, then set your cursor to the last returned `seq`, or to
`high_water` when the page is empty. While `has_more` is true, request
the next page immediately. The page, `high_water` and the compaction
check are read from one snapshot, so a page you were not told to resync
from has no holes in it. A `since` that is not a non-negative integer
is `400`, not a replay from zero.

If the server answers `410 {"error": "resync_required"}`, your cursor
fell behind the compaction horizon. Fetch `GET /v1/heads`, rebuild your
local state from those heads, set your cursor to its `snapshot_seq`, and
resume normal delta sync.

Both `/v1/heads` and `/v1/works/{id}/positions?limit=50` return a separate
`furthest` array of full original operations. The server retains the
maximum-progression operation for each work/edition/origin-alias ownership
group through compaction; equal fractions keep the earliest sequence.
The candidates are sorted by work, decreasing progression, then sequence.
The history limit applies only to `ops`, and both arrays share a snapshot.
Response operations include `origin_alias` when recorded, so clients can
retain distinct edition-less ownership groups rather than combining their
maxima. This provenance is response-only; native writers do not assign it.
`/v1/works/{id}/positions` also carries a `status` array holding the work's
newest reading-status act, an empty array when the reader never made one.
A status act decides what the book is — read, unread, being read, waiting to
be read, paused or given up on — regardless of the position its `progression`
field carries, so a client seeding a book should read `status` in the same
request and keep the choice: resuming an unread book means sending an
`automatic` act beside the position, and a client that never learned the
choice cannot withdraw it. `ops` never contains a status act, because a
status act is not a move.
Operations imported from Audiobookshelf have `origin: "audiobookshelf"`,
the linked ebook edition, and a Readium locator. Clients should accept
new origin values without rejecting the operation.

A kosync operation (a KOReader or CrossPoint device) stores only the
device's xpointer. When the token also holds `library-read` and the
account is granted the one catalog file behind the op's `origin_alias`,
`/v1/changes`, `/v1/heads` and the positions route fill in that file's
`edition_sha` and an exact Liseur locator for the same word, and mark the
op with `"derived": {"from": "kosync-xpath"}`
([ADR-0059](adr/0059-deriving-a-position-across-protocols.md)). Restore
from it like any anchored locator, but do not keep it as the op, push it
back, or use the derived `edition_sha` to regroup furthest candidates:
the next read may come without it.

Keep those candidates separately from current position and the agreed
baseline. Offer a jump to the greatest known progression without making it
win a normal merge. Before reducing a changes page to its latest operation
per work, retain maxima from **all** valid operations, including local
echoes. Updating the cursor and persisting these observations must be one
transaction. Seed maxima from the per-work response when resolving a book
whose operations are already behind the cursor.

Record local peaks before upload coalescing so reading to 70%, returning to
31% offline, then reconnecting preserves both facts. Deliver an unsent local
peak before the current position, with stable operation IDs and payloads;
never upload another device's historical candidate as newly authored reading.
Acknowledging the current position does not acknowledge an unsent peak.

A zero fraction is valid. Retain small advances without merge tolerances.
Use the source operation's own locator and edition; different editions may
need an approximate destination. Dismissal, rereading and marking unread
leave the historical maximum alone. A missing `furthest` field means an
older server; an empty array means no retained positions. Clients may still
offer locally known maxima against an older server, but cannot promise a
complete server history. Data compacted before this feature is unrecoverable.

A reader can forget a wrong furthest position, such as an accidental jump
to 98%, with `POST /v1/works/{id}/furthest/forget` and
`{"upto_seq": N}`. Send the newest `seq` you know for the work. The server
clamps it to the work's newest operation, raises the work's floor to it, and
answers `{"furthest_floor": F}`. From then on `furthest` ranks only
operations with `seq > F`, so every earlier peak is forgotten and later
reading counts again. The floor never falls, so a retry or a lower value
answers the same floor. The operation log is unchanged. The per-work
response carries `furthest_floor` (0 when nothing was forgotten), and
`/v1/heads` and every `/v1/changes` page carry `furthest_floors`, an object
from work id to floor for the works that have one. Forgetting appends no
operation, so a client caught up on the feed learns the floor from
`/v1/changes`, and a live `positions` event is sent when a floor rises.
A client that sent a peak and lost the answer may later be told the
retry is a `duplicate` with a `seq` at or below the floor; that peak was
forgotten too. Drop locally retained maxima at or below the floor
instead of offering them again, and do not re-upload them as new peaks.

A work can also disappear from under a cursor: a reader deleting a work
(ADR-0024) removes its ops without a tombstone in this feed. A client
that holds ops for a work the server no longer knows learns so on its
next push (`unknown_work`), not on pull.

### Conflicts

The server orders ops; it never picks a winner. Reconcile locally with a
three-way merge: your current position, the newest op from other
devices, and the last op you acknowledged as baseline. Liseur's
implementation (`domain/ReadingStateMerge.kt`) is the reference; the
protocol is shaped so that logic transfers unchanged.

The merge is only half of what makes two clients land on the same page.
Liseur also pushes every persisted page turn as it happens, queues a
backstop push when the reader leaves the book, and on open or resume
*offers* a place another device has read further to rather than
jumping there. A client that does the same converges with it; one that
pushes only on close, or that takes the furthest position outright,
will be seen by Liseur as a device that keeps moving backwards. The
behaviour is written out, against Kindle Whispersync as the yardstick,
in [Liseur's ADR-0023](https://github.com/chmouel/liseur/blob/main/docs/adr/0023-position-sync-versus-whispersync.md).

## Settings

`GET /v1/me/settings` and `PUT /v1/me/settings` hold a small map of
preferences for **the calling device**: typeface, theme, margins. The
device is the one your token belongs to, and no other device of the
account can read what you store
([ADR-0050](adr/0050-settings-stay-on-the-device.md)). Settings do not
travel between devices; the server copy is there so a device can get
its own back, for example after signing in again with the same
`device_id`. Keys and values are opaque strings; the server stores them
and never interprets them. Both need the `sync` scope.

```http
PUT /v1/me/settings
Authorization: ******

{"settings": {
  "reader.font": {"value": "literata", "updated_at": "2026-02-08T09:14:02.481Z"},
  "reader.theme": {"value": "sepia",    "updated_at": "2026-02-07T21:03:55.117Z"}
}}
```

Both responses carry `"scope": "device"` beside `settings`. A server
without it is older and its map is the whole account's, shared by every
device; a client that keeps settings per device should adopt nothing
from it.

The upsert keeps whichever side has the newer `updated_at`. Since only
your device writes these rows, that just stops a late retry from
undoing a newer write; stamp each change with the time you send it, or
the time it was made if you have it. A timestamp more than 24 hours
ahead of the server's clock is refused with `time_in_future`, since a
key pinned by a bad clock could never be moved again and there is no
delete route.

**A `PUT` answers `200` whether your value won or lost, and the body is
the merged state; that is the only way to tell.** A key you sent that
is absent from the response was not stored. Both responses carry every
key stored for the device, with `updated_at` in RFC3339 to microsecond
precision. Echo it back unchanged: truncating the fraction produces a
timestamp strictly older than the stored one, which the `>` comparison
then refuses forever. A timestamp sent with more precision than that is
rounded down before it is stored, because one backend keeps
microseconds and the other keeps nanoseconds.

An omitted `value` means the empty string, but an explicit `null` is
refused with `400`: clearing a preference should be something a client
asked for, not something its serialiser did.

There is no delete and no null. A client that needs "explicitly unset"
as distinct from "never chosen" (Liseur's typography has six such
settings, where unset means *use the publisher's*) should send a
sentinel value of its own choosing.

Limits are 256 keys per device, 128 bytes per key and 4 KiB per value;
exceeding the device cap is a `409`. A key must not be empty, and
neither a key nor a value may contain a NUL byte, which Postgres cannot
store.

Liseur's side of this is in
[ADR-0041](https://github.com/chmouel/liseur/blob/main/docs/adr/0041-settings-stay-on-the-device.md).

## Live notifications

`GET /v1/events` opens a bearer-authenticated SSE stream under the same
transport, origin and path-prefix rules as other native endpoints. Keep
the credential in the `Authorization` header, never in the URL.

```text
event: invalidate
data: {"topics":["positions","annotations","vocabulary"]}

```

The `sync` scope permits `positions`, `annotations` and `vocabulary`;
`read-insights` permits `insights`. A token with no permitted topic gets
`403`. Web reader tokens keep their existing scopes and receive no
insights.

The server registers the subscriber before sending an opening
invalidation for its permitted topics. A write before registration is
covered by the opening refresh; a write during that refresh can leave
another notification pending. There is no `since` parameter, event ID or
replay store. Notifications contain no sequence number: the position and
annotation feeds have independent cursors, and sessions have no feed.

Refresh only the affected topics. For `positions`, read the existing
changes feed and preserve its transactional cursor and `410` recovery.
A browser reading one book can use that work's position snapshot instead.
For `annotations`, use the annotation feed and reconciliation rules, or
replace the current book's live set when using snapshots. Remove deleted
or changed overlays before drawing the replacement. For `insights`,
re-fetch the queries currently displayed; do not upload sessions or run
position sync. A remote position should not turn an open book's page.
Present a catch-up choice on resume and bind acceptance to the position
actually offered. Do not present one the reader cannot act on: when the
remote position resolves to the same rendered page as the one on
screen, answer it as "stay here" — record it as the agreed baseline so
it is not raised again — rather than asking. Anchor comparison is right
for deciding what to store and wrong for deciding what to ask: two
clients on one page rarely spell an anchor alike. Only an exact page on
both sides counts; an interpolated page is a guess and still asks.

Coalesce repeated events by union of topics. An event received while a
refresh runs still requires a follow-up unless that refresh demonstrably
covered it. Retain failed refreshes for retry without waiting for another
event. Ignore unknown topic names. Avoid full library sync per event:
hashing files and uploading sessions adds unrelated work.

The server sends comment heartbeats every 20 seconds. Treat 60 seconds
without bytes as a stalled stream. Respect SSE retry advice (milliseconds)
and `429 Retry-After` (seconds), with bounded backoff and jitter; a brief
`200` followed by a disconnect should not reset the backoff. The current
limit is eight streams per account. Expiry or revoked authority closes an
open stream; the next connection receives the normal authentication
error. Only clients that retain a credential-minting mechanism can renew
automatically.

Connect while the client is in use, and cancel old subscriptions and
queued work when its account changes. A short background grace period on
Android avoids reopening the stream on every app switch. An older server
may return `404` or `501`: keep ordinary sync working and re-probe at a
later foreground boundary. `403` requires an eligible credential rather
than a tight reconnect loop. `503` and transport failures can be retried.
Missing live support is not evidence that ordinary sync failed or that a
refresh succeeded.

Notifications come from committed store writes, including legacy adapter
writes. Duplicate-only batches and rejected writes produce no event;
clients can receive notifications caused by their own successful writes.
This process-local stream does not cover live catalog updates or recovery
from structural work merge/split/delete operations, and cannot wake a
closed app. See [ADR-0034](adr/0034-live-notifications-say-only-that-something-changed.md).

## Annotations

Highlights, notes and bookmarks sync too (ADR-0028), and they are the
one *mutable* kind of reading state: an annotation is a record with a
stable client-chosen `id` and a server-held `rev`, and every write is a
compare-and-set against that rev. A create sends `base_rev: 0`; an edit
sends the rev you read. Like ops, they need only the `sync` scope, and
`device_id` comes from your token.

```json
POST /v1/annotations
{
  "annotations": [{
    "id": "018e6f20-…",
    "base_rev": 0,
    "work_id": "…",
    "edition_sha": "…",
    "kind": "highlight",
    "locator": { "href": "…", "locations": { "…": "…" } },
    "progression": 0.413,
    "excerpt": "the sea was calm",
    "color": "yellow",
    "client_ts": "2026-07-13T10:00:00Z"
  }]
}
-> { "results": [{ "id": "018e6f20-…", "status": "applied", "rev": 1, "seq": 7 }] }
```

The kinds carve up the fields: a **highlight** anchors to the text
(`locator` required) and may carry a `body`; a **bookmark** is an
anchor with no body; a **note** is a body with no anchor. `color` is a
token from a fixed palette (`yellow, green, blue, pink, purple,
orange`), highlights only, never CSS. Excerpts are capped at 1 KiB and
bodies at 16 KiB by default.

The rev dance:

- A byte-identical retry of your last write answers `duplicate` with
  the stored rev and seq — interrupted pushes are free to repeat.
- Any other stale `base_rev` answers a per-item `conflict` carrying the
  server's current copy. The server orders; it never merges. Show the
  user both, or take the server copy and reapply — your call, then push
  again from the new rev.
- The batch is never atomic: one bad item fails alone, whatever its
  problem — a shape error (bad kind, oversized field, a color off the
  palette) and a bad reference (unknown work, per-work cap) both come
  back as a per-item `invalid` with the reason. Only a request nothing
  in it can excuse is refused whole: malformed JSON, an empty or
  oversized batch (`400`), or a body larger than any legal batch could
  need (`413`).

Delete with the rev you read; a mismatch is a 409 with the server copy:

```
DELETE /v1/annotations/{id}?rev=3
-> { "id": "…", "status": "applied", "rev": 4, "seq": 21 }
```

Pull with a cursor, exactly like `/v1/changes` but on its own counter:

```
GET /v1/annotations/changes?since=<cursor>&limit=500
-> { "annotations": [...], "high_water": 42, "has_more": false }
```

This feed is *state*, not history: an edit moves the record to the head
with its current content, so key by `id` and let the highest rev win.
Deletes appear as tombstones — `id`, `rev`, `seq`, `deleted: true`,
`deleted_at` and nothing else. Tombstones are swept after 180 days by
default; a device offline longer than that must reconcile its local set
against `GET /v1/works/{id}/annotations` (the live set, sorted by
progression) rather than trust the delta feed alone — an annotation the
feed no longer mentions and the live set does not contain is gone.

A device tracking only selected books can send
`POST /v1/annotations/changes?since=<cursor>&limit=500` with
`{"work_ids":["work-id"]}`. The server filters by work before paging,
including tombstones. Pass the response's `next_since` as your next cursor.
Keep the work list fixed while paging and fetch the live set for a work when
adding it to the list, since earlier pages may have skipped its annotations.

Positions and annotations never mix: `/v1/changes` stays ops-only, and
annotation writes do not move the op high-water.

## Vocabulary Builder

Words and their review progresses sync too (ADR-0068), on a vocabulary
seq counter of their own — separate from both the op log and the
annotation feed. A word is keyed by `(language, normalized)` and carries
a server-held `rev`; a review is keyed by a client-chosen `review_id`.
Both need only the `sync` scope, and `device_id` comes from your token.

A word write is the same rev dance as an annotation. A create sends
`base_rev: 0`; an edit sends the rev you read; a byte-identical retry is
acknowledged as `duplicate` with the stored rev, generation and seq, and
any other stale rev is a per-item `conflict` carrying the server copy.
The word itself carries its occurrences (where it was seen) and an
optional `imported_baseline` — the review schedule it had before this
account reviewed it here — as part of its payload:

```json
POST /v1/vocabulary/words
{
  "words": [{
    "language": "en",
    "normalized": "ephemeral",
    "base_rev": 0,
    "word": "ephemeral",
    "definition": "lasting a very short time",
    "added_at": "2026-07-13T10:00:00Z",
    "imported_baseline": {
      "due_at": "2026-07-20T10:00:00Z", "streak": 3,
      "interval_minutes": 1440, "repetitions": 2
    },
    "occurrences": [{
      "occurrence_key": "occ-1",
      "work_id": "…", "book_title": "…", "location_key": "chapter-3",
      "locator": { "href": "ch3.xhtml" },
      "sentence": "the sea was calm",
      "last_seen_at": "2026-07-13T10:00:00Z", "encounters": 2
    }]
  }]
}
-> { "results": [{ "language": "en", "normalized": "ephemeral",
                   "status": "applied", "rev": 1, "generation": 1, "seq": 7 }] }
```

Deleting a word (`"deleted": true` with the current rev) writes a
tombstone and, in the same transaction, tombstones every live review for
it with a fresh seq each, so a synced device observes both leave on the
feed. A create onto the tombstone — base rev matching it — resurrects the
word and bumps its `generation`.

Reviews record spaced-repetition outcomes and pin the generation they
were written against:

```json
POST /v1/vocabulary/reviews
{
  "reviews": [{
    "review_id": "…", "language": "en", "normalized": "ephemeral",
    "word_generation": 1, "rating": "GOOD",
    "reviewed_at": "2026-07-13T10:00:00Z",
    "interval_minutes": 1440, "due_at": "2026-07-14T10:00:00Z"
  }]
}
-> { "results": [{ "review_id": "…", "status": "applied", "seq": 9 }] }
```

`rating` is `AGAIN`, `HARD`, `GOOD` or `EASY`. A new review must name a
live word at its current generation; a review against a dead or older
generation is a per-item `invalid` (a stale device should refresh the
word first). `"deleted": true` undoes a review as a tombstone. Both
batches are never atomic: one bad item fails alone; only malformed JSON,
an empty or oversized batch (`400`) or an oversized body (`413`) is
refused whole.

Pull the interleaved feed with a cursor on the vocabulary counter:

```
GET /v1/vocabulary/changes?since=<cursor>&limit=200
-> { "words": [...], "reviews": [...], "high_water": 42,
     "next_cursor": 42, "has_more": false }
```

The feed is *state*, not history: an edit or delete moves the record to
the head with its current content. Words and reviews arrive in separate
arrays, each in seq order; splice them by `seq`. A page stops at `limit`
items or a response byte budget, always emitting at least one; advance
`next_cursor` to resume. Tombstones carry identity, seq and when, and
nothing else.

## Multilingual EPUBs

`GET /v1/books/{id}/translations` returns the shared edition for this book
and source digest. Everyone with access to the book sees the same languages
and queue. While a language is being added, `target` and
`quality` describe the current job, `progress` is a percentage when known,
and `queue` lists pending languages in order. A failure or cancellation
pauses the queue until a reader retries, skips or clears it in Sync.
`GET /v1/books/{id}/translations/download` serves the last completed
edition even while the next translation runs.

When `available` is true, any reader with access to the book and a
token with library-read and library-manage can submit one language with
`POST /v1/books/{id}/translations` using `source`, `language` and `quality`.
Confirm any translation charges before submitting. A duplicate language returns
`409`. Cancelling the current job affects everyone. Use
`DELETE /v1/books/{id}/translations/jobs/{job}`.

## Sentence translations

For a library sync, `GET /v1/translations` returns `{"heads":{"work-id":"cursor"}}`.
Send `POST /v1/translations` with `{"work_ids":["work-id"]}` to request
cursors for selected books.
Only works with cached translations appear. Pull a work if its head differs
from the cursor saved with its last applied page. Pending local writes can
be pushed even when the work is absent or its cursor matches.

A page-translation cache travels too (ADR-0052), scoped to the account
and the work. The key is your own cache key — a one-way SHA-256 over
your translation identity and the sentence — and **the sentence itself
never reaches the server**: only the hash and the translated text do.
The hash is for matching, not for secrecy — a translation says what its
sentence means, and an operator who holds the book can test whether a
given sentence was translated — and the server treats it as an
opaque idempotency key, like an `op_id`.

```json
POST /v1/works/{id}/translations
{
  "translations": [
    {"key": "e3b0c442…", "translation": "the sea was calm"}
  ]
}
-> {"status": "applied"}
```

The rules:

- The push is a batched atomic last-write-wins upsert. A row is
  inserted if absent and updated only when the text differs; an
  identical push writes nothing, so `updated_at` does not move and
  pullers never re-download unchanged rows. There is no conflict and
  no rev — last write wins, and either answer is one valid translation
  of one sentence.
- `device_id` and `updated_at` are the server's stamps, taken from
  your token and its clock. Send only `key` and `translation`.
- A key must be exactly 64 hex characters; a value over
  `ops.translation_max_value_bytes` (8 KiB by default) or holding a
  NUL is refused. The first bad item refuses the whole batch with
  `code` (`bad_key`, `bad_value`, `too_large`, `missing_field`),
  `item_index` and the `key` — atomic, like an ops batch. The batch
  shares `ops.max_batch` (500).
- A work the user does not have is `400 unknown_work` with the
  `work_id`, the same refusal ops use: re-resolve the book and retry
  under the fresh work id.

Pull with a cursor; the first pull is the whole work:

```
GET /v1/works/{id}/translations?limit=500
-> {"translations": [{"key": "…", "translation": "…",
      "device_id": "…", "updated_at": "…"}],
    "next_cursor": "2026-10-12T10:00:00.123456789Z e3b0c442…",
    "has_more": false}
```

Rows are ordered by `(updated_at, key)`, and the cursor carries both,
because a batch lands under one timestamp and a cursor cutting at the
 timestamp alone would skip or repeat rows sharing it. A cursor that
 does not parse is `400`; drop yours and pull from the beginning —
 re-reading costs requests, skipping rows loses them. The whole cache
 is bounded in bytes per user (`ops.translation_budget_bytes`, 32 MiB
 by default, each entry counting its hash and its text) and evicts its
 oldest-updated rows first, so a row you pulled may be gone later:
 translate the sentence again.

A reader can clear the account's copy (ADR-0054), one work or all of
them:

```
DELETE /v1/works/{id}/translations   -> {"deleted": 12}
DELETE /v1/translations              -> {"deleted": 340}
```

Both are idempotent, so retry after a lost answer. An unknown work is
`404` with a `work not found` body: there is nothing left to clear. A
bare `404` or `405` means an older server does not support the clear
route. The server keeps no tombstone, so other devices keep whatever
they already pulled. Clear your local copy yourself, and don't pull
the work again until the clear is acknowledged, or the rows come back.

## Reading sessions

Report what you measured at the time of reading:

```json
POST /v1/sessions
{
  "sessions": [{
    "session_id": "018e6f20-…",
    "work_id": "…",
    "edition_sha": "…",
    "started_at": "…", "ended_at": "…",
    "start_progression": 0.401,
    "end_progression": 0.413,
    "idle_ms": 30000,
    "active_ms": 120000
  }]
}
```

The same rules as ops: `session_id` is the idempotency key, batch
freely, same id with another payload is a 409. Sessions are never
updated after acceptance. Preserve the original payload and device id
for retries and overlap candidates; adding `active_ms` to an already
accepted session changes its identity and returns `409`.

Before sending `active_ms`, require `session_active_ms: true` from
`GET /v1/token`, or `active_ms: true` from insights capabilities.
It is an optional integer from 0 through 9007199254740991. Explicit zero
means zero active time; omission or null uses wall-clock duration minus
`idle_ms`. Measure it with a monotonic clock. The value is authoritative,
even when wall-clock adjustments make it exceed the session span, and
idle is not subtracted again. Start/end timestamps must still be ordered,
and `idle_ms` must be nonnegative and no greater than their span.
Out-of-range duration gets `active_out_of_range`; the batch stores nothing.

Raw immutable sessions are retained for 180 days by default. New rollups
keep their whole end-day contribution, measured pace and per-session
overlap proof. Existing legacy split-day rollups remain visible but cannot
certify a complete snapshot. Raw history beyond retention is unavailable.

The native payload has no page-number field. The server derives pages
from positive progression delta times an edition page count when known.
The koplugin adapter also retains its reported page contribution, which
is specific to that source, not pagination shared by other readers.

Sessions may also carry an optional `"mode": "reading" | "listening"`
(default `"reading"`). A `"listening"` session is stored with
`origin = "audiobook"`: it counts toward total reading time, daily
activity, and streaks, and archives into daily rollups with zero
measured visual reading-pace contribution so audiobook playback never
skews reading-speed estimates. `mode` is part of the immutable session
identity, and an unrecognised value is refused with `400` (`code: bad_mode`).

## Insights

All `/v1/insights/*` routes require `read-insights`. The API and web
dashboard share an aggregator over a coherent database transaction;
server totals are not capped at 10000 sessions. The 10000 limit below
applies only to request evidence.

### Combining local and server reading

First request `GET /v1/insights/capabilities`:

```json
{
  "version": 1,
  "account_id": "usr_31b0",
  "all_time": true,
  "active_ms": true,
  "comparison": true,
  "attribution_version": 2,
  "timezone": "Europe/Paris",
  "max_candidates": 10000,
  "max_local_active_days": 10000,
  "max_calendar_days": 4000,
  "max_body_bytes": 1048576
}
```

Require the supported versions, `all_time: true`, `comparison: true`, and an `account_id`
matching the captured account before using snapshots. Both evidence
limits are explicit: `max_candidates` bounds session candidates and
`max_local_active_days` bounds local activity dates. These fields are
part of capability negotiation, not optional hints.

Capture local totals and their evidence together, then send
`POST /v1/insights/snapshot`:

```json
{
  "snapshot_id": "local-capture-42",
  "timezone": "Europe/Paris",
  "from": "2026-08-01",
  "to": "2026-08-31",
  "comparison": {
    "current_from": "2026-08-01",
    "current_to": "2026-08-31",
    "previous_from": "2026-07-01",
    "previous_to": "2026-07-31",
    "through": "08:48:42.375"
  },
  "candidates": [{
    "session_id": "sitting-42",
    "work_id": "work-7",
    "device_id": "original-device",
    "started_at": "2026-08-12T20:00:00Z",
    "ended_at": "2026-08-12T20:02:30Z",
    "start_progression": 0.401,
    "end_progression": 0.413,
    "idle_ms": 30000,
    "active_ms": 120000
  }],
  "local_active_days": ["2026-08-12"]
}
```

Each candidate is the full original native session payload plus its
original `device_id`, including the original edition and duration fields
when present. Do not substitute the current token's device id or rebuild
an old upload from newer local metadata. Candidates are evidence only:
this endpoint never uploads them and does not require `sync`.
Session ids must be unique within the request. `snapshot_id` is a
nonempty client identifier of at most 128 bytes; `device_id` is nonempty
and at most 64 bytes.

Send either inclusive `from`/`to` dates or `range: "all"` / `"Nd"`
(1 through 3660 calendar days ending today), not both. The snapshot route
rejects missing or invalid aggregate bounds. Dates use the account's
IANA timezone; a timezone different from the current account gets `409`.
`local_active_days` contains positive local activity across all history,
including outside the aggregate window, with no dates after server today.
Each evidence array allows at most 10000 entries. Capabilities advertise
`max_body_bytes`, the configured `ops.max_body_bytes` limit (1 MiB by
default). Compare it with the complete serialized UTF-8 request size and
reject oversized requests locally. Missing required capabilities mean
local-only statistics; oversized HTTP requests get `413`. Do not truncate
evidence and then claim a complete union.
The limit covers the entire body, including trailing whitespace. Send
one JSON value only; trailing JSON or garbage gets `400` within the limit.

`comparison` is optional and is never sent for `range: "all"`. Its current
dates must exactly match the bounded headline `from`/`to`, `current_to`
must be account-local today, and `previous_to` must be before
`current_from`. Each inclusive span may contain at most 4000 days.
`through` accepts `HH:mm` or seconds with zero through three fractional
digits; it is normalized and echoed as `HH:mm:ss.SSS`. The cutoff is the
same wall-clock time on each span's last day. A repeated DST time uses the
earlier occurrence, while a skipped time moves forward by the size of the
gap, matching Java/Kotlin `LocalDateTime.atZone`.

The response contains:

| Field | Meaning |
| --- | --- |
| `version`, `attribution_version` | Snapshot protocol 1, end-day attribution 2. |
| `account_id`, `snapshot_id`, `timezone` | Account identity, captured-local id and account timezone. |
| `stats_revision` | Per-account decimal **string**, for example `"42"`, never a JSON number or op cursor. |
| `range_days`, `from`, `to` | Aggregate bounds; `range_days: 0` and absent dates for `all`. |
| `today`, `first_activity_day` | Account-local today and earliest server day with positive active time, or null. |
| `calendar_from`, `calendar_to` | Inclusive bounds of this daily chunk. |
| `complete`, `incomplete_reason` | Whether exact combination is supported; reason is present only when false. |
| `summary` | Server `total_active_minutes`, `total_pages`, `sessions`, `streak_days`, `speed_prog_per_hour`. |
| `works` | Server work rows, including works absent from the local library. |
| `days` | Server daily rows: `date`, `minutes`, `pages`, `sessions`. Missing dates contribute zero. |
| `overlap` | Actual included candidates: `total_active_minutes`, `sessions`, `works`, `days`. No top-level page total. |
| `combined_streak_days` | Streak from all server positive-activity days unioned with `local_active_days`. |
| `first_read_days` | Work id to `first_read_day` for every work with any reading, including works with no row in this window. |
| `comparison` | Optional server `current_active_minutes` and `previous_active_minutes`, with the four echoed dates and normalized `through`. |
| `overlap.comparison` | Optional `current_active_minutes` and `previous_active_minutes` overlap totals for the top-level comparison's echoed spans. |
| `comparison_incomplete_reason` | Present only when comparison was requested but both comparison blocks were omitted. It never changes headline `complete`. |

Work rows carry `work_id`, `sessions`, `total_active_minutes`,
`total_pages`, `current_progression`, nullable `eta_seconds` and
`last_read_at`, plus `title`/`author` when known, and `first_read_day`: the
account-local day the work was first read over the whole record, whatever
the window. A raw session counts on the day it ended and a compacted one on
the day its rollup names, in the timezone it was compacted under. They are sorted by active time descending, then work id. Overlap
uses the same row shape, but its position/ETA fields are placeholders, not
values to merge, and it carries no `first_read_day`.

For additive totals, use **server + captured local - actual overlap**.
Do this only after checking `complete: true`, supported versions,
account, timezone, snapshot id and both sets of bounds. Use the captured
local values, not a live local query that may have changed during the
request. An upload acknowledgement, receipt or op cursor proves no
overlap with these totals. Use `combined_streak_days` for the union;
streaks cannot be added or combined by maximum.

The server compares complete payload fingerprints within the same
transaction as the aggregates. Absent candidates contribute zero overlap.
For archived candidates it requires matching v2 proof, original timezone,
and a contribution still present in the aggregate. Legacy rollups,
timezone-incompatible archives or unknown proof make `complete` false;
payload mismatches do too. Reasons are
`legacy_or_different_timezone_rollups`, `candidate_payload_mismatch`,
`unknown_archived_contribution`, `archived_timezone_mismatch` or
`archived_work_missing`. Treat an unknown reason as incomplete too.
Use local-only statistics when negotiation is unavailable or the response
cannot certify the requested union. Do not guess a merge with legacy
summary/calendar endpoints.

Comparison totals use raw timestamps up to the wall-clock cutoff. A session
ending at or before the cutoff contributes its whole active duration; one
that starts before and ends after it contributes
`active_ms * elapsed_wall_time / total_wall_time`, rounded per session to
the nearest millisecond with the same positive tie behavior as Kotlin
`roundToLong`. When `active_ms` is absent, wall-clock milliseconds minus
`idle_ms` are used. A session may end after midnight and still contribute
the portion before the cutoff.

A v2 rollup on a whole day before a span's last day contributes in full.
A positive rollup on the partial last day, or on any later day that could
hide a session crossing the cutoff, lacks the timestamps needed to prorate
and refuses the comparison. Legacy and different-timezone rollups also
refuse it. V2 rollups written before the server began retaining the exact
sum of per-session comparison milliseconds likewise refuse rather than
rounding an old floating-point aggregate and claiming it is exact. In these
cases the response keeps the valid headline, omits
both `comparison` and `overlap.comparison`, and sets
`comparison_incomplete_reason: "comparison_history_incomplete"`.
Candidate payload or archive-proof failures use the corresponding existing
reason. Clients fall back to a local-only comparison for any reason they do
not recognize.

Headline and comparison evidence are scoped separately. A baseline-only
candidate or work cannot set headline `complete: false`; conversely, an
unverifiable comparison never turns a valid all-device headline into a
local one. Both comparison totals and both overlap totals still come from
the same database snapshot and `stats_revision`.

Calendar bounds are independent of aggregate bounds: optional
`calendar_from`/`calendar_to` filter only `days` and `overlap.days`,
not summary, works or either streak. Both dates are required together,
the inclusive span must be at most 4000 days, and for bounded aggregates
it must lie inside their window. Without them, a bounded request uses
its aggregate window. `range: "all"` defaults to the earliest positive
server activity day through today, clipped to the latest 4000 days;
an empty history defaults to today alone. `first_activity_day` still
reports the earlier date when clipping occurs.

For older history, request explicit calendar chunks and keep the same
local capture, candidates and aggregate bounds. Require matching
`stats_revision` strings, account, timezone, versions, snapshot id and
aggregate bounds across all chunks; each must echo its requested calendar
bounds. Restart the capture if any identity or revision changes. Do not
sum the repeated summary/work totals across chunks.

### Standalone aggregate queries

`GET /v1/insights/summary`, `/works` and `/works/{id}` accept inclusive
`from`/`to` or `range=Nd` / `range=all`. A valid date pair takes precedence.
Summary defaults to `30d`; works defaults to all history. Invalid ranges
use that endpoint's default. Responses echo `range_days`, plus `from` and
`to` when bounded, and `timezone`. Summary and the works list also return
`stats_revision` and `attribution_version`; the individual work route
does not. Summary includes nullable `first_activity_day`.

`GET /v1/insights/calendar` accepts a `from`/`to` pair of at most 4000
days, or `year` (1971 through 2999, default current year). It returns
`year`, `days`, timezone and revision/attribution metadata. It echoes
aggregate bounds only for a valid explicit pair. Always check bounds:
older servers may ignore parameters they do not understand.

Raw sessions and v2 rollups count wholly on their account-local **end
day**, in totals and calendars alike. Existing legacy split-day buckets
keep their original dates; they are not backfilled or reinterpreted.
Archived dates remain fixed if the account timezone changes, so exact
rebucketing of historical totals is unavailable.

`sessions` counts sittings rather than recorded sessions. A reader
records a new session each time it is paused, so sessions of one work
on one account-local day are one sitting while each starts less than
five minutes after the ones before it ended, whichever device recorded
them. A sitting never crosses midnight, so every day is counted on its
own and an overlap answer subtracts cleanly. Compacted days keep one
per session, since their rollups no longer hold the times.

Streaks use all positive-activity days, ending today or yesterday,
independent of the selected window and without a ten-year cutoff.
Rereads count time but never negative progression. Pace excludes inferred
sessions and Audiobookshelf listening, even after rollup. Listening counts
toward time, days, streaks, sittings and progression. Current progression comes from the newest
position regardless of window; ETA uses that position and measured pace
inside the window. Unknown legacy pace suppresses speed and ETA.
Pages may be zero without edition metadata; koplugin-reported pages
retain that source's meaning.

## Browsing and downloading books

A server reflects folders the operator pointed it at. Start at `GET
/v1/folders`, then page through `GET /v1/folders/{folder}/books`. The
first response is:

```json
{
  "folders": [{
    "folder_id": "…",
    "name": "Shelf",
    "kind": "plain",
    "created_at": "2026-08-16T06:42:00Z"
  }],
  "next_after": "…"
}
```

`kind` is `plain` or `calibre`. In a plain folder, the directory tree is
the organisation: a subdirectory of EPUBs is a series. In a Calibre
library, the server reads `metadata.db` and keys books by Calibre's id,
not by path. `root_path` is never returned by the catalog API.

The book listing is cursor-paginated. It is oldest first by default;
`?order=recent` reads the same collection newest first. A cursor means
"where the last page ended", which is a different place in each order,
so do not carry one across a change of `order`.

Every route that returns books returns the same shape: the folder
listing, `GET /v1/folders/{folder}/search`, the entity listings and `GET
/v1/books/{id}` all hand back one `CatalogBook`. Detail is not a richer
one. Parse it once.

```json
{
  "book_id": "…",
  "folder_id": "…",
  "title": "Neuromancer",
  "status": "active",
  "has_audiobook": true,
  "sha256": "9797d5f3…",
  "size_bytes": 431109,
  "media_type": "application/epub+zip",
  "filename": "neuromancer.epub",
  "cover_url": "/v1/books/…/cover",
  "created_at": "…",
  "updated_at": "…",
  "contributors": [{"id": "…", "name": "William Gibson", "role": "author"}],
  "series": [{"id": "…", "name": "Sprawl", "position": 1, "source": "folder"}]
}
```

A book is one file, so `sha256`, `size_bytes`, `media_type` and
`filename` are top-level fields. There is no `files` array. Optional
metadata fields such as `subtitle`, `description`, `publisher` and
`published_date` are omitted when unknown. `contributors` and `series`
are always present, and empty when the book has none. Status is either
`active` or `missing`; a missing book stays in the catalog because a
disconnected disk is not a deleted book, but it is left out of the
listing and search responses, because fetching it would answer `410`.
It is still readable by id, so a client holding one can tell the
difference between a book that went away and a book that never existed.

`has_audiobook` lets a client filter the catalog without requesting each
book's recordings. It includes unaligned audio. A watched-folder recording
requires access to both folders. An Audiobookshelf link counts only for
the configured reader and current edition, and suspended links are excluded.
The server checks stored links without contacting Audiobookshelf. Use
[recordings](#native-audiobook-playback) to verify playback and track
downloads on the device separately. Apply this field on every catalog
change, even when the EPUB's `updated_at` is unchanged.

`contributors` carries every credit in every role rather than only the
authors. Pick authors with `role == "author"`. `series` carries every
series the book is in; a `position` that nobody recorded is left out
rather than sent as `0`, which would read as "first". `source` is
`folder`, `shared` or `personal`: it tells you whether the membership
came from the last folder pass, an administrator's claim, or the
calling reader's own claim.

`sha256` is the digest of the file's content. It is what a client
holding local files matches against the catalog, and it is never the
address of anything inside the server. `size_bytes` is the length the
server last saw; treat a mismatch as "re-check", not as "different
book". The download is the truth.

`GET /v1/books/{id}/download` serves the file. It supports `HEAD`, byte
ranges and conditional requests. A `410` means the book is catalogued
but the last pass could not find its content; a `404` means there is no
such book. A `409` means the file behind the row changed on disk before
a pass reconciled it.

`GET /v1/books/{id}/cover` serves a JPEG cover. `?size=full` is sized
for a book page; the default, `thumbnail`, is sized for a grid;
`?size=icon` is a small square crop meant for a browser tab. Every
book record carries a `cover_url`, and it is offered whether or not the
book has one. A `404` is the answer for a book whose EPUB declares no
cover, whose Calibre cover cannot be read, or whose cover cannot be
decoded — except at `?size=icon`, which serves a drawn placeholder card
instead, since an icon asker needs an image rather than an answer.

All of these need a token with `library-read`.

When a watched folder also contains a companion recording aligned
to the book (and the caller holds `user_folders` grants on both the
book's folder and the audiobook's folder):

- `GET /v1/books/{id}/audio/info` returns metadata and chapter marks under
  `audiobook`, chapter or passage alignment under `mapping`, and the initial
  `audio_time` mapped from the caller's latest reading position. When
  `audiobook.split` is true, each chapter is one file. Times are seconds
  from the start of the whole recording, including when using a transcript.
  Transcript segments include passage quotes. Fetch the recording map
  for UTF-16 offsets and word timings. For download progress, compare
  decoded bytes with `X-Uncompressed-Content-Length` on transcribed responses.
- `POST /v1/books/{id}/audio/ticket` mints an HMAC-signed stream
  ticket bound to the caller's token and the audiobook's content digest,
  valid for up to 6 hours or until that token expires, whichever is sooner.
  It returns `{"stream_url": "v1/books/{id}/audio/stream/{ticket}", "expires_at": "…"}`.
  Include a `locator` in the request body to start at the current page.
  The response includes `audio_time` in seconds if the page maps to audio.
- `GET /v1/books/{id}/audio/stream/{ticket}` (and `HEAD`) streams the
  M4B (`audio/mp4`). For split audio append `?track=0`, `?track=1` and so
  on to the same ticket URL for MP3 (`audio/mpeg`) or OGG and Opus
  (`audio/ogg`). Seek within a file by subtracting its chapter start.
  Each request checks the token and grants. Byte ranges and strong
  ETags refer to the selected file.
- `POST /v1/books/{id}/audio/locate` maps bi-directionally between an
  `audio_time` and a Readium `locator` / `progression`. An `audio_time`
  is interpolated through the mapped chapter, or through the transcript's
  passage timings when `mapping.transcribed` is true.

The web reader tries local audio first when `resolve` returns `has_audio`.
If local audio is absent or unavailable and `has_audiobookshelf` is true,
the reader checks
`GET /v1/books/{id}/audio/info?source=audiobookshelf`. This verifies the
account, EPUB and transcript against the current recording. The reply
includes `audiobook.snapshot` in place of a local digest. Pass
`?source=audiobookshelf&snapshot=<snapshot>` to both `audio/ticket` and
`audio/locate`. A changed recording or transcript requires fresh metadata.

Audiobookshelf chapters and files can have different boundaries.
For split recordings, choose `?track=` using `audiobook.track_starts`
in milliseconds and subtract that file's start when seeking. Sync proxies
byte ranges and rechecks the snapshot on each request. Requests with
`If-Range` receive the full file because Sync cannot validate the remote bytes.

A token with `library-upload` can add an audiobook to a book that has
none: `POST /v1/books/{id}/audiobook` with the `.m4b` in a multipart
`file` field, wherever the book's folder accepts uploads. The file lands
beside the book (as an `M4B` format in a Calibre library) and the
folder's pass pairs it. `201` carries `audiobook_id` and `state`
(`active` or `unmapped`); `202` means the file is saved but not indexed
yet. A book that already has an audiobook, or bytes already in the
library, is `409`. The size limit is `content.max_audiobook_upload_bytes`.

`mapping.segments` pairs audio seconds (`a0`, `a1`) with whole-book
progressions (`b0`, `b1`). `mapping.resources` gives each XHTML resource's
`href`, `start`, and `end` on that same book axis. A chapter can span
several resources, and one resource can contain several chapters, so
resource-relative locator progression must use the resource bounds.
When `mapping.transcribed` is true, each segment includes a verified EPUB
`quote`. Use half-open intervals and clear the highlight in gaps without
skipping audio. Locate returns 404 for unmapped positions.

Changed EPUB bytes, audio bytes or chapter marks invalidate an alignment
until a folder pass rebuilds it.

### Native audiobook playback

Use a `library-read` bearer token on every request under
`/v1/books/{id}/audio/recordings`. Discovery returns `edition_sha256` and
the recordings visible to that reader, local first. Each has a `source`,
a recording `revision` and a `snapshot` covering the edition, timing map and
track boundaries. When all playable track sizes are known, `size_bytes`
gives their sum, excluding the transcript. Use it for download progress.
Under `/{source}/{snapshot}`, request `/tracks/{track}`
with a zero-based track index and HTTP Range, or `/map` for the cues.
A stale snapshot returns 404. Rediscover before resuming. No URL needs a
ticket. Audiobookshelf files are read through the configured account.
Within an Audiobookshelf link, adding or replacing a transcript changes
the snapshot and keeps the recording revision. If the edition, source,
revision, duration and track starts still match the download, fetch just
the new map. A split recording can gain more precise track boundaries
when a transcript arrives. Sync identifies the audio by the ordered file
metadata. It cannot detect a change to the bytes alone.

`normalization: 0` means audio only. For version 1, check the exact EPUB
digest and resolve each quote at its UTF-16 offsets in NFC block text
(whitespace collapsed, blocks separated by LF, hidden content and EPUB
notes excluded). Resource hrefs are URL encoded. Word tuples give start
and end offsets in that same resource followed by start and end times.
All times are absolute milliseconds, end exclusive. Subtract the track
start to seek within a track. Leave gaps unmarked. Use the passage alone
when no verified word is present.

Allow in-progress Audiobookshelf narration jobs to finish before upgrading
Sync. Job validation now includes track durations, so an older job can report
that its pairing changed. For split recordings, Sync checks durations per
file and uses the transcript's track boundaries and final end for playback.

Older stored maps lack these offsets. Reimport a saved transcript for
passage following or generate a new one for word timings. The EPUB and
audio files do not change.

## Collections

When the token features include `collections`, a client with `sync` can
read the account’s private lists with `GET /v1/collections`. Both arrays
are in display order. A work can appear in several lists.

```json
{"version":"…","collections":[{"name":"Book club","work_ids":["w1","w2"]},{"name":"Later","parent":"Book club","work_ids":[]}]}
```

An optional `parent` names another collection in the snapshot. Names are
unique across the account. Children follow their order in the array and
keep their own book lists. When renaming or deleting a parent, update
its children in the same request. Cycles and missing parents are rejected.

Send the full edited snapshot to `PUT /v1/collections` with the original
version. Omitting a list removes it. An empty array clears all lists.
On 409, fetch the latest snapshot and reapply the intended changes.
Use the normal work resolver before adding a catalog book. Membership
also travels in each work’s newline-separated `collections` metadata.
Removing a membership leaves the book and its reading history intact.

## Smart Shelves

Smart Shelves are account-owned saved filters. Check `features` from
`GET /v1/token` for `smart_shelves` before syncing definitions; all native
Smart Shelf routes require `sync`, since a definition can include private
reading state. Preview and saved-shelf results also require `library-read`
because they return catalog metadata. Definitions use the version 1 JSON
shape in [openapi.yaml](openapi.yaml). The server stores definitions and
deletion tombstones, never matching book IDs.

Use `GET` and `POST /v1/smart-shelves` to list or create shelves,
`PUT /v1/smart-shelves/{id}` to replace one at its current revision,
`DELETE /v1/smart-shelves/{id}?expected_revision=…` to tombstone it, and
`POST /v1/smart-shelves/reorder` to save a complete display order. Updates
use optimistic revisions: after `409`, fetch the current shelf and resolve
the edit before retrying. A deleted ID is terminal, including when a delayed
offline edit arrives. Keep local-only shelves and device-local conditions
on the device.

`POST /v1/smart-shelves/preview` evaluates an unsaved definition, and
`GET /v1/smart-shelves/{id}/books` evaluates a saved one. Both return the
exact match count and a sorted page; filtering happens before pagination.
Both require `sync` and `library-read`.
Use the returned `next_offset` while present; offsets are limited to
100,000.
Results use only folders granted to the account. Reading conditions and
personal ratings stay account-scoped, so catalog-only tokens cannot preview
them. The server rejects device-local conditions with `400` and `page_count`
or `source` with `422` rather than dropping a condition. Genre conditions
use the reader's private genre override.

### Finding a book

`GET /v1/folders/{folder}/search?q=left+hand` matches against everything
a book says about itself (title, subtitle, description, publisher, and
the names of the series, contributors and tags it claims) and returns
the best matches first. A book called Dune ranks above one that only
mentions it.

`q` is words, never index syntax. Punctuation and boolean operators are
split away rather than interpreted, so nothing you can type changes how
the query is read, and a query made only of punctuation matches nothing
instead of erroring. Case and diacritics are folded, so `emile` finds
`Émile`.

With both `library-read` and `sync`, add `&personal=true` to match the
reader's corrected titles and authors before the result limit. The
response adds `display_overrides`, keyed by returned book ID. Apply its
optional `title` and `author` to the search display only. An empty author
hides the credit. An empty title is omitted, leaving the catalog title
visible. Keep the original `books` values for identity matching and the
original facet names for filtering. Without `personal=true`, search uses
the catalog even if the token has both scopes.

The answer is unpaged:

```json
{
  "books": [{"book_id": "…", "title": "The Left Hand of Darkness"}],
  "facets": [{"kind": "tag", "id": "…", "name": "Fantasy", "book_count": 1}],
  "truncated": false
}
```

`truncated` says the answer was cut at `limit` (100 at most). There is
no cursor on purpose: a relevance order has no stable one, and search
answers "where is that book", a question with a short answer. When you
see `truncated`, ask for a narrower query rather than another page.

`facets` describe the books actually returned, counted over that set
rather than over the folder. Pass any facet's `id` back as `?entity=` to
narrow, without saying what kind it is. Repeat `entity` to stack
filters; they are ANDed.

There is no reading-state filter. A catalog-only credential must not be
able to observe reading state, and the surest way to keep that true is
for this route to have no vocabulary for it.

### Browsing by series, contributor or tag

Entities are library-wide, not folder-scoped: one series held across two
folders is one entity with one id, and its shelf lists every folder's
volumes (ADR-0019).

`GET /v1/entities/{kind}` lists entities, where `kind`
is `series`, `contributors` or `tags`. `book_count` counts active books
only, so a name whose books are missing reads as empty rather than
leading to a blank page. Paging resumes after `next_after` rather than
at an offset, because an offset would skip or repeat entries as books
are added underneath it. A series may carry a reader's own name for it
(ADR-0020), so an entity also reports `scanned_name` and `name_source`;
listings page on the name the caller sees.

`GET /v1/entities/{kind}/{entity}/books` lists one
entity's books, from every folder. A series comes back in reading order, with books that
have no position last: an unplaced book is an unanswered question, not
book zero.

### Correcting series

Series metadata comes from the folder first, but a reader can state a
claim over it. There are two writable layers:

- `personal`: the default, visible only to the caller.
- `shared`: visible to everyone without a personal claim, and allowed
  only to tokens that also have `admin`.

The write routes need `library-manage`. Reading the catalog, including
the layers below, still needs `library-read`; the two scopes are
separate.

To show an editor what it is changing, read all layers:

```json
GET /v1/books/{id}/series
```

```json
{
  "book_id": "…",
  "source": "personal",
  "series": [{"id": "…", "name": "Foundation", "position": 2, "source": "personal"}],
  "folder": [{"id": "…", "name": "Sci-Fi", "source": "folder"}],
  "shared": null,
  "personal": [{"id": "…", "name": "Foundation", "position": 2, "source": "personal"}]
}
```

`series` is the effective answer, the same list every book payload
returns. `folder` is what the last reconcile pass saw. `shared` and
`personal` are `null` when that layer has no claim, and arrays when it
does. An empty array is meaningful: it claims "this book is in no
series". That is different from `null`, and it is how a client knows
whether a reset button has anything to clear.

Every catalog book also has `series_source`, the layer that supplied its
effective series list. It is present even when `series` is `[]`, so an
explicit empty personal or shared claim cannot look like the folder
layer. `series_claim_updated_at` is present only when that winning layer
is a claim; clients use it to order claim adoption without comparing
their clocks to the server's. The layer endpoint similarly returns
`shared_updated_at` and `personal_updated_at` for the most recent layer
mutation, including a deletion represented by `null`.

Set a claim by replacing the whole layer:

```json
PUT /v1/books/{id}/series
{
  "client_ts": "2026-08-17T12:00:00Z",
  "series": [
    {"name": "Foundation", "position": 2}
  ]
}
```

Each item names exactly one of `series_id` or `name`. A `series_id`
must already exist. A new `name` creates or reuses a series by the same
normalized-name folding the scanner uses. `position` is optional, but
if sent it must be a finite number.

`client_ts` is optional, but sync clients should generate it
deterministically for a local edit and reuse it on every retry. It is an
idempotency key, not a revision: a reused key with a different claim is
`409`, while the identical retry returns `"outcome": "duplicate"`.
`updated_at` is assigned by the server when it accepts a mutation and is
the revision returned to clients. Send that value as `if_updated_at` on a
later mutation; a different current revision returns `"outcome":
"stale"` without changing the claim. Omit it only when no claim revision
was observed. A successful write returns `"outcome": "applied"` plus
the current layers.

Revisions are millisecond-precise, and a precondition is compared at that
precision. A client may therefore keep one as milliseconds since the
epoch (which is all an integer column holds) and quote it back without
losing the match.

Leaving `series` out, or sending `"series": []`, is a claim that the
book is in no series. It is not a reset. To drop the claim and fall
back to the layer beneath, delete it:

```json
DELETE /v1/books/{id}/series
```

Pass the idempotency key as `?client_ts=2026-08-17T12:00:01Z` and the
last observed server revision as `if_updated_at`. Reuse the key exactly
when retrying. The server retains delete tombstones, so an old PUT cannot
revive a deleted claim without matching the tombstone revision.

Add `?scope=shared`, or send `"scope": "shared"` on `PUT`, only for the
shared layer. A non-admin token gets `403` even if it has
`library-manage`.

Drag-reordering a series is a bulk renumbering:

```json
PUT /v1/entities/series/{series}/order
{
  "order": [
    {"book_id": "…", "position": 1},
    {"book_id": "…", "position": 2}
  ]
}
```

It returns `204 No Content`. The order must be non-empty, may contain
at most 1000 books, and may not name the same book twice. The operation
is idempotent and preserves each book's other series memberships, so
renumbering a trilogy does not drop a volume from an omnibus. Only
`kind=series` is accepted; trying to reorder contributors or tags is
`404`.

### Renaming a series

A claim says which series a book is in; it cannot say what that series
is called. Renaming is a layer of its own, in the same two scopes
(ADR-0020):

```json
PUT /v1/entities/series/{series}/name
{"name": "Метро", "scope": "personal"}
```

It answers with the entity as it now reads: `name` is what this reader
sees, `scanned_name` is what the last scan called it, and `name_source`
is the layer `name` came from: `folder`, `shared` or `personal`. Those
last two are what a client needs to show a rename as a rename and to
offer a revert:

```
DELETE /v1/entities/series/{series}/name?scope=personal
```

The rename never touches the name a scan observed, and that name stays
the one a folder pass matches against. A renamed series therefore keeps
absorbing a folder that goes on calling it by its old name, and a
rescan does not undo the rename. Only `kind=series` can be renamed; a
tag or a contributor is what the scan said it was.

A name that already belongs to another series in the caller's view is a
`409`. Giving two shelves one name would be a merge, which is a
different request (see below).

### Merging and splitting a series

A rename changes what a shelf is called. Merging and splitting change
which shelf a book is on, so they are admin work and everybody sees the
result (ADR-0021). Both need `library-manage` **and** `admin`; there is
no personal form, because a reader who wants their own arrangement
already has the personal claim layer.

Fold the shelf in the path into the one in the body:

```json
POST /v1/entities/series/{absorbed}/merge
{"into": "{survivor}"}
```

It answers with the survivor. Memberships and claims naming the
absorbed series follow it, a book that was on both shelves keeps the
survivor's position, and **nothing is renumbered**; two shelves that
each held a volume 1 still do. Reading state is untouched: a series
never appears in the op log, in a session or in a position.

Send one folder's books to a shelf of their own:

```json
POST /v1/entities/series/{series}/split
{"folder_id": "…", "name": "Essays (Montaigne)"}
```

This undoes the automatic fold that put two folders' identically named
series together (ADR-0019). Splitting a shelf whose books all came from
one folder is a rename, and is refused as one; splitting a single
folder's shelf in two (an omnibus directory holding two series) is a
per-book decision, so use a shared claim.

Neither is a plain database edit, because the name on disk is what a
folder pass resolves against: a shelf rearranged only in the database is
rearranged back by the next scan. Both therefore leave a **binding**
behind, recording that an observed name now means a given series, and
the resolver reads it first. A merge binds everywhere; a split binds
only in the folder that left.

```
GET    /v1/entities/series/{series}/bindings
DELETE /v1/entities/series/{series}/bindings/{binding}
```

The listing is what a client shows to offer an undo: each entry carries
the absorbed `name`, a `folder_id` that is `null` when the binding
applies to every folder, and when it was made. Deleting a binding moves
no book. The next pass over a folder that observes the freed name
resolves it to nothing, mints the series again and refills it from what
the folder says, so an unmerge restores what the disk holds, not what
readers claimed. A claim that named the absorbed series was repointed
by the merge and stays repointed.

### Syncing a book you downloaded from the catalog

Positions and sessions attach to a work, not to a catalog book, so a
reader that fetched a book from the catalog needs a `work_id` before it
can sync. Ask for one:

```json
POST /v1/books/{id}/resolve
{}
```

```json
{
  "book_id": "…",
  "work_id": "…",
  "confidence": "high",
  "created": true,
  "identifiers": [{"kind": "sha256", "value": "…"},
                  {"kind": "source", "value": "liseur-sync:…"}]
}
```

Send no identifiers of your own. The server reads them off the catalog,
which knows the file's digests and embedded ids even when you have only
browsed and not downloaded. It answers with the evidence it used, so you
can show a reader why two books were treated as one.

Call it again whenever you need the mapping. It is idempotent, returning
`200` and the same work instead of creating another one.

The mapping is yours alone. Two people reading one shared book get two
different `work_id`s, which is what stops one reader's position from
becoming the other's.

A `confidence: "low"` answer means the only thing that matched was the
title and author. Nothing was stored. Ask the reader whether it really
is the same book and repeat with `{"confirmed": true}` to accept it.

A `409` means the book's identifiers already point at more than one of
your works, and it lists them; nothing was changed. Repair it with `POST
/v1/works/merge` or `POST /v1/works/{id}/split`.

This route needs both `library-read` and `sync`, the only one that does:
it reads the catalog and writes your work graph. A catalog-only token
gets `403`, and so does a sync-only one.

#### Naming a whole shelf at once

One request per book is fine for a book the reader has just downloaded.
It is not fine for a device that has just signed in, which has a name
here for none of its books — and a book with no work can neither send a
position nor receive one, so nothing syncs until they all have names.

`POST /v1/books/resolve` does the same join for up to 500 books:

```json
POST /v1/books/resolve
{"book_ids": ["…", "…", "…"]}
```

```json
{"results": [
  {"book_id": "…", "work_id": "…", "confidence": "high", "created": true,
   "identifiers": [{"kind": "sha256", "value": "…"}]},
  {"book_id": "…", "error": "ambiguous", "works": ["…", "…"]},
  {"book_id": "…", "error": "not_found"}
]}
```

Results come back in the order you asked for them.

Each book is resolved on its own, so one book the server cannot place
settles nothing about the others: it takes its refusal in its own entry
and the rest of the batch stands. That is why the answer is `200` with
per-item results rather than a status code — refusing the batch would
throw away the four hundred and ninety-eight that worked.

`error` is the per-item spelling of what the single route answers with:
`not_found` for its `404`, and `ambiguous`, with the works, or
`conflict` for its two `409`s. `conflict` means the work graph moved
under the write; that book alone is worth sending again, since the next
attempt sees the graph that displaced it. The other two are settled
answers.

A doubtful match is *not* an error — it comes back with
`confidence: "low"` and nothing stored, exactly as it does one at a
time.

Over 500 ids the whole request is refused with `code: batch_too_large`
and the `limit` it will take, so cut the list down and send it again. An
empty `book_ids` is a `400`.

`confirmed` applies to every book in the batch. Send it only if you have
no reader to ask: accepting a title/author guess is a question about one
book, and the single-book route is where that answer belongs.

A server that predates this route answers `404` or `405`. Fall back to
`POST /v1/books/{id}/resolve` per book, and remember the answer rather
than probing on every run.

### Bootstrapping a fresh device

A device signing in to an existing account has to do three things before
its shelf looks right, and the order matters.

1. **Name everything.** Batch-resolve the catalog books as above.
   Anything the reader side-loaded resolves through `POST
   /v1/works/resolve` with identifiers you compute locally.

2. **Ask where each book stands.** Everything the account did before
   this device had a name for a book happened *behind* your cursor, so
   the delta feed will never mention it. `GET /v1/heads` answers for the
   whole account at once — the newest op per work — which is exactly the
   question a device with a freshly named library is asking. Do not
   advance your cursor from it: `snapshot_seq` belongs to the resync
   protocol, and a seed is not a pull.

   `/v1/heads` carries only the newest record per work, so if one comes
   back in a shape you cannot read, ask `GET /v1/works/{id}/positions`
   for that work alone rather than treating it as "nothing here": an
   older op behind it may still hold a position you can use.

3. **Sync normally.** From here `GET /v1/changes?since=…` is enough, and
   the cursor advances in the transaction that stores the page it
   covers.

Steps 1 and 2 are two requests for a whole library. Do them in one go
rather than a few books at a time: a reader who sees the shelf fill in
batches over several refreshes will refresh again, and every batch that
lands stamps its arrival on books that were read weeks ago.

## KOReader through OPDS

KOReader can browse the catalog with no plugin at all. Add an OPDS
catalog pointing at `https://<host>/opds/v1.2`, with the username
`token` and, as the password, a device token secret carrying `library-read`.

The account password will not work, and that is deliberate: a reader
keeps its catalog credential in plain text on the device, so it gets a
credential that can only read books and that can be revoked on its own.
Create one per device.

The root feed lists the folders that credential can read, then every
book in those folders, newest first; each folder links to an acquisition
feed of its own books, also newest first, and each book to its EPUB.
Feeds never expose positions, sessions or statistics, even if the same
token also carries `sync`. The one use of reading state is the shelves
described below, which only choose and order the caller's own books. Pair OPDS with
the kosync adapter to get downloads and position sync on a stock device.

KOReader's catalog sync (and the OPDS Plus plugin) works from the root
URL, which lists books only (every entry must carry a download link or
the client crashes): it takes the first book as the newest and
follows `next` until it reaches the book it downloaded last. Point it at
a folder URL instead to sync one folder. The client downloads at most
its "maximum sync size" per run (50 by default), so raise it, or sync
more than once, for the first pass over a large library.

The root header carries `http://opds-spec.org/facet` links to the folders,
to series, contributors and tags, and to the shelves under
`/opds/v1.2/shelves/`: `reading`, `want-to-read`, `paused`,
`did-not-finish`, `unread`, `last-read` and `alphabetical`.

A folder feed also carries a `search` link to an OpenSearch description,
and `http://opds-spec.org/facet` links to its series, contributors and tags.
A reader discovers them from the feed it already has; neither URL needs
configuring. The search template offers `searchTerms` and nothing else,
which is how reading state stays off this surface even for a token that
could ask about it elsewhere.

Browsing a series gives its books in reading order, with unplaced ones
last. Search results are unpaged and carry no `next` link: the best
matches are already there, and more of them is a better query rather
than another page.

A page holds 20 books, fewer than the native catalog's 50. Embedded
catalog clients parse a feed while it streams and hold every entry they
keep in RAM, so a page is sized for a device with a few hundred
kilobytes free rather than for a browser. Each entry carries its authors
as `author/name` and a summary cut to 400 bytes, and the two cover links
point at the thumbnail and icon variants rather than the page-sized
image. Readers page through the rest with `next`.

Each 1.2 feed carries a `rel="alternate"` link of type
`application/opds+json` to the same feed in OPDS 2.0.

## OPDS 2.0

The same catalog is served as OPDS 2.0 JSON (`application/opds+json`)
under `https://<host>/opds/v2`, with the same credential and the same
rules as 1.2 ([ADR-0065](adr/0065-opds-2.md)). A request without a valid
credential gets a 401 with `WWW-Authenticate: Basic` and, as the body, an
Authentication for OPDS document (`application/opds-authentication+json`)
of type `http://opds-spec.org/auth/basic`.

The root is a navigation feed: `navigation` links to each granted folder,
the same shelves under `/opds/v2/shelves/`, and the series, contributors
and tags lists under `/opds/v2/entities/`. A "Newest" group follows with
the first page of books; its `self` link, `/opds/v2/new`, is the full
newest-first listing with `next` links. Point a client that syncs by
walking `next` at `/opds/v2/new`, because the root's group is one page.

A folder feed lists its books newest first and carries a templated search
link, `/opds/v2/folders/{folder}/search{?query}`. Entity lists put each
entry's book count in `properties.numberOfItems`.

Each publication carries `metadata` with `@type`
`http://schema.org/Book`, an `identifier` (`urn:isbn:`, `urn:uuid:`, or
`urn:liseur:book:{id}` when the book has neither), title, subtitle,
language, publisher, `published`, `modified`, a description cut to 400
bytes, contributors by role (`author`, `translator`, `editor`,
`illustrator`, otherwise `contributor`) each linking to their book list,
tags as `subject`, and `belongsTo.series` with the `position`. Its
`links` start with the EPUB acquisition. When the caller can play a
linked audiobook, a second acquisition of type `audio/mp4` points at
`/opds/v2/books/{id}/audiobook`, which serves the `.m4b` with ranges and a
strong `ETag`. That needs a grant on the audiobook's folder as well as the
book's. `images` lists the thumbnail first and the full cover second.

Pages hold 20 items, `metadata.itemsPerPage` says so, and an empty page
still writes its collection as `[]`.

## KOReader without a liseur-sync plugin

Stock KOReader devices can join through the kosync adapter instead of
this API: the user generates a pairing code in the web UI or with
`liseur-sync admin pairing-code`, then sets kosync's server to
`https://<host>/adapter/kosync`, username to a device name, password to
the pairing code. The client hashes that password itself — KOReader
sends `md5(password)` to `users/create` and reuses it as `x-auth-key` —
so the code is typed in once and never transmitted. Signing up a device
name that is already paired answers `402`, kosync's "user exists",
whether the key matches or not, and leaves the code unspent; an unknown,
used or expired code is `403`. Their positions
land in the same per-user op log with
`origin: "kosync"`, so a native client sees them through `/v1/changes`
like any other device; the xpointer rides in `foreign_pos` and
round-trips verbatim to kosync pulls. When the newest position came
from a Liseur reader instead, a pull answers with an xpointer for the
same word if that position quotes its passage (`liseurAnchor: 1`) and
was written against the very file the device names: one catalog book
behind the fingerprint, in a folder the account is granted. Otherwise
it answers with the percentage, as before
([ADR-0059](adr/0059-deriving-a-position-across-protocols.md)).

## CrossPoint

CrossPoint Reader (the Xteink X3 and X4 firmware) uses both surfaces
above with no plugin: OPDS for the catalog and the kosync adapter for
positions.

For the catalog, add an entry under OPDS Browser → OPDS Servers with
the OPDS Server URL `https://<host>/opds/v1.2`, the username `token` and
a `library-read` token secret as the password. CrossPoint reports every
refusal other than a bad login as "Failed to parse feed", so a revoked
token or a folder the account is no longer granted looks like a broken
feed; the server logs each refused OPDS request at WARN with its status
and token id.

For positions, open Settings → CrossPoint Sync and set Sync Server URL
to `https://<host>/adapter/kosync`, Server Type to KoSync, Document
Matching to Binary, Username to a new device name and Password to a
pairing code, then press Sign Up on the reader. Binary is KOReader's
partial MD5, which is what the adapter and the catalog key on; the
default, Filename, names a book by its path on the reader and can never
be matched to one here. "Username is already registered" is the `402`
above: that device name is paired already.

Positions travel at paragraph precision, not just as a percentage, in
both directions. CrossPoint sends a KOReader xpointer, which a Liseur
reader receives as an exact locator for the same passage (see
[Pulling](#pulling)), and a pull from CrossPoint gets an xpointer back
for a position a Liseur reader wrote. Both need the reader to hold the
very file the catalog serves, so download books to it through OPDS. A
copy converted or rewritten on the way (including CrossPoint File
Transfer's Optimize EPUB or Calibre's send-to-device) has another
fingerprint, so its positions land on a pending work
of their own: they sync with other CrossPoint and KOReader devices
holding the same copy, and never reach a Liseur reader. Clippings
and CrossPoint's layout hints in `position` are not synced. A derived XPath
also falls back to the percentage when formatting whitespace would give
CrossPoint and KOReader different text-node indexes.

### Measured reading statistics

CrossPoint firmware with the `reader.session` plugin event can report counted
reading time without a firmware change. Position sync alone supplies only
coarse estimates. Confirm that your firmware supports this event before
activating measured statistics; older firmware with only `reader.exit` cannot
send these sessions.

On the server's Devices page, open **CrossPoint reading statistics**, enter the
slot's existing KoSync pairing password, and download its configured plugin.
Use the original password/code entered on the X3, not the account password or
a fresh pairing code. Copy the ZIP's `liseur-stats` directory into `/plugins`
on the SD card. Enable Settings → Connectivity → Plugins, refresh or restart
plugins, then close and reopen the book for a fresh session. Keep normal
CrossPoint Sync enabled, using Binary matching and the original EPUB.

Downloading activates measured statistics for that slot. Its older estimates
stay; progress uploads received after activation no longer produce estimates.
Queued sessions that started before activation are acknowledged without
counting. Re-downloading keeps the original activation time. Disabling the
plugin or losing connectivity does not restore inference, so install it when
you activate. The ZIP and `config.json` contain a password-equivalent device
credential: keep them private. Revoking the slot revokes both uploads.

The plugin subscribes only to `reader.session`, with `connect: true`, and posts
to `POST /adapter/kosync/sessions` using the existing `x-auth-user` and
`x-auth-key` headers. Its numeric fields are strings from the firmware. The
request and response are specified in [OpenAPI](openapi.yaml). Event IDs are
stable across retries: an identical payload is acknowledged once, while a
changed payload returns `409`. The extension stores native sessions, so the
usual statistics, rollups and measured pace include them without another
statistics pipeline.

Only successful ordinary forward turns count: each dwell contributes between
2 seconds and 30 minutes, and a summary needs at least 10 counted seconds.
Backward turns, chapter skips and failed turns do not count. The duration is
counted reading time; it does not claim to measure all time spent looking at
the device. `end_time` is compact active time, not the last interaction time.
The server stores `event.ts` as the session end, so the account-local emission
day receives its counted duration even when there were idle gaps.

Events queue offline and upload when connected. At sleep, firmware may connect
using saved Wi-Fi if the battery is at least 20%, within its connection
deadline. The per-plugin outbox is only 4KB and may be dropped wholesale when
full; delivery is best effort during extended offline reading. No historical
reading is invented to fill missing events.

## Assistants over MCP

When an administrator has enabled it (see
[deployment.md](deployment.md#assistants-chatgpt-and-other-mcp-clients)),
`/mcp` serves the Model Context Protocol over streamable HTTP to
assistants a reader connects. It is separate from the rest of this API:
`/mcp` accepts only an assistant token, and no `/v1` route accepts one.
A device token never works there, so build an MCP client the OAuth way.

Discovery follows the MCP authorization specification. An unauthenticated
request to `/mcp` answers `401` with

```
WWW-Authenticate: Bearer resource_metadata="https://books.example.com/.well-known/oauth-protected-resource/mcp"
```

That document names the authorization server, whose metadata is at
`/.well-known/oauth-authorization-server`. From there:

1. Get a client ID. Publish a Client ID Metadata Document at an HTTPS
   URL with `none` as a token authentication method and ask the administrator
   to allow that URL, or ask them to
   register the client by hand. Dynamic client registration is not
   offered.
2. Send the reader's browser to the `authorization_endpoint` with
   `response_type=code`, your `client_id` and exact `redirect_uri`, a
   PKCE `code_challenge` with `code_challenge_method=S256`, a `state`,
   `resource=<public_url>/mcp`, and the `scope` you want. The reader
   may grant fewer scopes than you asked for.
3. On the redirect, check that `iss` equals the issuer from the
   metadata and that `state` is yours, then exchange the code at
   `/oauth/token` within 60 seconds. The body is form-encoded; a public
   client sends `client_id`, a confidential one authenticates with HTTP
   Basic.
4. Call `/mcp` with `Authorization: Bearer <access_token>`. When it
   expires, refresh at `/oauth/token`. Each refresh returns a new
   refresh token and spends the old one; presenting a spent one
   revokes the whole connection, so store the new one before using it.

| Scope | Tools |
| --- | --- |
| `mcp:library` | `search_library`, `get_book`, `list_series`, `list_library`, `audit_library`, `inspect_covers` |
| `mcp:reading` | `get_reading_status`, `list_currently_reading`, `list_annotations` |
| `mcp:insights` | `get_stats_summary`, `get_work_stats`, `get_reading_calendar` |
| `mcp:vocabulary` | `list_vocabulary` |
| `mcp:text` | `list_chapters`, `book_outline`, `read_chapter`, `read_at`, `search_text`, `find_mentions` |
| `mcp:library-write` | `edit_books`, `set_book_cover`, `edit_series` (also requires `mcp:library`) |
| `mcp:external` | `lookup_metadata` and URL downloads in `set_book_cover` (also requires `mcp:library`) |
| `mcp:audiobookshelf` | `search_audiobooks`, `link_audiobook` (requires `mcp:library` and the configured listening account) |
| `mcp:vocabulary-write` | `edit_vocabulary` (also requires `mcp:vocabulary`) |
| `mcp:reading-write` | `edit_reading`, `edit_annotation` (also requires `mcp:reading`) |
| `mcp:shared-write` | `edit_shared_series` (also requires `mcp:library` and administrator status) |

Editing permissions start unchecked. A refresh never adds them. Reconnect
to request new permissions. To preview, omit `confirm`. Show the returned
`before` and `after` to the reader. On approval repeat the arguments with
the returned `confirm`. A changed proposal or observed state requires a
new preview. The assistant client is responsible for obtaining approval.

With Audiobookshelf enabled, use `search_audiobooks` with a `query`
to find up to 25 unlinked recordings. Pass an `item_id` and the library
EPUB’s `book_id` to `link_audiobook`. Check the recording and edition
before approving progress sync. Generate or upload a transcript on the
book page to start syncing. An existing link must be managed there.

`edit_vocabulary` uses the pair `language`, `normalized` from
`list_vocabulary`. Choose `add` with a display `word`, `edit` to change
the spelling, definition, translation language or notes, or `delete`
to remove the word and its reviews. Text edits preserve saved examples
and review schedules. Adding a deleted word starts a new generation.

`edit_reading` takes a `work_id` or, with library access, a `book_id`.
Set `field` to `status`, `rating` or `review`. A status `value` of `reading`,
`paused`, `finished`, `did_not_finish`, `want_to_read` or `automatic` leaves
the position intact. Ratings use 2–10 half-stars and reviews take up to
8192 bytes. Pass null to clear a rating or review. With reading editing
enabled, `get_reading_status` by work ID also returns both fields.

For `edit_annotation`, use the work ID and `action` of `create`, `edit` or
`delete`. Create a note with `kind: "note"` and a `body`. Highlights and
bookmarks require a locator from the reader. Edit and delete take the
`annotation_id` from `list_annotations`. Omitted fields stay unchanged.

`edit_books` accepts up to 25 books in a single transaction. Include each
work once. The server links unopened books only on apply, using the
native resolver. A conflicting or title-only match stops the batch.

```json
{"edits":[{"book_id":"…","fields":{"author":"Ada Lovelace","collections":"Summer\nHistory","subtitle":null}}]}
```

Fields use the [private metadata](#private-metadata-and-cover-overrides)
format. Use null to return to the catalog value. A successful edit
returns an `undo_id`. Send that instead of `edits` to preview a reversal,
then confirm as usual. Another write to an affected field blocks undo.
The server keeps up to 32 receipts per connection in memory for up to 30
minutes. It drops the oldest receipt at 128 across all connections.
Only the connection that made the edit can use its receipt.

With library editing enabled, book details, browsing and audits reflect
private metadata. Filter `list_library` by `query` (displayed title,
subtitle, author or ISBN), `tag`, `genre` or `collection`. The catalog
search index still uses the original metadata.

Use `lookup_metadata` for one reader-approved ISBN or title, optionally
with an author for title searches. Check the [Open Library](https://openlibrary.org/dev/docs/api/search)
edition matches before copying fields into `edit_books`. Avoid bulk searches.

`inspect_covers` pages eight books at a time. It flags missing covers and
images shorter than 600 pixels on their longest edge by default. Pass
`book_id` for one book with a thumbnail. To replace a private cover, call
`set_book_cover` with that ID and one of `url`, `image_base64` (up to 60000
characters) or `reset: true` to restore the catalog image. Check the
preview thumbnail before confirming. The server fetches a URL again on
confirmation and compares the rendered image digest.

`edit_series` changes the personal layer. Use `action: "set"` with a
`book_id` and the complete `series` array. Each entry takes a name or
series_id and an optional position. An empty array removes the book
from every series. Use `reset` to inherit again. With a `series_id`,
`rename` takes a new name, `reset_name` removes the rename and `reorder`
takes an array called `order` containing book_id and position pairs.
`edit_shared_series` changes the shared layer and also supports `merge`
into another series by ID and `split` by folder_id into a new name.
These two operations affect the whole library and cannot be undone by
resetting a personal claim.

`list_library` pages active books across granted folders, newest first.
Repeat the same filters with `cursor` set to `next_cursor` until it is
absent, even after an empty page. Each call scans at most 100 books.
Filter by language, publication year, format, a missing metadata field
or exact status (requires `mcp:reading`). An unopened book is
`ready_to_read`. `audit_library` checks the same catalog for identical
files by digest, possible alternate editions by title and author, and
series numbering issues. Gaps assume whole volumes starting at one.
Review suggestions before acting. Restart pagination after edits.

`tools/list` returns only the tools the connection's scopes allow, and
each tool returns `structuredContent` alongside its text. Highlights in `mcp:reading` and example sentences in
`mcp:vocabulary` may contain book excerpts independently of `mcp:text`.

`get_reading_calendar` returns a decimal-string `stats_revision`; combine
calendar chunks only when their revisions and timezones match.

The text tools read the same EPUB the reader has. `read_at` takes the
reader's own place (`at: "current"` or `"furthest"`, which also needs
`mcp:reading`), a `progression`, or an `annotation_id`, and reports in
`located_by` whether it found the exact paragraph or estimated from a
fraction. `find_mentions` takes a name and its other forms together,
matches whole words ignoring case and accents, and with
`up_to_current` limits that search to the saved position, which can be
an estimate. The text scope lets the assistant request passages from any
part of the granted book. Book text is returned with a notice identifying
it as quoted material, and is limited per call
and per connection per hour; past the hourly limit a text tool returns
an error until the window moves on.
Chapter titles count against the text allowance. A chapter listing may
omit titles that do not fit and reports `titles_truncated` when it does.
An outline reports `openings_truncated` when the allowance shortens or
omits chapter openings.

Each POST carries one JSON-RPC message; batches are refused. Requests
that send an `Origin` must match the server's public URL. A connection
may make 120 requests a minute.

## Errors and limits

- Every error is `{"error": "reason"}` with a 4xx; a 5xx is a server
  bug, report it. A refusal a client can recover from also carries a
  machine-readable `code`, currently only `unknown_work` (see
  [Pushing](#pushing)).
- Batch limits: 500 ops, 1000 sessions, 500 books per batch resolve, 1
  MiB body, 16 KiB per `locator`.
- Settings limits: 256 keys per device, 128 bytes per key, 4 KiB per
  value; the device cap is a `409`.
- Auth endpoints are rate-limited per
  IP (429 + `Retry-After`).
- Credential traffic requires HTTPS; on
  plain HTTP the server answers 403 unless the instance explicitly sets
  `insecure_http`.

## Private ratings and reviews

A library sync can read `GET /v1/evaluations` once. The response maps work IDs to field write IDs, for example `{"heads":{"work-id":{"rating":"write-id"}}}`. A cleared field keeps its write ID. Fetch the work evaluation when a field differs from the last applied write, and send pending local edits even if the heads match.

`GET /v1/works/{id}/evaluation` returns `fields`, with at most one
`rating` and one `review`. Each carries `field`, `value`, `write_id` and
server `updated_at`. Both routes require the `sync` scope and expose only
the authenticated account’s data. Catalog and OPDS responses never include
these fields.

Set a field with `POST /v1/works/{id}/evaluation`, for example:

```json
{"write_id":"device-work-rating-revision","writer_id":"installation-id","revision":42,"field":"rating","value":9}
```

Ratings use integer half-star units from 2 to 10 (1 to 5 stars). A review
is nonblank UTF-8 text of at most 8192 bytes, without NUL. Send `null` to
remove either field; a missing field leaves the other unchanged. Reviews
are plain text. Nothing publishes them or prompts on completion.

Generate an ID from stored writer, work, field and local revision, persist
the exact request before sending, and replay it until acknowledged. A new ID
from a different writer wins in server receipt order for that field; a
duplicate never rewrites a later edit. Set `writer_id` to a stable
installation identity (nonblank, at most 64 bytes, without NUL), independent
of its authentication token. Exclude that identity from device backups and
transfers so restored devices author new writes in separate namespaces; keep
pending requests unchanged. Persist a positive `revision` (at most
9007199254740991) that increases across every local edit, including all
copies and retained entries. A request whose revision is below an accepted
revision for the same writer, work and field is acknowledged without
changing the field. Receipts follow work merges, so this also covers an
older request first arriving after a merge. Changed content or provenance
under an accepted ID returns 409. Identical retries remain idempotent when
reconnecting with a different device token for the same account. Receipts
keep fingerprints, writer IDs, fields and revisions; removed review bodies
are not retained. Pull after settling retries. Keep newer unsent local edits
until they have been delivered, then adopt the current server fields. Empty
`fields` means no choice has ever been recorded, while a null value is a
removal that offline clients must retain.

Evaluations belong to a work, survive catalog file removal, and follow a
work merge. A merge excludes any head superseded by a higher revision from
the same writer in either work's receipts, then chooses the remaining head
by server receipt time. If every head for a field is superseded, the merge
returns 409 without changing either work: save a fresh choice for that
field before retrying. An explicit work deletion removes evaluations and
their receipts. They have no effect on positions, sessions or reading status.

## Private metadata and cover overrides

`GET /v1/works/{id}/metadata` returns the account’s private metadata
for a work, plus whether it has chosen a cover:

```json
{
  "fields": [
    {"field": "title", "value": "Dune", "write_id": "…", "updated_at": "…"}
  ],
  "cover": {"sha256": "…", "updated_at": "…"}
}
```

Overrides are private to the account and never change the shared catalog
row. `fields` has at most one entry per field and never a removed one.
`cover` is absent when no cover choice was ever recorded, and carries
`"sha256": null` for the tombstone a delete leaves behind — that is a
different answer from "never chose", and a client that has it should stop
asking. Both routes require the `sync` scope, and a work the account does
not have is a 404.

Set a field with `POST /v1/works/{id}/metadata`, in the same shape as an
evaluation:

```json
{"write_id":"device-work-title-revision","writer_id":"installation-id","revision":42,"field":"title","value":"Dune"}
```

Text is UTF-8 without NUL. The limit for `title`, `author`, `subtitle`,
`publisher`, `published_date`, `language` and `isbn` is 512 bytes. For
`description`, `tags`, `genres` and `collections` it is 16384 bytes.
Separate multiple tags, genres, collections and languages with newlines.
`null` clears the field but keeps its change marker in `heads`.
An empty string is kept. The write-id, `writer_id`, `revision`, superseding and
idempotency rules are exactly the ones above for ratings and reviews:
replay a persisted request until acknowledged, let a newer revision from
the same writer win, and expect 409 for a reused ID with different content.
An identical retry is always safe, after a merge too.

Choose a cover with `PUT /v1/works/{id}/cover`, sending the image as the raw
request body (not multipart). The server re-encodes it as a JPEG at `full`
size and answers `{"status":"applied","sha256":"…","updated_at":"…"}`. An
empty body or an image it cannot decode is a 400, and a body over 16 MiB is
a 413. `GET /v1/works/{id}/cover` returns that JPEG with
`Content-Type: image/jpeg` and an `ETag` of its digest, so a client that
sends `If-None-Match` gets a 304; `?size=` accepts `full` (the default),
`thumbnail` and `icon`, derived on demand from the stored image. A work
with no chosen cover answers 404 — show `/v1/books/{id}/cover` instead, and
that is exactly what the tombstone tells you to keep doing after a delete.
`DELETE /v1/works/{id}/cover` removes the image and answers
`{"status":"deleted","updated_at":"…"}`; the choice itself is kept.

Overrides follow the work: they survive the catalog file’s removal and
move to the survivor on a merge. The cover is the survivor’s when both
works had one; otherwise the source’s moves over, tombstone included. A
merge whose eligible heads are all superseded returns 409 without changing
either work, as an evaluation merge does.

Use `GET /v1/metadata` to check personal metadata before fetching individual works. Its `heads` object maps work IDs to field names and opaque change markers, including clears. Compare markers for equality only.

Before a catalog walk, request `GET /v1/catalog/changes` with the last saved `cursor`. If `full` is true, walk the visible folders before saving the returned cursor. Otherwise apply the changed book cards and explicit removed IDs, then save the cursor with those updates.

## Spotify audiobook switching

Both methods on `/v1/books/{id}/spotify` require `library-read` and
`sync`. Connect and pair on the web. GET returns cached status, or 404
when unavailable. POST JSON with `{"action":"resume"}` to play the later
position or `resume-reading` to force the EPUB estimate. If `played` is
false, offer `target.url` and display `target.name` and `target.offset_ms`.
Only open HTTPS links on open.spotify.com.

Use `check` to fetch a proposal without moving reading. Show `reading`
(0–1) alongside `listening`. Send `align` with that exact `reading` and
`checked` value to confirm, optionally with `chapter` (ID) and `offset_ms`.
A new correction at the same reading fraction replaces the old one.
Use `delete` with the zero-based anchor index or `reset`, both with
`checked`. Refresh on 409. Use `sync` for an explicit forward import.
On reader open, `refresh` checks for forward listening movement before
the normal position pull, so an unchanged Spotify bookmark does not undo
an EPUB rewind. Use `import` with the displayed `checked` and `reading`
only after explicitly choosing to move back. Positions arrive via the
ordinary changes feed. See [Spotify API limits](adr/0070-spotify-audiobooks.md).

## Narration jobs

Enable incoming jobs in Administration → Audiobooks → Advanced and mint a dedicated
token. The scripts use `LISEUR_SYNC_URL` and `LISEUR_SYNC_TOKEN`. Use a
`narrate` token for scripts. Each token sees only its own jobs.

A Sync worker uses `narrate-generate` for generation and its job controls.
Send a unique 32-character lowercase hexadecimal `Idempotency-Key` with
each upload. Recover an uncertain submission with
`GET /v1/narrate/requests/{request}`. The snapshot includes the
job ID, request ID, input digest, state and progress. Renew authorization
every 20 seconds via `POST /v1/narrate/jobs/{id}/lease`. After 60 seconds
without renewal the worker pauses. Renewal resumes a lease pause.
Download the result, verify `X-Content-SHA256` and save it before deleting
the job. An expired or deleted result returns 410.
