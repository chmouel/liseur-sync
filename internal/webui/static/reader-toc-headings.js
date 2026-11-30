import { archiveKey } from "./reader-chapters.js";

const HEADING_LEVELS = { h1: 1, h2: 2, h3: 3 };
const HEADING_SELECTOR = "h1, h2, h3, h4, h5, h6";
const HEADING_TAGS = new Set(["h1", "h2", "h3", "h4", "h5", "h6"]);

// A TOC that names fewer than a tenth of the spine's documents cannot
// place a reader in the book, and an empty one is the same problem at
// its worst. Below eight documents the ratio is meaningless (a four
// chapter book with one TOC entry is fine).
export function headingFallbackNeeded(toc, sections, packageHref = "") {
  if (!Array.isArray(sections) || sections.length < 8) return false;
  return tocTargets(toc, sections, packageHref).size * 10 < sections.length;
}

export function tocTargets(toc, sections, packageHref = "") {
  const indexes = new Map();
  sections.forEach((section, index) => {
    const key = archiveKey(section?.id);
    if (key) indexes.set(key, index);
  });
  const packageBase = packageHref ? packageHref.slice(0, packageHref.lastIndexOf("/") + 1) : "";
  const targets = new Set();
  const visit = list => {
    if (!Array.isArray(list)) return;
    for (const item of list) {
      if (item?.href) {
        const direct = archiveKey(item.href);
        const relative = archiveKey(item.href, packageBase);
        const index = indexes.has(direct) ? indexes.get(direct) : indexes.get(relative);
        if (index !== undefined) targets.add(index);
      }
      visit(item?.subitems);
    }
  };
  visit(toc);
  return targets;
}

export function countTOCEntries(toc) {
  if (!Array.isArray(toc)) return 0;
  return toc.reduce((count, item) => count + 1 + countTOCEntries(item?.subitems), 0);
}

function normalizeText(text) {
  return typeof text === "string" ? text.replace(/\s+/g, " ").trim() : "";
}

// Cheap by design: these documents are parsed but never laid out, so a
// computed style would be unknown. The attribute checks catch the
// publisher's own hiding without a browser.
function hiddenHeading(heading) {
  for (let node = heading; node; node = node.parentElement) {
    if (node.hasAttribute?.("hidden")) return true;
    if (/display\s*:\s*none/i.test(node.getAttribute?.("style") || "")) return true;
  }
  return false;
}

function tagOf(node) {
  return node?.localName?.toLowerCase() || "";
}

function idOf(node) {
  return node?.getAttribute?.("id") || "";
}

// headingTarget picks the id a reader can follow to this heading. Only a
// real id attribute will do: Readium reaches a fragment with
// getElementById and nothing else, so `<a name="chapter">` is not
// somewhere it can go.
//
// The order is the one the publisher's markup makes trustworthy: the
// heading's own id, then an element carrying an id immediately above it,
// then the nearest ancestor id — but only when the heading opens that
// element, since any other id points at the top of a section the heading
// is somewhere inside. The ancestor walk is bounded by the markup's own
// nesting and stops at the body.
function headingTarget(heading) {
  const own = idOf(heading);
  if (own) return own;
  const before = heading.previousElementSibling;
  if (before && !HEADING_TAGS.has(tagOf(before))) {
    const id = idOf(before);
    if (id) return id;
  }
  for (let node = heading.parentElement; node; node = node.parentElement) {
    const tag = tagOf(node);
    if (tag === "body" || tag === "html") break;
    const id = idOf(node);
    if (!id) continue;
    return node.querySelector?.(HEADING_SELECTOR) === heading ? id : "";
  }
  return "";
}

export function headingEntries(headings, docHref) {
  const entries = [];
  for (const heading of headings || []) {
    const level = HEADING_LEVELS[tagOf(heading)];
    if (!level || hiddenHeading(heading)) continue;
    const label = normalizeText(heading.textContent);
    if (!label) continue;
    const anchor = headingTarget(heading);
    entries.push({ level, label, href: docHref + (anchor ? "#" + anchor : "") });
  }
  return entries;
}

export function nestHeadingEntries(entries) {
  const roots = [];
  const stack = [];
  for (const entry of entries || []) {
    const item = { label: entry.label, href: entry.href, subitems: [] };
    while (stack.length && stack.at(-1).level >= entry.level) stack.pop();
    if (stack.length) stack.at(-1).item.subitems.push(item);
    else roots.push(item);
    stack.push({ level: entry.level, item });
  }
  return roots;
}

export function buildHeadingTOC(sections, entriesPerSection) {
  const entries = [];
  sections.forEach((section, index) => {
    if (section?.id && entriesPerSection[index]?.length) entries.push(...entriesPerSection[index]);
  });
  return nestHeadingEntries(entries);
}

export function preferredTOC(toc, sections, entries, packageHref = "") {
  if (!headingFallbackNeeded(toc, sections, packageHref)) return toc;
  const built = buildHeadingTOC(sections, entries);
  return countTOCEntries(built) > countTOCEntries(toc) ? built : toc;
}

// Reads every spine document once, keeps the headings it found and drops
// the parsed document straight away: the scan covers the whole book, and
// holding that many documents would cost more than the fallback is worth.
export async function loadSectionHeadings(resources, sections, concurrency = 4) {
  const entries = new Array(sections.length).fill(null);
  let next = 0;
  const worker = async () => {
    while (next < sections.length) {
      const index = next++;
      const id = sections[index]?.id;
      if (!id) continue;
      const type = resources.entries?.get(id)?.type || "";
      if (type && !/xhtml|html/i.test(type)) continue;
      try {
        const doc = await resources.document(id, false);
        entries[index] = headingEntries(doc.querySelectorAll("h1, h2, h3"), id);
      } catch {
        entries[index] = null;
      }
    }
  };
  await Promise.all(Array.from({ length: Math.min(concurrency, sections.length) }, worker));
  return entries;
}
