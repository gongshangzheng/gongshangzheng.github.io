#!/usr/bin/env node
'use strict';

const { execFileSync } = require('child_process');
const path = require('path');

const MEDIA_ROOTS = ['media/', 'drafts/assets/', 'src/assets/media/', 'drafts/_assets/'];
const MEDIA_EXTENSIONS = new Set([
  '.apng', '.avif', '.bmp', '.gif', '.heic', '.heif', '.jpeg', '.jpg', '.png', '.svg', '.tif', '.tiff', '.webp',
  '.3gp', '.avi', '.m4v', '.mkv', '.mov', '.mp4', '.mpeg', '.mpg', '.webm', '.wmv', '.pdf',
]);

function stagedMediaPaths(cwd = process.cwd()) {
  const output = execFileSync('git', ['diff', '--cached', '--name-only', '--diff-filter=ACMR', '-z'], {
    cwd,
    encoding: 'utf8',
  });
  return output.split('\0').filter(Boolean).filter((file) => {
    const normalized = file.replace(/\\/g, '/');
    const inMediaRoot = MEDIA_ROOTS.some((root) => normalized.startsWith(root));
    const extension = path.posix.extname(normalized).toLowerCase();
    return inMediaRoot && MEDIA_EXTENSIONS.has(extension);
  });
}

function main() {
  const paths = stagedMediaPaths();
  if (paths.length) {
    console.error('Staged media files are not allowed:');
    for (const file of paths) console.error(file);
    process.exitCode = 1;
  }
}

if (require.main === module) main();
module.exports = { stagedMediaPaths };
