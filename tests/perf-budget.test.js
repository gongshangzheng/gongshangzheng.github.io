/**
 * Delivery performance budget tests.
 *
 * Assertions run against public/ (build output). When public/ is missing — or was
 * built before this suite existed — the checks are skipped rather than failed, so
 * `npm test` stays meaningful on a fresh clone before the first build.
 */

const assert = require('assert');
const path = require('path');
const fs = require('fs');

const {
  BUDGETS,
  BAND,
  collectMetrics,
  runChecks,
  analyzeImgTags,
  hasMathMarkup,
  hasCodeBlock,
} = require('../scripts/check-perf-budget');
const { readDimsManifest } = require('../lib/media-images');
// The build-output scan lives with the media manifest tests; both files assert on
// the same records, so public/ is read once per run.
const { builtOwnCdnImages, skipIfNotBuilt, withPageFixture } = require('./media-srcset.test.js');

/**
 * Own-CDN images whose intrinsic size no committed manifest can supply, so the
 * build cannot write width/height without probing the network (which the suite
 * forbids). The map is keyed by repo path; every entry must still occur in the
 * build, so a fixed image forces its entry to be deleted instead of lingering.
 *
 * No exceptions remain after the daily-history pages moved to the media/ key
 * space. The empty map stays so every own-CDN image must still come from a
 * committed dimension entry, and a future exception must be added explicitly.
 */
const KNOWN_UNMEASURED = new Map();

const isPositiveInt = (value) => typeof value === 'string' && /^\d+$/.test(value) && Number(value) > 0;

/** Own-CDN images missing a positive integer width or height. */
function missingDimensions(images) {
  const bad = [];
  for (const image of images) {
    const missing = [];
    if (!isPositiveInt(image.width)) missing.push(`width="${image.width}"`);
    if (!isPositiveInt(image.height)) missing.push(`height="${image.height}"`);
    if (missing.length) bad.push({ page: image.page, repoPath: image.repoPath, missing });
  }
  return bad;
}

let cached = null;
function metrics() {
  if (!cached) cached = collectMetrics();
  return cached;
}

/**
 * 构造一个「已构建」的 metrics，只填 runChecks 会读的字段。体积断言的输入完全
 * 由调用方给定，所以验迟滞带不需要真实 public/，也不受真实页面体积影响。
 */
function syntheticMetrics(pagePath, gzipBytes) {
  return {
    publicExists: true,
    totalBytes: 0,
    pages: [
      {
        path: pagePath,
        tier: 'page',
        bytes: gzipBytes * 4,
        gzipBytes,
        externalDomains: [],
        hasDataTree: false,
        hasCategoryTreeJson: false,
        hasMathJax: false,
        hasMathMarkup: false,
        hasPrism: false,
        hasCodeBlock: false,
        hasCategoryBrowser: false,
        contentGzipBytes: Math.max(0, gzipBytes - 1024),
        // 远小于 chrome 预算：走「可切分模板」的正常分支，不被兜底断言接走
        chromeGzipBytes: 1024,
        imgs: { count: 0, withLazy: 0, withWidthHeight: 0, withSrcset: 0, missingDims: [], unmeasurable: [], largeWithoutSrcset: [] },
      },
    ],
    images: [],
    categoryTree: null,
    thirdParty: {},
    imagesByExt: {},
  };
}

/** 按预算的倍数构造一页，并声明它是否在豁免清单里。 */
function ratchetAt(factor, { exempt }) {
  const pagePath = exempt ? 'ratchet-exempt.html' : 'ratchet-normal.html';
  const gzipBytes = Math.round(BUDGETS.pageGzipBytes * factor);
  const result = runChecks(syntheticMetrics(pagePath, gzipBytes), BUDGETS, {
    heavyPages: exempt ? [pagePath] : [],
  });
  return { ...result, pagePath, gzipBytes };
}

