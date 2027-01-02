// Throwaway harness: drives real Chromium over CDP to prove the library
// page's refresh actually redraws the shelf. Not part of the committed
// suite; the Go test next door starts it.
//
// This exists because a refresh that quietly does the wrong thing looks
// exactly like one that works. Asking the server for this page over
// htmx returns a fragment of the card list rather than the page around
// it, and swapping that into the page removes the shelf. Nothing short
// of a browser notices.
import { spawn } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const chrome = process.env.SMOKE_CHROME;
const url = process.env.SMOKE_URL;
const cookie = process.env.SMOKE_COOKIE;
const host = process.env.SMOKE_HOST;
const title = process.env.SMOKE_TITLE || '';

const profile = mkdtempSync(join(tmpdir(), 'smoke-'));
const proc = spawn(chrome, [
  '--headless=new', '--disable-gpu', '--no-sandbox',
  '--window-size=800,600',
  '--remote-debugging-port=0', `--user-data-dir=${profile}`,
  'about:blank',
], { stdio: ['ignore', 'ignore', 'pipe'] });
process.on('exit', () => proc.kill());
process.on('SIGTERM', () => process.exit(1));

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
ws.addEventListener('message', (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) {
    const { res, rej } = pending.get(msg.id);
    pending.delete(msg.id);
    msg.error ? rej(new Error(JSON.stringify(msg.error))) : res(msg.result);
    return;
  }
  if (msg.method === 'Log.entryAdded' && msg.params.entry.level === 'error') {
    if (!/favicon/.test(msg.params.entry.url || '')) {
      consoleErrors.push(msg.params.entry.text + ' @ ' + (msg.params.entry.url || ''));
    }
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
await S('Network.setCookie', { name, value, domain: host.split(':')[0], path: '/' });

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

const check = (ok, what) => { if (!ok) throw new Error(what); };

await S('Page.navigate', { url });
await waitFor(`!!document.querySelector('#content .page')`, 'the shelf to arrive');

// The button is served hidden and revealed by the module. If it is
// still hidden, the module did not run and nothing below means
// anything.
await waitFor(`(() => {
  const button = document.querySelector('[data-refresh]');
  return !!button && !button.hidden;
})()`, 'the refresh button to be revealed');

check(await evalIn(`document.body.innerText.includes(${JSON.stringify(title)})`),
  'the shelf did not list the seeded book before refreshing');

// Where the shelf actually settled, which is not the URL navigated to:
// /ui/ redirects to the library. A refresh must not move off it.
const settled = await evalIn(`location.href`);

// Mark the page that is on screen now, so the swap can be told apart
// from nothing having happened at all.
await evalIn(`document.querySelector('#content .page').dataset.before = 'yes'`);
await evalIn(`document.querySelector('[data-refresh]').click()`);

await waitFor(`document.getElementById('pull-indicator')?.textContent === 'Refreshed.'`,
  'the refresh to report success');

const page = await evalIn(`(() => {
  const region = document.querySelector('#content .page');
  return {
    present: !!region,
    swapped: !!region && region.dataset.before !== 'yes',
    lists: document.body.innerText.includes(${JSON.stringify(title)}),
    cards: document.querySelectorAll('.bookcard').length,
    // A fragment answer would bring the card list without the page
    // around it, which is exactly the failure this test exists for.
    heading: !!document.querySelector('.libraryhead h1'),
    button: !!document.querySelector('[data-refresh]:not([hidden])'),
  };
})()`);

check(page.present, 'the refresh removed the shelf');
check(page.swapped, 'the refresh did not redraw anything');
check(page.lists, 'the redrawn shelf does not list the book');
check(page.cards > 0, 'the redrawn shelf has no cards');
check(await evalIn(`(() => {
  const details = document.querySelector('.bookcard .title').href;
  return document.querySelector('.bookcard .art a').href === details + '/read' &&
    document.querySelector('.resume .title').href === details &&
    document.querySelector('.resume .art').href === details + '/read';
})()`), 'grid and resume covers should open the reader and titles should open details');
check(page.heading, 'the redrawn shelf is a bare fragment, not the page');
check(page.button, 'the refresh button did not survive its own refresh');
const landed = await evalIn(`location.href`);
check(landed === settled,
  'the refresh navigated away instead of redrawing in place: ' + landed);

if (consoleErrors.length) {
  throw new Error('console errors: ' + consoleErrors.join(' | '));
}

console.log('library refresh ok: ' + page.cards + ' card(s) redrawn');

const point = await evalIn(`(() => {
  const box = document.getElementById('folder-pick').getBoundingClientRect();
  return { x: box.left + box.width / 2, y: box.top + box.height / 2 };
})()`);
await S('Input.dispatchMouseEvent', { type: 'mouseMoved', ...point });
await waitFor(`document.querySelector('[role="tooltip"]:popover-open')?.textContent.includes('folder')`,
  'hover help on the refreshed folder picker');
await S('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Escape' });
await S('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Escape' });
check(await evalIn(`!document.querySelector('[role="tooltip"]:popover-open')`), 'Escape should dismiss help');

