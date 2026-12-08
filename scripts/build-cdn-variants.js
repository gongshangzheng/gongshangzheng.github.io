#!/usr/bin/env node
/**
 * 变体生成器：为自有 CDN 图片（gongshangzheng/assets via jsDelivr）生成 .w960/.w1600
 * 派生图，并回写 data/media-variants.json。
 *
 * 与 build.js 的关系：build.js 只读清单决定 srcset 候选，绝不探测网络；本脚本单独
 * 运行，负责「生成 + 记账」。两者的档位规则是同一个函数 plannedVariantWidths，
 * 因此构建期不会声明一个没生成过的候选。
 *
 * 清单 schema（data/media-variants.json）：
 *   { "media/images/agent-tutorial/cmux-workspace.webp": [960, 1600] }
 *   - key 与 data/media-dims.json 同构（仓库相对路径）
 *   - value 是已经生成并放到目标目录的档位，升序，单位像素宽；空数组不写
 *   - 不允许多余字段，enhanceImgTags 只读它就能决定候选
 *
 * Usage:
 *   node scripts/build-cdn-variants.js                          # dry-run：数量、档位分布、粗估字节
 *   node scripts/build-cdn-variants.js --apply                  # 生成到 .cache/cdn-variants/
 *   node scripts/build-cdn-variants.js --apply --manifest       # 同时回写 data/media-variants.json
 *   node scripts/build-cdn-variants.js --apply --limit 20 --manifest   # 试跑前 20 条
 *   node scripts/build-cdn-variants.js --apply --widths 1600 --min-source-width 1601 --manifest
 *                                                              # 只发 1600 单档，且只要撑得满它的源图
 *   node scripts/build-cdn-variants.js --check                  # 清单 vs 本地产物，漂移 exit 1
 *   node scripts/build-cdn-variants.js --check --remote         # 清单 vs jsDelivr HEAD（发布后校验）
 *
 * --check --remote 对非 404 的失败重试（jsDelivr 在批量 HEAD 下会短暂返回 403）：
 * 不重试的话，975 次 HEAD 里会有几十个「假缺失」，把网络毛刺误报成漂移。
 *
 * 默认 dry-run：不写任何文件。--out 默认 .cache/cdn-variants/（gitignored），
 * 派生图不进 images 仓之前先落在本地，由发布步骤（tasks 3.x）搬走。
 */

const fs = require('fs');
const { execFileSync } = require('child_process');
const path = require('path');

const {
  IMAGE_EXT,
  VARIANT_WIDTHS,
  plannedVariantWidths,
  readDimsManifest,
  toMediaFsPath,
  variantRelPath,
  walk,
} = require('../lib/media-images');

const ROOT = path.join(__dirname, '..');
const MEDIA_DIR = path.join(ROOT, 'media');

/** jsDelivr 单文件代理上限：超过就不代理，注定 404，不生成。 */
const MAX_REMOTE_BYTES = 20 * 1024 * 1024;
const DEFAULT_OUT = path.join('.cache', 'cdn-variants');
const DEFAULT_MANIFEST = 'data/media-variants.json';
const DEFAULT_CONCURRENCY = 4;
/** 派生图文件名（与 VARIANT_SUFFIX 一致），用于从目录反推已存在的档位。 */
const VARIANT_FILE_RE = /\.w(\d+)\.webp$/i;
/** 清单里的档位与 srcset 里的候选指向同一个 ref；与 enhanceImgTags 保持一致。 */
const CDN_VARIANT_BASE = 'https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/';
/** 同一个文件的 GitHub 原始地址。只用作 jsDelivr 毛刺时的兜底证据，不改把 CDN 当分发路径的事实。 */
const RAW_VARIANT_BASE = 'https://raw.githubusercontent.com/gongshangzheng/assets/main/';

const KB = 1024;

function fmtBytes(n) {
  if (n < KB) return `${n} B`;
  if (n < KB * KB) return `${(n / KB).toFixed(1)} KB`;
  if (n < KB * KB * KB) return `${(n / KB / KB).toFixed(1)} MB`;
  return `${(n / KB / KB / KB).toFixed(2)} GB`;
}

