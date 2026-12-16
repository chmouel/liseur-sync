// Committing an audiobook seek without depending on a `change` event
// (#109). WebKit fires `input` and `pointerup` for a tap on a range
// input but often no `change`, so a player that waits for `change`
// keeps its "scrubbing" latch on forever and the clock stops. Every
// gesture end commits or cancels here, so the latch is always cleared.

export function seekScrubber(seek, { onScrub, onCommit, onCancel } = {}) {
  if (!seek) return { isScrubbing: () => false, commit() {}, cancel() {}, detach() {} };
  let scrubbing = false;
  const value = () => Number(seek.value);
  const start = () => {
    scrubbing = true;
    onScrub?.(value());
  };
  const commit = () => {
    if (!scrubbing) return false;
    scrubbing = false;
    onCommit?.(value());
    return true;
  };
  const cancel = () => {
    if (!scrubbing) return false;
    scrubbing = false;
    onCancel?.();
    return true;
  };
  const listeners = [
    ["input", start],
    ["change", commit],
    ["pointerup", commit],
    ["touchend", commit],
    ["keyup", commit],
    ["pointercancel", cancel],
    ["touchcancel", cancel],
    ["blur", cancel],
  ];
  for (const [event, listener] of listeners) seek.addEventListener(event, listener);
  return {
    isScrubbing: () => scrubbing,
    commit,
    cancel,
    detach() {
      for (const [event, listener] of listeners) seek.removeEventListener(event, listener);
    },
  };
}

// Keep progress, scrubbing and transcript timestamps on the recording's
// clock while the media element plays one independently seekable file.
export function recordingClock(audio) {
  if (!audio) return null;
  let source, starts = [], total, index = 0;
  let switching = false;
  const hasNext = () => index + 1 < starts.length;
  const trackAt = time => Math.max(0, starts.findLastIndex(start => start <= time));
  function select(track, offset, play) {
    index = track;
    const url = new URL(source);
    url.searchParams.set("track", String(track));
    const rate = audio.playbackRate;
    switching = play;
    if (play && !audio.paused) audio.dispatchEvent(new Event("waiting"));
    audio.defaultPlaybackRate = rate;
    audio.src = url.href;
    audio.playbackRate = rate;
    // Before loadedmetadata, this sets the default playback start position.
    audio.currentTime = offset;
    if (play) audio.play().catch(() => {
      if (audio.src === url.href && audio.paused) {
        switching = false;
        audio.dispatchEvent(new Event("pause"));
      }
    });
  }

  // At a natural boundary the browser queues pause followed by ended.
  // Stop accounting for buffering without closing the listening session.
  audio.addEventListener("playing", () => { switching = false; });
  audio.addEventListener("pause", event => {
    if (switching && !audio.paused) {
      event.stopImmediatePropagation();
      return;
    }
    if (audio.ended && hasNext()) {
      event.stopImmediatePropagation();
      audio.dispatchEvent(new Event("waiting"));
    }
  });
  audio.addEventListener("ended", event => {
    if (!hasNext()) return;
    event.stopImmediatePropagation();
    select(index + 1, 0, true);
  });
  return {
    load(url, tracks, duration, time = 0) {
      source = url;
      starts = tracks;
      total = duration;
      if (starts.length) {
        const track = trackAt(time);
        select(track, time - starts[track], false);
      } else {
        audio.src = url;
      }
    },
    get duration() { return starts.length ? total : audio.duration; },
    get currentTime() {
      if (!starts.length) return audio.currentTime;
      return Math.min(starts[index] + audio.currentTime, starts[index + 1] ?? total);
    },
    set currentTime(time) {
      const track = trackAt(time);
      const offset = time - (starts[track] || 0);
      if (track === index) audio.currentTime = offset;
      else select(track, offset, !audio.paused);
    },
  };
}