// Desktop uses the same filter and settings controls as the phone.
check(await evalIn(`document.querySelector('[popovertarget="shelf-filters"]').offsetHeight > 0 &&
  !document.querySelector('#shelf-filters').offsetHeight &&
  !document.querySelector('#shelf-options').offsetHeight`),
  'desktop should show compact controls after refresh');
await evalIn(`document.querySelector('[popovertarget="shelf-filters"]').click()`);
check(await evalIn(`!!document.querySelector('#shelf-filters:popover-open a[href$="filter=transcribed"]') &&
  !!document.querySelector('#shelf-filters:popover-open [aria-current]')`),
  'desktop filter should show Transcribed and mark the active choice');
check(await evalIn(`document.querySelector('#shelf-filters').getBoundingClientRect().bottom <= innerHeight`),
  'the desktop filter menu should fit or scroll within the viewport');
await evalIn(`document.querySelector('[popovertarget="shelf-options"]').click()`);
check(await evalIn(`!!document.querySelector('#shelf-options:popover-open #group-series-toggle')`),
  'desktop Sort & view should contain the series preference');
await evalIn(`document.querySelector('[popovertarget="shelf-browse"]').click()`);
check(await evalIn(`document.querySelectorAll('#shelf-browse:popover-open a').length === 3`),
  'desktop Browse should show all three destinations');
await evalIn(`document.querySelector('#shelf-browse').hidePopover()`);

// Wide tables can scroll within the shelf or the expanded file section.
// If they widen the document, mobile browsers zoom out the entire page.
await S('Emulation.setTouchEmulationEnabled', { enabled: true });
await S('Emulation.setDeviceMetricsOverride', {
  width: 320, height: 800, deviceScaleFactor: 1, mobile: true,
});
await waitFor(`!!document.querySelector('.shelfbar .searchform')`, 'mobile shelf controls');
const checkWidth = async (view) => {
  const width = await evalIn('document.documentElement.scrollWidth');
  check(width <= 320, view + ' widened a 320px page to ' + width + 'px');
};
await checkWidth('Library grid');
check(await evalIn(`document.querySelector('.bookcard .bookmenu summary').offsetWidth >= 44 &&
  document.querySelector('.bookcard .bookmenu summary').offsetHeight >= 44`),
  'the book menu should keep a full touch target');
check(await evalIn(`document.querySelector('.libraryhead h1').offsetHeight <= 44 &&
  document.querySelector('.resume').getBoundingClientRect().bottom <=
    document.querySelector('.searchform').getBoundingClientRect().top &&
  document.querySelector('.bookcard').getBoundingClientRect().top < innerHeight`),
  'mobile library should keep its heading on one line and show covers below resume and search');
