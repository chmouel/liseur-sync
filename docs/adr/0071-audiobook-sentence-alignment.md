# 71. Prepare audiobook sentence timings on demand

Superseded by [Audiobook transcripts](../DESIGN.md#75-audiobook-transcripts).

A reader chooses an active local M4B on the book page. Preparation never creates a playback session,
advances a cursor or changes either file. The Go server owns authorization,
the canonical EPUB text and the durable queue. A private worker receives
only that text and the selected audio. It returns sentence indexes and
time intervals. No client needs worker credentials.

Cache by reader, book, edition digest, recording identity and revision,
language, manifest and model version. An active lease also requires the
original link generation. A completed map can survive remapping only after
the current binding and access have been verified again. Source changes,
revocation and cancellation fence late writes. No job alters sync history.

Offsets are UTF-16 in visible, NFC-normalized text per spine resource.
A client verifies each quote and its context before following it. Gaps
carry no implied position. The web reader uses prepared native maps and
stops live speech refinement in this mode. Audiobookshelf playback stays
with direct clients. Its bridge remains the sole importer of those sessions.

The additive migration stores jobs and compact maps alongside the catalog.
The worker is optional. Its CPU model warms before claiming work. Changing
the model, extraction or matching rules requires a new algorithm version.
