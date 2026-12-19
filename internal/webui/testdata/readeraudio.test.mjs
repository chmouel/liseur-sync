import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createContext, runInContext } from "node:vm";
import {
  openSession, resolveListeningCheckpointFraction, resolveSessionEndFraction,
  planAudioTicketRefresh,
} from "../static/reader-session.js";
import * as narrationModule from "../static/reader-narration.js";
import { sectionHrefIn } from "../static/reader-restore.js";
import { recordingClock, seekScrubber } from "../static/audio-seek.js";
import { screenWakeLock } from "../static/audio-wake-lock.js";
import {
  installMediaSession, updateMediaPosition, setMediaPlaybackState, clearMediaSession,
} from "../static/audio-media-session.js";

const source = readFileSync(new URL("../static/reader-app.js", import.meta.url), "utf8");
const deferred = () => {
  let resolve;
  const promise = new Promise(done => { resolve = done; });
  return { promise, resolve };
};
const flush = async () => {
  for (let i = 0; i < 20; i++) await Promise.resolve();
};

class Element {
  hidden = false;
  value = "1";
  classList = { toggle() {} };
  listeners = new Map();
  attributes = new Map();
  textContent = "";
  setAttribute(name, value) { this.attributes.set(name, value); }
  addEventListener(type, fn, options = {}) {
    const entries = this.listeners.get(type) || [];
    entries.push({ fn, once: options.once });
    this.listeners.set(type, entries);
  }
  removeEventListener(type, fn) {
    this.listeners.set(type, (this.listeners.get(type) || []).filter(entry => entry.fn !== fn));
  }
  async emit(type) {
    for (const entry of [...(this.listeners.get(type) || [])]) {
      if (entry.once) this.removeEventListener(type, entry.fn);
      await entry.fn();
    }
  }
}

