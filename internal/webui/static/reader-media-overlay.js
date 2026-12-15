import { publicationHref } from "./reader-publication.js";
import { selectorFor } from "./reader-anchor.js";

const opf = "http://www.idpf.org/2007/opf";
const smilNamespaces = new Set(["http://www.w3.org/ns/SMIL", "https://www.w3.org/ns/SMIL"]);
const audioTypes = new Set(["audio/mpeg", "audio/mp4", "audio/aac", "audio/ogg", "audio/opus", "audio/wav", "audio/x-wav"]);

function children(node, name, ns) {
  return [...(node?.children || [])].filter(item => item.localName === name && item.namespaceURI === ns);
}

function resolve(resources, src, base) {
  if (!src) return null;
  try {
    const target = publicationHref(src, base);
    if (!target) return null;
    const hash = target.indexOf("#");
    const path = hash < 0 ? target : target.slice(0, hash);
    const href = resources.resolveKey(path);
    return href ? { href, id: hash < 0 ? "" : decodeURIComponent(target.slice(hash + 1)) } : null;
  } catch {
    return null;
  }
}

function overlayFiles(view) {
  const pkg = view.packageDocument.documentElement;
  if (pkg.namespaceURI !== opf || pkg.localName !== "package" || !/^3(?:\.|$)/.test(pkg.getAttribute("version"))) return new Map();
  const items = children(children(pkg, "manifest", opf)[0], "item", opf);
  const byID = new Map(items.map(item => [item.getAttribute("id"), item]));
  const spine = new Map(view.book.sections.map((section, index) => [section.id, index]));
  const overlays = new Map();
  for (const item of items) {
    const overlay = byID.get(item.getAttribute("media-overlay"));
    if (overlay?.getAttribute("media-type") !== "application/smil+xml") continue;
    const text = resolve(view.resources, item.getAttribute("href"), view.packageHref);
    const guide = resolve(view.resources, overlay.getAttribute("href"), view.packageHref);
    if (!text || !spine.has(text.href) || !guide || guide.id) continue;
    const size = view.resources.entries.get(guide.href)?.size;
    if (!size || size > 4 * 1024 * 1024) continue;
    if (!overlays.has(guide.href)) overlays.set(guide.href, new Set());
    overlays.get(guide.href).add(text.href);
  }
  const indexes = new Map([...overlays].map(([href, chapters]) =>
    [href, Math.min(...[...chapters].map(chapter => spine.get(chapter)))]));
  return new Map([...overlays].sort(([a], [b]) => indexes.get(a) - indexes.get(b)));
}

function clock(value) {
  const text = value?.trim().replace(/^npt=/, "");
  const time = /^(?:(\d+):)?([0-5]\d):([0-5]\d(?:\.\d+)?)$/.exec(text);
  if (time) return Number(time[1] || 0) * 3600 + Number(time[2]) * 60 + Number(time[3]);
  const count = /^(\d+(?:\.\d+)?)(h|min|s|ms)?$/.exec(text);
  return count ? Number(count[1]) * ({ h: 3600, min: 60, ms: 0.001 }[count[2]] || 1) : NaN;
}

