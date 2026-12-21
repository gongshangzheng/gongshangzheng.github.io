/**
 * Footnote (.fn-ref / .footnotes / .fn-backref) tests
 * Run with: node tests/run.js
 */

const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const ROOT = path.join(__dirname, '..');
const css = fs.readFileSync(path.join(ROOT, 'assets/css/modules/article-struct.css'), 'utf8');
const js = fs.readFileSync(path.join(ROOT, 'assets/js/citation.js'), 'utf8');
const footnoteCss = css.slice(css.indexOf('Footnotes'), css.indexOf('Tags / Badges'));

class FakeEl {
  constructor(text = '') {
    this.textContent = text;
    this.attrs = {};
    this.listeners = {};
    this.children = [];
    this.style = {};
    this.hidden = false;
    this.id = '';
    this.classList = {
      _set: new Set(),
      add: (c) => this.classList._set.add(c),
      remove: (c) => this.classList._set.delete(c),
      contains: (c) => this.classList._set.has(c),
    };
    this.scrolled = null;
  }
  getAttribute(name) { return this.attrs[name] || ''; }
  setAttribute(name, value) { this.attrs[name] = value; }
  addEventListener(type, fn) { (this.listeners[type] ||= []).push(fn); }
  scrollIntoView(opts) { this.scrolled = opts; }
  getBoundingClientRect() { return { top: 0, left: 0, bottom: 10, right: 10, width: 10, height: 10 }; }
  querySelectorAll() { return []; }
  cloneNode() {
    const clone = new FakeEl(this.textContent);
    clone.querySelectorAll = (sel) => (sel === '.fn-backref' && this.textContent.includes('↩') ? [{ remove: () => { clone.textContent = '脚注正文'; } }] : []);
    return clone;
  }
  fire(type) {
    const event = { prevented: false, preventDefault() { this.prevented = true; } };
    (this.listeners[type] || []).forEach((fn) => fn(event));
    return event;
  }
}

function loadFootnotePage() {
  const fnLink = new FakeEl('[H1]');
  fnLink.attrs.href = '#fn-h1';
  const backrefTarget = new FakeEl('[H1]');
  backrefTarget.id = 'fnref-h1';
  const footnoteItem = new FakeEl('脚注正文 ↩');
  footnoteItem.id = 'fn-h1';
  const termRef = new FakeEl('?');
  termRef.attrs['data-term'] = 'term-h2b';
  const termItem = new FakeEl('H2b :: 静听回应');
  termItem.id = 'term-h2b';
  const backLink = new FakeEl('↩');
  backLink.attrs.href = '#fnref-h1';

  const byId = { 'fn-h1': footnoteItem, 'fnref-h1': backrefTarget, 'term-h2b': termItem };
  let popover = null;
  const replaced = [];

  const documentStub = {
    readyState: 'complete',
    body: { appendChild() {} },
    createElement() { popover = new FakeEl(); popover.hidden = true; return popover; },
    getElementById(id) { return id === 'cite-popover' ? popover : (byId[id] || null); },
    querySelectorAll(sel) {
      if (sel === 'cite') return [];
      if (sel.includes('fn-ref')) return [fnLink];
      if (sel.includes('fn-backref')) return [backLink];
      if (sel.includes('term-ref')) return [termRef];
      return [];
    },
    addEventListener() {},
  };
  const windowStub = {
    setTimeout, clearTimeout,
    scrollX: 0, scrollY: 0, innerWidth: 1280, innerHeight: 800,
  };
  const sandbox = {
    document: documentStub,
    window: windowStub,
    history: { replaceState: (...a) => replaced.push(a) },
    CSS: { escape: (s) => s },
    console,
  };
  vm.createContext(sandbox);
  new vm.Script(js).runInContext(sandbox);
  return { fnLink, termRef, backLink, footnoteItem, termItem, backrefTarget, getPopover: () => popover, replaced };
}