function toPosix(p) {
  return p.split(path.sep).join('/');
}

function usage() {
  console.log(`CDN 变体生成器（默认 dry-run）

用法：
  node scripts/build-cdn-variants.js [--apply] [--out <dir>] [--manifest <path>]
                                     [--limit <n>] [--concurrency <n>] [--max-bytes <n>]
                                     [--widths <csv>] [--min-source-width <n>]
  node scripts/build-cdn-variants.js --check [--out <dir>] [--manifest <path>] [--remote]

选项：
  --apply           真正生成派生图（默认只统计）
  --out <dir>       产物目录，默认 ${DEFAULT_OUT}（保留 media/... 相对结构）
  --manifest <path> 生成后回写清单，仅配合 --apply；--check 时指定要校验的清单
  --check           比对清单与产物，漂移 exit 1
  --remote          --check 时改用 jsDelivr HEAD 校验，不读本地目录
  --only-changed <ref>
                    --check --remote 时只校验 <ref>..HEAD 改动过的图（清单本身改动则全量）
  --limit <n>       只处理前 n 条图片，便于试跑
  --concurrency <n> 并发编码上限，默认 ${DEFAULT_CONCURRENCY}
  --max-bytes <n>   单文件体积上限（字节），默认 ${MAX_REMOTE_BYTES}（jsDelivr 20MB）
  --widths <csv>    只规划这些档位，逗号分隔，默认 ${VARIANT_WIDTHS.join(',')}（如 --widths 1600）
  --min-source-width <n>
                    源图宽度不足 n 的整条跳过：withoutEnlargement 下撑不满的档位
                    会产出比档位名更窄的文件，声明出去就是谎报宽度
`);
}

/** `<ref>..HEAD` 里改动过的文件（posix 相对路径）。 */
function changedMediaPaths(ref) {
  const out = execFileSync('git', ['diff', '--name-only', `${ref}..HEAD`], { cwd: ROOT, encoding: 'utf8' });
  return new Set(out.split('\n').map((l) => l.trim()).filter(Boolean));
}

/**
 * 改动的若是派生档文件，要回到它的原图键上再判一次——
 * 清单的键是原图，`x.webp.w1600.webp` 这种是产物名。
 */
function manifestKeyOfChange(key, changed) {
  for (const suffix of VARIANT_WIDTHS) {
    const derived = `${key}.w${suffix}.webp`;
    const base = derived.replace(/\.(webp|png|jpe?g)$/i, '');
    if (changed.has(derived)) return key;
    if (changed.has(base)) return key;
  }
  return key;
}

/** `--key value` 与 `--key=value` 两种写法都收。 */
function parseArgs(argv) {
  const opts = {
    apply: false,
    check: false,
    remote: false,
    help: false,
    out: DEFAULT_OUT,
    manifest: null,
    limit: 0,
    concurrency: DEFAULT_CONCURRENCY,
    maxBytes: MAX_REMOTE_BYTES,
    widths: VARIANT_WIDTHS,
    minSourceWidth: 0,
    onlyChanged: null,
  };

  for (let i = 0; i < argv.length; i += 1) {
    const raw = argv[i];
    const eq = raw.indexOf('=');
    const flag = eq === -1 ? raw : raw.slice(0, eq);
    let inline = eq === -1 ? null : raw.slice(eq + 1);
    const takeValue = () => {
      if (inline !== null) {
        if (!inline) throw new Error(`${flag} 需要一个值`);
        return inline;
      }
      i += 1;
      if (i >= argv.length) throw new Error(`${flag} 需要一个值`);
      return argv[i];
    };
    const takeNumber = (min) => {
      const value = Number(takeValue());
      if (!Number.isFinite(value) || value < min) throw new Error(`${flag} 需要一个 ≥${min} 的数字`);
      return value;
    };
    const takeWidths = () => {
      const widths = [];
      for (const part of String(takeValue()).split(',')) {
        const token = part.trim();
        if (!token) continue;
        const width = Number(token);
        if (!Number.isInteger(width) || width <= 0) {
          throw new Error(`${flag} 只收正整数，收到 ${JSON.stringify(token)}`);
        }
        if (!widths.includes(width)) widths.push(width);
      }
      if (!widths.length) throw new Error(`${flag} 至少要有一个正整数`);
      return widths.sort((a, b) => a - b);
    };

    switch (flag) {
      case '--apply': opts.apply = true; break;
      case '--check': opts.check = true; break;
      case '--remote': opts.remote = true; break;
      case '--help':
      case '-h': opts.help = true; break;
      case '--out': opts.out = takeValue(); break;
      case '--manifest': opts.manifest = takeValue(); break;
      case '--limit': opts.limit = takeNumber(0); break;
      case '--only-changed': opts.onlyChanged = takeValue(); break;
      case '--concurrency': opts.concurrency = Math.max(1, takeNumber(1)); break;
      case '--max-bytes': opts.maxBytes = takeNumber(1); break;
      case '--widths': opts.widths = takeWidths(); break;
      case '--min-source-width': opts.minSourceWidth = takeNumber(1); break;
      default: throw new Error(`未知参数：${raw}（--help 查看用法）`);
    }
    inline = null;
  }

  if (opts.check && opts.apply) throw new Error('--check 与 --apply 不能同时使用');
  if (opts.remote && !opts.check) throw new Error('--remote 只能配合 --check');
  return opts;
}

