package store

// TranscribePairingSchema stores the token each liseur-transcribe server
// handed out when this instance paired with it, keyed by base URL.
const TranscribePairingSchema = `
CREATE TABLE transcribe_pairings (url TEXT PRIMARY KEY, token TEXT NOT NULL);
`
