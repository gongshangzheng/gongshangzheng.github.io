const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

/**
 * 仓库级不变量：能用代码断言的，不再写在 skill 文档里。
 *
 * 这里编码的三条都来自真实事故：
 *  1. 相对 `media/...` 引用必须指向仓内真实存在的文件。2026-12-09 媒体从
 *     jsDelivr 图床回到本仓 media/ 之前，这条是反的（相对引用一律死链，欠账登记在
 *     data/known-relative-media-refs.txt）；现在登记表已删，只留「不许有死链」。
 *  2. 媒体仓改名为 assets 后，旧仓名不得在内容里复现（2026-12-08 改名）。
 *  3. 页面里不得留下 Mac 绝对路径（daily-history 曾把 /Users/... 写进正文）。
 *
 * 债单模式（ratchet）：集合必须与文件完全相等。新引用让它失败，修好一处却没
 * 从债单删掉也让失败——两边都逼着债单缩小。
 * 更新 Mac 路径债单：UPDATE_ALLOWLIST=1 node tests/run.js（只应在本轮确实修好时使用）。
 */

const ROOT = path.join(__dirname, '..');
const PAGES = path.join(ROOT, 'src', 'pages');
const MAC_ALLOWLIST = path.join(ROOT, 'data', 'known-mac-paths.txt');

const PAGE_EXT = new Set(['.html', '.md', '.org']);

function walk(dir, out = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full, out);
    else if (PAGE_EXT.has(path.extname(entry.name))) out.push(full);
  }
  return out;
}

/** 相对媒体引用：属性、frontmatter 的 audio_src、markdown 图片、org 链接。 */
const PATTERNS = [
  /\b(?:src|href|data-src|poster)="(?:\.\/)?(media\/[^"]+)"/g,
  /^\s*audio_src:\s*"?(?:\.\/)?(media\/[^"\s]+)"?/gm,
  /!\[[^\]]*\]\((?:\.\/)?(media\/[^)\s]+)\)/g,
  /\[\[file:(?:\.\/)?(media\/[^\]]+)\]\]/g,
];

function collectRelativeMediaRefs() {
  const refs = new Map();
  for (const file of walk(PAGES)) {
    const body = fs.readFileSync(file, 'utf8');
    for (const re of PATTERNS) {
      re.lastIndex = 0;
      let m;
      while ((m = re.exec(body)) !== null) {
        if (!refs.has(m[1])) refs.set(m[1], path.relative(ROOT, file));
      }
    }
  }
  return refs;
}



function collectMacPaths() {
  const hits = new Map();
  for (const file of walk(PAGES)) {
    const body = fs.readFileSync(file, 'utf8');
    const m = body.match(/\/Users\/[A-Za-z][^\s`"'<>)]*/);
    if (m) hits.set(path.relative(ROOT, file), m[0]);
  }
  return hits;
}

function readSimpleList(file) {
  if (!fs.existsSync(file)) return new Set();
  return new Set(
    fs.readFileSync(file, 'utf8').split('\n').map((l) => l.trim()).filter((l) => l && !l.startsWith('#')),
  );
}

function writeSimpleList(file, header, items) {
  fs.writeFileSync(file, [...header, ...items.slice().sort(), ''].join('\n'));
}

function collectPagesWith(pattern) {
  const hits = [];
  for (const file of walk(PAGES)) {
    const body = fs.readFileSync(file, 'utf8');
    if (pattern.test(body)) hits.push(path.relative(ROOT, file));
    pattern.lastIndex = 0;
  }
  return hits;
}

const refs = collectRelativeMediaRefs();

const tests = {
  '相对 media 引用：每一条都指向仓内真实存在的文件': () => {
    // 2026-12-09 媒体回到本仓 media/：相对引用不再是欠账，而是正确写法。
    // 这条不变量的意思随之反过来：不能有指向不存在文件的死链。
    const missing = [...refs.entries()]
      .filter(([rel]) => !fs.existsSync(path.join(ROOT, rel.split('#')[0].split('?')[0])))
      .sort((a, b) => a[0].localeCompare(b[0]));

    assert.deepEqual(
      missing.slice(0, 5).map(([rel, page]) => `${rel}   ← ${page}`),
      [],
      `${missing.length} 处相对 media 引用指向 media/ 下不存在的文件，例：\n` +
        missing.slice(0, 5).map(([rel, page]) => `    ${rel}   ← ${page}`).join('\n'),
    );
    assert.ok(refs.size > 1000, `只扫到 ${refs.size} 条相对 media 引用，扫描可能失效`);
  },


  '媒体仓旧名 images 不回流': () => {
    const hits = collectPagesWith(/gh\/gongshangzheng\/images@/);
    assert.deepEqual(hits, [], '媒体仓已改名为 assets，这些页面仍在引用旧仓名');
  },

  '外部脚本库不得走 CDN：mathjax 与 draw.io viewer 都在仓内': () => {
    // 2026-12-11 第三方运行库本地化（与 mermaid 同一策略）：CDN 一被墙页面就
    // 空白，本地化后零机制页面照旧零引用，有机制的页面全部从 assets/ 加载。
    for (const [rel, marker] of [
      ['assets/js/mathjax/tex-svg.js', 'MathJax 入口'],
      ['assets/js/mathjax/input/tex/extensions/autoload.js', 'MathJax 按需扩展'],
      ['assets/js/mathjax/output/svg/fonts/tex.js', 'MathJax SVG 字体数据'],
      ['assets/js/drawio-viewer/viewer-static.min.js', 'draw.io viewer'],
      ['assets/js/mermaid.min.js', 'mermaid'],
    ]) {
      assert.ok(fs.existsSync(path.join(ROOT, rel)), `${marker} 必须在仓内：${rel}`);
    }
    const config = JSON.parse(fs.readFileSync(path.join(ROOT, 'config.json'), 'utf8'));
    for (const dep of config.shortcode_deps) {
      for (const url of dep.cdn || []) {
        assert.ok(!/viewer\.diagrams\.net|mathjax/.test(url), `shortcode_deps[${dep.id}] 不得再引用 CDN：${url}`);
      }
    }
    // MathJax 注入路径（lib/generators/articles.js）不再产生 jsdelivr 引用。
    const articles = fs.readFileSync(path.join(ROOT, 'lib/generators/articles.js'), 'utf8');
    assert.ok(!articles.includes('cdn.jsdelivr.net/npm/mathjax'), 'articles.js 不得再引用 MathJax CDN');
  },

  '页面里的 Mac 绝对路径只剩登记的历史欠账': () => {
    const current = collectMacPaths();
    const allow = readSimpleList(MAC_ALLOWLIST);
    if (process.env.UPDATE_ALLOWLIST === '1') {
      writeSimpleList(MAC_ALLOWLIST, [
        '# 历史欠账：正文里仍写着本机绝对路径（/Users/...）的页面，只减不增',
        '# 换机器、换挂载点或线上都取不到这些路径。',
        '# 生成/更新：UPDATE_ALLOWLIST=1 node tests/run.js',
        '#',
      ], [...current.keys()]);
      return;
    }
    const added = [...current.keys()].filter((f) => !allow.has(f));
    const removed = [...allow].filter((f) => !current.has(f));
    assert.deepEqual(added, [], `这些页面新增了本机绝对路径：\n  ${added.map((f) => f + '  ' + current.get(f)).join('\n  ')}`);
    assert.deepEqual(removed, [], `这些页面已清干净，请从 data/known-mac-paths.txt 删掉：\n  ${removed.join('\n  ')}`);
  },
};

module.exports = { tests, name: 'repo-invariants' };