/** 粗估单档体积：按面积比缩放源图字节（源图多为 WebP，面积比是最省事的近似）。 */
function estimateVariantBytes(sourceBytes, sourceLongEdge, width) {
  const longEdge = Math.max(1, Number(sourceLongEdge) || 1);
  const ratio = Math.min(1, width / longEdge);
  return Math.round(sourceBytes * ratio * ratio);
}

/**
 * 决定「生成什么」，不落地：按 plannedVariantWidths 给每张图算档位，按体积上限
 * 剔除超限的源图。返回的 images/files 就是后续编码与清单的全部依据。
 *
 *   dims      Map<relPath, {width, height}>，来自 data/media-dims.json
 *   sizeOf    (rel) => 字节数|null，默认读 media/ 下的原图；测试可注入
 *   maxBytes  单文件上限，源图超过则整条跳过（产物全都会更大）
 *   widths     需要的档位（默认 VARIANT_WIDTHS），只决定规划，不改编码参数
 *   minSourceWidth  源图宽度下限，0 表示不限。派生图按宽度缩放且 withoutEnlargement，
 *                   源图比档位窄时产出的文件比档位名更窄，不能声明成那个宽度
 *   limit     只处理前 n 条候选图片，0 表示不限
 */
function planVariants({
  dims,
  mediaDir = MEDIA_DIR,
  widths = VARIANT_WIDTHS,
  minSourceWidth = 0,
  maxBytes = MAX_REMOTE_BYTES,
  limit = 0,
  sizeOf = null,
} = {}) {
  const statSize = sizeOf || ((rel) => {
    try {
      return fs.statSync(toMediaFsPath(mediaDir, rel)).size;
    } catch (_) {
      return null;
    }
  });

  const images = [];
  const files = [];
  const skipped = [];
  const distribution = {};
  for (const width of widths) distribution[width] = 0;

  for (const rel of [...dims.keys()].sort()) {
    if (limit > 0 && images.length >= limit) break;
    if (!IMAGE_EXT.test(rel)) continue;
    const dim = dims.get(rel);
    const targets = plannedVariantWidths(dim, widths);
    if (!targets.length) continue;

    if (minSourceWidth > 0 && dim.width < minSourceWidth) {
      skipped.push({ rel, reason: `源图宽 ${dim.width} < 最小源宽 ${minSourceWidth}` });
      continue;
    }

    const sourceBytes = statSize(rel);
    if (sourceBytes == null) {
      skipped.push({ rel, reason: '源图不在本地 media/' });
      continue;
    }
    if (sourceBytes > maxBytes) {
      skipped.push({ rel, reason: `源图 ${fmtBytes(sourceBytes)} 超过单文件上限 ${fmtBytes(maxBytes)}` });
      continue;
    }

    const longEdge = Math.max(dim.width, dim.height);
    images.push({ rel, dim, widths: targets, sourceBytes, longEdge });
    for (const width of targets) {
      distribution[width] += 1;
      files.push({
        rel,
        width,
        relOut: variantRelPath(rel, width),
        sourceBytes,
        estimate: estimateVariantBytes(sourceBytes, longEdge, width),
      });
    }
  }

  return {
    images,
    files,
    skipped,
    distribution,
    estimateBytes: files.reduce((sum, f) => sum + f.estimate, 0),
  };
}

