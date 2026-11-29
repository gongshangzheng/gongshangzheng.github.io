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
| generator | 85 |
| knowledge-page | 3 |
| lint-html | 27 |
| media-images | 1 |
| parser | 28 |
| perf-budget | 11 |
| post-graph-db | 4 |
| replace | 47 |
| Slides | 1 |
| taxonomy-alias-redirect | 1 |
| toc | 31 |

## Coverage

**Total:** 239 tests across 11 modules.

See `docs/coverage.md` for per-module breakdown.
