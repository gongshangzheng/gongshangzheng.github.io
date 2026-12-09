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

/** Width tier an img's candidate carries: wide.webp → wide.w960.webp. */
const WIDTH_TIER = /\.w\d+(?=\.[a-z0-9]+$)/i;

/** The file a candidate actually names, with the width tier stripped. */
function withoutWidthTier(url) {
  return String(url).replace(WIDTH_TIER, '');
}

/** "scheme://host" of an absolute URL, or null for the site-side relative form. */
function originOf(url) {
  const match = /^[a-z][a-z0-9+.-]*:\/\/([^/]+)/i.exec(String(url));
  return match ? `${/^([a-z][a-z0-9+.-]*:)/i.exec(url)[1]}//${match[1]}`.toLowerCase() : null;
}

/** "owner/repo@ref" identity behind a jsDelivr path, or null for any other URL. */
function repoRefOf(url) {
  const match = /\/gh\/([^/]+)\/([^/@]+?)(@[^/]+)?\//i.exec(String(url));
  return match ? `${match[1]}/${match[2]}${match[3] || ''}`.toLowerCase() : null;
}

/** The path a URL names inside the asset repo; a site-side path is already that. */
function repoKeyOf(url) {
  return cdnToRepoPath(url) || localMediaPath(url) || String(url).replace(/^\.\//, '');
}

/**
 * The candidate sets one image is allowed to spread across elements: its own
 * srcset, plus the `<source>` srcsets of the `<picture>` it sits in. Inside a
 * picture the img carries nothing and the candidates are still the same image's.
 */
function candidateGroups(image) {
  const groups = [];
  if (image.srcset) {
    groups.push({ from: 'img', srcset: image.srcset, sizes: image.sizes, candidates: image.candidates });
  }
  for (const source of image.pictureSources || []) {
    groups.push({ from: 'source', srcset: source.srcset, sizes: source.sizes, candidates: source.candidates });
  }
  return groups;
}

function allCandidates(image) {
  return candidateGroups(image).flatMap((group) => group.candidates);
}

const PUBLIC_DIR = path.join(__dirname, '..', 'public');
/**
 * Raw-byte pre-filter: a page that never mentions a media path cannot embed one.
 * Both the current in-repo form (`media/...`) and the legacy jsDelivr form contain
 * this substring, so one cheap check covers the pages worth decoding.
 *
 * 2026-12-09: 媒体从 jsDelivr 图床回到本仓 media/，扫描不再以 CDN 前缀为前提。
 */
const OWN_MEDIA_MARKER = Buffer.from('media/');

/** Site-relative media path (`media/...`), or null for a third-party/absolute URL. */
function localMediaPath(url) {
  const s = String(url || '').replace(/^\.\//, '');
  return s.startsWith('media/') ? s : null;
}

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
    repoPath: cdnToRepoPath(url) || localMediaPath(url) || url.replace(/^\.\//, ''),
  };
}

/**
 * `<picture>` blocks with the candidate sets their `<source>` elements carry.
 *
 * Regex-based on purpose: the suite forbids dependencies, and `<picture>` has a
 * fixed content model (only `<source>`, then one `<img>`), so a block scan is
 * enough to know which elements belong together.
 */
function pictureBlocks(html) {
  const blocks = [];
  for (const match of html.matchAll(/<picture\b[^>]*>([\s\S]*?)<\/picture>/gi)) {
    const sources = [];
    for (const source of match[1].matchAll(/<source\b[^>]*>/gi)) {
      const srcset = attrOf(source[0], 'srcset');
      if (!srcset) continue;
      sources.push({
        srcset,
        sizes: attrOf(source[0], 'sizes'),
        candidates: srcset.split(',').map(parseCandidate),
      });
    }
    blocks.push({ start: match.index, end: match.index + match[0].length, sources });
  }
  return blocks;
}

/**
 * Every own-CDN <img> in the build output, one record per tag.
 *
 * Own-CDN is decided from src (or the first candidate when a tag has no src), so
 * the record set is exactly the images whose bytes and sizes this repo controls.
 * Third-party embeds (Bilibili, YouTube, arXiv) are out of scope: their intrinsic
 * size is not ours to declare.
 *
 * An img inside `<picture>` keeps `pictureSources` for its `<source>` siblings;
 * that is where its width-tier candidates legitimately live, so the img itself
 * may carry no srcset without anything being wrong.
 */
function scanPublic(publicDir) {
  const scan = { publicDir, publicExists: fs.existsSync(publicDir), pages: 0, images: [] };
  if (!scan.publicExists) return scan;

  for (const file of walk(publicDir, (p) => p.endsWith('.html'))) {
    const raw = fs.readFileSync(file);
    if (raw.indexOf(OWN_MEDIA_MARKER) < 0) continue;
    scan.pages += 1; // pages that actually embed an own-media image
    const page = path.relative(publicDir, file).replace(/\\/g, '/');
    const html = raw.toString('utf8');
    const pictures = pictureBlocks(html);
    for (const match of html.matchAll(/<img\b[^>]*>/gi)) {
      const tag = match[0];
      const src = attrOf(tag, 'src');
      const srcset = attrOf(tag, 'srcset');
      const candidates = srcset ? srcset.split(',').map(parseCandidate) : [];
      const repoPath = cdnToRepoPath(src) || localMediaPath(src)
        || candidates.map((c) => cdnToRepoPath(c.url) || localMediaPath(c.url)).find(Boolean) || null;
      if (!repoPath) continue; // third-party or unparseable
      const picture = pictures.find((block) => match.index > block.start && match.index < block.end) || null;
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
        // null: not inside a <picture>; []: inside one, but no <source> offers candidates.
        pictureSources: picture ? picture.sources : null,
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
/**
 * Candidates that name no file under public/.
 *
 * CDN 时代这条规则由 data/media-variants.json 担保（候选一定是图床上的派生图）；
 * 2026-12-09 媒体回到本仓后，派生图由 build.js 生成到 public/media/，清单不再是
 * 权威——真正能保证「候选可下载」的只有文件本身，所以改成查文件系统。
 */
function missingCandidateFiles(images, publicDir = PUBLIC_DIR) {
  const bad = [];
  for (const image of images) {
    for (const candidate of allCandidates(image)) {
      if (originOf(candidate.url)) continue; // third-party absolute URL: not ours to ship
      const rel = localMediaPath(candidate.url) || String(candidate.url).replace(/^\.\//, '');
      if (!fs.existsSync(path.join(publicDir, rel))) {
        bad.push({ page: image.page, candidate: candidate.raw, rel });
      }
    }
  }
  return bad;
}

function undeclaredCandidates(images, variants) {
  const bad = [];
  for (const image of images) {
    const declared = variants.get(image.repoPath) || [];
    for (const candidate of allCandidates(image)) {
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

/**
 * Candidates that do not point at the src's own image.
 *
 * The manifest check above only proves a candidate is listed under the right
 * key; it never proves the candidate is the same picture. Stripping the width
 * tier must land back on exactly the file src names: same host, same jsDelivr
 * ref, same repo path. A candidate rewritten to another host, another branch,
 * or a neighbouring directory is a wrong image (or a 404) that no manifest
 * lookup can see, so it fails here.
 */
function candidateSrcMismatches(images) {
  const bad = [];
  for (const image of images) {
    const srcOrigin = originOf(image.src);
    const srcRef = repoRefOf(image.src);
    const srcKey = repoKeyOf(image.src);
    for (const candidate of allCandidates(image)) {
      const base = withoutWidthTier(candidate.url);
      const candidateOrigin = originOf(base);
      const candidateRef = repoRefOf(base);
      const candidateKey = repoKeyOf(base);
      const reasons = [];
      // A site-side candidate has no host of its own; the repo path is then the
      // only thing that can disagree, and it does when the directory moves.
      if (candidateOrigin && srcOrigin && candidateOrigin !== srcOrigin) {
        reasons.push(`host ${candidateOrigin} ≠ src ${srcOrigin}`);
      }
      if (candidateRef && srcRef && candidateRef !== srcRef) {
        reasons.push(`ref ${candidateRef} ≠ src ${srcRef}`);
      }
      if (candidateKey !== srcKey) {
        reasons.push(`path ${candidateKey} ≠ src ${srcKey}`);
      }
      if (reasons.length) {
        bad.push({ page: image.page, src: image.src, candidate: candidate.raw, base, reasons });
      }
    }
  }
  return bad;
}

/**
 * Images the variant manifest grants derivative widths, whose candidates no
 * element on the page carries.
 *
 * A `<picture>` is the one legitimate shape where the img itself carries nothing:
 * its width tiers sit on the `<source>` siblings, and candidateGroups already
 * merges those in. Only an image with no candidate set anywhere is a failure.
 */
function missingSrcset(images, variants) {
  const bad = [];
  for (const image of images) {
    const declared = variants.get(image.repoPath) || [];
    if (!declared.length) continue; // nothing was promised, so nothing is missing
    if (candidateGroups(image).length) continue;
    bad.push({
      page: image.page,
      src: image.src,
      repoPath: image.repoPath,
      declared,
      // true: candidates were expected on a <source> and are absent there too.
      inPicture: image.pictureSources !== null,
    });
  }
  return bad;
}

/** Candidate groups whose sizes is not the one layout width IMG_SIZES declares. */
function sizeMismatches(images) {
  const bad = [];
  for (const image of images) {
    for (const group of candidateGroups(image)) {
      if (group.sizes !== IMG_SIZES) {
        bad.push({ page: image.page, src: image.src, from: group.from, sizes: group.sizes });
      }
    }
  }
  return bad;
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

  'built pages: 每个 srcset 候选都指向 build 生成的派生图（全量）': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    const withSrcset = scan.images.filter((image) => image.srcset);
    assert.ok(scan.images.length > 100, `只扫到 ${scan.images.length} 张 media 图片，扫描可能失效`);
    assert.ok(withSrcset.length > 100, `只扫到 ${withSrcset.length} 个 srcset，扫描可能失效`);

    const bad = missingCandidateFiles(scan.images);
    assert.deepEqual(
      bad.slice(0, 5).map((b) => `${b.page} → ${b.candidate}（public/${b.rel} 不存在）`),
      [],
      `${bad.length} 个 srcset 候选在 public/ 下没有对应文件，例：` +
        bad.slice(0, 3).map((b) => `${b.page} → ${b.candidate}`).join('; ')
    );
  },

  'built pages: every srcset candidate points at the same host, ref and path as its src': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    assert.ok(scan.images.length > 100, `只扫到 ${scan.images.length} 张自有 CDN 图片，扫描可能失效`);
    const candidates = scan.images.flatMap((image) => allCandidates(image));
    // 只扫到几个候选说明扫描坏了（srcset 正则漂移），空转通过没有意义。
    assert.ok(candidates.length > 100, `只扫到 ${candidates.length} 个 srcset 候选，扫描可能失效`);

    const bad = candidateSrcMismatches(scan.images);
    assert.deepEqual(
      bad.slice(0, 5),
      [],
      `${bad.length} 个候选去掉档位后缀后不再指向 src 的同一张图，例：` +
        bad.slice(0, 3).map((b) => `${b.page} → ${b.candidate}（${b.reasons.join('；')}）`).join('; ')
    );
  },

  'built pages: a manifest-declared width always reaches a srcset (img or picture source)': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    const variants = loadVariantManifest();
    const declared = scan.images.filter((image) => (variants.get(image.repoPath) || []).length);
    // 没有一张图被清单声明档位时这条规则无事可做，同样是扫描失效。
    assert.ok(declared.length > 100, `只扫到 ${declared.length} 张清单声明了档位的图，扫描可能失效`);

    const bad = missingSrcset(scan.images, variants);
    assert.deepEqual(
      bad.slice(0, 5),
      [],
      `${bad.length} 张图清单声明了档位却没有任何 srcset，例：` +
        bad.slice(0, 3).map((b) => `${b.page} → ${b.repoPath}（清单 ${JSON.stringify(b.declared)}，picture=${b.inPicture}）`).join('; ')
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

  'built pages: a candidate moved to another host, ref or path is reported (fixture)': () => {
    // Same generated tag, then one candidate rewritten at a time. The real public/
    // is never touched; the point is that the full-scan assertion above has teeth.
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), () => {
      const tag = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      assert.equal(withPageFixture(tag, (dir) => candidateSrcMismatches(scanPublic(dir).images)).length, 0,
        'a generated tag must pass');

      const cases = [
        // another origin: the bytes would come from somewhere else
        [`${CDN}media/images/demo/wide.w960.webp`,
          'https://cdn.example.com/gh/gongshangzheng/assets@main/media/images/demo/wide.w960.webp', 'host '],
        // same host, another branch of the assets repo
        [`${CDN}media/images/demo/wide.w1600.webp`,
          'https://cdn.jsdelivr.net/gh/gongshangzheng/assets@dev/media/images/demo/wide.w1600.webp', 'ref '],
        // same host and ref, a different file
        [`${CDN}media/images/demo/wide.w960.webp`,
          `${CDN}media/images/other/wide.w960.webp`, 'path '],
      ];
      for (const [from, to, reason] of cases) {
        assert.ok(tag.includes(from), `${from} 应出现在生成的 srcset 里`);
        const broken = withPageFixture(tag.replace(from, to), (dir) => scanPublic(dir));
        const bad = candidateSrcMismatches(broken.images);
        assert.equal(bad.length, 1, `把候选改成 ${to} 必须恰好报 1 个`);
        assert.ok(bad[0].reasons.some((r) => r.startsWith(reason)),
          `期望 ${reason}…，实际 ${JSON.stringify(bad[0].reasons)}`);
      }
    });
  },

  'built pages: an img inside <picture> is not asked for its own srcset (fixture)': () => {
    withManifest(JSON.stringify({ [REPO_PATH]: [960, 1600] }), () => {
      const variants = loadVariantManifest();
      const img = enhanceImgTags(`<img src="${SRC}" alt="">`, { dims: dimsFor(WIDE) });
      // Move the candidates onto a <source>, the way a <picture> delivers them.
      const source = `<source srcset="${srcsetOf(img).join(', ')}" sizes="${IMG_SIZES}" type="image/webp">`;
      const bare = img.replace(/ srcset="[^"]*"| sizes="[^"]*"/g, '');
      const picture = `<picture>${source}${bare}</picture>`;

      const scan = withPageFixture(picture, (dir) => scanPublic(dir));
      assert.equal(scan.images.length, 1, 'picture 里应扫到 1 张自有 CDN 图');
      assert.equal(scan.images[0].srcset, null, 'img 自己不带 srcset');
      assert.equal(scan.images[0].pictureSources.length, 1, 'source 的候选应归到这张图名下');

      // 旧逻辑（要求 img 自带 srcset）在 picture 上必然误判，fixture 必须先把这件事显式化。
      const oldRule = scan.images.filter((image) => !image.srcset && (variants.get(image.repoPath) || []).length);
      assert.equal(oldRule.length, 1, '旧逻辑必须在这里报错，否则这条 fixture 证明不了误判');

      // 新逻辑把 source 的候选并入同一组：不再缺 srcset，而且照样过清单/一致性/尺寸校验。
      assert.deepEqual(missingSrcset(scan.images, variants), []);
      assert.deepEqual(undeclaredCandidates(scan.images, variants), [], 'source 的候选也要过清单校验');
      assert.equal(candidateSrcMismatches(scan.images).length, 0);
      assert.deepEqual(sizeMismatches(scan.images), []);

      // 把 source 整个删掉，新规则仍然咬得住缺失本身，并指出缺在 picture 里。
      const stripped = withPageFixture(picture.replace(/<source[^>]*>/, ''), (dir) => scanPublic(dir));
      const bad = missingSrcset(stripped.images, variants);
      assert.equal(bad.length, 1);
      assert.equal(bad[0].inPicture, true);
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
  // Shared with tests/perf-budget.test.js: one scan of public/, several assertions.
  builtOwnCdnImages,
  undeclaredCandidates,
  candidateSrcMismatches,
  missingSrcset,
  sizeMismatches,
  allCandidates,
  skipIfNotBuilt,
  withPageFixture,
};
