import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  buildHeadingTOC,
  countTOCEntries,
  headingEntries,
  headingFallbackNeeded,
  loadSectionHeadings,
  nestHeadingEntries,
  preferredTOC,
  tocTargets,
} from '../static/reader-toc-headings.js';

class FakeElement {
  constructor(localName, { text = '', attrs = {}, parent = null, headings = [] } = {}) {
    this.localName = localName;
    this.textContent = text;
    this.attrs = attrs;
    this.parentElement = parent;
    this.previousElementSibling = null;
    this.headings = headings;
  }
  getAttribute(name) { return Object.hasOwn(this.attrs, name) ? this.attrs[name] : null; }
  hasAttribute(name) { return Object.hasOwn(this.attrs, name); }
  querySelector(selector) { return selector === 'h1, h2, h3, h4, h5, h6' ? this.headings[0] ?? null : null; }
}

const doc = headings => ({ querySelectorAll: () => headings });
const sections = count => Array.from({ length: count }, (_, i) => ({ id: `PL${i}.xhtml` }));
const entriesFor = (headings, href) => headingEntries(headings, href);

test('a TOC naming fewer than a tenth of the spine is too small', () => {
  const spine = sections(20);
  assert.equal(headingFallbackNeeded([{ label: 'One', href: 'PL1.xhtml' }], spine), true);
  assert.equal(headingFallbackNeeded([{ label: 'One', href: 'PL1.xhtml' }, { label: 'Two', href: 'PL2.xhtml' }], spine), false);
  assert.equal(headingFallbackNeeded([], spine), true);
  assert.equal(headingFallbackNeeded([{ label: 'One', href: 'PL1.xhtml' }], sections(7)), false);
});

test('detection strips fragments, resolves against the package, and counts documents once', () => {
  const spine = Array.from({ length: 30 }, (_, i) => ({ id: `OPS/PL${i}.xhtml` }));
  const toc = [
    { label: 'A', href: 'OPS/PL1.xhtml#start', subitems: [{ label: 'A1', href: 'OPS/PL1.xhtml#more' }] },
    { label: 'B', href: 'PL2.xhtml' },
    { label: 'Missing', href: 'nowhere.xhtml' },
  ];
  const targets = tocTargets(toc, spine, 'OPS/package.opf');
  assert.deepEqual([...targets].sort(), [1, 2]);
  assert.equal(headingFallbackNeeded(toc, spine, 'OPS/package.opf'), true);
});

test('headings nest by relative level', () => {
  const toc = nestHeadingEntries([
    { level: 1, label: 'Part one', href: 'a.xhtml' },
    { level: 2, label: 'Chapter one', href: 'b.xhtml' },
    { level: 3, label: 'Section', href: 'b.xhtml#s' },
    { level: 2, label: 'Chapter two', href: 'c.xhtml' },
    { level: 1, label: 'Part two', href: 'd.xhtml' },
    { level: 3, label: 'Deep', href: 'd.xhtml#deep' },
  ]);
  assert.deepEqual(toc.map(item => item.label), ['Part one', 'Part two']);
  assert.deepEqual(toc[0].subitems.map(item => item.label), ['Chapter one', 'Chapter two']);
  assert.deepEqual(toc[0].subitems[0].subitems.map(item => item.label), ['Section']);
  assert.deepEqual(toc[1].subitems.map(item => item.label), ['Deep']);
});

test('the heading itself is targeted by its own id', () => {
  const body = new FakeElement('body');
  const own = new FakeElement('h3', { text: 'Section', attrs: { id: 'own' }, parent: body });
  assert.deepEqual(headingEntries([own], 'PL4.xhtml'), [
    { level: 3, label: 'Section', href: 'PL4.xhtml#own' },
  ]);
});

test('a name-only anchor is not a target, because a reader cannot reach it', () => {
  const body = new FakeElement('body');
  const named = new FakeElement('a', { attrs: { name: 'chapter-one' }, parent: body });
  const heading = new FakeElement('h2', { text: 'Chapter one', parent: body });
  heading.previousElementSibling = named;
  assert.deepEqual(headingEntries([heading], 'PL4.xhtml'), [
    { level: 2, label: 'Chapter one', href: 'PL4.xhtml' },
  ]);
});

test('an anchored element immediately above the heading names it', () => {
  const body = new FakeElement('body');
  const part = new FakeElement('section', { attrs: { id: 'part' }, parent: body });
  const spacer = new FakeElement('p', { parent: part });
  const anchor = new FakeElement('a', { attrs: { id: 'chapter-two' }, parent: part });
  const heading = new FakeElement('h2', { text: 'Chapter two', parent: part });
  anchor.previousElementSibling = spacer;
  heading.previousElementSibling = anchor;
  part.headings = [heading];
  assert.deepEqual(headingEntries([heading], 'PL4.xhtml'), [
    { level: 2, label: 'Chapter two', href: 'PL4.xhtml#chapter-two' },
  ]);
});

