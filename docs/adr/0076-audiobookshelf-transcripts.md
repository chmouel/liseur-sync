# 76. Require a transcript for Audiobookshelf sync

Accepted. Supersedes the mapping and completion rules in ADR-0055.
ADR-0072 is already superseded.

Chapter numbers and percentages can place a listener in a different
passage when editions differ. A link identifies the recording. Only
a generated or uploaded transcript supplies positions. An unmapped gap
leaves the reader in place, and the transcript alone cannot prove completion.

The service enforces this on link creation and on each poll. The first
successful revalidation discards an old chapter or percentage mapping,
including any offset. The link and imported history survive. Position
exchange and new session imports wait for a transcript. A current
transcript keeps syncing without another confirmation.

The book page offers generation and upload. The Audiobookshelf list
must show links awaiting a transcript even before the first poll.