async function loadTracks(view, files) {
  const tracks = [];
  let cueCount = 0;
  let size = 0;
  for (const [file, chapters] of files) {
    size += view.resources.entries.get(file).size;
    if (size > 64 * 1024 * 1024) throw Error("The read-aloud timings are too large.");
    const doc = await view.resources.document(file, false).catch(() => null);
    const smil = doc?.documentElement.namespaceURI;
    if (!smilNamespaces.has(smil) || doc.documentElement.localName !== "smil") continue;
    const body = children(doc.documentElement, "body", smil)[0];
    for (const par of body?.getElementsByTagNameNS(smil, "par") || []) {
      const audio = children(par, "audio", smil)[0];
      const track = resolve(view.resources, audio?.getAttribute("src"), file);
      if (!track || track.id || !audioTypes.has(view.resources.entries.get(track.href)?.type)) continue;
      const start = audio.hasAttribute("clipBegin") ? clock(audio.getAttribute("clipBegin")) : 0;
      const end = audio.hasAttribute("clipEnd") ? clock(audio.getAttribute("clipEnd")) : Infinity;
      if (!Number.isFinite(start) || !(end > start) || (end === Infinity && audio.hasAttribute("clipEnd"))) continue;
      const target = resolve(view.resources, children(par, "text", smil)[0]?.getAttribute("src"), file);
      const text = target && chapters.has(target.href) ? target : null;
      let group = tracks.at(-1);
      const prev = group?.cues.at(-1);
      if (!group || group.href !== track.href || start < prev.start || (start === prev.start && prev.end !== Infinity)) {
        group = { href: track.href, cues: [], start, end };
        tracks.push(group);
      } else {
        prev.end = Math.min(prev.end, start);
        group.end = end;
      }
      group.cues.push({ text, start, end });
      if (++cueCount > 300_000) throw Error("The read-aloud timings are too large.");
    }
  }
  return tracks;
}

function clipAt(track, time) {
  let lo = 0, hi = track.cues.length;
  while (lo < hi) {
    const mid = (lo + hi) >>> 1;
    if (track.cues[mid].start <= time) lo = mid + 1;
    else hi = mid;
  }
  const cue = track.cues[lo - 1];
  return { cue: cue && time < cue.end ? cue : null, next: track.cues[lo] };
}