await evalIn(`document.querySelector('[popovertarget="resume-links"]').click()`);
check(await evalIn(`document.querySelector('#resume-links a[href$="#listen"]').offsetHeight >= 44`),
  'Listen should open from the resume card with a touch target');
await evalIn(`document.querySelector('#resume-links').hidePopover();
  document.querySelector('[data-refresh]').focus();
  document.querySelector('[data-refresh]').dataset.before = 'yes';
  document.querySelector('[data-refresh]').click()`);
await waitFor(`!!document.querySelector('.shelfbar .searchform') &&
  document.activeElement.matches('[data-refresh]:not([data-before])')`,
  'the mobile toolbar to survive refresh with focus on the new refresh button');
check(await evalIn(`document.querySelector('main').getBoundingClientRect().top <= 56 &&
  document.querySelector('.section-toggle').offsetHeight >= 44`),
  'mobile navigation should fit in one row with a visible Menu button');
await evalIn(`document.querySelector('.section-toggle').click()`);
check(await evalIn(`document.querySelector('.rail [aria-current="page"]').offsetHeight >= 44`),
  'Menu should reveal the current section with a touch target');
check(await evalIn(`document.querySelectorAll('.rail .browselinks a').length === 3 &&
  document.querySelector('.rail .logout button').offsetHeight >= 44`),
  'Menu should include browsing links and logout after refresh');
