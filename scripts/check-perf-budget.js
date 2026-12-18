#!/usr/bin/env node
/**
 * Delivery performance budget inspection.
 *
 *   node scripts/check-perf-budget.js --report    # baseline report (markdown)
 *   node scripts/check-perf-budget.js --check     # assertions, exit 1 on violation
 *   node scripts/check-perf-budget.js --json      # machine-readable metrics
 *
 * Reads only build output (public/). Never touches sources.
 *
 * Budget constants live in BUDGETS so tests and docs share one source of truth.
 *
 * The gzip figures this script compares against those budgets come from the zlib
 * bundled with whichever Node runs it (`zlib.gzipSync(buf, { level: 6 })`), not
 * from a pinned compressor. CI pins node 20 and local shells can be v22 or v24;
 * see BAND for what that costs and why the ratchet carries a dead band.
 */

const fs = require('fs');
const path = require('path');
const zlib = require('zlib');
const crypto = require('crypto');

const ROOT = path.resolve(__dirname, '..');
const PUBLIC_DIR = path.join(ROOT, 'public');

const BUDGETS = {
  // Whole-page ceiling. Content-heavy pages (dense multi-paper digests, long
  // tables) are exempted individually via data/perf-heavy-pages.txt and are
  // still bound by chromeGzipBytes below.
  pageGzipBytes: 40 * 1024,
  indexGzipBytes: 15 * 1024,
  // Everything that is not article body: head, nav, sidebar, footer, scripts.
  // This is the number the performance work actually controls.
  chromeGzipBytes: 12 * 1024,
  singleImageBytes: 2 * 1024 * 1024,
  totalPublicBytes: 1024 * 1024 * 1024,
  // Longest acceptable exemption list; it must shrink, not grow.
  maxHeavyPages: 60,
  thirdPartyAllowlist: [
    // Runtime libraries served by the build
    'cdn.jsdelivr.net',
    // Content embeds that pages opt into (video/slides) and author-chosen webfonts
    'player.bilibili.com',
    'www.youtube.com',
    'docs.google.com',
    'viewer.diagrams.net',
    'upload.wikimedia.org',
    'fonts.googleapis.com',
    'fonts.gstatic.com',
  ],
};

/**
 * 迟滞带宽度。棘轮（data/perf-heavy-pages.txt 的删除判决）只在这条带之外翻动。
 *
 * 为什么不能取 0：门禁比的是运行时自带 zlib 的输出，每个 Node 大版本带一份
 * 不同的 zlib 实现，所以同一个文件、同一份产物量出来的字节数并不相同。实测
 * 同一个 dsp-dft-and-fft.html（sha1=b75532b17164，原始 170097 B，level 6）：
 *
 *   Node v22.23.2（/opt/homebrew/bin/node）→ 40772 B，在 40960 B 预算之下
 *   Node v24.19.0（pi 工具链）              → 41524 B，在预算之上
 *
 * 两者相差 1.8%，也就是 752 B。BAND=0 时这个页面在 v22 下被判为「已达标，请
 * 删除」，在 v24 下被判为「超预算但已登记」，判决只取决于谁跑了脚本。取 0.02
 * 后带内（预算 ±2%）两种判决都不下，跨运行时的差异不再翻转棘轮；代价是页面的
 * 真实体积要越过 2% 才影响判决，对 40KB 预算是 819 B。
 *
 * 这个差异与构建缓存、并发或测量时机无关，纯粹是 zlib 版本不同。
 */
const BAND = 0.02;

const MATHJAX_MARKER = 'mathjax@3/es5/tex-svg';
const HEAVY_PAGES_FILE = path.join(ROOT, 'data', 'perf-heavy-pages.txt');
const PRISM_MARKER = 'prismjs@1.29.0';

const KB = 1024;

function walk(dir, filter, out = []) {
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full, filter, out);
    else if (entry.isFile() && (!filter || filter(full))) out.push(full);
  }
  return out;
}

function rel(p) {
  return path.relative(PUBLIC_DIR, p).replace(/\\/g, '/');
}

/** Only the site homepage gets the tighter budget; listing pages are normal pages. */
function pageTier(relPath) {
  return relPath === 'index.html' ? 'index' : 'page';
}