const tests = {
  'footnotes CSS: .fn-ref is superscript-sized and linked': () => {
    assert(footnoteCss.includes('.fn-ref {'));
    assert(footnoteCss.includes('vertical-align: super'));
    assert(footnoteCss.includes('.fn-ref a'));
    assert(footnoteCss.includes('var(--link-color)'));
  },

  'footnotes CSS: .term-ref shares footnote link styling and larger marker': () => {
    assert(footnoteCss.includes('.fn-ref a {'));
    assert(footnoteCss.includes('.fn-ref a.term-ref {'));
    assert(footnoteCss.includes('font-size: 1.18em'));
  },

  'footnotes CSS: .footnotes region has divider, scroll margin, highlight transition': () => {
    assert(footnoteCss.includes('.footnotes {'));
    assert(footnoteCss.includes('border-top: 1px solid var(--border-color)'));
    assert(footnoteCss.includes('scroll-margin-top: 96px'));
    assert(footnoteCss.includes('transition: background-color 0.35s ease, box-shadow 0.35s ease'));
    assert(footnoteCss.includes('.fn-highlight'));
  },

  'footnotes CSS: .fn-backref styled and no hardcoded hex colors': () => {
    assert(footnoteCss.includes('.fn-backref'));
    assert(!/#[0-9a-fA-F]{3,8}\b/.test(footnoteCss), 'footnote CSS must use theme variables only');
  },

  'footnotes delivery: article-struct is always-loaded and citation.js is in the runtime bundle': () => {
    const manifest = JSON.parse(fs.readFileSync(path.join(ROOT, 'assets/css/css-manifest.json'), 'utf8'));
    assert(manifest.always.includes('article-struct'));
    const build = fs.readFileSync(path.join(ROOT, 'build.js'), 'utf8');
    assert(build.includes("'citation.js'"));
    assert.doesNotThrow(() => new vm.Script(js), 'citation.js must parse');
  },

  'footnotes JS: hover previews the footnote text without the missing-link notice': () => {
    const page = loadFootnotePage();
    page.fnLink.fire('mouseenter');
    const pop = page.getPopover();
    assert(pop && pop.hidden === false, 'popover should be shown');
    assert(pop.innerHTML.includes('脚注正文'));
    assert(pop.innerHTML.includes('[H1]'));
    assert(!pop.innerHTML.includes('未找到原始链接'));
    assert(!pop.innerHTML.includes('↩'), 'preview must strip the backref glyph');
  },

  'footnotes JS: clicking .fn-ref smooth-scrolls, highlights 1.8s, and prevents default navigation': () => {
    const page = loadFootnotePage();
    const event = page.fnLink.fire('click');
    assert.equal(event.prevented, true, 'must intercept so <base href="/"> cannot navigate home');
    assert.deepEqual(page.footnoteItem.scrolled, { behavior: 'smooth', block: 'start' });
    assert(page.footnoteItem.classList.contains('fn-highlight'));
    assert.deepEqual(page.replaced, [[null, '', '#fn-h1']]);
  },

  'footnotes JS: clicking .fn-backref returns to the in-text reference and highlights it': () => {
    const page = loadFootnotePage();
    const event = page.backLink.fire('click');
    assert.equal(event.prevented, true);
    assert(page.backrefTarget.scrolled && page.backrefTarget.scrolled.behavior === 'smooth');
    assert(page.backrefTarget.classList.contains('fn-highlight'));
    assert.deepEqual(page.replaced, [[null, '', '#fnref-h1']]);
  },

  'terms JS: hover previews the term definition and click does not navigate': () => {
    const page = loadFootnotePage();
    page.termRef.fire('mouseenter');
    const pop = page.getPopover();
    assert(pop && pop.hidden === false, 'popover should be shown');
    assert(pop.innerHTML.includes('H2b :: 静听回应'));
    const event = page.termRef.fire('click');
    assert.equal(event.prevented, true);
    assert.equal(page.termItem.scrolled, null, 'term reference must not jump');
  },
};

module.exports = { tests, name: 'footnotes' };
