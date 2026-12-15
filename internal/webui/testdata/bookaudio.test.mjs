import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bookAt, coverageOf, withdrawal } from '../static/book-audio.js';

const mapping = {
  segments: [
    { a0: 0, a1: 60, b0: 0.1, b1: 0.5 },
    { a0: 60, a1: 120, b0: 0.5, b1: 1 },
  ],
};

test('a sitting that starts at the top of the audio starts at its first segment', () => {
  assert.equal(bookAt(mapping, 0), 0.1);
});

test('audio time interpolates within its segment, as the server does', () => {
  assert.ok(Math.abs(bookAt(mapping, 30) - 0.3) < 1e-9);
  assert.equal(bookAt(mapping, 60), 0.5);
});

test('the end stays short of finished unless the mapping is the full narrative', () => {
  assert.equal(bookAt(mapping, 120), 0.998);
  assert.equal(bookAt({ ...mapping, full_narrative: true }, 120), 1);
});

test('outside every segment there is no answer', () => {
  assert.ok(Number.isNaN(bookAt(mapping, 200)));
  assert.ok(Number.isNaN(bookAt(null, 10)));
});

test('a position mapped from a recording reports whether it spans the book', () => {
  assert.equal(coverageOf(mapping), 'partial');
  assert.equal(coverageOf({ ...mapping, full_narrative: true }), 'full');
  assert.equal(coverageOf(null), null);
});

test('listening again sends the act that takes back an unread choice', () => {
  const op = {
    op_id: 'p-1', work_id: 'w-1', client_ts: '2026-01-01T00:00:00Z',
    progression: 0.3, coverage: 'partial', edition_sha: 'sha',
  };
  assert.equal(withdrawal(op, ''), null);
  assert.equal(withdrawal(op, 'finished'), null);
  const act = withdrawal(op, 'unread');
  assert.equal(act.kind, 'status');
  assert.equal(act.reading_status, 'automatic');
  assert.equal(act.work_id, 'w-1');
  assert.equal(act.progression, 0.3);
  assert.equal(act.edition_sha, 'sha');
  assert.equal(act.locator, undefined);
  // The id is derived from the position, so a replayed push repeats the
  // same act rather than adding a second one.
  assert.equal(withdrawal(op, 'unread').op_id, act.op_id);
  assert.equal(act.op_id, 'unread:p-1');
});

test('the final transcript passage keeps its exact position and partial coverage', () => {
  const transcript = { ...mapping, transcribed: true };
  assert.ok(bookAt(transcript, 119.95) > 0.999);
  assert.equal(coverageOf(transcript), 'partial');
  assert.ok(Number.isNaN(bookAt(transcript, 120)));
});
