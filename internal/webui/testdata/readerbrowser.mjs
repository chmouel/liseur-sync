// Throwaway harness: drives real Chromium over CDP to prove the reader
// renders. Not part of the committed suite.
import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const chrome = process.env.SMOKE_CHROME;
const url = process.env.SMOKE_URL;
const cookie = process.env.SMOKE_COOKIE;
const host = process.env.SMOKE_HOST;
// Two-origin mode (ADR-0007 phase 3): the reader hostname has to resolve
// somewhere, and it is not in DNS. Chrome will map it for us.
const mapHost = process.env.SMOKE_MAP;
const detached = process.env.SMOKE_DETACHED === '1';
// NaN-guard mode (the position-jumps fix): synthetic relocate events
// with a NaN then a finite fraction, watching whether the reader pushes.
const nan = process.env.SMOKE_NAN === '1';
// Session mode (ADR-0030): hides and shows the tab with a skewed clock,
// watching what the reader posts to /v1/sessions.
const sessions = process.env.SMOKE_SESSIONS === '1';
// SVG-spine mode: the fixture's spine has an SVG page and a bitmap page
// instead of XHTML; watches that both render as a decoded <img> off a
// blob URL rather than a blank frame or a direct (nonexistent) archive
// URL, and that the SVG page's embedded script never ran.
const svg = process.env.SMOKE_SVG === '1';
// Prompt mode (ADR-0045): the account keeps a template, so the top bar
// has a button that copies a filled-in prompt about the selected
// passage. Watches that it appears only with a selection, that what it
// copies is substituted from where the reader is, and that a refused
// clipboard hands the text over in a dialog instead of losing it.
const promptMode = process.env.SMOKE_PROMPT === '1';
const liveMode = process.env.SMOKE_LIVE === '1';
// How many pages the fixture has, counted from the archive by the Go
// side with Readium's recipe (ADR-0032). The footer has to agree, or the
// browser and the app are naming different pages again.
const expectedPages = Number(process.env.SMOKE_PAGES) || 0;

const profile = mkdtempSync(join(tmpdir(), 'smoke-'));
const proc = spawn(chrome, [
  '--headless=new', '--disable-gpu', '--no-sandbox',
  '--window-size=800,600',
  '--remote-debugging-port=0', `--user-data-dir=${profile}`,
  ...(mapHost ? [`--host-resolver-rules=MAP ${mapHost} 127.0.0.1`] : []),
  'about:blank',
], { stdio: ['ignore', 'ignore', 'pipe'] });
// The profile is a real Chromium user-data directory, and this
// harness runs several times per suite. Left behind they fill /tmp
// within a few dozen runs, and what breaks then is whatever wants space
// next, which is rarely this test. So every way out removes one.
const removeProfile = () => {
  try {
    rmSync(profile, { recursive: true, force: true, maxRetries: 3 });
  } catch {
    // A profile left behind is untidy; a cleanup that fails the run is
    // worse, and by here the answer is already printed.
  }
};

// The last resort, for the ways out that are not finish(): a crash, or a
// signal. The browser may still be writing when this runs, so it is
// best-effort by nature.
process.on('exit', () => {
  proc.kill();
  removeProfile();
});
process.on('SIGTERM', () => process.exit(1));
process.on('SIGINT', () => process.exit(1));

// finish is the ordinary way out. It waits for the browser to actually
// go before deleting its profile: asking it to quit and deleting in the
// same breath leaves the directory behind half emptied, because the
// browser writes a few more files on its way out. The wait is bounded,
// since a browser that will not close must not hold up the run.
let finishing = false;
const finish = async (code) => {
  // A second caller waits here rather than killing the browser twice.
  if (finishing) return new Promise(() => {});
  finishing = true;
  proc.kill();
  await new Promise((resolve) => {
    const giveUp = setTimeout(resolve, 5000);
    proc.once('close', () => {
      clearTimeout(giveUp);
      resolve();
    });
  });
  removeProfile();
  process.exit(code);
};

// A failed check throws, and Node's own answer to that is to exit
// straight away — which lands on the synchronous net above and races the
// browser to its own directory. Losing that race is how a failing run
// used to leave a hundred megabytes behind. So a throw takes the same
// way out as everything else, and the error still reaches the log first.
const abort = (err) => {
  console.error(err);
  finish(1);
};
process.on('uncaughtException', abort);
process.on('unhandledRejection', abort);


const wsURL = await new Promise((res, rej) => {
  let buf = '';
  const to = setTimeout(() => rej(new Error('chrome did not print a devtools url: ' + buf)), 20000);
  proc.stderr.on('data', (d) => {
    buf += d;
    const m = buf.match(/ws:\/\/[^\s]+/);
    if (m) { clearTimeout(to); res(m[0]); }
  });
});

const ws = new WebSocket(wsURL);
await new Promise((r) => ws.addEventListener('open', r, { once: true }));

let nextID = 0;
const pending = new Map();
const consoleErrors = [];
const contexts = [];
ws.addEventListener('message', (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) {
    const { res, rej } = pending.get(msg.id);
    pending.delete(msg.id);
    msg.error ? rej(new Error(JSON.stringify(msg.error))) : res(msg.result);
    return;
  }
  if (msg.method === 'Runtime.executionContextCreated') {
    contexts.push(msg.params.context);
  }
  if (msg.method === 'Runtime.executionContextDestroyed') {
    const i = contexts.findIndex((c) => c.id === msg.params.executionContextId);
    if (i >= 0) contexts.splice(i, 1);
  }
  if (msg.method === 'Log.entryAdded' && msg.params.entry.level === 'error') {
    if (!/favicon/.test(msg.params.entry.url || '')) consoleErrors.push(msg.params.entry.text + ' @ ' + (msg.params.entry.url || ''));
  }
  if (msg.method === 'Runtime.consoleAPICalled' && msg.params.type === 'error') {
    consoleErrors.push(msg.params.args.map((a) => a.value ?? a.description).join(' '));
  }
});

function send(method, params = {}, sessionId) {
  const id = ++nextID;
  return new Promise((res, rej) => {
    const timer = setTimeout(() => {
      pending.delete(id);
      rej(new Error('CDP request timed out: ' + method));
    }, 15000);
    pending.set(id, {
      res: value => { clearTimeout(timer); res(value); },
      rej: error => { clearTimeout(timer); rej(error); },
    });
    ws.send(JSON.stringify({ id, method, params, sessionId }));
  });
}

const { targetId } = await send('Target.createTarget', { url: 'about:blank' });
const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true });
const S = (m, p) => send(m, p, sessionId);

await S('Page.enable');
await S('Runtime.enable');
await S('Log.enable');
await S('Network.enable');
const [name, value] = cookie.split('=');
await S('Network.setCookie', { name, value, domain: host.split(':')[0], path: '/', sameSite: 'Strict' });

if (liveMode) {
  await S('Page.addScriptToEvaluateOnNewDocument', { source: `(() => {
    const original = window.fetch;
    window.__liveReads = 0;
    window.__liveStreams = [];
    window.__liveOwnOps = [];
    window.__liveDelivered = [];
    window.fetch = async function(input, init = {}) {
      const url = typeof input === 'string' ? input : input.url;
      if (init.headers?.Authorization) window.__liveBearer = init.headers.Authorization;
      if (url.endsWith('v1/events')) window.__liveStreams.push(init.signal);
      if (url.endsWith('v1/ops') && init.body) {
        const ops = JSON.parse(init.body).ops || [];
        const mine = ops.filter((op) => !op.op_id.startsWith('live-test-'));
        window.__liveOwnOps.push(...mine);
        // Only this browser's own writes go missing: the test's injected
        // remote pages come from somewhere the outage does not reach.
        if (window.__liveBlockOps && mine.length) throw new TypeError('Failed to fetch');
      }
      const resp = await original.call(this, input, init);
      if (url.endsWith('v1/ops') && init.body && resp.ok) {
        for (const op of JSON.parse(init.body).ops || []) window.__liveDelivered.push(op.op_id);
      }
      if (url.includes('/positions?') && resp.ok) {
        await resp.clone().json();
        window.__liveReads++;
      }
      if (url.endsWith('/resolve') && resp.ok) {
        window.__liveWork = (await resp.clone().json()).work_id;
      }
      return resp;
    };
  })()` });
}
// In two-origin mode the page under test is not the one navigated to:
// the main origin authorised the book and redirected here with the
// credential in the fragment. Everything after this point is the same
// set of checks, which is the point — a reader that behaves differently
// on the second hostname is not the same reader.