const tests = {
  'perf: public/ 存在时才断言（否则显式跳过）': () => {
    const m = metrics();
    assert.ok(typeof m.publicExists === 'boolean');
  },

  'perf: 预算按运行时自带的 zlib 计量，迟滞带固定为 2%': () => {
    // 同一份产物在不同 Node 下量出的 gzip 字节数不同（实测 v22 40772 B vs
    // v24 41524 B，差 1.8%，见 scripts/check-perf-budget.js 的 BAND 注释）。
    // 这条断言把「带就是 2%」钉住，避免有人为零漂移把它改回 0。
    assert.equal(BAND, 0.02);
  },

  'perf: 迟滞带——豁免页 0.97× 报「已达标，请删除」': () => {
    const { errors, pagePath } = ratchetAt(0.97, { exempt: true });
    assert.equal(errors.length, 1, errors.join('\n'));
    assert.match(errors[0], /已达标/, errors[0]);
    assert.match(errors[0], new RegExp(pagePath), errors[0]);
  },

  'perf: 迟滞带——豁免页 0.995× 落在带内，不报': () => {
    const { errors } = ratchetAt(0.995, { exempt: true });
    assert.deepEqual(errors, [], errors.join('\n'));
  },

  'perf: 迟滞带——豁免页略超预算也不报（抖动另一侧）': () => {
    const { errors } = ratchetAt(1.014, { exempt: true });
    assert.deepEqual(errors, [], errors.join('\n'));
  },

  'perf: 非豁免页 0.999× 不报超预算': () => {
    const { errors } = ratchetAt(0.999, { exempt: false });
    assert.deepEqual(errors, [], errors.join('\n'));
  },

  'perf: 非豁免页 1.02× 报超预算': () => {
    const { errors, pagePath } = ratchetAt(1.02, { exempt: false });
    assert.equal(errors.length, 1, errors.join('\n'));
    assert.match(errors[0], /超预算/, errors[0]);
    assert.match(errors[0], new RegExp(pagePath), errors[0]);
  },

  'perf: 门禁无错误项': () => {
    const m = metrics();
    if (!m.publicExists) return; // 跳过：需要先 build
    const { errors } = runChecks(m);
    assert.deepEqual(errors, [], errors.join('\n'));
  },

  'perf: 页面不内联分类树': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const offenders = m.pages.filter((p) => p.hasDataTree).map((p) => p.path);
    assert.deepEqual(offenders, [], `内联 data-tree 的页面：${offenders.slice(0, 5).join(', ')}`);
  },

  'perf: 第三方域名白名单内': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const extra = Object.keys(m.thirdParty).filter((d) => !BUDGETS.thirdPartyAllowlist.includes(d));
    assert.deepEqual(extra, [], `未登记的第三方域名：${extra.join(', ')}`);
  },

  'perf: 无代码块页面不加载 Prism': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const offenders = m.pages.filter((p) => p.hasPrism && !p.hasCodeBlock).map((p) => p.path);
    assert.deepEqual(offenders, [], offenders.slice(0, 5).join(', '));
  },

  'perf: 无数学页面不加载 MathJax': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const offenders = m.pages.filter((p) => p.hasMathJax && !p.hasMathMarkup).map((p) => p.path);
    assert.deepEqual(offenders, [], offenders.slice(0, 5).join(', '));
  },

  'perf: 每个 <img> 都有 width/height': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const missing = [];
    for (const p of m.pages) {
      for (const src of p.imgs.missingDims) missing.push(`${p.path} → ${src}`);
    }
    assert.deepEqual(missing.slice(0, 5), [], `${missing.length} 个 img 缺尺寸，例：${missing.slice(0, 3).join('; ')}`);
  },

  'perf: 构建产物里每个自有 CDN <img> 都有正整数 width/height（全量）': () => {
    const scan = builtOwnCdnImages();
    if (skipIfNotBuilt(scan)) return;
    // 只扫到几张图说明扫描本身坏了（正则或 CDN 前缀漂移），不能算通过。
    assert.ok(scan.pages > 0, '没有一页含自有 CDN 图片，扫描可能失效');
    assert.ok(scan.images.length > 100, `只扫到 ${scan.images.length} 张自有 CDN 图片，扫描可能失效`);

    const dims = readDimsManifest();
    const missing = missingDimensions(scan.images);
    const unexpected = missing.filter((entry) => !KNOWN_UNMEASURED.has(entry.repoPath));
    assert.deepEqual(
      unexpected.slice(0, 5),
      [],
      `${unexpected.length} 个自有 CDN 图片缺尺寸，例：` +
        unexpected.slice(0, 3).map((e) => `${e.page} → ${e.repoPath}（缺 ${e.missing.join(', ')}）`).join('; ')
    );

    // 未登记为已知缺尺寸的图片，尺寸必须来自已提交的清单，而不是凭空出现或凭空缺失。
    const unmeasured = [...new Set(scan.images.filter((image) => !dims.has(image.repoPath)).map((image) => image.repoPath))];
    assert.deepEqual(
      unmeasured.slice().sort(),
      [...KNOWN_UNMEASURED.keys()].sort(),
      '自有 CDN 图片的尺寸来源必须与 KNOWN_UNMEASURED 一致：多出的路径说明清单漏收，缺少的登记说明问题已修、应删条目'
    );
  },

  'perf: width 被去掉时全量尺寸断言会失败（fixture，不改真产物）': () => {
    const tag = '<img src="https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/demo/a.webp" width="960" height="540" alt="">';
    const clean = withPageFixture(tag, (dir) => builtOwnCdnImages(dir));
    assert.equal(clean.images.length, 1, 'fixture 里应扫到 1 张自有 CDN 图片');
    assert.deepEqual(missingDimensions(clean.images), []);

    // Same page with one attribute removed: the full-scan predicate must bite.
    const broken = withPageFixture(tag.replace(/ width="\d+"/, ''), (dir) => builtOwnCdnImages(dir));
    const bad = missingDimensions(broken.images);
    assert.equal(bad.length, 1, '删掉 width 必须被判为缺尺寸');
    assert.deepEqual(bad[0].missing, ['width="null"']);
  },

  'perf: 共享分类树 JSON 存在且可解析': () => {
    const m = metrics();
    if (!m.publicExists) return;
    const treePath = path.join(__dirname, '..', 'public', 'assets', 'data', 'category-tree.json');
    assert.ok(fs.existsSync(treePath), '缺少 public/assets/data/category-tree.json');
    const tree = JSON.parse(fs.readFileSync(treePath, 'utf8'));
    assert.ok(Array.isArray(tree) && tree.length > 0, '分类树为空');
  },

  'delivery: the Three.js entry referenced by the built article is published': () => {
    const publicDir = path.join(__dirname, '..', 'public');
    const article = path.join(publicDir, 'determinant-linear-algebra.html');
    if (!fs.existsSync(article)) return; // Run after build, as in CI.
    const html = fs.readFileSync(article, 'utf8');
    const entry = html.match(/\bdata-threejs-demo="([^"]+)"/);
    assert.ok(entry, 'The determinant lesson is missing the Three.js entry');
    assert.ok(fs.existsSync(path.join(publicDir, entry[1])), `Missing published Three.js entry: ${entry[1]}`);
  },

  'perf: analyzeImgTags 豁免 >1600px 的 .svg，但仍拦截无 srcset 的 >1600px 位图': () => {
    const svgOnly = analyzeImgTags(
      '<img src="reports/x/assets/arch.drawio.svg" width="1780" height="830" alt="arch">'
    );
    assert.deepEqual(svgOnly.largeWithoutSrcset, []);

    const svgWithQuery = analyzeImgTags(
      '<img src="media/images/demo/arch.svg?v=2" width="1920" height="1080" alt="arch">'
    );
    assert.deepEqual(svgWithQuery.largeWithoutSrcset, []);

    const largeWebp = analyzeImgTags(
      '<img src="media/images/demo/fig.webp" width="1780" height="830" alt="fig">'
    );
    assert.equal(largeWebp.largeWithoutSrcset.length, 1);
    assert.match(largeWebp.largeWithoutSrcset[0], /fig\.webp \(0 candidates\)/);

    const largeWebpWithSrcset = analyzeImgTags(
      '<img src="media/images/demo/fig.webp" srcset="media/images/demo/fig.w960.webp 960w, media/images/demo/fig.webp 1780w" width="1780" height="830" alt="fig">'
    );
    assert.deepEqual(largeWebpWithSrcset.largeWithoutSrcset, []);
  },

  'detect: hasCodeBlock 只认带 language- 的代码块': () => {
    assert.equal(hasCodeBlock('<pre><code class="language-js">x</code></pre>'), true);
    assert.equal(hasCodeBlock('<pre><code>x</code></pre>'), false);
    assert.equal(hasCodeBlock('<p>no code</p>'), false);
  },

  'detect: hasMathMarkup 忽略 head/script 内容': () => {
    assert.equal(hasMathMarkup('<p>价格 5 元，共 10 元</p>'), false);
    assert.equal(hasMathMarkup('<p>只有一个 $ 符号</p>'), false);
    assert.equal(hasMathMarkup('<p>公式 $E=mc^2$ 成立</p>'), true);
    assert.equal(hasMathMarkup('<p>块级 $$\\int_0^1 x dx$$</p>'), true);
    assert.equal(hasMathMarkup('<script>var a = "$x$";</script>'), false);
    assert.equal(hasMathMarkup('<head><style>.a{content:"$x$"}</style></head><p>无数学</p>'), false);
  },
};

module.exports = { tests, name: 'perf-budget', missingDimensions, KNOWN_UNMEASURED };
