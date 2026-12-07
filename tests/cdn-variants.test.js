/**
 * 变体生成脚本（scripts/build-cdn-variants.js）的测试。
 *
 * 全部同步用例：tests/run.js 直接调用 fn() 而不 await，异步用例的断言会漏检。
 * 因此生成逻辑被拆成纯函数（planVariants / diffVariants / mergeManifest），
 * CLI 行为则用 spawnSync 观察退出码与 stderr。
 */

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const { plannedVariantWidths, IMAGE_EXT, VARIANT_WIDTHS } = require('../lib/media-images');
const {
  planVariants,
  diffVariants,
  mergeManifest,
  formatSkipLine,
  parseArgs,
} = require('../scripts/build-cdn-variants');

const ROOT = path.join(__dirname, '..');
const SCRIPT = path.join(ROOT, 'scripts', 'build-cdn-variants.js');

function runScript(args) {
  return spawnSync(process.execPath, [SCRIPT, ...args], {
    cwd: ROOT,
    encoding: 'utf8',
    timeout: 120000,
  });
}

function tmpRoot(tag) {
  return fs.mkdtempSync(path.join(os.tmpdir(), `cdn-variants-${tag}-`));
}

function readDimsManifest() {
  const json = JSON.parse(fs.readFileSync(path.join(ROOT, 'data', 'media-dims.json'), 'utf8'));
  return new Map(Object.entries(json).map(([rel, dim]) => [rel, { width: dim[0], height: dim[1] }]));
}

/** 975 条宽图 + 若干单档图 + 1 张 SVG 的合成输入，档位分布只由尺寸决定。 */
function syntheticDims({ wide, medium, svg = 1 } = { wide: 975, medium: 478, svg: 1 }) {
  const dims = new Map();
  for (let i = 0; i < wide; i += 1) {
    // 长边都 >1600，但宽高比例不同：规则看的是长边，不看 width 或 height 谁是长边。
    dims.set(`media/images/synthetic/wide-${i}.webp`, i % 2 ? { width: 2400, height: 1200 } : { width: 1600, height: 2400 });
  }
  for (let i = 0; i < medium; i += 1) {
    dims.set(`media/images/synthetic/medium-${i}.webp`, { width: 1400, height: 900 });
  }
  for (let i = 0; i < svg; i += 1) {
    dims.set(`media/images/synthetic/vector-${i}.svg`, { width: 1400, height: 900 });
  }
  return dims;
}

