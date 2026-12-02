/**
 * Safety regression tests for lib/generators/transform.js
 * Run with: node tests/run.js
 */

const assert = require('assert');
const transform = require('../lib/generators/transform');
const { wrapBareParagraphs, extractFirstDiv } = transform;

const tests = {
  'wrapBareParagraphs preserves $$, $&, and $\' inside <pre>': () => {
    const input = 'Intro line\n<pre><code>$$x^2$$ and $& and $\'</code></pre>\nOutro line';
    const out = wrapBareParagraphs(input);
    assert(out.includes('<p>Intro line</p>'), 'intro not wrapped: ' + out);
    assert(out.includes('<pre><code>$$x^2$$ and $& and $\'</code></pre>'), 'pre content corrupted: ' + out);
    assert(out.includes('<p>Outro line</p>'), 'outro not wrapped: ' + out);
  },

  'wrapBareParagraphs preserves $$, $&, and $\' inside <table>': () => {
    const input = '<table><tr><td>$$E=mc^2$$</td><td>$&</td><td>$\'</td></tr></table>\nAfter table';
    const out = wrapBareParagraphs(input);
    assert(out.includes('<table><tr><td>$$E=mc^2$$</td><td>$&</td><td>$\'</td></tr></table>'), 'table content corrupted: ' + out);
    assert(out.includes('<p>After table</p>'), 'trailing paragraph not wrapped: ' + out);
  },

  'extractFirstDiv terminates cleanly on unclosed outer <div': () => {
    const input = '<div class="stats" id="broken"';
    const res = extractFirstDiv(input, 'stats');
    assert.strictEqual(res.html, '');
    assert.strictEqual(res.body, input);
  },

  'extractFirstDiv terminates cleanly on unclosed nested <div': () => {
    const input = '<div class="stats"><span>ok</span><div class="inner" broken';
    const res = extractFirstDiv(input, 'stats');
    assert(typeof res.html === 'string' && typeof res.body === 'string');
    assert(res.html.startsWith('<div class="stats">'), 'expected stats prefix, got: ' + res.html);
  },

  'dead processBody helper is not exported from transform': () => {
    assert.strictEqual(transform.processBody, undefined);
  },
};

module.exports = { tests, name: 'transform-safety' };