function player({ wakeLock } = {}) {
  const audio = new Element();
  Object.assign(audio, {
    currentTime: 200, duration: 1000, paused: true, ended: false, seeking: false,
    readyState: 0, playbackRate: 1, playCalls: 0,
    async play() { this.playCalls++; this.paused = false; },
    pause() { this.paused = true; },
  });
  let src = "";
  Object.defineProperty(audio, "src", {
    get: () => src,
    set(value) { src = value; audio.currentTime = 0; audio.readyState = 0; },
  });
  const clock = { now: 0 };
  const mediaSession = new Element();
  mediaSession.playbackState = "none";
  mediaSession.setActionHandler = function () {};
  mediaSession.setPositionState = function () {};
  const navigations = [];
  const errors = [];
  let scheduledPushes = 0;
  let timerID = 0;
  const timers = new Map();
  const context = createContext({
    openSession, resolveListeningCheckpointFraction, resolveSessionEndFraction,
    planAudioTicketRefresh, AbortController, AbortSignal, URL, console,
    ...narrationModule, sectionHrefIn,
    // screenWakeLock() is called by the reader itself, so a test that
    // wants to watch the lock pass a factory that hands back one lock.
    recordingClock, seekScrubber, screenWakeLock: wakeLock || screenWakeLock,
    installMediaSession, updateMediaPosition, setMediaPlaybackState, clearMediaSession,
    // The page's Media Session, which the reader reports playback on.
    navigator: { mediaSession: mediaSession },
    setTimeout(fn, ms) { const id = ++timerID; timers.set(id, { fn, ms }); return id; },
    clearTimeout(id) { timers.delete(id); },
    performance: { now: () => clock.now },
    document: { hidden: false },
    window: { location: { href: "https://books.test/ui/reader/b" } },
    location: { href: "https://books.test/ui/reader/b" },
    cfg: { bookID: "b", apiBase: "https://books.test/", offline: false },
    workID: "w", ready: true, restoring: false, offlineInvalidated: false,
    offlineContext: null, sessionOwner: false, offlineCheckpoint: null,
    here: { fraction: 0.8 }, readingDirty: false, activityGeneration: 0,
    interactionPending: false, leaving: false,
    finite: Number.isFinite, opID: () => "session",
    checkpointSession() {}, pushSession() {}, schedulePush() { scheduledPushes++; },
    catchup: { moved() {} }, hideCatchup() {},
    say: message => errors.push(message),
    auth: { identity: () => ({ supportsActiveMs: true }), refreshBefore() {}, responseCurrent: () => true },
    api: async () => ({
      ok: true,
      json: async () => ({
        stream_url: "/v1/books/b/audio/stream/t",
        expires_at: new Date(Date.now() + 3600000).toISOString(),
      }),
    }),
    editionSHA: () => "edition",
    startCandidates: op => [op.locator],
    withAnchor: locator => locator,
    bookTitle: () => "Book",
    bookAuthor: () => "Author",
    sectionProgression: location => location.sectionFraction || 0,
    view: {
      book: { sections: [{ id: "page.xhtml" }] },
      resolveNavigation: async target => target,
      renderer: { goTo: async target => navigations.push(target) },
    },
    audioEl: audio,
    audioPanelView: { opens: [], setOpen(open) { this.opens.push(open); } },
  });
  for (const name of [
    "audioToggleBtn", "audioBar", "audioPlayBtn",
    "audioBackBtn", "audioFwdBtn", "audioChapterLabel", "audioCurrentLabel",
    "audioDurationLabel", "audioSeekInput", "audioRateSelect", "audioFollowBtn",
    "audioFromPageBtn", "audioToAudioBtn", "audioCloseBtn", "audioHighlightBtn",
  ]) context[name] = new Element();
  const run = script => runInContext(script, context);
  run(source.slice(source.indexOf("function locatorFor(location)"), source.indexOf("// withAnchor describes")));
  run(source.slice(source.indexOf("let session = null;"), source.indexOf("function checkpointSession()")));
  run(source.slice(source.indexOf("function noteActivity()"), source.indexOf("// noteProgress follows")));
  run(source.slice(source.indexOf("async function endSession("), source.indexOf("let sessionsInFlight")));
  run(source.slice(source.indexOf("let audioTicketTimer = null;")));
  run(`audioInfo = {
    audio_time: 200,
    mapping: {
      segments: [{ a0: 0, a1: 1000, b0: 0, b1: 1, href: "chapter.xhtml" }],
      resources: [{ href: "chapter.xhtml", start: 0, end: 1 }],
      full_narrative: true
    }
  };`);
  return {
    audio, clock, context, navigations, errors, timers, run, mediaSession,
    get scheduledPushes() { return scheduledPushes; },
  };
}

test("a manual page turn cancels an audio navigation still resolving", async () => {
  const p = player();
  const held = deferred();
  p.context.view.resolveNavigation = () => held.promise;
  const navigation = p.run('navigateToAudioTarget({ href: "chapter.xhtml" }, 0.2)');
  p.run("noteNavigation()");
  held.resolve({ href: "chapter.xhtml" });
  assert.equal(await navigation, false);
  assert.equal(p.run("followAudio"), false);
  assert.equal(p.navigations.length, 0);
});

test("opening the player selects the current page's track with the first ticket", async () => {
  const p = player();
  p.run(`audioInfo.audiobook = {
    snapshot: "pinned", duration_seconds: 1000, split: true, track_starts: [0, 500000]
  }`);
  p.context.audioBar.hidden = true;
  const requests = [];
  p.context.api = async (path, options) => {
    requests.push({ path, body: JSON.parse(options.body) });
    return { ok: true, json: async () => ({
      stream_url: "/v1/books/b/audio/stream/t", audio_time: 620,
      expires_at: new Date(Date.now() + 3600000).toISOString(),
    }) };
  };
  const open = p.context.audioToggleBtn.emit("click");
  await flush();
  assert.match(p.audio.src, /track=1$/);
  p.audio.readyState = 1;
  await p.audio.emit("loadedmetadata");
  await open;
  assert.equal(p.audio.currentTime, 120);
  assert.equal(requests.length, 1);
  assert.equal(requests[0].body.locator.href, "page.xhtml");
});

