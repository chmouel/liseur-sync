import { test } from "node:test";
import assert from "node:assert/strict";
import { recordingClock, seekScrubber } from "../static/audio-seek.js";

function range(value) {
  const listeners = new Map();
  return {
    value,
    commit: 0,
    addEventListener(event, fn) {
      if (!listeners.has(event)) listeners.set(event, []);
      listeners.get(event).push(fn);
    },
    removeEventListener(event, fn) {
      listeners.set(event, (listeners.get(event) || []).filter(entry => entry !== fn));
    },
    emit(event) {
      for (const fn of listeners.get(event) || []) fn();
    },
  };
}

test("a tap that fires input and pointerup but no change still seeks", () => {
  const seek = range("1000");
  const commits = [];
  const scrubber = seekScrubber(seek, { onCommit: target => commits.push(target) });
  seek.emit("input");
  assert.equal(scrubber.isScrubbing(), true);
  seek.emit("pointerup");
  assert.deepEqual(commits, [1000]);
  assert.equal(scrubber.isScrubbing(), false, "the latch must clear without a change event");
});

test("touchend commits the same gesture and a later change does not seek twice", () => {
  const seek = range("500");
  const commits = [];
  seekScrubber(seek, { onCommit: target => commits.push(target) });
  seek.emit("input");
  seek.emit("touchend");
  seek.emit("change");
  assert.deepEqual(commits, [500]);
});

test("change alone commits, and keyup commits keyboard scrubbing", () => {
  const seek = range("42");
  const commits = [];
  seekScrubber(seek, { onCommit: target => commits.push(target) });
  seek.emit("input");
  seek.emit("change");
  seek.emit("input");
  seek.emit("keyup");
  assert.deepEqual(commits, [42, 42]);
});

test("a cancelled gesture clears the latch without seeking", () => {
  for (const event of ["pointercancel", "touchcancel", "blur"]) {
    const seek = range("900");
    const commits = [];
    let cancels = 0;
    const scrubber = seekScrubber(seek, {
      onCommit: target => commits.push(target),
      onCancel: () => { cancels++; },
    });
    seek.emit("input");
    seek.emit(event);
    assert.deepEqual(commits, [], event);
    assert.equal(cancels, 1, event);
    assert.equal(scrubber.isScrubbing(), false, event);
  }
});

test("a gesture end without a preceding input is ignored", () => {
  const seek = range("10");
  const commits = [];
  const scrubber = seekScrubber(seek, { onCommit: target => commits.push(target) });
  seek.emit("pointerup");
  seek.emit("change");
  assert.deepEqual(commits, []);
  assert.equal(scrubber.isScrubbing(), false);
});

test("detach removes every listener, and a missing element is inert", () => {
  const seek = range("1");
  const scrubber = seekScrubber(seek, { onCommit() {} });
  scrubber.detach();
  seek.emit("input");
  seek.emit("pointerup");
  assert.equal(scrubber.isScrubbing(), false);
  const none = seekScrubber(null);
  assert.equal(none.isScrubbing(), false);
  assert.equal(none.commit(), undefined);
});

test("a split recording seeks on one timeline and ends only after the last track", () => {
  const audio = Object.assign(new EventTarget(), {
    paused: true, ended: false, playbackRate: 1.5,
    async play() { this.paused = false; this.ended = false; },
  });
  const clock = recordingClock(audio);
  let stops = 0;
  for (const type of ["pause", "ended"]) audio.addEventListener(type, () => stops++);
  clock.load("https://example.test/ticket", [0, 40, 100], 150, 73);
  assert.equal(audio.src, "https://example.test/ticket?track=1");
  assert.equal(audio.currentTime, 33);
  assert.equal(clock.duration, 150);
  clock.currentTime = 12;
  assert.equal(audio.paused, true);
  assert.equal(audio.currentTime, 12);
  audio.ended = true;
  audio.dispatchEvent(new Event("pause"));
  audio.dispatchEvent(new Event("ended"));
  assert.equal(stops, 0);
  assert.equal(clock.currentTime, 40);
  assert.equal(audio.paused, false);
  assert.equal(audio.playbackRate, 1.5);
  audio.dispatchEvent(new Event("playing"));
  clock.currentTime = 100;
  audio.dispatchEvent(new Event("pause"));
  assert.equal(stops, 0);
  assert.equal(audio.defaultPlaybackRate, 1.5);
  audio.dispatchEvent(new Event("playing"));
  assert.equal(audio.src, "https://example.test/ticket?track=2");
  assert.equal(audio.currentTime, 0);
  clock.load("https://example.test/renewed", [0, 40, 100], 150, 110);
  assert.equal(audio.src, "https://example.test/renewed?track=2");
  assert.equal(clock.currentTime, 110);
  audio.ended = true;
  audio.dispatchEvent(new Event("ended"));
  assert.equal(stops, 1);
});
