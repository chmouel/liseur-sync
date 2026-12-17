# 77. Authorize integration settings with the admin session

Accepted. Applies to mirrors, Audiobookshelf, Spotify and Transcribe.

Testing and saving an integration can take several attempts. A signed-in
administrator may test, save or remove an integration without entering
the account password again. Each form still requires the session CSRF
token and the server audits configuration changes.

Anyone controlling an admin session can therefore redirect a connection
or change where book data is sent. Protect the session as carefully as
the integration credentials. The account and invite protections in
ADR-0013 still apply.

The forms and handlers enforce the same rule. Tests must cover successful
changes without a password, refusal of non-admin requests and forged
forms, and the audit trail.
