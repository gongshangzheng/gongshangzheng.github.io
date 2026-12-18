#!/usr/bin/env node
/**
 * Test runner — auto-discovers and runs all tests/*.test.js
 * Usage: node tests/run.js
 *        node tests/run.js --watch  (rerun on file change)
 */

const fs = require('fs');
const path = require('path');
const ROOT = path.join(__dirname, '..');

const GREEN = '\x1b[32m';
const RED = '\x1b[31m';
const YELLOW = '\x1b[33m';
const DIM = '\x1b[2m';
const BOLD = '\x1b[1m';
const RESET = '\x1b[0m';

let testCount = 0;
let passCount = 0;
let failCount = 0;

const args = process.argv.slice(2);
const WATCH = args.includes('--watch');
const QUIET = args.includes('--quiet');

function log(msg, color = null) {
  if (!QUIET) console.log(color ? color + msg + RESET : msg);
}

function section(name) {
  log(`\n${BOLD}━━ ${name} ━━${RESET}`);
}

function pass(name) {
  testCount++;
  passCount++;
  log(`  ${GREEN}✓${RESET} ${name}`);
}

function fail(name, err) {
  testCount++;
  failCount++;
  const short = err.message.split('\n')[0];
  log(`  ${RED}✗${RESET} ${name}`);
  log(`    ${RED}${short}${RESET}`);
}

const testFiles = fs.readdirSync(__dirname)
  .filter((f) => f.endsWith('.test.js'))
  .sort();

if (testFiles.length === 0) {
  log(`${YELLOW}No test files found in tests/${RESET}`);
  process.exit(0);
}

function runSuite() {
  testCount = 0;
  passCount = 0;
  failCount = 0;
  section('Test Suite');
  log(`${DIM}Discovered: ${testFiles.join(', ')}${RESET}\n`);

  const startTime = Date.now();
  for (const file of testFiles) {
    const mod = require(path.join(__dirname, file));
    const { tests = {}, name = file } = mod;
    log(`${BOLD}[${name}]${RESET} ${Object.keys(tests).length} tests`);
    for (const [testName, fn] of Object.entries(tests)) {
      try {
        fn();
        pass(testName);
      } catch (err) {
        fail(testName, err);
      }
    }
  }

  const elapsed = ((Date.now() - startTime) / 1000).toFixed(2);
  log(`\n${'─'.repeat(40)}`);
  log(`${BOLD}Results:${RESET} ${testCount} total, ${GREEN}${passCount} passed${RESET}, ${failCount > 0 ? RED : GREEN}${failCount} failed${RESET} (${elapsed}s)`);
  if (failCount > 0) {
    log(`\n${RED}${BOLD}FAIL — ${failCount} test(s) failed${RESET}\n`);
    return 1;
  }
  log(`\n${GREEN}${BOLD}ALL PASS — ${passCount} tests${RESET}\n`);
  return 0;
}

const code = runSuite();

if (WATCH) {
  for (const dir of ['lib', 'tests', 'assets']) {
    const target = path.join(ROOT, dir);
    if (fs.existsSync(target)) fs.watch(target, { recursive: true }, () => runSuite());
  }
} else {
  process.exit(code);
}
