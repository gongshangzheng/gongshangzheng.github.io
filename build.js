#!/usr/bin/env node
/**
 * gongshangzheng.github.io Build Script
 * Incremental build with cache-aware asset copy and summary output.
 */

const fs = require('fs');
const path = require('path');
const { buildSlides } = require('./lib/slides');
const { CONFIG, RECENT_COUNT, PATHS } = require('./lib/config');
const { parseFrontmatter, parseListField } = require('./lib/parser');
  const { copyDir, walkDir, walkFiles, writePublic, writtenPaths } = require('./lib/utils');
const { collectFileSignatures, createBuildCache, sha1 } = require('./lib/build-cache');
const {
  scanReferencedMedia,
  readImageDimensions,
  ensureVariants,
  missingReferencedMedia,
  IMAGE_EXT,
  DIMENSION_EXT,
} = require('./lib/media-images');
const { ensureArticleSlugs, getArticleSlug } = require('./lib/article-slugs');
const { ensureTaxonomyRegistry } = require('./lib/taxonomy');
const { buildArticles, buildPostsPage, buildTaxonomyPages, buildCategoryTreeData, buildKnowledgePage, buildSearch, buildIndex, buildRss } = require('./lib/generator');
const {
  exportPostGraphIndex,
  loadPostGraphDb,
  savePostGraphDb,
  updatePostGraphDb,
} = require('./lib/post-graph-db');

const { execFileSync } = require('child_process');

const CACHE_PATH = path.join(PATHS.root, '.cache', 'build-manifest.json');
const POST_GRAPH_DB_PATH = path.join(PATHS.root, '.cache', 'post-graph-db.json');
const cache = createBuildCache(CACHE_PATH, PATHS.root);
const BUILD_FORCE = process.env.FORCE_BUILD === '1' || process.argv.includes('--full');
const BUILD_VERBOSE = process.env.BUILD_VERBOSE === '1';

function logVerbose(message) {
  if (BUILD_VERBOSE) console.log(message);
}

function logSummary(label, stats) {
  if (typeof stats === 'string') {
    console.log(`✓ ${label}: ${stats}`);
    return;
  }
  const parts = [];
  if (typeof stats.built === 'number') parts.push(`${stats.built} built`);
  if (typeof stats.reused === 'number') parts.push(`${stats.reused} reused`);
  if (typeof stats.copied === 'number') parts.push(`${stats.copied} copied`);
  if (typeof stats.skipped === 'number') parts.push(`${stats.skipped} skipped`);
  if (typeof stats.removed === 'number' && stats.removed > 0) parts.push(`${stats.removed} removed`);
  if (typeof stats.total === 'number') parts.push(`${stats.total} total`);
  console.log(`✓ ${label}: ${parts.join(', ')}`);
}

function buildContext(pageData = {}) {
  return {
    title: CONFIG.site.title,
    site_title: CONFIG.site.title,
    description: CONFIG.site.description,
    author: CONFIG.site.author,
    url: CONFIG.site.url,
    base_url: CONFIG.site.base_url || '/',
    PAGE_STYLE: '',
    ...pageData,
    nav: CONFIG.nav,
    year: new Date().getFullYear()
  };
}

