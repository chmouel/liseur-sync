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
