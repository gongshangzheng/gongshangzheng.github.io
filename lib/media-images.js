/**
 * Image pipeline shared by build.js and scripts/optimize-images.js.
 *
 * Three concerns, three functions:
 *   scanReferencedMedia  — which media files the deployed pages actually use
 *   ensureVariants       — generate .w960/.w1600 WebP derivatives for large images
 *   enhanceImgTags       — write srcset/sizes/width/height into delivered HTML
 *
 * Dimensions and derivative freshness are cached in .cache/ so repeated builds
 * only re-encode what changed. Committed dimensions live in data/media-dims.json
 * (see readDimsManifest) because the CDN-hosted originals in media/ are planned
 * for deletion by the history rewrite, after which probing cannot measure them.
 *
 * Two sources of derivatives, in that order of authority:
 *   data/media-variants.json — derivatives published next to the originals in the
 *     images repo, so srcset candidates are absolute CDN URLs (see
 *     readVariantManifest). Committed, so the build never probes the network.
 *   publicDir — the transitional site-side derivatives build.js still generates.
 *     Only consulted for paths the manifest does not cover, because the bytes it
 *     can see are the ones that exist in this build, not the ones on the CDN.
 */

const fs = require('fs');
const path = require('path');
const { mediaUrl } = require('./replace');

const VARIANT_WIDTHS = [960, 1600];
const VARIANT_SUFFIX = (w) => `.w${w}.webp`;
/** Raster formats that can be re-encoded into WebP derivatives. */
const IMAGE_EXT = /\.(webp|png|jpe?g|avif|gif)$/i;
/** Formats we can measure — SVGs have intrinsic size but need no derivatives. */
const DIMENSION_EXT = /\.(webp|png|jpe?g|avif|gif|svg)$/i;

/** Layout widths the article container can actually show (see .wrap in nav.css). */
const IMG_SIZES = '(max-width: 800px) 100vw, 752px';

/**
 * Own media CDN: gongshangzheng/assets, served through jsDelivr. Article bodies
 * reference it with absolute URLs while the bytes still live under media/.
 */
const OWN_CDN_RE = /^https:\/\/cdn\.jsdelivr\.net\/gh\/gongshangzheng\/assets@[^/]+\/(.*)$/i;

/** Repo-relative path behind an own-CDN asset URL; null for any third-party URL. */
function cdnToRepoPath(src) {
  const match = OWN_CDN_RE.exec(String(src == null ? '' : src));
  return match ? match[1] : null;
}

/** Committed dimension manifest — the only dimension source once media/ is gone. */
const DIMS_MANIFEST_REL = 'data/media-dims.json';
const SITE_ROOT = path.join(__dirname, '..');

/**
 * Published-derivative manifest: Map<repoPath, number[]> of widths that exist on
 * the own CDN next to the original. Written by the variant script (Unit B), never
 * by build.js.
 */
const VARIANT_MANIFEST_REL = 'data/media-variants.json';

/** Manifest file for a site root; MEDIA_VARIANTS_FILE overrides it for tests and dry runs. */
function variantManifestFile(root = SITE_ROOT) {
  const override = process.env.MEDIA_VARIANTS_FILE;
  return override ? path.resolve(root, override) : path.join(root, VARIANT_MANIFEST_REL);
}

/** Manifest value → sorted, positive, duplicate-free widths. Anything else reads as none. */
function normalizeVariantWidths(value) {
  const list = Array.isArray(value) ? value : value && Array.isArray(value.widths) ? value.widths : [];
  const widths = [];
  for (const raw of list) {
    const width = Math.round(Number(raw));
    if (!Number.isFinite(width) || width <= 0 || widths.includes(width)) continue;
    widths.push(width);
  }
  return widths.sort((a, b) => a - b);
}

/**
 * Read data/media-variants.json as Map<repoPath, number[]>.
 * A missing file, broken JSON, or a non-object document all read as empty: no
 * readable manifest means "nothing published on the CDN yet", which is exactly
 * the pre-migration behaviour, so a damaged manifest costs bytes, not a build.
 */
function readVariantManifest(root = SITE_ROOT) {
  const json = readJson(variantManifestFile(root), null);
  const result = new Map();
  if (!json || typeof json !== 'object' || Array.isArray(json)) return result;
  for (const [rel, widths] of Object.entries(json)) {
    const list = normalizeVariantWidths(widths);
    if (list.length) result.set(rel, list);
  }
  return result;
}

