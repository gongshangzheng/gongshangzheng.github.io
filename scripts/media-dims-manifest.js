#!/usr/bin/env node
/**
 * Write data/media-dims.json — committed dimensions for every image an article
 * reaches through the own media CDN (gongshangzheng/images via jsDelivr).
 *
 * Why a committed list: the planned history rewrite drops media/ originals, and
 * after that the build has nothing to measure. enhanceImgTags needs width/height
 * on every <img> to keep CLS at zero, so the numbers have to outlive the files.
 *
 * Usage:
 *   node scripts/media-dims-manifest.js            # measure media/, fetch what is missing
 *   node scripts/media-dims-manifest.js --no-fetch # offline: local originals only
 *   node scripts/media-dims-manifest.js --check    # exit 1 when the file is stale
 *
 * The run is deterministic: paths are sorted and the JSON is stable, so the file
 * only changes when an image really changed.
 */

const fs = require('fs');
const path = require('path');

const ROOT = path.join(__dirname, '..');
const {
  DIMENSION_EXT,
  cdnToRepoPath,
  readDimsManifest,
  scanReferencedMedia,
  walk,
  writeDimsManifest,
} = require('../lib/media-images');

const args = process.argv.slice(2);
const NO_FETCH = args.includes('--no-fetch');
const CHECK = args.includes('--check');

/** Repo paths for images referenced by own-CDN URLs in src/pages. */
function cdnRefs() {
  const refs = new Set();
  const attrRe = /\b(?:src|href)="(https:\/\/cdn\.jsdelivr\.net\/gh\/gongshangzheng\/images@[^"]+)"/g;
  const srcsetRe = /\bsrcset="([^"]+)"/g;
  const pagesDir = path.join(ROOT, 'src', 'pages');
  for (const file of walk(pagesDir, (f) => f.endsWith('.html') || f.endsWith('.md'))) {
    const html = fs.readFileSync(file, 'utf8');
    for (const m of html.matchAll(attrRe)) {
      const rel = cdnToRepoPath(m[1]);
      if (rel && DIMENSION_EXT.test(rel)) refs.add(rel);
    }
    for (const m of html.matchAll(srcsetRe)) {
      for (const part of m[1].split(',')) {
        const rel = cdnToRepoPath(part.trim().split(/\s+/)[0]);
        if (rel && DIMENSION_EXT.test(rel)) refs.add(rel);
      }
    }
  }
  return refs;
}

/** Locally referenced media still gets measured, so the list covers both call sites. */
function localRefs() {
  return [...scanReferencedMedia(ROOT)].filter((rel) => DIMENSION_EXT.test(rel));
}

async function measureLocal(sharp, rel) {
  const file = path.join(ROOT, rel);
  if (!fs.existsSync(file)) return null;
  const meta = await sharp(file).metadata();
  if (!meta.width || !meta.height) return null;
  return { width: meta.width, height: meta.height };
}

async function measureRemote(sharp, rel) {
  const url = `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/${rel}`;
  const res = await fetch(url, { signal: AbortSignal.timeout(20000) });
  if (!res.ok) throw new Error(`${res.status} ${url}`);
  const buf = Buffer.from(await res.arrayBuffer());
  const meta = await sharp(buf).metadata();
  if (!meta.width || !meta.height) throw new Error(`no dimensions in ${url}`);
  return { width: meta.width, height: meta.height };
}

(async () => {
  const sharp = require('sharp');
  const wanted = new Set([...cdnRefs(), ...localRefs()]);
  const measured = new Map();
  let localHits = 0;
  let fetched = 0;
  const failed = [];

  for (const rel of [...wanted].sort()) {
    let dim = null;
    try {
      dim = await measureLocal(sharp, rel);
      if (dim) localHits++;
    } catch (err) {
      failed.push(`${rel}: ${err.message}`);
    }
    if (!dim && !NO_FETCH) {
      try {
        dim = await measureRemote(sharp, rel);
        fetched++;
      } catch (err) {
        failed.push(`${rel}: ${err.message}`);
      }
    }
    if (dim) measured.set(rel, dim);
  }

  const previous = readDimsManifest(ROOT);
  const changed = [...measured].filter(([rel, dim]) => {
    const old = previous.get(rel);
    return !old || old.width !== dim.width || old.height !== dim.height;
  });
  const dropped = [...previous.keys()].filter((rel) => !measured.has(rel));

  if (CHECK) {
    const stale = changed.length > 0 || dropped.length > 0;
    console.log(
      `${stale ? '✗ stale' : '✓ up to date'} — ${measured.size} entries, ` +
        `${changed.length} would change, ${dropped.length} would drop`
    );
    if (stale) {
      console.log(`  run: node scripts/media-dims-manifest.js`);
      process.exitCode = 1;
    }
    return;
  }

  const { file, count } = writeDimsManifest(ROOT, measured);
  console.log(`✓ ${path.relative(ROOT, file)} — ${count} entries`);
  console.log(`  measured from media/: ${localHits}`);
  console.log(`  fetched from CDN:     ${fetched}`);
  console.log(`  changed vs previous:  ${changed.length}`);
  console.log(`  dropped:              ${dropped.length}`);
  if (failed.length) {
    console.log(`  unresolved (${failed.length}):`);
    for (const line of failed.slice(0, 10)) console.log(`    ${line}`);
    if (failed.length > 10) console.log(`    … ${failed.length - 10} more`);
    process.exitCode = 1;
  }
})().catch((err) => {
  console.error(`✗ ${err.message}`);
  process.exitCode = 1;
});
