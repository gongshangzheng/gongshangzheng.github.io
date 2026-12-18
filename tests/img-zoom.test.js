#!/usr/bin/env node
'use strict';

const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

function fakeEl(tag) {
  const el = {
    tagName: tag.toUpperCase(),
    children: [],
    listeners: {},
    hidden: false,
    style: {},
    className: '',
    textContent: '',
    appendChild(child) {
      el.children.push(child);
      return child;
    },
    addEventListener(type, fn) {
      (el.listeners[type] = el.listeners[type] || []).push(fn);
    },
    setAttribute(name, value) {
      el[name] = value;
    },
    getAttribute(name) {
      return el[name] === undefined ? null : el[name];
    },
    querySelector(sel) {
      return el.children.find((c) => c.tagName === sel.toUpperCase()) || null;
    },
    focus() {
      el.focused = true;
    },
    trigger(type, event) {
      (el.listeners[type] || []).forEach((fn) => fn(event));
    },
  };
  return el;
}

function fakeImg({ alt = '示意图', inLink = false } = {}) {
  const img = fakeEl('img');
  const classes = [];
  img.alt = alt;
  img.src = 'media/x/figure.webp';
  img.currentSrc = 'media/x/figure.w1600.webp';
  img.classList = {
    add(cls) { classes.push(cls); },
    contains(cls) { return classes.includes(cls); },
  };
  img.closest = (sel) => (sel === 'a' && inLink ? fakeEl('a') : null);
  return img;
}

function runRuntime(imgs) {
  const src = fs.readFileSync(path.join(__dirname, '..', 'assets', 'js', 'runtime', 'img-zoom.js'), 'utf8');
  const body = fakeEl('body');
  const rootClasses = [];
  const documentListeners = {};
  const document = {
    readyState: 'complete',
    body,
    documentElement: {
      classList: {
        add(cls) { if (!rootClasses.includes(cls)) rootClasses.push(cls); },
        remove(cls) {
          const i = rootClasses.indexOf(cls);
          if (i >= 0) rootClasses.splice(i, 1);
        },
      },
    },
    querySelectorAll: (sel) => (sel === '.main-content img, .wrap img' ? imgs : []),
    createElement: fakeEl,
    addEventListener(type, fn) {
      (documentListeners[type] = documentListeners[type] || []).push(fn);
    },
    pressKey(key) {
      (documentListeners.keydown || []).forEach((fn) => fn({ key }));
    },
  };
  vm.runInNewContext(src, { document, console }, { timeout: 5000 });
  return { body, document, rootClasses };
}

module.exports = {
  'img-zoom: click opens a full-size overlay and Escape restores the page'() {
    const linked = fakeImg({ inLink: true });
    const plain = fakeImg({ alt: '注意力机制结构图' });
    const { body, document, rootClasses } = runRuntime([linked, plain]);

    assert(plain.classList.contains('is-zoomable'), 'article image is marked zoomable');
    assert.equal(plain.role, 'button', 'zoomable image exposes button role');
    assert.equal(plain.tabindex, '0', 'zoomable image is keyboard reachable');
    assert.equal(plain['aria-label'], '放大：注意力机制结构图', 'accessible name reuses the alt text');
    assert.deepEqual(linked.listeners.click || [], [], 'an image inside a link keeps its link behaviour');

    plain.trigger('click', {});
    const overlay = body.children.find((c) => c.className === 'img-zoom');
    assert(overlay, 'overlay is attached to the body');
    assert.equal(overlay.hidden, false, 'overlay is visible after click');
    assert.equal(overlay.querySelector('img').src, 'media/x/figure.w1600.webp',
      'overlay uses the widest source the browser picked');
    assert.equal(overlay.querySelector('img').alt, '注意力机制结构图', 'overlay keeps the alt text');
    assert.equal(body.style.overflow, 'hidden', 'page scroll is locked while zoomed');
    assert.deepEqual(rootClasses, ['img-zoom-open'], 'root class hides the sticky nav behind the scrim');

    document.pressKey('Escape');
    assert.equal(overlay.hidden, true, 'Escape closes the overlay');
    assert.equal(body.style.overflow, '', 'page scroll is restored');
    assert.deepEqual(rootClasses, [], 'root class is removed on close');
    assert.equal(plain.focused, true, 'focus returns to the zoomed image');

    plain.trigger('click', {});
    overlay.trigger('click', {});
    assert.equal(overlay.hidden, true, 'clicking the overlay closes it');
  },
};