function collectPosts(rawByFile = new Map()) {
  const posts = [];
  const pageFiles = walkDir(PATHS.pages);
  const rawRecords = [];

  for (const file of pageFiles) {
    const resolved = path.resolve(file);
    const raw = fs.readFileSync(file, 'utf8');
    rawByFile.set(resolved, raw);

    const bn = path.basename(file);
    if (!bn.endsWith('.md') && !bn.endsWith('.html')) continue;
    if (bn.startsWith('index.') || bn.startsWith('about.')) continue;

    const { data: fm } = parseFrontmatter(raw);
    const fallbackTitle = path.basename(file, path.extname(file));
    const sourcePath = path.relative(PATHS.root, file).replace(/\\/g, '/');

    // Exclude files with `excluded: true` from post list
    const isExcluded = fm.excluded === true || String(fm.excluded || '').trim().toLowerCase() === 'true';
    if (isExcluded) continue;

    const aliases = parseListField(fm.aliases);
    // Derive all categoryPaths from aliases; /index aliases identify hub pages, not memberships.
    // Also support legacy categories/subcategory/subsubcategory fields during migration
    let categoryPaths = aliases
      .filter(a => typeof a === 'string')
      .map(a => a.replace(/^\/+|\/+$/g, ''))
      .filter(a => a.startsWith('categories/') && a !== 'categories/index' && !a.endsWith('/index'))
      .map(a => a.slice('categories/'.length).split('/').filter(Boolean));
    categoryPaths = categoryPaths.filter((p, i, all) => all.findIndex(other => JSON.stringify(other) === JSON.stringify(p)) === i);
    if (!categoryPaths.length) {
      // Legacy fallback: derive from categories/subcategory/subsubcategory fields
      const cats = parseListField(fm.categories);
      const sub = String(fm.subcategory || '').trim();
      const subsub = String(fm.subsubcategory || '').trim();
      if (cats.length) {
        const categoryPath = [cats[0]];
        if (sub) categoryPath.push(sub);
        if (subsub) categoryPath.push(subsub);
        categoryPaths = [categoryPath];
      }
    }
    const categoryPath = categoryPaths[0] || [];

    rawRecords.push({
      file,
      sourcePath,
      title: fm.title || fallbackTitle,
      description: fm.description || '',
      tags: parseListField(fm.tags),
      categoryPath,
      categoryPaths,
      // Derived for backward compat with code that still reads .categories / .subcategory
      categories: categoryPath.length ? [categoryPath[0]] : [],
      subcategory: categoryPath.length > 1 ? categoryPath[1] : '',
      sub_id: typeof fm.sub_id === 'number' ? fm.sub_id : null,
      aliases,
      pin: fm.pin === true || String(fm.pin).toLowerCase() === 'true',
      created_at: fm.created_at || '',
      updated_at: fm.updated_at || '',
    });
  }

  const articleRegistry = ensureArticleSlugs(rawRecords.map(r => ({ sourcePath: r.sourcePath, title: r.title })));

  for (const record of rawRecords) {
    const slug = getArticleSlug(articleRegistry, record.sourcePath);
    posts.push({
      ...record,
      slug,
      url: `./${slug}.html`,
    });
  }

  posts.sort((a, b) => (b.created_at || '').localeCompare(a.created_at || ''));
  return posts;
}

function buildCss() {
  const cssDir = path.join(PATHS.assets, 'css');
  const manifestPath = path.join(cssDir, 'css-manifest.json');
  const modulesDir = path.join(cssDir, 'modules');
  const publicCssDir = path.join(PATHS.public, 'assets', 'css');

  if (!fs.existsSync(manifestPath)) return { built: 0, reused: 0, total: 0 };

  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  const sourceHash = sha1([
    fs.readFileSync(manifestPath, 'utf8'),
    ...manifest.always.map(name => fs.existsSync(path.join(modulesDir, name + '.css')) ? fs.readFileSync(path.join(modulesDir, name + '.css'), 'utf8') : ''),
    ...Object.keys(manifest.optional).map(name => fs.existsSync(path.join(modulesDir, name + '.css')) ? fs.readFileSync(path.join(modulesDir, name + '.css'), 'utf8') : '')
  ].join('\n/* split */\n'));

  const prevHash = cache.getGlobal('cssHash');
  const canReuse = !BUILD_FORCE && prevHash === sourceHash && fs.existsSync(path.join(publicCssDir, 'hugo-theme.css'));
  if (canReuse) {
    return { built: 0, reused: manifest.always.length + Object.keys(manifest.optional).length, total: manifest.always.length + Object.keys(manifest.optional).length };
  }

  fs.mkdirSync(publicCssDir, { recursive: true });
  const header = '/* ========================================\n   gongshangzheng.github.io Theme — Auto-generated from modules\n   Do not edit hugo-theme.css directly — edit modules/*.css instead\n   ======================================== */\n\n';
  const merged = manifest.always.reduce((acc, mod) => {
    const modPath = path.join(modulesDir, mod + '.css');
    if (fs.existsSync(modPath)) return acc + fs.readFileSync(modPath, 'utf8') + '\n';
    return acc;
  }, header);
  fs.writeFileSync(path.join(publicCssDir, 'hugo-theme.css'), merged);

  const optDir = path.join(publicCssDir, 'modules');
  fs.rmSync(optDir, { recursive: true, force: true });
  fs.mkdirSync(optDir, { recursive: true });
  for (const name of Object.keys(manifest.optional)) {
    const src = path.join(modulesDir, name + '.css');
    if (fs.existsSync(src)) {
      fs.writeFileSync(path.join(optDir, name + '.css'), fs.readFileSync(src, 'utf8'));
    }
  }

  cache.setGlobal('cssHash', sourceHash);
  return { built: manifest.always.length + Object.keys(manifest.optional).length, reused: 0, total: manifest.always.length + Object.keys(manifest.optional).length };
}