test("ticket replacement ignores the temporary zero position until metadata restores the playhead", async () => {
  const p = player();
  const mint = p.run("mintAudioTicket(true)");
  await flush();
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.length, 0, "loading a replacement source must not navigate to the beginning");
  p.audio.readyState = 1;
  await p.audio.emit("loadedmetadata");
  assert.equal(await mint, true);
  assert.equal(p.audio.currentTime, 200);
});

test("the reader can finish downloading a transcript after a 30-second API timeout would have expired", async () => {
  const p = player();
  p.context.catalogHasAudio = false;
  p.context.catalogHasAudiobookshelf = true;
  p.context.AbortSignal = { timeout: ms => ({ deadline: p.clock.now + ms }) };
  p.context.api = async (_, { signal = p.context.AbortSignal.timeout(30000) } = {}) => ({
    ok: true,
    async json() {
      p.clock.now += 45000;
      if (p.clock.now >= signal.deadline) throw new Error("download timed out");
      return { audiobook: { id: "shelf", snapshot: "pinned" } };
    },
  });
  await p.run("loadAudiobook()");
  assert.equal(p.run("audioInfo?.audiobook?.id"), "shelf");
});

test("the reader tries Audiobookshelf if the local recording disappears after resolve", async () => {
  const p = player();
  p.context.catalogHasAudio = p.context.catalogHasAudiobookshelf = true;
  const requests = [];
  p.context.api = async path => {
    requests.push(path);
    if (path.endsWith("/info")) return { ok: false, status: 404 };
    return { ok: true, json: async () => ({ audiobook: { id: "shelf", snapshot: "pinned" } }) };
  };
  await p.run("loadAudiobook()");
  const info = "v1/books/b/audio/info";
  assert.deepEqual(requests, [info, info + "?source=audiobookshelf"]);
  assert.equal(p.run("readerAudioURL('ticket')"), "v1/books/b/audio/ticket?source=audiobookshelf&snapshot=pinned");
});

test("Audiobookshelf seeks by transcript track starts independently of chapters", async () => {
  const p = player();
  p.run(`audioInfo.audiobook = {
    snapshot: "pinned", duration_seconds: 1000, split: true,
    track_starts: [0, 199970], chapters: [{start: 0}, {start: 300}]
  }`);
  const mint = p.run("mintAudioTicket(true)");
  await flush();
  p.audio.readyState = 1;
  await p.audio.emit("loadedmetadata");
  assert.equal(await mint, true);
  assert.equal(new URL(p.audio.src).searchParams.get("track"), "1");
  assert.ok(Math.abs(p.audio.currentTime - 0.03) < 1e-6);
  assert.equal(p.run("playhead.currentTime"), 200);
});

test("stalled network fetch does not stop accounting while buffered audio is still playing", async () => {
  const p = player();
  p.audio.paused = false;
  await p.audio.emit("play");
  assert.equal(p.context.audioPlayBtn.attributes.get("aria-label"), "Pause audiobook");
  assert.equal(p.context.audioPlayBtn.attributes.get("data-playing"), "true");
  await p.audio.emit("playing");
  p.clock.now = 10000;
  await p.audio.emit("stalled");
  p.clock.now = 20000;
  await p.audio.emit("waiting");
  assert.equal(p.run("session.checkpoint().activeMs"), 20000);
  await p.audio.emit("pause");
  assert.equal(p.context.audioPlayBtn.attributes.get("aria-label"), "Play audiobook");
  assert.equal(p.context.audioPlayBtn.attributes.get("data-playing"), "false");
});

