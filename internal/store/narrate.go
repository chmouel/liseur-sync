package store

// NarratePairingSchema stores the token each liseur-narrate server
// handed out when this instance paired with it, keyed by base URL.
const NarratePairingSchema = `
CREATE TABLE narrate_pairings (url TEXT PRIMARY KEY, token TEXT NOT NULL);
`