/**
 * Runtime JS bundle: concat assets/js/runtime/* + code-tabs + citation in a fixed
 * order into a single deferred file. Ten separate <script> tags per page became one.
 */
const RUNTIME_BUNDLE_SOURCES = [
  'runtime/table-wrap.js',
  'runtime/math-wrap.js',
  'runtime/nav.js',
  'runtime/theme.js',
  'runtime/music.js',
  'runtime/toc.js',
  'runtime/mobile-toc.js',
  'runtime/search.js',
  'code-tabs.js',
  'citation.js',
];

function buildRuntimeBundle() {
  const jsDir = path.join(PATHS.assets, 'js');
  const outPath = path.join(PATHS.public, 'assets', 'js', 'runtime.bundle.js');
  const parts = [];
  const missing = [];
  for (const rel of RUNTIME_BUNDLE_SOURCES) {
    const file = path.join(jsDir, rel);
    if (!fs.existsSync(file)) {
      missing.push(rel);
      continue;
    }
    parts.push(`/* ---- ${rel} ---- */\n` + fs.readFileSync(file, 'utf8'));
  }
  if (missing.length) {
    console.log(`  \u26a0 runtime bundle: missing sources ${missing.join(', ')}`);
  }
  const banner = '/* Auto-generated by build.js from assets/js/** — do not edit. */\n';
  const content = banner + parts.join('\n');
  fs.mkdirSync(path.dirname(outPath), { recursive: true });
  const prev = fs.existsSync(outPath) ? fs.readFileSync(outPath, 'utf8') : null;
  if (prev === content) return { built: 0, reused: 1, total: parts.length };
  fs.writeFileSync(outPath, content, 'utf8');
  return { built: 1, reused: 0, total: parts.length };
}

function computePageSourceHash(filePath) {
  return sha1(fs.readFileSync(filePath, 'utf8'));
}

function buildGlobalsFingerprint() {
  const templatesSig = collectFileSignatures(PATHS.templates);
  const libSig = collectFileSignatures(path.join(PATHS.root, 'lib'), (filePath) => filePath.endsWith('.js'));
  const configHash = fs.existsSync(path.join(PATHS.root, 'config.json'))
    ? sha1(fs.readFileSync(path.join(PATHS.root, 'config.json'), 'utf8'))
    : '';
  const taxonomyRegistryHash = fs.existsSync(path.join(PATHS.root, 'data', 'taxonomy-slugs.json'))
    ? sha1(fs.readFileSync(path.join(PATHS.root, 'data', 'taxonomy-slugs.json'), 'utf8'))
    : '';
  const articleRegistryHash = fs.existsSync(path.join(PATHS.root, 'data', 'article-slugs.json'))
    ? sha1(fs.readFileSync(path.join(PATHS.root, 'data', 'article-slugs.json'), 'utf8'))
    : '';
  return {
    templatesHash: templatesSig.hash,
    libHash: libSig.hash,
    configHash,
    taxonomyRegistryHash,
    articleRegistryHash,
    combined: sha1([templatesSig.hash, libSig.hash, configHash, taxonomyRegistryHash, articleRegistryHash].join('|')),
  };
}

function postsFingerprint(allPosts) {
  return sha1(JSON.stringify(allPosts.map(p => ({
    slug: p.slug,
    title: p.title,
    description: p.description,
    tags: p.tags,
    categoryPath: p.categoryPath,
    categoryPaths: p.categoryPaths,
    aliases: p.aliases,
    pin: p.pin === true,
    created_at: p.created_at,
    updated_at: p.updated_at,
    url: p.url,
  }))));
}

