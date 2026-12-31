# Deploying liseur-sync

## CrossPoint measured statistics

ADR-0060 adds a nullable activation cutoff to kosync slots and durable event
receipts. Upgrading alone leaves existing credentials, positions, sessions
and inference unchanged. Downloading a configured plugin from Devices opts
one slot into measured statistics permanently. Install it on firmware with
`reader.session` support and reopen the book immediately afterward: progress
received after activation no longer produces estimates, even if the plugin
is absent. Older estimates remain. See [integration setup](integrating.md#measured-reading-statistics).

## Upgrading furthest-position retention

ADR-0051 adds an index over position ownership and progression (migration 17
on SQLite, 16 on PostgreSQL). It does not rewrite or delete reading state.
The server now retains each work/edition/origin-alias group's original
furthest operation alongside the device heads and daily snapshots.
Those extra records survive the configured operation-retention window so
clients can recover a farther place after rereading an earlier chapter.
Deleting a work still deletes its entire reading graph.

Existing libraries recover the greatest positions still stored when the
new server starts. Positions compacted by an older version cannot be
recreated. Deploy server support before expecting updated clients to
recover a server-wide furthest position after reinstalling.

## Install script

`scripts/install.sh` sets up Docker Compose (SQLite or bundled
PostgreSQL) in `~/.local/share/liseur-sync`. It asks for a books folder,
how the server will be reached, and whether to enable narration.
It starts Sync, waits for `/healthz`, creates the
first account as an administrator, and adds the books folder to that
account's library.

```
curl -fsSL https://raw.githubusercontent.com/chmouel/liseur-sync/main/scripts/install.sh | bash
```

Its choices go in `compose.override.yaml` next to `compose.yaml`, which
Compose merges on every command run from that directory:

- The books folder is mounted at its original path in Sync, read-only
  unless you allowed uploads, and becomes
  `LISEUR_FOLDER_ROOTS`. Allowing uploads only makes the mount writable:
  tick **Accepts uploads** on the folder in the admin settings as well.
- **Local access** publishes the port on all interfaces and sets
  `LISEUR_INSECURE_HTTP=true`, so logging in over `http://` works on a
  home network. **Proxy access** publishes on `127.0.0.1` only and
  trusts `X-Forwarded-Proto` from the Compose subnet; see [TLS](#tls).
- Declining narration sets `LISEUR_NARRATE_ENABLED=false` in the override.
  Re-run the installer interactively to change that choice.

Re-running keeps `.env` and the books folder from the last run.
Refresh older Compose files interactively before an unattended upgrade.

Non-interactive: `--yes --db=sqlite|postgres --port=N --books=PATH
--access=local|proxy --no-narrate --install-dir=PATH`. In that mode
no account is created; sign up at `/ui/` and add the folder there.
`LISEUR_VERSION` picks the image tag (default `latest`), `LISEUR_REF`
the git ref `compose.yaml` comes from (default `main`), and
`LISEUR_COMPOSE_URL` overrides that URL outright. The rest of this
document applies however the server was installed.

## Postures

One static binary, one config file, one database, one cache
directory, and one or more folders that already hold books. Three supported
database setups are covered by `compose.yaml`:

| Posture | Command | Notes |
|---|---|---|
| SQLite (default) | `docker compose --profile sqlite up -d` | Database and cache share the persistent app volume |
| Bundled Postgres | `docker compose --profile postgres up -d` | Set `POSTGRES_PASSWORD` in `.env`; the cache remains local |
| External Postgres | `docker compose --profile external up -d` | Set `LISEUR_DATABASE_URL` in `.env`; the database and role must exist, with DDL rights |

Or run the binary directly: `liseur-sync serve -config
liseur-sync.toml`. Setting `LISEUR_CONFIG` instead is equivalent
when `-config` is omitted, which is more convenient for
compose/systemd units that only want to inject an environment
variable.

`[content].cache_dir` defaults to `./cache`. Keep it outside watched
folders. Alongside rendered covers, it stores shared multilingual
EPUBs and their translation queues in `translations/`. Deleting that
directory loses the translations. The original books stay in their
registered folders.

## TLS

Terminate TLS at a reverse proxy. The app publishes on localhost only.
Add your proxy's addresses to `trusted_proxies` so the app can see the
real scheme; without that it refuses credential traffic as insecure.
That includes the whole `/ui` surface, not just the login form, and the
session cookie is issued with `Secure` unless `insecure_http` is set.
The same trust powers the per-IP rate limits: behind a trusted proxy
they key on the `X-Forwarded-For` client rather than the proxy's own
address, so one visitor probing the login cannot exhaust everyone
else's budget. A forwarded header from any other peer is ignored.

Caddy example:

```
reader.example.com {
    reverse_proxy 127.0.0.1:8585
}
```

### Serving below a path prefix

The UI can be served below a stripped prefix, but OPDS acquisition and
cover links are rooted at `/opds/v1.2` and `/opds/v2`. If a reverse proxy exposes the
server below `/sync` with a path-stripping rule, also route the emitted
`/opds*` links without stripping that prefix:

```caddy
reader.example.com {
    redir /sync /sync/

    handle /opds* {
        reverse_proxy 127.0.0.1:8585
    }

    handle /adapter/kosync* {
        reverse_proxy 127.0.0.1:8585
    }

    handle_path /sync* {
        reverse_proxy 127.0.0.1:8585
    }
}
```

Use `handle`, rather than `handle_path`, for `/opds*`: liseur-sync
expects the upstream request to retain `/opds/v1.2` or `/opds/v2`. The root OPDS route
is protected by liseur-sync's own HTTP Basic authentication, just like
the prefixed route.

The `/adapter/kosync*` block is there for the same reason: kosync clients
and the CrossPoint statistics plugin (see [crosspoint.md](crosspoint.md))
post to root `/adapter/kosync`, not under the UI prefix, so that path has
to reach the upstream unstripped even when the reader is served below
`/sync`. Without it the plugin's uploads and a device's progress sync get
the proxy's 404.

nginx example: the koplugin capability URLs and audiobook stream ticket
URLs carry bearer credentials in the path. The app redacts them from its
own logs; do the same at the proxy:

```nginx
map $uri $redacted_uri {
    ~^/adapter/koplugin/(?<cap>[^/]+)(?<rest>/.*)$                      /adapter/koplugin/[redacted]$rest;
    ~^(?<prefix>.*/v1/books/[^/]+/audio/stream/)[^/]+(?<rest>/.*)?$    ${prefix}[REDACTED]$rest;
    default                                                             $uri;
}
log_format redacted '$remote_addr - $remote_user [$time_local] '
                    '"$request_method $redacted_uri $server_protocol" $status';
access_log /var/log/nginx/liseur-sync.log redacted;

location / {
    proxy_pass http://127.0.0.1:8585;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

An nginx prefix deployment needs the same two carve-outs: a
`location /adapter/kosync` and a `location /opds` proxied to the
upstream, ahead of the prefixed location, both passing the path through
unchanged (no trailing slash on `proxy_pass`).

`insecure_http = true` exists only for LAN-only setups where TLS is
out of scope. It is a top-level key, so it must appear above
the first `[table]` header in the config file; TOML binds a bare key to
the table above it, and `insecure_http` written under `[content]`
becomes `content.insecure_http`. The server refuses to start on an
unrecognized key rather than ignoring one, so a misplaced setting is
reported instead of silently doing nothing.

### Offline web reader

With the default same-origin reader, the library exposes a **Save offline**
action and the UI has an Offline shelf. Open `/ui/` online in the browser
where the Home Screen app will be installed, sign in there, and add the
site to the Home Screen from the browser's share menu. Launch the installed
app once while online, sign in as the intended account, and download the
books it should carry. A book appears on the offline shelf only after its
publication resources have been downloaded and committed completely.

Shell updates are detected from the embedded assets, including reader
JavaScript. Open the app online to download an update, then close all its
windows and reopen it to activate the new version. An open reader keeps its
existing shell until it closes; updating the shell does not remove downloaded
books or pending changes. Do not clear site data to apply an update.

Offline reading requires a browser with Web Locks support. Only one window
can read a given saved book at a time, preventing two windows from restoring
the same unfinished reading session. Close that book's other window before
opening it again.

The app keeps publication bytes and pending reading state in browser-managed
storage. Storage is subject to quota, user clearing, application removal
and platform eviction; installation does not provide native-app durability.
Synchronization runs when the app is open or returns to the foreground and
requires a fresh credential for the same account. Do not rely on background
upload while an iOS Home Screen app is suspended or closed. If a token
expires, local books remain readable and the app waits for sign-in before
uploading queued changes.

The offline shelf also sends queued changes, including changes for a book
whose downloaded bytes have been removed. Keep it open online while syncing.

Downloaded bytes are local copies. Revoking a token or removing a folder
grant stops future server access but cannot erase a disconnected device's
already-downloaded publication. Explicit logout warns about unsynchronized
changes before clearing the local account partition.

If `reader_origin` is configured, the offline shelf, manifest and download
controls are deliberately disabled. The separate reader origin remains an
online-only isolated surface; do not try to combine it with the same-origin
PWA.

### Live event streams

`GET /v1/events` holds an authenticated `text/event-stream` connection.
Caddy flushes this content type without extra configuration. For nginx,
the application sends `X-Accel-Buffering: no`; do not configure the proxy
to ignore that header. Keep proxy idle timeouts above the 20-second
heartbeat interval. Clients treat 60 seconds without bytes as a stalled
connection.

The server admits up to eight streams per account and returns `429` with
`Retry-After` when that limit is reached. Each frame has a bounded write
deadline, and shutdown closes streams before waiting for HTTP requests.
Delivery is process-local: multiple replicas would need shared
notification delivery before they could provide the same guarantee.

### Optional: extra auth at the proxy

The API is fully authenticated by design, but you can put an extra
basicauth layer in front of the whole path for non-LAN clients. Caveat:
kosync clients cannot send HTTP basic-auth headers, so this only works
while KOReader devices sync from the LAN. If one ever needs WAN access,
exempt `/adapter/*` from the proxy auth; the adapter authenticates with
its own credentials either way.

## First run

Start the server and open `/ui/`. While the instance has no accounts at
all, it offers a one-time setup page instead of a sign-in form: pick a
name and a password and the account it makes is the first administrator.
The same page also asks for the folder your books already live in, which
is optional — fill it in and the instance is set up in one step, leave it
blank and you land on the first-folder form instead. The page closes for
good the moment that account exists.

The same thing from a shell, when you would rather not open a browser
first:

```
liseur-sync admin -config liseur-sync.toml create-user alice
liseur-sync admin -config liseur-sync.toml grant-admin alice
liseur-sync admin -config liseur-sync.toml mint-token alice "Boox Palma"
liseur-sync admin -config liseur-sync.toml pairing-code alice
liseur-sync admin -config liseur-sync.toml koplugin-device alice kobo
```

`grant-admin` is how the shell path makes the first administrator.
`create-user` alone makes an ordinary account, and prints a reminder
when the instance has no administrator yet. After that, the admin panel
promotes and demotes accounts. The role lives on the account, so
granting it hands nobody a secret, and the last enabled administrator
cannot be demoted.

`mint-token` prints a token once and never again. Typing 64 characters on
an e-reader is miserable, so write it into a file and copy that file onto
the device instead.

When the first administrator is created from the web setup page and the
folder fields were filled in, the folder is created and watched as part
of the same submission and you land in the library. Leave them blank and
a fresh instance with no folders goes straight to Administration →
Folders and opens the first-folder form. Either way, point it at the
directory that already holds the books; the server detects whether it is
a plain folder or a Calibre library, reads it immediately and keeps
watching it. Closing the form or using a browser without JavaScript
leaves the same form available on the Folders page. Submitting it goes
straight to the library rather than back to Folders — watching that first
folder was the whole point of the trip. A folder the server refuses (a
path outside the roots it may serve, say) does not cost you the account:
it exists, you are signed in, and the Folders page opens with the error
so you can correct the path.
The same is true any other time a folder is added while the server had
none: the admin panel is otherwise unchanged, so a folder added after
one already exists still lands back on Folders with its usual notice.

The optional setup folder and the first folder added from the web UI
offer uploads and book deletion enabled by default. Uncheck the option
before submitting to keep a read-only library. Enabling it lets uploads
create files in that directory and book deletion remove them; a Calibre
library also needs write access to its catalog. Later folders start with
the option unchecked. Existing folders and folders added from the shell
keep their upload settings unchanged.

You can also add the books from a shell:

```
liseur-sync admin -config liseur-sync.toml add-folder Shelf /srv/books
```

That is the import story. The path must already exist and be readable by
the server. The server detects the kind: a root with `metadata.db` is a
Calibre folder, anything else is a plain folder. The running server
reconciles the folder immediately and watches it without a restart.

### Reading statistics from KOReader

*Settings → Devices & integrations → E-readers → KOReader statistics plugin → New capability* (or
`koplugin-device` from the shell) prints a capability URL, once:
`https://<host>/adapter/koplugin/<secret>`, where `<secret>` is a long
random string the server generates, not the device name. Install the KoInsight plugin
(`koinsight.koplugin`, from the KoInsight project's `plugins/` directory)
into KOReader's `plugins/` folder and set its server URL to that URL,
without a trailing slash. The plugin appends `/api/plugin/import` and
`/api/plugin/device` itself. It uploads when KOReader suspends, or on
demand from its menu.

The URL is the credential: treat it like a password. nginx must redact
it from logs as shown above. Revoke it from the admin panel.

KoInsight's repository is archived, so the plugin receives no further
fixes. Statistics only: reading *position* syncs through kosync, and
annotations are not synced.

## The Administration section

The Administration section of `/ui/settings` is where an administrator runs
the instance without a shell.

- **Overview**: where to go next, and the state of the library — how many
  accounts, folders (by kind) and books (active and missing) there are,
  with the build and the effective configuration (the database URL left
  out on purpose) behind a disclosure. A run of missing books is flagged
  here, because it usually means a disk is not mounted where it was.
- **Users**: the account list, and a page per account: reset a password,
  grant or revoke the administrator role, revoke a device credential or
  every credential at once, disable or enable the account, mint an API
  token with the scopes you choose, generate a kosync pairing code, add
  a statistics-plugin capability, and map the account's books to works.
  Creating an account grants it the folders you tick, and lands on the
  new account's page; the grants are a set, so every folder is ticked
  unless you clear it, and an instance watching more folders than one
  form can replace safely (500) creates the account without grants and
  says to use the CLI. Creating an account or invite, and every action
  that hands out or takes away a way into an account, asks for your
  password again or requires a recent OpenID Connect sign-in. Every
  attempt is logged.
- **Sign-in** lets you [configure OpenID Connect](#openid-connect).
- **Folders**: every watched folder on the instance. Add a plain or
  Calibre folder by naming an existing path, or remove one the server
  should stop reflecting. Only this page shows `root_path`.

The panel administers accounts and folders. It never shows what anybody
is reading, and no page there can open another user's private reading
state.

Disabling an account is the reversible half of deleting one. Every way
in stops at once (password, web session, API token, kosync device,
koplugin device, pairing code) and sessions are revoked, so a signed-in
user is out on their next click. Enabling it restores exactly what it
had; nothing is minted or revoked in between:

```
liseur-sync admin -config liseur-sync.toml disable-user alice
liseur-sync admin -config liseur-sync.toml enable-user alice
```

The last enabled administrator can be neither demoted nor disabled, from
the panel or the shell, so an instance cannot lock itself out.

## OpenID Connect

After creating the first administrator, open **Settings → Administration
→ Sign-in**. Register the displayed callback URL with Pocket ID or another
OpenID provider. Use the public HTTPS address ending in
`/ui/oidc/callback`. Enter the issuer URL, client ID and client secret
(leave it blank for a public client). The provider must support the
authorization code flow with PKCE S256 and return `auth_time` in the
ID token when the server requests `max_age=0`.

**Test sign-in and save** links the identity you sign in with to your
current administrator account. Check which identity you use. A failed
test leaves sign-in unchanged. A successful test switches the whole
instance immediately. Password sign-in and invite registration stop,
including `/v1/login` and `/v1/register`. Switching sign-in methods ends
all existing web and API login sessions, including browser reader tokens.
Device tokens and paired readers keep working.

In **Administration → Users**, open or create each reader's account and
enter the exact subject (`sub`) issued for this client. Each subject can
belong to one account. Changing or removing a link ends that reader’s
sessions and revokes their browser reader tokens. Restoring the link
requires a new sign-in. Disable the account to block all credentials.

Use **Sign in again** before changing account access. You have five
minutes from the time the provider verifies your identity. A silent
sign-in with an existing provider session does not start this window.

The server needs write access to the config directory. It stores the
client secret and links in the owner-only TOML file under `[oidc]`.
Keep authorization codes out of proxy logs by omitting the callback
query string. If the provider is unavailable, remove the `[oidc]`
section and restart to recover local sign-in. Disabling OpenID Connect
in the panel also clears the links. Previous local passwords work again.
Accounts created under OpenID Connect need a password set by another
administrator or with `liseur-sync admin reset-password <user>`.

## Watching folders

A folder is a database row: `id`, `name`, `root_path`, and `kind`. It has no
owner. An administrator explicitly grants folders to accounts; administrator
status alone does not add a folder to that administrator's library. Only an
admin sees or changes folder paths and grants.

Add one from Settings > Administration > Folders, or from a shell:

```
liseur-sync admin -config liseur-sync.toml add-folder Shelf /srv/books
liseur-sync admin -config liseur-sync.toml list-folders
liseur-sync admin -config liseur-sync.toml remove-folder <folder-id>
liseur-sync admin -config liseur-sync.toml assign-folder alice <folder-id>
liseur-sync admin -config liseur-sync.toml unassign-folder alice <folder-id>
liseur-sync admin -config liseur-sync.toml list-user-folders alice
liseur-sync admin -config liseur-sync.toml assign-all-folders alice
liseur-sync admin -config liseur-sync.toml scan-folder <folder-id>
liseur-sync admin -config liseur-sync.toml scan [name|folder-id]
liseur-sync -config liseur-sync.toml scan [name|folder-id]
```

`scan` runs a reconcile pass right now — the same pass the watcher runs —
and prints what it changed. Named with a folder id, or a name when
exactly one folder bears it, it does that one folder; with no argument it
does every watched folder in turn and prints a total. `scan-folder` is
the older spelling of the one-folder case and still works. The top-level
`liseur-sync scan` is the same command without the `admin` word, for a
cron job or a repair script (see
[Auditing a Calibre library](#auditing-a-calibre-library)) that only ever
wants this.

On a terminal it draws a spinner per folder; piped to a file or run from
cron it writes plain lines and no escape sequences. A folder that fails
does not stop the rest — every failure is reported and the exit status is
non-zero.

The per-account checkboxes under Settings > Administration > Users submit
the account's complete grant set, so the page lists every watched folder
rather than a page of them. Past 500 folders it stops offering the form —
a list it had to truncate would revoke whatever fell off the end — and the
`assign-folder` and `unassign-folder` commands above take over.

Removing a folder removes the catalog rows that came from it and stops
watching the root. Nothing below the root is touched. Adding it back
reads the same files again.

A folder root needs only read access unless you want uploads. The
server opens books and Calibre's `metadata.db` read-only, refuses
symlinks inside a watched tree, and never writes, renames or deletes
anything below the root, so mounting it read-only makes that rule
enforceable by the operating system rather than only by this program,
and costs nothing.

The exception is a folder you mark as accepting uploads
([ADR-0023](adr/0023-uploads-land-in-a-folder.md)). That one needs
write access, and it is opt-in twice over: an administrator turns it on
per folder, and a token needs the `library-upload` scope to use it.
Even then the server only ever *creates*: a file that was not there,
or a book Calibre did not have. It still never modifies, renames or
deletes one. The cover cache is the only directory it writes to.

The same folders accept an audiobook uploaded onto an existing book
([ADR-0058](adr/0058-uploading-an-audiobook-onto-a-book.md)): the `.m4b`
is written beside the book, or added as an `M4B` format to the Calibre
book. It is first spooled to `content.cache_dir`, so that directory
needs free space as large as the biggest upload. The limit is
`content.max_audiobook_upload_bytes`, 4 GiB by default. A reverse proxy
in front of the server must allow request bodies that large too (nginx:
`client_max_body_size`; Caddy has no limit unless `request_body` sets
one).

The browser form can be narrowed with `content.folder_roots`, which
lists the directories an admin may choose from. Empty means anywhere the
server can read, which is what the CLI allows. A root is accepted when
it is one of those paths or below one:

```toml
[content]
cache_dir = "cache"
folder_roots = ["/srv/books", "/srv/calibre"]
```

The watcher runs a pass at startup, on debounced filesystem events, and
on a slow safety timer. inotify is an optimization, not the source of
truth. If the server cannot create an inotify watcher, or if one root
cannot be watched because a kernel limit was reached or the mount does
not support events, the server logs a warning and keeps reconciling on
the periodic pass. The catalog may lag; the server does not fail to
start and the folder does not become unusable.

A network mount is the case where this matters. NFS and SMB report
nothing to inotify, so such a folder is only ever read by the periodic
pass, which is up to half an hour behind.

There are three buttons for this, and they differ only in what they
cover. All of them run the passes and wait, so the page that comes back
reports what those passes changed:

- **Settings > Administration > Folders** has a *Scan now* per folder.
- The same page has *Scan all*, for every watched folder.
- The library page has a *Scan* for everybody, covering the folders that
  reader has been granted — every folder, for an administrator.

A scan gives up after two minutes and says so. Nothing it managed is
undone, and the watcher's periodic pass finishes the job. All of them are
safe to press at any time and safe to press twice: a pass is idempotent,
so asking again is asking once.

Adding a folder is bounded the same way, and it is the pass that can
actually reach the limit: a library nothing has read yet is hashed and
parsed book by book. If it does, the folder is still watched and its
books keep appearing as the periodic pass reads them.

`scan_max_files` and `scan_max_depth` bound one pass. They are guards
against pointing at too much, not tuning knobs. A pass that hits either
bound is incomplete: it may add or update what it saw, but it is not
allowed to mark anything missing because it did not see the whole tree.
Raise them only when the folder is that large.

### Plain folders

A plain folder is keyed by relative path. Size and modification time
decide whether metadata needs to be read again. By default, each
subdirectory of EPUBs adds a series alongside any named inside the books.

To use only the series in EPUB metadata, set `embedded_series_only = true`
under `[content]`. Changing this setting in either direction makes the next
scan re-read books in subdirectories of all plain folders. Reader and
administrator overrides still take precedence. Calibre folders are unaffected.

If bytes change at a path, the next pass treats that as a new catalog
book rather than as identity transfer. Reading state belongs to a user's
work graph, not to a path that may now hold a different book.

### Calibre folders

A Calibre folder is a directory with `metadata.db` at its root. The
server opens that database read-only and treats Calibre's rows as the
catalog. Books are keyed by Calibre id, never by path, because Calibre
renames a book's directory when its title or author changes.

Calibre metadata is read on every pass. Series, tags, descriptions and
the chosen `cover.jpg` can change in `metadata.db` without touching the
EPUB, so a stat gate on the publication file would miss the change.
Nothing is ever written to `metadata.db`, to `metadata.opf`, or anywhere
else under the folder.

Two-way Calibre synchronization is future work. For now Calibre is where
you edit a Calibre collection, and this server reflects it.

#### Auditing a Calibre library

The catalog can only be as truthful as `metadata.db`, and that database
can disagree with the disk in either direction: a row whose file is gone
produces a warning on every pass, and a book directory Calibre has
forgotten is invisible here however plainly it sits on the disk.

`scripts/calibre-audit.py` reports both, plus stale format rows, books
claiming a cover that is not there, and Syncthing conflict files. It
runs with [uv](https://docs.astral.sh/uv/) and needs no install:

```
uv run scripts/calibre-audit.py /path/to/Calibre
uv run scripts/calibre-audit.py /path/to/Calibre --apply
uv run scripts/calibre-audit.py /path/to/Calibre --liseur-db liseur-sync.db
uv run scripts/calibre-audit.py /path/to/Calibre --liseur-db "$LISEUR_DATABASE_URL"
```

Detection is read-only: `metadata.db` is opened immutable, so it is safe
to run against a library Calibre has open. It exits `1` when it finds
something and `0` when clean, so it can be run from cron. Cron has no
TTY, so it only reports. On a terminal, a dirty audit offers to repair;
`--apply` skips the question.

With `--liseur-db` (a SQLite path or a `postgres://` URL; the
`LISEUR_DATABASE_URL` variable is the default) it also compares Calibre's
`books.id` with this server's `calibre_id` column for the Calibre folder
(`--folder` picks one when there are several) and reports a book that has
a file but no catalog row, and a row whose Calibre book is gone. That
database is never written by the script: the only fix on this side is a
pass, and the script ends by running
`liseur-sync admin scan-folder <folder-id>` when `LISEUR_SYNC` names the
command that reaches the binary (for instance
`docker exec liseur-sync liseur-sync`), or prints it otherwise.

Repair snapshots `metadata.db` into `.audit-snapshots/` inside the
library (through SQLite's backup API, so the copy is whole even while
Calibre has the database open), then works through the findings.
Syncthing conflict files are resolved first: a conflict copy becomes the
real file when that is absent, is deleted when identical, and when the
two differ the newer wins and the loser is parked in `.audit-conflicts/`
under a name that never overwrites an earlier parked copy. A
`metadata.sync-conflict-*.db` is parked too, never swapped in: the losing
database is where the forgotten rows went, and the directories they
described are still on the disk to be re-added. The library is then
audited again, so a format a conflict copy just restored is not removed
as stale. Then `calibredb` (`CALIBREDB` overrides the command): `remove`
for a row whose directory holds nothing but `cover.jpg` and
`metadata.opf` — a directory holding anything else is reported and left
alone, because `remove` deletes the directory — `remove_format` when
other formats remain, and `add --one-book-per-directory` for a directory
Calibre forgot, staged under `.audit-staging/`. Of the staged copy only
the files Calibre confirms it imported are deleted; a file it did not
take, or a whole directory it declined (usually a title-and-author
duplicate), stays in `.audit-staging/` and is reported on every later run
until you deal with it. Covers are reported, never guessed. `metadata.db`
still belongs to Calibre.

The pass on this server's side runs only as part of a repair you agreed
to, never from a report-only run, and a pass that fails is exit `2`.
After it, the audit runs once more and the exit status says what is
actually left. Symlinks under the library are skipped, and nothing is
moved or deleted unless it resolves inside the library.

Run it against the machine that owns the library, not necessarily the
one running this server. If the library reaches the server over a file
synchronizer, note that `metadata.db` is a single SQLite file replicated
as an opaque blob: when two machines edit it, one edit is discarded
silently, taking its books with it while their directories survive on
the disk. That is precisely the disagreement this script finds, and the
fix is to let exactly one machine write the library.

### Missing books

A book whose file is not observed by a complete pass is marked
`missing`. It stays in the catalog and the reader's work mapping stays
with it, because a disconnected disk is not a deleted book. It does
drop out of the listings: browse, search and the entity pages offer
only active books, because the download and cover routes answer `410`
for anything else and listing a book the server will refuse to serve is
advertising a dead end. The reading it already has is still reachable.
A work whose book is missing appears on the shelf as a text tile, the
same as a work this server never held a file for. The book returns to
the listing whole as soon as a complete pass sees its file again.

Two safety rules stop a transient mount problem from hiding a whole
shelf. A pass that did not fully succeed never marks anything missing;
one unreadable file, one parse failure, or one bound hit is enough to
make the pass incomplete. A pass that observed no books also marks
nothing missing, even if the root was readable, because an unmounted
mount point can look like an empty directory.

## Reading statistics for books nobody has opened yet

A book is joined to a reader's sync work the first time a client
resolves it. The admin panel and CLI can run the same backfill for an
account so books already visible in the catalog appear on that reader's
shelf with a work mapping:

```
liseur-sync admin -config liseur-sync.toml backfill-works alice
```

It is safe to re-run and reports what it did. A title-and-author-only
match still needs confirmation from the reader, because a wrong answer
would merge reading histories.

## Mirroring reading to another server

If you also run a server that keeps reading positions — BookOrbit, a
second liseur-sync, stock kosync — liseur-sync can keep one account's
positions in step with it. The reasoning is in
[ADR-0047](adr/0047-mirroring-reading-to-a-koreader-peer.md) and
[ADR-0048](adr/0048-a-second-protocol-for-the-mirror.md); this is how to
turn it on.

There are two ways to talk to the peer, chosen with `protocol`:

- **`kosync`**, the default. KOReader's sync protocol, which works
  against anything that speaks it. The credential is the peer's
  KOReader key, which unlocks reading positions and nothing else. A
  position crosses as a percentage.
- **`bookorbit`**. BookOrbit's own API. A position crosses carrying the
  exact spot in the book, so reopening on either server lands on the
  same sentence. The credential is the peer's account password, because
  BookOrbit's API accepts nothing narrower.

**Prefer `kosync` unless you want the exact spot.** BookOrbit offers no
limited credential for its own API, so choosing it means a password
that opens the whole peer account sits in this server's configuration.
The KOReader key cannot do anything but read and write positions. That
trade is the only reason the less precise protocol is the default one.

Administrators can configure either from `/ui/settings` →
`Administration` → `Mirror`: choose the protocol, enter the peer URL,
choose the local account, enter the peer credential, and press **Save
and test connection**. The page signs in to the peer before writing the
section to the config file. Restart the server after saving. The shell
configuration below remains available for unattended deployments.

Changing the protocol on that page clears the saved credential, because
the two are not interchangeable. Saving or removing a mirror uses
the signed-in administrator’s session and records the action in the audit log.

It is off unless configured, and when it is on each mirror covers
exactly one account.

```toml
[mirror]
enabled = true
protocol = "kosync"         # or "bookorbit"
name = "orbit"
base_url = "https://orbit.example.com/api/v1/koreader"
account = "you"             # the local account whose reading is mirrored
remote_user = "you"         # the peer's KOReader sync username
device_id = "liseur-sync"   # how this server names itself on the peer
poll_interval = "5m"
resolve_retry_interval = "24h"
active_days = 30
timeout = "20s"
```

The peer's key goes in the environment, not the file:

```
LISEUR_MIRROR_REMOTE_KEY=<md5 of the peer's KOReader sync password>
```

It is the same value KOReader sends as `x-auth-key`, which is the MD5
of the password, not the password.

For `protocol = "bookorbit"` the URL is the API root rather than the
KOReader path, and the credential is a password rather than a key:

```toml
[mirror]
enabled = true
protocol = "bookorbit"
name = "orbit"
base_url = "https://orbit.example.com/api/v1"
account = "you"
remote_user = "you"         # the peer account name
device_id = "liseur-sync"   # the session label shown on the peer
poll_interval = "5m"
resolve_retry_interval = "24h"
active_days = 30
timeout = "20s"

# Optional. Only if both servers read the same directory on disk.
peer_path_prefix = "/books"        # where the peer sees the library
local_path_prefix = "/srv/library" # where this server sees it
```

```
LISEUR_MIRROR_REMOTE_PASSWORD=<the peer account password>
```

`base_url` is an address and nothing else: a username or password in
it, a query string or a `#fragment` is refused at startup. The URL is
printed in the log when the mirror starts, and a credential smuggled
into it would be printed with it.

The password is kept as typed because BookOrbit's API signs in with it.
It is written to the config file when the admin page saves it, so treat
that file as holding a peer account password and not just settings. The
tokens the peer hands back are held in memory only and never written
anywhere; the session is closed when the server stops.

The two path settings are optional and only make sense when both
servers are reading the same files. BookOrbit reports where a file sits
on its own machine, which is a different path from this one when it
runs in a container, so naming both roots lets a book be confirmed by
its location as well as by its size and name. Set both or neither.

Every other field has a `LISEUR_MIRROR_*` equivalent:
`LISEUR_MIRROR_ENABLED`, `LISEUR_MIRROR_PROTOCOL`, `LISEUR_MIRROR_NAME`,
`LISEUR_MIRROR_BASE_URL`, `LISEUR_MIRROR_ACCOUNT`,
`LISEUR_MIRROR_REMOTE_USER`, `LISEUR_MIRROR_DEVICE_ID`,
`LISEUR_MIRROR_PEER_PATH_PREFIX`, `LISEUR_MIRROR_LOCAL_PATH_PREFIX`,
`LISEUR_MIRROR_RESOLVE_RETRY_INTERVAL`.

### Several peers: `[[mirrors]]`

One `[mirror]` table names one peer. More than one is a list, written
beside it ([ADR-0061](adr/0061-several-mirrors.md)):

```toml
[[mirrors]]
enabled = true
name = "kobo"
protocol = "kosync"         # or "bookorbit"
base_url = "https://kobo.example.com/sync"
account = "you"             # the local account whose reading is mirrored
remote_user = "you"         # the peer's account name
device_id = "liseur-sync"
poll_interval = "5m"
active_days = 30
timeout = "20s"
```

A field left out takes the same default the `[mirror]` table documents.
An entry's credential comes from its own environment variables, named
after the entry — upper-cased, dashes turned into underscores:

```
LISEUR_MIRRORS_KOBO_REMOTE_KEY=<md5 of the peer's KOReader sync password>
LISEUR_MIRRORS_KOBO_REMOTE_PASSWORD=<the peer account password>
```

Only the protocol's own variable is read. A variable that is set but
empty refuses that entry at startup rather than falling back to a
credential in the file.

`name` is restricted to lower-case letters, digits and dashes, and it
never changes: it keys that mirror's bookkeeping and prefixes the device
a position from it is filed under. Renaming means removing the entry and
adding it again, which starts that peer over. Names are unique across
every entry, and there is **one mirror per canonical remote
account**, whatever local account or protocol points at it: a second
route would share one remote reading position with nothing to reconcile
them — two local accounts would merge their reading through it. The page
refuses that before writing anything.

The address is compared the way the protocols are actually served, not
as typed: the host ignores case and one trailing dot, a port the scheme
already implies is dropped, and a trailing `/api/v1` or
`/api/v1/koreader` is removed whatever the entry's protocol. So
BookOrbit's native API and its KOReader route on one installation are
one target, as are `https://h:443/x` and `https://h/x`. A reader may
still mirror to several different peers: those are several remote
accounts. **Upgrading from a release without this check can therefore
refuse to start** if two entries were reaching one peer account through
different spellings — including the same local account over both
protocols; the error names both entries, and one of them has to change
address or account. The check is an address comparison and
cannot see a BookOrbit account whose KOReader username is its own
separate pair, so keeping those apart is up to you.

Every enabled entry runs its own worker, with its own polling, backoff
and bookkeeping. Positions still flow between peers through this
server: a position taken from one peer is offered to another, so the
peers stay in step. A peer position that says exactly what this server
already holds writes nothing, however it was stamped — that is what
stops two peers that restamp their replies from feeding each other a new
operation on every pass. When the two sides agree on the place but one
names it more exactly, the finer position is sent once to a peer that
can store it, and a finer position already on the peer is never
overwritten by a coarser copy here. Configuring two peers to sync with each other
*directly*, so that the position changes on the way, is not supported:
the log line `mirror took a position from the peer` repeating for one
book on every pass is what that looks like.

Saving a mirror applies the change immediately. Sync stops the old
connection before it starts a replacement. Other mirrors keep running.
Restart Sync after editing the configuration file by hand.

Two things about the file are worth knowing before editing it by hand:

- The page rewrites only the section it changed and keeps everything
  else byte-for-byte. **Comments inside a `[[mirrors]]` entry are not
  preserved** when that entry is saved from the page: the section is
  written whole.
- **After adding a `[[mirrors]]` section, an older image will refuse to
  start** on this file: the loader rejects a key it does not know, and
  `mirrors` is not one it knew. Rolling back means removing that section
  first.

The single `[mirror]` table keeps working exactly as before, and the
page edits it where it is rather than converting it into a list entry.
An upgrade therefore changes nothing: same name, same cursors, same
device prefix.

A half-configured mirror is refused at startup rather than started and
left to fail quietly. Everything after that is retried instead: a peer
that is down, a key that has been rotated, an account name that does not
exist yet. The interval doubles from `poll_interval` up to half an hour
and resets on the first success, and none of it can stop the server.
Watch the log for `mirror pass failed`.

### What to expect from it

- **Books are matched by their bytes.** On the KOReader protocol that
  is the fingerprint KOReader computes from twelve kilobytes of a file,
  and both servers have to be looking at the same file. On the BookOrbit
  protocol it is the file's size and name, because BookOrbit does not
  publish the fingerprint it holds: a book is searched for by title to
  get a shortlist and then decided on those, with the directory
  settings above as extra confirmation when they are set. A BookOrbit
  miss is retried after `resolve_retry_interval`, because a peer library
  may scan a matching file after this server already checked. A title so
  common that the peer answers with a full page of matches is left
  alone too. Either way a book only one server holds is not mirrored,
  and a book that could be two different books is refused rather than
  guessed. Watch for `mirror could not identify a book on the peer` in
  the log.
- **How much of the position crosses depends on the protocol.** On
  `kosync` it is a percentage: the exact spot survives inside one system
  and you land on the progression across the bridge. On `bookorbit` the
  exact location crosses, so reopening lands on the same sentence. A
  KOReader position from a real device also survives in its own form on
  that path rather than being flattened.
- **The phone app still lands on the percentage.** The precise location
  that crosses on the BookOrbit protocol is followed by this server's
  own reader. Liseur on Android needs a chapter named alongside it,
  which the peer does not send, so it opens at the right distance
  through the book instead.
- **Newest wins**, on the timestamp. Reading the same book in both
  places between two polls means the later of the two is kept.
- **Moving the mirror to another peer starts it over.** Everything the
  mirror remembers per book — how far the two sides had got, which
  book on the peer is which book here — is about one particular
  library, so it is stamped with the protocol, the address and the
  account it was learned from. Change any of those, even keeping
  `name`, and the next pass treats every book as new: positions cross
  again in both directions and, on the BookOrbit protocol, every book
  is looked up on the peer again. That pass is slower and nothing
  worse. Carrying the old memory over would be the harm, from a
  position silently never sent because an old note said it already had
  been, to the peer's small number for a book meaning a different book
  on a different server. Rotating the peer password is not a move and
  costs nothing.
- **Positions taken from the peer appear as a device** named
  `<name>:<their device>`, so a reader can see where a position came
  from. This is why `name` is picked once and left alone: changing it
  makes the mirror start filing under a new device, alongside the
  positions already filed under the old one.
- **Only recently read books are polled.** `active_days` bounds it, so
  the cost does not grow with the size of the library. A book you have
  not opened in a month stops being asked about until you open it again.
- **A reset on the peer is ignored, not applied.** On the KOReader
  protocol BookOrbit answers with a synthetic start-of-book position
  while a reading reset is outstanding. Applying it would send you to
  page one and keep doing it, so the mirror leaves those replies alone,
  and on either protocol a peer position at exactly zero never replaces
  one you have. The cost of the choice is that a reset you actually
  meant has to be made on this side too.

Reading positions are all it moves today. Finished status, highlights
and statistics are not mirrored.

## Following an audiobook on Audiobookshelf

Audiobookshelf can follow the same book you read here. It runs alongside
`[mirror]`, disabled by default, for one local account and one remote
account. Put the API key in the server's environment:

```sh
LISEUR_ABS_ENABLED=true
LISEUR_ABS_BASE_URL=https://audiobooks.example.com
LISEUR_ABS_ACCOUNT=you
LISEUR_ABS_API_KEY=your-audiobookshelf-api-key
```

Restart the server, then open `/ui/audiobookshelf` as that local account.
Automatic matching requires a unique title and author match in the
reader’s folders. **Suggested** lists possible editions for you to review,
including recordings named like `07 - Title - Author - 1974`. Credits
inferred from that pattern are used only for suggestions. Select **Find
ebook** to search by title or author, including for translated editions.
**Needs transcript** lists recordings waiting for a transcript. Open the
book’s **Audiobookshelf** tab and generate a transcript with Liseur
Narrate or upload an existing one. Sync follows the passages that
match the EPUB. Gaps in the transcript do not move your position.

**Upgrading from chapter or percentage sync:** Existing links and reading
history stay in place. The first successful check discards the old
chapter or percentage mapping and any offset. Position exchange and listening session imports
pause for each link until it has a transcript. Links with a current
transcript continue syncing. If the EPUB or recording changes, generate
a new transcript for that edition. Editing chapter titles alone preserves
timings. Embedding metadata in audio files can change their size or
modification time, so Sync may require a new transcript.

Unlinking prevents that pair from matching automatically again.
Administrators see job status in the overview. Only the configured reader
sees the audiobook list.

The newer timestamp wins, with local winning a tie. A remote zero does
not replace local progress. Audiobookshelf has no conditional progress
write: a change made remotely between a poll and its PATCH can be
overwritten. A stale offline player can also win by its timestamp.

Listening counts toward time, days, streaks, sessions and progression,
while measured reading pace and reading ETA exclude listening. Session
pages derive from the ebook's page count when known. Imported sessions
retain their original mapping and attribution after relinking or
remapping; deleting their work also prevents later remote updates from
recreating that history. Listening revisions stay raw indefinitely,
like KOReader statistics-plugin revisions, so account for them in backups.

Optional settings, in `[audiobookshelf]` or their environment overrides:

| Setting | Environment variable | Default |
| --- | --- | --- |
| `poll_interval` | `LISEUR_ABS_POLL_INTERVAL` | `30s` (minimum `30s`) |
| `timeout` | `LISEUR_ABS_TIMEOUT` | `20s` |
| `session_overlap` | `LISEUR_ABS_SESSION_OVERLAP` | `10m` (minimum `1m`) |
| `active_days` | `LISEUR_ABS_ACTIVE_DAYS` | `30` |

`active_days` bounds position exchanges by recent activity on either
side; linked listening history is still imported. HTTPS is required
unless `insecure_http` is enabled.

An administrator can also edit the section from
**Settings → Administration → Audiobookshelf** instead of a file: the
form sets whether it is enabled, the server URL, the local account and an
API key. Saving it enabled checks that the local account exists and that
the server accepts the key before writing anything; saving it disabled
needs neither a reachable server nor a key. Only the section changes —
the rest of the file keeps its bytes. A blank key field keeps the saved
key, and the page never renders one.

`LISEUR_ABS_API_KEY` still owns the effective key when it is set, and is
never copied into the file. The non-secret `LISEUR_ABS_ENABLED`,
`LISEUR_ABS_BASE_URL` and `LISEUR_ABS_ACCOUNT` variables make the page
read-only, because the next start would override what it saved: change
those in the environment and restart. Web changes apply as soon as the
save succeeds. The form
writes the server URL as typed and startup normalises it — one trailing
slash removed — so re-saving a section nobody changed keeps the links,
rejections and imported listening history keyed as they already were.
Changing the server URL or remote account starts a separate set of
links; already imported history stays.

## Local audiobooks

In a plain watched folder, put each recording in its own subdirectory.
For example, place `Dune/1.mp3`, `Dune/2.mp3` and `Dune/10.mp3` beside
`Dune.epub`. Sync plays them in numeric filename order. A single EPUB
inside the recording directory also works. For a separate watched
audiobook library, use `Author - Title/` or `Author/Title/` to match
a unique EPUB by title and author. Grant the reader both folders.

Sync reads MP3, Ogg Vorbis and Ogg Opus files directly. The browser
must support the codec. Keep all tracks for one recording on the same
directory level. Loose tracks at the watched root are ignored. An M4B
in the recording directory takes precedence. Calibre, uploads and OPDS
downloads support single M4B files only.

On upgrade, the first scan includes existing track directories and
reads each track to compute its digest and duration. Existing M4Bs
keep their file identity and take priority in automatic matching. Open **Local audio** on the book page to
listen. When chapter numbers do not line up, playback there is
unsynced until you add a transcript. A matched recording also plays
in the reader with position sync.

## Audiobook transcripts

On the book page, pair a local audiobook or link an Audiobookshelf recording.
Choose **Generate transcript** to align the EPUB with the recording.
Sync accepts a single M4B or up to 1,000 MP3, OGG or Opus tracks.
Local tracks follow filename order. For Audiobookshelf, Sync skips
excluded tracks and follows the server's playback order.
You can close the page while it runs. Return to the book to pause, resume
or cancel the job. If it fails, choose **Retry** before the deadline shown
to continue from the last saved point. Sync keeps failed jobs for 24
hours by default and paused jobs until you resume or cancel them. Cancelling discards the
job and leaves the originals intact.

To use an existing transcript, open **⋯** next to **Generate transcript**.
The upload form appears directly when generation is unavailable.
Choose **Upload transcript** to send a `.narrate` file or its
Zstandard-compressed `.zst` version. The 128 MiB limit applies before
and after decompression.

Local timings are shared. To change them, you need access to both
folders and either admin rights or uploads enabled in both folders.
Audiobookshelf timings belong to the linked account. Use the exact
recording when uploading a transcript. Sync checks the duration within
one second but cannot verify the remote audio hash.

### Narration server

Narration is on by default. You can turn it off in **Settings →
Administration → Narration** or set `enabled = false` under `[narrate]`
in [liseur-sync.toml](../liseur-sync.example.toml). The switch also
controls translation and audiobook generation. Web settings apply to new
jobs immediately. Running local jobs keep their settings until they finish.
Restart Sync after editing the file or environment directly. Keep the
configuration file and its backups private. Sync needs the original
provider keys and outgoing worker tokens to make requests.

The container includes FFmpeg, ffprobe and ONNX Runtime. Alignment runs
locally and downloads a QuartzNet model (about 76 MB per language) into
the Sync cache on first use. You can turn off downloads and mount a
model directory at `LISEUR_MODEL_DIR`. Static binaries can translate
and use a remote worker. Local speech generation needs FFmpeg and
ffprobe on the search path. Local alignment also needs a CGO build
and ONNX Runtime (`LISEUR_ORT_LIB`).

**Costs and access.** Anyone who can open an EPUB can request paid
translations and recordings, including previews. The providers receive the
text and may charge the account on the server doing the work. The shared
translation queue builds a multilingual EPUB for everyone with access.
Private copies, previews and audiobook downloads belong to the requesting
reader. **Attach to book** adds a full M4B under the usual upload rules.
It requires a writable folder that accepts uploads and cannot replace
a recording. You can also build a narrated EPUB from an existing recording.

#### Choose text and audio providers

Under **Administration → Translation** or **Audiobooks**, set the
**Default provider** for both services. For OpenAI, enter just the key.
For another OpenAI-compatible provider, enter its API base URL and key
together. Include the version prefix (usually `/v1`). Sync appends the
endpoint and sends the key as a bearer token. Use HTTPS unless you
explicitly enabled `insecure_http`.

Under **Advanced**, you can set a separate URL and key for either service.
Translations and dialogue analysis share the text model. It must support
strict JSON schema output through `/responses` or `/chat/completions`.
For recordings, configure both providers. The audio model must return
WAV audio through `/chat/completions` and support the selected voices.
Try a preview before recording a whole book.

For example, to keep OpenAI for speech and use another provider for text,
put these settings in `liseur-sync.toml` and substitute your keys and model.

```toml
[narrate]
openai_key = "your-openai-key"
text_base_url = "https://provider.example/v1"
text_api_key = "your-text-provider-key"
text_api = "chat/completions"
text_model = "your-text-model"
```

Changing a URL in the form requires a new key. Remove the saved URL and
key to use the default provider again. If you use environment variables
for a provider, set its URL and key together. They replace the pair in
the file.

#### Choose Sync servers for audiobook generation

1. On each worker, enable incoming jobs under **Administration →
   Audiobooks → Advanced**. Set its providers and models, then save.
   Create a token for an administrator
   with only the `narrate-generate` scope.
2. On the library server, add each worker's HTTPS base URL and its own
   token under **Administration → Audiobooks → Audiobook workers**.
   Save to add another row.
   Lower priority numbers go first. **Test worker selection** checks
   which server would receive the next book without sending any text.
   Removing a worker or changing its token stops lease renewals for
   jobs assigned to that token.

For each new audiobook or preview, Sync checks workers in order. Each
has 1.5 seconds to respond. Sync skips unreachable servers and those
that reject the token or lack speech support. Only the first ready
worker gets the EPUB and voice choices. If none are available, try
again later. An empty list means Sync generates locally.

Once submitted, the job stays on that worker even if the connection
drops or you reorder the list. This prevents a second charge for the
same recording. Finish pending jobs before removing a worker or rotating
its token. Translation and alignment stay on the library server, which
needs its own text provider for translations.

For direct uploads from the
[command-line scripts](integrating.md#narration-jobs), use a separate
`narrate` token on the server that will process the files.

| `[narrate]` setting | Environment variable | Default |
|---|---|---|
| `enabled` | `LISEUR_NARRATE_ENABLED` | true |
| `accept_incoming` | `LISEUR_NARRATE_ACCEPT_INCOMING` | false |
| `openai_base_url`, `openai_key` | `OPENAI_BASE_URL`, `OPENAI_API_KEY` | `https://api.openai.com/v1`, no key |
| `text_base_url`, `text_api_key` | `LISEUR_NARRATE_TEXT_BASE_URL`, `LISEUR_NARRATE_TEXT_API_KEY` | Default provider |
| `text_api`, `text_model` | `LISEUR_NARRATE_TEXT_API`, `LISEUR_NARRATE_TEXT_MODEL` | `responses`, `gpt-6-luna` |
| `audio_base_url`, `audio_api_key` | `LISEUR_NARRATE_AUDIO_BASE_URL`, `LISEUR_NARRATE_AUDIO_API_KEY` | Default provider |
| `audio_model` | `LISEUR_NARRATE_AUDIO_MODEL` | `gpt-audio-1.5` |
| `[[narrate.workers]]` with `url` and `token` | `LISEUR_NARRATE_REMOTE_URL`, `LISEUR_NARRATE_REMOTE_TOKEN` | Local generation |
| `threads`, `cpu_limit`, `chunk_seconds` | `LISEUR_NARRATE_THREADS`, `LISEUR_NARRATE_CPU_LIMIT`, `LISEUR_NARRATE_CHUNK_SECONDS` | Half the CPUs, 90%, 30 seconds |
| `retention`, `allow_download` | `LISEUR_NARRATE_RETENTION`, `LISEUR_NARRATE_ALLOW_DOWNLOAD` | 24h, true |
| `audiobookshelf_paths` | `LISEUR_NARRATE_AUDIOBOOKSHELF_PATHS` | No mappings |

In TOML, repeat `[[narrate.workers]]` in the order you want Sync to
try them. Setting both worker environment variables replaces the list
with one worker and makes it read-only in the form. Set `audio_roots`
in TOML to the local mounts an administrator may select in the web form.

#### Upgrading from a separate Narrate service

Finish running jobs and download any results you need before upgrading.
Keep the Sync data volumes. Existing library recordings and transcripts
stay in place. The old service's queue, models and pairing token do not
move into Sync. Remove its Compose service and socket mounts, including
any overrides, and refresh the Compose file. The interactive installer
can refresh it for you. The old `url` and `socket` settings are ignored.
Configure the providers on each server that will use them.

If you used `LISEUR_ALLOW_DOWNLOAD=0`, set
`LISEUR_NARRATE_ALLOW_DOWNLOAD=false` in the Sync service environment
before upgrading. The old Compose `.env` entry alone will no longer
prevent downloads. Move any read-only model mounts to Sync and point
`LISEUR_MODEL_DIR` at the directory inside the container.

### Audiobookshelf recordings

For shared files, enter one folder mapping per line in the admin form,
for example `/media/audio => /audiobooks`. The left side is the folder
on Audiobookshelf and the right side is its location on Sync.

**Automatic** uses the most specific mapping and falls back to streaming.
To choose a recording yourself, select **Local file or folder**. Enter
an absolute path or choose **Browse server**. For a split recording,
open the folder containing the tracks and choose **Use this folder**.
Keep the same filenames, sizes and disc subfolders as in Audiobookshelf.
Sync ignores other files. For an M4B, select the file itself. Admins can also browse the
configured folder roots (their library folders if no roots are set)
or enter another absolute path.

**Stream from Audiobookshelf** requires download
permission. Sync uses the API key to stage a temporary copy in its job cache.

If you used the old alignment worker, remove it and its Compose override.
Existing M4B links and reading positions stay intact.

## Resuming an ebook from Spotify

Readers can link an EPUB to its Spotify audiobook and pull their
listening position into LiseurSync hourly or on demand. Playback stays in Spotify,
and no listening sessions or duration are inferred from Spotify
bookmarks.

| Setting in `[spotify]` | Environment variable | Default |
| --- | --- | --- |
| `client_id` | `LISEUR_SPOTIFY_CLIENT_ID` | optional server default |
| `personal` | — | false (enable without a default client ID) |
| `redirect_url` | `LISEUR_SPOTIFY_REDIRECT_URL` | `<request-origin>/ui/spotify/callback` |
| `token_key` | `LISEUR_SPOTIFY_TOKEN_KEY` | none (required when enabled) |

Register a Web API app in the Spotify Developer Dashboard and add your
server's callback URL (for example
`https://books.example.com/ui/spotify/callback`, or
`http://127.0.0.1:8080/ui/spotify/callback` for local testing) under
Redirect URIs. Spotify uses Authorization Code with PKCE, so only the
Client ID is needed; no Client Secret is used.

An administrator can configure this from
**Settings → Administration → Spotify**. Saving from that page generates
a 32-byte `token_key` automatically if none is set, writes `[spotify]`
to the configuration file, and activates the feature immediately without
restarting the server. Setting `LISEUR_SPOTIFY_CLIENT_ID` or
`LISEUR_SPOTIFY_REDIRECT_URL` in the environment makes the page
read-only.

Set `personal = true` to enable reader-provided IDs without a default.
For a stripped proxy prefix, set `redirect_url` to the exact public URL
including the prefix. Keep the token key safe across restarts.

In **Settings**, enter your personal client ID or use the default and
connect. Refresh tokens are encrypted with AES-256-GCM. Reconnect if
access expires or you need the additional library and player permissions.
Select **Spotify** in the sidebar to see linked books, compare reading
and listening positions, or open the [Spotify reader guide](https://chmouel.github.io/liseur-sync/spotify/).
On the book page, choose **Link** beside the matching edition or paste
its Spotify audiobook link.
**Sync now** imports a later position. Automatic checks start with a
baseline for books being read. **Resume in Spotify** needs a Premium
player. If it fails, open the chapter and seek to the displayed time.
Pause at the right sentence, choose **Options → Align positions**, check
both positions and save. Repeat along the book. Unlink before changing
editions. Disconnecting deletes pairings and corrections.

## Assistants: ChatGPT and other MCP clients

The server can expose a read-only [Model Context
Protocol](https://modelcontextprotocol.io) endpoint at `/mcp`, so a
reader can ask ChatGPT or another assistant about their library, their
reading, and the text of their books (ADR-0069). It is off by default,
and while it is off none of its routes exist.

| Setting in `[mcp]` | Environment variable | Default |
| --- | --- | --- |
| `enabled` | `LISEUR_MCP_ENABLED` | `false` |
| `public_url` | `LISEUR_MCP_PUBLIC_URL` | none, required when enabled |
| `access_token_ttl` | | `1h` |
| `refresh_token_ttl` | | `720h` |
| `text_bytes_per_call` | | `16384` |
| `text_bytes_per_hour` | | `1048576` |

`public_url` is the bare `https` origin assistants reach this server at,
such as `https://books.example.com`. Every token is bound to
`<public_url>/mcp`, and the issuer is derived from it, never from a
request's `Host`. Changing `public_url` requires assistants to connect
again; existing codes and tokens remain bound to the previous URL.
Assistants also need these paths at that origin's
root, unchanged, along with the web UI they send the reader to:

- `/.well-known/oauth-authorization-server`
- `/.well-known/oauth-protected-resource` and `/.well-known/oauth-protected-resource/mcp`
- `/oauth/token`
- `/mcp`
- `/ui/oauth/authorize`

A proxy that forwards the whole origin already does this. A deployment
served below a stripped path prefix needs a hostname of its own for the
assistant endpoint. Keep the proxy from caching or rewriting the
`Authorization` header.

Enabling the endpoint allows no application yet. An administrator does
that under **Settings → Administration → AI assistants**:

- **Allow ChatGPT** trusts ChatGPT's published client metadata
  document. Stopping it later cuts every reader's ChatGPT connection.
- **Allow an application by its metadata URL** does the same for any
  other client that publishes a Client ID Metadata Document. The
  server fetches only URLs allowlisted here, only over HTTPS from a
  public address, with no redirects. Special-purpose IP ranges are
  refused, including protocol ranges with publicly routed exceptions.
- **Register an application by hand** issues a client ID, and a secret
  for a confidential client, for clients that cannot publish a
  document. The secret is shown once.

Then each reader connects their own assistant. In ChatGPT that is
[chatgpt.com/plugins](https://chatgpt.com/plugins), the plus button, **Add
custom MCP server**, the URL `<public_url>/mcp` and OAuth as the
authentication. ChatGPT sends the reader to a consent page on this
server, where they sign in if needed, see what the application asks
for, and untick anything they would rather not share. A connection sees
only that reader's reading state and only the folders that reader has
been granted. Readers see and revoke their connections under
**Settings → Devices & integrations → AI assistants**, and an administrator sees every
connection on the admin page.

The extended metadata migration expands the fields allowed in private
overrides and their write receipts. SQLite rebuilds those two tables
inside the migration transaction. Allow space for a second copy.
Existing fields and cover choices are preserved. Sync clients should
tolerate additional field names before readers start using them.

Online lookup is optional. It sends approved searches to Open Library
and lets the server fetch cover URLs over HTTPS on port 443. Redirects
must also use public HTTPS addresses. The image host sees the server’s
IP address. Leave online lookup disabled to prevent these requests.

Existing grants remain read-only. Reconnect to opt in to editing.
Leave the extra permissions unchecked for lookup-only use. Shared series
changes require an administrator and a separate grant. Treat book text
and metadata as untrusted input and review proposed changes. An assistant with book-text access
can read any chapter, including beyond the reader's position; the server
does not enforce a spoiler boundary. Book text is limited per call
and per connection per hour by the two `text_bytes_*` settings, and
each connection may make 120 requests a minute. Grants, refreshes,
revocations and refused replays are logged with an `oauth:` prefix.

## Configuration

The content block is intentionally small:

```toml
[content]
cache_dir = "cache"
folder_roots = ["/srv/books"]
scan_max_files = 200000
scan_max_depth = 32

epub_max_entries = 10000
epub_max_directory_bytes = 67108864
epub_max_expanded_bytes = 2147483648
epub_max_entry_bytes = 536870912
epub_max_compression_ratio = 1000
epub_max_metadata_bytes = 4194304
epub_max_xml_depth = 128
```

Environment overrides follow the same names: `LISEUR_CACHE_DIR` for the
cover cache and `LISEUR_FOLDER_ROOTS` for the comma-separated allowed
roots. `LISEUR_LISTEN_ADDR`, `LISEUR_DATABASE_DRIVER`,
`LISEUR_DATABASE_URL`, `LISEUR_INSECURE_HTTP`, `LISEUR_CORS_ORIGINS`,
`LISEUR_TRUSTED_PROXIES`, and `LISEUR_READER_ORIGIN` keep their usual
meanings.

### Staying signed in

A browser that signs in gets a session good for `web_session_ttl_days`,
180 by default, and the window slides: every page view pushes the expiry
back to a fresh 180 days. So a browser somebody reads in is never signed
out, while one left alone lapses after half a year. There is no "keep me
signed in" box — every sign-in is on the same terms, and the way to end
a session early is to sign out, which also revokes the account's reader
tokens.

```toml
web_session_ttl_days = 180
```

It is a top-level key, so it belongs above the first `[table]` header.
Shorten it on a shared machine. Two things are worth knowing before you
do: lowering it does not shorten sessions that were already issued —
those keep the window they were minted with until they lapse — and the
value is a lifetime for the cookie only. Disabling an account, resetting
its password, or revoking its credentials cuts every session at once,
whatever the setting says.

### What an admin save does to the config file

The admin page's saves touch one section of the file and nothing else.
The rewrite is proved before it replaces anything, follows a symlink to
the file it names, and renames into place, so the file is either the old
configuration or the new one and never a half-written mix.

**A save through the admin pages leaves the config file owner-only
(`0600`, read and write for the account the server runs as).** That is
unconditional: it does not depend on what the file holds, on the database
driver, or on the mode the file had. A save that rewrites a section and a
save that finds nothing to change both do it, so an existing `0644` file
is tightened the first time an administrator saves it. A file the server
creates is created `0600`.

The write follows a symlink to the file it names, so a symlinked
configuration has its target set to `0600` and the link stays a link. The
rename that puts the file in place makes it owned by the account the
server runs as, so that account must own the file and be able to write
the directory holding it.

A credential supplied through the environment is never written to the
file: `LISEUR_ABS_API_KEY` stays where the operator put it.

A file this server may not `chmod` — one owned by another account, or a
read-only mount — makes the save fail with a clear error rather than
report success over a file it left readable. A read-only configuration
file, a ConfigMap mount say, stays unwritable: a save that would write is
refused exactly as it was before. If you share the configuration file
with other users or a group — a `0640` file in a shared group, an editor
session under another account — expect it to become owner-only after an
admin save, and keep a copy elsewhere if that sharing is how the rest of
your tooling reads it.

## Backup

Back up the database. It holds users, tokens, reading state, folder rows
and catalog metadata. For SQLite, use the SQLite backup command rather
than copying live `.db` and `.wal` files; for Postgres, use `pg_dump` or
your ordinary database backup.

Back up the folders themselves with whatever already protects your book
collection. They are not owned by this server, and restoring the server
database without restoring the same mounted folders leaves books
`missing` until the paths return.

If you use Narrate for translations, back up `cache_dir/translations/`
with the database. Keep each shared EPUB and its job record together.
Sync resumes active jobs on startup, so let paid queues finish before
taking a backup you intend to restore. You can skip rendered covers.

## Upgrades

When upgrading to a server that includes `has_audiobook` in catalog
responses, expect one full catalog refresh per client. Existing recordings,
links and folder permissions are unchanged. Subsequent audio changes use
the normal catalog change feed.

A new image reaches a running container only through `docker compose up
-d`. `docker pull` alone is not enough and neither is `docker restart`:
a container is bound to the image id it was created from, so pulling
moves the `latest` tag while the old container keeps running, and
restarting re-runs that same old container. `up -d` is the command that
notices the id moved and replaces it. `compose.yaml` sets `pull_policy:
always` so a single `up -d` both re-resolves the tag and recreates.

To check what is actually running, ask the server rather than the
registry:

```
curl -s https://books.example.com/healthz
{"status":"ok","version":"v1.2.3","revision":"46ac8da1b2c3"}
```

That is the stamp from the binary itself, so it cannot disagree with the
code that is answering. It is also the quickest way to tell a deploy
that did nothing from one that did.

Migrations run at startup under a cross-process lock. If a migration
fails, the server refuses to start rather than run against a partially
migrated schema. Back up before upgrades.

### Audiobookshelf downloads

On upgrade, Sync saves the current recording identifiers for existing
Audiobookshelf links. Future transcript edits keep those identifiers so
readers can reuse downloaded tracks when the timings match. If an earlier
edit already changed an identifier, Sync cannot recover the old one.

### Speech-to-text removed

Live speech-to-text is gone: the server no longer transcribes audio clips
to pin a listening position to a sentence. A short transcript made by
[Sync](#audiobook-transcripts) does the same job, and better,
for an audiobook that should follow the page. Locate still answers, from
chapter interpolation or from the transcript's own passage timings.

A configuration file that still holds `[speech_to_text]`, or the older
`[audiobookshelf]` `stt_url`, `stt_api_key` and `stt_model` keys, still
starts. So does an environment that still exports `LISEUR_STT_*` or
`LISEUR_ABS_STT_*`. One warning at startup names what was ignored; the
settings do nothing and are safe to delete.

### Assistant connections, migrations 28 and 29

Migration 28 adds four empty tables for the assistant endpoint's
applications, grants, codes and tokens. Migration 29 assigns a distinct
registration identifier to each application. Existing applications and
connections remain available. The endpoint stays off until `[mcp] enabled`
is set.

### Spotify audiobooks, the `spotifyAudiobooks` migration

The `spotifyAudiobooks` migration (34 on SQLite, 33 on PostgreSQL) adds
two empty tables (`user_spotify_tokens` and `user_book_spotify`) for
per-user Spotify connections and book links. Existing libraries and
reading state are unchanged. The `spotifySync` migration adds the client ID
and per-pair timeline. The feature stays off until configured.

### Settings stay on the device, the deviceSettings migration

The `deviceSettings` migration (16 on SQLite, 15 on PostgreSQL) **drops
every stored reader setting**. Settings used to be one map per account
shared by all its devices; they now belong to the device that wrote
them ([ADR-0050](adr/0050-settings-stay-on-the-device.md)), and the old
rows name no device to give them to. `user_settings` is replaced by
`device_settings`.

Nothing on a device is lost: each device keeps its own settings locally
and uploads them again on its next sync. What goes is the shared copy,
so a device set up after the upgrade starts from its own defaults
rather than another device's choices. `ops.settings_max_per_account`
keeps its name and now caps each device.

### The mirror's book-matching cache, migration 15

Migration 15 adds three columns to `mirror_cursors`, remembering what
the peer calls a book, when it was last looked for, and what was last
sent. It changes nothing an existing deployment can see and needs
nothing done to it. A mirror that was already running keeps running:
the new columns start empty, and on the KOReader protocol they stay
that way.

### Book fingerprints and the mirror, migrations 13 and 14

Migration 13 adds `books.partial_md5`, the fingerprint KOReader computes
from parts of a file. Migration 14 adds `mirror_cursors`, the
bookkeeping for the optional mirror described above.

Neither changes what an existing deployment can see, and neither needs
anything done to it. Existing rows start with no fingerprint and are
filled in as folder passes see the files again, including files that
have not changed — so a library fills itself in over the first few
passes after the upgrade rather than all at once. A book with no
fingerprint yet is simply a book that KOReader-speaking peers cannot
name; nothing else about it is affected.

The fingerprint is useful on its own, whether or not a mirror is
configured. Before it, a KOReader device syncing a book already in the
catalog created a second, pending work, because the identifier it sent
matched nothing the server held. Now it resolves onto the catalog book.

### Reading statistics, migration 7

Both SQLite and PostgreSQL append `statisticsStorage` as migration 7,
after the folder-grant repair in migration 6. It adds nullable
`sessions.active_ms` and `sessions.reported_pages`, per-account
`stats_revisions`, separate `session_rollups_v2`, and contribution fields
on `session_tombstones`. Revision triggers cover changes to statistics
inputs, including timezone, positions and metadata.

The upgrade leaves existing session payloads, legacy split-day rollups
and fingerprints intact. There is no duration backfill or conversion of
old daily buckets. Retained raw sessions now count on their end day in
both totals and calendars; future compaction writes that same attribution
with measured pace and exact archived overlap proof. Older tombstones
still enforce idempotency but cannot prove their original contribution.

Legacy rollups remain visible in server totals. They make the new
snapshot response `complete: false`, so clients requiring an exact union
with local sessions must fall back to local-only statistics. Upgrading
cannot recover already discarded session timestamps or source-specific
pace. A later account timezone change likewise cannot rebucket archived
days; v2 records retain their original timezone and incompatible history
also makes snapshots incomplete.

Clients should negotiate `active_ms` before sending it, through
`GET /v1/insights/capabilities` with `read-insights`, or the
`session_active_ms` field on authenticated `GET /v1/token` without that
scope. No additional configuration enables the snapshot endpoint;
`ops.max_body_bytes` bounds its requests. Calendar chunks are limited to
4000 days and each evidence array to 10000 entries, not the server's
total retained history.

### Folder grants, migration 4 and migration 6

Read this before upgrading if you deliberately revoked folder access
from everybody.

Migration 4 made catalog visibility depend on a `user_folders` grant and
created none, so a server upgraded across it showed every account an
empty library and a Library page claiming no folders were watched. That
is issue #13. Migration 6 repairs it: when no grant exists anywhere in
the database, it grants every account every folder that exists at that
moment. A database where anybody holds any grant is left exactly as it
is.

The consequence to check before you upgrade: if you emptied
`user_folders` on purpose, migration 6 cannot tell your server from a
broken one, and access widens on the next start. Re-revoke afterwards,
from each account's page in the admin panel or with:

```
liseur-sync admin unassign-folder <user> <folder-id>
```

If you are already on migration 4 or 5 and stuck with an empty library,
you do not have to wait for the upgrade:

```
liseur-sync admin assign-all-folders <user>
```

A folder created from the admin panel is granted to the administrator
who added it. From the CLI, say who it is for:

```
liseur-sync admin add-folder -assign alice Books /srv/books
```

Compaction and session rollups delete old rows, and SQLite reuses those
freed pages for future writes, so steady-state growth is bounded. The
database file does not automatically shrink below its high-water size;
use the documented `VACUUM INTO` backup procedure if physical shrinking
is ever needed.
