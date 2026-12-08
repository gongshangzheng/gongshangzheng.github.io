'use strict';

const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { execFileSync, spawnSync } = require('child_process');
const script = path.resolve(__dirname, '../scripts/check-media-writeback.js');

function withRepo(run) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'media-writeback-'));
  try {
    execFileSync('git', ['init', '-q'], { cwd: dir });
    execFileSync('git', ['-c', 'user.name=Test', '-c', 'user.email=test@example.com', 'commit', '--allow-empty', '-qm', 'init'], { cwd: dir });
    run(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

const tests = {
  'staged media path fails and is printed': () => withRepo((dir) => {
    fs.mkdirSync(path.join(dir, 'media/images'), { recursive: true });
    fs.writeFileSync(path.join(dir, 'media/images/x.webp'), 'fixture');
    execFileSync('git', ['add', 'media/images/x.webp'], { cwd: dir });
    const result = spawnSync(process.execPath, [script], { cwd: dir, encoding: 'utf8' });
    assert.notStrictEqual(result.status, 0);
    assert.match(result.stderr, /media\/images\/x\.webp/);
  }),
  'staged markdown path is allowed': () => withRepo((dir) => {
    fs.mkdirSync(path.join(dir, 'drafts'), { recursive: true });
    fs.writeFileSync(path.join(dir, 'drafts/note.md'), '# note');
    execFileSync('git', ['add', 'drafts/note.md'], { cwd: dir });
    const result = spawnSync(process.execPath, [script], { cwd: dir, encoding: 'utf8' });
    assert.strictEqual(result.status, 0, result.stderr);
    assert.strictEqual(result.stdout, '');
    assert.strictEqual(result.stderr, '');
  }),
};

module.exports = { tests, name: 'media-writeback' };