function collectPostGraphSources(allPosts, rawByFile = new Map()) {
  const sourceContents = {};
  const sourceHashes = {};

  allPosts.forEach(post => {
    const resolved = path.resolve(post.file);
    const raw = rawByFile.has(resolved) ? rawByFile.get(resolved) : fs.readFileSync(post.file, 'utf8');
    sourceContents[post.sourcePath] = raw;
    sourceHashes[post.sourcePath] = sha1(raw);
  });

  return { sourceContents, sourceHashes };
}

/**
 * Auto-convert any non-WebP images in media/images/ to WebP.
 * - PNG/JPG/JPEG → cwebp -q 80 (or -lossless for files < 50KB)
 * - PDF (image-PDFs in media/images/) → pdftoppm → cwebp -q 80
 * - GIF: skipped (animation not preserved by cwebp)
 * - media/pdf/ (documents): untouched
 * Deletes originals after successful conversion.
 * Also updates src="..." references in articles from old extensions to .webp.
 */
function convertMediaImagesToWebP() {
  const imagesDir = path.join(PATHS.media, 'images');
  if (!fs.existsSync(imagesDir)) return { converted: 0, updated: 0 };

  const stats = { converted: 0, updated: 0 };
  const CONVERTIBLE = /\.(png|jpe?g|pdf|gif)$/i;

  // Collect all convertible files
  const files = walkFiles(imagesDir, (fullPath) => CONVERTIBLE.test(fullPath));

  for (const srcFile of files) {
    const ext = path.extname(srcFile).toLowerCase();
    const base = srcFile.replace(/\.[^.]+$/, '');
    const webpFile = base + '.webp';

    // Skip if valid non-empty WebP already exists
    if (fs.existsSync(webpFile)) {
      if (fs.statSync(webpFile).size > 0) {
        fs.unlinkSync(srcFile);
      }
      continue;
    }

    try {
      if (ext === '.pdf') {
        // PDF → PNG → WebP
        const tmpPrefix = base + '_tmp_convert';
        const tmpPng = tmpPrefix + '.png';
        try {
          execFileSync('pdftoppm', ['-png', '-r', '200', '-singlefile', srcFile, tmpPrefix], { stdio: 'pipe' });
          if (fs.existsSync(tmpPng)) {
            execFileSync('cwebp', ['-q', '80', tmpPng, '-o', webpFile], { stdio: 'pipe' });
          }
        } finally {
          if (fs.existsSync(tmpPng)) fs.unlinkSync(tmpPng);
        }
      } else if (ext === '.gif') {
        // GIF → animated WebP (preserves animation)
        execFileSync('gif2webp', ['-q', '80', srcFile, '-o', webpFile], { stdio: 'pipe' });
      } else {
        // PNG/JPG/JPEG → WebP
        const srcStat = fs.statSync(srcFile);
        const args = srcStat.size < 51200
          ? ['-lossless', srcFile, '-o', webpFile]
          : ['-q', '80', srcFile, '-o', webpFile];
        execFileSync('cwebp', args, { stdio: 'pipe' });
      }

      if (fs.existsSync(webpFile) && fs.statSync(webpFile).size > 0) {
        fs.unlinkSync(srcFile);
        stats.converted++;
      }
    } catch (e) {
      // Conversion failed — keep original
      console.log(`  ⚠ Failed to convert: ${path.relative(PATHS.root, srcFile)}`);
    }
  }

  // Update article references: replace .png/.jpg/.jpeg/.pdf/.gif → .webp for images that now exist as WebP
  const pagesDir = PATHS.pages;
  if (fs.existsSync(pagesDir)) {
    const htmlFiles = walkFiles(pagesDir, (f) => f.endsWith('.html'));
    for (const htmlFile of htmlFiles) {
      let content = fs.readFileSync(htmlFile, 'utf8');
      const original = content;
      content = content.replace(
        /src="(media\/images\/[^"]*?)\.(png|jpe?g|pdf|gif)"/g,
        (match, prefix, ext) => {
          const webpPath = path.join(PATHS.root, prefix + '.webp');
          if (fs.existsSync(webpPath)) {
            stats.updated++;
            return `src="${prefix}.webp"`;
          }
          return match;
        }
      );
      if (content !== original) {
        fs.writeFileSync(htmlFile, content, 'utf8');
      }
    }
  }

  return stats;
}


