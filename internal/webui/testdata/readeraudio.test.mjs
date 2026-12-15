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
import { seekScrubber } from "../static/audio-seek.js";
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
    planAudioTicketRefresh, AbortController, URL, console,
    ...narrationModule, sectionHrefIn,
    // screenWakeLock() is called by the reader itself, so a test that
    // wants to watch the lock pass a factory that hands back one lock.
    seekScrubber, screenWakeLock: wakeLock || screenWakeLock,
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
    overlayPlayer: null,
    audioPanelView: { opens: [], setOpen(open) { this.opens.push(open); } },
  });
  for (const name of [
    "audioToggleBtn", "audioBar", "audioPlayBtn",
    "audioBackBtn", "audioFwdBtn", "audioChapterLabel", "audioCurrentLabel",
    "audioDurationLabel", "audioSeekInput", "audioRateSelect", "audioFollowBtn",
    "audioFromPageBtn", "audioToAudioBtn", "audioCloseBtn", "audioSTTStatus", "audioHighlightBtn",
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

test("ending EPUB listening uses the reader location even with a retained linked audio time", async () => {
  const p = player();
  p.audio.currentTime = 800;
  p.context.here.fraction = 0.2;
  p.context.overlayPlayer = { open: true, playing: true };
  p.run('beginSession("listening"); overlayListeningSession = session; session.playing(0, 0.2)');
  p.clock.now = 15000;
  p.context.here.fraction = 0.3;
  await p.run("endSession()");
  assert.equal(p.run("unsent[0].end_progression"), 0.3);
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

  // Pausing while followAudio is disabled refines and records the audio locator without moving the page.
  p.context.api = async (url) => {
    if (url.endsWith("/audio/locate")) {
      return {
        ok: true,
        json: async () => ({
          progression: 0.355,
          locator: {
            href: "chapter.xhtml",
            type: "application/xhtml+xml",
            text: { highlight: "spoken words" },
            locations: { progression: 0.355, totalProgression: 0.355 },
          },
        }),
      };
    }
    throw new Error("unexpected url " + url);
  };
  p.audio.paused = true;
  await p.audio.emit("pause");
  await flush();
  assert.equal(p.navigations.length, 0);
  assert.equal(p.scheduledPushes, 2);
  assert.deepEqual(JSON.parse(p.run("JSON.stringify(pendingPositionLocator())")), {
    href: "chapter.xhtml",
    type: "application/xhtml+xml",
    title: "Book",
    text: { highlight: "spoken words" },
    locations: {
      fragments: [],
      progression: 0.355,
      totalProgression: 0.355,
    },
  });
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

test("live Whisper refinement runs periodically while following audio and compensates for elapsed playback", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  const locateCalls = [];
  const held = deferred();
  p.context.api = async (url, opts) => {
    if (url.endsWith("/audio/locate")) {
      locateCalls.push(JSON.parse(opts.body));
      return held.promise;
    }
    throw new Error("unexpected url " + url);
  };

  p.audio.paused = false;
  p.audio.currentTime = 200;
  p.clock.now = 5000;
  await p.audio.emit("play");
  await p.audio.emit("playing");
  await flush();
  assert.equal(locateCalls.length, 1);
  assert.deepEqual(locateCalls[0], { audio_time: 200, refine_stt: true });

  // While the first request is in flight, timeupdate must not launch a duplicate request.
  p.audio.currentTime = 203;
  p.clock.now = 7000;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(locateCalls.length, 1);
  assert.equal(p.navigations.at(-1).locations.progression, 0.203);

  // Resolve the STT response 3s later; the progression is adjusted by the 3s chapter delta (+0.003).
  held.resolve({
    ok: true,
    json: async () => ({
      stt_matched: true,
      progression: 0.25,
      locator: {
        href: "chapter.xhtml",
        type: "application/xhtml+xml",
        text: { before: 'whispered, "', highlight: "Don't stop, John", after: '," and hurried' },
        locations: { progression: 0.25, totalProgression: 0.25 },
      },
    }),
  });
  await flush();
  const lastNav = p.navigations.at(-1);
  assert.equal(lastNav.href, "chapter.xhtml");
  assert.equal(lastNav.text.highlight, "Don't stop, John");
  assert.ok(Math.abs(lastNav.locations.progression - 0.253) < 1e-9);
  assert.ok(Math.abs(lastNav.locations.totalProgression - 0.253) < 1e-9);

  for (const time of [204, 205, 210, 218, 229, 230]) {
    p.audio.currentTime = time;
    p.clock.now = 7000 + (time - 203) * 1000;
    await p.audio.emit("timeupdate");
    await flush();
    const progression = 0.253 + (time - 203) / 1000;
    assert.ok(Math.abs(p.navigations.at(-1).locations.progression - progression) < 1e-9);
    assert.ok(Math.abs(p.run("liveAudioFraction()") - progression) < 1e-9);
    assert.equal(locateCalls.length, 1);
  }

  p.context.api = async (url, opts) => {
    if (url.endsWith("/audio/locate")) {
      locateCalls.push(JSON.parse(opts.body));
      return {
        ok: true,
        json: async () => ({
          stt_matched: true,
          progression: 0.27,
          locator: {
            href: "chapter.xhtml",
            type: "application/xhtml+xml",
            text: { highlight: "next spoken phrase" },
            locations: { progression: 0.27, totalProgression: 0.27 },
          },
        }),
      };
    }
    throw new Error("unexpected url " + url);
  };
  p.audio.currentTime = 231;
  p.clock.now = 35000;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(locateCalls.length, 2);
  assert.deepEqual(locateCalls[1], { audio_time: 231, refine_stt: true });
  assert.equal(p.run("audioSTTAnchor.progression"), 0.27);
  p.audio.currentTime = 232;
  p.clock.now = 36000;
  await p.audio.emit("timeupdate");
  await flush();
  assert.ok(Math.abs(p.navigations.at(-1).locations.progression - 0.271) < 1e-9);
});

for (const result of ["HTTP failure", "network failure", "no match"]) {
  test(`mapped following continues during repeated live STT requests with ${result}`, async () => {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    const requests = [];
    p.context.api = () => {
      const held = deferred();
      requests.push(held);
      return held.promise;
    };
    p.audio.paused = false;
    await p.audio.emit("play");
    await p.audio.emit("playing");
    await flush();
    assert.equal(requests.length, 1);

    for (let round = 0; round < 3; round++) {
      p.audio.currentTime = 230 + round * 31;
      p.clock.now = 30000 + round * 31000;
      await p.audio.emit("timeupdate");
      await flush();
      assert.equal(requests.length, round + 1);
      assert.equal(p.navigations.at(-1).locations.progression, p.audio.currentTime / 1000);
      requests[round].resolve(result === "HTTP failure" ? { ok: false } : {
        ok: true,
        json: async () => {
          if (result === "network failure") throw Error("connection lost");
          return { stt_matched: false, progression: 0.9, locator: { href: "chapter.xhtml" } };
        },
      });
      await flush();
      assert.equal(p.run("sttAbort"), null);
      p.audio.currentTime++;
      p.clock.now += 1000;
      await p.audio.emit("timeupdate");
      await flush();
      assert.equal(requests.length, round + 2);
      assert.equal(p.navigations.at(-1).locations.progression, p.audio.currentTime / 1000);
    }
    requests.at(-1).resolve({ ok: false });
    await flush();
  });
}

const sttResponse = progression => ({
  ok: true,
  json: async () => ({
    stt_matched: true,
    progression,
    locator: { href: "chapter.xhtml", locations: { progression, totalProgression: progression } },
  }),
});

test("speech matching status shows pending, matched and timed dismissal without announcing periodic work", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  const held = deferred();
  p.context.api = () => held.promise;
  const request = p.run("refineAudioSTT(200, { allowPlaying: true })");
  assert.equal(p.context.audioSTTStatus.textContent, "Matching speech…");
  assert.equal(p.context.audioSTTStatus.attributes.get("aria-live"), "off");
  held.resolve(sttResponse(0.25));
  assert.equal(await request, true);
  assert.equal(p.context.audioSTTStatus.textContent, "Speech matched");
  const dismiss = [...p.timers.values()].find(timer => timer.ms === 4000);
  assert.ok(dismiss);
  dismiss.fn();
  assert.equal(p.context.audioSTTStatus.textContent, "");
});

test("an explicit locate during playback politely reports speech matching", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  const held = deferred();
  p.context.api = () => held.promise;
  await p.context.audioToAudioBtn.emit("click");
  assert.equal(p.context.audioSTTStatus.textContent, "Matching speech…");
  assert.equal(p.context.audioSTTStatus.attributes.get("aria-live"), "polite");
  held.resolve(sttResponse(0.25));
  await flush();
  assert.equal(p.context.audioSTTStatus.textContent, "Speech matched");
});

test("paused speech matching politely reports a genuine match", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  const held = deferred();
  p.context.api = () => held.promise;
  const request = p.run("refineAudioPauseSTT(200)");
  assert.equal(p.context.audioSTTStatus.textContent, "Matching speech…");
  assert.equal(p.context.audioSTTStatus.attributes.get("aria-live"), "polite");
  held.resolve(sttResponse(0.25));
  await request;
  assert.equal(p.context.audioSTTStatus.textContent, "Speech matched");
});