export function mediaOverlayPlayer({ view, toggle, panel, mint, resumeKey, onOpen, onPlaying, onPaused, onCheckpoint, onNavigate, onClose }) {
  const files = overlayFiles(view);
  if (!files.size) return null;
  const audio = panel.querySelector("audio");
  const status = panel.querySelector("[role=status]");
  const fromPage = panel.querySelector("[data-overlay-from-page]");
  const prev = panel.querySelector("[data-overlay-prev]");
  const next = panel.querySelector("[data-overlay-next]");
  const rate = panel.querySelector("select");
  let tracks, loading, switching, index = -1, generation = 0;
  let ended = false, drawing = false, shown = null, followed = null;
  let expiresAt = 0, retrying = false, active = false, wantsPlay = false;
  let lastCheckpoint = 0, clipTimer;
  const current = () => tracks?.[index];

  function remember() {
    if (panel.hidden || switching || index < 0 || !audio.src || audio.error) return;
    try {
      if (ended) localStorage.removeItem(resumeKey);
      else localStorage.setItem(resumeKey, JSON.stringify({ index, at: audio.currentTime }));
    } catch {}
  }

  function saved() {
    try {
      const value = JSON.parse(localStorage.getItem(resumeKey));
      const track = tracks[value?.index];
      if (track && Number.isFinite(value.at) && value.at >= track.start && value.at < track.end) return value;
    } catch {}
    return null;
  }

  function pageCue() {
    const section = view.lastLocation?.section.current;
    const href = view.book.sections[section]?.id;
    const doc = href && view.spokenDocument(href);
    if (!doc) return null;
    for (const [index, track] of tracks.entries()) {
      for (const cue of track.cues) {
        if (cue.text?.href !== href) continue;
        if (!cue.text.id) return { index, at: cue.start };
        const target = doc.getElementById(cue.text.id);
        if (!target) continue;
        const range = doc.createRange();
        range.selectNodeContents(target);
        if (view.rangePlacement(range) === "here") return { index, at: cue.start };
      }
    }
    return null;
  }

  function stopHighlight() {
    if (shown) view.setSpoken(null);
    shown = null;
  }

  async function follow() {
    if (panel.hidden || switching || ended || audio.seeking || !current() || drawing) return;
    const { cue } = clipAt(current(), audio.currentTime);
    if (!cue?.text) { stopHighlight(); return; }
    const { href, id } = cue.text;
    const doc = view.spokenDocument(href);
    const target = id && doc?.getElementById(id);
    let place;
    if (target) {
      const range = doc.createRange();
      range.selectNodeContents(target);
      place = view.rangePlacement(range);
      if (shown?.cue !== cue || shown?.doc !== doc) {
        view.setSpoken({
          href, type: "application/xhtml+xml",
          locations: { fragments: [id], cssSelector: selectorFor(target, doc) },
          text: { highlight: range.toString() },
        });
        shown = { cue, doc };
      }
    } else stopHighlight();

    const visible = view.book.sections[view.lastLocation?.section.current]?.id === href;
    if (followed === cue || (visible && (!target || place !== "elsewhere"))) return;
    followed = cue;
    const navigation = generation;
    drawing = true;
    try {
      await view.goTo({ href, type: "application/xhtml+xml", locations: id ? { fragments: [id] } : {} });
      if (navigation === generation && !panel.hidden &&
          view.lastLocation?.locator.href === href) onNavigate();
    } catch {
      // A broken fragment cannot block playback.
    } finally {
      drawing = false;
      if (!panel.hidden && current()) void follow();
    }
  }

  async function load(indexToPlay, from, play = false) {
    const track = tracks[indexToPlay];
    if (!track || panel.hidden) return;
    const change = ++generation;
    switching?.abort();
    clearTimeout(clipTimer);
    const controller = new AbortController();
    switching = controller;
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]);
    const sameTrack = index === indexToPlay && !audio.error && audio.readyState >= 1 && Date.now() < expiresAt;
    index = indexToPlay;
    wantsPlay = play;
    ended = false;
    stopHighlight();
    followed = null;
    prev.disabled = index === 0;
    next.disabled = index + 1 === tracks.length;
    status.textContent = "";
    try {
      if (!sameTrack) {
        audio.pause();
        audio.removeAttribute("src");
        audio.load();
        const stream = await mint(track.href, signal);
        signal.throwIfAborted();
        expiresAt = stream.expiresAt;
        audio.src = stream.url;
        audio.playbackRate = Number(rate.value);
        if (audio.readyState < 1) {
          await new Promise((resolve, reject) => {
            audio.addEventListener("loadedmetadata", resolve, { once: true, signal });
            audio.addEventListener("error", reject, { once: true, signal });
            signal.addEventListener("abort", reject, { once: true });
          });
        }
      }
      const end = Math.min(track.end, audio.duration);
      if (!(end > track.start)) throw Error("The audio recording is shorter than its timings.");
      audio.currentTime = Math.max(track.start, Math.min(from, end - 0.01));
      switching = null;
      status.textContent = "";
      if (play) await audio.play();
      if (change === generation) updateClip();
    } catch {
      if (change === generation && !panel.hidden) {
        switching = null;
        audio.pause();
        status.textContent = "Could not play this part of the narration.";
      }
    } finally {
      controller.abort();
    }
  }

  function advance() {
    if (switching || ended || panel.hidden || !current()) return;
    if (tracks[index + 1]) {
      void load(index + 1, tracks[index + 1].start, !audio.paused || audio.ended);
    } else {
      ended = true;
      audio.pause();
      stopHighlight();
      remember();
    }
  }

  function updateClip() {
    clearTimeout(clipTimer);
    const track = current();
    if (switching || !track || panel.hidden || ended || audio.seeking || audio.readyState < 1) return;
    if (audio.currentTime >= track.end) { advance(); return; }
    const { cue, next } = clipAt(track, audio.currentTime);
    if (!cue && next) {
      stopHighlight();
      audio.currentTime = next.start;
      return;
    }
    void follow();
    // SMIL excludes audio between clip intervals. Check the boundary
    // against the media clock so timers cannot cut a clip short.
    if (active && Number.isFinite(cue?.end)) {
      const delay = (cue.end - audio.currentTime) * 1000 / audio.playbackRate;
      clipTimer = setTimeout(updateClip, Math.max(15, Math.min(1000, delay)));
    }
  }

  function close() {
    if (panel.hidden) return;
    remember();
    generation++;
    clearTimeout(clipTimer);
    switching?.abort();
    switching = null;
    audio.pause();
    audio.removeAttribute("src");
    audio.load();
    panel.hidden = true;
    toggle.setAttribute("aria-expanded", "false");
    stopHighlight();
    active = false;
    wantsPlay = false;
    onClose();
  }

  toggle.hidden = false;
  toggle.addEventListener("click", async () => {
    if (!panel.hidden) { close(); return; }
    onOpen();
    panel.hidden = false;
    toggle.setAttribute("aria-expanded", "true");
    status.textContent = "Loading narration…";
    const opening = ++generation;
    try {
      loading ||= loadTracks(view, files);
      tracks = await loading;
      if (opening !== generation) return;
      if (!tracks.length) throw Error("No playable narration was found.");
      const start = saved() || pageCue() || { index: 0, at: tracks[0].start };
      await load(start.index, start.at);
    } catch (error) {
      if (opening === generation) status.textContent = error.message || "The read-aloud timings could not be loaded.";
      loading = null;
    }
  });

  function closeFromControl() {
    close();
    toggle.focus();
  }

  toggle.addEventListener("keydown", event => event.stopPropagation());
  panel.addEventListener("keydown", event => {
    event.stopPropagation();
    if (event.key === "Escape") {
      event.preventDefault();
      closeFromControl();
    }
  });
  panel.querySelector("[data-overlay-close]").addEventListener("click", closeFromControl);
  fromPage.addEventListener("click", () => {
    if (!tracks?.length) return;
    const start = pageCue();
    if (start) void load(start.index, start.at, true);
    else status.textContent = "This page has no narration timings.";
  });
  prev.addEventListener("click", () => { if (index > 0) void load(index - 1, tracks[index - 1].start, !audio.paused); });
  next.addEventListener("click", () => { if (tracks[index + 1]) void load(index + 1, tracks[index + 1].start, !audio.paused); });
  rate.addEventListener("change", () => { audio.playbackRate = Number(rate.value); });
  audio.addEventListener("play", () => {
    wantsPlay = true;
    if (ended) { ended = false; audio.currentTime = current().start; }
  });
  audio.addEventListener("playing", () => {
    if (panel.hidden || switching) return;
    active = true;
    retrying = false;
    onPlaying();
    updateClip();
  });
  for (const event of ["pause", "waiting", "seeking", "ended", "error"]) {
    audio.addEventListener(event, () => {
      active = false;
      clearTimeout(clipTimer);
      if (!panel.hidden) onPaused();
    });
  }
  audio.addEventListener("error", () => {
    if (panel.hidden || switching || !current()) return;
    if (!retrying && Date.now() >= expiresAt - 60_000) {
      retrying = true;
      void load(index, audio.currentTime || current().start, wantsPlay);
    } else {
      status.textContent = "Could not play this part of the narration.";
    }
  });
  audio.addEventListener("ended", advance);
  audio.addEventListener("ratechange", updateClip);
  audio.addEventListener("seeked", () => {
    followed = null;
    updateClip();
    if (!audio.seeking) remember();
  });
  audio.addEventListener("timeupdate", () => {
    if (switching || !current() || panel.hidden || audio.seeking) return;
    updateClip();
    if (!audio.seeking && performance.now() - lastCheckpoint >= 5000) {
      lastCheckpoint = performance.now();
      remember();
      if (active) onCheckpoint();
    }
  });
  audio.addEventListener("pause", () => {
    if (!switching && audio.paused && !audio.error) wantsPlay = false;
    remember();
  });
  window.addEventListener("pagehide", remember);
  return {
    close,
    get open() { return !panel.hidden; },
    get active() { return active; },
    get playing() { return !panel.hidden && (active || (!audio.paused && !audio.ended)); },
  };
}
