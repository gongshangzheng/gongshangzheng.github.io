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
| generator | 88 |
| knowledge-page | 3 |
| lint-html | 28 |
| media-images | 1 |
| parser | 28 |
| perf-budget | 11 |
| post-graph-db | 7 |
| preview | 1 |
| replace | 52 |
| Slides | 1 |
| taxonomy-alias-redirect | 2 |
| toc | 35 |
| transform-safety | 5 |

## Coverage

**Total:** 262 tests across 13 modules.

See `docs/coverage.md` for per-module breakdown.
