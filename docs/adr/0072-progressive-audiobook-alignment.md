# 72. Match audiobook passages around recent activity

Superseded by [Audiobook transcripts](../DESIGN.md#75-audiobook-transcripts).

Extends ADR-0071. When the private worker is configured, the server
schedules bounded searches for active local M4B pairings. Audiobookshelf
links use percentage sync and never enter the preparation queue.
A reader can request one immediately. Both use the same queue and
authorization checks. Only workers advertising window support can claim
these jobs. The database migration keeps older preparations and adds queue priority
and per-reader activity state on both databases.

A window receives the EPUB sentence manifest and at most five 30-second
excerpts. For reading, use chapter estimates and nearby timed sentences
to find the requested phrase. For listening, require a cue covering the
requested millisecond. Leave silence and unrecognized passages unmapped.
The result is a cache of verified intervals. It cannot advance a cursor,
create a session or switch the player into full-book highlighting.
Existing position exchanges may use a verified interval when translating
between the two formats.
