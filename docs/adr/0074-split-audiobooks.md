# 74. Play a directory of tracks as one audiobook

Extends [ADR-0057](0057-native-watched-folder-audiobooks.md). Each dedicated
subdirectory of a plain watched folder can hold one recording. Its relative
directory path identifies it. A scan orders MP3, OGG and Opus filenames
numerically and treats each file as a chapter. An M4B in that directory
takes precedence. Calibre and file uploads keep their single-file rules.

The catalog stores the ordered file snapshots in a private `tracks_json`
column. Existing M4Bs get an empty list. The recording digest is SHA-256
of the ordered, binary SHA-256 file digests, the same identity Transcribe
uses. File timestamps stay outside the alignment key so touching a file
without changing its bytes preserves its transcript.

The player uses recording time for seeking, highlighting and progress.
It requests each track by index and uses file time inside the media
element. The server verifies both grants and the current link on every
request, then checks the selected file against its snapshot. Range
requests and ETags refer to that file alone. OPDS offers only single-file
downloads.

An unaligned track directory can play on the authenticated book page.
This preview writes no reading position or listening session. A chapter
match or imported transcript enables the reader and synced playback.