for (const failure of ["HTTP", "network", "no match"]) {
  test(`speech matching status reports estimated position after ${failure}`, async () => {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    p.audio.paused = false;
    p.context.api = async () => {
      if (failure === "network") throw new Error("offline");
      if (failure === "HTTP") return { ok: false };
      return { ok: true, json: async () => ({ stt_matched: false }) };
    };
    await p.run("refineAudioSTT(200, { allowPlaying: true })");
    assert.equal(p.context.audioSTTStatus.textContent, "Using estimated position");
    assert.equal(p.timers.size, 0);
  });
}

test("a paused coarse locate does not claim a speech match", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.context.api = async () => ({
    ok: true,
    json: async () => ({ stt_matched: false, progression: 0.2,
      locator: { href: "chapter.xhtml", locations: { progression: 0.2 } } }),
  });
  assert.equal(await p.run("refineAudioPauseSTT(200)"), true);
  assert.equal(p.context.audioSTTStatus.textContent, "Using estimated position");
});

for (const cancel of ["seek", "close", "follow off", "credential expiry"]) {
  test(`speech status is cleared on ${cancel} and ignores the late response`, async () => {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    p.audio.paused = false;
    const held = deferred();
    p.context.api = () => held.promise;
    const request = p.run("refineAudioSTT(200, { allowPlaying: true })");
    if (cancel === "seek") await p.audio.emit("seeking");
    if (cancel === "close") await p.context.audioCloseBtn.emit("click");
    if (cancel === "follow off") p.run("setFollowAudio(false)");
    if (cancel === "credential expiry") p.run("ready = false; abortAudioSTT()");
    assert.equal(p.context.audioSTTStatus.textContent, "");
    held.resolve(sttResponse(0.25));
    await request;
    assert.equal(p.context.audioSTTStatus.textContent, "");
    assert.equal(p.timers.size, 0);
  });
}