await checkWidth('Open navigation');
await S('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 });
await S('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 });
check(await evalIn(`!document.querySelector('.rail').offsetHeight`),
  'Escape should dismiss the navigation');
await evalIn(`document.querySelector('[popovertarget="shelf-filters"]').click()`);
check(await evalIn(`document.querySelector('#shelf-filters [aria-current]').offsetHeight >= 44`),
  'the active filter should be available in the shelf picker');
await evalIn(`document.querySelector('[popovertarget="shelf-options"]').click()`);
check(await evalIn(`document.querySelector('#sort-pick').offsetHeight >= 44 &&
  document.querySelector('.groupseries').offsetHeight >= 44 &&
  document.querySelector('.viewtoggle button[value="list"]').offsetHeight >= 44`),
  'Sort & view should expose sorting, grouping and view selection');
await evalIn(`document.querySelector('.viewtoggle button[value="list"]').click()`);
await waitFor(`document.querySelector('.libraryshelf table') && document.readyState === 'complete'`,
  'the library list');
await checkWidth('Library list');
check(await evalIn(`document.querySelector('.libraryshelf .cover-thumb').closest('a').href ===
  document.querySelector('.libraryshelf td:nth-child(2) a').href + '/read'`),
  'the list cover should open the reader');
await evalIn(`document.querySelector('.libraryshelf td:nth-child(2) a').click()`);
await waitFor(`document.querySelector('.series-edit') && document.readyState === 'complete'`,
  'book details');
await checkWidth('Book details');
await evalIn(`document.querySelector('.book-information').open = true`);
await checkWidth('Expanded book details');

const click = selector => evalIn(`document.querySelector('${selector}').click()`);
const edit = async () => {
  await click('.series-edit');
  await waitFor(`document.activeElement.matches('.assignrow input[name=name]')`, 'series name focus');
};
const saved = async () => {
  await waitFor(`!document.querySelector('#series-assign-form') &&
    document.activeElement.matches('.series-edit')`, 'series editor to close');
  check(await evalIn(`document.querySelector('.book-information').open`),
    'editing a series should leave other sections open');
};
const save = () => click('#series-assign-form [type=submit]');
await edit();
await checkWidth('Series editor');
await evalIn(`document.querySelector('.assignrow input').value = 'First series'`);
await click('.series-add');
await evalIn(`document.activeElement.value = 'Another series';
  document.querySelector('.assignrow:last-of-type [name=position]').value = 'invalid'`);
await save();
await waitFor(`document.activeElement.matches('[aria-invalid=true]')`, 'invalid number focus');
check(await evalIn(`document.querySelectorAll('.assignrow [name=name]')[1].value === 'Another series'`),
  'validation should preserve the draft');
await evalIn(`document.activeElement.value = '1.5'`);
await save();
await saved();
check(await evalIn(`document.querySelectorAll('#book-series a[href*="entities/series/"]').length === 2 &&
  document.querySelector('#book-series').textContent.includes('Another series #1.5')`),
  'saving should immediately show both linked series and the corrected number');
await checkWidth('Series links');
await edit();
await click('.series-browse');
check(await evalIn(`document.querySelectorAll('#series-choices [role=option]:not([hidden])').length === 2`),
  'the picker should offer existing series without typing');
await checkWidth('Open series picker');
await click('#series-choices [role=option]:nth-child(2)');
check(await evalIn(`document.activeElement.value === 'First series' && document.querySelector('#series-choices').hidden`),
  'choosing a series should fill the focused field and close the list');
await click('.series-cancel');
await saved();

await S('Emulation.setDeviceMetricsOverride', {
  width: 1280, height: 900, deviceScaleFactor: 1, mobile: false,
});
await edit();
await click('.series-remove');
await click('.series-add');
await evalIn(`document.activeElement.value = 'Anoth';
  document.activeElement.dispatchEvent(new Event('input', { bubbles: true }))`);
await S('Input.dispatchKeyEvent', { type: 'keyDown', key: 'ArrowDown', code: 'ArrowDown', windowsVirtualKeyCode: 40 });
await S('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13 });
check(await evalIn(`document.activeElement.value === 'Another series' &&
  document.querySelector('.assignrow input').value === 'First series'`),
  'keyboard selection should update only the added row');
await click('.series-cancel');
await saved();
await edit();
check(await evalIn(`document.querySelectorAll('.assignrow').length === 2 &&
    document.querySelector('.assignrow input').value === 'Another series'`),
  'cancel should discard the removal');
await click('.series-remove');
await click('.series-remove');
await save();
await saved();
check(await evalIn(`document.querySelector('.series-edit').textContent.includes('Add to series')`),
  'removing the final series should offer to add one');
await edit();
await click('#series-reset-form button');
await saved();
await edit();
check(await evalIn(`!document.querySelector('#series-reset-form')`),
  'restoring defaults should leave no override');

// "Add to" menu: switch from open series editor to inline collection editor via htmx.
const openAddTo = async (target) => {
  await click('.book-add-menu summary');
  await waitFor(`document.querySelector('.book-add-menu').open`, 'Add to menu to open');
  await click(`.book-add-menu a[hx-target="${target}"]`);
};
await openAddTo('#collection-assign');
await waitFor(`document.querySelector('#collection-assign-form') &&
  !document.querySelector('#series-assign-form') &&
  !document.querySelector('.book-add-menu').open`,
  'Add to -> Collection should open collection editor, close series editor and menu');
check(await evalIn(`document.documentElement.scrollWidth <= innerWidth`),
  'open collection editor should not cause horizontal overflow');
await click('#collection-assign-form input[name="new"]');
await S('Input.insertText', { text: 'Sci-Fi' });
await click('#collection-assign-form [type=submit]');
await waitFor(`!document.querySelector('#collection-assign-form') &&
  document.querySelector('#book-collections')?.textContent.includes('Sci-Fi')`,
  'saving collection should close editor and update #book-collections in place');
await openAddTo('#collection-assign');
await waitFor(`document.querySelector('#collection-assign-form input[value="Sci-Fi"]:checked')`,
  'reopening collection editor should show Sci-Fi checked');
await S('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 });
await waitFor(`!document.querySelector('#collection-assign-form') &&
  document.activeElement.matches('.book-add-menu summary')`,
  'Escape should close collection editor and return focus to Add to');
await openAddTo('#series-assign');
await waitFor(`document.querySelector('#series-assign-form') &&
  !document.querySelector('.book-add-menu').open`,
  'Add to -> Series should open inline series editor');
process.exit(0);
