# Testing Guide

## Running Tests

```bash
node tests/run.js
```

## Options

```bash
node tests/run.js --docs   # Generate docs/test-results.md
node tests/run.js --watch  # Rerun on file change (requires chokidar or fs.watch)
```

## Writing Tests

Add a new test file at `tests/<module>.test.js`:

```js
const assert = require('assert');
const { myFunc } = require('../lib/mymodule');

const tests = {
  'myFunc: basic case': () => {
    assert.equal(myFunc('input'), 'expected');
  },
  'myFunc: edge case': () => {
    assert.throws(() => myFunc(null), TypeError);
  },
};

module.exports = { tests, name: 'mymodule' };
```

## Test Categories

| File | Tests |
|------|-------|
| build-fingerprint | 11 |
| footnotes | 7 |
| generator | 88 |
| img-zoom.test.js | 0 |
| lint-html | 28 |
| media-images | 1 |
| media-srcset | 13 |
| parser | 28 |
| perf-budget | 20 |
| post-graph-db | 7 |
| preview | 1 |
| properties | 7 |
| replace | 52 |
| repo-invariants | 3 |
| reports | 13 |
| Slides | 1 |
| svg-theme | 1 |
| taxonomy-alias-redirect | 2 |
| toc | 37 |
| transform-safety | 5 |

## Coverage

**Total:** 325 tests across 20 modules.

See `docs/coverage.md` for per-module breakdown.