test("the player uses API segment keys and resource coordinates rather than chapter coordinates", () => {
  const p = player();
  p.run(`audioInfo.mapping.segments = [
    { a0: 0, a1: 500, b0: 0, b1: 0.5, href: "chapter.xhtml" },
    { a0: 500, a1: 1000, b0: 0.5, b1: 1, href: "chapter.xhtml" }
  ];`);
  let mapped = p.run("audioTimeToBook(750)");
  assert.equal(mapped.progression, 0.75);
  assert.equal(mapped.chapterProgress, 0.75);
  p.run(`audioInfo.mapping.resources = [
    { href: "chapter.xhtml", start: 0, end: 0.6 },
    { href: "continuation.xhtml", start: 0.6, end: 1 }
  ];`);
  mapped = p.run("audioTimeToBook(800)");
  assert.equal(mapped.href, "continuation.xhtml");
  assert.ok(Math.abs(mapped.chapterProgress - 0.5) < 1e-10);
  assert.equal(p.run("audioTimeToBook(1100)"), null);
});

test("closing the player finalizes listening and resumes reading accounting", async () => {
  for (const control of ["audioCloseBtn", "audioToggleBtn"]) {
    const p = player();
    p.audio.paused = false;
    await p.audio.emit("play");
    await p.audio.emit("playing");
    assert.equal(p.run("session.mode"), "listening");
    p.clock.now = 15000;
    await p.context[control].emit("click");
    await flush();
    assert.equal(p.run("session && session.mode"), "reading", control);
    assert.equal(p.run("unsent.length"), 1, control);
    assert.equal(p.run("unsent[0].mode"), "listening", control);
  }
});

test("closing the player while a replacement loads prevents playback from resuming", async () => {
  const p = player();
  p.audio.paused = false;
  p.run("audioWantsPlay = true");
  const mint = p.run("mintAudioTicket(true)");
  await flush();
  await p.context.audioCloseBtn.emit("click");
  p.audio.readyState = 1;
  await p.audio.emit("loadedmetadata");
  assert.equal(await mint, true);
  assert.equal(p.audio.playCalls, 0);
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.length, 0);
});

test("listening with followAudio disabled still records mapped playback positions without moving the page", async () => {
  const p = player();
  p.run("setFollowAudio(false)");
  p.audio.paused = false;
  p.audio.currentTime = 350;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.length, 0, "text view must not navigate while followAudio is disabled");
  assert.equal(p.run("readingDirty"), true);
  assert.equal(p.scheduledPushes, 1);
  assert.deepEqual(JSON.parse(p.run("JSON.stringify(pendingPositionLocator())")), {
    href: "chapter.xhtml",
    type: "application/xhtml+xml",
    title: "Book",
    locations: {
      fragments: [],
      progression: 0.35,
      totalProgression: 0.35,
    },
  });

  // Pausing neither moves the page nor asks the server where it is: the
  // mapped locator from the timeline is what is flushed, and it is the one
  // already recorded, so the push it schedules carries the same position.
  p.audio.paused = true;
  await p.audio.emit("pause");
  await flush();
  assert.equal(p.navigations.length, 0);
  assert.equal(p.scheduledPushes, 2);
  assert.equal(p.run("locatorMatchesCurrentPosition(pendingPositionLocator())"), true);

  // A subsequent manual page turn clears the audio locator so pushPosition records the rendered page.
  p.run("audioSyncLocator = null");
  assert.deepEqual(JSON.parse(p.run("JSON.stringify(pendingPositionLocator())")), {
    href: "page.xhtml",
    type: "application/xhtml+xml",
    title: "Book",
    locations: {
      fragments: [],
      progression: 0,
      totalProgression: 0.8,
      position: 1,
    },
  });
});

test("a pause below the timeline's save threshold still flushes the mapped position", async () => {
  const p = player();
  p.run("setFollowAudio(false)");
  p.audio.paused = false;
  await tick(p, 200);
  // 201s of a 1000s recording is 0.001 of the book, under the 0.003 a
  // timeupdate needs before it saves anything.
  await tick(p, 201);
  assert.equal(p.run("audioLastSyncedProg"), 0.2);
  p.audio.paused = true;
  await p.audio.emit("pause");
  await flush();
  assert.equal(p.run("audioLastSyncedProg"), 0.201);
  const locator = JSON.parse(p.run("JSON.stringify(pendingPositionLocator())"));
  assert.equal(locator.href, "chapter.xhtml");
  assert.equal(locator.locations.progression, 0.201, "the chapter position is flushed too");
  assert.equal(locator.locations.totalProgression, 0.201);
});

