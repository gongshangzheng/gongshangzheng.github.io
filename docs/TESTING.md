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
| cdn-variants | 12 |
| generator | 88 |
| lint-html | 28 |
| media-images | 1 |
| media-srcset | 13 |
| media-writeback | 2 |
| parser | 28 |
| perf-budget | 19 |
| post-graph-db | 7 |
| preview | 1 |
| properties | 7 |
| replace | 52 |
| repo-invariants | 4 |
| Slides | 1 |
| taxonomy-alias-redirect | 2 |
| toc | 35 |
| transform-safety | 5 |

## Coverage

**Total:** 316 tests across 18 modules.

See `docs/coverage.md` for per-module breakdown.