/**
 * Domains the browser actually *loads* resources from.
 * Plain <a href="https://arxiv.org/..."> citations are hyperlinks, not loads,
 * so only resource-bearing attributes count: src=*, <link href>, preconnect/dns-prefetch.
 */
function extractExternalDomains(html) {
  const domains = new Set();
  const add = (url) => {
    try {
      const { host } = new URL(url);
      if (host) domains.add(host);
    } catch (_) {
      /* ignore malformed URLs */
    }
  };

  for (const m of html.matchAll(/\bsrc="(https?:\/\/[^"]+)"/g)) add(m[1]);
  for (const m of html.matchAll(/\bdata-src="(https?:\/\/[^"]+)"/g)) add(m[1]);
  for (const m of html.matchAll(/<link\b[^>]*\bhref="(https?:\/\/[^"]+)"[^>]*>/g)) add(m[1]);
  for (const m of html.matchAll(/\bsrcset="([^"]+)"/g)) {
    for (const part of m[1].split(',')) {
      const u = part.trim().split(/\s+/)[0];
      if (/^https?:\/\//.test(u)) add(u);
    }
  }
  return [...domains];
}

const { hasCodeBlock, hasMathMarkup } = require('../lib/asset-detect');

function analyzeImgTags(html) {
  const stats = { count: 0, withLazy: 0, withWidthHeight: 0, withSrcset: 0, missingDims: [], unmeasurable: [], largeWithoutSrcset: [] };
  const re = /<img\b[^>]*>/gi;
  let m;
  while ((m = re.exec(html)) !== null) {
    const tag = m[0];
    stats.count++;
    if (/loading="lazy"/i.test(tag)) stats.withLazy++;
    const src = (tag.match(/\bsrc="([^"]*)"/i) || [])[1] || '(no src)';
    if (/\bwidth="\d+"/i.test(tag) && /\bheight="\d+"/i.test(tag)) stats.withWidthHeight++;
    else {
      // External or missing files have no knowable intrinsic size; report them
      // separately from "local image that should have been annotated".
      const local = src.startsWith('media/') || src.startsWith('./media/');
      const localPath = local ? path.join(PUBLIC_DIR, src.replace(/^\.\//, '')) : null;
      if (!local || !fs.existsSync(localPath)) stats.unmeasurable.push(src);
      else stats.missingDims.push(src);
    }
    const srcsetMatch = /\bsrcset="([^"]*)"/i.exec(tag);
    if (srcsetMatch) stats.withSrcset++;
    const widthMatch = /\bwidth="(\d+)"/i.exec(tag);
    // Raster images wider than the largest derivative must ship multiple candidates;
    // vector SVGs (.svg / .drawio.svg) do not produce raster srcset variants.
    if (widthMatch && Number(widthMatch[1]) > 1600 && !/\.svg(?:$|[?#])/i.test(src)) {
      const candidates = srcsetMatch ? srcsetMatch[1].split(',').filter(Boolean).length : 0;
      if (candidates < 2) {
        stats.largeWithoutSrcset.push(`${src} (${candidates} candidates)`);
      }
    }
  }
  return stats;
}

/**
 * Split a page into article content and site chrome.
 * Content runs from the body container to the site footer; everything else
 * (head, nav, sidebar, footer, scripts) is chrome.
 */
function splitChrome(html) {
  const start = /<div class="(?:wrap|main-content)"/.exec(html);
  const end = html.indexOf('<footer class="site-footer">');
  if (!start || end < 0 || end <= start.index) return null;
  return { content: html.slice(start.index, end), chrome: html.slice(0, start.index) + html.slice(end) };
}

function readHeavyPages() {
  if (!fs.existsSync(HEAVY_PAGES_FILE)) return [];
  return fs
    .readFileSync(HEAVY_PAGES_FILE, 'utf8')
    .split('\n')
    .map((line) => line.replace(/#.*/, '').trim())
    .filter(Boolean);
}

function gzipSize(buf) {
  return zlib.gzipSync(buf, { level: 6 }).length;
}

/**
 * A partial public/ (an image-derivative cache restored by CI, say) must never
 * be mistaken for a build: treat the directory as absent unless the outputs that
 * only a completed build can produce are present.
 */
function isBuilt() {
  return (
    fs.existsSync(path.join(PUBLIC_DIR, 'index.html')) &&
    fs.existsSync(path.join(PUBLIC_DIR, 'assets', 'data', 'category-tree.json'))
  );
}

function collectMetrics() {
  const metrics = {
    generatedAt: new Date().toISOString(),
    publicExists: isBuilt(),
    budgets: BUDGETS,
    totalBytes: 0,
    totalFiles: 0,
    pages: [],
    images: [],
    categoryTree: null,
    thirdParty: {},
    imagesByExt: {},
  };

  if (!metrics.publicExists) return metrics;

  const allFiles = walk(PUBLIC_DIR);
  metrics.totalFiles = allFiles.length;
  for (const f of allFiles) {
    const size = fs.statSync(f).size;
    metrics.totalBytes += size;
    const ext = path.extname(f).toLowerCase();
    metrics.imagesByExt[ext] = (metrics.imagesByExt[ext] || 0) + size;
  }

  const treePath = path.join(PUBLIC_DIR, 'assets', 'data', 'category-tree.json');
  if (fs.existsSync(treePath)) {
    metrics.categoryTree = {
      bytes: fs.statSync(treePath).size,
      gzipBytes: gzipSize(fs.readFileSync(treePath)),
    };
  }

  const htmlFiles = walk(PUBLIC_DIR, (f) => f.endsWith('.html'));

  for (const file of htmlFiles) {
    const buf = fs.readFileSync(file);
    const html = buf.toString('utf8');
    const r = rel(file);
    const domains = extractExternalDomains(html);
    const imgs = analyzeImgTags(html);
    const split = splitChrome(html);

    for (const d of domains) {
      if (!metrics.thirdParty[d]) metrics.thirdParty[d] = { pages: 0 };
      metrics.thirdParty[d].pages++;
    }

    metrics.pages.push({
      path: r,
      tier: pageTier(r),
      bytes: buf.length,
      gzipBytes: gzipSize(buf),
      externalDomains: domains,
      hasDataTree: html.includes('data-tree='),
      hasCategoryTreeJson: html.includes('category-tree.json'),
      hasMathJax: html.includes(MATHJAX_MARKER),
      hasMathMarkup: hasMathMarkup(html),
      hasPrism: html.includes(PRISM_MARKER),
      hasCodeBlock: hasCodeBlock(html),
      hasCategoryBrowser: html.includes('id="category-nav"'),
      contentGzipBytes: split ? gzipSize(Buffer.from(split.content, 'utf8')) : null,
      chromeGzipBytes: split ? gzipSize(Buffer.from(split.chrome, 'utf8')) : null,
      imgs,
    });
  }

  metrics.pages.sort((a, b) => b.gzipBytes - a.gzipBytes);

  for (const f of walk(PUBLIC_DIR, (p) => /\.(webp|png|jpe?g|gif|avif|svg)$/i.test(p))) {
    metrics.images.push({ path: rel(f), bytes: fs.statSync(f).size });
  }
  metrics.images.sort((a, b) => b.bytes - a.bytes);

  return metrics;
}

function fmtBytes(n) {
  if (n < KB) return `${n} B`;
  if (n < KB * KB) return `${(n / KB).toFixed(1)} KB`;
  if (n < KB * KB * KB) return `${(n / KB / KB).toFixed(1)} MB`;
  return `${(n / KB / KB / KB).toFixed(2)} GB`;
}

function reportMarkdown(metrics) {
  const lines = [];
  const totalPages = metrics.pages.length;
  const gzTotal = metrics.pages.reduce((a, p) => a + p.gzipBytes, 0);
  const sum = (key) => metrics.pages.reduce((a, p) => a + (p[key] || 0), 0);

  lines.push('| 指标 | 数值 |');
  lines.push('|---|---|');
  lines.push(`| 页面数 | ${totalPages} |`);
  lines.push(`| 产物总大小 | ${fmtBytes(metrics.totalBytes)} (${metrics.totalFiles} 文件) |`);
  lines.push(`| HTML 总量 | ${fmtBytes(metrics.pages.reduce((a, p) => a + p.bytes, 0))} |`);
  lines.push(`| HTML 总量（gzip） | ${fmtBytes(gzTotal)} |`);
  lines.push(`| 单页 gzip 中位/最大 | ${fmtBytes(median(metrics.pages.map((p) => p.gzipBytes)))} / ${fmtBytes(metrics.pages[0] ? metrics.pages[0].gzipBytes : 0)} |`);
  lines.push(`| 超 40KB gzip 的页面 | ${metrics.pages.filter((p) => p.gzipBytes > BUDGETS.pageGzipBytes).length} |`);
  lines.push(`| 含内联分类树（data-tree）的页面 | ${metrics.pages.filter((p) => p.hasDataTree).length} |`);
  lines.push(`| 加载 MathJax 的页面 | ${sum('hasMathJax')} / 其中正文无数学 ${metrics.pages.filter((p) => p.hasMathJax && !p.hasMathMarkup).length} |`);
  lines.push(`| 加载 Prism 的页面 | ${sum('hasPrism')} / 其中无代码块 ${metrics.pages.filter((p) => p.hasPrism && !p.hasCodeBlock).length} |`);
  lines.push(`| 分类树共享 JSON | ${metrics.categoryTree ? `${fmtBytes(metrics.categoryTree.bytes)}（gzip ${fmtBytes(metrics.categoryTree.gzipBytes)}）` : '不存在（仍为内联）'} |`);
  lines.push('');
  lines.push('### 图片');
  lines.push('');
  lines.push('| 指标 | 数值 |');
  lines.push('|---|---|');
  const imgTotal = metrics.images.reduce((a, i) => a + i.bytes, 0);
  lines.push(`| 图片文件数 | ${metrics.images.length} |`);
  lines.push(`| 图片总量 | ${fmtBytes(imgTotal)} |`);
  lines.push(`| 单图 >2MB | ${metrics.images.filter((i) => i.bytes > BUDGETS.singleImageBytes).length} |`);
  const totalImgTags = metrics.pages.reduce((a, p) => a + p.imgs.count, 0);
  const lazyTags = metrics.pages.reduce((a, p) => a + p.imgs.withLazy, 0);
  const whTags = metrics.pages.reduce((a, p) => a + p.imgs.withWidthHeight, 0);
  const srcsetTags = metrics.pages.reduce((a, p) => a + p.imgs.withSrcset, 0);
  lines.push(`| img 标签 | ${totalImgTags}（lazy ${lazyTags}，width+height ${whTags}，srcset ${srcsetTags}） |`);
  lines.push('');
  lines.push('### 第三方域名');
  lines.push('');
  if (!Object.keys(metrics.thirdParty).length) lines.push('- 无');
  else {
    lines.push('| 域名 | 引用页面数 | 在白名单内 |');
    lines.push('|---|---|---|');
    for (const [domain, info] of Object.entries(metrics.thirdParty).sort((a, b) => b[1].pages - a[1].pages)) {
      lines.push(`| ${domain} | ${info.pages} | ${BUDGETS.thirdPartyAllowlist.includes(domain) ? '是' : '否'} |`);
    }
  }
  lines.push('');
  lines.push('### gzip 最大的 10 个页面');
  lines.push('');
  lines.push('| 页面 | gzip | 原始 |');
  lines.push('|---|---|---|');
  for (const p of metrics.pages.slice(0, 10)) {
    lines.push(`| ${p.path} | ${fmtBytes(p.gzipBytes)} | ${fmtBytes(p.bytes)} |`);
  }
  return lines.join('\n');
}

/** True when some rule whose selector list contains a bare `img` sets height: auto. */
function imgRuleAllowsAutoHeight(css) {
  for (const match of css.matchAll(/([^{}]+)\{([^}]*)\}/g)) {
    const selectors = match[1].split(',').map((part) => part.trim().toLowerCase());
    if (!selectors.includes('img')) continue;
    if (/height:\s*auto/i.test(match[2])) return true;
  }
  return false;
}

function median(nums) {
  if (!nums.length) return 0;
  const s = [...nums].sort((a, b) => a - b);
  return s[Math.floor(s.length / 2)];
}

/**
 * Returns { errors: [], warnings: [], skipped: [] }.
 * `options.heavyPages` 覆盖豁免清单，供单元测试用构造的 metrics 验收棘轮；
 * 不传时读 data/perf-heavy-pages.txt。
 */
function runChecks(metrics, budgets = BUDGETS, options = {}) {
  const errors = [];
  const warnings = [];
  const skipped = [];

  if (!metrics.publicExists) {
    skipped.push('public/ 未构建或不完整，跳过全部断言（先运行 node build.js）');
    return { errors, warnings, skipped };
  }
  if (!metrics.pages.length) {
    skipped.push('public/ 中没有 HTML 页面，跳过页面级断言');
  }

  // 1a. 站点模板开销（正文以外的一切）：每一页都必须满足
  let unmeasured = 0;
  for (const p of metrics.pages) {
    if (p.chromeGzipBytes === null) { unmeasured++; continue; }
    if (p.chromeGzipBytes > budgets.chromeGzipBytes) {
      errors.push(`页面模板开销超预算：${p.path} ${fmtBytes(p.chromeGzipBytes)} > ${fmtBytes(budgets.chromeGzipBytes)}`);
    }
  }
  if (unmeasured) {
    // Redirect shells and standalone slide decks have no site chrome. That is only
    // acceptable while they stay small — otherwise unmeasurable means unchecked.
    const oversized = metrics.pages.filter((p) => p.chromeGzipBytes === null && p.gzipBytes > budgets.pageGzipBytes);
    for (const p of oversized) {
      errors.push(`页面无法切分正文/模板且超过 ${fmtBytes(budgets.pageGzipBytes)}：${p.path} ${fmtBytes(p.gzipBytes)}`);
    }
    warnings.push(`${unmeasured} 个页面无站点模板标记（重定向页/独立 slide 页），按体积上限兜底校验`);
  }

  // 1b. 单页总体积：正文特重的页面走豁免清单
  const heavyPages = options.heavyPages ? [...options.heavyPages] : readHeavyPages();
  const heavySet = new Set(heavyPages);
  if (heavyPages.length > budgets.maxHeavyPages) {
    errors.push(`正文特重页面豁免清单过长：${heavyPages.length} 条 > ${budgets.maxHeavyPages}`);
  }
  // 两个判决之间留一条 BAND 宽的迟滞带：非豁免页越过预算才报超，豁免页落到
  // 预算 × (1 - BAND) 之下才报「已达标」。带内的页面两种判决都不下，于是不同
  // zlib 实现带来的 ~2% 漂移不会让同一份产物在两个运行时之间来回翻（见 BAND）。
  const ratchetFloor = budgets.pageGzipBytes * (1 - BAND);
  for (const p of metrics.pages) {
    const budget = p.tier === 'index' ? budgets.indexGzipBytes : budgets.pageGzipBytes;
    const exempt = heavySet.has(p.path);
    if (!exempt && p.gzipBytes > budget) {
      errors.push(`页面 gzip 超预算：${p.path} ${fmtBytes(p.gzipBytes)} > ${fmtBytes(budget)}（如属正文特重页，登记到 data/perf-heavy-pages.txt）`);
    }
    if (exempt && p.tier !== 'index' && p.gzipBytes < ratchetFloor) {
      errors.push(
        `豁免清单里有已达标页面，请删除：${p.path} ${fmtBytes(p.gzipBytes)} < ${fmtBytes(ratchetFloor)}` +
          `（已低于预算 ${fmtBytes(budgets.pageGzipBytes)} 的 ${BAND * 100}% 迟滞带，见 BAND 注释）`
      );
    }
  }
  for (const listed of heavyPages) {
    if (!metrics.pages.some((p) => p.path === listed)) {
      errors.push(`豁免清单指向不存在的页面：${listed}`);
    }
  }

  // 2. 第三方域名白名单
  for (const [domain, info] of Object.entries(metrics.thirdParty)) {
    if (!budgets.thirdPartyAllowlist.includes(domain)) {
      errors.push(`第三方域名不在白名单：${domain}（${info.pages} 个页面引用）`);
    }
  }

  // 3. 分类树单份交付
  for (const p of metrics.pages) {
    if (p.hasDataTree) errors.push(`页面内联了分类树 data-tree：${p.path}`);
    if (p.hasCategoryBrowser && !p.hasCategoryTreeJson) {
      errors.push(`页面有分类浏览器但未引用共享分类数据：${p.path}`);
    }
  }
  if (metrics.pages.some((p) => p.hasCategoryBrowser) && !metrics.categoryTree) {
    errors.push('缺少 assets/data/category-tree.json');
  }

  // 4. 重型脚本按需注入
  for (const p of metrics.pages) {
    if (p.hasPrism && !p.hasCodeBlock) errors.push(`无代码块页面加载了 Prism：${p.path}`);
    if (p.hasMathJax && !p.hasMathMarkup) errors.push(`无数学内容页面加载了 MathJax：${p.path}`);
  }

  // 5. 图片属性完整性
  const missingDims = [];
  const unmeasurable = [];
  for (const p of metrics.pages) {
    for (const src of p.imgs.missingDims) missingDims.push(`${p.path} → ${src}`);
    for (const src of p.imgs.unmeasurable) unmeasurable.push(src);
  }
  const uniqueUnmeasurable = [...new Set(unmeasurable)];
  if (uniqueUnmeasurable.length) {
    warnings.push(`${uniqueUnmeasurable.length} 个 <img> 指向外部地址或不存在的文件，无法标注尺寸（内容侧问题）：${uniqueUnmeasurable.slice(0, 5).join('; ')}`);
  }
  if (missingDims.length) {
    errors.push(`${missingDims.length} 个 <img> 缺少 width/height，例：${missingDims.slice(0, 3).join('; ')}`);
  }

  // 5b. 大图必须有响应式候选源
  const largeNoSrcset = [];
  for (const p of metrics.pages) {
    for (const entry of p.imgs.largeWithoutSrcset) largeNoSrcset.push(`${p.path} → ${entry}`);
  }
  if (largeNoSrcset.length) {
    errors.push(`${largeNoSrcset.length} 个 >1600px 图片缺少多档 srcset，例：${largeNoSrcset.slice(0, 3).join('; ')}`);
  }

  // 5c. 尺寸属性只有在 CSS 允许高度自适应时才是 CLS 提示，否则会固定高度造成拉伸
  const pagesWithDims = metrics.pages.filter((p) => p.imgs.withWidthHeight > 0);
  if (pagesWithDims.length) {
    const cssPath = path.join(PUBLIC_DIR, 'assets', 'css', 'hugo-theme.css');
    const css = fs.existsSync(cssPath) ? fs.readFileSync(cssPath, 'utf8').replace(/\/\*[\s\S]*?\*\//g, '') : '';
    if (!imgRuleAllowsAutoHeight(css)) {
      errors.push(
        `主题 CSS 缺少 img { height: auto }：${pagesWithDims.length} 个页面带固有尺寸属性，` +
        '缺少该规则时浏览器会把属性高度当成固定高度，图片被纵向拉伸'
      );
    }
  }

  // 6. 单图体积
  for (const img of metrics.images) {
    if (img.bytes > budgets.singleImageBytes) {
      errors.push(`单图超 2MB：${img.path} ${fmtBytes(img.bytes)}`);
    }
  }

  // 7. 产物总体积
  if (metrics.totalBytes > budgets.totalPublicBytes) {
    errors.push(`产物总体积超限：${fmtBytes(metrics.totalBytes)} > ${fmtBytes(budgets.totalPublicBytes)}`);
  }

  return { errors, warnings, skipped };
}

function main() {
  const args = process.argv.slice(2);
  const metrics = collectMetrics();

  if (args.includes('--json')) {
    process.stdout.write(JSON.stringify(metrics, null, 2));
    return;
  }

  if (args.includes('--check')) {
    const { errors, warnings, skipped } = runChecks(metrics);
    for (const s of skipped) console.log(`⏭  ${s}`);
    for (const w of warnings) console.log(`⚠  ${w}`);
    if (errors.length) {
      console.error(`\n❌ 性能门禁失败（${errors.length} 项）：\n`);
      for (const e of errors) console.error(`  - ${e}`);
      process.exit(1);
    }
    if (!skipped.length) console.log('✅ 性能门禁通过');
    return;
  }

  console.log(reportMarkdown(metrics));
}

if (require.main === module) main();

module.exports = { BUDGETS, BAND, collectMetrics, runChecks, reportMarkdown, fmtBytes, analyzeImgTags, hasMathMarkup, hasCodeBlock };
