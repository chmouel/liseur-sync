import { test } from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile, mkdir, rm } from "node:fs/promises";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { resolve } from "node:path";
import { gzipSync, brotliCompressSync } from "node:zlib";

async function annotationChecks() {
  const { ReaderEngine } = await import("/reader-engine.js");
  const CFI = await import("/vendor/foliate/epubcfi.js");
  const check = (value, message) => { if (!value) throw new Error(message); };
  const engine = new ReaderEngine();
  engine.packageHref = "OEBPS/package.opf";
  engine.packageDocument = new DOMParser().parseFromString(`
    <package xmlns="http://www.idpf.org/2007/opf">
      <metadata/><manifest>
        <item id="one" href="one.xhtml"/>
        <item id="nav" href="nav.xhtml"/>
        <item id="two" href="two%20words.xhtml"/>
      </manifest><spine>
        <itemref idref="one"/><itemref idref="nav" linear="no"/>
        <itemref id="chapter-two" idref="two"/>
      </spine>
    </package>`, "application/xml");
  engine.book = { sections: [{ id: "OEBPS/one.xhtml" }, { id: "OEBPS/two words.xhtml" }] };
  engine.resources = { resolveKey: path => decodeURIComponent(path) };
  const doc = new DOMParser().parseFromString('<html xmlns="http://www.w3.org/1999/xhtml"><head/><body><p>Selected chapter text.</p></body></html>', "application/xhtml+xml");
  doc.documentElement.dataset.readerHref = "OEBPS/two words.xhtml";
  const range = doc.createRange();
  range.setStart(doc.querySelector("p").firstChild, 0);
  range.setEnd(doc.querySelector("p").firstChild, 8);
  for (const collapsed of [false, true]) {
    if (collapsed) range.collapse(true);
    const cfi = engine.getCFIForRange(doc, range);
    const { href, parsed } = engine.cfiHref(cfi);
    check(href === "OEBPS/two words.xhtml", "annotation CFI must resolve past the non-linear spine entry");
    check(CFI.toElement(engine.packageDocument, CFI.collapse(parsed)[0]).getAttribute("idref") === "two",
      "package CFI must identify the actual itemref");
    const local = Array.isArray(parsed) ? [parsed.at(-1)] : { ...parsed, parent: [parsed.parent.at(-1)] };
    const restored = CFI.toRange(doc, local);
    check(restored.toString() === range.toString() && restored.collapsed === collapsed,
      "highlights and bookmarks must round-trip through the package CFI");
  }
  engine.packageDocument.querySelector('itemref[idref="two"]').remove();
  let error;
  try { engine.getCFIForRange(doc, range); } catch (caught) { error = caught; }
  check(error, "missing spine items must not produce fabricated CFIs");
  return "annotation checks passed";
}