test("stale completion and an old dismissal cannot overwrite newer speech matching", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  const held = deferred();
  p.context.api = () => held.promise;
  const old = p.run("refineAudioPauseSTT(200)");
  p.context.api = async () => sttResponse(0.25);
  await p.run("refineAudioPauseSTT(200)");
  const dismiss = [...p.timers.values()].find(timer => timer.ms === 4000);
  const latest = deferred();
  p.context.api = () => latest.promise;
  const next = p.run("refineAudioPauseSTT(200)");
  dismiss.fn();
  held.resolve({ ok: false });
  await old;
  assert.equal(p.context.audioSTTStatus.textContent, "Matching speech…");
  latest.resolve(sttResponse(0.26));
  await next;
  assert.equal(p.context.audioSTTStatus.textContent, "Speech matched");
  const latestDismiss = [...p.timers.values()].find(timer => timer.ms === 4000);
  p.run("abortAudioSTT()");
  latestDismiss.fn();
  assert.equal(p.context.audioSTTStatus.textContent, "");
  assert.equal(p.timers.size, 0);
});

test("obsolete credentials and expired playback targets never report a speech match", async () => {
  for (const obsolete of ["credentials", "chapter", "navigation"]) {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    p.audio.paused = false;
    const held = deferred();
    p.context.api = () => held.promise;
    const request = p.run("refineAudioSTT(200, { allowPlaying: true })");
    if (obsolete === "credentials") p.context.auth.responseCurrent = () => false;
    if (obsolete === "chapter") p.audio.currentTime = 900;
    if (obsolete === "navigation") {
      p.context.view.resolveNavigation = async () => { p.run("noteNavigation()"); return {}; };
    }
    held.resolve(sttResponse(0.25));
    await request;
    assert.equal(p.context.audioSTTStatus.textContent, "");
    assert.equal(p.timers.size, 0);
  }
});

test("a locate without STT configured shows no speech matching status", async () => {
  const p = player();
  p.context.api = async () => sttResponse(0.25);
  await p.run("refineAudioPauseSTT(200)");
  assert.equal(p.context.audioSTTStatus.textContent, "");
  assert.equal(p.timers.size, 0);
});

