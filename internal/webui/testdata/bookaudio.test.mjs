import { test } from 'node:test';
import assert from 'node:assert/strict';
import { attachBookAudio, audioActivityReporter, bookAt, coverageOf, withdrawal } from '../static/book-audio.js';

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

test('audioActivityReporter enforces playback guards, 15s throttling, and force bypass', async () => {
  let now = 1000;
  const sent = [];
  const audio = { currentTime: 42.345, seeking: false, error: null, ended: false };
  const reporter = audioActivityReporter({
    audio,
    now: () => now,
    send: (body) => {
      sent.push(body);
      return Promise.reject(new Error('offline'));
    },
  });

  // No info loaded yet -> inert.
  assert.equal(reporter.report(), false);
  assert.equal(sent.length, 0);

  // Alignment disabled -> inert.
  reporter.setInfo({ alignment_enabled: false, audiobook: { id: 'ab-1', content_sha256: 'rev-1' } });
  assert.equal(reporter.report(true), false);
  assert.equal(sent.length, 0);

  // Missing audiobook metadata -> inert.
  reporter.setInfo({ alignment_enabled: true });
  assert.equal(reporter.report(true), false);
  assert.equal(sent.length, 0);

  // Enabled with valid metadata -> reports rounded ms.
  reporter.setInfo({ alignment_enabled: true, audiobook: { id: 'ab-1', content_sha256: 'rev-1' } });
  assert.equal(reporter.report(), true);
  assert.deepEqual(sent, [{ recording_id: 'ab-1', source_revision: 'rev-1', audio_ms: 42345 }]);

  // Throttled within 15s unless forced.
  now += 14999;
  audio.currentTime = 57;
  assert.equal(reporter.report(), false);
  assert.equal(sent.length, 1);

  // Periodic report fires once 15s has elapsed.
  now += 1;
  assert.equal(reporter.report(), true);
  assert.equal(sent.length, 2);
  assert.equal(sent[1].audio_ms, 57000);

  // Force bypasses the 15s throttle and resets the throttle window.
  now += 2000;
  audio.currentTime = 59.5;
  assert.equal(reporter.report(true), true);
  assert.equal(sent.length, 3);
  assert.equal(sent[2].audio_ms, 59500);
  now += 14000;
  assert.equal(reporter.report(), false);
  assert.equal(sent.length, 3);

  // Playback guards skip seeking, error, ended, and non-finite/negative times.
  for (const mutate of [
    () => { audio.seeking = true; },
    () => { audio.error = { code: 2 }; },
    () => { audio.ended = true; },
    () => { audio.currentTime = NaN; },
    () => { audio.currentTime = Infinity; },
    () => { audio.currentTime = -1; },
  ]) {
    Object.assign(audio, { currentTime: 60, seeking: false, error: null, ended: false });
    mutate();
    assert.equal(reporter.report(true), false);
  }
  assert.equal(sent.length, 3);
});

class EventTargetStub {
  listeners = new Map();
  addEventListener(type, fn, options = {}) {
    const list = this.listeners.get(type) || [];
    list.push({ fn, once: !!options.once });
    this.listeners.set(type, list);
  }
  removeEventListener(type, fn) {
    this.listeners.set(type, (this.listeners.get(type) || []).filter((e) => e.fn !== fn));
  }
  async emit(type, event = {}) {
    for (const entry of [...(this.listeners.get(type) || [])]) {
      if (entry.once) this.removeEventListener(type, entry.fn);
      await entry.fn(event);
    }
  }
}

const flush = async () => { for (let i = 0; i < 20; i++) await Promise.resolve(); };
const jsonResp = (data, status = 200) => new Response(JSON.stringify(data), {
  status,
  headers: { 'Content-Type': 'application/json' },
});

