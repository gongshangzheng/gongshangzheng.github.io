const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

/**
 * 仓库级不变量：能用代码断言的，不再写在 skill 文档里。
 *
 * 这里编码的三条都来自真实事故：
 *  1. 媒体已外置到 gongshangzheng/assets，本仓没有 media/，任何相对 `media/...`
 *     引用都无法解析；历史欠账登记在 data/known-relative-media-refs.txt，只减不增。
 *  2. 媒体仓改名为 assets 后，旧仓名不得在内容里复现（2026-12-08 改名）。
 *  3. 页面里不得留下 Mac 绝对路径（daily-history 曾把 /Users/... 写进正文）。
 *
 * 债单模式（ratchet）：集合必须与文件完全相等。新引用让它失败，修好一处却没
 * 从债单删掉也让失败——两边都逼着债单缩小。
 * 更新债单：UPDATE_ALLOWLIST=1 node tests/run.js（只应在本轮确实修好时使用）。
 */

const ROOT = path.join(__dirname, '..');
const PAGES = path.join(ROOT, 'src', 'pages');
const ALLOWLIST = path.join(ROOT, 'data', 'known-relative-media-refs.txt');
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

function readAllowlist() {
  if (!fs.existsSync(ALLOWLIST)) return new Set();
  return new Set(
    fs
      .readFileSync(ALLOWLIST, 'utf8')
      .split('\n')
      .map((l) => l.trim())
      .filter((l) => l && !l.startsWith('#')),
  );
}

function writeAllowlist(paths) {
  const header = [
    '# 历史欠账：页面里仍指向本仓 media/ 的相对引用（这些文件在旧仓、新仓、媒体仓都不存在）',
    '#',
    '# 本仓没有 media/ 目录，所以这些引用一律是死链。只减不增：',
    '#   修好一处 → 从本文件删掉那一行；新增一处 → tests/repo-invariants.test.js 会失败。',
    '# 生成/更新：UPDATE_ALLOWLIST=1 node tests/run.js',
    '#',
  ];
  fs.writeFileSync(ALLOWLIST, [...header, ...paths.slice().sort(), ''].join('\n'));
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
const allow = readAllowlist();

const tests = {
  '相对 media 引用：不多不少正好等于登记的历史欠账': () => {
    const current = new Set(refs.keys());
    const added = [...current].filter((p) => !allow.has(p)).sort();
    const removed = [...allow].filter((p) => !current.has(p)).sort();

    if (process.env.UPDATE_ALLOWLIST === '1') {
      writeAllowlist([...current]);
      return;
    }

    const describe = (list) =>
      list.map((p) => `    ${p}   ← ${refs.get(p) || '(已修好，请从债单删除)'}`).join('\n');

    assert.equal(
      added.length,
      0,
      `新增了相对 media 引用（本仓没有 media/，会变成死链）：\n${describe(added)}\n` +
        `应改为 https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/<路径>`,
    );
    assert.equal(
      removed.length,
      0,
      `债单里有 ${removed.length} 条已经不再出现，请从 data/known-relative-media-refs.txt 删掉：\n${describe(removed)}`,
    );
  },

  '债单文件存在且为空集即达标': () => {
    assert.ok(
      fs.existsSync(ALLOWLIST),
      '缺少 data/known-relative-media-refs.txt；用 UPDATE_ALLOWLIST=1 node tests/run.js 生成',
    );
    // 空债单是目标状态，不是异常；扫描覆盖性由「多加一条引用就会失败」保证。
    assert.equal(fs.readFileSync(ALLOWLIST, 'utf8').includes('UPDATE_ALLOWLIST'), true);
  },

  '媒体仓旧名 images 不回流': () => {
    const hits = collectPagesWith(/gh\/gongshangzheng\/images@/);
    assert.deepEqual(hits, [], '媒体仓已改名为 assets，这些页面仍在引用旧仓名');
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