for (const elapsedSeconds of [1, 20, 29.999, 30, 40]) {
  test(`buffering recovery retains the live STT correction after ${elapsedSeconds}s`, async () => {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    p.audio.paused = false;
    let requests = 0;
    const refresh = deferred();
    p.context.api = async () => ++requests === 1 ? sttResponse(0.25) : refresh.promise;
    await p.audio.emit("play");
    await p.audio.emit("playing");
    await flush();
    assert.equal(requests, 1);
    assert.equal(p.navigations.at(-1).locations.progression, 0.25);

    p.audio.currentTime += elapsedSeconds;
    p.clock.now = elapsedSeconds * 1000;
    await p.audio.emit("waiting");
    await p.audio.emit("playing");
    await p.audio.emit("timeupdate");
    await flush();
    assert.equal(requests, elapsedSeconds < 30 ? 1 : 2);
    const expected = 0.25 + elapsedSeconds / 1000;
    assert.ok(Math.abs(p.navigations.at(-1).locations.progression - expected) < 1e-9);
    assert.ok(Math.abs(p.run("liveAudioFraction()") - expected) < 1e-9);

    refresh.resolve({ ok: false });
    await flush();
    p.audio.currentTime++;
    await p.audio.emit("timeupdate");
    await flush();
    assert.ok(Math.abs(p.navigations.at(-1).locations.progression - expected - 0.001) < 1e-9);
    assert.ok(Math.abs(p.run("liveAudioFraction()") - expected - 0.001) < 1e-9);
  });
}

test("buffering recovery without a correction keeps the short cooldown", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  let requests = 0;
  p.context.api = async () => {
    requests++;
    return { ok: true, json: async () => ({ stt_matched: false }) };
  };
  await p.audio.emit("play");
  for (const [now, expected] of [[0, 1], [3499, 1], [3500, 2]]) {
    p.clock.now = now;
    await p.audio.emit("waiting");
    await p.audio.emit("playing");
    await flush();
    assert.equal(requests, expected);
  }
});

for (const boundary of ["segment", "resource"]) {
  test(`buffering recovery refreshes a correction after leaving its ${boundary}`, async () => {
    const p = player();
    p.run("audioInfo.stt_enabled = true;");
    if (boundary === "segment") {
      p.run(`audioInfo.mapping.segments = [
        { a0: 0, a1: 210, b0: 0, b1: 0.21, href: "chapter.xhtml" },
        { a0: 210, a1: 1000, b0: 0.21, b1: 1, href: "chapter.xhtml" }
      ];`);
    } else {
      p.run(`audioInfo.mapping.resources = [
        { href: "chapter.xhtml", start: 0, end: 0.21 },
        { href: "next.xhtml", start: 0.21, end: 1 }
      ];`);
    }
    p.audio.paused = false;
    let requests = 0;
    p.context.api = async () => {
      requests++;
      return requests === 1 ? sttResponse(0.2) : { ok: false };
    };
    await p.audio.emit("play");
    await p.audio.emit("playing");
    await flush();
    assert.ok(p.run("audioSTTAnchor"));

    p.audio.currentTime = 211;
    p.clock.now = 11000;
    await p.audio.emit("waiting");
    await p.audio.emit("playing");
    await flush();
    assert.equal(requests, 2);
    assert.equal(p.run("audioSTTAnchor"), null);
  });
}

test("live STT corrections are replaced by a newer refinement and cleared by seeking", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  p.context.api = async () => sttResponse(0.25);
  assert.equal(await p.run("refineAudioSTT(200, { allowPlaying: true })"), true);
  p.audio.currentTime = 205;
  p.clock.now = 5000;
  p.context.api = async () => sttResponse(0.3);
  assert.equal(await p.run("refineAudioSTT(205, { allowPlaying: true })"), true);
  p.audio.currentTime = 206;
  await p.audio.emit("timeupdate");
  await flush();
  assert.ok(Math.abs(p.navigations.at(-1).locations.progression - 0.301) < 1e-9);

  p.audio.currentTime = 400;
  await p.audio.emit("seeking");
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.at(-1).locations.progression, 0.4);
});

