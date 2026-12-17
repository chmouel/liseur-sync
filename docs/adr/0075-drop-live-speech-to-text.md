# ADR-0075: Drop live speech-to-text

- **Status:** Accepted
- **Date:** 2026-12-17
- **Supersedes:** [ADR-0063](0063-speech-to-text-has-its-own-section-and-page.md),
  and the stateless `[t - 10s, t]` refinement in
  [ADR-0057](0057-native-watched-folder-audiobooks.md)

## Context

ADR-0057 gave the reader a second way to place a listening position in
the book: `POST /v1/books/{id}/audio/locate` with `refine_stt: true`
sliced ten seconds of audio, transcribed it with an OpenAI-compatible
service, and matched the words against the mapped chapter. ADR-0063 gave
those settings their own `[speech_to_text]` section, `LISEUR_STT_*`
variables and admin page.

It never worked well enough to keep. Ten seconds of speech do not say
reliably where in a chapter they were spoken, so the match is ambiguous
whenever a phrase repeats, and a reader who seeks watches a position
estimate jump about between refinements. It also needs a transcription
credential and sends slices of somebody's audiobook to a third party,
for a result the reader then has to be told not to trust
("Using estimated position").

Meanwhile liseur-transcribe aligns a whole recording against the whole
book, offline, once, and the reader keeps verified passage timings. The
two features answer the same question; the one with the transcript
answers it better and needs nothing at the edge.

## Decision

**Live speech-to-text is removed from the server.**

- `[speech_to_text]`, `LISEUR_STT_*`, the admin page and its route, the
  `refine_stt` request field, and the `stt_enabled` / `stt_matched`
  response fields are gone. `audio/locate` keeps both directions, from
  chapter or transcript interpolation, and never refines.
- **A deployment that still carries the settings starts.** A
  `[speech_to_text]` table, the older `[audiobookshelf]` `stt_url`,
  `stt_api_key` and `stt_model`, and `LISEUR_STT_*` or
  `LISEUR_ABS_STT_*` are decoded and ignored, and one warning at startup
  names what was ignored. ADR-0063 refused those names; refusing them now
  would stop a working server over a section nothing reads.
- Saving another configuration section does not fail over the stale
  table, and leaves the operator's table where it is. An
  `[audiobookshelf]` save writes its retired keys back.
- **Nothing replaces it in the server.** Text-synced audio means a
  transcript: `[transcribe]` and `liseur-transcribe`.

## Consequences

- `docs/deployment.md` carries the upgrade note; the settings are safe to
  delete.
- A reader with an audio file and no transcript gets chapter
  interpolation, which is what the estimate always was.
- The slice, transcription and matching code went with it: `m4b` no
  longer writes audio clips, and the transcript-to-XHTML matcher that
  only served refinement is gone. The locator-text matcher that locate
  itself uses stays.