test('a later unanchored heading does not reuse an earlier anchor', () => {
  const body = new FakeElement('body');
  const anchor = new FakeElement('a', { attrs: { id: 'chapter-one' }, parent: body });
  const first = new FakeElement('h2', { text: 'Chapter one', parent: body });
  const text = new FakeElement('p', { parent: body });
  const second = new FakeElement('h2', { text: 'Chapter two', parent: body });
  first.previousElementSibling = anchor;
  second.previousElementSibling = text;
  assert.deepEqual(headingEntries([first, second], 'PL4.xhtml'), [
    { level: 2, label: 'Chapter one', href: 'PL4.xhtml#chapter-one' },
    { level: 2, label: 'Chapter two', href: 'PL4.xhtml' },
  ]);
});

test('a heading that opens an identified ancestor inherits its id', () => {
  const body = new FakeElement('body');
  const outer = new FakeElement('section', { attrs: { id: 'outer' }, parent: body });
  const heading = new FakeElement('h2', { text: 'Inherited', parent: outer });
  outer.headings = [heading];
  assert.equal(headingEntries([heading], 'PL5.xhtml')[0].href, 'PL5.xhtml#outer');
});

test('a heading inside an identified ancestor but not opening it inherits nothing', () => {
  const body = new FakeElement('body');
  const outer = new FakeElement('section', { attrs: { id: 'outer' }, parent: body });
  const earlier = new FakeElement('h2', { text: 'Earlier', parent: outer });
  const later = new FakeElement('h2', { text: 'Later', parent: outer });
  outer.headings = [earlier, later];
  assert.equal(headingEntries([later], 'PL5.xhtml')[0].href, 'PL5.xhtml');
});

test('hidden and empty headings are skipped', () => {
  const body = new FakeElement('body');
  const displayNone = new FakeElement('h2', { text: 'Gone', attrs: { style: 'display: none' }, parent: body });
  const hiddenAttr = new FakeElement('h2', { text: 'Hidden', attrs: { hidden: '' }, parent: body });
  const empty = new FakeElement('h2', { text: '   ', parent: body });
  const sigil = new FakeElement('h2', { text: 'Chapitre 1', attrs: { class: 'sigil_not_in_toc' }, parent: body });
  assert.deepEqual(headingEntries([displayNone, hiddenAttr, empty, sigil], 'PL2.xhtml'), [
    { level: 2, label: 'Chapitre 1', href: 'PL2.xhtml' },
  ]);
});

test('a hidden ancestor hides the headings inside it', () => {
  const outer = new FakeElement('section', { attrs: { style: 'display:none' } });
  const heading = new FakeElement('h2', { text: 'Inside', parent: outer });
  assert.deepEqual(headingEntries([heading], 'PL2.xhtml'), []);
});

test('the built TOC walks the spine in order and keeps fragments', () => {
  const spine = [{ id: 'OPS/one.xhtml' }, { id: 'OPS/two.xhtml' }, { id: 'OPS/three.xhtml' }];
  const entries = [
    entriesFor([new FakeElement('h1', { text: 'Part one' })], 'OPS/one.xhtml'),
    entriesFor([new FakeElement('h2', { text: 'Chapter', attrs: { id: 'ch' } })], 'OPS/two.xhtml'),
    null,
  ];
  const toc = buildHeadingTOC(spine, entries);
  assert.deepEqual(toc, [{
    label: 'Part one', href: 'OPS/one.xhtml', subitems: [
      { label: 'Chapter', href: 'OPS/two.xhtml#ch', subitems: [] },
    ],
  }]);
  assert.equal(countTOCEntries(toc), 2);
});

test('a fallback no larger than the original TOC keeps the original', () => {
  const spine = sections(20);
  const original = [{ label: 'Prologue', href: 'PL1.xhtml' }];
  const thin = [entriesFor([new FakeElement('h2', { text: 'Only one' })], 'PL1.xhtml')];
  assert.equal(preferredTOC(original, spine, thin), original);
  const rich = [
    entriesFor([new FakeElement('h2', { text: 'One' })], 'PL0.xhtml'),
    entriesFor([new FakeElement('h2', { text: 'Two' })], 'PL1.xhtml'),
  ];
  assert.equal(countTOCEntries(preferredTOC(original, spine, rich)), 2);
  assert.equal(preferredTOC(original, sections(3), rich), original);
});

test('section headings load once and keep no documents alive', async () => {
  const requested = [];
  const sectionList = [{ id: 'one.xhtml' }, { id: 'cover.png' }, { id: 'two.xhtml' }, { id: 'broken.xhtml' }];
  const resources = {
    entries: new Map([
      ['one.xhtml', { type: 'application/xhtml+xml' }],
      ['cover.png', { type: 'image/png' }],
      ['two.xhtml', { type: 'application/xhtml+xml' }],
      ['broken.xhtml', { type: 'application/xhtml+xml' }],
    ]),
    async document(href) {
      requested.push(href);
      if (href === 'broken.xhtml') throw new Error('gone');
      return doc([new FakeElement('h2', { text: href, attrs: { id: href } })]);
    },
  };
  const entries = await loadSectionHeadings(resources, sectionList, 2);
  assert.deepEqual(requested, ['one.xhtml', 'two.xhtml', 'broken.xhtml']);
  assert.deepEqual(entries[0], [{ level: 2, label: 'one.xhtml', href: 'one.xhtml#one.xhtml' }]);
  assert.equal(entries[1], null);
  assert.ok(entries[2]);
  assert.equal(entries[3], null);
});