test("rapid forward skips retry speech matching after the short cooldown at the final playhead", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  const requests = [];
  p.context.api = async (_, options) => {
    requests.push(JSON.parse(options.body).audio_time);
    return requests.length === 1 ? sttResponse(0.25) : { ok: false };
  };
  await p.audio.emit("play");
  await p.audio.emit("playing");
  await flush();
  for (const time of [1000, 2000]) {
    p.clock.now = time;
    await p.context.audioFwdBtn.emit("click");
    p.audio.seeking = true;
    await p.audio.emit("seeking");
    p.audio.seeking = false;
    await p.audio.emit("seeked");
    await p.audio.emit("playing");
    await p.audio.emit("timeupdate");
    await flush();
  }
  assert.deepEqual(requests, [200], "the seek burst respects the short request cooldown");
  p.clock.now = 3500;
  await p.audio.emit("timeupdate");
  await flush();
  assert.deepEqual(requests, [200, 260], "the final seek does not wait for the 30-second periodic refresh");
  p.clock.now = 7000;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(requests.length, 2, "a failed match resumes the ordinary refresh interval");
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

test("live STT corrections expire when playback leaves the mapped chapter", async () => {
  const p = player();
  p.run(`audioInfo.stt_enabled = true;
    audioInfo.mapping.segments = [
      { a0: 0, a1: 300, b0: 0, b1: 0.3, href: "chapter.xhtml" },
      { a0: 300, a1: 1000, b0: 0.3, b1: 1, href: "next.xhtml" }
    ];
    audioInfo.mapping.resources = [
      { href: "chapter.xhtml", start: 0, end: 0.3 },
      { href: "next.xhtml", start: 0.3, end: 1 }
    ];`);
  p.audio.paused = false;
  p.context.api = async () => sttResponse(0.25);
  await p.run("refineAudioSTT(200, { allowPlaying: true })");
  p.audio.currentTime = 290;
  p.clock.now = 5000;
  const held = deferred();
  p.context.api = () => held.promise;
  const refinement = p.run("refineAudioSTT(290, { allowPlaying: true })");
  p.audio.currentTime = 301;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.navigations.at(-1).href, "next.xhtml");
  assert.ok(Math.abs(p.navigations.at(-1).locations.totalProgression - 0.301) < 1e-9);
  assert.equal(p.run("audioSTTAnchor"), null);
  held.resolve(sttResponse(0.29));
  assert.equal(await refinement, false);
  assert.equal(p.run("audioSTTAnchor"), null);
  assert.equal(p.navigations.at(-1).href, "next.xhtml");
});

test("manual navigation cancels a live STT result while its target is resolving", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  p.context.api = async () => sttResponse(0.25);
  const held = deferred();
  p.context.view.resolveNavigation = () => held.promise;
  const refinement = p.run("refineAudioSTT(200, { allowPlaying: true })");
  await flush();
  assert.ok(p.run("audioSTTAnchor"));
  p.run("noteNavigation();");
  held.resolve({ href: "chapter.xhtml" });
  assert.equal(await refinement, false);
  assert.equal(p.navigations.length, 0);
  assert.equal(p.scheduledPushes, 0);
  assert.equal(p.run("audioSTTAnchor"), null);
});

test("a live STT result survives overlap with an ordinary mapped navigation", async () => {
  const p = player();
  p.run("audioInfo.stt_enabled = true;");
  p.audio.paused = false;
  const response = deferred();
  p.context.api = () => response.promise;
  const refinement = p.run("refineAudioSTT(200, { allowPlaying: true })");
  const navigation = deferred();
  p.context.view.resolveNavigation = () => navigation.promise;
  p.audio.currentTime = 201;
  await p.audio.emit("timeupdate");
  await flush();
  assert.equal(p.run("audioNavInProgress"), 1);
  response.resolve(sttResponse(0.25));
  assert.equal(await refinement, true);
  navigation.resolve({ href: "chapter.xhtml", locations: { progression: 0.201 } });
  await flush();
  p.context.view.resolveNavigation = async target => target;
  p.audio.currentTime = 202;
  await p.audio.emit("timeupdate");
  await flush();
  assert.ok(Math.abs(p.navigations.at(-1).locations.progression - 0.252) < 1e-9);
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

test("a speech match moves the highlight to the quoted words", async () => {
  const p = player();
  const { spoken } = narrated(p);
  p.run("audioInfo.stt_enabled = true");
  p.context.api = async () => ({
    ok: true,
    json: async () => ({
      stt_matched: true,
      progression: 0.8,
      locator: {
        href: "chapter.xhtml",
        text: { before: "spoken here. Sentence ", highlight: "number 7 is", after: " spoken here. Sentence" },
        locations: { progression: 0.8 },
      },
    }),
  });
  p.audio.paused = false;
  p.audio.currentTime = 150;
  assert.equal(await p.run("refineAudioSTT(150, { allowPlaying: true })"), true);
  assert.equal(spoken.at(-1), "Sentence number 7 is spoken here.");
  assert.equal(p.navigations.length, 0, "the quoted sentence is on the page");
  await tick(p, 210);
  assert.equal(spoken.at(-1), "Sentence number 8 is spoken here.", "the clock runs on from the match");
  await p.audio.emit("seeking");
  p.audio.seeking = false;
  await tick(p, 150);
  assert.equal(spoken.at(-1), "Sentence number 1 is spoken here.", "a seek forgets the match");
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