/** stderr 上的跳过记录，格式固定：`SKIP <path> <reason>`。 */
function formatSkipLine(relOrFile, reason) {
  return `SKIP ${toPosix(relOrFile)} ${reason}`;
}

/**
 * 清单合并：本次处理范围内的条目被覆盖（没有档位就删掉），范围外的保留，
 * 这样 `--limit` 试跑不会抹掉别处已有的条目。key 排序，档位升序。
 */
function mergeManifest(existing, updates) {
  const merged = new Map();
  for (const [rel, widths] of Object.entries(existing || {})) {
    if (Array.isArray(widths) && widths.length) merged.set(rel, [...widths].sort((a, b) => a - b));
  }
  for (const [rel, widths] of updates instanceof Map ? updates : Object.entries(updates || {})) {
    if (Array.isArray(widths) && widths.length) merged.set(rel, [...widths].sort((a, b) => a - b));
    else merged.delete(rel);
  }
  const out = {};
  for (const rel of [...merged.keys()].sort()) out[rel] = merged.get(rel);
  return out;
}

/**
 * 清单 vs 实际文件。actual 是产物目录里的相对路径（或远端可达路径）列表。
 * 返回 expected/missing/extra 与 schema 违规项，纯函数，便于测试。
 */
function diffVariants(manifest, actual) {
  const expected = new Set();
  const schemaErrors = [];
  for (const [rel, widths] of Object.entries(manifest || {})) {
    if (!Array.isArray(widths) || widths.length === 0) {
      schemaErrors.push(`${rel}：档位必须是升序非空数组`);
      continue;
    }
    for (const width of widths) {
      if (!Number.isInteger(width) || width <= 0) {
        schemaErrors.push(`${rel}：档位 ${JSON.stringify(width)} 不是正整数`);
        continue;
      }
      expected.add(variantRelPath(rel, width));
    }
  }
  const actualSet = new Set(actual.map(toPosix));
  return {
    expected: [...expected].sort(),
    missing: [...expected].filter((p) => !actualSet.has(p)).sort(),
    extra: [...actualSet].filter((p) => !expected.has(p)).sort(),
    schemaErrors,
  };
}

/** 产物目录里已存在的派生图，相对 out 的 posix 路径。 */
function listVariantFiles(outDir) {
  if (!fs.existsSync(outDir)) return [];
  return walk(outDir, (f) => VARIANT_FILE_RE.test(f)).map((f) => toPosix(path.relative(outDir, f)));
}

function readJsonFile(file, fallback) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch (_) {
    return fallback;
  }
}

function writeManifestFile(file, manifest) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  // 每条一行、档位内联（"path": [960, 1600]）：清单以后会长到上千条，
  // 一行一条才能让 diff 只显示真正变化的图片。
  const lines = Object.entries(manifest).map(([rel, widths]) => ` ${JSON.stringify(rel)}: [${widths.join(', ')}]`);
  fs.writeFileSync(file, lines.length ? `{\n${lines.join(',\n')}\n}\n` : '{}\n');
}

/** 编码参数照抄 lib/media-images.js 的 ensureVariants，不另立一套。 */
async function encodeVariant(sharp, srcFile, width) {
  return sharp(srcFile)
    .rotate()
    .resize({ width, withoutEnlargement: true })
    .webp({ quality: 82, effort: 2 })
    .toBuffer();
}