const evalIn = async (expr) => {
  const r = await S('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true });
  if (r.exceptionDetails) throw new Error('eval threw: ' + JSON.stringify(r.exceptionDetails));
  return r.result.value;
};

async function waitFor(expression, description, timeout = 10000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if (await evalIn(expression)) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error('Timed out waiting for ' + description);
}

if (process.env.SMOKE_AUDIO_PANEL === '1' || process.env.SMOKE_NARRATION) {
  const { installAudioFixture } = await import('./readeraudiopanelbrowser.mjs');
  await installAudioFixture(S);
}

const languageTest = process.env.SMOKE_LANGUAGE === '1';
const detailsURL = url.replace(/\/read$/, '');
const selectedLanguage = code => `document.readyState === "complete" && !!document.querySelector('.reading-language option[value="${code}"][selected]')`;
const chooseLanguage = (selector, code) => evalIn(`(() => {
  const select = document.querySelector('${selector}');
  select.value = '${code}';
  select.dispatchEvent(new Event('change', { bubbles: true }));
})()`);
if (languageTest) {
  await S('Page.navigate', { url: detailsURL });
  await waitFor(selectedLanguage('en'), 'English on the book page');
  await chooseLanguage('.reading-language select', 'fr');
  await waitFor(selectedLanguage('fr'), 'the saved French preference');
}

await S('Page.navigate', { url });
await waitFor(`(() => {
  const view = document.querySelector('readium-view');
  return Number.isFinite(view?.lastLocation?.fraction) &&
    view?.renderer?.getContents?.().some(({ doc }) => doc?.body) &&
    document.getElementById('reader-status')?.textContent === '';
})()`, 'the publication to open');

const fail = [];
const check = (name, ok, extra = '') => {
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${extra ? ' — ' + extra : ''}`);
  if (!ok) fail.push(name);
};

const title = await evalIn('document.title');
check('page loads', typeof title === 'string' && title.length > 0, title);

if (languageTest) {
  const chapter = text => `document.querySelector('readium-view')?.renderer?.getContents?.()
    .some(({doc}) => doc?.body?.textContent.includes('${text}'))`;
  await waitFor(chapter('Bonjour.'), 'the translated chapter');
  await evalIn("document.getElementById('reader-settings').open = true");
  await waitFor("document.querySelector('#reader-language')?.offsetWidth > 0", 'the reader language picker');
  await chooseLanguage('#reader-language', 'en');
  await waitFor(chapter('First paragraph.'), 'the original chapter', 15000);
  if (!await evalIn("location.hash === '' && document.cookie === ''")) {
    throw new Error('The detached reader retained a credential in its URL or cookies');
  }
  await S('Page.navigate', { url: detailsURL });
  await waitFor(selectedLanguage('en'), 'the saved English preference');
  await finish(0);
}

if (process.env.SMOKE_NARRATION) {
  const { checkNarrationFollowing } = await import('./readeraudiopanelbrowser.mjs');
  await checkNarrationFollowing({ S, evalIn, waitFor, check, url, mode: process.env.SMOKE_NARRATION });
  await finish(fail.length ? 1 : 0);
}

if (process.env.SMOKE_AUDIO_PANEL === '1') {
  const { checkAudioPanel } = await import('./readeraudiopanelbrowser.mjs');
  await checkAudioPanel({ S, evalIn, waitFor, check, url });
  await finish(fail.length ? 1 : 0);
}

if (process.env.SMOKE_FURTHEST === "1") {
  const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
  const wait = async expression => {
    for (let n = 0; n < 100; n++) {
      if (await evalIn(expression)) return true;
      await pause(100);
    }
    return false;
  };
  const storage = `(async () => {
    const cfg = document.getElementById('reader-config').dataset;
    const s = await import(document.querySelector('script[type=module][src$="reader-app.js"]')
      .src.replace('reader-app.js', 'offline-storage.js'));
    const partition = s.storagePartition() + '|' + new URL(cfg.apiBase, location.href).href;
    const account = await s.activeAccount(partition);
    const db = await s.openOfflineDB();
    const rows = await new Promise((resolve, reject) => {
      const request = db.transaction('reading').objectStore('reading').index('book')
        .getAll([partition, account, cfg.book]);
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => reject(request.error);
    });
    db.close();
    return rows[0];
  })()`;
  const goto = async percent => {
    await evalIn("document.getElementById('reader-progress-text').click()");
    await evalIn(`document.getElementById('reader-goto-input').value = '${percent}'; document.getElementById('reader-goto-form').requestSubmit()`);
    await waitFor("!document.getElementById('reader-goto').open",
      "the percentage navigation to finish");
  };
  await goto(70);
  check('detached reader records a local peak', await wait(`(${storage}).then(r => r?.furthest?.some(op => op.progression > 0.6))`));
  const peak = await evalIn(`(${storage}).then(r => r.furthest.reduce((a,b) => a.progression > b.progression ? a : b))`);
  await goto(31);
  check('detached reader keeps a lower current position', await wait(`(${storage}).then(r => r?.local?.progression < 0.4 || r?.baseline?.progression < 0.4)`));
  await pause(2200);
  await S('Page.navigate', { url: process.env.SMOKE_URL });
  check('detached handoff reopens at the lower latest, not the peak', await wait(
    "!!document.querySelector('readium-view')?.lastLocation && document.querySelector('readium-view').lastLocation.fraction < 0.4"));
  check('detached peak survives reopening with its original locator', await evalIn(
    `(${storage}).then(r => r.furthest.some(op => op.op_id === ${JSON.stringify(peak.op_id)} && JSON.stringify(op.locator) === ${JSON.stringify(JSON.stringify(peak.locator))}))`));
  await evalIn("document.getElementById('reader-sync').click()");
  check('detached manual sync exposes the saved peak', await wait(
    "document.getElementById('reader-sync-dialog').open && !document.getElementById('reader-sync-furthest-take').hidden"));
  await evalIn("document.getElementById('reader-sync-furthest-take').click()");
  check('detached furthest restores the saved passage', await wait(
    `!document.getElementById('reader-sync-dialog').open && Math.abs(document.querySelector('readium-view').lastLocation.fraction - ${peak.progression}) < 0.001 && document.querySelector('readium-view').lastLocation.locator.href === ${JSON.stringify(peak.locator.href)}`));
  check('detached history does not install the offline PWA', await evalIn(
    "(async () => !navigator.serviceWorker || !(await navigator.serviceWorker.getRegistrations()).length)()"));
  check('detached origin still has no cookies', await evalIn("document.cookie === ''"));
  ws.close();
  await finish(fail.length ? 1 : 0);
}

// The NaN guard is a self-contained probe: it does not want the render,
// page-turn and annotation battery below, so it runs and exits here.
if (nan) {
  await nanGuard(evalIn, check);
  ws.close();
  await finish(fail.length ? 1 : 0);
}
if (sessions) {
  await sessionGuard(evalIn, check);
  ws.close();
  await finish(fail.length ? 1 : 0);
}
if (svg) {
  await svgGuard(evalIn, check);
  ws.close();
  await finish(fail.length ? 1 : 0);
}
if (promptMode) {
  await promptGuard(evalIn, check, S);
  ws.close();
  await finish(fail.length ? 1 : 0);
}
if (liveMode) {
  await liveGuard(evalIn, check, S);
  ws.close();
  await finish(fail.length ? 1 : 0);
}

if (detached) {
  const where = await evalIn('JSON.stringify({href: location.href, cookie: document.cookie})');
  const at = JSON.parse(where);
  console.log('detached at:', at.href, 'cookie:', JSON.stringify(at.cookie));
  check('the reader was handed off to the other origin',
    at.href.includes(mapHost.split(':')[0]), at.href);
  // The credential must not survive in the address bar, the history
  // entry, or anything the reader might paste to somebody.
  check('the credential was erased from the URL', !at.href.includes('#'), at.href);
  // The whole point of the second hostname: nothing to steal on it.
  check('the reader origin holds no cookie', at.cookie === '', at.cookie);
}

// setReaderTheme picks a palette the way a reader does, then waits for
// the chapter to actually carry it. Ticking the radio only starts the
// work: the engine restyles each chapter document afterwards, so reading
// a colour straight away reads the palette on its way out. The caller
// passes the colour it is about to assert, which is what makes the wait
// a wait rather than a guess at how long the engine needs.
const setReaderTheme = async (value, colour) => {
  await evalIn(`(() => {
    const radio = document.querySelector(
      '#reader-settings-form input[name="theme"][value="${value}"]',
    );
    radio.checked = true;
    radio.dispatchEvent(new Event('input', { bubbles: true }));
  })()`);
  await waitFor(
    `(() => {
      const doc = document.querySelector('readium-view')
        ?.renderer?.getContents?.()[0]?.doc;
      if (!doc) return false;
      return doc.defaultView.getComputedStyle(doc.body).color
        .replace(/\\s/g, '') === ${JSON.stringify(colour)};
    })()`,
    `the ${value} theme to restyle the chapter`,
  );
};

// The engine keeps its frame pool behind a public API, so the probe goes
// through that API rather than depending on its frame layout: the
// chapter documents via renderer.getContents(), the position via
// lastLocation.
const probe = `(() => {
  const view = document.querySelector('readium-view');
  const contents = view?.renderer?.getContents?.() ?? [];
  const doc = contents[0]?.doc;
  const body = doc?.body;
  const loc = view?.lastLocation;
  return JSON.stringify({
    status: document.getElementById('reader-status')?.textContent,
    chapter: document.getElementById('reader-chapter')?.textContent,
    progress: document.getElementById('reader-progress-text')?.textContent,
    page: document.getElementById('reader-page')?.textContent,
    footerShown: (() => {
      const f = document.getElementById('reader-footer');
      if (!f) return false;
      const cs = getComputedStyle(f);
      return cs.display !== 'none' && cs.visibility !== 'hidden' && f.getClientRects().length > 0;
    })(),
    footerMode: document.body.dataset.readerFooter,
    title: document.getElementById('reader-title-text')?.textContent,
    hasDoc: !!doc,
    frameReachable: !!document.querySelector('#reader-view iframe'),
    text: body ? (body.innerText || '').slice(0, 60) : '',
    colour: body ? doc.defaultView.getComputedStyle(body).color : '',
    selectionBackground: body ? doc.defaultView.getComputedStyle(body, '::selection').backgroundColor : '',
    selectionColour: body ? doc.defaultView.getComputedStyle(body, '::selection').color : '',
    selectionTokenBackground: doc
      ? doc.defaultView.getComputedStyle(doc.documentElement).getPropertyValue('--liseur-selection-bg').trim() : '',
    selectionTokenColour: doc
      ? doc.defaultView.getComputedStyle(doc.documentElement).getPropertyValue('--liseur-selection-fg').trim() : '',
    stageBackground: document.getElementById('reader-view')
      ? getComputedStyle(document.getElementById('reader-view')).backgroundColor : '',
    fraction: typeof loc?.fraction === 'number' ? +loc.fraction.toFixed(4) : -1,
    cfi: loc?.cfi || JSON.stringify(loc?.locator || ''),
    ran: doc ? !!doc.documentElement.dataset.publicationRan : null,
    svgRan: doc ? !!doc.documentElement.dataset.svgRan : null,
    extRan: doc ? typeof doc.defaultView.htmx !== 'undefined' : null,
    pageTitle: document.title,
    fontSize: body ? doc.defaultView.getComputedStyle(body).fontSize : '',
    wrapWidth: body && body.firstElementChild
      ? doc.defaultView.getComputedStyle(body.firstElementChild).width : '',
    wrapMaxWidth: body && body.firstElementChild && body.firstElementChild.firstElementChild
      ? doc.defaultView.getComputedStyle(body.firstElementChild.firstElementChild).maxWidth : '',
  });
})()`;

const diag = JSON.parse(await evalIn(probe));
console.log('diag:', JSON.stringify(diag));
if (!diag.hasDoc) { console.error(consoleErrors.join('\n')); ws.close(); await finish(1); }


check('no error banner', !diag.status, diag.status);
check('the engine rendered a chapter', diag.hasDoc && diag.text.length > 10,
  `doc=${diag.hasDoc} text=${JSON.stringify(diag.text)}`);
check('the title came out of the publication', diag.title === 'Moby-Dick', diag.title);
check('reader shows the book: own chapter label',
  diag.chapter === 'Title Page', diag.chapter);
// The footer's page is a Readium position — the same page the app names
// for the same spot (ADR-0032) — and it is a page of the book, not a
// fabrication: n is within m.
const pageOf = (t) => {
  const m = /^(\d+) of (\d+)$/.exec(t || '');
  return m ? { n: +m[1], of: +m[2] } : null;
};
check('the footer shows a page of the book',
  pageOf(diag.page) && pageOf(diag.page).n >= 1 && pageOf(diag.page).n <= pageOf(diag.page).of,
  diag.page);
if (expectedPages) {
  check('the page count is the book\'s positions, as the app counts them',
    pageOf(diag.page)?.of === expectedPages,
    `${diag.page} want m=${expectedPages}`);
}
check('the footer is on screen with the book', diag.footerShown, String(diag.footerShown));
// The arrows keep a touch-sized strip at each edge. They must not reach into
// the rest of the chapter or down over the footer controls.
const readerHitTargets = JSON.parse(await evalIn(`JSON.stringify((() => {
  const hit = (id) => {
    const el = document.getElementById(id);
    const box = el.getBoundingClientRect();
    return document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2)
      ?.closest?.('button')?.id || '';
  };
  const stage = document.querySelector('.reader-stage').getBoundingClientRect();
  const edge = (x) => document.elementFromPoint(x, stage.top + stage.height / 2)?.id || '';
  return {
    progress: hit('reader-progress-text'),
    page: hit('reader-page'),
    left: edge(stage.left + 56),
    right: edge(stage.right - 56),
  };
})())`));
const readerTop = JSON.parse(await evalIn(`JSON.stringify({
  bar: document.querySelector('.reader-bar').getBoundingClientRect().bottom,
  book: document.getElementById('reader-view').getBoundingClientRect().top,
})`));
check('the toolbar does not cover the book viewport', readerTop.book >= readerTop.bar,
  JSON.stringify(readerTop));
check('the page arrows do not cover the reading surface',
  readerHitTargets.left !== 'reader-prev' && readerHitTargets.right !== 'reader-next',
  JSON.stringify(readerHitTargets));
check('the page arrows do not cover the footer controls',
  readerHitTargets.progress === 'reader-progress-text' && readerHitTargets.page === 'reader-page',
  JSON.stringify(readerHitTargets));
// The chapter frame is isolated from the page document; publisher code
// cannot reach the reader shell.
check('the chapter frame is sandboxed and uses a blob URL', await evalIn(`(() => { const f = document.querySelector('#reader-view iframe'); return f?.contentWindow.location.href.startsWith('blob:') && f.sandbox.contains('allow-same-origin') && f.sandbox.contains('allow-scripts') && !f.sandbox.contains('allow-top-navigation'); })()`));

// The publication's own stylesheet is a separate zip entry. The engine
// rewrites the link to a blob URL, which the page CSP has to permit.
//
// Seeing it means asking for the Publisher theme first. A fresh reader
// opens Light, and every theme but Publisher deliberately overrides the
// publication's own colours — so under the default this reads the
// reader's palette rather than the book's, and would pass whether the
// stylesheet had loaded or not.
await setReaderTheme('original', 'rgb(17,34,51)');
const published = JSON.parse(await evalIn(probe));
check('publication stylesheet was applied',
  published.colour.replace(/\s/g, '') === 'rgb(17,34,51)', published.colour);
await setReaderTheme('light', 'rgb(27,27,31)');

// The publication's script must not have run. It sets a data attribute
// on the documentElement; the reader strips script elements from every
// resource and the page CSP — inherited by each blob chapter — refuses
// what stripping might miss. This is the promise the vendored engine
// had to keep.
check('publication script did not run', diag.ran === false, String(diag.ran));

// It must have actually painted: an engine that renders nothing still
// reports a chapter.
const shot = await S('Page.captureScreenshot', { format: 'png' });
const png = Buffer.from(shot.data, 'base64');
if (process.env.SMOKE_SHOT) (await import('node:fs')).writeFileSync(process.env.SMOKE_SHOT, png);
const uniq = new Set(png.subarray(0, 20000)).size;
check('the page painted something', png.length > 8000 && uniq > 40,
  `${png.length} bytes, ${uniq} distinct`);

// The regression this engine was brought in for: the previous renderer
// stopped two pages in. One click is not evidence of a working reader —
// the reported bug survived one click — so this turns the page until the
// book ends and asks how far it got.

// Issue #60: the next chapter has to be fetched and built while this one
// is still being read. Readium's own preload window is measured in
// positions — roughly a kilobyte of text each — so left to itself it
// does not reach for the next chapter until the reader is already
// standing on the last screen or two of this one, and the turn then
// waits for a network round trip. reader-engine.js warms both
// neighbours on every section change instead; what that leaves behind is
// a built document in the publication's cache, before anyone asks.
const nextChapter = await evalIn("document.querySelector('readium-view').book.sections[1].id");
// Assert the built document, not merely that a build was started: the
// map entry appears the moment warming begins, so a check for its
// presence would pass while the chapter was still on the wire — the very
// thing this is here to prevent.
const built = `!!document.querySelector('readium-view').resources?.documents?.has(${JSON.stringify(nextChapter)})`;
let preloaded = false;
for (let i = 0; i < 100 && !preloaded; i++) {
  preloaded = await evalIn(built);
  if (!preloaded) await new Promise(resolve => setTimeout(resolve, 50));
}
const bytes = preloaded && await evalIn(
  `document.querySelector('readium-view').resources.documents.get(${JSON.stringify(nextChapter)}).then(b => b.length)`);
check('the next chapter is built before the reader turns into it', bytes > 0, `${nextChapter}, ${bytes} bytes`);

// A built document is only half of a chapter turn. Readium still has to
// inject its scripts, load the iframe and lay the chapter out in columns,
// and its own pool does not start that until the reader is a couple of
// positions from the end. tools/reader/framepool.js keeps the neighbouring
// chapters in the pool as hidden, loaded frames from the moment a chapter
// opens, which is what makes the turn cost what a page turn does.
const pooled = `!!document.querySelector('readium-view').navigator?.framePool?.pool?.has(${JSON.stringify(nextChapter)})`;
let framed = false;
for (let i = 0; i < 100 && !framed; i++) {
  framed = await evalIn(pooled);
  if (!framed) await new Promise(resolve => setTimeout(resolve, 50));
}
check('the next chapter has a loaded frame before the reader turns into it', framed, nextChapter);
const hiddenFrames = await evalIn(`[...document.querySelector('readium-view').renderer.querySelectorAll('iframe')]
  .filter(frame => frame.style.visibility === 'hidden').length`);
check('the pooled chapter stays out of sight', hiddenFrames >= 1 &&
  (await evalIn(`document.querySelector('readium-view').renderer.getContents().length`)) === 1, `${hiddenFrames} hidden`);

const readerView = "document.querySelector('readium-view')";
const jumpButton = "document.getElementById('reader-jump-back')";
const waitSection = index => waitFor(
  `${readerView}.lastLocation.section.current === ${index} && !${readerView}.history.busy`,
  'jump to section ' + index);
const chapterDoc = `${readerView}.renderer.getContents()[0].doc`;
check('no return before the first jump', await evalIn(`${jumpButton}.hidden`));
// Sync restoration and audio following use the renderer directly.
await evalIn(`${readerView}.renderer.goTo({ index: 1, anchor: 0 })`);
await waitSection(1);
await evalIn(`${readerView}.renderer.goTo({ index: 0, anchor: 0 })`);
await waitSection(0);
check('renderer moves leave history empty', await evalIn(`${jumpButton}.hidden`));
check('a broken link leaves history untouched', await evalIn(`(async () => {
  const view = ${readerView};
  try { await view.goTo('no-such-chapter.xhtml'); }
  catch { return !view.history.busy && !view.history.canGoBack; }
  return false;
})()`));
for (const index of [2, 3]) {
  await evalIn(`${chapterDoc}.querySelector('a[data-reader-href]').click()`);
  await waitSection(index);
}
check('a chain of links offers jump back', await evalIn(`!${jumpButton}.hidden`));
check('a failed return keeps the stop for retry', await evalIn(`(async () => {
  const view = ${readerView};
  const goTo = view.renderer.goTo;
  view.renderer.goTo = async () => { throw Error('chapter unavailable'); };
  try {
    ${jumpButton}.click();
    await new Promise(resolve => setTimeout(resolve, 0));
    return !view.history.busy && view.history.canGoBack && !view.history.canGoForward &&
      document.getElementById('reader-status').textContent.includes('previous page');
  } finally { view.renderer.goTo = goTo; }
})()`));
await evalIn(`${jumpButton}.click()`);
await waitSection(2);
await evalIn(`${chapterDoc}.dispatchEvent(new KeyboardEvent('keydown', { key: 'b' }))`);
await waitSection(0);
check('the shortcut returns to the first page one link at a time',
  await evalIn(`${jumpButton}.hidden && ${readerView}.history.canGoForward`));

const lastSection = await evalIn(`${readerView}.book.sections.length - 1`);
await evalIn(`${readerView}.goTo({ index: ${lastSection}, anchor: 0 })`);
await waitSection(lastSection);
const failedResource = await evalIn(`(() => {
  const view = ${readerView};
  const href = view.book.sections[0].id;
  view.resources.raw.delete(href);
  view.resources.documents.delete(href);
  view.navigator.framePool.evict(href);
  const request = view.resources.request;
  view.__originalResourceRequest = request;
  view.__failedResourceRequest = false;
  view.resources.request = (path, options) => {
    if (!view.__failedResourceRequest && path === view.resources.prefix + href) {
      view.__failedResourceRequest = true;
      return Promise.resolve(new Response(null, { status: 503 }));
    }
    return request(path, options);
  };
  return !view.navigator.framePool.pool.has(href) && !view.navigator.framePool.blobs.has(href);
})()`);
check('the return chapter is evicted before the fetch check', failedResource);
await evalIn(`${jumpButton}.click()`);
await waitFor(`!${readerView}.history.busy && ${readerView}.history.canGoBack &&
  ${readerView}.lastLocation.section.current === ${lastSection} &&
  document.getElementById('reader-chapter-loader').hidden &&
  document.getElementById('reader-status').textContent.includes('previous page')`,
  'a failed chapter fetch to release jump back');
check('a failed resource fetch leaves the reader usable and the stop retryable',
  await evalIn(`${readerView}.__failedResourceRequest && !${jumpButton}.hidden &&
    document.getElementById('reader-chapter-loader').hidden &&
    document.getElementById('reader-status').textContent.includes('previous page') &&
    (() => {
      const view = ${readerView};
      const visible = [...view.renderer.querySelectorAll('iframe')]
        .filter(frame => frame.isConnected && frame.style.visibility !== 'hidden' && frame.contentDocument?.body);
      return visible.length === 1 &&
        visible[0].contentDocument.documentElement.dataset.readerHref === view.book.sections[${lastSection}].id;
    })()`));
await evalIn(`${readerView}.resources.request = ${readerView}.__originalResourceRequest`);
await evalIn(`${jumpButton}.click()`);
await waitSection(0);
check('the evicted return stop succeeds on retry', await evalIn(`${jumpButton}.hidden`));

await evalIn(`${readerView}.renderer.goTo({ index: 1, anchor: 0 })`);
await waitSection(1);
await evalIn(`(() => {
  const view = ${readerView};
  view.visibleAnchor = () => null;
  return view.goTo({ index: 1, anchor: 0.7 });
})()`);
await waitFor(`${readerView}.lastLocation.section.current === 1 && ${readerView}.lastLocation.sectionFraction > 0.5 && !${readerView}.history.busy`,
  'a same-chapter jump without a text anchor');
check('the start stop keeps zero progression without an anchor',
  await evalIn(`${readerView}.history.entries[${readerView}.history.index - 1].locations.progression === 0 &&
    !${readerView}.history.entries[${readerView}.history.index - 1].locations.liseurAnchor`));
await evalIn(`${jumpButton}.click()`);
await waitFor(`${readerView}.lastLocation.section.current === 1 && ${readerView}.lastLocation.sectionFraction < 0.001 && !${readerView}.history.busy`,
  'the same-chapter return to the start');
check('jump back restores the start of the same chapter',
  await evalIn(`${readerView}.history.index === 0 && ${readerView}.lastLocation.sectionFraction < 0.001`));
await evalIn(`delete ${readerView}.visibleAnchor`);

// A chapter turn waits as long as a page turn before the loader says
// anything: most of them are now just as quick, and a loader flashed for
// a turn that took no time reads as a delay. A slow one still shows it,
// and it has to reach a paint rather than being put up and taken down in
// the same frame.
const stubTurn = ms => evalIn(`(() => {
  const view = document.querySelector('readium-view');
  window.__readerRealGoRight = view.goRight;
  window.__readerRealLocation = view.lastLocation;
  view.goRight = () => new Promise(resolve => setTimeout(() => {
    view.lastLocation = {
      ...view.lastLocation,
      section: { ...view.lastLocation.section, current: view.lastLocation.section.current + 1 },
    };
    resolve();
  }, ${ms}));
  document.getElementById('reader-next').click();
  return true;
})()`);
const loaderState = async () => JSON.parse(await evalIn(`JSON.stringify({
  loader: !document.getElementById('reader-chapter-loader').hidden,
  rail: document.querySelector('.reader-progress').classList.contains('loading'),
  text: document.getElementById('reader-chapter-loader-text').textContent,
})`));
const restoreTurn = () => evalIn(`(() => {
  const view = document.querySelector('readium-view');
  view.goRight = window.__readerRealGoRight;
  view.lastLocation = window.__readerRealLocation;
  delete window.__readerRealGoRight;
  delete window.__readerRealLocation;
  return true;
})()`);
await stubTurn(0);
await new Promise(resolve => setTimeout(resolve, 150));
const fastChapter = await loaderState();
check('a fast chapter turn shows no loading state',
  !fastChapter.loader && !fastChapter.rail, JSON.stringify(fastChapter));
await restoreTurn();
await stubTurn(400);
await new Promise(resolve => setTimeout(resolve, 250));
const slowChapter = await loaderState();
check('a slow turn paints its loading state', slowChapter.loader && slowChapter.rail, JSON.stringify(slowChapter));
await new Promise(resolve => setTimeout(resolve, 250));
const relabelled = await loaderState();
check('a slow turn that lands in a new chapter says so',
  relabelled.text === 'Loading next chapter…', JSON.stringify(relabelled));
await new Promise(resolve => setTimeout(resolve, 300));
const finishedLoading = await loaderState();
await restoreTurn();
check('the chapter loading state clears after the turn',
  !finishedLoading.loader && !finishedLoading.rail, JSON.stringify(finishedLoading));

// Turns cross into the next chapter below over a slow link. The chapter
// they land in must already be on hand: a request for it during the turn
// is the wait issue #60 was about. The time a turn takes is logged, not
// asserted, since it measures the machine running the test as much as
// the reader.
const turnRequests = [];
ws.addEventListener('message', (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.method === 'Network.requestWillBeSent' && msg.sessionId === sessionId && msg.params.request.url.includes('/publication/')) {
    turnRequests.push(msg.params.request.url);
  }
});
await S('Network.emulateNetworkConditions', { offline: false, latency: 300, downloadThroughput: -1, uploadThroughput: -1 });

const seen = [];
for (let i = 0; i < 10; i++) {
  const before = await evalIn("JSON.stringify(document.querySelector('readium-view').lastLocation.locator)");
  const beforeSection = await evalIn("document.querySelector('readium-view').lastLocation.section.current");
  const target = await evalIn(`document.querySelector('readium-view').book.sections[${beforeSection} + 1]?.id || ''`);
  turnRequests.length = 0;
  await evalIn(`(() => {
    const view = document.querySelector('readium-view');
    const started = performance.now();
    window.__turnMs = null;
    view.addEventListener('relocate', () => { window.__turnMs = Math.round(performance.now() - started); }, { once: true });
    document.getElementById('reader-next').click();
    return true;
  })()`);
  await waitFor(`JSON.stringify(document.querySelector('readium-view').lastLocation.locator) !== ${JSON.stringify(before)}`,
    'page turn ' + (i + 1));
  const now = JSON.parse(await evalIn(probe));
  const section = await evalIn("document.querySelector('readium-view').lastLocation.section.current");
  const ms = await evalIn('window.__turnMs');
  if (section !== beforeSection) {
    const fetched = turnRequests.filter(url => target && decodeURIComponent(url).endsWith('/' + decodeURIComponent(target)));
    console.log(`chapter turn into ${target}: ${ms} ms`);
    check('a turn into the next chapter fetches nothing for it', fetched.length === 0, fetched.join(' '));
  }
  seen.push({ page: i + 2, chapter: now.chapter, progress: now.progress, fraction: now.fraction, cfi: now.cfi, loc: now.page, ms });
}
await S('Network.emulateNetworkConditions', { offline: false, latency: 0, downloadThroughput: -1, uploadThroughput: -1 });
console.log('page turns:', JSON.stringify(seen, null, 1));

// Ten turns, ten different places. A book that lays itself out too wide
// still turns the page — it just turns onto blank column after blank
// column — so the count that matters is of distinct pages, not of clicks.
const distinct = new Set(seen.map((p) => p.chapter + '|' + p.fraction + '|' + p.cfi)).size;
check('the book pages past page 2', distinct >= 6,
  `${distinct} distinct pages in 10 turns`);
check('the reader leaves the first chapter',
  seen.some((p) => p.chapter !== diag.chapter),
  seen.map((p) => p.chapter).join(' '));
// Turning forward never sends the page number backwards, and it does
// move: a counter that stays put is not counting pages.
const locs = seen.map((p) => pageOf(p.loc)).filter(Boolean);
check('the page number counts forward with the turns',
  locs.length === seen.length &&
    locs.every((l, i) => i === 0 || l.n >= locs[i - 1].n) &&
    locs[locs.length - 1].n > locs[0].n &&
    locs.every((l) => l.of === locs[0].of),
  seen.map((p) => p.loc).join(' '));

// A click on the footer changes what its middle says and nothing else:
// it is not a stage surface, so the page under it stays where it was.
{
  const footerControl = await evalIn(`(() => {
    const sel = document.querySelector('#reader-settings-form select[name="footer"]');
    return sel ? sel.tagName + '|' + sel.value : '';
  })()`);
  check('the footer mode picker is a list',
    footerControl === 'SELECT|chapter',
    JSON.stringify(footerControl));
  await evalIn(`(() => {
    const sel = document.querySelector('#reader-settings-form select[name="footer"]');
    sel.value = 'time-book';
    sel.dispatchEvent(new Event('input', { bubbles: true }));
  })()`);
  await new Promise((r) => setTimeout(r, 300));
  const picked = JSON.parse(await evalIn(probe));
  check('the footer list changes the middle slot',
    picked.footerMode === 'time-book' && /left in book$/.test(picked.chapter || ''),
    `${picked.footerMode}: ${JSON.stringify(picked.chapter)}`);
  await evalIn(`(() => {
    const sel = document.querySelector('#reader-settings-form select[name="footer"]');
    sel.value = 'chapter';
    sel.dispatchEvent(new Event('input', { bubbles: true }));
  })()`);
  await new Promise((r) => setTimeout(r, 300));
  const before = JSON.parse(await evalIn(probe));
  await evalIn(`document.getElementById('reader-footer').click()`);
  await new Promise((r) => setTimeout(r, 300));
  const after = JSON.parse(await evalIn(probe));
  check('a click on the footer cycles the middle slot',
    before.footerMode === 'chapter' && after.footerMode === 'positions-chapter' &&
      /(?:page|pages) left in chapter$|Last page in chapter$/.test(after.chapter || ''),
    `${before.footerMode} -> ${after.footerMode}: ${JSON.stringify(after.chapter)}`);
  check('a click on the footer turns no page',
    before.cfi === after.cfi && before.fraction === after.fraction && before.page === after.page,
    `${before.page} -> ${after.page}`);
  // Cycle through the remaining modes and come back to the chapter's name.
  await evalIn(`document.getElementById('reader-footer').click()`);
  await evalIn(`document.getElementById('reader-footer').click()`);
  await evalIn(`document.getElementById('reader-footer').click()`);
  await evalIn(`document.getElementById('reader-footer').click()`);
  await new Promise((r) => setTimeout(r, 300));
  const round = JSON.parse(await evalIn(probe));
  check('the footer ring comes back round to the chapter',
    round.footerMode === 'chapter' && round.chapter === before.chapter,
    `${round.footerMode}: ${JSON.stringify(round.chapter)}`);
}

check('ordinary turns do not add return stops', await evalIn(`${jumpButton}.hidden`));
const beforePercent = await evalIn(`${readerView}.lastLocation.fraction`);
// Clicking percentage opens the go-to dialog and lets the reader jump to a percentage.
{
  await evalIn(`document.getElementById('reader-progress-text').click()`);
  const dialogOpen = await evalIn(`document.getElementById('reader-goto')?.open`);
  check('clicking percentage opens the goto dialog', dialogOpen === true);
  const title = await evalIn(`document.getElementById('reader-goto-title')?.textContent`);
  check('dialog title is percentage', title === 'Go to percentage');
  // Jump to 50%
  await evalIn(`(() => {
    const input = document.getElementById('reader-goto-input');
    input.value = '50';
    document.getElementById('reader-goto-form').dispatchEvent(new Event('submit', { cancelable: true }));
  })()`);
  await new Promise((r) => setTimeout(r, 600));
  const jumped = JSON.parse(await evalIn(probe));
  check('percentage jump reached ~50%', Math.abs(jumped.fraction - 0.5) < 0.15, `${jumped.fraction}`);
}

// Clicking page number opens the go-to dialog and lets the reader jump to a page.
{
  await evalIn(`document.getElementById('reader-page').click()`);
  const dialogOpen = await evalIn(`document.getElementById('reader-goto')?.open`);
  check('clicking page opens the goto dialog', dialogOpen === true);
  const title = await evalIn(`document.getElementById('reader-goto-title')?.textContent`);
  check('dialog title is page', title === 'Go to page');
  // Jump to page 1
  await evalIn(`(() => {
    const input = document.getElementById('reader-goto-input');
    input.value = '1';
    document.getElementById('reader-goto-form').dispatchEvent(new Event('submit', { cancelable: true }));
  })()`);
  await new Promise((r) => setTimeout(r, 600));
  const jumped = JSON.parse(await evalIn(probe));
  check('page jump reached page 1', /^(1 of|1\b)/.test(jumped.page || ''), `${jumped.page}`);
}

check('a new jump replaces the forward branch', await evalIn(`!${readerView}.history.canGoForward`));
await evalIn(`${jumpButton}.click()`);
await waitFor(`Math.abs(${readerView}.lastLocation.fraction - .5) < .15 && !${readerView}.history.busy`, 'return from page jump');
await evalIn(`${jumpButton}.click()`);
await waitFor(`${jumpButton}.hidden && Math.abs(${readerView}.lastLocation.fraction - ${beforePercent}) < .01`, 'return from percentage jump');
await evalIn("document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }))");
await waitSection(0);

// Going back has to work too, or the reader is a one-way trip.
await evalIn(`document.getElementById('reader-prev').click()`);
await new Promise((r) => setTimeout(r, 900));
const back = JSON.parse(await evalIn(probe));
const wasAt = seen[seen.length - 1];
check('the book pages backwards',
  back.chapter !== wasAt.chapter || back.fraction !== wasAt.fraction ||
  back.cfi !== wasAt.cfi,
  `${wasAt.chapter} @${wasAt.fraction} -> ${back.chapter} @${back.fraction}`);

// The appearance settings must reach inside the publication: each reader
// palette owns both the text/stage colours and the live selection colours,
// and a theme switch must update all of them without reopening the book.
for (const [value, label, colour, background, selectionTokenBackground, selectionTokenColour,
  selectionBackground, selectionColour] of [
  ['light', 'Light', 'rgb(27,27,31)', 'rgb(255,255,255)', '#cfe3ff', '#1b1b1f', 'rgb(207,227,255)', 'rgb(27,27,31)'],
  ['sepia', 'Sepia', 'rgb(91,70,54)', 'rgb(246,236,217)', '#d8c2a0', '#4a392c', 'rgb(216,194,160)', 'rgb(74,57,44)'],
  ['dark', 'Dark', 'rgb(207,207,212)', 'rgb(32,33,36)', '#4f6fbe', '#f5f7ff', 'rgb(79,111,190)', 'rgb(245,247,255)'],
  ['tokyo-night', 'Tokyo Night', 'rgb(192,202,245)', 'rgb(26,27,38)', '#445c9b', '#eef2ff', 'rgb(68,92,155)', 'rgb(238,242,255)'],
  ['rose-pine', 'Rosé Pine', 'rgb(224,222,244)', 'rgb(25,23,36)', '#5c4a88', '#f7f4ff', 'rgb(92,74,136)', 'rgb(247,244,255)'],
  ['black', 'Black', 'rgb(171,171,174)', 'rgb(0,0,0)', '#375f9d', '#f5f7ff', 'rgb(55,95,157)', 'rgb(245,247,255)'],
]) {
  await setReaderTheme(value, colour);
  const themed = JSON.parse(await evalIn(probe));
  check(`the ${label} theme restyles the publication`,
    themed.colour.replace(/\s/g, '') === colour, themed.colour);
  check(`the ${label} theme colors the reader stage`,
    themed.stageBackground.replace(/\s/g, '') === background,
    themed.stageBackground);
  check(`the ${label} theme updates selection tokens`,
    themed.selectionTokenBackground !== '' &&
      themed.selectionTokenBackground.toLowerCase() === selectionTokenBackground &&
      themed.selectionTokenColour.toLowerCase() === selectionTokenColour,
    JSON.stringify({
      bg: themed.selectionTokenBackground,
      fg: themed.selectionTokenColour,
    }));
  check(`the ${label} theme styles browser text selection`,
    themed.selectionBackground.replace(/\s/g, '') === selectionBackground &&
      themed.selectionColour.replace(/\s/g, '') === selectionColour,
    JSON.stringify({
      bg: themed.selectionBackground,
      fg: themed.selectionColour,
    }));
  const saved = await evalIn(`localStorage.getItem('liseur.reader.settings')`);
  check(`${label} settings persist in the browser`,
    typeof saved === 'string' && saved.includes(`"theme":"${value}"`),
    String(saved));
}
await evalIn(`document.getElementById('reader-settings-reset').click()`);
await new Promise((r) => setTimeout(r, 700));
const unthemed = JSON.parse(await evalIn(probe));
// Reset restores the defaults, and the default palette is Light — not
// the publisher's, which is now one radio away rather than where a
// fresh reader starts.
check('reset restores the default Light palette',
  unthemed.colour.replace(/\s/g, '') === 'rgb(27,27,31)', unthemed.colour);

// Scroll mode is gone. The engine is pinned to pages, and the settings
// panel no longer leaves a dormant layout choice behind.
const paginated = JSON.parse(await evalIn(`JSON.stringify({
  controls: document.querySelectorAll('#reader-settings-form [name="flow"]').length,
  scroll: document.querySelector('readium-view').preferences.scroll,
  footerShown: getComputedStyle(document.getElementById('reader-footer')).display !== 'none',
})`));
check('the reader offers only its paginated layout',
  paginated.controls === 0 && paginated.scroll === false,
  JSON.stringify(paginated));
check('the reading footer stays in the paginated layout',
  paginated.footerShown && pageOf(JSON.parse(await evalIn(probe)).page),
  String(paginated.footerShown));

// A click on any blank margin is a page turn: aimed at the right edge
// of the stage — which the engine's own margin occupies, retargeted to
// the readium-view host — the book moves forward.
const beforeClick = JSON.parse(await evalIn(probe));
await evalIn(`(() => {
  const stage = document.getElementById('reader-view');
  const box = stage.getBoundingClientRect();
  const target = document.elementFromPoint(box.right - 4, box.top + box.height / 2) || stage;
  target.dispatchEvent(new MouseEvent('click', { bubbles: true, clientX: box.right - 4, clientY: box.top + box.height / 2 }));
})()`);
await new Promise((r) => setTimeout(r, 900));
const afterClick = JSON.parse(await evalIn(probe));
check('a click on the blank margin turns the page',
  afterClick.fraction > beforeClick.fraction,
  `${beforeClick.fraction} -> ${afterClick.fraction}`);

// The reading keys: space turns forward, shift+space turns back — and
// they must keep working after a click in the text, when the chapter
// frame owns the keyboard and only the per-document listener hears it.
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true }));
})()`);
await new Promise((r) => setTimeout(r, 900));
const spaced = JSON.parse(await evalIn(probe));
check('space turns the page', spaced.fraction > afterClick.fraction,
  `${afterClick.fraction} -> ${spaced.fraction}`);