const tests = {
  'planVariants: 975 条宽图各得 960/1600 两档，单档条目只有 960': () => {
    const dims = syntheticDims();
    const plan = planVariants({ dims, sizeOf: () => 64 * 1024, maxBytes: Infinity });

    assert.deepEqual(plan.distribution, { 960: 975 + 478, 1600: 975 });
    // SVG 没有派生图（IMAGE_EXT 不含 svg），478 + 975 条位图 = 候选图片数。
    assert.equal(plan.images.length, 975 + 478);
    assert.equal(plan.files.length, 975 * 2 + 478);
    assert.deepEqual(plan.skipped, []);
    for (const image of plan.images) {
      assert.deepEqual(image.widths, plannedVariantWidths(image.dim, VARIANT_WIDTHS));
    }
    const wideImage = plan.images.find((image) => image.rel.includes('wide-'));
    assert.deepEqual(wideImage.widths, [960, 1600]);
    const mediumImage = plan.images.find((image) => image.rel.includes('medium-'));
    assert.deepEqual(mediumImage.widths, [960]);
  },

  'planVariants: 与 data/media-dims.json 的档位逐条一致（不依赖 media/ 存在）': () => {
    const dims = readDimsManifest();
    const plan = planVariants({ dims, sizeOf: () => 1024, maxBytes: Infinity });
    assert.ok(dims.size > 1000, `媒体清单只有 ${dims.size} 条，清单可能没读全`);

    for (const image of plan.images) {
      assert.deepEqual(image.widths, plannedVariantWidths(image.dim, VARIANT_WIDTHS), image.rel);
    }
    const planned = [...dims].filter(([rel, dim]) => IMAGE_EXT.test(rel) && plannedVariantWidths(dim, VARIANT_WIDTHS).length > 0);
    assert.equal(plan.images.length, planned.length);
    assert.equal(plan.files.length, planned.reduce((sum, [rel, dim]) => sum + plannedVariantWidths(dim).length, 0));
    assert.equal(plan.distribution[960], plan.files.filter((f) => f.width === 960).length);
    assert.equal(plan.distribution[1600], plan.files.filter((f) => f.width === 1600).length);
  },

  'planVariants: --limit 只截前 n 条图片，且不影响档位': () => {
    const dims = syntheticDims({ wide: 10, medium: 10, svg: 0 });
    const full = planVariants({ dims, sizeOf: () => 1024, maxBytes: Infinity });
    const limited = planVariants({ dims, sizeOf: () => 1024, maxBytes: Infinity, limit: 3 });
    assert.equal(limited.images.length, 3);
    assert.equal(limited.files.length, limited.images.reduce((sum, image) => sum + image.widths.length, 0));
    assert.deepEqual(limited.images.map((i) => i.rel), full.images.slice(0, 3).map((i) => i.rel));
  },

  'planVariants: 源图超过体积上限时整条跳过并给出原因': () => {
    const dims = new Map([
      ['media/images/demo/big.webp', { width: 3000, height: 2000 }],
      ['media/images/demo/small.webp', { width: 3000, height: 2000 }],
    ]);
    // 用真实存在的临时小文件模拟 >20MB 源图：上限压到 8 字节即可触发同一条判断。
    const root = tmpRoot('oversize');
    try {
      const dir = path.join(root, 'media', 'images', 'demo');
      fs.mkdirSync(dir, { recursive: true });
      fs.writeFileSync(path.join(dir, 'big.webp'), Buffer.alloc(16, 1));
      fs.writeFileSync(path.join(dir, 'small.webp'), Buffer.alloc(4, 1));

      const plan = planVariants({ dims, mediaDir: path.join(root, 'media'), maxBytes: 8 });
      assert.deepEqual(plan.images.map((i) => i.rel), ['media/images/demo/small.webp']);
      assert.deepEqual(plan.files.map((f) => f.relOut), [
        'media/images/demo/small.w960.webp',
        'media/images/demo/small.w1600.webp',
      ]);
      assert.equal(plan.skipped.length, 1);
      assert.equal(plan.skipped[0].rel, 'media/images/demo/big.webp');
      assert.match(plan.skipped[0].reason, /超过单文件上限/);
      // stderr 行格式固定：SKIP <path> <reason>
      assert.match(formatSkipLine(plan.skipped[0].rel, plan.skipped[0].reason), /^SKIP media\/images\/demo\/big\.webp \S/);
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  'planVariants: 源图缺失时跳过而不是凭空规划': () => {
    const dims = new Map([['media/images/gone.webp', { width: 3000, height: 2000 }]]);
    const plan = planVariants({ dims, mediaDir: path.join(ROOT, 'media') });
    assert.deepEqual(plan.files, []);
    assert.equal(plan.skipped.length, 1);
    assert.match(plan.skipped[0].reason, /不在本地/);
  },

  'dry-run: 不写任何文件，退出码 0': () => {
    const root = tmpRoot('dryrun');
    try {
      const out = path.join(root, 'variants');
      const res = runScript(['--limit', '3', '--out', out]);
      assert.equal(res.status, 0, res.stderr);
      assert.match(res.stdout, /dry-run/);
      assert.ok(!fs.existsSync(out), 'dry-run 不应创建 --out 目录');
      assert.deepEqual(fs.readdirSync(root), [], 'dry-run 不应在输出目录旁留下任何文件');
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  '--check: 清单与产物一致时 exit 0，缺文件时 exit 1': () => {
    const root = tmpRoot('check');
    try {
      const out = path.join(root, 'variants');
      const manifestPath = path.join(root, 'media-variants.json');
      fs.mkdirSync(path.join(out, 'media', 'images', 'demo'), { recursive: true });
      fs.writeFileSync(path.join(out, 'media', 'images', 'demo', 'a.w960.webp'), 'x');
      fs.writeFileSync(path.join(out, 'media', 'images', 'demo', 'a.w1600.webp'), 'x');
      fs.writeFileSync(manifestPath, JSON.stringify({ 'media/images/demo/a.webp': [960, 1600] }, null, 1));

      const ok = runScript(['--check', '--out', out, '--manifest', manifestPath]);
      assert.equal(ok.status, 0, ok.stderr);
      assert.match(ok.stdout, /清单与产物一致/);

      fs.rmSync(path.join(out, 'media', 'images', 'demo', 'a.w1600.webp'));
      const missing = runScript(['--check', '--out', out, '--manifest', manifestPath]);
      assert.equal(missing.status, 1, '缺档位文件时必须 exit 1');
      assert.match(missing.stderr, /缺失 1 个/);
      assert.match(missing.stderr, /media\/images\/demo\/a\.w1600\.webp/);

      fs.writeFileSync(path.join(out, 'media', 'images', 'demo', 'a.w960.webp'), 'x');
      fs.writeFileSync(path.join(out, 'media', 'images', 'demo', 'b.w960.webp'), 'x');
      const extra = runScript(['--check', '--out', out, '--manifest', manifestPath]);
      assert.equal(extra.status, 1, '清单外的产物也算漂移');
      assert.match(extra.stderr, /多余 1 个/);
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  '清单: diffVariants 与 mergeManifest 的合并/删除语义': () => {
    const diff = diffVariants(
      { 'media/images/a.webp': [960, 1600], 'media/images/empty.webp': [] },
      ['media/images/a.w960.webp', 'media/images/stray.w960.webp']
    );
    assert.deepEqual(diff.missing, ['media/images/a.w1600.webp']);
    assert.deepEqual(diff.extra, ['media/images/stray.w960.webp']);
    assert.deepEqual(diff.schemaErrors, ['media/images/empty.webp：档位必须是升序非空数组']);

    const merged = mergeManifest(
      { 'media/images/keep.webp': [1600, 960], 'media/images/drop.webp': [960] },
      new Map([
        ['media/images/drop.webp', []],
        ['media/images/new.webp', [1600, 960]],
      ])
    );
    assert.deepEqual(merged, {
      'media/images/keep.webp': [960, 1600],
      'media/images/new.webp': [960, 1600],
    });
    assert.deepEqual(Object.keys(merged), Object.keys(merged).slice().sort(), '清单 key 必须有序');
  },

  'planVariants: --widths 只规划指定档位，--min-source-width 挡掉撑不满的源图': () => {
    const dims = syntheticDims({ wide: 975, medium: 10, svg: 0 });
    // 合成宽图一半是 2400×1200（宽 2400），一半是 1600×2400（宽 1600）：
    // 长边都过 1600，但按宽度缩放且 withoutEnlargement，后者撑不满 1600。
    const full = planVariants({ dims, widths: [1600], sizeOf: () => 1024, maxBytes: Infinity });
    assert.deepEqual(full.distribution, { 1600: 975 });
    assert.equal(full.files.length, 975);

    // 偶数下标是 1600×2400（宽 1600，挡掉），奇数下标是 2400×1200（宽 2400，保留）。
    const bounded = planVariants({ dims, widths: [1600], minSourceWidth: 1601, sizeOf: () => 1024, maxBytes: Infinity });
    assert.deepEqual(bounded.distribution, { 1600: 487 });
    assert.equal(bounded.images.length, 487);
    assert.ok(bounded.images.every((image) => image.dim.width >= 1601));
    assert.ok(bounded.files.every((file) => /^.+\.w1600\.webp$/.test(file.relOut)));
    assert.equal(bounded.skipped.length, 488);
    assert.ok(bounded.skipped.every((skip) => /最小源宽 1601/.test(skip.reason)));

    // 默认档位不变：不带 --widths 时仍然按 VARIANT_WIDTHS 两档规划。
    const twoBand = planVariants({ dims, sizeOf: () => 1024, maxBytes: Infinity });
    assert.deepEqual(twoBand.distribution, { 960: 985, 1600: 975 });
  },

  'parseArgs: --widths 收逗号分隔且去重升序，非法值报错；--min-source-width 不设时默认 0': () => {
    const opts = parseArgs(['--widths', '1600,960,1600', '--min-source-width', '1601']);
    assert.deepEqual(opts.widths, [960, 1600]);
    assert.equal(opts.minSourceWidth, 1601);

    const defaults = parseArgs([]);
    assert.deepEqual(defaults.widths, VARIANT_WIDTHS);
    assert.equal(defaults.minSourceWidth, 0);

    assert.throws(() => parseArgs(['--widths', '1600,wide']), /只收正整数/);
    assert.throws(() => parseArgs(['--widths', '']), /至少要有一个正整数|需要一个值/);
  },

  'dry-run: --widths 1600 时只报告 1600 档，不悄悄带上 960': () => {
    const root = tmpRoot('widths');
    try {
      const res = runScript(['--widths', '1600', '--min-source-width', '1601', '--out', path.join(root, 'variants')]);
      assert.equal(res.status, 0, res.stderr);
      assert.match(res.stdout, /目标档位\s+1600px/);
      assert.match(res.stdout, /档位分布\s+1600px：\d+/);
      assert.doesNotMatch(res.stdout, /960px/);
      assert.ok(!fs.existsSync(path.join(root, 'variants')), 'dry-run 不应创建 --out 目录');
    } finally {
      fs.rmSync(root, { recursive: true, force: true });
    }
  },

  'parseArgs/--check: 参数互斥时报错而不是静默跑': () => {
    const both = runScript(['--check', '--apply']);
    assert.equal(both.status, 1);
    assert.match(both.stderr, /不能同时使用/);

    const remote = runScript(['--remote']);
    assert.equal(remote.status, 1);
    assert.match(remote.stderr, /只能配合 --check/);
  },
};

module.exports = { tests, name: 'cdn-variants' };