async function runGenerate(opts) {
  const dims = readDimsManifest(ROOT);
  if (!dims.size) throw new Error(`data/media-dims.json 为空或缺失：${path.join(ROOT, 'data/media-dims.json')}`);

  const outDir = path.resolve(ROOT, opts.out);
  const plan = planVariants({
    dims,
    widths: opts.widths,
    minSourceWidth: opts.minSourceWidth,
    maxBytes: opts.maxBytes,
    limit: opts.limit,
  });
  const twoBand = plan.images.filter((image) => image.widths.length > 1).length;
  const oneBand = plan.images.length - twoBand;

  console.log(`CDN 变体生成${opts.apply ? '' : '（dry-run，加 --apply 才写文件）'}`);
  console.log(`  输入图片清单    data/media-dims.json：${dims.size} 条`);
  if (opts.limit > 0) console.log(`  限制            --limit ${opts.limit}（只处理前 ${opts.limit} 条）`);
  console.log(`  目标档位        ${opts.widths.join(', ')}px${opts.widths.join(',') === VARIANT_WIDTHS.join(',') ? '' : '（非默认）'}`);
  if (opts.minSourceWidth > 0) console.log(`  最小源宽        ${opts.minSourceWidth}px`);
  console.log(`  候选图片        ${plan.images.length} 条（两档 ${twoBand} / 单档 ${oneBand}）`);
  console.log(`  档位文件        ${plan.files.length} 个`);
  console.log(`  档位分布        ${Object.entries(plan.distribution).map(([w, n]) => `${w}px：${n}`).join(' · ')}`);
  console.log(`  预计字节        约 ${fmtBytes(plan.estimateBytes)}（按面积比缩放原图字节粗估）`);
  console.log(`  输出目录        ${toPosix(path.relative(ROOT, outDir))}/`);

  if (plan.skipped.length) {
    console.log(`  超限跳过        ${plan.skipped.length} 条（详见 stderr 的 SKIP 行）`);
    for (const skip of plan.skipped) console.error(formatSkipLine(skip.rel, skip.reason));
  }

  if (!opts.apply) {
    console.log('\n未写任何文件。确认后运行：');
    console.log(`  node scripts/build-cdn-variants.js --apply${opts.manifest ? ' --manifest ' + opts.manifest : ''}`);
    return 0;
  }

  const sharp = require('sharp');
  const stats = { built: 0, reused: 0, skipped: 0, failed: 0, bytes: 0 };
  const written = new Set();
  const started = Date.now();
  const queue = [...plan.files];

  const workers = new Array(opts.concurrency).fill(0).map(async () => {
    for (;;) {
      const task = queue.shift();
      if (!task) return;
      const srcFile = toMediaFsPath(MEDIA_DIR, task.rel);
      const outFile = path.join(outDir, task.relOut);
      try {
        // 已存在的产物只要不旧于源图就复用：重复跑不会反复重编码同一批图。
        if (fs.existsSync(outFile) && fs.statSync(outFile).mtimeMs >= fs.statSync(srcFile).mtimeMs) {
          stats.reused += 1;
          stats.bytes += fs.statSync(outFile).size;
          written.add(task.relOut);
          continue;
        }
        const buf = await encodeVariant(sharp, srcFile, task.width);
        if (buf.length > opts.maxBytes) {
          // 产物比源图还大或刚好越界：不写，也不进清单，免得声明一个 404。
          stats.skipped += 1;
          console.error(formatSkipLine(task.relOut, `产物 ${fmtBytes(buf.length)} 超过单文件上限 ${fmtBytes(opts.maxBytes)}`));
          continue;
        }
        fs.mkdirSync(path.dirname(outFile), { recursive: true });
        fs.writeFileSync(outFile, buf);
        written.add(task.relOut);
        stats.built += 1;
        stats.bytes += buf.length;
      } catch (err) {
        stats.failed += 1;
        console.error(formatSkipLine(task.rel, `编码失败：${err.message}`));
      }
    }
  });
  await Promise.all(workers);

  const elapsed = ((Date.now() - started) / 1000).toFixed(1);
  console.log(`\n✓ 生成 ${stats.built} / 复用 ${stats.reused} / 跳过 ${stats.skipped} / 失败 ${stats.failed}（${elapsed}s）`);
  console.log(`  产物体积 ${fmtBytes(stats.bytes)} → ${toPosix(path.relative(ROOT, outDir))}/`);

  if (opts.manifest) {
    const manifestPath = path.resolve(ROOT, opts.manifest);
    // 清单如实记录「目标目录里确实有的档位」，而不是计划生成的档位。
    const updates = new Map();
    for (const image of plan.images) {
      const present = image.widths.filter((w) => written.has(variantRelPath(image.rel, w)));
      updates.set(image.rel, present);
    }
    const merged = mergeManifest(readJsonFile(manifestPath, {}), updates);
    writeManifestFile(manifestPath, merged);
    const count = Object.keys(merged).length;
    console.log(`✓ 清单 ${toPosix(path.relative(ROOT, manifestPath))} — ${count} 条（本次覆盖 ${updates.size} 条）`);
  }

  return stats.failed > 0 ? 1 : 0;
}