test('inline book player reports playhead activity on playback, seek, pause, hide, and pagehide', async () => {
  const saved = {
    document: globalThis.document,
    window: globalThis.window,
    location: globalThis.location,
    localStorage: globalThis.localStorage,
    fetch: globalThis.fetch,
    performance: globalThis.performance,
    setInterval: globalThis.setInterval,
    clearInterval: globalThis.clearInterval,
  };

  let clock = 50000;
  const activityCalls = [];
  const doc = new EventTargetStub();
  doc.visibilityState = 'visible';
  doc.hidden = false;
  doc.title = 'Book';
  const win = new EventTargetStub();
  const audio = Object.assign(new EventTargetStub(), {
    currentTime: 0, duration: 300, paused: true, muted: false, seeking: false, ended: false, error: null, playbackRate: 1,
    play() { this.paused = false; return Promise.resolve(); },
    pause() { this.paused = true; },
  });
  const section = Object.assign(new EventTargetStub(), {
    dataset: {
      bookAudio: 'book-42',
      apiBase: 'https://sync.example/',
      tokenUrl: 'https://sync.example/ui/reader/token',
      csrf: 'csrf-tok',
      duration: '300',
    },
    querySelector(sel) { return sel === '#reader-audio-el' ? audio : null; },
  });

  globalThis.document = doc;
  globalThis.window = win;
  globalThis.location = { hash: '' };
  globalThis.localStorage = { getItem: () => null, setItem: () => {} };
  globalThis.performance = { now: () => clock };
  globalThis.setInterval = () => 1;
  globalThis.clearInterval = () => {};
  globalThis.fetch = async (url, init = {}) => {
    const s = String(url);
    if (s.endsWith('/ui/reader/token')) return jsonResp({ token: 'tok-1' });
    if (s.endsWith('/v1/token')) return jsonResp({ account_id: 'u1', device_id: 'web', session_active_ms: true });
    if (s.endsWith('/v1/books/book-42/audio/info')) {
      return jsonResp({
        book_id: 'book-42',
        alignment_enabled: true,
        audiobook: { id: 'ab-9', content_sha256: 'sha-audio', duration_seconds: 300 },
        mapping: { segments: [{ a0: 0, a1: 300, b0: 0, b1: 1 }], full_narrative: true },
        audio_time: null,
        progression: 0,
      });
    }
    if (s.endsWith('/v1/books/book-42/resolve')) return jsonResp({ work_id: 'w-1' });
    if (s.endsWith('/v1/books/book-42/audio/activity')) {
      activityCalls.push({ method: init.method, keepalive: init.keepalive, body: JSON.parse(init.body) });
      return new Response(null, { status: 204 });
    }
    if (s.endsWith('/v1/books/book-42/audio/locate')) {
      return jsonResp({ direction: 'audio_to_book', audio_time: audio.currentTime, progression: 0.2, locator: { href: 'ch1.xhtml' } });
    }
    if (s.endsWith('/v1/ops') || s.endsWith('/v1/sessions')) return jsonResp({});
    throw new Error('unexpected fetch: ' + s);
  };

  try {
    attachBookAudio(section);
    audio.paused = false;
    audio.currentTime = 30.2;
    await audio.emit('play');
    await flush();
    await audio.emit('playing');
    await audio.emit('timeupdate');
    await flush();

    assert.equal(activityCalls.length, 1);
    assert.equal(activityCalls[0].method, 'POST');
    assert.equal(activityCalls[0].keepalive, true);
    assert.deepEqual(activityCalls[0].body, {
      recording_id: 'ab-9',
      source_revision: 'sha-audio',
      audio_ms: 30200,
    });

    // Periodic timeupdate within 15s is throttled; after 15s it reports again.
    clock += 5000;
    audio.currentTime = 35.2;
    await audio.emit('timeupdate');
    await flush();
    assert.equal(activityCalls.length, 1);

    clock += 10000;
    audio.currentTime = 45.2;
    await audio.emit('timeupdate');
    await flush();
    assert.equal(activityCalls.length, 2);
    assert.equal(activityCalls[1].body.audio_ms, 45200);

    // Seek end force-reports immediately within the throttle window.
    clock += 1000;
    audio.currentTime = 120;
    await audio.emit('seeked');
    await flush();
    assert.equal(activityCalls.length, 3);
    assert.equal(activityCalls[2].body.audio_ms, 120000);

    // Hiding the page while playing force-reports with keepalive.
    clock += 1000;
    audio.currentTime = 121;
    doc.visibilityState = 'hidden';
    doc.hidden = true;
    await doc.emit('visibilitychange');
    await flush();
    assert.equal(activityCalls.length, 4);
    assert.equal(activityCalls[3].body.audio_ms, 121000);

    // pagehide while playing force-reports with keepalive.
    clock += 1000;
    audio.currentTime = 122;
    await win.emit('pagehide');
    await flush();
    assert.equal(activityCalls.length, 5);
    assert.equal(activityCalls[4].body.audio_ms, 122000);

    // Pause force-reports immediately, and hiding while already paused does not duplicate.
    clock += 1000;
    audio.paused = true;
    audio.currentTime = 123;
    await audio.emit('pause');
    await flush();
    assert.equal(activityCalls.length, 6);
    assert.equal(activityCalls[5].body.audio_ms, 123000);

    clock += 1000;
    await doc.emit('visibilitychange');
    await flush();
    assert.equal(activityCalls.length, 6);
  } finally {
    Object.assign(globalThis, saved);
  }
});