await evalIn(`(() => {
  const view = document.querySelector('readium-view');
  const doc = view.renderer.getContents()[0].doc;
  doc.body.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', shiftKey: true, bubbles: true }));
})()`);
await new Promise((r) => setTimeout(r, 900));
const unspaced = JSON.parse(await evalIn(probe));
check('shift+space inside the chapter turns back',
  unspaced.fraction < spaced.fraction,
  `${spaced.fraction} -> ${unspaced.fraction}`);

// "?" summons the keyboard help; while it is up the reading keys are
// parked (space must not turn the page under the dialog); Escape puts
// it away — the native dialog owns that.
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: '?', shiftKey: true, bubbles: true }));
})()`);
const helpOpen = await evalIn(`document.getElementById('reader-help').open`);
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true }));
})()`);
await new Promise((r) => setTimeout(r, 600));
const heldStill = JSON.parse(await evalIn(probe));
await evalIn(`document.getElementById('reader-help').close()`);
const helpClosed = await evalIn(`!document.getElementById('reader-help').open`);
check('"?" opens the keyboard help', helpOpen === true, String(helpOpen));
check('the reading keys are parked while help is up',
  heldStill.fraction === unspaced.fraction,
  `${unspaced.fraction} -> ${heldStill.fraction}`);
check('the help closes', helpClosed === true, String(helpClosed));

// The contents drawer: "t" opens it, its entries come from the book's
// own nav document (nested entry included), a click on one jumps
// there, and Escape puts the drawer away.
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 't', bubbles: true }));
})()`);
const toc = JSON.parse(await evalIn(`JSON.stringify((() => {
  const panel = document.getElementById('reader-toc');
  return {
    open: !panel.hidden,
    entries: [...panel.querySelectorAll('a')].map((a) => a.textContent),
  };
})())`));
check('"t" opens the contents drawer', toc.open === true, String(toc.open));
check('the drawer lists the book: own contents',
  toc.entries.includes('Loomings') && toc.entries.includes('The Spouter-Inn'),
  toc.entries.join(' | '));
const beforeJump = JSON.parse(await evalIn(probe));
const beforeTOC = await evalIn(`${readerView}.lastLocation.section.current`);
await evalIn(`(() => {
  for (const a of document.getElementById('reader-toc').querySelectorAll('a')) {
    if (a.textContent === 'Chowder') { a.click(); return; }
  }
})()`);
await new Promise((r) => setTimeout(r, 1200));
const jumped = JSON.parse(await evalIn(probe));
const tocGone = await evalIn(`document.getElementById('reader-toc').hidden`);
check('a contents entry jumps there',
  jumped.chapter === 'Chowder' && jumped.cfi !== beforeJump.cfi,
  `${beforeJump.chapter} -> ${jumped.chapter}`);
// Chowder is served as a UTF-16LE+BOM archive entry (see
// browserTestEPUB). A correct, encoding-aware decode renders the
// accented word intact; a naive UTF-8 decode would instead produce
// mojibake or U+FFFD replacement characters.
const chowderText = await evalIn(
  `[...document.querySelectorAll('#reader-view iframe')].map((f) => f.contentDocument?.body?.textContent || '').join(' ')`);
check('Chowder decodes its UTF-16 text correctly',
  chowderText.includes('café chowder') && !chowderText.includes('\ufffd'),
  JSON.stringify(chowderText.slice(0, 80)));
check('the jump closes the drawer', tocGone === true, String(tocGone));
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 't', bubbles: true }));
})()`);
const currentMarked = await evalIn(
  `document.querySelector('#reader-toc a.current')?.textContent ?? ''`);