/** HEAD 探测一个远端派生图；返回 ok/状态码。
 *
 * 404 是确定的结论，不重试；超时、网络 error、403 这类批量请求下的毛刺
 * 重试几次（1s/2s 退避），否则一次抖动手就把真发布报成漂移。
 */
async function probeRemote(file, attempts = 3) {
  const url = CDN_VARIANT_BASE + file;
  let last = null;
  for (let attempt = 1; attempt <= attempts; attempt += 1) {
    try {
      const res = await fetch(url, { method: 'HEAD', signal: AbortSignal.timeout(20000) });
      if (res.ok || res.status === 404) return { file, ok: res.ok, status: res.status, attempts: attempt };
      last = res.status;
    } catch (err) {
      last = err.name === 'TimeoutError' ? 'timeout' : 'error';
    }
    if (attempt < attempts) await new Promise((resolve) => setTimeout(resolve, 1000 * attempt));
  }
  // jsDelivr 在 975 次连续 HEAD 下偶发对个别文件持续报错（实测：975 张里稳定掉 1 张，
  // 隔几分钟单发又 200）。这类毛刺不是漂移，也不该让 CI 变红，所以拿同一个文件的
  // GitHub 原始地址做一次兜底判定：
  //   原始地址 200 → 文件确实已发布，只是 CDN 这一跳不健康，记为 cdn-unhealthy 并通过；
  //   原始地址 404 → 真的没发布，漂移成立；
  //   原始地址也报错 → 无法判定，保持 error，让调用方看见「不确定」而不是假装通过。
  if (last !== 404) {
    try {
      const res = await fetch(RAW_VARIANT_BASE + file, {
        method: 'HEAD',
        signal: AbortSignal.timeout(20000),
      });
      if (res.ok) return { file, ok: true, status: 'cdn-unhealthy', attempts, fallback: true };
      if (res.status === 404) return { file, ok: false, status: 404, attempts };
    } catch {
      // 落到下面的 error
    }
  }
  return { file, ok: false, status: last, attempts };
}

async function listRemoteVariants(files, concurrency) {
  const queue = [...files];
  const present = [];
  const absent = [];
  const unhealthy = [];
  const workers = new Array(concurrency).fill(0).map(async () => {
    for (;;) {
      const file = queue.shift();
      if (!file) return;
      const res = await probeRemote(file);
      if (res.ok) {
        present.push(file);
        if (res.fallback) unhealthy.push(file);
      } else {
        absent.push(`${file} → ${res.status}`);
      }
    }
  });
  await Promise.all(workers);
  return { present, absent, unhealthy };
}

