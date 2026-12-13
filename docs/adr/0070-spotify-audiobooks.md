# 0070. Spotify bookmarks and explicit playback

Each reader pairs a catalog book with a Spotify audiobook. Folder grants
apply on every read. A new pairing clears the cached timeline. A changed
EPUB digest or ordered chapter ID/duration list invalidates corrections.
Disconnect removes all pairings and the encrypted refresh credential.
Positions already appended belong to the reader's work history.

The EPUB coordinate is the native operation's progression. The server
uses the same Readium resource spans as the local audiobook player to
produce a locator. A separate word count would change the coordinate
used by existing clients. Default mapping is proportional, with strictly
ordered corrections between the two editions. A correction records the
reading op sequence, progression and absolute audio milliseconds.
The existing table-of-contents preview is optional. A shared chapter
number alone cannot establish that an edition is unabridged.

Hourly polling checks active readings. Spotify supplies no reliable
bookmark time, so the first sample establishes a baseline. A matching
player item takes priority. Otherwise compare chapter bookmarks, using
the furthest evidence when recency is ambiguous. A chapter transition,
completion or three minutes of cumulative forward movement can append
a position. A transaction checks the pairing, observation, grant, edition
and work head before committing both the observation and the native op.
No sessions, pages or duration are inferred. Only a reader action can
start playback or request an earlier position.

## Personal Web API feasibility, December 2026

The [Personal changelog](https://developer.spotify.com/personal/documentation/web-api/references/changes/december-2026)
renames Development Mode. These are documented Personal routes. No live
account or entitlement was tested.

| Route | Scope and use |
| --- | --- |
| [GET /me](https://developer.spotify.com/personal/documentation/web-api/reference/get-current-users-profile) | Profile data is unnecessary for linking. |
| [GET /me/audiobooks](https://developer.spotify.com/personal/documentation/web-api/reference/get-users-saved-audiobooks) | user-library-read, saved editions first |
| [GET /search](https://developer.spotify.com/personal/documentation/web-api/reference/search) | type=audiobook, market dependent |
| [GET /audiobooks/{id}](https://developer.spotify.com/personal/documentation/web-api/reference/get-an-audiobook) | Validate a selected edition. No documented ISBN field. |
| [GET /audiobooks/{id}/chapters](https://developer.spotify.com/personal/documentation/web-api/reference/get-audiobook-chapters) and [GET /chapters/{id}](https://developer.spotify.com/personal/documentation/web-api/reference/get-a-chapter) | duration_ms and, with user-read-playback-position, resume_point.fully_played and resume_point.resume_position_ms. Refresh pages for bookmarks and cache the result for display and calibration. |
| [GET /me/player](https://developer.spotify.com/personal/documentation/web-api/reference/get-information-about-the-users-current-playback) and [GET /me/player/devices](https://developer.spotify.com/personal/documentation/web-api/reference/get-a-users-available-devices) | user-read-playback-state. No device selection required. |
| [PUT /me/player/play](https://developer.spotify.com/personal/documentation/web-api/reference/start-a-users-playback) | user-modify-playback-state, Premium and an available player. |

Spotify documents track URIs for playback. Its chapter examples include
episode URIs, but acceptance by the player and seeking on an episode
link are unconfirmed. On failure show the chapter, timestamp and link.
After opening Spotify the reader can retry. There is no background play,
audio download or silent write to a Spotify bookmark.
