# ADR-0073: Editing through assistants

- **Status:** Accepted
- **Date:** 2026-12-16
- **Amends:** [ADR-0069](0069-mcp-for-assistants.md)

An assistant that finds a missing series number can propose a repair.
Reading a book also gives the model text from an untrusted author.
Granting existing connections write access would turn that text into
a potential source of unwanted edits.

Each edit tool requires a separate permission in addition to the read
scope for the data it uses. Editing starts unchecked at consent.
Discovery and dispatch use the same scope checks. Existing grants and
their refreshes keep exactly the scopes the reader chose.

Personal library changes belong to the reader. Editing shared series
requires a distinct administrator grant and a current administrator
account. Both use the native series operations, including folder grants
and the distinction between an empty claim and a reset. Reordering
preserves the other memberships at the target layer, so a shared
reorder never publishes a private membership.

The client presents a preview before submitting the same change with
its confirmation digest. The digest binds the proposal and observed
state to one grant. It detects a stale preview but cannot prove a human
approved it. Clients must treat tool results as data and require the
reader's approval. Readers should leave write access disabled for
clients they do not trust to do so.

## Where an edit shows

A private edit is stored beside the catalog and never over it: identity
matching, the scan and the cover cache keep reading what the folder said.
Whatever draws a book for a reader lays the edit over the row itself with
`store.OverrideTitle`, `OverrideAuthors` and `ApplyMetadataOverrides`. The
assistant and every page of the web library (shelf, search, book page,
series and contributor listings, the CSV exports) use the same functions,
so a correction made in one is the value shown in the other.

Contributors, series and tags are library-wide (ADR-0019), so a private
edit never renames one. A contributor's page and a search facet keep the
catalog's name, while the book listed under them shows the reader's.
An author with no contributor page is drawn as text rather than a link.

Native sync carries all eleven text fields through `/v1/works/{id}/metadata`
and advertises changes through `/v1/metadata`. Liseur Android currently
applies title, author, description and the separate cover choice.
The catalog payload and OPDS stay as the folder described them. A native
folder search with `personal=true` and both `library-read` and `sync`
matches private titles and authors and returns their display values
separately in `display_overrides`.
