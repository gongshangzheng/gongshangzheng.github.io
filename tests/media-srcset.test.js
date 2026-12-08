const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {
  IMG_SIZES,
  cdnToRepoPath,
  enhanceImgTags,
  loadVariantManifest,
  readVariantManifest,
  variantRelPath,
  walk,
} = require('../lib/media-images');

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

const PUBLIC_DIR = path.join(__dirname, '..', 'public');
/**
 * Every own-CDN <img> carries this marker in src or srcset. Searched in the raw
 * bytes first: only ~14% of the built pages embed an own-CDN image, so decoding
 * the other 86% is pure cost. A page without the marker cannot hold one.
 */
const OWN_CDN_MARKER = Buffer.from('cdn.jsdelivr.net/gh/gongshangzheng/assets@');

/** Attribute value of a tag, or null. Whitespace-prefixed so `data-src` never matches `src`. */
function attrOf(tag, name) {
  const match = new RegExp(`(?:^|\\s)${name}="([^"]*)"`, 'i').exec(tag);
  return match ? match[1] : null;
}

/**
 * One srcset candidate as the suite reasons about it: the URL as written, the
 * advertised width descriptor, and the repo path behind the URL. A site-side
 * candidate ("media/...w960.webp") keeps its relative path; a third-party URL
 * keeps its absolute URL, so no candidate can silently escape the manifest check.
 */
