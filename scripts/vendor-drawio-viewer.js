#!/usr/bin/env node
/**
 * Vendor the draw.io viewer (viewer-static.min.js) into assets/js/drawio-viewer/.
 *
 * The viewer has no npm package, so the file is fetched from the diagrams.net
 * viewer at a pinned version. The upstream URL serves the current release
 * (viewer-static.min.js without a version parameter is what every embedded
 * viewer loads), and the version actually served is stamped into
 * data/drawio-viewer-version.json on every successful download. A committed
 * sentinel makes upgrade drift visible in git: if upstream bumps the version,
 * the diff shows up as a one-line change next to the 5 MB payload.
 *
 * Usage:
 *   node scripts/vendor-drawio-viewer.js            # download only if missing
 *   node scripts/vendor-drawio-viewer.js --force    # re-download + re-stamp
 *
 * Failure semantics: never throws — prints a warning and exits 0 so a build
 * can proceed with the existing vendored copy (or, with none, with the CDN
 * fallback in drawio-init.js).
 */

const fs = require('fs');
const path = require('path');
const https = require('https');

const ROOT = path.resolve(__dirname, '..');
const VIEWER_URL = 'https://viewer.diagrams.net/js/viewer-static.min.js';
const OUT_DIR = path.join(ROOT, 'assets', 'js', 'drawio-viewer');
const OUT_FILE = path.join(OUT_DIR, 'viewer-static.min.js');
const VERSION_FILE = path.join(ROOT, 'data', 'drawio-viewer-version.json');

function readVersionStamp() {
  try { return JSON.parse(fs.readFileSync(VERSION_FILE, 'utf8')); } catch (_) { return null; }
}

function fetchText(url) {
  return new Promise((resolve, reject) => {
    https.get(url, { headers: { 'User-Agent': 'gongshangzheng.github.io build' } }, (res) => {
      if (res.statusCode >= 300 || res.statusCode < 200) {
        res.resume();
        reject(new Error(`HTTP ${res.statusCode} for ${url}`));
        return;
      }
      const chunks = [];
      res.on('data', (c) => chunks.push(c));
      res.on('end', () => resolve(Buffer.concat(chunks)));
      res.on('error', reject);
    }).on('error', reject);
  });
}

/** Extract the mxClient VERSION constant from the bundle; null when absent. */
function extractVersion(buf) {
  const m = /VERSION:"([0-9]+\.[0-9]+\.[0-9]+)"/.exec(buf.toString('utf8'));
  return m ? m[1] : null;
}

async function main() {
  const force = process.argv.includes('--force');
  const existing = fs.existsSync(OUT_FILE);
  if (existing && !force) {
    const stamp = readVersionStamp();
    console.log(`drawio viewer already vendored${stamp ? ` (upstream ${stamp.version}, fetched ${stamp.fetched})` : ''} — skipping (use --force to re-download)`);
    return;
  }
  if (!existing && !force) {
    console.warn('[vendor-drawio-viewer] vendored viewer missing, trying download …');
  }
  try {
    const buf = await fetchText(VIEWER_URL);
    if (buf.length < 100000) throw new Error(`suspiciously small payload (${buf.length} B) — refusing to vendor`);
    const version = extractVersion(buf);
    fs.mkdirSync(OUT_DIR, { recursive: true });
    fs.writeFileSync(OUT_FILE, buf);
    fs.writeFileSync(VERSION_FILE, JSON.stringify({
      url: VIEWER_URL,
      version,
      fetched: new Date().toISOString().slice(0, 10),
      bytes: buf.length,
    }, null, 2) + '\n');
    console.log(`✓ vendored viewer-static.min.js (${(buf.length / 1048576).toFixed(1)} MB, upstream version ${version})`);
  } catch (err) {
    if (existing) {
      console.warn(`[vendor-drawio-viewer] download failed (${err.message}) — keeping the existing vendored copy`);
    } else {
      // No local copy: the build will ship pages whose drawio-init.js falls
      // back to a static <img> (and the CDN tag is long gone), so warn loudly
      // but still do not fail the build.
      console.warn(`[vendor-drawio-viewer] download failed (${err.message}) and no vendored copy exists — drawio diagrams will render as static images only`);
    }
  }
}

main();
