# 78. Include attached recordings in catalog changes

A reader can browse books with audio before downloading them. Catalog
pages report `has_audiobook` from a batch lookup of local recordings
and the reader's Audiobookshelf links. A transcript is optional.
Playback still checks the current files, account and permissions.

The catalog tracks changes to recordings separately from EPUB edits.
A local attachment requires both folder grants. Audiobookshelf link
changes affect only their owner's catalog. The first sync after upgrade
or a change in Audiobookshelf access refreshes cached cards in full.