test("jumping to the audio while paused navigates with the highlight off", async () => {
  const p = player();
  narrated(p);
  p.run("setAudioHighlight(false)");
  await p.context.audioToAudioBtn.emit("click");
  await flush();
  assert.equal(p.navigations.length, 1);
  assert.equal(p.navigations[0].href, "chapter.xhtml");
  assert.equal(p.navigations[0].locations.progression, 0.2);
});

test("jumping to the audio while paused reaches a chapter that is not on screen", async () => {
  const p = player();
  narrated(p);
  p.context.view.spokenDocument = () => null;
  await p.context.audioToAudioBtn.emit("click");
  await flush();
  assert.equal(p.navigations.length, 1);
  assert.equal(p.navigations[0].href, "chapter.xhtml");
  assert.equal(p.navigations[0].locations.progression, 0.2);
});

test("an expired reading credential cannot install a delayed stream ticket", async () => {
  const p = player();
  const held = deferred();
  p.context.api = () => held.promise;
  const mint = p.run("mintAudioTicket()");
  p.context.ready = false;
  held.resolve({ ok: true, json: async () => ({ stream_url: "/audio" }) });
  assert.equal(await mint, false);
  assert.equal(p.audio.src, "");
});

test("rapid forward skips catch up after an obsolete page turn finishes, even while paused", async () => {
  const p = player();
  const { state } = narrated(p);
  state.visible = () => false;
  const held = deferred();
  p.context.view.renderer.goTo = async target => {
    p.navigations.push(target);
    if (p.navigations.length === 1) await held.promise;
  };
  const first = p.run('navigateToAudioTarget({ href: "chapter.xhtml", locations: { progression: 0.2 } }, 0.2)');
  await flush();
  for (let i = 0; i < 3; i++) {
    await p.context.audioFwdBtn.emit("click");
    p.audio.seeking = true;
    await p.audio.emit("seeking");
    p.audio.seeking = false;
    await p.audio.emit("seeked");
    await p.audio.emit("timeupdate");
  }
  held.resolve();
  await first;
  await flush();
  const index = p.run('chapterIndex(view.spokenDocument("chapter.xhtml"), narrationIndexes)');
  const offset = narrationModule.offsetOfFraction(index, 0.29);
  assert.equal(p.navigations.length, 2);
  assert.equal(p.navigations.at(-1).locations.progression, offset / index.text.length);
});

test("following audio turns pages on fine chapter progression deltas even in multi-hour books", async () => {
  const p = player();
  // Simulate a 20-chapter book where this chapter spans only 5% of total book progression,
  // and the audio segment is 1000s long (so 12s of audio is 0.0006 of the chapter, < 0.003 of the book).
  p.run(`audioInfo.mapping = {
    segments: [{ a0: 0, a1: 1000, b0: 0.10, b1: 0.15, href: "chapter.xhtml" }],
    resources: [{ href: "chapter.xhtml", start: 0.10, end: 0.15 }],
    full_narrative: true
  };`);
  p.audio.paused = false;
  p.audio.currentTime = 100;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.length, 1);

  // Advance by 12s: totalProgression delta is only 0.0006 (< 0.003), but chapterProgress delta is 0.012 (>= 0.0005).
  p.audio.currentTime = 112;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.length, 2);
});