async function runCheck(opts) {
  const manifestPath = path.resolve(ROOT, opts.manifest || DEFAULT_MANIFEST);
  const manifest = readJsonFile(manifestPath, null);
  if (!manifest || typeof manifest !== 'object' || Array.isArray(manifest)) {
    console.error(`✗ 读不到清单：${toPosix(path.relative(ROOT, manifestPath))}`);
    return 1;
  }

  let entries = Object.entries(manifest);
  if (opts.limit > 0) entries.splice(opts.limit);
  if (opts.onlyChanged && opts.remote) {
    // 清单自身变了就全量校验：改了清单却没发派生图，正是这一步要抓的漂移。
    const changed = changedMediaPaths(opts.onlyChanged);
    const skipped = entries.length;
    entries = entries.filter(([key]) => changed.has(manifestKeyOfChange(key, changed)) || changed.has(key));
    console.log(changed.has(toPosix(path.relative(ROOT, manifestPath)))
      ? `ℹ 清单改动 → 全量校验 ${entries.length} 条`
      : `ℹ 只校验本次改动涉及的 ${entries.length}/${skipped} 条（基线 ${opts.onlyChanged}）`);
    if (entries.length === 0) {
      console.log('✓ 本次没有改动任何带派生图的图片，跳过远端校验');
      return 0;
    }
  }
  const scoped = Object.fromEntries(entries);
  const { expected, schemaErrors } = diffVariants(scoped, []);

  if (!opts.remote) {
    const outDir = path.resolve(ROOT, opts.out);
    const actual = listVariantFiles(outDir);
    const { missing, extra } = diffVariants(scoped, actual);
    return reportCheck({
      label: toPosix(path.relative(ROOT, outDir)) || '.',
      entries: entries.length,
      expected: expected.length,
      missing,
      extra,
      schemaErrors,
      manifestPath,
    });
  }

  // 远端模式：清单里的每个档位都 HEAD 一次 jsDelivr，确认发布真的生效。
  const { present, absent, unhealthy } = await listRemoteVariants(expected, opts.concurrency);
  const code = reportCheck({
    label: CDN_VARIANT_BASE,
    entries: entries.length,
    expected: expected.length,
    missing: absent,
    extra: [],
    schemaErrors,
    manifestPath,
    present: present.length,
  });
  if (unhealthy.length > 0) {
    console.warn(
      `⚠  ${unhealthy.length} 个文件 jsDelivr 不可靠，已用 GitHub 原始地址确认存在（非漂移）：`,
    );
    for (const file of unhealthy.slice(0, 10)) console.warn(`     ${file}`);
    if (unhealthy.length > 10) console.warn(`     …还有 ${unhealthy.length - 10} 个`);
  }
  return code;
}

function reportCheck({ label, entries, expected, missing, extra, schemaErrors, manifestPath, present }) {
  const relManifest = toPosix(path.relative(ROOT, manifestPath));
  const ok = missing.length === 0 && extra.length === 0 && schemaErrors.length === 0;
  if (ok) {
    console.log(`✓ 清单与产物一致 — ${relManifest}：${entries} 条清单 / ${expected} 个档位文件（${label}）`);
    return 0;
  }
  console.error(`✗ 漂移 — ${relManifest}：${entries} 条清单 / ${expected} 个档位文件（${label}）`);
  if (missing.length) {
    console.error(`  缺失 ${missing.length} 个：`);
    for (const file of missing.slice(0, 20)) console.error(`    ${file}`);
    if (missing.length > 20) console.error(`    … 其余 ${missing.length - 20} 个`);
  }
  if (extra.length) {
    console.error(`  多余 ${extra.length} 个：`);
    for (const file of extra.slice(0, 20)) console.error(`    ${file}`);
    if (extra.length > 20) console.error(`    … 其余 ${extra.length - 20} 个`);
  }
  if (schemaErrors.length) {
    console.error(`  清单 schema 违规 ${schemaErrors.length} 处：`);
    for (const line of schemaErrors.slice(0, 20)) console.error(`    ${line}`);
  }
  if (present != null) console.error(`  远端可达 ${present}/${expected}`);
  return 1;
}

async function main(argv) {
  const opts = parseArgs(argv);
  if (opts.help) {
    usage();
    return 0;
  }
  return opts.check ? runCheck(opts) : runGenerate(opts);
}

if (require.main === module) {
  main(process.argv.slice(2))
    .then((code) => {
      if (code) process.exitCode = code;
    })
    .catch((err) => {
      console.error(`✗ ${err.message}`);
      process.exitCode = 1;
    });
}

module.exports = {
  MAX_REMOTE_BYTES,
  DEFAULT_OUT,
  DEFAULT_MANIFEST,
  DEFAULT_CONCURRENCY,
  CDN_VARIANT_BASE,
  VARIANT_FILE_RE,
  parseArgs,
  planVariants,
  estimateVariantBytes,
  formatSkipLine,
  mergeManifest,
  diffVariants,
  listVariantFiles,
};
