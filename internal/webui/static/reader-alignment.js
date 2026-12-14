// Canonical chapter text and DOM boundaries for timing maps from internal/epub.
import { sectionHrefIn } from "./reader-restore.js";

const blocks = new Set(["p", "li", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6"]);
const skip = new Set(["head", "script", "style", "template"]);
const cache = new WeakMap();

export function alignmentIndex(doc) {
  if (cache.has(doc)) return cache.get(doc);
  let text = "", raw = "";
  const points = [], source = [];
  const segmenter = new Intl.Segmenter("und", { granularity: "grapheme" });
  function flush() {
    let separator = text ? "\n" : "";
    for (const { segment, index } of segmenter.segment(raw)) {
      if (/^\p{White_Space}+$/u.test(segment)) {
        if (text && !separator) separator = " ";
        continue;
      }
      if (separator) {
        text += separator;
        points.push(null);
        separator = "";
      }
      const part = segment.normalize("NFC");
      text += part;
      const from = source[index], to = source[index + segment.length - 1];
      for (let i = 0; i < part.length; i++) points.push({ from, to });
    }
    raw = "";
    source.length = 0;
  }
  function visit(el) {
    if (el.nodeType === 3) {
      raw += el.data;
      for (let i = 0; i < el.data.length; i++) source.push({ node: el, offset: i });
      return;
    }
    if (el.nodeType !== 1 || skip.has(el.localName) || el.hasAttribute("hidden") ||
        el.getAttribute("aria-hidden") === "true" ||
        /(?:^|\s)(noteref|footnote|endnote)(?:$|\s)/.test(el.getAttribute("epub:type") || "")) return;
    const boundary = blocks.has(el.localName);
    if (boundary) flush();
    for (const child of el.childNodes) visit(child);
    if (boundary) flush();
  }
  visit(doc.body);
  flush();
  const result = { text, points };
  cache.set(doc, result);
  return result;
}

export function verifiedSpan(text, cue) {
  const pattern = cue.before + cue.text + cue.after;
  let start = cue.start_offset;
  if (start < cue.before.length || !text.startsWith(pattern, start - cue.before.length)) {
    const at = text.indexOf(pattern);
    if (at < 0 || text.indexOf(pattern, at + 1) >= 0) return null;
    start = at + cue.before.length;
  }
  return { start, end: start + cue.text.length };
}

export function cueAt(cues, time) {
  let lo = 0, hi = cues.length;
  while (lo < hi) {
    const mid = (lo + hi) >>> 1;
    if (cues[mid].start_ms <= time) lo = mid + 1;
    else hi = mid;
  }
  const cue = cues[lo - 1];
  return cue && cue.confidence >= 80 && time < cue.end_ms ? cue : null;
}

// sectionResource pairs a cue's chapter with the mapping resource that
// covers it. Manifest cue paths are decoded while mapping hrefs keep
// the locator's escaped spelling, so both go through sectionHrefIn.
export function sectionResource(href, resources, sections, resolveKey) {
  const section = sectionHrefIn(href, sections, resolveKey);
  if (!section) return { section: null, resource: null };
  const resource = (resources || []).find(
    (r) => r && (r.href === href || sectionHrefIn(r.href, sections, resolveKey) === section),
  ) || null;
  return { section, resource };
}

export function alignedRange(doc, cue) {
  const { text, points } = alignmentIndex(doc);
  const span = verifiedSpan(text, cue);
  if (!span) return null;
  const from = points[span.start]?.from, to = points[span.end - 1]?.to;
  if (!from || !to) return null;
  const range = doc.createRange();
  range.setStart(from.node, from.offset);
  range.setEnd(to.node, to.offset + 1);
  return { range, fraction: span.start / text.length };
}