// narrated puts a rendered chapter of ten sentences on screen. Ranges and
// locators are stood in for, since there is no DOM here: what is under
// test is when the player highlights and when it turns the page.
function narrated(p) {
  const text = Array.from({ length: 10 }, (_, i) => `Sentence number ${i} is spoken here.`).join(" ");
  const doc = {};
  const index = narrationModule.narrationIndex([{ node: "n", text, block: "p" }], "en");
  p.run("narrationIndexes").set(doc, index);
  const spoken = [];
  const state = { visible: () => true };
  Object.assign(p.context.view, {
    book: { sections: [{ id: "chapter.xhtml" }] },
    spokenDocument: id => (id === "chapter.xhtml" ? doc : null),
    setSpoken: locator => spoken.push(locator ? locator.text.highlight : null),
    rangePlacement: range => state.place?.(range) ?? (state.visible(range) ? "here" : "elsewhere"),
  });
  p.context.rangeOf = (_, ix, start, end) => ({ word: ix.text.slice(start, end) });
  p.context.locatorOf = (_, ix, href, start, end) => ({
    href, type: "application/xhtml+xml",
    locations: { progression: start / ix.text.length },
    text: { highlight: ix.text.slice(start, end) },
  });
  return { spoken, state };
}

async function tick(p, time) {
  p.audio.currentTime = time;
  await p.audio.emit("timeupdate");
  await flush();
}

test("the spoken sentence is highlighted without turning a page that still shows it", async () => {
  const p = player();
  const { spoken } = narrated(p);
  p.audio.paused = false;
  await tick(p, 150);
  assert.deepEqual(spoken, ["Sentence number 1 is spoken here."]);
  await tick(p, 160);
  assert.equal(spoken.length, 1, "the same sentence is not decorated again");
  await tick(p, 520);
  assert.deepEqual(spoken.at(-1), "Sentence number 5 is spoken here.");
  assert.equal(p.navigations.length, 0);
});

test("following turns to the spoken character once it leaves the page, and only once", async () => {
  const p = player();
  const { state } = narrated(p);
  state.visible = range => range.word !== "S";
  p.audio.paused = false;
  await tick(p, 530);
  assert.equal(p.navigations.length, 0);
  await tick(p, 600);
  assert.equal(p.navigations.length, 1);
  assert.equal(p.navigations[0].href, "chapter.xhtml");
  assert.equal(p.navigations[0].text.highlight, "S");
  await tick(p, 601);
  assert.equal(p.navigations.length, 1, "the same character is not chased twice in a row");
});

test("words no page can show are highlighted but never chased", async () => {
  const p = player();
  const { spoken, state } = narrated(p);
  state.place = () => "nowhere";
  p.audio.paused = false;
  await tick(p, 150);
  await tick(p, 520);
  assert.equal(spoken.length, 2);
  assert.equal(p.navigations.length, 0);
});

test("detached from the audio, the highlight moves on and the page stays", async () => {
  const p = player();
  const { spoken, state } = narrated(p);
  state.visible = () => false;
  p.run("setFollowAudio(false)");
  p.audio.paused = false;
  await tick(p, 150);
  await tick(p, 750);
  assert.deepEqual(spoken, ["Sentence number 1 is spoken here.", "Sentence number 7 is spoken here."]);
  assert.equal(p.navigations.length, 0);
  assert.equal(p.run("audioSyncLocator.href"), "chapter.xhtml");
});

test("with the highlight off, following goes by progression and the highlight is cleared", async () => {
  const p = player();
  const { spoken } = narrated(p);
  p.audio.paused = false;
  await tick(p, 150);
  p.run("setAudioHighlight(false)");
  assert.equal(spoken.at(-1), null);
  await tick(p, 520);
  assert.equal(p.navigations.length, 1);
  assert.equal(p.navigations[0].locations.progression, 0.52);
});

test("a chapter not on screen is reached by progression first", async () => {
  const p = player();
  const { spoken } = narrated(p);
  p.context.view.spokenDocument = () => null;
  p.audio.paused = false;
  await tick(p, 520);
  assert.equal(spoken.length, 0);
  assert.equal(p.navigations.length, 1);
  assert.equal(p.navigations[0].locations.progression, 0.52);
});

