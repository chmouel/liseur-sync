# 79. Run narration in Sync

Each Sync instance owns its configuration, provider credentials and job
cache. Alignment and translation run in the library process. A second
Sync instance can generate an audiobook from the EPUB with its own
OpenAI key. This lets a library delegate paid speech generation without
granting the worker access to library folders or reader sessions.

Readers can spend the configured budget on books they can open.
Private jobs bind to the reader, book and source digest. Recording
exports also bind to the recording revision. Sync checks access again
before releasing the result. A reader can attach a full recording only
through the existing [audiobook upload rules](0058-uploading-an-audiobook-onto-a-book.md).
The shared multilingual queue keeps its existing book-level ownership.

For each new audiobook, Sync probes workers in priority order with
their respective tokens. It selects the first server that accepts the
generation-only token and supports speech. With a configured list,
failure to find a worker leaves the book on the library server.

Before submitting paid work, Sync records a request ID, input digest,
worker URL and credential fingerprint. After an uncertain response it
looks up the request on that worker. Replaying a request with different
inputs is a conflict. Worker jobs belong to the issuing token and pause
when their lease expires. Renewal can resume a lease pause. A reader
pause requires an explicit resume.

Sync verifies the size, digest and audio of the downloaded M4B and
saves it locally before deleting the worker copy. The worker accepts
only authenticated uploads, with separate scopes for scripts and
audiobook generation. Incoming jobs run locally to prevent forwarding
loops.
