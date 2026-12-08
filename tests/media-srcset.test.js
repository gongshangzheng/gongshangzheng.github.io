const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { enhanceImgTags, readVariantManifest } = require('../lib/media-images');

/**
 * srcset candidate sources (data/media-variants.json vs publicDir) are decided per
 * image path, so each case here builds its own fixture manifest. MEDIA_VARIANTS_FILE
 * points the reader at it; the real data/media-variants.json is never touched.
 */

const CDN = 'https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/';
const REPO_PATH = 'media/images/demo/wide.webp';
const SRC = `${CDN}${REPO_PATH}`;

/** Run `fn` with MEDIA_VARIANTS_FILE pointing at a temp manifest holding `contents`. */
function withManifest(contents, fn) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'blog-variants-'));
  const file = path.join(root, 'media-variants.json');
  if (contents !== undefined) fs.writeFileSync(file, contents);
  const previous = process.env.MEDIA_VARIANTS_FILE;
  process.env.MEDIA_VARIANTS_FILE = file;
  try {
    return fn(root);
  } finally {
    if (previous === undefined) delete process.env.MEDIA_VARIANTS_FILE;
    else process.env.MEDIA_VARIANTS_FILE = previous;
    fs.rmSync(root, { recursive: true, force: true });
  }
}

/** Candidate strings inside a tag's srcset, in document order. */
function srcsetOf(tag) {
  const match = /\bsrcset="([^"]*)"/i.exec(tag);
  return match ? match[1].split(',').map((part) => part.trim()) : [];
}

const WIDE = { width: 2400, height: 1200 };
const dimsFor = (dim) => new Map([[REPO_PATH, dim]]);

const tests = {
  'enhanceImgTags: a manifest hit yields absolute CDN candidates on the src ref': () => {
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), () => {
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      assert.deepEqual(srcsetOf(tag), [
        `${CDN}media/images/demo/wide.w960.webp 960w`,
        `${CDN}media/images/demo/wide.w1600.webp 1600w`,
        `${SRC} 2400w`,
      ]);
      assert.match(tag, /sizes="\(max-width: 800px\) 100vw, 752px"/);
    });
  },

  'enhanceImgTags: paths the manifest does not cover keep site-side candidates': () => {
    withManifest(JSON.stringify({ 'media/images/other/thing.webp': [960, 1600] }), (root) => {
      const publicDir = path.join(root, 'public');
      fs.mkdirSync(path.join(publicDir, 'media/images/demo'), { recursive: true });
      fs.writeFileSync(path.join(publicDir, 'media/images/demo/wide.w960.webp'), 'x');
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE), publicDir });
      assert.deepEqual(srcsetOf(tag), [
        'media/images/demo/wide.w960.webp 960w',
        `${SRC} 2400w`,
      ], 'w1600 was never produced in public/, so it must not be advertised');
    });
  },

  'enhanceImgTags: candidates are deduplicated and the original stays the upper bound': () => {
    withManifest(JSON.stringify({ [REPO_PATH]: [1600, 960, 960, 2400] }), () => {
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      const candidates = srcsetOf(tag);
      assert.deepEqual(candidates, [
        `${CDN}media/images/demo/wide.w960.webp 960w`,
        `${CDN}media/images/demo/wide.w1600.webp 1600w`,
        `${SRC} 2400w`,
      ], 'a width equal to the original is not a derivative; the original caps the list');
      const widths = candidates.map((c) => Number(/(\d+)w$/.exec(c)[1]));
      assert.equal(new Set(widths).size, widths.length, 'no width appears twice');
      assert.equal(candidates.filter((c) => c.startsWith(`${SRC} `)).length, 1);
    });
  },

  'enhanceImgTags: a damaged manifest reads as empty and the build still ships site-side candidates': () => {
    for (const broken of ['{ not json', '[]', '"960"']) {
      withManifest(broken, (root) => {
        assert.equal(readVariantManifest().size, 0, `${broken} must read as an empty manifest`);
        const publicDir = path.join(root, 'public');
        fs.mkdirSync(path.join(publicDir, 'media/images/demo'), { recursive: true });
        fs.writeFileSync(path.join(publicDir, 'media/images/demo/wide.w960.webp'), 'x');
        const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE), publicDir });
        assert.deepEqual(srcsetOf(tag), ['media/images/demo/wide.w960.webp 960w', `${SRC} 2400w`]);
      });
    }
  },

  'enhanceImgTags: a manifest hit does not turn a local src into a CDN candidate': () => {
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), (root) => {
      const publicDir = path.join(root, 'public');
      fs.mkdirSync(path.join(publicDir, 'media/images/demo'), { recursive: true });
      fs.writeFileSync(path.join(publicDir, 'media/images/demo/wide.w960.webp'), 'x');
      const tag = enhanceImgTags(`<img src="${REPO_PATH}" alt="">`, { dims: dimsFor(WIDE), publicDir });
      assert.deepEqual(srcsetOf(tag), ['media/images/demo/wide.w960.webp 960w', `${REPO_PATH} 2400w`],
        'src keeps its origin: a local original has no ref to reuse, so fall back to publicDir');
    });
  },
};

module.exports = { tests, name: 'media-srcset' };