/** Allowlist for media that is not referenced from src/pages but must ship. */
function readMediaKeepList() {
  const file = path.join(PATHS.root, 'data', 'media-keep.txt');
  if (!fs.existsSync(file)) return [];
  return fs
    .readFileSync(file, 'utf8')
    .split('\n')
    .map((line) => line.replace(/#.*/, '').trim())
    .filter(Boolean)
    .map((line) => line.replace(/^\.\//, ''));
}

/**
 * Image pipeline: only referenced media ships, and large referenced images get
 * 960/1600 derivatives so phones stop decoding multi-megapixel originals.
 */
async function buildImagePipeline(mediaRefs) {
  const dims = await readImageDimensions(
    PATHS.media,
    path.join(PATHS.root, '.cache', 'image-dims.json'),
    [...mediaRefs].filter((rel) => DIMENSION_EXT.test(rel))
  );
  const stats = await ensureVariants({
    mediaDir: PATHS.media,
    publicDir: PATHS.public,
    refs: mediaRefs,
    cachePath: path.join(PATHS.root, '.cache', 'image-variants.json'),
    log: (msg) => console.log(msg),
  });
  return { dims, stats };
}

async function build() {
  console.log('🔨 Building gongshangzheng.github.io...\n');

  fs.mkdirSync(PATHS.public, { recursive: true });

  const assetStats = copyDir(
    PATHS.assets,
    path.join(PATHS.public, 'assets'),
    (srcPath) => {
      const rel = path.relative(PATHS.assets, srcPath).replace(/\\/g, '/');
      if (rel === 'css/hugo-theme.css') return false;
      if (rel === 'css/css-manifest.json') return false;
      if (rel.startsWith('css/modules/')) return false;
      return true;
    }
  );
  const webpStats = convertMediaImagesToWebP();
  if (webpStats.converted > 0 || webpStats.updated > 0) {
    console.log(`✓ webp: ${webpStats.converted} converted, ${webpStats.updated} article refs updated`);
  }
  // Deploy only the media that pages actually reference. 5956 of 7696 files
  // (1.42GB) used to ship without any page pointing at them.
  const mediaRefs = scanReferencedMedia(PATHS.root);
  const mediaKeep = readMediaKeepList();
  const wantedMedia = new Set([...mediaRefs, ...mediaKeep]);
  const missingMedia = missingReferencedMedia(PATHS.media, mediaRefs);
  const mediaFilter = (srcPath) => {
    const rel = 'media/' + path.relative(PATHS.media, srcPath).replace(/\\/g, '/');
    return wantedMedia.has(rel);
  };
  const skippedMedia = mediaFilter
    ? walkFiles(PATHS.media).filter((p) => {
        const rel = 'media/' + path.relative(PATHS.media, p).replace(/\\/g, '/');
        return !wantedMedia.has(rel) && fs.statSync(p).size > 5 * 1024 * 1024;
      })
    : [];
  const mediaStats = copyDir(
    PATHS.media,
    path.join(PATHS.public, 'media'),
    mediaFilter,
    (destPath) => /\.w\d+\.webp$/.test(destPath)
  );
  const cssStats = buildCss();
  const bundleStats = buildRuntimeBundle();
  const imagePipeline = await buildImagePipeline(mediaRefs);

  const rawByFile = new Map();
  const allPosts = collectPosts(rawByFile);
  const postsBySourcePath = new Map(allPosts.map(p => [p.sourcePath, p]));
  const taxonomy = ensureTaxonomyRegistry(allPosts);
  // One shared category tree for the whole site (pages fetch it on demand
  // instead of each inlining its own copy).
  const categoryTree = buildCategoryTreeData(PATHS, allPosts, taxonomy);
  const graphSources = collectPostGraphSources(allPosts, rawByFile);
  const postGraphUpdate = updatePostGraphDb(loadPostGraphDb(POST_GRAPH_DB_PATH), allPosts, {
    force: BUILD_FORCE,
    sourceContents: graphSources.sourceContents,
    sourceHashes: graphSources.sourceHashes,
  });
  const postGraphIndex = exportPostGraphIndex(postGraphUpdate.graphDb);
  const postGraphHash = sha1(JSON.stringify(postGraphIndex));
  const postGraphChanged = BUILD_FORCE || cache.getGlobal('postGraphHash') !== postGraphHash;
  savePostGraphDb(POST_GRAPH_DB_PATH, postGraphUpdate.graphDb);
  writePublic(PATHS.public, 'post-graph-index.json', JSON.stringify(postGraphIndex, null, 2));

  const firstBuild = !cache.getGlobal('globalFingerprint');
  const globals = buildGlobalsFingerprint();
  // Pages embed the tree's ?v= version, so a tree change must rebuild every page
  // that carries the category browser.
  globals.combined = sha1([globals.combined, categoryTree.version].join('|'));
  const prevGlobals = cache.getGlobal('globalFingerprint');
  const globalChanged = BUILD_FORCE || !prevGlobals || prevGlobals !== globals.combined;

  const pageFiles = walkDir(PATHS.pages);
  const pageHashes = {};
  const changedPageFiles = [];
  const removedPages = [];

  const currentPageSet = new Set(pageFiles.map(f => path.relative(PATHS.root, f).replace(/\\/g, '/')));
  const cachedPages = cache.data.pages || {};
  Object.keys(cachedPages).forEach(key => {
    if (!currentPageSet.has(key)) {
      // Delete stale output file before removing cache entry
      const staleEntry = cache.getPage(key);
      if (staleEntry && staleEntry.output) {
        const stalePath = path.join(PATHS.public, staleEntry.output);
        if (fs.existsSync(stalePath)) {
          fs.unlinkSync(stalePath);
        }
      }
      removedPages.push(key);
      cache.deletePage(key);
    }
  });

  for (const file of pageFiles) {
    const resolved = path.resolve(file);
    const raw = rawByFile.has(resolved) ? rawByFile.get(resolved) : fs.readFileSync(file, 'utf8');
    const pageHash = sha1(raw);
    pageHashes[resolved] = pageHash;
    const prev = cache.getPage(resolved);
    const sourcePath = path.relative(PATHS.root, file).replace(/\\/g, '/');
    const outSlug = postsBySourcePath.get(sourcePath)?.slug || path.basename(file, path.extname(file));
    const outName = outSlug + '.html';
    const outPath = path.join(PATHS.public, outName);
    const usesPostGraph = raw.indexOf('{{< post-graph') >= 0;
    const changed = globalChanged || BUILD_FORCE || !prev || prev.sourceHash !== pageHash || !fs.existsSync(outPath) || (postGraphChanged && usesPostGraph);
    if (changed) changedPageFiles.push(file);
  }

  const articleStats = buildArticles(PATHS, allPosts, buildContext, RECENT_COUNT, {
    onlyFiles: changedPageFiles,
    taxonomy,
    categoryTreeSrc: categoryTree.src,
    imageDims: imagePipeline.dims,
    postGraph: postGraphIndex,
    onBuilt(file) {
      const resolved = path.resolve(file);
      const sourcePath = path.relative(PATHS.root, file).replace(/\\/g, '/');
      cache.setPage(resolved, {
        sourceHash: pageHashes[resolved],
        output: (postsBySourcePath.get(sourcePath)?.slug || path.basename(file, path.extname(file))) + '.html',
      });
    },
  });

  buildSlides(PATHS, buildContext);

  const allPostsHash = postsFingerprint(allPosts);
  const derivedBaseHash = sha1([allPostsHash, globals.combined].join('|'));

  let postsPageStats;
  const postsPageHash = sha1(['posts-page', derivedBaseHash, String(RECENT_COUNT)].join('|'));
  const postsPageOut = path.join(PATHS.public, 'posts', 'index.html');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('postsPageHash') === postsPageHash && fs.existsSync(postsPageOut)) {
    postsPageStats = { built: 0, reused: 1, total: 1 };
  } else {
    buildPostsPage(PATHS, allPosts, buildContext);
    cache.setGlobal('postsPageHash', postsPageHash);
    postsPageStats = { built: 1, reused: 0, total: 1 };
  }

  let taxonomyStats;
  const taxonomyHash = sha1(['taxonomy', derivedBaseHash].join('|'));
  const taxonomyOut = path.join(PATHS.public, 'tags', 'index.html');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('taxonomyHash') === taxonomyHash && fs.existsSync(taxonomyOut)) {
    const prev = cache.getGlobal('taxonomyStats') || { tags: 0, categories: 0, subcategories: 0, total: 0 };
    taxonomyStats = { ...prev, built: 0, reused: prev.total };
  } else {
    const builtTaxonomy = buildTaxonomyPages(PATHS, allPosts, buildContext, taxonomy);
    cache.setGlobal('taxonomyHash', taxonomyHash);
    cache.setGlobal('taxonomyStats', builtTaxonomy);
    taxonomyStats = { ...builtTaxonomy, built: builtTaxonomy.total, reused: 0 };
  }

  let knowledgeStats;
  const knowledgeManifestPath = path.join(PATHS.root, 'data', 'knowledge-manifest.json');
  const knowledgeScopePath = path.join(PATHS.root, 'knowledge-scope.json');
  const knowledgeManifestRaw = fs.existsSync(knowledgeManifestPath) ? fs.readFileSync(knowledgeManifestPath, 'utf8') : '';
  const knowledgeScopeRaw = fs.existsSync(knowledgeScopePath) ? fs.readFileSync(knowledgeScopePath, 'utf8') : '';
  const knowledgeHash = sha1(['knowledge', globals.combined, knowledgeManifestRaw, knowledgeScopeRaw].join('|'));
  const knowledgeOut = path.join(PATHS.public, 'knowledge', 'index.html');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('knowledgeHash') === knowledgeHash && fs.existsSync(knowledgeOut)) {
    const prevCount = cache.getGlobal('knowledgeCount') || 0;
    writtenPaths.add('knowledge/index.html');
    knowledgeStats = { built: 0, reused: 1, total: prevCount };
  } else {
    const builtKnowledge = buildKnowledgePage(PATHS, buildContext);
    cache.setGlobal('knowledgeHash', knowledgeHash);
    cache.setGlobal('knowledgeCount', builtKnowledge.total);
    knowledgeStats = { built: 1, reused: 0, total: builtKnowledge.total };
  }

  let searchStats;
  const searchHash = sha1(['search', derivedBaseHash].join('|'));
  const searchOut = path.join(PATHS.public, 'search-index.json');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('searchHash') === searchHash && fs.existsSync(searchOut)) {
    const prev = cache.getGlobal('searchCount') || 0;
    searchStats = { built: 0, reused: prev, total: prev };
  } else {
    const count = buildSearch(PATHS, allPosts);
    cache.setGlobal('searchHash', searchHash);
    cache.setGlobal('searchCount', count);
    searchStats = { built: count, reused: 0, total: count };
  }

  let indexStats;
  const indexHash = sha1(['post-index', derivedBaseHash].join('|'));
  const indexOut = path.join(PATHS.public, 'post-index.json');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('postIndexHash') === indexHash && fs.existsSync(indexOut)) {
    const prev = cache.getGlobal('postIndexCount') || 0;
    indexStats = { built: 0, reused: prev, total: prev };
  } else {
    const count = buildIndex(PATHS, allPosts);
    cache.setGlobal('postIndexHash', indexHash);
    cache.setGlobal('postIndexCount', count);
    indexStats = { built: count, reused: 0, total: count };
  }

  let rssStats;
  const rssHash = sha1(['rss', derivedBaseHash].join('|'));
  const rssOut = path.join(PATHS.public, 'feed.xml');
  if (!BUILD_FORCE && !firstBuild && cache.getGlobal('rssHash') === rssHash && fs.existsSync(rssOut)) {
    const prev = cache.getGlobal('rssCount') || 0;
    rssStats = { built: 0, reused: prev, total: prev };
  } else {
    const count = buildRss(PATHS, allPosts, buildContext);
    cache.setGlobal('rssHash', rssHash);
    cache.setGlobal('rssCount', count);
    rssStats = { built: count, reused: 0, total: count };
  }

  cache.setGlobal('globalFingerprint', globals.combined);
  cache.setGlobal('postGraphHash', postGraphHash);
  cache.save();

  // Prune stale outputs: slug migrations leave old filenames behind and those
  // stale pages then get served and inflate size measurements. Safe only on a
  // full build, where every expected file is rewritten.
  let prunedOutputs = 0;
  if (BUILD_FORCE || firstBuild) {
    for (const file of walkFiles(PATHS.public, (p) => p.endsWith('.html'))) {
      const relOut = path.relative(PATHS.public, file).replace(/\\/g, '/');
      // copyDir already removes stale static assets. Copied HTML does not go through writePublic.
      if (relOut.startsWith('assets/') || writtenPaths.has(relOut)) continue;
      fs.unlinkSync(file);
      prunedOutputs++;
    }
  }

  logSummary('assets', assetStats);
  logSummary('media', mediaStats);
  logSummary('image variants', { built: imagePipeline.stats.built, reused: imagePipeline.stats.reused, skipped: imagePipeline.stats.skipped, total: imagePipeline.stats.built + imagePipeline.stats.reused });
  if (missingMedia.length) {
    console.log(`⚠ media: ${missingMedia.length} 个被引用但缺失的文件`);
    for (const m of missingMedia.slice(0, 10)) console.log(`    ${m}`);
  }
  if (skippedMedia.length) {
    console.log(`ℹ media: ${skippedMedia.length} 个未引用且 >5MB 的文件未部署（确认是否有外站直链）`);
    for (const m of skippedMedia.slice(0, 10)) console.log(`    ${path.relative(PATHS.root, m)}`);
  }
  logSummary('css', cssStats);
  logSummary('runtime bundle', bundleStats);
  logSummary('posts', { total: allPosts.length });
  logSummary('category tree', `${categoryTree.count} top-level, ${(categoryTree.bytes / 1024).toFixed(0)}KB, v=${categoryTree.version}`);
  logSummary('articles', { built: articleStats.built, reused: articleStats.reused, total: articleStats.total });
  logSummary('posts listing', postsPageStats);
  logSummary('taxonomy', { built: taxonomyStats.built, reused: taxonomyStats.reused, total: taxonomyStats.total });
  logSummary('knowledge', knowledgeStats);
  logSummary('search index', searchStats);
  logSummary('post graph', { built: postGraphUpdate.stats.updated, reused: postGraphUpdate.stats.reused, removed: postGraphUpdate.stats.removed, total: postGraphUpdate.stats.total });
  logSummary('post index', indexStats);
  logSummary('rss', rssStats);
  if (removedPages.length) logVerbose(`Removed cache entries: ${removedPages.length}`);
  if (prunedOutputs) logSummary('pruned outputs', `${prunedOutputs} stale files`);

  console.log('\n✅ Build complete!\n');

  // Post-build lint: check page files for HTML structure errors
  try {
    let out;
    try {
      out = execFileSync('node', ['lib/lint-html.js', 'src/pages/*.html'], { encoding: 'utf8', maxBuffer: 4 * 1024 * 1024 });
    } catch(e) {
      out = (e.stdout || '') + (e.stderr || '');
    }
    const lines = out.split('\n');
    let errCount = 0, errNames = [], pendingFile = '';
    lines.forEach(l => {
      if (l.startsWith('🔍 ')) pendingFile = l.replace('🔍 ', '');
      if (l.includes('❌ Errors:') && pendingFile) {
        errCount++;
        errNames.push(pendingFile);
      }
    });
    if (errCount > 0) {
      console.log(`  ⚠ Lint: ${errCount} file(s) with errors (build succeeded but lint issues exist)`);
      errNames.forEach(n => console.log('    ' + n));
      console.log('  Run: node lib/lint-html.js <file> for details');
      console.log('  Auto-fix: ~/.venv/bin/python3 scripts/fix-article.py <file> --dry-run\n');
    }
  } catch(e) {}
}

build().catch((err) => {
  console.error(`❌ Build failed: ${err.stack || err.message}`);
  process.exit(1);
});