async function storageChecks() {
  const s = await import("/offline-storage.js");
  const { drainOfflineOutbox, offlineSync, readingSync } = await import("/offline-sync.js");
  const check = (value, message) => { if (!value) throw new Error(message); };
  const rejected = async (fn, message) => {
    let error;
    try { await fn(); } catch (caught) { error = caught; }
    check(error, message);
  };
  const partition = location.origin + "/sync/";
  const account = "reader", deviceID = "device";
  await s.setActiveAccount(partition, account);
  let context = { ...await s.accountContext(partition, account), deviceID };
  const bookID = "book", workID = "work";
  const root = "/v1/books/book/publication/digest/";
  const initialNote = { id: "server-note", rev: 1, kind: "note", body: "server", work_id: workID };
  let remoteAnnotations = [initialNote];
  let remotePosition = { op_id: "server-position", work_id: workID, progression: 0.4 };
  let retainedPositions;
  const reply = (body, url, status = 200) => {
    const response = new Response(JSON.stringify(body), {
      status, headers: { "Content-Type": "application/json" },
    });
    if (url) Object.defineProperty(response, "url", { value: url });
    return response;
  };
  const publicationRequest = async path => {
    check(path.startsWith("v1/"), "transport must strip deployment prefix exactly once");
    check(!path.includes("must-not-download"), "discarded publication code must not become a download dependency");
    check(!path.includes("#"), "resource fragments must not enter transport paths");
    const url = partition + path;
    if (path.endsWith("manifest.json")) return reply({
      metadata: { title: "A book" },
      links: [
        { rel: "package", href: root + "resources/package.opf" },
        { rel: "http://readium.org/position-list", href: root + "positions.json" },
      ],
      readingOrder: [{ href: root + "resources/chapter.xhtml", type: "application/xhtml+xml" }],
    }, url);
    if (path.endsWith("positions.json")) return reply({ positions: [] }, url);
    if (path.includes("/positions?")) return reply({ ops: [remotePosition], furthest: retainedPositions }, url);
    if (path.endsWith("/annotations")) return reply({ annotations: remoteAnnotations }, url);
    const response = new Response(`<html xmlns="http://www.w3.org/1999/xhtml"><head>
      <script src="/must-not-download/script.js"></script>
      <link rel="preload" href="/must-not-download/preload.js"/>
      </head><body>Book
      <iframe src="/must-not-download/frame.xhtml"></iframe>
      <object data="/must-not-download/object.xhtml"><img src="/must-not-download/fallback.jpg"/></object>
      <a href="/must-not-download/navigation">Not a resource dependency</a>
      <svg xmlns="http://www.w3.org/2000/svg"><use href="chapter.xhtml#fragment"/></svg>
      </body></html>`,
      { headers: { "Content-Type": "application/xhtml+xml" } });
    Object.defineProperty(response, "url", { value: url });
    return response;
  };
  await s.downloadPublication({ ...context, bookID, workID, request: publicationRequest });
  let book = await s.getReadySnapshot({ ...context, bookID });
  check(book.resourceHrefs.length === 2 && book.resourceHrefs.every(href => !href.includes("#")),
    "fragment references share the existing archive resource");
  check(book.localPosition.progression === 0.4, "download seeds server reading position");
  check((await s.listOfflineAnnotations({ ...context, bookID }))[0].body === "server",
    "download seeds server annotations");

  for (const encoding of ["gzip", "br", "identity"]) {
    await s.downloadPublication({ ...context, bookID, workID, request: path =>
      path.includes("/resources/")
        ? fetch(partition + path, { headers: { "X-Test-Encoding": encoding } })
        : publicationRequest(path) });
    check(await s.getReadySnapshot({ ...context, bookID }), `${encoding} resources must complete the download`);
  }
  for (const encoding of [null, "identity"]) {
    await rejected(() => s.downloadPublication({ ...context, bookID, workID, request: async path => {
      const response = await publicationRequest(path);
      if (path.includes("/resources/")) {
        response.headers.set("Content-Length", "99999");
        if (encoding) response.headers.set("Content-Encoding", encoding);
      }
      return response;
    } }), "identity resource length mismatches must still reject the download");
  }

  // A cancel that lands after the resources are in must still leave the
  // copy the reader already had, not commit the one they cancelled. The
  // fake transport ignores the signal, so reconciliation finishes and
  // only the check before the commit can stop it.
  const keptCopy = await s.getReadySnapshot({ ...context, bookID });
  const cancel = new AbortController();
  const reconcileSignals = [];
  await rejected(() => s.downloadPublication({ ...context, bookID, workID, signal: cancel.signal,
    request: (path, options) => {
      if (path.includes("/positions?") || path.includes("/annotations")) {
        reconcileSignals.push(options?.signal);
        cancel.abort();
      }
      return publicationRequest(path, options);
    } }), "a download cancelled during reconciliation must reject");
  check(reconcileSignals.length === 2 && reconcileSignals.every(signal => signal === cancel.signal),
    "reconciliation requests must carry the download's cancel signal");
  check((await s.getReadySnapshot({ ...context, bookID }))?.key === keptCopy.key,
    "a download cancelled before its commit must keep the existing offline copy");

  const queue = async (id, body, queueID, deleted = false, rev = 0) => {
    const annotation = { id, work_id: workID, kind: "note", body, rev, pending: true, deleted };
    await s.queueOfflineAnnotation({ ...context, bookID, annotation, queueID,
      payload: deleted ? { method: "delete", id, rev }
        : { method: "write", annotation: { ...annotation, base_rev: rev } } });
  };
  const pending = () => s.listOfflineOutbox({ ...context, kind: "annotation" });
  await queue("note", "first", "create");
  let attempted = await s.attemptOfflineRecord(context, (await pending())[0].key);
  await queue("note", "newer", "edit");
  check((await pending()).find(row => row.id === "create").payload.annotation.body === "first",
    "in-flight payload stays immutable after edit");
  await s.acknowledgeOfflineAnnotation(context, attempted, { id: "note", body: "first", rev: 1, seq: 1 });
  let local = (await s.listOfflineAnnotations({ ...context, bookID })).find(row => row.id === "note");
  check(local.body === "newer" && local.pending && local.rev === 1, "ack preserves newer edit");
  check((await pending())[0].payload.annotation.base_rev === 1, "successor advances revision");
  attempted = await s.attemptOfflineRecord(context, (await pending())[0].key);
  await queue("note", "newer", "delete", true, 1);
  await s.acknowledgeOfflineAnnotation(context, attempted, { id: "note", body: "newer", rev: 2, seq: 2 });
  check((await pending())[0].payload.rev === 2, "pending deletion advances revision");
  local = (await s.listOfflineAnnotations({ ...context, bookID })).find(row => row.id === "note");
  check(local.deleted && local.pending, "ack must not resurrect deleted note");
  await drainOfflineOutbox(context, async (path, options) => {
    check(options.method === "DELETE" && path.endsWith("rev=2"), "delete uses acknowledged revision");
    return reply({ rev: 3, seq: 3 });
  });
  await queue("creating", "first", "creating");
  attempted = await s.attemptOfflineRecord(context, (await pending())[0].key);
  await queue("creating", "", "delete-creating", true);
  await s.acknowledgeOfflineAnnotation(context, attempted, { id: "creating", body: "first", rev: 1 });
  check((await pending())[0].payload.rev === 1, "deleting in-flight create retains deletion intent");
  await drainOfflineOutbox(context, async () => reply({ rev: 2 }));
  await queue("unsent", "unsent", "unsent");
  await queue("unsent", "", "discard-unsent", true);
  check(!(await pending()).length, "unattempted create/delete needs no invalid rev-zero request");
  await rejected(() => queue("empty", "  ", "empty"), "empty standalone note rejected locally");

  const payload = { session_id: "session", work_id: workID, active_ms: 1000 };
  await s.saveOfflineSessionCheckpoint({ ...context, bookID, checkpoint: { id: "session" } });
  await s.finishOfflineSession({ ...context, bookID, payload });
  await rejected(() => s.finishOfflineSession({ ...context, bookID, payload: { ...payload, active_ms: 2000 } }),
    "finalized payload cannot be overwritten");
  await queue("bad", "bad", "bad");
  await queue("invalid", "invalid", "invalid");
  await queue("good", "good", "good");
  const sent = [];
  await drainOfflineOutbox(context, async (path, options) => {
    sent.push(path);
    if (path === "v1/sessions") return reply({ accepted: 1 });
    const annotation = JSON.parse(options.body).annotations[0];
    return annotation.id === "bad" ? reply({ error: "invalid note" }, "", 400)
      : annotation.id === "invalid" ? reply({ results: [{ id: annotation.id, status: "invalid", reason: "a note requires a body" }] })
      : reply({ results: [{ id: annotation.id, status: "applied", rev: 1 }] });
  });
  check(sent.includes("v1/sessions") && (await pending()).length === 0,
    "permanent annotation error does not stop sessions or other annotations");
  await rejected(() => s.finishOfflineSession({ ...context, bookID, payload: { ...payload, active_ms: 2000 } }),
    "delivered session retains immutable identity");
  await queue("retryable", "retryable", "retryable");
  await drainOfflineOutbox(context, async () => reply({ error: "temporary failure" }, "", 500));
  const retryable = (await pending()).find(row => row.id === "retryable");
  check(retryable?.state === "pending" && retryable.error === "temporary failure",
    "unexpected server errors stay retryable with an error");
  await drainOfflineOutbox(context, async () =>
    reply({ results: [{ id: "retryable", status: "applied", rev: 1 }] }));
  check(!(await pending()).some(row => row.id === "retryable"),
    "retryable outbox records recover after a later success");
  await s.saveOfflineSessionCheckpoint({ ...context, bookID, checkpoint: { id: "session" } });
  check(!await s.getOfflineSessionCheckpoint({ ...context, bookID }), "late checkpoint cannot recreate finalized session");
  await s.saveOfflineSessionCheckpoint({ ...context, bookID, checkpoint: { id: "next-session" } });
  await s.finishOfflineSession({ ...context, bookID, payload });
  check((await s.getOfflineSessionCheckpoint({ ...context, bookID })).id === "next-session",
    "late finalization cannot clear a newer sitting checkpoint");

  await queue("local", "local pending", "local");
  remoteAnnotations = [{ ...initialNote, id: "fresh", body: "remote update" }];
  remotePosition = { ...remotePosition, progression: 0.8 };
  retainedPositions = [{ op_id: "retained-outside-window", work_id: workID, progression: 0.95,
    edition_sha: "retained", device_id: "remote", seq: 1,
    locator: { href: "original.xhtml", locations: { totalProgression: 0.95 } } }];
  await s.saveReadingPosition({ ...context, bookID, op: { op_id: "local-position", progression: 0.6 } });
  await s.reconcileOfflineBook(context, book, publicationRequest);
  local = await s.listOfflineAnnotations({ ...context, bookID });
  check(local.some(row => row.id === "local") && local.some(row => row.id === "fresh") &&
    !local.some(row => row.id === "server-note"), "pull merges pending writes and removes absent server notes");
  check((await s.getReadySnapshot({ ...context, bookID })).localPosition.progression === 0.6,
    "pull never overwrites queued local position");
  check((await s.getReadySnapshot({ ...context, bookID })).furthest.some(op =>
    op.op_id === "retained-outside-window" && op.locator.href === "original.xhtml"),
  "snapshot refresh retains full server maxima absent from the recent ops window");
  await new Promise(resolve => setTimeout(resolve, 5));
  const latestPosition = { op_id: "a-newer-position", progression: 0.2,
    locator: { href: "chapter.xhtml", locations: { progression: 0.2 } } };
  await s.saveReadingPosition({ ...context, bookID, op: latestPosition });
  await s.removeBookSnapshots({ ...context, bookID });
  check(!await s.getReadySnapshot({ ...context, bookID }), "removal discards publication snapshots");
  await s.downloadPublication({ ...context, bookID, workID, request: publicationRequest });
  book = await s.getReadySnapshot({ ...context, bookID });
  check(JSON.stringify(book.localPosition) === JSON.stringify(latestPosition),
    "replacement snapshot restores the latest queued position, including its locator");
  check((await s.listOfflineOutbox({ ...context, kind: "position" })).length === 2,
    "restoring a replacement snapshot preserves queued operations");

  const positionPosts = [];
  await drainOfflineOutbox(context, async (path, options) => {
    if (path !== "v1/ops") return reply({ results: [] });
    positionPosts.push(JSON.parse(options.body).ops[0].op_id);
    return reply({ error: "temporary failure" }, "", 503);
  });
  check(positionPosts.join(",") === "local-position", "a deferred page blocks newer pages of the same work");
  const firstPosition = (await s.listOfflineOutbox({ ...context, kind: "position" }))[0];
  await s.saveReadingPosition({ ...context, bookID, op: firstPosition.payload });
  check((await s.listOfflineOutbox({ ...context, kind: "position" }))[0].attempted,
    "saving a retry does not erase its transmission evidence");
  check((await s.getReadySnapshot({ ...context, bookID })).localPosition.op_id === latestPosition.op_id,
    "saving an older retry cannot replace the local head");
  await rejected(() => s.saveReadingPosition({ ...context, bookID,
    op: { ...firstPosition.payload, progression: 0.9 } }), "queued position IDs have immutable payloads");
  await drainOfflineOutbox(context, async (path, options) => {
    if (path !== "v1/ops") return reply({ results: [] });
    const op = JSON.parse(options.body).ops[0];
    positionPosts.push(op.op_id);
    return reply({ results: [{ op_id: op.op_id, status: "applied" }] });
  });
  check(positionPosts.join(",") === "local-position,local-position,a-newer-position",
    "recovery sends the old position before the latest, including a deliberate backward move");

  const oversized = { op_id: "oversized-position", work_id: workID, progression: 0.4,
    locator: { href: "chapter.xhtml", text: { highlight: "x".repeat(20000) } } };
  await s.saveReadingPosition({ ...context, bookID, op: oversized, requireSnapshot: false });
  let oversizedAttempts = 0;
  await drainOfflineOutbox(context, async (path, options) => {
    if (path !== "v1/ops") return reply({ results: [] });
    oversizedAttempts++;
    const op = JSON.parse(options.body).ops[0];
    if (oversizedAttempts === 1) {
      check(op.locator, "the first oversized attempt keeps its locator");
      return reply({ code: "locator_too_large", limit: 128 }, "", 413);
    }
    check(!op.locator, "the retry drops only the refused locator");
    return reply({ results: [{ op_id: op.op_id, status: "applied" }] });
  });
  check(oversizedAttempts === 1, "a size refusal leaves the reduced payload for a later drain");
  await drainOfflineOutbox(context, async (path, options) => {
    if (path !== "v1/ops") return reply({ results: [] });
    const op = JSON.parse(options.body).ops[0];
    check(!op.locator, "the later drain retries the reduced payload");
    return reply({ results: [{ op_id: op.op_id, status: "applied" }] });
  });
  check(!(await s.listOfflineOutbox({ ...context, kind: "position" }))
    .some(row => row.id === oversized.op_id), "the reduced retry is acknowledged");

  const originalNow = Date.now;
  try {
    Date.now = () => 100;
    await s.saveReadingPosition({ ...context, bookID, op: { ...latestPosition, op_id: "z-first" } });
    Date.now = () => 50;
    await s.saveReadingPosition({ ...context, bookID, op: { ...latestPosition, op_id: "a-last" } });
  } finally { Date.now = originalNow; }
  check((await s.listOfflineOutbox({ ...context, kind: "position" })).map(row => row.id).join(",") === "z-first,a-last",
    "a clock moving backwards cannot reorder page turns");

  // An online book has no downloaded snapshot, and its reading still has
  // to outlive a closed tab. The durable baseline lives beside it: it is
  // what makes a later disagreement answerable.
  const online = "online-book";
  const page = (id, progression) => ({ op_id: id, work_id: workID, progression });
  await rejected(() => s.saveReadingPosition({ ...context, bookID: online, workID, op: page("needs-snapshot", 0.3) }),
    "an offline reader still needs its book on disk");
  await s.saveReadingPosition({ ...context, bookID: online, workID, requireSnapshot: false, op: page("online-1", 0.3) });
  let reading = await s.readingState({ ...context, bookID: online });
  check(reading.local.op_id === "online-1" && !reading.baseline && reading.workID === workID,
    "a queued online page is this device's position, and nothing is agreed yet");
  await s.removeOfflineOutbox({ ...context, kind: "position", id: "online-1" });
  reading = await s.readingState({ ...context, bookID: online });
  check(reading.baseline.op_id === "online-1" && !reading.local,
    "an acknowledged page is what both sides now know");
  await s.saveReadingPosition({ ...context, bookID: online, workID, requireSnapshot: false, op: page("online-2", 0.5) });
  await s.agreeReadingBaseline({ ...context, bookID: online, workID, baseline: page("elsewhere", 0.7) });
  reading = await s.readingState({ ...context, bookID: online });
  check(reading.baseline.op_id === "elsewhere" && reading.local.op_id === "online-2",
    "answering a disagreement by staying keeps this device's own page owed");
  await s.agreeReadingBaseline({ ...context, bookID: online, workID, baseline: page("elsewhere", 0.7), settled: true });
  reading = await s.readingState({ ...context, bookID: online });
  check(!reading.local, "taking the other position puts this device there too");
  await s.removeOfflineOutbox({ ...context, kind: "position", id: "online-2", settle: false });
  reading = await s.readingState({ ...context, bookID: online });
  check(reading.baseline.op_id === "elsewhere" &&
    !(await s.listOfflineOutbox({ ...context, kind: "position" })).some(row => row.id === "online-2"),
    "a withdrawn page leaves the queue without ever being agreed on");
  // A withdrawn page must stop being this device's position too, or the
  // reader is offered a catch-up to a page that exists nowhere.
  await s.saveReadingPosition({ ...context, bookID: online, workID, requireSnapshot: false, op: page("online-3", 0.55) });
  await s.discardOfflineOutbox({ ...context, kind: "position", id: "online-3" });
  reading = await s.readingState({ ...context, bookID: online });
  check(!reading.local && reading.baseline.op_id === "elsewhere",
    "a discarded page stops being this device's local position");
  check(reading.furthest[0].op_id === "elsewhere",
    "accepting, withdrawing and discarding never erase the observed maximum");
  const peak = { ...page("observed-peak", 0.8), edition_sha: "edition", device_id: "foreign",
    locator: { href: "original.xhtml", locations: { totalProgression: 0.8 } } };
  await Promise.all([
    s.observeReadingPositions({ ...context, bookID: online, workID, ops: [peak] }),
    s.observeReadingPositions({ ...context, bookID: online, workID,
      ops: [{ ...peak, op_id: "newer-lower", progression: 0.31 }] }),
  ]);
  reading = await s.readingState({ ...context, bookID: online });
  check(reading.furthest.find(op => op.edition_sha === "edition").op_id === peak.op_id,
    "concurrent observation transactions preserve the full peak before lower overwrite");
  const detached = { ...context, partition: partition + "|https://api.example/" };
  detached.epoch = await s.setActiveAccount(detached.partition, account);
  await s.observeReadingPositions({ ...detached, bookID: online, workID, ops: [peak] });
  check((await s.readingState({ ...detached, bookID: online })).furthest[0].locator.href === "original.xhtml",
    "detached origin history persists without a publication snapshot");
  await s.clearActiveAccount(detached.partition);
  await rejected(() => s.observeReadingPositions({ ...detached, bookID: online, workID, ops: [peak] }),
    "an expired detached account cannot write history");
  const staleBook = "stale-maxima";
  await s.saveReadingPosition({ ...context, bookID: staleBook, workID,
    requireSnapshot: false, op: page("newer-tab", 0.31) });
  const db = await s.openOfflineDB();
  await new Promise((resolve, reject) => {
    const tx = db.transaction("reading", "readwrite");
    const store = tx.objectStore("reading");
    const request = store.index("book").getAll([partition, account, staleBook]);
    request.onsuccess = () => {
      const record = request.result[0];
      record.updatedAt = Date.now() + 60000;
      store.put(record);
    };
    tx.oncomplete = resolve;
    tx.onabort = () => reject(tx.error);
  });
  db.close();
  await s.saveReadingPosition({ ...context, bookID: staleBook, workID,
    requireSnapshot: false, op: page("late-tab-peak", 0.85) });
  const late = await s.readingState({ ...context, bookID: staleBook });
  check(late.local.op_id === "newer-tab" && late.furthest[0].op_id === "late-tab-peak",
    "rejecting a stale tab's current write still transactionally retains its peak");

  // Raising furthest_floor drops settled and pre-floor maxima while
  // keeping any position still queued in the outbox.
  const floorBook = "floor-book";
  await s.saveReadingPosition({ ...context, bookID: floorBook, workID,
    requireSnapshot: false, op: page("settled-98", 0.9831) });
  await s.removeOfflineOutbox({ ...context, kind: "position", id: "settled-98", seq: 10 });
  await s.saveReadingPosition({ ...context, bookID: floorBook, workID,
    requireSnapshot: false, op: page("pending-52", 0.52) });
  await s.observeReadingPositions({
    ...context, bookID: floorBook, workID,
    ops: [{ ...page("remote-41", 0.4159), edition_sha: "other-edition", device_id: "phone", seq: 12 }],
    furthestFloor: 11,
  });
  const afterFloor = await s.readingState({ ...context, bookID: floorBook });
  check(afterFloor.furthestFloor === 11, "readingState persists the raised furthest floor");
  check(!afterFloor.furthest.some(op => op.op_id === "settled-98"),
    "raising furthest_floor prunes settled pre-floor maxima");
  check(afterFloor.furthest.some(op => op.op_id === "pending-52") &&
    afterFloor.furthest.some(op => op.op_id === "remote-41"),
    "raising furthest_floor preserves pending outbox writes and post-floor maxima");
  await s.observeReadingPositions({
    ...context, bookID: floorBook, workID,
    ops: [
      page("cached-unseq-99", 0.99),
      { ...page("post-floor-45", 0.45), edition_sha: "post-floor-edition", seq: 15 },
    ],
    furthestFloor: 14,
  });
  const afterSecondFloor = await s.readingState({ ...context, bookID: floorBook });
  check(!afterSecondFloor.furthest.some(op => op.op_id === "cached-unseq-99") &&
    afterSecondFloor.furthest.some(op => op.op_id === "post-floor-45"),
    "raising furthest_floor drops unsequenced non-pending observations from incoming ops");
  await s.removeOfflineOutbox({ ...context, kind: "position", id: "pending-52", settle: false });

  // Two windows of one account share one queue and one lock. Whichever
  // holds the lock does the sending; the other finds nothing left to do
  // rather than putting the same page turn on the wire twice.
  const handoffWork = "handoff-work";
  const seen = [];
  let credential = "old", accepting = true;
  const readerRequest = async (path, options) => {
    if (path === "v1/sessions") return reply({ accepted: 1 });
    if (path.startsWith("v1/annotations")) {
      const body = options.body ? JSON.parse(options.body).annotations[0] : null;
      return reply({ results: [{ id: body?.id, status: "applied", rev: 1 }], rev: 1 });
    }
    const op = JSON.parse(options.body).ops[0];
    const applied = reply({ results: [{ op_id: op.op_id, status: "applied" }] });
    if (op.work_id !== handoffWork) return applied;
    seen.push(`${credential}:${op.op_id}:${op.progression}`);
    return accepting ? applied : reply({ error: "The reading credential expired." }, "", 401);
  };
  const queuePage = (id, progression) => s.saveReadingPosition({
    ...context, bookID: "handoff-book", workID: handoffWork, requireSnapshot: false,
    op: { op_id: id, work_id: handoffWork, progression },
  });
  const owed = async () => (await s.listOfflineOutbox({ ...context, kind: "position" }))
    .filter(row => row.payload.work_id === handoffWork).map(row => row.id).join(",");
  await queuePage("handoff-1", 0.25);
  const tabA = readingSync({ context, request: readerRequest });
  const tabB = readingSync({ context, request: readerRequest });
  await Promise.all([tabA.trigger(), tabB.trigger()]);
  check(seen.join(",") === "old:handoff-1:0.25", "two windows take turns on one queue", seen.join(","));
  check(!(await owed()), "a delivered page leaves the shared queue", await owed());

  // A credential that expires mid-drain is the transport's problem. The
  // page stays owed with the bytes it was written with, and goes out
  // under the new credential — from whichever window is still open.
  accepting = false;
  await queuePage("handoff-2", 0.4);
  await tabA.trigger();
  check(seen.at(-1) === "old:handoff-2:0.4" && await owed() === "handoff-2",
    "a page the credential could not carry stays owed", seen.join(",") + " | " + await owed());
  await rejected(() => queuePage("handoff-2", 0.9), "an owed page cannot be rewritten while it waits");
  credential = "new"; accepting = true;
  tabA.stop();
  await tabB.trigger();
  check(seen.at(-1) === "new:handoff-2:0.4" && !(await owed()),
    "the renewed credential replays the same bytes from the surviving window", seen.join(","));
  tabB.stop();

  await queuePage("unload-peak", 0.9);
  await queuePage("unload-current", 0.3);
  const unloadCalls = [];
  const departing = readingSync({
    context,
    request: async (path, options) => {
      if (path === "v1/ops") {
        const op = JSON.parse(options.body).ops[0];
        unloadCalls.push({ id: op.op_id, keepalive: options.keepalive });
      }
      return readerRequest(path, options);
    },
  });
  await departing.leave();
  departing.stop();
  check(JSON.stringify(unloadCalls) === JSON.stringify([
    { id: "unload-peak", keepalive: true },
    { id: "unload-current", keepalive: true },
  ]), "unloading drains peak before current under the shared queue lock with keepalive");

  // A verdict the server will repeat forever ends the change instead of
  // parking it. `id_reused` is the one worth being sure about: it does
  // not say the sitting was lost, it says the server already has it, so
  // there is nothing to ask the reader and nothing to keep.
  let stuckSeen = [];
  const spentCalls = [];
  const spentRequest = async (path, options) => {
    if (path === "v1/sessions") {
      spentCalls.push("session");
      return reply({ code: "id_reused", session_id: "spent-session" }, "", 409);
    }
    const op = JSON.parse(options.body).ops[0];
    spentCalls.push(op.op_id);
    return reply({ results: [{ op_id: op.op_id, status: "conflict",
      reason: "op_id reused with a different payload" }] });
  };
  await queuePage("spent-page", 0.6);
  await s.finishOfflineSession({ ...context, bookID: "handoff-book",
    payload: { session_id: "spent-session", work_id: handoffWork, active_ms: 1 } });
  const spending = readingSync({ context, request: spentRequest, bookID: "handoff-book",
    onStuck: records => { stuckSeen = records; } });
  await spending.trigger();
  spending.stop();
  check(spentCalls.includes("spent-page") && spentCalls.includes("session"),
    "both changes were offered once", spentCalls.join(","));
  check(!(await s.listOfflineOutbox({ ...context, kind: "session", state: null }))
    .some(row => row.id === "spent-session"),
    "a spent session id leaves the queue without a tombstone");
  // An op conflict is not that sentence in another shape. It says a
  // *different* position already owns that id, so this page was never
  // stored, and dropping it would lose it quietly.
  check(stuckSeen.length === 1 && stuckSeen[0].id === "spent-page",
    "an op refused as a conflict is named to the reader", JSON.stringify(stuckSeen));
  await s.discardOfflineOutbox({ ...context, kind: "position", id: "spent-page" });

  // `unknown_edition` is recoverable by re-resolving, so neither a
  // position nor a session refused with it may be silently discarded.
  let unknownEdStuck = [];
  const unknownEdRequest = async (path, options) => {
    if (path === "v1/sessions") {
      return reply({ code: "unknown_edition", item_index: 0,
        session_id: "unknown-ed-session", work_id: handoffWork,
        error: "session unknown-ed-session: unknown edition for work" }, "", 400);
    }
    const op = JSON.parse(options.body).ops[0];
    return reply({ code: "unknown_edition", item_index: 0,
      op_id: op.op_id, work_id: handoffWork,
      error: "op unknown-ed-page: unknown edition for work" }, "", 400);
  };
  await queuePage("unknown-ed-page", 0.65);
  await s.finishOfflineSession({ ...context, bookID: "handoff-book",
    payload: { session_id: "unknown-ed-session", work_id: handoffWork, active_ms: 1 } });
  const unknownEdSync = readingSync({ context, request: unknownEdRequest, bookID: "handoff-book",
    onStuck: records => { unknownEdStuck = records; } });
  await unknownEdSync.trigger();
  unknownEdSync.stop();
  check(unknownEdStuck.some(row => row.id === "unknown-ed-page" && row.details?.code === "unknown_edition") &&
    unknownEdStuck.some(row => row.id === "unknown-ed-session"),
    "unknown_edition keeps both position and session visible in the stuck panel",
    JSON.stringify(unknownEdStuck));
  await s.discardOfflineOutbox({ ...context, kind: "position", id: "unknown-ed-page" });
  await s.discardOfflineOutbox({ ...context, kind: "session", id: "unknown-ed-session" });

  // A refusal the queue cannot classify is the reader's to answer, and
  // the answer has to actually end it.
  let forbidden = true;
  const answerRequest = async (path, options) => {
    if (path !== "v1/ops") return reply({ results: [] });
    const op = JSON.parse(options.body).ops[0];
    return forbidden ? reply({ error: "not yours" }, "", 403)
      : reply({ results: [{ op_id: op.op_id, status: "applied" }] });
  };
  const answering = readingSync({ context, request: answerRequest, bookID: "handoff-book",
    onStuck: records => { stuckSeen = records; } });
  await queuePage("answerable", 0.7);
  await answering.trigger();
  check(stuckSeen.length === 1 && stuckSeen[0].id === "answerable" && stuckSeen[0].error === "not yours",
    "a refusal nothing can classify is named to the reader", JSON.stringify(stuckSeen));
  const elsewhere = readingSync({ context, request: answerRequest, bookID: "another-book",
    onStuck: records => { stuckSeen = records; } });
  await elsewhere.trigger();
  elsewhere.stop();
  check(!stuckSeen.length, "a stuck change from another book is not raised over this one");
  await s.retryOfflineOutbox({ ...context, kind: "position", id: "answerable" });
  forbidden = false;
  await answering.trigger();
  check(!stuckSeen.length && !(await owed()),
    "trying again delivers the refused change and empties the report", await owed());
  forbidden = true;
  await queuePage("discardable", 0.8);
  await answering.trigger();
  check(stuckSeen.length === 1 && stuckSeen[0].id === "discardable", "the next refusal is reported too");
  await s.discardOfflineOutbox({ ...context, kind: "position", id: "discardable" });
  await answering.trigger();
  answering.stop();
  check(!stuckSeen.length && !(await owed()), "discarding ends the change for good", await owed());

  // An annotation is never one of these. Discarding its outbox row would
  // leave the reader's own words in the annotation store still marked
  // unsaved, with nothing left to save them, so a refused annotation is
  // settled by its own dialog and never offered a Discard button here.
  await queue("stuck-note", "mine", "conflicted");
  const conflicting = readingSync({
    context, bookID,
    request: async path => path.startsWith("v1/annotations")
      ? reply({ server: { id: "stuck-note", body: "theirs", rev: 9 } }, "", 409)
      : reply({ results: [] }),
    onStuck: records => { stuckSeen = records; },
  });
  await conflicting.trigger();
  conflicting.stop();
  const conflicted = (await s.listOfflineOutbox({ ...context, kind: "annotation", state: null }))
    .find(row => row.id === "conflicted");
  check(conflicted?.state === "conflict" && !stuckSeen.some(row => row.id === "conflicted"),
    "a conflicted annotation waits for its own dialog, not for the stuck panel: " +
    JSON.stringify({ state: conflicted?.state, stuck: stuckSeen.map(row => row.id) }));

  // A refused annotation is not a conflict and gets no dialog. It must
  // still be able to end, and ending it takes the note with it when the
  // server never accepted a version of it — otherwise the reader keeps a
  // note marked unsaved that nothing will ever save.
  await queue("bad-note", "mine", "refused");
  const refusing = readingSync({
    context, bookID,
    request: async path => path.startsWith("v1/annotations")
      ? reply({ results: [{ id: "bad-note", status: "invalid", reason: "a note requires a body" }] })
      : reply({ results: [] }),
    onStuck: records => { stuckSeen = records; },
  });
  await refusing.trigger();
  refusing.stop();
  check(stuckSeen.some(row => row.id === "refused"),
    "an annotation the server called invalid is named to the reader: " +
    JSON.stringify(stuckSeen.map(row => row.id)));
  await s.discardOfflineOutbox({ ...context, kind: "annotation", id: "refused" });
  check(!(await s.listOfflineAnnotations({ ...context, bookID })).some(row => row.id === "bad-note") &&
    !(await s.listOfflineOutbox({ ...context, kind: "annotation", state: null }))
      .some(row => row.id === "refused"),
    "discarding a never-accepted annotation takes the note with it");

  // An annotation the server already holds survives a discard: only the
  // rejected mutation goes. The note keeps the refused text but stays
  // marked unsaved, because the reader's words were not accepted and
  // only the server can say what replaced them. A refused deletion
  // brings the note back the same way.
  await queue("kept-note", "my edit", "rejected-edit", false, 3);
  const tookEdit = await s.discardOfflineOutbox({ ...context, kind: "annotation", id: "rejected-edit" });
  let kept = (await s.listOfflineAnnotations({ ...context, bookID })).find(row => row.id === "kept-note");
  check(tookEdit === "kept-note" && kept && kept.pending && !kept.deleted,
    "discarding a refused edit owns the note and leaves it marked unsaved: " +
    JSON.stringify({ tookEdit, kept }));
  await queue("kept-note", "my edit", "rejected-delete", true, 3);
  await s.discardOfflineOutbox({ ...context, kind: "annotation", id: "rejected-delete" });
  kept = (await s.listOfflineAnnotations({ ...context, bookID })).find(row => row.id === "kept-note");
  check(kept && !kept.deleted && kept.pending,
    "discarding a refused deletion brings the note back: " + JSON.stringify(kept));

  // *Try again* is not *Discard*: it must leave the reader's payload and
  // the local copy it will deliver exactly where they are.
  await queue("retried-note", "my words", "retried", false, 3);
  await s.markOfflineOutbox({ ...context, kind: "annotation", id: "retried",
    state: "failed", error: "a note requires a body" });
  await s.retryOfflineOutbox({ ...context, kind: "annotation", id: "retried" });
  const revived = (await s.listOfflineOutbox({ ...context, kind: "annotation" }))
    .find(row => row.id === "retried");
  const untouched = (await s.listOfflineAnnotations({ ...context, bookID }))
    .find(row => row.id === "retried-note");
  check(revived?.state === "pending" && revived.payload.annotation.body === "my words" &&
    untouched?.body === "my words" && untouched.pending,
    "trying again keeps the reader's words queued and local: " +
    JSON.stringify({ state: revived?.state, local: untouched }));

  // A stale selection must not reach past the record it named. Queueing
  // a newer mutation replaces the failed one, so discarding the stale
  // record owns nothing and the newer words are left to be delivered.
  await queue("superseded-note", "first words", "stale", false, 3);
  await s.markOfflineOutbox({ ...context, kind: "annotation", id: "stale",
    state: "failed", error: "nope" });
  await queue("superseded-note", "second words", "fresh", false, 3);
  const claimed = await s.discardOfflineOutbox({ ...context, kind: "annotation", id: "stale" });
  const survivor = (await s.listOfflineAnnotations({ ...context, bookID }))
    .find(row => row.id === "superseded-note");
  const newer = (await s.listOfflineOutbox({ ...context, kind: "annotation" }))
    .find(row => row.id === "fresh");
  check(!claimed && survivor?.body === "second words" && survivor.pending &&
    newer?.payload.annotation.body === "second words",
    "discarding a superseded annotation record owns nothing and leaves the newer words: " +
    JSON.stringify({ claimed, survivor, queued: newer?.payload?.annotation?.body }));

  // The restore that follows a discard takes a request, and a reader in
  // another tab can author in the meantime. The write refuses while
  // anything is queued for that annotation, so the server's version
  // never lands on top of words that are still going out.
  const refused = await s.restoreOfflineAnnotation({ ...context, bookID,
    id: "superseded-note", annotation: { id: "superseded-note", body: "server words", rev: 4 } });
  const guarded = (await s.listOfflineAnnotations({ ...context, bookID }))
    .find(row => row.id === "superseded-note");
  check(!refused && guarded?.body === "second words",
    "a restore refuses while a mutation is queued for that annotation: " +
    JSON.stringify({ refused, guarded }));
  await s.discardOfflineOutbox({ ...context, kind: "annotation", id: "fresh" });
  const accepted = await s.restoreOfflineAnnotation({ ...context, bookID,
    id: "superseded-note", annotation: { id: "superseded-note", body: "server words", rev: 4 } });
  check(accepted && (await s.listOfflineAnnotations({ ...context, bookID }))
    .find(row => row.id === "superseded-note")?.body === "server words",
    "with the queue empty the server's version is what the reader keeps");

  // A page the server refused is only a claim about where the reader
  // was, and the next page turn makes it wrong. It leaves the queue
  // then, because reviving it afterwards would land it behind the newer
  // page and make an old position the server's newest one.
  const ordering = "ordering-book";
  const turn = (id, progression) => ({ op_id: id, work_id: workID, progression });
  await s.saveReadingPosition({ ...context, bookID: ordering, workID,
    op: turn("refused-page", 0.31), requireSnapshot: false });
  await s.markOfflineOutbox({ ...context, kind: "position", id: "refused-page",
    state: "failed", error: "HTTP 403" });
  await s.saveReadingPosition({ ...context, bookID: ordering, workID,
    op: turn("newer-page", 0.32), requireSnapshot: false });
  const pages = (await s.listOfflineOutbox({ ...context, kind: "position", state: null }))
    .filter(row => row.bookID === ordering).map(row => row.id);
  check(pages.join(",") === "newer-page",
    "a newer page retires one the server refused for good: " + JSON.stringify(pages));


  await s.clearOfflineAccount(partition, account);
  await s.setActiveAccount(partition, account);
  context = { ...await s.accountContext(partition, account), deviceID };
  const originalFetch = globalThis.fetch;
  let signedIn = false, redirectedLogin = false, actualAccount = account, actualDevice = deviceID, posts = 0;
  globalThis.fetch = async (url, options) => {
    if (url.endsWith("/ui/offline/account")) {
      if (redirectedLogin) {
        const response = new Response("<html>Sign in</html>");
        Object.defineProperty(response, "redirected", { value: true });
        return response;
      }
      return reply({ account: actualAccount, csrf: "csrf" }, "", signedIn ? 200 : 401);
    }
    if (url.endsWith("/ui/reader/token")) return reply({ token: "secret" });
    if (url.endsWith("/v1/token")) return reply({ account_id: actualAccount, device_id: actualDevice });
    if (url.endsWith("/v1/annotations")) {
      posts++;
      const annotation = JSON.parse(options.body).annotations[0];
      return reply({ results: [{ id: annotation.id, status: "applied", rev: 1 }] });
    }
    throw new Error("Unexpected request: " + url);
  };
  let syncStatus = "";
  const sync = offlineSync({ context, base: partition, onStatus: message => { syncStatus = message; } });
  await queue("reconnect", "pending", "reconnect");
  await sync.trigger();
  check(posts === 0, "signed-out coordinator does not send");
  redirectedLogin = true;
  await sync.trigger();
  check(posts === 0 && syncStatus === "Sign in again to sync offline changes.",
    "redirected login HTML is handled as expired authentication, not parsed as JSON");
  redirectedLogin = false;
  signedIn = true;
  await sync.trigger();
  check(posts === 1 && !(await pending()).length, "manual retry recovers after reauthentication");
  await queue("later", "later", "later");
  s.notifyOfflineChange("write", partition);
  for (let i = 0; i < 50 && posts < 2; i++) await new Promise(resolve => setTimeout(resolve, 20));
  check(posts === 2, "local writes wake running coordinator");
  await queue("online-event", "later", "online-event");
  globalThis.dispatchEvent(new Event("online"));
  await sync.trigger();
  check(posts === 3, "online event drains new local work");
  await queue("foreground-event", "later", "foreground-event");
  document.dispatchEvent(new Event("visibilitychange"));
  await sync.trigger();
  check(posts === 4, "foreground event drains new local work");
  sync.stop();
  actualDevice = "other-device";
  const other = offlineSync({ context, base: partition });
  await queue("bound", "bound", "bound");
  await other.trigger();
  check(posts === 4, "different device cannot mutate queued records");
  other.stop();
  actualDevice = deviceID;
  actualAccount = "other-account";
  const switched = offlineSync({ context, base: partition });
  await switched.trigger();
  check(posts === 4, "different account cannot mutate queued records");
  switched.stop();
  actualAccount = account;
  signedIn = false;
  const originalTimeout = globalThis.setTimeout;
  const scheduled = [];
  globalThis.setTimeout = (callback, delay) => {
    scheduled.push({ callback, delay });
    return 0;
  };
  const bounded = offlineSync({ context, base: partition });
  try {
    await bounded.trigger();
    for (let i = 0; i < 5; i++) await scheduled[i].callback();
    check(scheduled.map(item => item.delay).join(",") === "1000,3000,10000,30000,30000,30000",
      "foreground retries continue at a bounded rate through a long outage");
    signedIn = true;
    await scheduled[5].callback();
    check(posts === 5, "recovery needs neither a page turn nor a new online event");
  } finally {
    bounded.stop();
    globalThis.setTimeout = originalTimeout;
  }
  globalThis.fetch = originalFetch;

  // Reading state is as private as anything else here, so logout has to
  // take it with everything else.
  await s.agreeReadingBaseline({ ...context, bookID: online, workID, baseline: page("kept", 0.4) });
  check((await s.readingState({ ...context, bookID: online })).baseline.op_id === "kept",
    "reading state survives an ordinary reload");

  const old = context;
  const version = await s.accountVersion(partition);
  let releaseDownload, downloading;
  const blocked = new Promise(resolve => { releaseDownload = resolve; });
  const started = new Promise(resolve => { downloading = resolve; });
  const lateDownload = s.downloadPublication({ ...old, bookID, workID, request: async path => {
    if (path.includes("/resources/")) { downloading(); await blocked; }
    return publicationRequest(path);
  } });
  await started;
  await s.clearOfflineAccount(partition, account);
  await rejected(() => s.setActiveAccount(partition, account, version),
    "an old account handshake cannot undo logout");
  await s.setActiveAccount(partition, account);
  releaseDownload();
  await rejected(() => lateDownload, "in-flight download cannot commit after logout and relogin");
  await rejected(() => s.queueOfflineAnnotation({ ...old, bookID,
    annotation: { id: "late", kind: "note", body: "private" },
    payload: { method: "write", annotation: { id: "late" } } }), "old reader cannot write after relogin");
  await rejected(() => s.finishOfflineSession({ ...old, bookID, payload }), "late session cannot repopulate logout");
  await rejected(() => s.acknowledgeOfflineAnnotation(old, attempted, { id: "creating", rev: 1 }),
    "late acknowledgement cannot repopulate logout");
  await rejected(() => s.downloadPublication({ ...old, bookID, request: publicationRequest }),
    "late download cannot repopulate logout");
  check(!(await s.listOfflineAnnotations({ ...old, bookID })).length &&
    !(await s.listReadySnapshots(partition, account)).length &&
    !(await s.readingState({ ...old, bookID: online })), "logout leaves no private rows");
  return "IndexedDB publication, mutation, session, reconciliation, coordinator and logout checks passed";
}