/** Per-file memo, so ~1800 pages do not re-read and re-parse the manifest each. */
const variantManifestMemo = { file: null, key: null, map: new Map() };

/** readVariantManifest, parsed once per (file, mtime) pair. */
function loadVariantManifest(root = SITE_ROOT) {
  const file = variantManifestFile(root);
  const key = statKey(file);
  if (variantManifestMemo.file === file && variantManifestMemo.key === key) return variantManifestMemo.map;
  const map = readVariantManifest(root);
  variantManifestMemo.file = file;
  variantManifestMemo.key = key;
  variantManifestMemo.map = map;
  return map;
}

/**
 * Absolute CDN URL of one derivative, built by rewriting only the filename tail of
 * `src`. host and ref therefore always equal the original's, which is what keeps a
 * single <img> from mixing two jsDelivr refs.
 */
function variantUrl(src, repoPath, width) {
  const at = String(src).lastIndexOf(repoPath);
  if (at < 0) return `${variantRelPath(repoPath, width)}`;
  return String(src).slice(0, at) + variantRelPath(repoPath, width) + String(src).slice(at + repoPath.length);
}

/** Read data/media-dims.json as Map<repoPath, {width, height}>. Missing file reads as empty. */
function readDimsManifest(root = SITE_ROOT) {
  const json = readJson(path.join(root, DIMS_MANIFEST_REL), null);
  const result = new Map();
  if (!json || typeof json !== 'object') return result;
  for (const [rel, dim] of Object.entries(json)) {
    if (Array.isArray(dim) && dim.length === 2) result.set(rel, { width: dim[0], height: dim[1] });
    else if (dim && Number(dim.width) && Number(dim.height)) {
      result.set(rel, { width: Number(dim.width), height: Number(dim.height) });
    }
  }
  return result;
}

/** Write the manifest, sorted by path so regenerating it only shows real changes. */
function writeDimsManifest(root, dims) {
  const json = {};
  for (const rel of [...dims.keys()].sort()) {
    const { width, height } = dims.get(rel);
    json[rel] = [width, height];
  }
  const file = path.join(root, DIMS_MANIFEST_REL);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, JSON.stringify(json, null, 1) + '\n');
  return { file, count: Object.keys(json).length };
}

function walk(dir, filter, out = []) {
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full, filter, out);
    else if (entry.isFile() && (!filter || filter(full))) out.push(full);
  }
  return out;
}

function loadSharp() {
  try {
    // eslint-disable-next-line global-require
    return require('sharp');
  } catch (err) {
    throw new Error(
      'sharp 未安装：性能图片管线需要它。运行 `npm install`（sharp 已在 package.json 依赖中）。\n' +
      `原始错误：${err.message}`
    );
  }
}

function readJson(file, fallback) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch (_) {
    return fallback;
  }
}

function writeJson(file, data) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, JSON.stringify(data));
}

function statKey(file) {
  try {
    const st = fs.statSync(file);
    return `${st.size}:${Math.floor(st.mtimeMs)}`;
  } catch (_) {
    return 'missing';
  }
}

/**
 * Media paths referenced by source pages (src/pages/**). Returns a Set of
 * `media/...` strings relative to the site root.
 */
