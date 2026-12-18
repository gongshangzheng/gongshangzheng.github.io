const fs = require('fs');
const path = require('path');
const vm = require('vm');
const assert = require('assert');

const ROOT = path.resolve(__dirname, '..');
const THEME_JS = fs.readFileSync(path.join(ROOT, 'assets/js/runtime/theme.js'), 'utf8');

function syncThenable(value) {
  return {
    then(onFulfilled) {
      const next = onFulfilled ? onFulfilled(value) : value;
      return next && typeof next.then === 'function' ? next : syncThenable(next);
    },
    catch() {
      return syncThenable(value);
    },
  };
}

function makeClassList(initial = []) {
  const set = new Set(initial);
  return {
    add: (c) => set.add(c),
    remove: (c) => set.delete(c),
    contains: (c) => set.has(c),
    toggle: (c) => (set.has(c) ? (set.delete(c), false) : (set.add(c), true)),
  };
}

function makeImg(src) {
  const attrs = { src };
  return {
    src,
    getAttribute(k) { return Object.prototype.hasOwnProperty.call(attrs, k) ? attrs[k] : null; },
    setAttribute(k, v) { attrs[k] = String(v); if (k === 'src') this.src = String(v); },
  };
}

function runThemeSandbox({ initialDark, imgs, fetchMap }) {
  const blobs = [];
  const html = { classList: makeClassList(initialDark ? ['dark'] : []) };
  const listeners = {};
  const toggleBtn = {
    addEventListener(ev, fn) { listeners[ev] = fn; },
    click() { if (listeners.click) listeners.click(); },
  };
  const storage = {};
  const sandbox = {
    document: {
      documentElement: html,
      readyState: 'complete',
      getElementById(id) { return id === 'theme-toggle' ? toggleBtn : null; },
      querySelectorAll(sel) { return sel === 'img' ? imgs : []; },
      addEventListener() {},
    },
    window: {
      matchMedia: () => ({ matches: false }),
      addEventListener() {},
      pageYOffset: 0,
    },
    localStorage: {
      getItem: (k) => (Object.prototype.hasOwnProperty.call(storage, k) ? storage[k] : null),
      setItem: (k, v) => { storage[k] = String(v); },
    },
    fetch: (url) => syncThenable(
      Object.prototype.hasOwnProperty.call(fetchMap, url)
        ? { ok: true, text: () => syncThenable(fetchMap[url]) }
        : { ok: false, text: () => syncThenable('') }
    ),
    Blob: class FakeBlob {
      constructor(parts, opts) { this.text = parts.join(''); this.type = opts && opts.type; }
    },
    URL: {
      createObjectURL(blob) {
        const id = 'blob:svg-' + blobs.length;
        blobs.push({ id, text: blob.text, type: blob.type });
        return id;
      },
    },
  };
  vm.runInNewContext(THEME_JS, sandbox);
  return { html, toggleBtn, blobs };
}

const tests = {
  'svg-theme: light/dark toggle switches Draw.io SVG color-scheme and caches blobs': () => {
    const drawioImg = makeImg('reports/demo/assets/arch.drawio.svg');
    const staticImg = makeImg('media/images/plot.svg');
    const pngImg = makeImg('media/images/photo.webp');
    const { toggleBtn, blobs } = runThemeSandbox({
      initialDark: false,
      imgs: [drawioImg, staticImg, pngImg],
      fetchMap: {
        'reports/demo/assets/arch.drawio.svg': '<svg style="color-scheme: light dark;"><rect style="fill: light-dark(#fff, #121212);"/></svg>',
        'media/images/plot.svg': '<svg><rect fill="#ffffff"/></svg>',
      },
    });

    assert.strictEqual(blobs.length, 1);
    assert.ok(blobs[0].text.includes('color-scheme: light;'));
    assert.strictEqual(drawioImg.src, 'blob:svg-0');
    assert.strictEqual(staticImg.src, 'media/images/plot.svg');
    assert.strictEqual(pngImg.src, 'media/images/photo.webp');

    toggleBtn.click();
    assert.strictEqual(blobs.length, 2);
    assert.ok(blobs[1].text.includes('color-scheme: dark;'));
    assert.strictEqual(drawioImg.src, 'blob:svg-1');

    toggleBtn.click();
    assert.strictEqual(blobs.length, 2, 'cached light blob should be reused');
    assert.strictEqual(drawioImg.src, 'blob:svg-0');
  },
};

module.exports = { tests, name: 'svg-theme' };