function parseCandidate(part) {
  const [url = '', label = null] = part.trim().split(/\s+/);
  const widthMatch = /^(\d+)w$/.exec(label || '');
  return {
    raw: part.trim(),
    url,
    label,
    // Descriptor → number, or null when it is not a bare "<int>w" width.
    width: widthMatch ? Number(widthMatch[1]) : null,
    repoPath: cdnToRepoPath(url) || url.replace(/^\.\//, ''),
  };
}

/**
 * Every own-CDN <img> in the build output, one record per tag.
 *
 * Own-CDN is decided from src (or the first candidate when a tag has no src), so
 * the record set is exactly the images whose bytes and sizes this repo controls.
 * Third-party embeds (Bilibili, YouTube, arXiv) are out of scope: their intrinsic
 * size is not ours to declare.
 */
function scanPublic(publicDir) {
  const scan = { publicDir, publicExists: fs.existsSync(publicDir), pages: 0, images: [] };
  if (!scan.publicExists) return scan;

  for (const file of walk(publicDir, (p) => p.endsWith('.html'))) {
    const raw = fs.readFileSync(file);
    if (raw.indexOf(OWN_CDN_MARKER) < 0) continue;
    scan.pages += 1; // pages that actually embed an own-CDN image
    const page = path.relative(publicDir, file).replace(/\\/g, '/');
    const html = raw.toString('utf8');
    for (const match of html.matchAll(/<img\b[^>]*>/gi)) {
      const tag = match[0];
      const src = attrOf(tag, 'src');
      const srcset = attrOf(tag, 'srcset');
      const candidates = srcset ? srcset.split(',').map(parseCandidate) : [];
      const repoPath = cdnToRepoPath(src) || candidates.map((c) => cdnToRepoPath(c.url)).find(Boolean) || null;
      if (!repoPath) continue; // third-party or unparseable
      scan.images.push({
        page,
        tag,
        src,
        repoPath,
        width: attrOf(tag, 'width'),
        height: attrOf(tag, 'height'),
        srcset,
        candidates,
        sizes: attrOf(tag, 'sizes'),
      });
    }
  }
  return scan;
}

let builtCache = null;

/**
 * The build output, scanned once. `publicDir` is only passed by fixtures; the real
 * public/ is memoised because three assertions read the same ~2.9k pages.
 */
function builtOwnCdnImages(publicDir = PUBLIC_DIR) {
  if (publicDir !== PUBLIC_DIR) return scanPublic(publicDir);
  if (!builtCache) builtCache = scanPublic(publicDir);
  return builtCache;
}

/** Printed once per run when public/ is absent, so a skip is never silent. */
const SKIP_NOTICE = 'public/ 不存在，跳过构建产物断言（先运行 node build.js）';
let skipNoticePrinted = false;
function skipIfNotBuilt(scan) {
  if (scan.publicExists) return false;
  if (!skipNoticePrinted) {
    skipNoticePrinted = true;
    console.log(`  ↷ ${SKIP_NOTICE}`);
  }
  return true;
}

/**
 * Candidates the variant manifest does not back.
 *
 * Two legitimate shapes only: the original (same repo path as src, the upper-bound
 * candidate) and a derivative whose URL is exactly `variantRelPath(srcPath, w)`
 * for a width the manifest declares under the src's own key. Anything else — a
 * width the manifest does not list, a URL whose file name disagrees with its
 * descriptor, a candidate on another origin, a site-side candidate kept from the
 * transitional path — is a 404 waiting to happen, so it fails.
 */
function undeclaredCandidates(images, variants) {
  const bad = [];
  for (const image of images) {
    if (!image.srcset) continue;
    const declared = variants.get(image.repoPath) || [];
    for (const candidate of image.candidates) {
      if (candidate.repoPath === image.repoPath) continue;
      const width = candidate.width;
      const expected = width === null ? null : variantRelPath(image.repoPath, width);
      if (width === null || !declared.includes(width) || candidate.repoPath !== expected) {
        bad.push({ page: image.page, src: image.src, candidate: candidate.raw, declared, expected });
      }
    }
  }
  return bad;
}

/** srcset-bearing images whose sizes is not the one layout width IMG_SIZES declares. */
function sizeMismatches(images) {
  return images
    .filter((image) => image.srcset && image.sizes !== IMG_SIZES)
    .map((image) => ({ page: image.page, src: image.src, sizes: image.sizes }));
}

/** Run `fn(publicDir)` with a temp directory that looks like one built page. */
function withPageFixture(tag, fn) {
  const publicDir = fs.mkdtempSync(path.join(os.tmpdir(), 'blog-public-'));
  fs.writeFileSync(path.join(publicDir, 'index.html'), `<!doctype html><html><body>${tag}</body></html>`);
  try {
    return fn(publicDir);
  } finally {
    fs.rmSync(publicDir, { recursive: true, force: true });
  }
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

  'built pages: every own-CDN srcset candidate is backed by data/media-variants.json': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    const withSrcset = scan.images.filter((image) => image.srcset);
    assert.ok(scan.images.length > 100, `只扫到 ${scan.images.length} 张自有 CDN 图片，扫描可能失效`);
    assert.ok(withSrcset.length > 100, `只扫到 ${withSrcset.length} 个 srcset，扫描可能失效`);

    const bad = undeclaredCandidates(scan.images, loadVariantManifest());
    assert.deepEqual(
      bad.slice(0, 5),
      [],
      `${bad.length} 个候选不在 data/media-variants.json 对应键下，例：` +
        bad.slice(0, 3).map((b) => `${b.page} → ${b.candidate}（清单 ${JSON.stringify(b.declared)}）`).join('; ')
    );
  },

  'built pages: every srcset carries the shared IMG_SIZES': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    const bad = sizeMismatches(scan.images);
    assert.deepEqual(
      bad.slice(0, 5),
      [],
      `${bad.length} 个 srcset 的 sizes 与 IMG_SIZES 不一致，例：` +
        bad.slice(0, 3).map((b) => `${b.page} → ${b.sizes}`).join('; ')
    );
  },

  'built pages: candidates the manifest does not declare are reported (fixture)': () => {
    // Same generated tag twice: intact (clean) and with one candidate invented
    // (dirty). The real public/ is never touched; the point is that the full-scan
    // assertion above has teeth.
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), () => {
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      const variants = loadVariantManifest();
      const clean = withPageFixture(tag, (dir) => scanPublic(dir));
      assert.equal(undeclaredCandidates(clean.images, variants).length, 0, 'a generated tag must pass');

      const dirty = tag.replace('.w1600.webp 1600w', '.w2400.webp 2400w');
      const broken = withPageFixture(dirty, (dir) => scanPublic(dir));
      const bad = undeclaredCandidates(broken.images, variants);
      assert.equal(bad.length, 1, 'a 2400w candidate under a 960/1600 manifest must be reported');
      assert.match(bad[0].candidate, /\.w2400\.webp 2400w$/);
      assert.deepEqual(bad[0].declared, [960, 1600]);
    });
  },

  'built pages: a srcset without the shared sizes is reported (fixture)': () => {
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), () => {
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      assert.equal(withPageFixture(tag, (dir) => sizeMismatches(scanPublic(dir).images)).length, 0);

      const broken = withPageFixture(tag.replace(/ sizes="[^"]*"/, ''), (dir) => scanPublic(dir));
      const bad = sizeMismatches(broken.images);
      assert.equal(bad.length, 1);
      assert.equal(bad[0].sizes, null);
    });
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

module.exports = {
  tests,
  name: 'media-srcset',
  // Shared with tests/perf-budget.test.js: one scan of public/, three assertions.
  builtOwnCdnImages,
  undeclaredCandidates,
  sizeMismatches,
  skipIfNotBuilt,
  withPageFixture,
};