function scanReferencedMedia(root) {
  // 属性与 frontmatter 里的本地引用直接可读；Markdown 图片与文档短代码在渲染期
  // 才展开成 media/… 地址（2026-12-09 媒体回到本仓后不再指向 CDN），源文件里
  // 没有可匹配的属性，所以在这里一并收集，否则这些文件永远不会被复制到 public/。
  // 短代码在文档页面里也以示例形式出现在代码块中，因此只在目标文件确实存在时计入。
  const pageDirs = ['src/pages', 'src/reports'].map((d) => path.join(root, d));
  const mediaDir = path.join(root, 'media');
  const refs = new Set();
  const attrRe = /\b(?:src|href|data-src|poster|data-drawio)="((?:\.\/)?media\/[^"]+)"/g;
  const srcsetRe = /\bsrcset="([^"]+)"/g;
  // Frontmatter references (audio_src: "media/audio/x.mp3") are not attributes.
  const frontmatterRe = /^\s*audio_src:\s*"?((?:\.\/)?media\/[^"\s]+)"?/gm;
  // ![alt](media/images/x.webp)
  const markdownRe = /!\[[^\]]*\]\(((?:\.\/)?media\/[^)\s]+)/g;
  // {{< docpage "pdf/x.pdf" >}} / docref / docpages — first quoted argument.
  const docShortcodeRe = /\{\{<\s*(?:docpage|docref|docpages)\b[^}]*\}\}/g;
  const firstQuotedRe = /"([^"]+)"/;

  const existsInMedia = (rel) => fs.existsSync(toMediaFsPath(mediaDir, rel));

  const sourceFiles = pageDirs.flatMap((dir) =>
    fs.existsSync(dir) ? walk(dir, (f) => f.endsWith('.html') || f.endsWith('.md')) : []);
  for (const file of sourceFiles) {
    const html = fs.readFileSync(file, 'utf8');
    for (const m of html.matchAll(attrRe)) refs.add(m[1].replace(/^\.\//, ''));
    for (const m of html.matchAll(frontmatterRe)) refs.add(m[1].replace(/^\.\//, ''));
    for (const m of html.matchAll(markdownRe)) refs.add(m[1].replace(/^\.\//, ''));
    for (const m of html.matchAll(docShortcodeRe)) {
      const quoted = firstQuotedRe.exec(m[0]);
      if (!quoted) continue;
      const resolved = mediaUrl(quoted[1]);
      if (resolved.startsWith('media/') && existsInMedia(resolved)) refs.add(resolved);
    }
    for (const m of html.matchAll(srcsetRe)) {
      for (const part of m[1].split(',')) {
        const u = part.trim().split(/\s+/)[0];
        if (u.startsWith('media/')) refs.add(u);
      }
    }
  }
  return refs;
}

/** Media refs in HTML look like "media/images/x.webp"; filesystem paths under mediaDir drop that prefix. */
function toMediaFsPath(mediaDir, rel) {
  return path.join(mediaDir, String(rel).replace(/^media\//, ''));
}

function variantRelPath(relPath, width) {
  return relPath.replace(IMAGE_EXT, '') + VARIANT_SUFFIX(width);
}

/**
 * Dimension database for media/ images, cached by (size, mtime).
 * Returns Map<relPath, {width, height}>.
 *
 * data/media-dims.json is loaded first and wins over probing: it covers own-CDN
 * articles whose originals may already be absent from media/.
 */
async function readImageDimensions(mediaDir, cachePath, relPaths) {
  const sharp = loadSharp();
  const cache = readJson(cachePath, { version: 1, images: {} });
  const images = cache.images || {};
  const result = readDimsManifest();
  let probed = 0;

  for (const rel of relPaths) {
    if (result.has(rel)) continue; // committed manifest is authoritative
    const file = toMediaFsPath(mediaDir, rel);
    const key = statKey(file);
    if (key === 'missing') continue;
    const entry = images[rel];
    if (entry && entry.key === key) {
      result.set(rel, { width: entry.width, height: entry.height });
      continue;
    }
    try {
      const meta = await sharp(file).metadata();
      if (!meta.width || !meta.height) continue;
      images[rel] = { key, width: meta.width, height: meta.height };
      result.set(rel, { width: meta.width, height: meta.height });
      probed++;
    } catch (_) {
      /* unreadable image — leave it alone */
    }
  }

  if (probed) writeJson(cachePath, { version: 1, images });
  return result;
}

/**
 * Generate derived WebP variants for referenced images wider than the smallest
 * variant width. Writes into public/ (never into git-tracked media/).
 * Returns { built, reused, skipped, bytes }.
 */
async function ensureVariants({ mediaDir, publicDir, refs, cachePath, widths = VARIANT_WIDTHS, log = () => {} }) {
  const sharp = loadSharp();
  const stats = { built: 0, reused: 0, skipped: 0, bytes: 0 };
  const cache = readJson(cachePath, { version: 1, variants: {} });
  const variants = cache.variants || {};

  const candidates = [];
  for (const rel of refs) {
    if (!IMAGE_EXT.test(rel)) continue;
    if (VARIANT_WIDTHS.some((w) => rel.includes(VARIANT_SUFFIX(w)))) continue;
    const srcFile = toMediaFsPath(mediaDir, rel);
    if (!fs.existsSync(srcFile)) continue;
    candidates.push({ rel, srcFile });
  }

  const dims = await readImageDimensions(
    mediaDir,
    path.join(path.dirname(cachePath), 'image-dims.json'),
    candidates.map((c) => c.rel)
  );

  // Build the work list first, then encode concurrently: libvips is C++ and
  // saturates far better with several images in flight than with one.
  const queue = [];
  for (const { rel, srcFile } of candidates) {
    const dim = dims.get(rel);
    if (!dim) {
      stats.skipped++;
      continue;
    }
    const targets = plannedVariantWidths(dim, widths);
    if (!targets.length) {
      stats.skipped++;
      continue;
    }
    const key = statKey(srcFile);
    for (const width of targets) {
      const relOut = variantRelPath(rel, width);
      const outFile = path.join(publicDir, relOut);
      const entry = variants[relOut];
      if (entry && entry.key === key && fs.existsSync(outFile)) {
        stats.reused++;
        stats.bytes += fs.statSync(outFile).size;
        continue;
      }
      queue.push({ rel, srcFile, width, relOut, outFile, key });
    }
  }

  let dirty = false;
  const concurrency = Math.max(2, Math.min(8, require('os').cpus().length));
  const workers = new Array(concurrency).fill(0).map(async () => {
    for (;;) {
      const task = queue.shift();
      if (!task) return;
      try {
        const buf = await sharp(task.srcFile)
          .rotate()
          .resize({ width: task.width, withoutEnlargement: true })
          .webp({ quality: 82, effort: 2 })
          .toBuffer();
        fs.mkdirSync(path.dirname(task.outFile), { recursive: true });
        fs.writeFileSync(task.outFile, buf);
        variants[task.relOut] = { key: task.key, source: task.rel, width: task.width, bytes: buf.length };
        stats.built++;
        stats.bytes += buf.length;
        dirty = true;
      } catch (err) {
        stats.skipped++;
        log(`  ⚠ variant failed: ${task.rel} → ${task.width}px (${err.message})`);
      }
    }
  });
  await Promise.all(workers);

  if (dirty) writeJson(cachePath, { version: 1, variants });
  return stats;
}

/**
 * Which variant widths a source image is entitled to, derived from its dimensions
 * alone. The same rule drives generation (ensureVariants) and HTML injection
 * (enhanceImgTags), so pages never reference a derivative that was not produced.
 */
function plannedVariantWidths(dim, widths = VARIANT_WIDTHS) {
  if (!dim) return [];
  return widths.filter((w) => w < Math.max(dim.width, dim.height));
}

/**
 * Add srcset/sizes/width/height/decoding to <img> tags and make the first
 * above-the-fold image eager + high priority.
 *
 * Options:
 *   dims      Map<relPath, {width, height}>  (source image sizes)
 *   widths    variant widths the plan allows
 *   variants  Map<relPath, number[]> of widths published on the CDN; defaults to
 *             data/media-variants.json (see readVariantManifest)
 *   publicDir transitional build output, consulted only for paths the manifest
 *             does not cover, to prove a site-side derivative exists
 *
 * Local media and own-CDN media both get width/height (CLS); third-party URLs are
 * left alone. An own-CDN src is mapped back to its repo path first, because the
 * bytes on the CDN are the same media/ files.
 *
 * srcset candidates come from whichever source can prove the bytes are there. A
 * manifest hit yields absolute CDN URLs on the same ref as src, which is the
 * target state: the derivatives live next to the original in the images repo. A
 * path the manifest does not cover keeps the old site-side media/... candidates,
 * so the handful of pages still served from this build do not lose their srcset.
 */
function enhanceImgTags(html, { dims, widths = VARIANT_WIDTHS, variants, publicDir } = {}) {
  let firstImgSeen = false;

  return html.replace(/<img\b[^>]*>/gi, (tag) => {
    const srcMatch = /\bsrc="([^"]+)"/i.exec(tag);
    if (!srcMatch) return tag;
    const src = srcMatch[1];
    // Local and own-CDN refs share one key space: the repo path.
    const repoPath = cdnToRepoPath(src) || src.replace(/^\.\//, '');

    let newTag = tag;
    const isFirst = !firstImgSeen;
    firstImgSeen = true;

    // Presentational attributes must be unitless integers; authors sometimes write
    // width="18px", which is invalid HTML and breaks aspect-ratio computation.
    newTag = newTag.replace(/\b(width|height)="\s*(\d+(?:\.\d+)?)\s*(?:px|%)?\s*"/gi,
      (_, attr, value) => `${attr}="${Math.round(parseFloat(value))}"`);

    // Known intrinsic size (local media or its own CDN copy) → width/height (kills CLS).
    const dim = dims ? dims.get(repoPath) : null;
    if (dim) {
      if (!/\bwidth="\d+"/i.test(newTag)) {
        newTag = /\bwidth="[^"]*"/i.test(newTag)
          ? newTag.replace(/\bwidth="[^"]*"/i, `width="${dim.width}"`)
          : newTag.replace(/<img\b/i, `<img width="${dim.width}"`);
      }
      if (!/\bheight="\d+"/i.test(newTag)) {
        newTag = /\bheight="[^"]*"/i.test(newTag)
          ? newTag.replace(/\bheight="[^"]*"/i, `height="${dim.height}"`)
          : newTag.replace(/<img\b/i, `<img height="${dim.height}"`);
      }

      if (!/\bsrcset="/i.test(newTag)) {
        // plannedVariantWidths is the rule that decides which widths may exist at
        // all; each source below then answers whether they do exist.
        const planned = plannedVariantWidths(dim, widths);
        const manifest = variants instanceof Map ? variants : loadVariantManifest();
        const publishedOnCdn = manifest.get(repoPath) || [];

        let candidates = [];
        if (publishedOnCdn.length && cdnToRepoPath(src) !== null) {
          // Published derivative: absolute URL, same host and ref as src.
          const known = new Set(planned);
          candidates = publishedOnCdn
            .filter((w) => known.has(w))
            .map((w) => `${variantUrl(src, repoPath, w)} ${w}w`);
        }

        if (!candidates.length) {
          // Not on the CDN (yet): advertise only site-side derivatives that exist.
          // A planned-but-absent candidate is a 404 in the browser.
          const available = (publicDir
            ? planned.filter((w) => fs.existsSync(path.join(publicDir, variantRelPath(repoPath, w))))
            : planned);
          candidates = available.map((w) => `${variantRelPath(repoPath, w)} ${w}w`);
        }

        if (candidates.length >= 1) {
          // Always include the original as an upper-bound candidate so wide
          // screens never upscale a smaller derivative.
          candidates.push(`${src} ${Math.max(dim.width, dim.height)}w`);
          newTag = newTag.replace(/<img\b/i, `<img srcset="${candidates.join(', ')}" sizes="${IMG_SIZES}"`);
        }
      }
    }

    if (!/\bdecoding="/i.test(newTag)) {
      newTag = newTag.replace(/<img\b/i, '<img decoding="async"');
    }

    if (isFirst) {
      // Above-the-fold image: request it early, never defer it.
      newTag = newTag.replace(/\sloading="lazy"/i, '');
      if (!/\bfetchpriority="/i.test(newTag)) newTag = newTag.replace(/<img\b/i, '<img fetchpriority="high"');
    }

    return newTag;
  });
}

/** Referenced image files that are missing from media/ (broken article assets). */
function missingReferencedMedia(mediaDir, refs) {
  const missing = [];
  for (const rel of refs) {
    const file = toMediaFsPath(mediaDir, rel);
    if (!fs.existsSync(file)) missing.push(rel);
  }
  return missing;
}

module.exports = {
  VARIANT_WIDTHS,
  VARIANT_SUFFIX,
  IMAGE_EXT,
  DIMENSION_EXT,
  IMG_SIZES,
  OWN_CDN_RE,
  DIMS_MANIFEST_REL,
  VARIANT_MANIFEST_REL,
  cdnToRepoPath,
  variantManifestFile,
  readVariantManifest,
  loadVariantManifest,
  normalizeVariantWidths,
  variantUrl,
  readDimsManifest,
  writeDimsManifest,
  walk,
  scanReferencedMedia,
  variantRelPath,
  readImageDimensions,
  ensureVariants,
  plannedVariantWidths,
  enhanceImgTags,
  missingReferencedMedia,
  statKey,
  toMediaFsPath,
  readJson,
  writeJson,
};