check('the drawer marks where the reader is', currentMarked === 'Chowder', currentMarked);
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
})()`);
const tocClosed = await evalIn(`document.getElementById('reader-toc').hidden`);
check('Escape closes the drawer', tocClosed === true, String(tocClosed));

// Follow the seeded title-page annotation's range CFI from Chowder.
await evalIn(`${readerView}.goTo("epubcfi(/6/2!/4/2/2,/1:2,/1:20)")`);
await waitSection(0);
await evalIn(`${jumpButton}.click()`);
await waitSection(5);
await evalIn(`${jumpButton}.click()`);
await waitSection(beforeTOC);
check('contents and annotation jumps return to the source',
  await evalIn(`Math.abs(${readerView}.lastLocation.fraction - ${beforeJump.fraction}) < .01`));
await evalIn(`${readerView}.goTo(5)`);
await waitSection(5);

// Narrow margins must stay narrow on a desktop, even in a single column.
// Measure the chapter's paragraph width as well as the outer frame so a
// line-length cap inside either layer cannot leave a wide empty strip.
await S('Emulation.setDeviceMetricsOverride', {
  width: 2048, height: 1080, deviceScaleFactor: 1, mobile: false,
});
const setMargins = (margin, columns = '1') => evalIn(`(() => {
  const form = document.getElementById('reader-settings-form');
  form.elements.columns.value = '${columns}';
  form.elements.margin.value = '${margin}';
  form.elements.margin.dispatchEvent(new Event('input', { bubbles: true }));
})()`);
const marginWidths = {};
for (const margin of ['none', 'narrow', 'normal', 'wide']) {
  await setMargins(margin);
  await new Promise((r) => setTimeout(r, 900));
  marginWidths[margin] = JSON.parse(await evalIn(`JSON.stringify((() => {
    const view = document.querySelector('readium-view');
    const doc = view.renderer.getContents()[0].doc;
    return {
      viewport: view.getBoundingClientRect().width,
      frame: view.renderer.getBoundingClientRect().width,
      text: doc.querySelector('p').getBoundingClientRect().width,
    };
  })())`));
}
check('narrow margins use the desktop width with small side gutters',
  marginWidths.narrow.frame >= 2000 && marginWidths.narrow.text >= 1984,
  JSON.stringify(marginWidths.narrow));
check('normal gives text more room and wide keeps the former normal measure',
  marginWidths.normal.text >= 880 && marginWidths.wide.text >= 640,
  JSON.stringify({ normal: marginWidths.normal, wide: marginWidths.wide }));
check('margin choices progressively reduce the text width',
  marginWidths.none.text > marginWidths.narrow.text &&
  marginWidths.narrow.text > marginWidths.normal.text &&
  marginWidths.normal.text > marginWidths.wide.text,
  JSON.stringify(marginWidths));
await setMargins('normal', 'auto');
await S('Emulation.clearDeviceMetricsOverride');
await new Promise((r) => setTimeout(r, 900));

// The first chapter carries the full hostile battery: an inline script,
// a script inside an SVG island, an external script pointing at a real
// same-origin file, and an attempt to retitle the parent page. Jump
// there and confirm every one of them came to nothing — the transform
// strips them, and the nonce-gated CSP refuses whatever a stripper
// might ever miss.
await evalIn(`document.querySelector('readium-view').goTo(1)`);
const hostile = JSON.parse(await evalIn(probe));
check('the inline script did not run', hostile.ran === false, String(hostile.ran));
check('the SVG script did not run', hostile.svgRan === false, String(hostile.svgRan));
check('the same-origin external script did not run',
  hostile.extRan === false, String(hostile.extRan));
check('the publication could not reach the parent page',
  !String(hostile.pageTitle).includes('pwned'), hostile.pageTitle);

// Publisher width caps apply at 100%, not at the reader's enlarged default
await evalIn(`(() => {
  const slider = document.querySelector('#reader-settings-form input[name="size"]');
  slider.value = '100';
  slider.dispatchEvent(new Event('input', { bubbles: true }));
})()`);
await waitFor(`JSON.parse(${probe}).fontSize === '16px'`, 'publisher font sizing');
const publisherSized = JSON.parse(await evalIn(probe));
check('a book keeps its width caps at publisher font size',
  publisherSized.wrapMaxWidth === '480px' && publisherSized.wrapWidth === '480px',
  `max-width ${publisherSized.wrapMaxWidth}, width ${publisherSized.wrapWidth}`);
await evalIn(`(() => {
  const slider = document.querySelector('#reader-settings-form input[name="size"]');
  slider.value = '250';
  slider.dispatchEvent(new Event('input', { bubbles: true }));
})()`);
await new Promise((r) => setTimeout(r, 900));
const sized = JSON.parse(await evalIn(probe));
check('the font-size slider actually sizes the type',
  sized.fontSize === '40px', sized.fontSize);
check("the slider lifts the publication's own width caps",
  sized.wrapMaxWidth === 'none' && sized.wrapWidth !== '480px',
  `max-width ${sized.wrapMaxWidth}, width ${sized.wrapWidth}`);
await evalIn(`document.getElementById('reader-size-down').click()`);
await new Promise((r) => setTimeout(r, 500));
const steppedDown = JSON.parse(await evalIn(probe));
const steppedValue = await evalIn(
  `document.querySelector('#reader-settings-form input[name="size"]').value`,
);
check('the minus button decreases the font size',
  steppedValue === '245' && parseFloat(steppedDown.fontSize) < 40,
  `${steppedValue} / ${steppedDown.fontSize}`);
await evalIn(`document.getElementById('reader-size-up').click()`);
await new Promise((r) => setTimeout(r, 500));
const steppedUp = JSON.parse(await evalIn(probe));
const steppedUpValue = await evalIn(
  `document.querySelector('#reader-settings-form input[name="size"]').value`,
);
check('the plus button increases the font size',
  steppedUpValue === '250' && steppedUp.fontSize === '40px',
  `${steppedUpValue} / ${steppedUp.fontSize}`);

// The chrome (top bar and the two arrows) steps aside while nobody is
// reaching for it, and what replaces it is the tap model: the sides of
// the window turn the page wherever they are clicked — including on the
// text, which is the only thing a phone has left once the arrows have
// faded — and the middle brings the bar back.
const chromeState = () => evalIn(`JSON.stringify({
  state: document.body.dataset.readerChrome || 'visible',
  bar: getComputedStyle(document.querySelector('.reader-bar')).opacity,
  arrow: getComputedStyle(document.getElementById('reader-next')).opacity,
  footer: getComputedStyle(document.getElementById('reader-footer')).display,
  bookTop: document.getElementById('reader-view').getBoundingClientRect().top,
  bookHeight: document.getElementById('reader-view').getBoundingClientRect().height,
  stageTop: document.querySelector('.reader-stage').getBoundingClientRect().top,
  barBottom: document.querySelector('.reader-bar').getBoundingClientRect().bottom,
})`);
const closeEnough = (a, b, epsilon = 0.5) => Math.abs(a - b) <= epsilon;
// Negative checks must observe the full idle interval even when focus or a
// setting keeps the chrome visible; there is no state change to wait for.
const idle = () => new Promise((r) => setTimeout(r, 3000));
const defaultChrome = JSON.parse(await chromeState());
const defaultAutoHide = await evalIn(
  `document.querySelector('#reader-settings-form input[name="autohide"]').checked`,
);
check('the chrome stays visible by default',
  defaultAutoHide === false && defaultChrome.state === 'visible' && defaultChrome.bar === '1',
  JSON.stringify({ defaultAutoHide, ...defaultChrome }));
await evalIn(`(() => {
  const box = document.querySelector('#reader-settings-form input[name="autohide"]');
  box.checked = true;
  box.dispatchEvent(new Event('input', { bubbles: true }));
  return true;
})()`);
// Tap the chapter document itself, the way a pointer really does it:
// pointerdown, pointerup, then the click, in the frame's own
// coordinates, so the page turned on is the one the reader is looking
// at. A mouse tap waits out the double-click interval before it counts,
// which is why every check below settles for longer than that.
const tapChapter = (where, kind = 'mouse', drift = 0) => evalIn(`(() => {
  const view = document.querySelector('readium-view');
  const doc = view.renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const box = win.frameElement.getBoundingClientRect();
  const xs = { left: 6, middle: window.innerWidth / 2, right: window.innerWidth - 6 };
  const x = xs['${where}'] - box.left, y = window.innerHeight / 2 - box.top;
  const at = (type, extra) => doc.body.dispatchEvent(new win.PointerEvent(type, {
    bubbles: true, button: 0, pointerType: '${kind}', clientX: x, clientY: y, ...extra,
  }));
  at('pointerdown');
  at('pointerup', { clientX: x + ${drift} });
  doc.body.dispatchEvent(new win.MouseEvent('click', {
    bubbles: true, button: 0, detail: 1, clientX: x + ${drift}, clientY: y,
  }));
  return true;
})()`);
const settle = () => new Promise((r) => setTimeout(r, 1200));

const settingsOpened = await evalIn(`(() => {
  const panel = document.getElementById('reader-settings');
  panel.querySelector('summary').click();
  return panel.open;
})()`);
check('the Aa menu opens', settingsOpened === true, String(settingsOpened));
await tapChapter('middle', 'touch');
await new Promise((r) => setTimeout(r, 400));
const settingsClosed = await evalIn(`!document.getElementById('reader-settings').open`);
check('clicking the book closes the Aa menu', settingsClosed === true, String(settingsClosed));

await idle();
const parked = JSON.parse(await chromeState());
check('the chrome steps aside while reading',
  parked.state === 'hidden' && parked.bar === '0' && parked.arrow === '0',
  JSON.stringify(parked));
check('auto-hide leaves no empty toolbar strip above the book',
  closeEnough(parked.bookTop, parked.stageTop), JSON.stringify(parked));
// The footer is the one piece of chrome that stays: the figures are
// what a reader glances at mid-page, bars or no bars.
check('the footer stays while the chrome is hidden',
  parked.footer !== 'none', JSON.stringify(parked));

await evalIn(`(() => {
  document.dispatchEvent(new PointerEvent('pointermove', {
    bubbles: true, clientX: window.innerWidth - 4, clientY: window.innerHeight / 2,
  }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
const passedSide = JSON.parse(await chromeState());
check('moving along the side leaves the chrome hidden',
  passedSide.state === 'hidden' && passedSide.bar === '0', JSON.stringify(passedSide));

await evalIn(`(() => {
  document.dispatchEvent(new PointerEvent('pointermove', {
    bubbles: true, clientX: window.innerWidth / 2, clientY: 4,
  }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400)); // the bar fades in
const reached = JSON.parse(await chromeState());
check('reaching for the top of the window brings the chrome back',
  reached.state === 'visible' && reached.bar === '1', JSON.stringify(reached));
check('revealing auto-hide chrome does not resize the book',
  closeEnough(reached.bookTop, parked.bookTop) &&
    closeEnough(reached.bookHeight, parked.bookHeight),
  JSON.stringify({ parked, reached }));

await idle();
const beforeTap = JSON.parse(await evalIn(probe));
await tapChapter('right');
await settle();
const tappedForward = JSON.parse(await evalIn(probe));
check('a tap on the right of the text turns the page',
  tappedForward.fraction > beforeTap.fraction,
  `${beforeTap.fraction} -> ${tappedForward.fraction}`);
await tapChapter('left');
await settle();
const tappedBack = JSON.parse(await evalIn(probe));
check('a tap on the left of the text turns it back',
  tappedBack.fraction < tappedForward.fraction,
  `${tappedForward.fraction} -> ${tappedBack.fraction}`);

// A finger has no double-click to wait for, so it turns at once.
await tapChapter('right', 'touch');
await new Promise((r) => setTimeout(r, 900));
const touched = JSON.parse(await evalIn(probe));
check('a touch tap turns the page without waiting',
  touched.fraction > tappedBack.fraction,
  `${tappedBack.fraction} -> ${touched.fraction}`);
await tapChapter('left', 'touch');
await settle();
const touchedBack = JSON.parse(await evalIn(probe));

await idle();
await tapChapter('middle');
await settle();
const middled = JSON.parse(await chromeState());
const stillThere = JSON.parse(await evalIn(probe));
check('a tap in the middle of the text asks for the chrome',
  middled.state === 'visible', JSON.stringify(middled));
check('the middle of the text never turns the page',
  stillThere.fraction === touchedBack.fraction,
  `${touchedBack.fraction} -> ${stillThere.fraction}`);

// A tap is only a tap when it is nothing else: a drag, a double-click
// on a word, a control, or a live selection all mean the reader is
// doing something with the text, and the page must stay where it is.
await tapChapter('right', 'mouse', 40);
await settle();
const afterDrag = JSON.parse(await evalIn(probe));
check('a drag across the text is not a page turn',
  afterDrag.fraction === stillThere.fraction,
  `${stillThere.fraction} -> ${afterDrag.fraction}`);

await evalIn(`(() => {
  const view = document.querySelector('readium-view');
  const doc = view.renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const box = win.frameElement.getBoundingClientRect();
  const x = window.innerWidth - 6 - box.left, y = window.innerHeight / 2 - box.top;
  const opts = { bubbles: true, button: 0, clientX: x, clientY: y };
  doc.body.dispatchEvent(new win.PointerEvent('pointerdown', { ...opts, pointerType: 'mouse' }));
  doc.body.dispatchEvent(new win.PointerEvent('pointerup', { ...opts, pointerType: 'mouse' }));
  doc.body.dispatchEvent(new win.MouseEvent('click', { ...opts, detail: 1 }));
  doc.body.dispatchEvent(new win.MouseEvent('dblclick', { ...opts, detail: 2 }));
  return true;
})()`);
await settle();
const afterDouble = JSON.parse(await evalIn(probe));
check('a double-click on a word is not a page turn',
  afterDouble.page === afterDrag.page,
  `${afterDrag.fraction} -> ${afterDouble.fraction}`);

await evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  const button = doc.createElement('button');
  button.id = 'tap-guard';
  button.textContent = 'not a page turn';
  doc.body.append(button);
  const box = doc.defaultView.frameElement.getBoundingClientRect();
  button.dispatchEvent(new MouseEvent('click', {
    bubbles: true, button: 0, detail: 1,
    clientX: window.innerWidth - 6 - box.left,
    clientY: window.innerHeight / 2 - box.top,
  }));
  return true;
})()`);
await settle();
const afterControl = JSON.parse(await evalIn(probe));
check('a click on a control in the text is not a page turn',
  afterControl.page === afterDouble.page,
  `${afterDouble.fraction} -> ${afterControl.fraction}`);

await evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  doc.getSelection().selectAllChildren(doc.body);
  const box = doc.defaultView.frameElement.getBoundingClientRect();
  doc.body.dispatchEvent(new MouseEvent('click', {
    bubbles: true, button: 0, detail: 1,
    clientX: window.innerWidth - 6 - box.left,
    clientY: window.innerHeight / 2 - box.top,
  }));
  return true;
})()`);
await settle();
const afterSelection = JSON.parse(await evalIn(probe));
check('a click while text is selected is not a page turn',
  afterSelection.fraction === afterControl.fraction,
  `${afterControl.fraction} -> ${afterSelection.fraction}`);
await evalIn(`(() => {
  document.querySelector('readium-view').renderer.getContents()[0]
    .doc.getSelection().removeAllRanges();
  return true;
})()`);

// Everything above dispatched its own events. Untrusted events skip the
// browser's real input pipeline — no native selection, no synthesized
// dblclick, no touch-to-pointer translation, and none of the engine's
// own swipe handling. The checks below therefore go through CDP's
// Input domain, which is the same path a hand takes.
const mouse = (type, x, y, clickCount = 1) => S('Input.dispatchMouseEvent', {
  type, x, y, button: 'left', buttons: type === 'mouseReleased' ? 0 : 1, clickCount,
});
const realClick = async (x, y, clickCount = 1) => {
  await mouse('mousePressed', x, y, clickCount);
  await mouse('mouseReleased', x, y, clickCount);
};
const selectionText = () => evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  return String(doc.getSelection());
})()`);
const clearSelection = () => evalIn(`(() => {
  document.querySelector('readium-view').renderer.getContents()[0]
    .doc.getSelection().removeAllRanges();
  return true;
})()`);
// Two points in the page-turning ribbon on the right: one on a word,
// which a double-click could be selecting, and one in the blank between
// lines, which it cannot. The reader treats them differently on
// purpose, so the harness has to find both for real.
const ribbonPoints = async () => JSON.parse(await evalIn(`(() => {
  const view = document.querySelector('readium-view');
  const doc = view.renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const box = win.frameElement.getBoundingClientRect();
  const w = window.innerWidth, h = window.innerHeight;
  const side = Math.max(64, Math.min(w * (w < 700 ? 0.3 : 0.22), 260));
  // The page-turn arrows are real buttons sitting in this same ribbon,
  // and a real pointer reveals them as it moves. A point behind one of
  // them would test the button, not the tap zones.
  const arrows = [...document.querySelectorAll('.reader-turn')]
    .map((b) => b.getBoundingClientRect());
  const behindAnArrow = (top, bottom, left, right) => arrows.some((a) =>
    bottom > a.top - 8 && top < a.bottom + 8 && right > a.left - 8 && left < a.right + 8);
  const leftLines = [];
  const rightLines = [];
  const leftWords = [];
  const rightWords = [];
  const addRect = (target, rect) => {
    const left = rect.left + box.left, right = rect.right + box.left;
    const top = rect.top + box.top, bottom = rect.bottom + box.top;
    if (top < 0 || bottom > h || behindAnArrow(top, bottom, left, right)) return;
    target.push({ left, right, top, bottom });
  };
  const walk = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT);
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!n.data.trim()) continue;
    const r = doc.createRange();
    r.selectNodeContents(n);
    for (const rect of r.getClientRects()) {
      if (rect.width < 4 || rect.height < 4) continue;
      const left = rect.left + box.left, right = rect.right + box.left;
      if (right > 0 && left < side) addRect(leftLines, rect);
      if (right > w - side && left < w) addRect(rightLines, rect);
    }
    const words = /\S+/g;
    let match;
    while ((match = words.exec(n.data))) {
      const wordRange = doc.createRange();
      wordRange.setStart(n, match.index);
      wordRange.setEnd(n, match.index + match[0].length);
      for (const rect of wordRange.getClientRects()) {
        if (rect.width < 4 || rect.height < 4) continue;
        const left = rect.left + box.left, right = rect.right + box.left;
        if (right > 0 && left < side) addRect(leftWords, rect);
        if (right > w - side && left < w) addRect(rightWords, rect);
      }
    }
  }
  const lines = [...rightLines, ...leftLines].sort((a, b) => a.top - b.top);
  const edge = (rect, sideName) => ({
    x: sideName === 'right'
      ? (Math.max(rect.left, w - side + 4) + Math.min(rect.right, w - 8)) / 2
      : (Math.max(rect.left, 8) + Math.min(rect.right, side - 4)) / 2,
    y: (rect.top + rect.bottom) / 2,
    side: sideName,
  });
  const wordRect = leftWords[Math.floor(leftWords.length / 2)] ||
    leftLines[Math.floor(leftLines.length / 2)] ||
    rightWords[Math.floor(rightWords.length / 2)] ||
    rightLines[Math.floor(rightLines.length / 2)];
  const wordSide = leftWords.length || leftLines.length ? 'left' : 'right';
  const word = wordRect
    ? edge(wordRect, wordSide)
    : null;
  // Somewhere in the ribbon with no word under it and no button over
  // it: between two lines, in a paragraph margin, or past the last one.
  const all = [];
  const everything = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT);
  for (let n = everything.nextNode(); n; n = everything.nextNode()) {
    if (!n.data.trim()) continue;
    const r = doc.createRange();
    r.selectNodeContents(n);
    for (const rect of r.getClientRects()) {
      if (rect.width < 4 || rect.height < 4) continue;
      all.push({
        top: rect.top + box.top, bottom: rect.bottom + box.top,
        left: rect.left + box.left, right: rect.right + box.left,
      });
    }
  }
  // The arrows are full-height strips at both edges, so a point in the
  // ribbon has to sit inboard of them.
  const arrowEdge = arrows.length
    ? Math.min(...arrows.filter((a) => a.left > w / 2).map((a) => a.left)) - 10
    : w - 6;
  const readerRight = document.getElementById('reader-view')
    .getBoundingClientRect().right;
  const bx = Math.max(
    w - side + 8,
    Math.min(arrowEdge - 12, readerRight - 12, w - 8),
  );
  let blank = null;
  for (let y = 80; y < h - 40 && !blank; y += 8) {
    if (behindAnArrow(y, y, bx, bx)) continue;
    if (all.some((r) => y > r.top - 3 && y < r.bottom + 3 && bx > r.left - 3 && bx < r.right + 3))
      continue;
    blank = { x: bx, y };
  }
  return JSON.stringify({
    frame: { left: box.left, right: box.right, width: box.width },
    window: w,
    lines: lines.length,
    word,
    blank,
  });
})()`));

await idle();
const spots = await ribbonPoints();
check('the harness found real text in the page-turning ribbon',
  spots.lines > 0 && !!spots.word, JSON.stringify(spots));

if (spots.word) {
  // A real double-click selects a word. The first of its two clicks is
  // indistinguishable from a tap when it arrives, so this is the case
  // the deferral exists for — and 350ms apart it is slower than a
  // synthetic pair, which is the point of testing it for real.
  const before = JSON.parse(await evalIn(probe));
  await realClick(spots.word.x, spots.word.y, 1);
  await new Promise((r) => setTimeout(r, 350));
  await realClick(spots.word.x, spots.word.y, 2);
  const picked = await selectionText();
  await settle();
  const afterReal = JSON.parse(await evalIn(probe));
  // What is asserted is the reader's part: the deferred first click was
  // cancelled, so the pair selected rather than navigated. Whether the
  // browser also left a word highlighted is the browser's business, and
  // a headless build does not always bother.
  check('a real double-click does not turn the page',
    afterReal.fraction === before.fraction,
    `${before.fraction} -> ${afterReal.fraction}, selected ${JSON.stringify(picked.slice(0, 20))}`);
  await clearSelection();

  // A real drag is a selection, never a page turn.
  await mouse('mousePressed', spots.word.x, spots.word.y, 1);
  await mouse('mouseMoved', spots.word.x - 120, spots.word.y, 1);
  await mouse('mouseReleased', spots.word.x - 120, spots.word.y, 1);
  const dragged = await selectionText();
  await settle();
  const afterRealDrag = JSON.parse(await evalIn(probe));
  check('a real drag across the text does not turn the page',
    afterRealDrag.fraction === before.fraction,
    `${before.fraction} -> ${afterRealDrag.fraction}, selected ${JSON.stringify(dragged.slice(0, 20))}`);
  await clearSelection();

  // A single real click on a word still turns, once the double-click
  // window has passed.
  await realClick(spots.word.x, spots.word.y, 1);
  await settle();
  const afterRealClick = JSON.parse(await evalIn(probe));
  const wordDirection = spots.word.side === 'right' ? 1 : -1;
  check('a real click on a word still turns the page',
    wordDirection > 0
      ? afterRealClick.fraction > before.fraction
      : afterRealClick.fraction < before.fraction,
    `${before.fraction} -> ${afterRealClick.fraction}`);
  await realClick(wordDirection > 0 ? 6 : spots.window - 6, spots.word.y, 1);
  await settle();
}

if (spots.blank) {
  // Nothing to select here, so nothing to wait for: the page turns
  // well inside the double-click window.
  const before = JSON.parse(await evalIn(probe));
  await realClick(spots.blank.x, spots.blank.y, 1);
  await new Promise((r) => setTimeout(r, 250));
  const quick = JSON.parse(await evalIn(probe));
  check('a real click between the lines turns the page at once',
    quick.fraction > before.fraction, `${before.fraction} -> ${quick.fraction}`);
  await settle();
  await realClick(6, spots.blank.y, 1);
  await settle();
} else {
  console.log('note: no blank gap found in the ribbon on this page');
}

// A finger is the engine's business as much as ours: Readium pans
// and snaps on a swipe. If both it and the reader acted on the same
// gesture the book would jump two pages, so the measure here is one
// page's worth of progress, taken from a page turn immediately before.
const innerWidthGuess = Number(await evalIn('window.innerWidth'));
const innerHeightGuess = Number(await evalIn('window.innerHeight'));
const beforeStep = JSON.parse(await evalIn(probe));await evalIn(`document.getElementById('reader-next').click()`);
await settle();
const afterStep = JSON.parse(await evalIn(probe));
const pageStep = afterStep.fraction - beforeStep.fraction;
await evalIn(`document.getElementById('reader-prev').click()`);
await settle();

const touchable = await S('Input.dispatchTouchEvent', {
  type: 'touchStart', touchPoints: [{ x: Math.round(innerWidthGuess * 0.7), y: 200 }],
}).then(() => true, () => false);
if (touchable) {
  await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  const beforeSwipe = JSON.parse(await evalIn(probe));
  const y = Math.round(spots.word ? spots.word.y : innerHeightGuess / 2);
  const from = Math.round(innerWidthGuess * 0.75);
  await S('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: from, y }] });
  for (const step of [0.2, 0.4, 0.6, 0.8, 1]) {
    await S('Input.dispatchTouchEvent', {
      type: 'touchMove', touchPoints: [{ x: Math.round(from - 300 * step), y }],
    });
    await new Promise((r) => setTimeout(r, 20));
  }
  await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await settle();
  const afterSwipe = JSON.parse(await evalIn(probe));
  const moved = afterSwipe.fraction - beforeSwipe.fraction;
  check('a swipe turns forward and never turns more than one page',
    pageStep > 0 && moved > 0 && moved <= pageStep * 1.6 + 1e-9,
    `${beforeSwipe.fraction} -> ${afterSwipe.fraction} (one page is ${pageStep.toFixed(4)})`);
  const backFrom = Math.round(innerWidthGuess * 0.25);
  await S('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: backFrom, y }] });
  for (const step of [0.2, 0.4, 0.6, 0.8, 1]) {
    await S('Input.dispatchTouchEvent', {
      type: 'touchMove', touchPoints: [{ x: Math.round(backFrom + 300 * step), y }],
    });
    await new Promise((r) => setTimeout(r, 20));
  }
  await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await settle();
  const afterBackSwipe = JSON.parse(await evalIn(probe));
  check('a left-to-right swipe turns back',
    afterBackSwipe.fraction < afterSwipe.fraction,
    `${afterSwipe.fraction} -> ${afterBackSwipe.fraction}`);

  // A short flick is where the two layers disagree. The reader accepts a
  // 44px horizontal drag as a page turn; the engine's own pan snaps back
  // unless the finger passed a third of the page. So a 60px flick that
  // turns one page and stays turned is the case that says whether one
  // layer or two are answering the same finger.
  const flick = async (fromX, dx) => {
    await S('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: fromX, y }] });
    for (const step of [0.25, 0.5, 0.75, 1]) {
      await S('Input.dispatchTouchEvent', {
        type: 'touchMove', touchPoints: [{ x: Math.round(fromX + dx * step), y }],
      });
      await new Promise((r) => setTimeout(r, 20));
    }
    await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await settle();
  };
  const onePage = (from, to) => Math.abs(Math.abs(to - from) - pageStep) < pageStep * 0.3;
  const beforeShort = JSON.parse(await evalIn(probe));
  await flick(Math.round(innerWidthGuess * 0.6), -60);
  const afterShortForward = JSON.parse(await evalIn(probe));
  check('a short forward flick turns exactly one page',
    onePage(beforeShort.fraction, afterShortForward.fraction),
    `${beforeShort.fraction} -> ${afterShortForward.fraction} (one page is ${pageStep.toFixed(4)})`);
  await flick(Math.round(innerWidthGuess * 0.4), 60);
  const afterShortBack = JSON.parse(await evalIn(probe));
  check('a short backward flick turns exactly one page back',
    onePage(afterShortForward.fraction, afterShortBack.fraction),
    `${afterShortForward.fraction} -> ${afterShortBack.fraction} (one page is ${pageStep.toFixed(4)})`);

  // At a chapter edge the engine has a second opinion of its own: its pan
  // reports "no more" and it changes the resource itself. That is the
  // other path a finger could take twice, so walk back to the last page
  // of a chapter and flick across that edge, both ways.
  const sectionIndex = () => evalIn("document.querySelector('readium-view').lastLocation.section.current");
  const step = async (id) => {
    await evalIn(`document.getElementById('${id}').click()`);
    await settle();
  };
  // Where the rest of this walk expects to be when the edge is done
  // with: the page the reader was on before it walked back.
  const parked = JSON.parse(await evalIn(probe)).fraction;
  let chapter = await sectionIndex();
  let lastOfChapter = null;
  for (let i = 0; i < 8 && lastOfChapter === null; i++) {
    await step('reader-prev');
    const now = await sectionIndex();
    if (now !== chapter) lastOfChapter = now;
    else chapter = now;
  }
  if (lastOfChapter === null) {
    console.log('note: no chapter edge behind this page to flick across');
  } else {
    const edgePage = JSON.parse(await evalIn(probe));
    await flick(Math.round(innerWidthGuess * 0.6), -60);
    check('a short forward flick crosses one chapter edge, not two',
      await sectionIndex() === lastOfChapter + 1,
      `chapter ${lastOfChapter} -> ${await sectionIndex()} (expected ${lastOfChapter + 1})`);
    const crossed = JSON.parse(await evalIn(probe));
    check('the forward flick across the edge turned one page of the book',
      crossed.fraction > edgePage.fraction,
      `${edgePage.fraction} -> ${crossed.fraction}`);
    await flick(Math.round(innerWidthGuess * 0.4), 60);
    check('a short backward flick crosses one chapter edge, not two',
      await sectionIndex() === lastOfChapter,
      `chapter ${lastOfChapter + 1} -> ${await sectionIndex()} (expected ${lastOfChapter})`);
    await evalIn(`(async () => {
      await document.querySelector('readium-view').goTo({ fraction: ${parked} });
      return true;
    })()`);
    await settle();
  }

  // A finger held on the text is a selection, not a page turn: the
  // engine's pan is gone, and nothing else may read that drag as one.
  if (spots.word) {
    const beforePress = JSON.parse(await evalIn(probe));
    await S('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: spots.word.x, y }] });
    await new Promise((r) => setTimeout(r, 600));
    for (const part of [0.5, 1]) {
      await S('Input.dispatchTouchEvent', {
        type: 'touchMove', touchPoints: [{ x: Math.round(spots.word.x - 40 * part), y }],
      });
      await new Promise((r) => setTimeout(r, 30));
    }
    await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await settle();
    const afterPress = JSON.parse(await evalIn(probe));
    check('a long press and drag on the text turns no page',
      afterPress.fraction === beforePress.fraction,
      `${beforePress.fraction} -> ${afterPress.fraction}`);
    await clearSelection();
  }

  // A tap has no gesture to disambiguate from, so it must not wait.
  const beforeTouchTap = JSON.parse(await evalIn(probe));
  await S('Input.dispatchTouchEvent', {
    type: 'touchStart',
    touchPoints: [{ x: Math.round(innerWidthGuess - 6), y }],
  });
  await S('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await new Promise((r) => setTimeout(r, 250));
  const afterTouchTap = JSON.parse(await evalIn(probe));
  check('a real touch tap turns the page without waiting',
    afterTouchTap.fraction > beforeTouchTap.fraction,
    `${beforeTouchTap.fraction} -> ${afterTouchTap.fraction}`);
  await settle();
} else {
  console.log('note: this browser build refused synthetic touch events');
}

// A second finger is a pinch or a scroll, never a page turn, and a
// pointer the browser takes back mid-gesture is not one either.
await idle();
const beforeFingers = JSON.parse(await evalIn(probe));
await evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const box = win.frameElement.getBoundingClientRect();
  const x = window.innerWidth - 6 - box.left, y = window.innerHeight / 2 - box.top;
  const at = (type, id, extra) => doc.body.dispatchEvent(new win.PointerEvent(type, {
    bubbles: true, button: 0, pointerType: 'touch', pointerId: id,
    clientX: x, clientY: y, ...extra,
  }));
  at('pointerdown', 1);
  at('pointerdown', 2, { clientX: x - 60 });
  at('pointerup', 1);
  at('pointerup', 2, { clientX: x - 60 });
  return true;
})()`);
await settle();
const afterFingers = JSON.parse(await evalIn(probe));
check('a second finger cancels the tap',
  afterFingers.fraction === beforeFingers.fraction,
  `${beforeFingers.fraction} -> ${afterFingers.fraction}`);

await evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const box = win.frameElement.getBoundingClientRect();
  const x = window.innerWidth - 6 - box.left, y = window.innerHeight / 2 - box.top;
  const at = (type) => doc.body.dispatchEvent(new win.PointerEvent(type, {
    bubbles: true, button: 0, pointerType: 'touch', pointerId: 7, clientX: x, clientY: y,
  }));
  at('pointerdown');
  at('pointercancel');
  at('pointerup');
  return true;
})()`);
await settle();
const afterCancel = JSON.parse(await evalIn(probe));
check('a cancelled pointer turns nothing',
  afterCancel.fraction === beforeFingers.fraction,
  `${beforeFingers.fraction} -> ${afterCancel.fraction}`);

// A click that puts a selection away is not a tap — and by the time it
// arrives the browser has already collapsed the selection, so the only
// place the evidence still exists is the pointerdown before it.
// A few words on the page this reader is looking at, not the whole
// body: a selection running past the end of the page makes the engine
// itself follow it forward, which would prove nothing about taps.
const live = Number(await evalIn(`(() => {
  const view = document.querySelector('readium-view');
  const doc = view.renderer.getContents()[0].doc;
  const box = doc.defaultView.frameElement.getBoundingClientRect();
  const walk = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT);
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (n.data.trim().length < 12) continue;
    const range = doc.createRange();
    range.setStart(n, 0);
    range.setEnd(n, 10);
    const rect = range.getBoundingClientRect();
    if (rect.top + box.top < 0 || rect.bottom + box.top > window.innerHeight) continue;
    const left = rect.left + box.left;
    if (left < 0 || left > window.innerWidth) continue;
    const sel = doc.getSelection();
    sel.removeAllRanges();
    sel.addRange(range);
    return String(sel).length;
  }
  return 0;
})()`));
await realClick(spots.word.x, spots.word.y, 1);
await settle();
const afterClearing = JSON.parse(await evalIn(probe));
check('a real click that clears a selection turns nothing',
  afterClearing.page === beforeFingers.page,
  `${live} characters selected, ${beforeFingers.fraction} -> ${afterClearing.fraction}`);
await clearSelection();

// A fixed-layout publication is scaled by the engine with a CSS
// transform, so a coordinate inside the chapter is not a coordinate in
// the window. Scaling the frame by hand proves the conversion without
// needing a second book: the same viewport point must still be the
// page-turning ribbon.
// Turning a page scrolls the frame under the window, so the local
// coordinates are taken fresh for every tap rather than once.
const scaledLocal = async (share) => JSON.parse(await evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  const frame = doc.defaultView.frameElement;
  frame.style.transformOrigin = 'top left';
  frame.style.transform = 'scale(0.8)';
  const box = frame.getBoundingClientRect();
  const vx = ${'SHARE'} === 1 ? window.innerWidth - 6 : window.innerWidth * ${'SHARE'};
  const vy = window.innerHeight / 2;
  return JSON.stringify({
    scale: box.width / frame.offsetWidth,
    x: (vx - box.left) / 0.8,
    y: (vy - box.top) / 0.8,
  });
})()`.replaceAll('SHARE', String(share))));
const scaledTap = (x, y) => evalIn(`(() => {
  const doc = document.querySelector('readium-view').renderer.getContents()[0].doc;
  const win = doc.defaultView;
  const at = (type) => doc.body.dispatchEvent(new win.PointerEvent(type, {
    bubbles: true, button: 0, pointerType: 'touch', pointerId: 3,
    clientX: ${x}, clientY: ${y},
  }));
  at('pointerdown');
  at('pointerup');
  return true;
})()`);
const beforeScaled = JSON.parse(await evalIn(probe));
const rightSpot = await scaledLocal(1);
check("the frame reports the engine's scale",
  Math.abs(rightSpot.scale - 0.8) < 0.01, String(rightSpot.scale));
await scaledTap(rightSpot.x, rightSpot.y);
await settle();
const afterScaledRight = JSON.parse(await evalIn(probe));
check('a tap in a scaled chapter lands where the reader aimed it',
  afterScaledRight.fraction > beforeScaled.fraction,
  `${beforeScaled.fraction} -> ${afterScaledRight.fraction}`);
const middleSpot = await scaledLocal(0.5);
await scaledTap(middleSpot.x, middleSpot.y);
await settle();
const afterScaledMiddle = JSON.parse(await evalIn(probe));
check('the middle of a scaled chapter is still the middle',
  afterScaledMiddle.fraction === afterScaledRight.fraction,
  `${afterScaledRight.fraction} -> ${afterScaledMiddle.fraction}`);
await evalIn(`(() => {
  const frame = document.querySelector('readium-view').renderer
    .getContents()[0].doc.defaultView.frameElement;
  frame.style.transform = '';
  return true;
})()`);

// The contents drawer cannot hear a tap that happened inside the book,
// so the book has to tell it.
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 't', bubbles: true }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
const beforeDrawerTap = JSON.parse(await evalIn(probe));
await tapChapter('right', 'touch');
await settle();
const afterDrawerTap = JSON.parse(await evalIn(probe));
const drawerShut = await evalIn(`document.getElementById('reader-toc').hidden`);
check('a tap in the book puts the contents drawer away', drawerShut === true,
  String(drawerShut));
check('the tap that closed the drawer did not also turn the page',
  afterDrawerTap.fraction === beforeDrawerTap.fraction,
  `${beforeDrawerTap.fraction} -> ${afterDrawerTap.fraction}`);

// "z" is the keyboard's way of putting the chrome away and getting it
// back, and the contents drawer brings its own button back with it.
await evalIn(`(() => {
  document.dispatchEvent(new PointerEvent('pointermove', {
    bubbles: true, clientX: window.innerWidth / 2, clientY: 4,
  }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
const zHidden = JSON.parse(await chromeState());
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
const zShown = JSON.parse(await chromeState());
check('"z" puts the chrome away', zHidden.state === 'hidden', JSON.stringify(zHidden));
check('"z" brings it back and pins it', zShown.state === 'visible' && zShown.bar === '1',
  JSON.stringify(zShown));
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', bubbles: true }));
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 't', bubbles: true }));
  return true;
})()`);
await new Promise((r) => setTimeout(r, 400));
const withDrawer = JSON.parse(await chromeState());
check('the contents drawer brings the bar back with it',
  withDrawer.state === 'visible' && withDrawer.bar === '1', JSON.stringify(withDrawer));
await evalIn(`(() => {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  return true;
})()`);

// Switching the setting off is what a reader who wants the bar there
// does, and it has to stick.
await evalIn(`(() => {
  const box = document.querySelector('#reader-settings-form input[name="autohide"]');
  box.checked = false;
  box.dispatchEvent(new Event('input', { bubbles: true }));
  return true;
})()`);
await idle();
const pinned = JSON.parse(await chromeState());
const savedChrome = await evalIn(`localStorage.getItem('liseur.reader.settings')`);
check('the chrome stays put once auto-hiding is switched off',
  pinned.state === 'visible' && pinned.bar === '1', JSON.stringify(pinned));
check('switching auto-hide off restores space for the toolbar',
  pinned.bookTop >= pinned.barBottom, JSON.stringify(pinned));
check('the auto-hide choice persists in the browser',
  typeof savedChrome === 'string' && savedChrome.includes('"autohide":false'),
  String(savedChrome));
await tapChapter('middle', 'touch');
await new Promise((r) => setTimeout(r, 500));
const fixedAfterTap = JSON.parse(await chromeState());
check('a middle tap does not hide fixed chrome',
  fixedAfterTap.state === 'visible' && fixedAfterTap.bar === '1',
  JSON.stringify(fixedAfterTap));

// The browser refusing to run the publication's script is verified by
// confirming the script did not run and no unexpected errors occurred.
const unexpected = consoleErrors.filter((e) =>
  !/Blocked script execution/.test(e) &&
  !/Permissions policy violation: unload is not allowed/.test(e)
);
check('the browser refused to run the publication', diag.ran === false);

if (unexpected.length) {
  console.log('console errors:\n  ' + unexpected.join('\n  '));
}
check('no console errors', unexpected.length === 0);

// #112: with nothing saved for the reader, its palette follows the app's
// theme, and the status bar follows the palette. The cookie is the only
// thing the two surfaces share, so it is set here and the book reopened.
await evalIn(`localStorage.removeItem('liseur.reader.settings');
  document.cookie = 'liseur_ui=dark.grid;path=/'; true`);
await S('Page.navigate', { url });
await waitFor(`document.body.dataset.readerTheme === 'dark'`,
  'the reader to open in the app\'s dark theme');
const inheritedMeta = await evalIn(
  `document.getElementById('reader-theme-color')?.content`);
check('an unsaved reader follows the dark app theme',
  inheritedMeta === '#18181a', String(inheritedMeta));
await evalIn(`localStorage.removeItem('liseur.reader.settings');
  document.cookie = 'liseur_ui=light.grid;path=/'; true`);

ws.close();
await finish(fail.length ? 1 : 0);

async function liveGuard(evalIn, check, S) {
  const pause = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
  const wait = async (expression) => {
    for (let i = 0; i < 50; i++) {
      if (await evalIn(expression)) return true;
      await pause(200);
    }
    return false;
  };
  const position = () => evalIn("document.querySelector('readium-view').lastLocation.fraction");
  const original = await position();
  check('opening restore creates no position op', await evalIn('window.__liveOwnOps.length === 0'));
  check('one live stream is open', await evalIn('window.__liveStreams.length === 1 && !window.__liveStreams[0].aborted'));
  await evalIn(`(() => {
    window.__liveCall = async (path, method = 'GET', body) => {
      const base = document.getElementById('reader-config').dataset.apiBase;
      const resp = await fetch(base + path, {
        method, headers: { Authorization: window.__liveBearer, 'Content-Type': 'application/json' },
        ...(body ? { body: JSON.stringify(body) } : {}),
      });
      if (!resp.ok) throw new Error(path + ': ' + resp.status);
      return resp.status === 204 ? null : resp.json();
    };
    return true;
  })()`);
  const remote = (id, fraction, fragment = 'epubcfi(/6/9998!/4/2)') => evalIn(`(async () => {
    const out = await window.__liveCall('v1/ops', 'POST', { ops: [{
      op_id: ${JSON.stringify('live-test-' + id)}, work_id: window.__liveWork,
      client_ts: new Date().toISOString(), progression: ${fraction},
      locator: {
        locations: { totalProgression: ${fraction}, fragments: [${JSON.stringify(fragment)}] },
        // Another device's text, in the shape an anchor is written in:
        // the first visible word, and the words either side of it cut
        // mid-word the way a fixed-length capture cuts them. And
        // deliberately something that would be markup if anybody were
        // careless enough to parse it.
        text: {
          before: 'e was standing there, looking up at ',
          highlight: 'the passage <b>another device</b> had on screen',
          after: ' before the night fell over the whole harbour',
        },
      },
    }] });
    return out.results[0].status;
  })()`);
  let before = await evalIn('window.__liveReads');
  check('remote position commits', await remote('first', 0.7) === 'applied');
  check('a live position triggers the work snapshot', await wait(`window.__liveReads > ${before}`));
  await pause(300);
  check('live position does not move the visible book', await position() === original);
  check('live position does not show an offer while reading', await evalIn("document.getElementById('reader-catchup').hidden"));
  await evalIn(`(() => {
    window.__liveHidden = false;
    Object.defineProperty(document, 'hidden', { configurable: true, get: () => window.__liveHidden });
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => window.__liveHidden ? 'hidden' : 'visible' });
    return true;
  })()`);
  const visibility = (hidden) => evalIn(`(() => {
    window.__liveHidden = ${hidden};
    document.dispatchEvent(new Event('visibilitychange'));
    return true;
  })()`);
  await visibility(true);
  check('hidden closes the stream', await evalIn('window.__liveStreams.at(-1).aborted'));
  await visibility(false);
  check('resume offers the remote page', await wait("!document.getElementById('reader-catchup').hidden"));
  // The whole panel: the question names a page where the book has been
  // measured, and the detail line under it carries the percentage every
  // client agrees on.
  const offered = await evalIn("document.getElementById('reader-catchup').textContent");
  check('offer names the held position', offered.includes('70%'), offered);
  before = await evalIn('window.__liveReads');
  await remote('second', 0.8);
  await wait(`window.__liveReads > ${before}`);
  await pause(300);
  check('new remote position does not retarget the shown offer',
    await evalIn("document.getElementById('reader-catchup').textContent") === offered);
  await evalIn("document.getElementById('reader-catchup-accept').click()");
  await pause(300);
  check('stale offer acceptance cannot navigate', await position() === original);

  await visibility(true); await visibility(false);
  check('next resume offers the newer snapshot', await wait("!document.getElementById('reader-catchup').hidden && document.getElementById('reader-catchup').textContent.includes('80%')"));
  if (process.env.SMOKE_SHOT) {
    const shot = await S('Page.captureScreenshot', { format: 'png' });
    (await import('node:fs')).writeFileSync(process.env.SMOKE_SHOT, Buffer.from(shot.data, 'base64'));
  }
  await evalIn("document.getElementById('reader-catchup-accept').focus()");
  check('the offer button can receive keyboard focus',
    await evalIn("document.activeElement.id === 'reader-catchup-accept'"));
  await S('Input.dispatchKeyEvent', {
    type: 'keyDown', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13,
    text: '\r', unmodifiedText: '\r',
  });
  await S('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13 });
  check('keyboard acceptance uses fraction fallback from a stale CFI',
    await wait("document.querySelector('readium-view').lastLocation.fraction > 0.75"),
    JSON.stringify(await evalIn("({ fraction: document.querySelector('readium-view').lastLocation.fraction, offerHidden: document.getElementById('reader-catchup').hidden, status: document.getElementById('reader-status').textContent })")));
  await pause(2000);
  check('accepted restore does not echo a position op', await evalIn('window.__liveOwnOps.length === 0'));
  await evalIn("document.getElementById('reader-next').click()");
  check('a genuine page turn still syncs', await wait('window.__liveOwnOps.length > 0'));

  await durableGuard(evalIn, check, { pause, wait, remote, visibility, position });
  await visibility(true);
}

// durableGuard covers the online reader's half of issue #49: a page
// turn is written to this browser's disk before it is sent, it is still
// owed after a reload, and a page turn on both sides is presented as a
// disagreement with both positions rather than resolved behind the
// reader's back.
async function durableGuard(evalIn, check, { pause, wait, remote, visibility, position }) {
  const storageModule = `import(document.querySelector('script[type=module][src$="reader-app.js"]')
    .src.replace('reader-app.js', 'offline-storage.js'))`;
  // The reader's own IndexedDB, read the way the reader writes it.
  const inStorage = (body) => evalIn(`(async () => {
    const s = await ${storageModule};
    const partition = s.storagePartition();
    const account = await s.activeAccount(partition);
    if (!account) return null;
    const context = { ...await s.accountContext(partition, account), deviceID: window.__liveDevice };
    return await (${body})(s, context, partition, account);
  })()`);
  await evalIn(`(async () => {
    const base = document.getElementById('reader-config').dataset.apiBase;
    const resp = await fetch(base + 'v1/token', { headers: { Authorization: window.__liveBearer } });
    window.__liveDevice = (await resp.json()).device_id;
    return true;
  })()`);
  check('the reader has a device identity to key its own state by',
    typeof await evalIn('window.__liveDevice') === 'string' && await evalIn('window.__liveDevice.length > 0'));

  const positions = () => inStorage(`async (s, c) => (await s.listOfflineOutbox({ ...c, kind: 'position' })).map(r => r.id).join(',')`);
  const stored = () => inStorage(`async (s, c) => JSON.stringify(await s.readingState({ ...c, bookID: document.getElementById('reader-config').dataset.book }))`);
  const drained = `(async () => {
    const s = await ${storageModule};
    const partition = s.storagePartition();
    const account = await s.activeAccount(partition);
    const context = { ...await s.accountContext(partition, account), deviceID: window.__liveDevice };
    return (await s.listOfflineOutbox({ ...context, kind: 'position' })).length;
  })()`;

  check('an acknowledged page turn is agreed, not owed',
    await wait(`(${drained}).then(n => n === 0)`), String(await positions()));
  let reading = JSON.parse(await stored() || 'null');
  check('the reader keeps a durable baseline for this book',
    reading && reading.baseline && typeof reading.baseline.progression === 'number',
    JSON.stringify(reading));

  // A page turn the network never carried is still where the reader is.
  await evalIn('window.__liveBlockOps = true');
  const beforeTurn = await evalIn('window.__liveDelivered.length');
  const wasAt = await position();
  await evalIn("document.getElementById('reader-prev').click()");
  check('the reader actually moved', await wait(`document.querySelector('readium-view').lastLocation.fraction !== ${wasAt}`),
    String(await position()));
  check('an undeliverable page turn is written to this browser first',
    await wait(`(${drained}).then(n => n > 0)`), String(await positions()));
  check('a page the network refused is not counted as delivered',
    await evalIn('window.__liveDelivered.length') === beforeTurn);
  const owed = await positions();

  // Both sides have now moved since they last agreed, and neither of
  // them can be discarded.
  await remote('conflict', 0.42);
  await visibility(true);
  await visibility(false);
  check('a page turn on both sides is presented as a disagreement',
    await wait("!document.getElementById('reader-catchup').hidden"));
  const text = await evalIn("document.getElementById('reader-catchup').textContent");
  const accept = await evalIn("document.getElementById('reader-catchup-accept').textContent");
  const stay = await evalIn("document.getElementById('reader-catchup-dismiss').textContent");
  check('the disagreement names both positions', text.includes('42%') && /\d+%.*42%|42%.*\d+%/.test(text), text);
  // A measured book says "page n of m" on the buttons and keeps the
  // percentages for the detail line, so what is checked here is that
  // each button names a place and that the two are not the same place.
  check('each button says where it goes',
    /\d/.test(accept) && /\d/.test(stay) && accept !== stay, accept + ' / ' + stay);
  const excerpt = await evalIn("document.getElementById('reader-catchup-excerpt').textContent");
  check('the disagreement shows what the other device had on screen',
    excerpt.includes('another device') && excerpt.includes('<b>'), excerpt);
  // An anchor's highlight is one word — the first one visible there —
  // so a panel that quoted only it would place nobody.
  check('the passage carries the words either side of it',
    excerpt.includes('standing there, looking up at') &&
    excerpt.includes('before the night fell over the whole'), excerpt);
  check('the halves of a word the capture cut are not shown',
    !excerpt.includes('e was standing') && !excerpt.includes('harbour'), excerpt);
  check('another device\'s passage is text, never markup',
    await evalIn("!document.getElementById('reader-catchup-excerpt').querySelector('b')"));
  check('a disagreement is marked as one',
    await evalIn("document.getElementById('reader-catchup').classList.contains('conflict')"));

  // Staying is an answer: it settles the other device's position and
  // publishes the page this browser still wants to keep.
  await evalIn("document.getElementById('reader-catchup-dismiss').click()");
  await pause(300);
  check('staying keeps this browser where it was', Math.abs(await position() - 0.42) > 0.01);
  const staying = await positions();
  // The page this browser wants to keep is already in the queue — the
  // turn the network refused a moment ago is that page. Staying
  // publishes it by delivering it, not by writing it down a second
  // time: a second op id for one spot would file this reading twice.
  check('staying keeps the page this browser chose',
    staying === owed && staying.split(',').length === 1, staying);
  await visibility(true); await visibility(false);
  await pause(500);
  check('an answered disagreement is not asked again',
    await evalIn("document.getElementById('reader-catchup').hidden"));

  // The network comes back. Nothing prompts it: the queue drains itself.
  await evalIn('window.__liveBlockOps = false');
  await evalIn("window.dispatchEvent(new Event('online'))");
  check('the chosen pages reach the server once the network returns',
    await wait(`window.__liveDelivered.includes(${JSON.stringify(owed.split(',')[0])})`),
    String(await evalIn('JSON.stringify(window.__liveDelivered)')));
  check('a delivered page leaves the queue',
    await wait(`(${drained}).then(n => n === 0)`), String(await positions()));
  reading = JSON.parse(await stored() || 'null');
  check('delivery is what moves the agreed baseline',
    reading && reading.baseline && reading.baseline.op_id === owed.split(',')[0],
    JSON.stringify(reading && reading.baseline));
  check('nothing is owed once it has been agreed', !reading.local, JSON.stringify(reading));

  // ------------------------------------------------- asked for, not offered
  //
  // The panel above appears when the reader happens to be at a quiet
  // moment. This is the other half of ADR-0040: the reader asks, and
  // gets an answer even when the answer is that there is nothing to do.
  const syncDialog = "document.getElementById('reader-sync-dialog')";
  const syncText = `${syncDialog}.textContent`;
  await evalIn("document.getElementById('reader-sync').click()");
  check('asking opens the dialog', await wait(`${syncDialog}.open`));
  // The newest position on the server is the one this browser just
  // delivered, so there is no second side: an answer either way, but
  // never a choice between a device and itself.
  check('asking always says something', (await evalIn(syncText)).trim().length > 0);
  check('there is nothing to choose between, so nothing is offered',
    await evalIn("document.getElementById('reader-sync-take').hidden && " +
      "document.getElementById('reader-sync-keep').hidden"),
    await evalIn(syncText));
  check('with nothing to compare, no second side is shown',
    await evalIn("document.getElementById('reader-sync-there-side').hidden"));
  check('historical recovery remains available beside an in-step latest position',
    await evalIn("!document.getElementById('reader-sync-furthest-take').hidden"));
  const settled = await position();
  await evalIn("document.getElementById('reader-sync-cancel').click()");
  check('the dialog closes', await wait(`!${syncDialog}.open`));

  // A real choice: the other device has read further, and this one is
  // asked which page it meant.
  await remote('asked', 0.9);
  await evalIn("document.getElementById('reader-sync').click()");
  check('a position on the other device is a question',
    await wait(`${syncDialog}.open && !document.getElementById('reader-sync-take').hidden`));
  check('both sides are shown',
    (await evalIn("document.getElementById('reader-sync-here').textContent")).length > 0 &&
    (await evalIn("document.getElementById('reader-sync-there').textContent")).length > 0,
    await evalIn(syncText));
  check('the other side says how long ago it was',
    (await evalIn("document.getElementById('reader-sync-there').textContent")).includes('just now'),
    await evalIn("document.getElementById('reader-sync-there').textContent"));
  check('the other side quotes its passage, with its context',
    (await evalIn("document.getElementById('reader-sync-excerpt').textContent"))
      .includes('looking up at the passage'),
    await evalIn("document.getElementById('reader-sync-excerpt').textContent"));
  // This side's passage is taken from the page on screen, and a page
  // whose first visible word is not unique in its block yields no
  // anchor. So what is asked is that it says nothing or quotes text —
  // never that it has something to say.
  check('this side quotes text, or says nothing at all',
    await evalIn(`(() => {
      const el = document.getElementById('reader-sync-here-excerpt');
      if (el.hidden) return el.textContent === '';
      return el.textContent.trim().length > 0 && el.children.length === 0;
    })()`),
    await evalIn("document.getElementById('reader-sync-here-excerpt').textContent"));

  // Cancelling is a real answer and changes nothing: not the page, not
  // what the two sides have agreed on. Asking again asks the same thing.
  await evalIn("document.getElementById('reader-sync-cancel').click()");
  await pause(300);
  check('cancelling moves nothing', await position() === settled);
  await evalIn("document.getElementById('reader-sync').click()");
  check('a cancelled question can be asked again',
    await wait(`${syncDialog}.open && !document.getElementById('reader-sync-take').hidden`));
  const beforeFailedTake = JSON.parse(await stored()).baseline;
  const beforeFailedSummary = await evalIn("document.getElementById('reader-sync-summary').textContent");
  await evalIn(`(() => {
    const original = IDBObjectStore.prototype.put;
    window.__restoreReadingPut = () => { IDBObjectStore.prototype.put = original; };
    IDBObjectStore.prototype.put = function(...args) {
      if (this.name === 'reading') throw new DOMException('Injected reading storage failure', 'QuotaExceededError');
      return original.apply(this, args);
    };
  })()`);
  await evalIn("document.getElementById('reader-sync-take').click()");
  check('failed queue preparation keeps the question open with a visible error',
    await wait(`${syncDialog}.open && document.getElementById('reader-sync-summary').textContent !== ${JSON.stringify(beforeFailedSummary)}`),
    await evalIn("document.getElementById('reader-sync-summary').textContent"));
  check('failed queue preparation does not move the page', await position() === settled);
  check('failed queue preparation does not adopt the remote baseline',
    JSON.stringify(JSON.parse(await stored()).baseline) === JSON.stringify(beforeFailedTake));
  await evalIn("window.__restoreReadingPut()");
  await evalIn(`(() => {
    const original = IDBObjectStore.prototype.put;
    window.__restoreReadingPut = () => { IDBObjectStore.prototype.put = original; };
    IDBObjectStore.prototype.put = function(...args) {
      if (this.name === 'reading' && args[0]?.baseline?.op_id === 'live-test-asked')
        throw new DOMException('Injected baseline adoption failure', 'QuotaExceededError');
      return original.apply(this, args);
    };
  })()`);
  await evalIn("document.getElementById('reader-sync-take').click()");
  check('a failed baseline write after landing keeps the retryable choice open',
    await wait(`${syncDialog}.open && document.getElementById('reader-sync-summary').textContent.includes('sync choice could not be saved')`),
    await evalIn("document.getElementById('reader-sync-summary').textContent"));
  check('baseline failure after landing is not reported as durable adoption',
    JSON.stringify(JSON.parse(await stored()).baseline) === JSON.stringify(beforeFailedTake));
  check('the failed baseline write happened after navigation',
    await position() > 0.8 && await position() !== settled);
  await evalIn("window.__restoreReadingPut()");
  await evalIn("document.getElementById('reader-sync-take').click()");
  check('retry durably records the previously failed adoption before closing',
    await wait(`!${syncDialog}.open`) &&
    JSON.parse(await stored()).baseline.op_id === 'live-test-asked');
  // The fixture has thirteen positions in ten chapters, so a fraction
  // of 0.9 lands on the page that starts below it rather than on 0.9
  // itself: what is checked is the trip, not an exact landing.
  check('taking the other position goes there',
    await wait(`document.querySelector('readium-view').lastLocation.fraction > 0.8 &&
      document.querySelector('readium-view').lastLocation.fraction !== ${settled}`),
    String(await position()));
  // Answering in the dialog answers the panel too: the same position
  // must not still be sitting there as an open question.
  check('an answered position is not left open in the panel',
    await evalIn("document.getElementById('reader-catchup').hidden"),
    await evalIn("document.getElementById('reader-catchup').textContent"));

  await evalIn("window.__liveBlockOps = true; document.getElementById('reader-progress-text').click()");
  await evalIn("document.getElementById('reader-goto-input').value = '95'; document.getElementById('reader-goto-form').requestSubmit()");
  check('a local peak is queued before accepting a lower remote place',
    await wait("document.querySelector('readium-view').lastLocation.fraction > 0.9") &&
    await wait(`(${drained}).then(n => n > 0)`));
  await evalIn("document.getElementById('reader-progress-text').click()");
  await evalIn("document.getElementById('reader-goto-input').value = '31'; document.getElementById('reader-goto-form').requestSubmit()");
  await wait("document.querySelector('readium-view').lastLocation.fraction < 0.4");
  await remote('retained-adoption', 0.65, 'epubcfi(/6/9999!/4/2)');
  await evalIn("document.getElementById('reader-sync').click()");
  await wait(`${syncDialog}.open && !document.getElementById('reader-sync-take').hidden`);
  await evalIn(`(() => {
    const original = IDBObjectStore.prototype.put;
    window.__restoreReadingPut = () => { IDBObjectStore.prototype.put = original; };
    IDBObjectStore.prototype.put = function(...args) {
      if (this.name === 'reading' && args[0]?.baseline?.op_id === 'live-test-retained-adoption')
        throw new DOMException('Injected retained-peak baseline failure', 'QuotaExceededError');
      return original.apply(this, args);
    };
  })()`);
  await evalIn("document.getElementById('reader-sync-take').click()");
  check('retained-peak adoption does not close on a failed baseline write',
    await wait(`${syncDialog}.open && document.getElementById('reader-sync-summary').textContent.includes('sync choice could not be saved')`));
  reading = JSON.parse(await stored());
  check('the chosen destination stays durably owed after baseline failure',
    reading.local?.progression > 0.4 && reading.local.progression < 0.8 &&
    reading.baseline?.op_id !== 'live-test-retained-adoption', JSON.stringify(reading));
  await evalIn("window.__restoreReadingPut(); document.getElementById('reader-sync-take').click()");
  check('retained-peak adoption can be retried successfully', await wait(`!${syncDialog}.open`));
  reading = JSON.parse(await stored());
  check('successful retry preserves the undelivered destination rather than clearing local state',
    reading.baseline?.op_id === 'live-test-retained-adoption' && !!reading.local,
    JSON.stringify(reading));
  await evalIn("window.__liveBlockOps = false; window.dispatchEvent(new Event('online'))");
  check('the retained peak and chosen current position eventually drain in order',
    await wait(`(${drained}).then(n => n === 0)`));

  await remote('historical-peak', 0.97);
  await evalIn("document.getElementById('reader-sync').click()");
  check('manual read observes the historical peak', await wait(`${syncDialog}.open`));
  await evalIn("document.getElementById('reader-sync-cancel').click()");
  await evalIn("document.getElementById('reader-progress-text').click()");
  await evalIn("document.getElementById('reader-goto-input').value = '31'; document.getElementById('reader-goto-form').requestSubmit()");
  check('an explicit earlier place remains current', await wait("document.querySelector('readium-view').lastLocation.fraction < 0.4"));
  check('the earlier place reaches the server', await wait(`(${drained}).then(n => n === 0)`));
  let earlier = await position();
  await evalIn("document.getElementById('reader-sync').click()");
  check('an earlier own echo does not hide historical recovery',
    await wait(`${syncDialog}.open && !document.getElementById('reader-sync-furthest-take').hidden`));
  check('the complete peak survives in durable state',
    JSON.parse(await stored()).furthest.some(op => op.op_id === 'live-test-historical-peak' &&
      op.progression === 0.97 && op.locator));
  await evalIn("document.getElementById('reader-next').click()");
  await wait(`document.querySelector('readium-view').lastLocation.fraction !== ${earlier}`);
  earlier = await position();
  await evalIn("document.getElementById('reader-sync-furthest-take').click()");
  check('a page turn invalidates the candidate-bound historical action',
    await wait(`${syncDialog}.open && document.getElementById('reader-sync-summary').textContent.includes('changed')`));
  check('stale acceptance does not navigate', await position() === earlier);
  await evalIn("document.getElementById('reader-sync-cancel').click(); document.getElementById('reader-sync').click()");
  await wait(`${syncDialog}.open && !document.getElementById('reader-sync-furthest-take').hidden`);
  await evalIn("document.getElementById('reader-sync-furthest-take').click()");
  check('explicit furthest action navigates through the restoration ladder',
    await wait("!document.getElementById('reader-sync-dialog').open && document.querySelector('readium-view').lastLocation.fraction > 0.9"),
    await evalIn("document.getElementById('reader-sync-summary').textContent"));
  await evalIn("document.getElementById('reader-sync').click()");
  check('historical navigation keeps a way back',
    await wait(`${syncDialog}.open && !document.getElementById('reader-sync-back').hidden`));
  await evalIn("document.getElementById('reader-sync-back').click()");
  check('way back restores the earlier place',
    await wait(`!${syncDialog}.open && Math.abs(document.querySelector('readium-view').lastLocation.fraction - ${earlier}) < 0.01`));
  await evalIn("document.getElementById('reader-progress-text').click()");
  await evalIn("document.getElementById('reader-goto-input').value = '90'; document.getElementById('reader-goto-form').requestSubmit()");
  await wait("document.querySelector('readium-view').lastLocation.fraction > 0.8");
  await samePageGuard(evalIn, check, { pause, wait, visibility, position, stored, drained, remote });
}

// samePageGuard is the panel's other half: a position that names the
// page already on screen is not a question, and asking it is how a
// reader ends up being offered a trip to where they are standing. Two
// clients almost never spell a CFI the same way, so the merge is right
// to call that movement — it decides what to store. This decides what
// to ask, and the page table is what settles it.
async function samePageGuard(evalIn, check, { pause, wait, visibility, position, stored, drained, remote }) {
  // Another device on this very page: the resource and the progression
  // within it that this reader would write for itself, a whole-book
  // fraction a little off this one's, and an anchor of its own. That
  // last part is not decoration — an echo that reuses the anchor of a
  // position already settled is the same spot as far as the merge is
  // concerned, and would be no question at all.
  //
  // The drifting fraction is not a contrivance either: it is why an
  // interpolated page is only ever *near*. Clients do not compute that
  // fraction alike, so two of them on one page disagree about it by
  // more than the reconciler's tolerance, which is what makes this a
  // question in the first place.
  const echoHere = (id) => evalIn(`(async () => {
    const loc = document.querySelector('readium-view').lastLocation;
    // Read together, so the page reported back is the page the locator
    // was built from and not whatever the footer says once the server
    // has answered.
    const from = document.getElementById('reader-page').textContent;
    const drift = Math.min(loc.fraction + 0.012, 1);
    window.__liveEchoes = (window.__liveEchoes || 0) + 1;
    const out = await window.__liveCall('v1/ops', 'POST', { ops: [{
      op_id: ${JSON.stringify('live-test-' + id)}, work_id: window.__liveWork,
      client_ts: new Date().toISOString(), progression: drift,
      locator: {
        href: loc.locator.href,
        locations: {
          progression: loc.sectionFraction, totalProgression: drift,
          fragments: ['epubcfi(/6/9997!/4/2/16/1:' + window.__liveEchoes + ')'],
        },
        text: {
          before: 'reading the same page in ', highlight: 'another',
          after: ' room on another device',
        },
      },
    }] });
    return { status: out.results[0].status, page: from };
  })()`);
  // The page the footer names, once it has stopped changing. A click on
  // *next* is answered by a relocate and then by the page table, and an
  // echo built from a location the reader is still leaving would be a
  // position on the page before this one — a different question, asked
  // by accident.
  const pageNow = () => evalIn("document.getElementById('reader-page').textContent");
  const settledPage = async (leaving = null) => {
    // A relocate can start late, so a page asked to leave one behind
    // waits to see it go before it waits for quiet: two identical reads
    // taken before the move began are not stillness, they are the old
    // page. It is a short wait, because at the end of the book a page
    // turn honestly changes nothing.
    for (let i = 0; leaving !== null && i < 12; i++) {
      if (await pageNow() !== leaving) break;
      await pause(250);
    }
    let last = await pageNow();
    for (let i = 0; i < 30; i++) {
      await pause(250);
      const now = await pageNow();
      if (now && now === last) return now;
      last = now;
    }
    return last;
  };
  // Every echo is checked twice over: that the server took it, and that
  // the page it was built from is the page the reader is still on.
  const echoOn = async (id, where) => {
    const out = await echoHere(id);
    return out.status === 'applied' && out.page === where && await pageNow() === where;
  };
  const baseline = async () => {
    const reading = JSON.parse(await stored() || 'null');
    return reading?.baseline?.op_id || '';
  };
  const localOp = async () => {
    const reading = JSON.parse(await stored() || 'null');
    return reading?.local?.op_id || '';
  };
  // Coming back to the tab is a refresh of the positions feed, so what
  // the wait is for is that read having happened, not a guess at how
  // long it takes.
  const resume = async () => {
    const reads = await evalIn('window.__liveReads');
    await visibility(true);
    await visibility(false);
    await wait(`window.__liveReads > ${reads}`);
    await pause(400);
  };
  const panelHidden = () => evalIn("document.getElementById('reader-catchup').hidden");
  const panelText = () => evalIn("document.getElementById('reader-catchup').textContent");
  // The durable answer is written after the panel is done with, so it
  // is waited for rather than read once.
  const settlesTo = async (id) => {
    for (let i = 0; i < 40; i++) {
      if (await baseline() === id) return true;
      await pause(200);
    }
    return false;
  };

  // A page this browser turned and delivered, so the baseline is its
  // own and nothing is owed. Both halves are waited for in that order:
  // an empty queue read before the turn has been queued is the queue
  // of the phase before this one, and a count of ops that begins above
  // zero proves nothing about this click. So the new op is waited for
  // first, and only then the queue emptying.
  const before = await pageNow();
  const ownBefore = await evalIn('window.__liveOwnOps.length');
  await evalIn("document.getElementById('reader-next').click()");
  check('the reader turns a page of its own to be answered about',
    await wait(`window.__liveOwnOps.length > ${ownBefore}`) &&
    await wait(`(${drained}).then(n => n === 0)`));
  // Leaving and coming back is itself how a reader's last page reaches
  // the server: the sitting ends, the page goes up and the delivery
  // moves the agreed baseline. So the counters are read after one of
  // those, not before — otherwise what the answer below is measured
  // against would include an ordinary page turn finishing.
  await resume();
  await pause(1500);
  const mine = await evalIn('window.__liveOwnOps.at(-1).op_id');
  // What makes the next question a *pull* rather than a conflict is
  // that this device owes nothing: its own last page is the one both
  // sides agree on, the queue is empty, and the durable record holds no
  // movement away from that page at all — an acknowledged page turn
  // clears it, which is what "nothing owed" is written down as. Said
  // out loud, because every assertion below is about the difference
  // between that case and the one after it.
  check('this browser owes nothing before it is asked anything',
    await settlesTo(mine) && await localOp() === '' &&
    await evalIn(`(${drained})`) === 0,
    mine + ' / ' + await localOp() + ' / ' + await evalIn(`(${drained})`));
  const where = await position();
  const minted = await evalIn('window.__liveOwnOps.length');
  const onPage = await settledPage(before);

  check('the other device is on this page', await echoOn('echo', onPage), onPage);
  await resume();
  check('a position on the page in your hand is not a question', await panelHidden(),
    await panelText());
  // Hidden is not enough: an unanswered question is raised again. The
  // durable baseline moving to the other device's position is what
  // says it was answered, the way staying answers it — and it also
  // says the two positions really did disagree, rather than the panel
  // having had nothing to say in the first place.
  check('it is answered as staying, durably', await settlesTo('live-test-echo'),
    mine + ' -> ' + await baseline());
  check('answering a page already on screen sends nothing new',
    await evalIn('window.__liveOwnOps.length') === minted,
    String(await evalIn('window.__liveOwnOps.length')) + ' vs ' + minted);
  check('the reader is not moved by an answer they did not give',
    await position() === where);
  await resume();
  check('an answered page is not raised again', await panelHidden(), await panelText());

  // ---------------------------------------------- both sides moved
  //
  // A disagreement on one page is the same non-question. This side owes
  // a page, though, and an answer is never recorded on top of a page
  // that is not recorded anywhere. The durable queue is what "recorded"
  // means: a page sitting in it survives the reload the network outage
  // does not, so the answer may rest on it while delivery is still
  // impossible — and the page itself is not lost by being answered on.
  await evalIn('window.__liveBlockOps = true');
  const beforeBlocked = await pageNow();
  const blockedBefore = await evalIn('window.__liveOwnOps.length');
  await evalIn("document.getElementById('reader-next').click()");
  check('the page this browser cannot send is still its own',
    await wait(`window.__liveOwnOps.length > ${blockedBefore}`) &&
    await wait(`(${drained}).then(n => n > 0)`));
  // Named once, here, rather than read back later: a queue that holds
  // the op this click minted is the premise, and "whatever the last op
  // happens to be by then" is not the same statement.
  const queuedOp = await evalIn('window.__liveOwnOps.at(-1).op_id');
  const turnedTo = await settledPage(beforeBlocked);
  check('the other device is on that page too',
    await echoOn('echo-conflict', turnedTo), turnedTo);
  await resume();
  check('a disagreement on one page is not a question either', await panelHidden(),
    await panelText());
  check('it is answered even though the page cannot go yet',
    await settlesTo('live-test-echo-conflict'), await baseline());
  check('and the page that cannot go is still owed',
    await evalIn(`(${drained})`) > 0 && await localOp() === queuedOp,
    queuedOp + ' / ' + await localOp());

  await evalIn('window.__liveBlockOps = false');
  await evalIn("window.dispatchEvent(new Event('online'))");
  check('the page goes up once it can', await wait(`(${drained}).then(n => n === 0)`));
  await resume();
  check('and the answer still stands', await panelHidden(), await panelText());
  // Delivery is the last word on what the two sides agree about, as it
  // is after any other answer: this device's page is now the newest
  // position there is, named rather than merely "not the other one".
  const delivered = await evalIn('window.__liveOwnOps.at(-1).op_id');
  check('what was owed is what the server ends up holding',
    await settlesTo(delivered), delivered + ' -> ' + await baseline());

  // None of this has made the panel shy. A position on a page the
  // reader is not looking at is a question, and it is asked in the
  // ordinary way.
  await remote('after-hold', 0.42);
  await resume();
  check('a position on another page is still a question',
    await wait("!document.getElementById('reader-catchup').hidden"), await panelText());
  check('and it names where it would go',
    /page \d+ of \d+/i.test(await panelText()), await panelText());
  await evalIn("document.getElementById('reader-catchup-dismiss').click()");
  check('and it can still be answered', await wait(
    "document.getElementById('reader-catchup').hidden"));

  // ----------------------------------- walking onto the asked-about page
  //
  // A question already on screen when its reason goes away. Every page
  // turn takes the panel down with it, so the only way to arrive on the
  // asked-about page with the question still up is a relocate nobody
  // asked for: a resize, a font change, a reflow. The reader ends up
  // looking at the page a panel above them is offering to take them to,
  // with live buttons on it.
  //
  // `goTo` is that relocate: it moves the book without the interaction
  // a page turn carries, which is what a reflow amounts to. What brings
  // the reader back round to the question afterwards is the other
  // device speaking again, because coming back to the tab would take
  // the panel down by itself and prove nothing.
  const onOther = await settledPage();
  await evalIn("document.getElementById('reader-prev').click()");
  const behind = await settledPage(onOther);
  // The other device's page is visited, photographed and left: an echo
  // has to be built from a real locator to name an exact page, and it
  // has to be the newest position there is to be a question at all. So
  // the reader goes back to their own page and lets it land first, and
  // only then does the other device speak.
  await evalIn(`(() => {
    const loc = document.querySelector('readium-view').lastLocation;
    window.__liveSaved = {
      href: loc.locator.href, section: loc.sectionFraction, fraction: loc.fraction,
    };
    return true;
  })()`);
  await evalIn("document.getElementById('reader-next').click()");
  check('the reader returns to their own page',
    await settledPage(behind) === onOther &&
    await wait(`(${drained}).then(n => n === 0)`), await pageNow());
  // The same photographed page, said again under a new name and a new
  // anchor. Once to raise the question, once more to bring a refresh
  // round while it is still up.
  const echoSaved = (id) => evalIn(`(async () => {
    const saved = window.__liveSaved;
    const drift = Math.min(saved.fraction + 0.012, 1);
    window.__liveEchoes = (window.__liveEchoes || 0) + 1;
    const out = await window.__liveCall('v1/ops', 'POST', { ops: [{
      op_id: ${JSON.stringify('live-test-' + id)}, work_id: window.__liveWork,
      client_ts: new Date().toISOString(), progression: drift,
      locator: {
        href: saved.href,
        locations: {
          progression: saved.section, totalProgression: drift,
          fragments: ['epubcfi(/6/9997!/4/2/16/1:' + window.__liveEchoes + ')'],
        },
        text: {
          before: 'still a page behind, in ', highlight: 'another',
          after: ' room on another device',
        },
      },
    }] });
    return out.results[0].status;
  })()`);
  const said = await echoSaved('echo-walk');
  check('the other device is a page back', said === 'applied' &&
    await pageNow() === onOther, said + ' ' + behind + ' vs ' + await pageNow());
  await resume();
  check('a page the reader is not on is a question',
    await wait("!document.getElementById('reader-catchup').hidden"), await panelText());
  check('and it is named exactly, not guessed at',
    (await panelText()).includes(`Page ${behind}`) &&
    !/near page/i.test(await panelText()), await panelText());
  // The relocate nobody asked for. It is given the same locator the
  // echo carries, not a fraction: a fraction is the number the page
  // table and the reader disagree about, which is the whole reason an
  // interpolated page is only ever *near*.
  await evalIn(`(() => {
    const saved = window.__liveSaved;
    document.querySelector('readium-view').goTo({
      href: saved.href, type: 'application/xhtml+xml',
      locations: { progression: saved.section },
    }).catch(() => {});
    return true;
  })()`);
  check('the reader arrives on it without turning a page',
    await settledPage(onOther) === behind &&
    !await panelHidden(), await pageNow() + ' ' + await panelHidden());
  const reads = await evalIn('window.__liveReads');
  check('the other device says the same page again',
    await echoSaved('echo-walk-again') === 'applied' &&
    await wait(`window.__liveReads > ${reads}`));
  check('the question does not survive being walked into', await wait(
    "document.getElementById('reader-catchup').hidden"), await panelText());
  check('it went because it was answered, not merely taken down',
    await settlesTo('live-test-echo-walk'), await baseline());
  await resume();
  check('and it is not asked again', await panelHidden(), await panelText());

  // ------------------------------------------- a page that is a guess
  //
  // The same page *number*, arrived at by arithmetic across a fraction
  // rather than read off the page table. "Near page 12" is this
  // reader's estimate of where a position without a resource to stand
  // on would land, and an estimate must not be allowed to silence a
  // question. This one names the page on screen and is still asked.
  const footer = await settledPage();
  const [guessPage, ofPages] = footer.split(' of ').map(Number);
  check('the footer names a page to aim at', guessPage > 0 && ofPages > 0, footer);
  await evalIn(`(async () => {
    const at = ${(guessPage - 0.25) / ofPages};
    const out = await window.__liveCall('v1/ops', 'POST', { ops: [{
      op_id: 'live-test-echo-near', work_id: window.__liveWork,
      client_ts: new Date().toISOString(), progression: at,
      locator: {
        href: 'liseur-test-no-such-resource.xhtml',
        locations: { totalProgression: at, fragments: ['epubcfi(/6/9996!/4/2)'] },
      },
    }] });
    return out.results[0].status;
  })()`);
  await resume();
  check('a guess at the page on screen is still a question',
    await wait("!document.getElementById('reader-catchup').hidden"), await panelText());
  check('and it says it is a guess', /near page/i.test(await panelText()), await panelText());
  await evalIn("document.getElementById('reader-catchup-dismiss').click()");
  await wait("document.getElementById('reader-catchup').hidden");

  // ------------------------------------------ asked about the same page
  //
  // The panel declined to ask, but a reader who asks is owed an answer
  // either way (ADR-0040). Two sides naming one page while a real
  // choice is still offered between them is also what makes the panel's
  // silence above meaningful: those positions genuinely disagree, and
  // what was suppressed was a question, not a nullity.
  check('the other device is on this page again',
    await echoOn('echo-asked', await settledPage()));
  await evalIn("document.getElementById('reader-sync').click()");
  check('asked about, it is still two positions',
    await wait("document.getElementById('reader-sync-dialog').open && " +
      "!document.getElementById('reader-sync-take').hidden"));
  const hereSide = await evalIn("document.getElementById('reader-sync-here').textContent");
  const thereSide = await evalIn("document.getElementById('reader-sync-there').textContent");
  check('and both of them name the same page',
    /^Page \d+ of \d+$/.test(hereSide) && thereSide.startsWith(hereSide),
    hereSide + ' / ' + thereSide);
  await evalIn("document.getElementById('reader-sync-cancel').click()");
  check('the dialog closes without answering',
    await wait("!document.getElementById('reader-sync-dialog').open"));

  // ------------------------------------------------- opening into it
  //
  // The case from the report, and the worst one: a book opened cold
  // with another device's position already waiting. A `pull` opens the
  // book *at* that position, so the panel used to go up asking whether
  // to go where the reader had just been taken. The page table is only
  // built once the book has painted, so this also proves the gate has
  // something to compare by the time the offer is presented.
  const opened = await settledPage();
  check('the other device has been reading while this one was shut',
    await echoOn('echo-open', opened), opened);
  await evalIn('(() => { location.reload(); return true; })()');
  await waitFor(`(() => {
    const view = document.querySelector('readium-view');
    return Number.isFinite(view?.lastLocation?.fraction) &&
      view?.renderer?.getContents?.().some(({ doc }) => doc?.body) &&
      document.getElementById('reader-status')?.textContent === '';
  })()`, 'the publication to open again', 20000);
  await pause(2000);
  check('a book opened at the other device\'s page asks nothing',
    await panelHidden(), await panelText());
  check('and it opened on that page', await settledPage() === opened,
    opened + ' -> ' + await pageNow());

  const injection = await S('Page.addScriptToEvaluateOnNewDocument', { source: `
    const original = IDBObjectStore.prototype.put;
    IDBObjectStore.prototype.put = function(...args) {
      if (this.name === 'reading') throw new DOMException('Injected opening storage failure', 'QuotaExceededError');
      return original.apply(this, args);
    };
  ` });
  await S('Page.reload');
  await waitFor(`(() => {
    const view = document.querySelector('readium-view');
    return Number.isFinite(view?.lastLocation?.fraction) &&
      view?.renderer?.getContents?.().some(({ doc }) => doc?.body) &&
      document.getElementById('reader-status')?.classList.contains('problem');
  })()`, 'latest position to restore despite failed furthest persistence', 20000);
  check('storage failure on opening still restores the fetched latest page',
    await settledPage() === opened, opened + ' -> ' + await pageNow());
  check('storage failure on opening remains visible',
    await evalIn("document.getElementById('reader-status').classList.contains('problem')"));
  await S('Page.removeScriptToEvaluateOnNewDocument', { identifier: injection.identifier });
}

// svgGuard proves finding #1 of the streaming-reader review: a spine
// item that is really an SVG or bitmap page must render as a decoded
// image rather than a blank frame from a nonexistent archive URL, and
// an SVG page's embedded script must still never run. The fixture's
// spine is title page, SVG page, bitmap page, in that order.
async function svgGuard(evalIn, check) {
  const frameProbe = `(() => {
    const view = document.querySelector('readium-view');
    const contents = view?.renderer?.getContents?.() ?? [];
    const doc = contents[0]?.doc;
    const img = doc?.querySelector('img');
    return JSON.stringify({
      chapter: document.getElementById('reader-chapter')?.textContent,
      hasImg: !!img,
      srcIsBlob: !!img && img.src.startsWith('blob:'),
      naturalWidth: img?.naturalWidth ?? 0,
      svgRan: doc?.documentElement?.dataset?.svgRan ?? '',
    });
  })()`;

  await evalIn("document.querySelector('readium-view').goTo(1)");
  await waitFor(`document.querySelector('readium-view').renderer.getContents()
    .some(({ doc }) => doc.querySelector('img')?.naturalWidth > 0)`, 'the SVG image to decode');
  let frame = JSON.parse(await evalIn(frameProbe));
  check('the SVG spine page renders a decoded image', frame.hasImg && frame.srcIsBlob, JSON.stringify(frame));
  check('the SVG page has visible dimensions', frame.naturalWidth > 0, String(frame.naturalWidth));
  check("the SVG page's embedded script did not run", frame.svgRan === '', frame.svgRan);

  await evalIn("document.querySelector('readium-view').goTo(2)");
  await waitFor(`document.querySelector('readium-view').renderer.getContents()
    .some(({ doc }) => doc.querySelector('img')?.naturalWidth > 0)`, 'the bitmap image to decode');
  frame = JSON.parse(await evalIn(frameProbe));
  check('the bitmap spine page renders a decoded image', frame.hasImg && frame.srcIsBlob, JSON.stringify(frame));
  check('the bitmap page has visible dimensions', frame.naturalWidth > 0, String(frame.naturalWidth));
}

// promptGuard proves ADR-0045's button from the browser's side, which is
// the only side it has: the template arrives as a data attribute, the
// selection lives in a frame, the substitution reads the same figures
// the footer draws, and the copy is a clipboard call a browser is free
// to refuse. None of that is visible to a Go test.
//
// The clipboard is stubbed rather than granted. 127.0.0.1 is a secure
// context, so `navigator.clipboard` is really there, but whether a
// headless browser lets an unfocused page write to the real one is not
// a fact about this reader — and the failure path has to be provoked
// deliberately anyway.
async function promptGuard(evalIn, check, S) {
  const state = `JSON.stringify((() => {
    const button = document.getElementById('reader-prompt-copy');
    const dialog = document.getElementById('reader-prompt-fallback');
    const statusNode = document.getElementById('reader-status');
    const box = button ? button.getBoundingClientRect() : { width: 0 };
    return {
      present: !!button,
      hidden: !button || button.hidden,
      drawn: box.width > 0,
      status: statusNode?.textContent ?? '',
      statusHidden: !!statusNode?.hidden,
      statusEvents: statusNode ? getComputedStyle(statusNode).pointerEvents : '',
      copied: window.__copied ?? null,
      oldWay: window.__oldWay ?? 0,
      dialogOpen: !!dialog?.open,
      dialogText: document.getElementById('reader-prompt-fallback-text')?.value ?? '',
      page: document.getElementById('reader-page')?.textContent ?? '',
    };
  })())`;

  // Selecting a run of text inside the chapter is what a reader does
  // with a finger or a mouse; the engine's frame is where it lands.
  const select = `(() => {
    const view = document.querySelector('readium-view');
    const doc = view.renderer.getContents()[0].doc;
    const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT);
    let node = null;
    while (walker.nextNode()) {
      if (walker.currentNode.textContent.trim().length > 30) {
        node = walker.currentNode;
        break;
      }
    }
    if (!node) return '';
    const range = doc.createRange();
    const start = node.textContent.indexOf(node.textContent.trim()[0]);
    range.setStart(node, start);
    range.setEnd(node, start + 30);
    const selection = doc.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    return selection.toString();
  })()`;
  const clear = `(() => {
    const view = document.querySelector('readium-view');
    view.renderer.getContents()[0].doc.getSelection().removeAllRanges();
    return true;
  })()`;

  let now = JSON.parse(await evalIn(state));
  check('the prompt button is on the page', now.present, JSON.stringify(now));
  check('a configured prompt is offered before a selection',
    !now.hidden && now.drawn, JSON.stringify(now));

  await evalIn(`(() => {
    window.__copied = null;
    window.__refuse = false;
    window.__oldWay = 0;
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: async (text) => {
        if (window.__refuse) throw new Error('denied');
        window.__copied = text;
      } },
    });
    // The reader now tries the old execCommand path before giving up,
    // and a headless browser may well allow it. A refusal under test
    // has to be a refusal by every route, or the dialog never opens.
    document.execCommand = () => { window.__oldWay += 1; return !window.__refuse; };
    return true;
  })()`);

  const selected = await evalIn(select);
  check('the fixture has a passage to select', selected.length > 0, selected);
  await waitFor("!document.getElementById('reader-prompt-copy').hidden",
    'the prompt button to appear with a selection');
  now = JSON.parse(await evalIn(state));
  check('a selected passage reveals the button', !now.hidden && now.drawn,
    JSON.stringify(now));

  await evalIn("document.getElementById('reader-prompt-copy').click()");
  await waitFor("typeof window.__copied === 'string'", 'the prompt to be copied');
  now = JSON.parse(await evalIn(state));
  check('the copy says so on the status line', now.status === 'Prompt copied.', now.status);
  check('the confirmation does not swallow a tap on the page',
    now.statusEvents === 'none', now.statusEvents);
  check('the prompt quotes the selected passage',
    now.copied.includes(selected.trim()), now.copied);
  check('the prompt names the book', now.copied.includes('Moby-Dick'), now.copied);
  check('the prompt carries a percentage', /\b\d+% in\b/.test(now.copied), now.copied);
  check('no placeholder survives unsubstituted',
    !/\{(title|author|series|chapter|page|pages|percent|text)\}/.test(now.copied),
    now.copied);
  // The footer and the prompt are two readings of one location: a page
  // the prompt names must be the page the reader is looking at.
  const footer = now.page.match(/(\d+)\s*(?:of|\/)\s*(\d+)/);
  if (footer) {
    check('the prompt names the page the footer names',
      now.copied.includes(`page ${footer[1]} of ${footer[2]}`),
      now.page + ' vs ' + now.copied);
  }

  // A collapsed selection keeps the button available and falls back to
  // the first words of the currently displayed page.
  await evalIn(clear);
  await waitFor("!document.getElementById('reader-prompt-copy').hidden",
    'the prompt button to remain available without a selection');
  await evalIn('(() => { window.__refuse = false; window.__copied = null; return true; })()');
  await evalIn("document.getElementById('reader-prompt-copy').click()");
  await waitFor("typeof window.__copied === 'string'", 'the fallback prompt to be copied');
  now = JSON.parse(await evalIn(state));
  check('the fallback prompt contains page text',
    now.copied.includes('A title page, absolutely positioned, the way real publishers ship'),
    now.copied);

  // A confirmation is not something to answer, and it is drawn over the
  // middle of the page. It has to take itself away rather than sit there
  // until the next thing the reader happens to do.
  await waitFor("document.getElementById('reader-status').hidden",
    'the copy confirmation to take itself away', 4000);
  now = JSON.parse(await evalIn(state));
  check('the copy confirmation takes itself away',
    now.statusHidden && now.status === '', JSON.stringify(now.status));

  // A refused clipboard must not lose the prompt.
  await evalIn('(() => { window.__refuse = true; window.__copied = null; return true; })()');
  await evalIn(select);
  await waitFor("!document.getElementById('reader-prompt-copy').hidden",
    'the prompt button to come back');
  await evalIn("document.getElementById('reader-prompt-copy').click()");
  await waitFor("document.getElementById('reader-prompt-fallback')?.open",
    'the fallback dialog to open');
  now = JSON.parse(await evalIn(state));
  check('a refused clipboard hands the prompt over instead',
    now.dialogOpen && now.dialogText.includes(selected.trim()),
    JSON.stringify({ open: now.dialogOpen, text: now.dialogText }));
  check('nothing reached the clipboard when it was refused',
    now.copied === null, String(now.copied));
  check('the old copy route was tried before the dialog',
    now.oldWay > 0, String(now.oldWay));

  // The dialog is a box a reader has to read, and a phone is where it
  // is read. On a short viewport the box must still be whole and on
  // screen, and nothing — least of all the fixed bar — may be painted
  // over its title.
  await evalIn("document.getElementById('reader-prompt-fallback').close()");
  await S('Emulation.setDeviceMetricsOverride', {
    width: 412, height: 380, deviceScaleFactor: 1, mobile: true,
  });
  await new Promise((r) => setTimeout(r, 400));
  await evalIn(select);
  await waitFor("!document.getElementById('reader-prompt-copy').hidden",
    'the prompt button to come back on a short viewport');
  await evalIn("document.getElementById('reader-prompt-copy').click()");
  await waitFor("document.getElementById('reader-prompt-fallback')?.open",
    'the fallback dialog to open on a short viewport');
  // The bar fades rather than vanishing, so a reading taken the instant
  // the dialog opens is a reading of the transition.
  await new Promise((r) => setTimeout(r, 400));
  const fit = JSON.parse(await evalIn(`JSON.stringify((() => {
    const dialog = document.getElementById('reader-prompt-fallback');
    const title = document.getElementById('reader-prompt-fallback-title');
    const box = dialog.getBoundingClientRect();
    const head = title.getBoundingClientRect();
    const over = document.elementFromPoint(
      Math.round(head.left + head.width / 2), Math.round(head.top + head.height / 2));
    const bar = document.querySelector('.reader-bar');
    return {
      top: box.top, bottom: box.bottom, left: box.left, right: box.right,
      height: window.innerHeight, width: window.innerWidth,
      titleTop: head.top,
      overTitle: over ? (dialog.contains(over) ? 'dialog' : over.className || over.tagName) : 'nothing',
      barOpacity: bar ? getComputedStyle(bar).opacity : '',
      barEvents: bar ? getComputedStyle(bar).pointerEvents : '',
      hasOpen: document.body.matches(':has(dialog[open])'),
      chrome: document.body.dataset.readerChrome || '',
    };
  })())`));
  check('the fallback dialog fits the viewport it is read in',
    fit.top >= 0 && fit.bottom <= fit.height + 1 &&
      fit.left >= 0 && fit.right <= fit.width + 1,
    JSON.stringify(fit));
  check('nothing is painted over the dialog title',
    fit.overTitle === 'dialog', JSON.stringify(fit));
  check('the bar steps aside while the dialog is open',
    fit.barOpacity === '0' && fit.barEvents === 'none', JSON.stringify(fit));

  // The button inside the dialog is a fresh press in this document,
  // which is often exactly what the refused write was missing. When it
  // lands, the dialog has nothing left to say and goes.
  await evalIn('(() => { window.__refuse = false; window.__copied = null; return true; })()');
  await evalIn("document.getElementById('reader-prompt-fallback-copy').click()");
  await waitFor("!document.getElementById('reader-prompt-fallback').open",
    'the dialog to close once the prompt is copied');
  now = JSON.parse(await evalIn(state));
  check('the dialog copies the prompt when asked again',
    typeof now.copied === 'string' && now.copied.includes(selected.trim()),
    String(now.copied));
  await S('Emulation.clearDeviceMetricsOverride');
}

// nanGuard proves the position-jumps fix from the page's own side. The
// server now rejects a null progression whatever the client does, so a
// test that only inspected the op log would be vacuous: the observable
// thing is the *attempt*, so this wraps fetch and watches for the POST.
// internal/api/progression_test.go is what actually protects the log;
// this checks that the reader fails closed on a bad fraction without
// wedging its ability to save again: a bad fraction must not be posted
// as null, and it should prod the engine for a fresh layout rather than
// wait indefinitely for the reader to turn another page.
async function nanGuard(evalIn, check) {
  // Record every POST to /v1/ops the page attempts, installed before a
  // push can happen. api() reads the global `fetch` afresh on each call,
  // so reassigning it here is enough to see the reader's own requests.
  await evalIn(`(() => {
    window.__pushedOps = [];
    const orig = window.fetch;
    window.fetch = function (input, init) {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      const method = ((init && init.method) || (input && input.method) || 'GET').toUpperCase();
      if (method === 'POST' && url.indexOf('v1/ops') >= 0) {
        window.__pushedOps.push(String((init && init.body) || ''));
      }
      return orig.apply(this, arguments);
    };
    return true;
  })()`);

  // A synthetic relocate carrying just enough of the detail shape that
  // paint() and the push path touch — fraction, cfi, section, tocItem.
  const relocate = (frac) => `(() => {
    document.querySelector('readium-view').dispatchEvent(
      new CustomEvent('relocate', { detail: {
        fraction: ${frac},
        cfi: 'epubcfi(/6/8!/4/2/1:0)',
        section: { current: 1, total: 12 },
        tocItem: { label: 'Chowder' },
      } }));
    return true;
  })()`;
  const pushed = async () =>
    JSON.parse(await evalIn('JSON.stringify(window.__pushedOps)'));
  const finiteProgressions = (bodies) => bodies.map((body) => {
    try {
      return JSON.parse(body).ops[0].progression;
    } catch (e) {
      return null;
    }
  }).every((p) => typeof p === 'number' && Number.isFinite(p));
  // Comfortably past the 1.5s debounce in schedulePush().
  const settle = () => new Promise((r) => setTimeout(r, 2500));

  await evalIn('(() => { window.__pushedOps = []; return true; })()');
  // A layout correction should sync a page the reader actually reached,
  // not manufacture activity merely because a relocate was emitted.
  await evalIn("document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Shift' }))");
  await evalIn(relocate('NaN'));
  await settle();
  const afterNaN = await pushed();
  check('a NaN fraction is never pushed as null',
    finiteProgressions(afterNaN), JSON.stringify(afterNaN));
  check('a skipped NaN schedules a layout retry',
    afterNaN.length >= 1, JSON.stringify(afterNaN));

  await evalIn("document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Shift' }))");
  await evalIn(relocate('0.47'));
  await settle();
  const afterFinite = await pushed();
  check('a finite fraction still pushes after a skipped NaN',
    afterFinite.length >= 1, JSON.stringify(afterFinite));
  let prog = null;
  if (afterFinite.length) {
    try {
      prog = JSON.parse(afterFinite[afterFinite.length - 1]).ops[0].progression;
    } catch (e) { /* leaves prog null, the check below reports it */ }
  }
  check('the recovered push carries the finite progression', prog === 0.47, String(prog));
}

// sessionGuard proves that reading in the browser is counted (ADR-0030).
// The reader opens a sitting once a position is measured and closes it
// when the tab goes away, so the probe stands in for the tab: it skews
// performance.now to make minutes pass, turns a page, then says the
// document is hidden. The observable thing is the POST to /v1/sessions;
// the Go side then checks the row reached the store with the figures
// the page said.
async function sessionGuard(evalIn, check) {
  await evalIn(`(() => {
    window.__pushedSessions = [];
    const orig = window.fetch;
    window.fetch = function (input, init) {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      const method = ((init && init.method) || (input && input.method) || 'GET').toUpperCase();
      if (method === 'POST' && url.indexOf('v1/sessions') >= 0) {
        window.__pushedSessions.push(String((init && init.body) || ''));
      }
      return orig.apply(this, arguments);
    };
    // A clock the probe can wind forward, and a visibility the probe
    // can set: the page consults both through the usual names.
    const base = performance.now.bind(performance);
    window.__skew = 0;
    performance.now = () => base() + window.__skew;
    // Both clocks move together, as they would in a real sitting; the
    // server refuses idle past the wall-clock span, so winding only
    // the monotonic one would be refused as a lie.
    const RealDate = Date;
    window.Date = class extends RealDate {
      constructor(...args) {
        if (args.length) super(...args);
        else super(RealDate.now() + window.__skew);
      }
      static now() { return RealDate.now() + window.__skew; }
    };
    window.__hidden = false;
    Object.defineProperty(document, 'hidden', { configurable: true, get: () => window.__hidden });
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => window.__hidden ? 'hidden' : 'visible' });
    return true;
  })()`);

  const setHidden = (hidden) => evalIn(`(() => {
    window.__hidden = ${hidden};
    document.dispatchEvent(new Event('visibilitychange'));
    return true;
  })()`);
  const wind = (ms) => evalIn(`(() => { window.__skew += ${ms}; return true; })()`);
  const pushed = async () =>
    JSON.parse(await evalIn('JSON.stringify(window.__pushedSessions)')).flatMap((body) => {
      try { return JSON.parse(body).sessions; } catch (e) { return []; }
    });
  const settle = () => new Promise((r) => setTimeout(r, 1500));

  // The book opened with a real relocate, so a sitting is already open.
  // Four minutes of reading with a TOC tap in the middle, then the tab
  // is hidden. Past the three-minute cap without that tap, so a zero
  // here proves navigation input resets the gap; the relocate alone
  // must not, since the engine also relocates on a resize.
  await wind(2 * 60000);
  const tappedTOC = await evalIn(`(() => {
    const link = document.querySelector('#reader-toc-list a[data-href]');
    if (!link) return false;
    link.click();
    return true;
  })()`);
  check('the fixture has a TOC navigation tap', tappedTOC === true, String(tappedTOC));
  // Close in the same browser task so the TOC's asynchronous navigation
  // cannot replace the simulated final location before visibilitychange.
  await evalIn(`(() => {
    document.querySelector('readium-view').dispatchEvent(
      new CustomEvent('relocate', { detail: {
        fraction: 0.47,
        cfi: 'epubcfi(/6/8!/4/2/1:0)',
        section: { current: 1, total: 12 },
        tocItem: { label: 'Chowder' },
      } }));
    window.__skew += 2 * 60000;
    window.__hidden = true;
    document.dispatchEvent(new Event('visibilitychange'));
    return true;
  })()`);
  await settle();
  let got = await pushed();
  check('hiding the tab posts the sitting', got.length === 1, JSON.stringify(got));
  const first = got[0] || {};
  check('the sitting ends where the reader is', first.end_progression === 0.47, String(first.end_progression));
  check('the sitting began before it ended',
    typeof first.start_progression === 'number' && first.start_progression <= 0.47, String(first.start_progression));
  // Date has millisecond precision while performance.now retains fractions.
  check('a TOC tap resets the idle gap', first.idle_ms >= 0 && first.idle_ms <= 1, String(first.idle_ms));

  // Back, and away again at once: too short to be a sitting.
  await setHidden(false);
  await setHidden(true);
  await settle();
  got = await pushed();
  check('a glance is not a session', got.length === 1, JSON.stringify(got));

  // Back for a long stare at one page: the threshold is credited and
  // the rest is idle.
  await setHidden(false);
  await wind(10 * 60000);
  await setHidden(true);
  await settle();
  got = await pushed();
  check('a second sitting is a second session', got.length === 2, JSON.stringify(got));
  const second = got[1] || {};
  // Real milliseconds pass between the probe's steps, so within a second.
  check('time past the idle threshold is idle',
    Math.abs(second.idle_ms - 7 * 60000) < 1000, String(second.idle_ms));
  check('the two sittings have distinct ids',
    first.session_id && second.session_id && first.session_id !== second.session_id);
}
