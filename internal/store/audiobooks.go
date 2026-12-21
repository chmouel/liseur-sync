package store

// RecordingRevisionSchema preserves the revision readers already have
// for each link when the server upgrades.
const RecordingRevisionSchema = `
ALTER TABLE audiobook_links ADD COLUMN recording_generation TEXT NOT NULL DEFAULT '';
ALTER TABLE audiobook_links ADD COLUMN recording_mapping_key TEXT NOT NULL DEFAULT '';
UPDATE audiobook_links SET recording_generation = generation, recording_mapping_key = mapping_key;
`