test("a tap on the reader seek bar commits on pointerup without a change event", async () => {
  const p = player();
  p.context.audioSeekInput.value = "400";
  await p.context.audioSeekInput.emit("input");
  assert.equal(p.run("audioScrubbing"), true);
  await p.context.audioSeekInput.emit("pointerup");
  assert.equal(p.audio.currentTime, 400);
  assert.equal(p.run("audioScrubbing"), false, "the clock must start following playback again");
});

test("a cancelled touch on the reader seek bar never freezes the clock", async () => {
  const p = player();
  p.context.audioSeekInput.value = "300";
  await p.context.audioSeekInput.emit("input");
  await p.context.audioSeekInput.emit("touchcancel");
  assert.equal(p.audio.currentTime, 200, "a cancelled gesture must not seek");
  assert.equal(p.run("audioScrubbing"), false);
});

test("Lock Screen artwork is the cover route the page already links", () => {
  const p = player();
  // The tab icon carries the deployment subpath the server computed, so
  // the artwork is that same route at the full size — not a URL rebuilt
  // from the API base, which knows nothing about /ui/.
  assert.deepEqual(
    JSON.parse(p.run('JSON.stringify(audioMediaArtwork("https://books.test/ui/books/b/cover?size=icon"))')),
    [{ src: "https://books.test/ui/books/b/cover?size=full" }],
  );
  assert.deepEqual(
    JSON.parse(p.run('JSON.stringify(audioMediaArtwork("https://books.test/sync/ui/books/b/cover?size=icon"))')),
    [{ src: "https://books.test/sync/ui/books/b/cover?size=full" }],
  );
  assert.deepEqual(JSON.parse(p.run("JSON.stringify(audioMediaArtwork(undefined))")), []);
  // The detached reader's icon is a blob it fetched with its own token.
  p.run("cfg.detached = true");
  assert.deepEqual(
    JSON.parse(p.run('JSON.stringify(audioMediaArtwork("blob:https://reader.test/1"))')),
    [{ src: "blob:https://reader.test/1" }],
  );
});

function wakeLockSpy() {
  const state = { requests: 0, sentinels: [] };
  const nav = {
    wakeLock: {
      async request() {
        state.requests++;
        const sentinel = {
          released: 0,
          addEventListener() {},
          async release() { this.released++; },
        };
        state.sentinels.push(sentinel);
        return sentinel;
      },
    },
  };
  state.lock = screenWakeLock({ nav, doc: { hidden: false } });
  return state;
}

test("an audio error that cannot recover releases the screen and stops claiming playback", async () => {
  const wake = wakeLockSpy();
  const p = player({ wakeLock: () => wake.lock });
  p.audio.paused = false;
  await p.audio.emit("play");
  await p.audio.emit("playing");
  await flush();
  assert.equal(wake.lock.held(), true, "playing audio holds the screen");
  assert.equal(p.mediaSession.playbackState, "playing");

  // Losing the network fails the ticket refresh as well: nothing is
  // coming to play, and no pause event follows a broken element.
  p.context.api = async () => { throw new Error("offline"); };
  p.audio.error = { code: 2 };
  await p.audio.emit("error");
  await flush();
  assert.equal(wake.lock.held(), false, "the screen must not stay awake for audio that stopped");
  assert.equal(p.mediaSession.playbackState, "none");
  assert.equal(p.run("audioActivelyPlaying"), false);
});

test("a pause event arriving after the player closed leaves the session empty", async () => {
  const p = player();
  p.audio.paused = false;
  await p.audio.emit("play");
  await p.audio.emit("playing");
  await flush();
  assert.equal(p.mediaSession.playbackState, "playing");
  await p.context.audioCloseBtn.emit("click");
  assert.equal(p.mediaSession.playbackState, "none", "the close empties the session");
  // pause() on the element schedules this event; it lands afterwards.
  await p.audio.emit("pause");
  assert.equal(p.mediaSession.playbackState, "none", "a closed player has no state to report");
});