test("offline state invariants in real Chromium IndexedDB", {
  skip: !process.env.SMOKE_CHROME, timeout: 80000,
}, async () => {
  const staticRoot = resolve(import.meta.dirname, "../static");
  const server = createServer(async (req, res) => {
    if (req.url === "/") { res.end("<!doctype html><title>Offline tests</title>"); return; }
    if (req.url.startsWith("/sync/v1/books/book/publication/digest/resources/")) {
      const body = Buffer.from(`<html xmlns="http://www.w3.org/1999/xhtml"><head/><body>${"Book text. ".repeat(150)}</body></html>`);
      const encoding = req.headers["x-test-encoding"];
      const encoded = encoding === "gzip" ? gzipSync(body) : encoding === "br" ? brotliCompressSync(body) : body;
      res.writeHead(200, { "Content-Type": "application/xhtml+xml", "Content-Encoding": encoding,
        "Content-Length": encoded.length });
      res.end(encoded);
      return;
    }
    const path = resolve(staticRoot, "." + req.url);
    if (!path.startsWith(staticRoot + "/")) { res.writeHead(404).end(); return; }
    try { res.setHeader("Content-Type", "text/javascript"); res.end(await readFile(path)); }
    catch { res.writeHead(404).end(); }
  });
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const profile = resolve(import.meta.dirname, ".offline-chrome-" + process.pid);
  await mkdir(profile);
  const proc = spawn(process.env.SMOKE_CHROME, [
    "--headless=new", "--no-sandbox", "--disable-gpu", "--remote-debugging-port=0",
    "--user-data-dir=" + profile, "about:blank",
  ], { stdio: ["ignore", "ignore", "pipe"] });
  let ws;
  try {
    const endpoint = await new Promise((resolve, reject) => {
      let output = "";
      proc.once("error", reject);
      proc.stderr.on("data", data => {
        output += data;
        const match = output.match(/ws:\/\/[^\s]+/);
        if (match) resolve(match[0]);
      });
    });
    ws = new WebSocket(endpoint);
    await once(ws, "open");
    let id = 0;
    const waiting = new Map();
    ws.addEventListener("message", event => {
      const message = JSON.parse(event.data);
      if (!waiting.has(message.id)) return;
      const { resolve, reject } = waiting.get(message.id);
      waiting.delete(message.id);
      message.error ? reject(new Error(JSON.stringify(message.error))) : resolve(message.result);
    });
    const send = (method, params, sessionId) => new Promise((resolve, reject) => {
      waiting.set(++id, { resolve, reject });
      ws.send(JSON.stringify({ id, method, params, sessionId }));
    });
    const tab = async () => {
      const { targetId } = await send("Target.createTarget", { url: "about:blank" });
      const { sessionId } = await send("Target.attachToTarget", { targetId, flatten: true });
      await send("Page.navigate", { url: `http://127.0.0.1:${server.address().port}/` }, sessionId);
      for (let i = 0; i < 100; i++) {
        const result = await send("Runtime.evaluate", { expression: "document.title", returnByValue: true }, sessionId);
        if (result.result.value === "Offline tests") return sessionId;
        await new Promise(resolve => setTimeout(resolve, 20));
      }
      throw new Error("browser did not navigate");
    };
    const evaluate = async (session, expression) => {
      const result = await send("Runtime.evaluate", {
        expression, awaitPromise: true, returnByValue: true,
      }, session);
      assert.equal(result.exceptionDetails, undefined, JSON.stringify(result.exceptionDetails));
      return result.result.value;
    };
    const first = await tab();
    assert.match(await evaluate(first, `(${annotationChecks.toString()})()`), /checks passed/);
    assert.match(await evaluate(first, `(${storageChecks.toString()})()`), /checks passed/);
    const second = await tab();
    await evaluate(first, `(async () => {
      const s = await import("/offline-storage.js");
      window.release = await s.claimOfflineReader({ partition: location.origin, account: "locks" }, "book");
    })()`);
    assert.equal(await evaluate(second, `(async () => {
      const s = await import("/offline-storage.js");
      try { await s.claimOfflineReader({ partition: location.origin, account: "locks" }, "book"); return false; }
      catch { return true; }
    })()`), true, "second tab cannot restore a session owned by first tab");
    await evaluate(first, "window.release()");
    assert.equal(await evaluate(second, `(async () => {
      const s = await import("/offline-storage.js");
      const release = await s.claimOfflineReader({ partition: location.origin, account: "locks" }, "book");
      release(); return true;
    })()`), true, "reader claim can transfer after release");
  } finally {
    ws?.close();
    const exited = once(proc, "exit");
    proc.kill("SIGTERM");
    await exited;
    server.close();
    await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 });
  }
});
