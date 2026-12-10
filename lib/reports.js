/**
 * Link-only report pages (src/reports/<slug>/index.html).
 *
 * Reports share the article body pipeline (shortcodes, LaTeX, TOC, optional
 * CSS modules, shortcode deps, MathJax gating) but are intentionally excluded
 * from every listing: no post list, no taxonomy pages, no RSS, no search
 * index, no post graph. They are reachable only by direct link.
 *
 * Pages without sourceWrap get plain template injection instead of DOM
 * surgery. This mirrors the hasSourceWrap=false branch of buildArticles,
 * which already ships for every HTML page that does not open with
 * `<div class="wrap">`.
 */

const fs = require('fs');
const path = require('path');
const { walkFiles, writePublic } = require('./utils');
const { parseFrontmatter } = require('./parser');
const { buildArticles } = require('./generators/articles');
const { assemblePage, buildHero } = require('./generators/page');
const { renderCanvas, canvasToOutline } = require('./canvas/jsoncanvas');

/**
 * Offline fallback for JSON Canvas: for each `data-json-canvas="…canvas"`
 * reference in a built report, pre-render the canvas to a static SVG and wrap
 * it with the readable outline in <noscript>. The runtime (jsoncanvas-runtime.js)
 * re-renders live when JS runs; without JS or with a missing file the static
 * version stays visible.
 */
function prerenderJsonCanvases(paths, publicDir, builtOutputs) {
  const { marked } = require('marked');
  let count = 0;
  for (const relOut of builtOutputs) {
    const file = path.join(publicDir, relOut);
    let html = fs.readFileSync(file, 'utf8');
    const refs = [...html.matchAll(/data-json-canvas="([^"]+)"/g)].map(m => m[1]);
    if (!refs.length) continue;
    let dirty = false;
    for (const ref of new Set(refs)) {
      const jsonPath = path.join(publicDir, ref);
      if (!fs.existsSync(jsonPath)) continue;
      let canvas;
      try {
        canvas = JSON.parse(fs.readFileSync(jsonPath, 'utf8'));
      } catch (_) { continue; }
      const svg = renderCanvas(canvas, { marked });
      const outline = canvasToOutline(canvas);
      const esc = (s) => s.replace(/[&<>]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]));
      // The static pre-render is the visible layer (with or without JS); the
      // text outline rides in <noscript> for no-JS readers. The browser runtime
      // never replaces a container that already has the static layer.
      const noscript = `<div class="json-canvas-static">${svg}</div><noscript><pre class="json-canvas-outline" style="white-space:pre-wrap;font-size:0.9em">${esc(outline)}</pre></noscript>`;
      const attrRe = new RegExp('(<[^>]*data-json-canvas="' + ref.replace(/[.*+?^$()[\]\\]/g, '\\$&') + '"[^>]*>)');
      html = html.replace(attrRe, '$1' + noscript);
      count++;
      dirty = true;
    }
    if (dirty) fs.writeFileSync(file, html);
  }
  return count;
}

const REPORTS_INDEX_INTRO = '临时报告归档：只通过链接进入，不挂在站点导航与列表里';

// Theme-variable-only styling for the index list (no literal colors, so it
// follows the site's light/dark themes like every other page).
const REPORTS_INDEX_STYLE = [
  '.report-list{list-style:none;margin:1.5rem 0;padding:0;display:flex;flex-direction:column;gap:1rem}',
  '.report-list li{background:var(--bg-card);border:1px solid var(--border-color);border-radius:8px;padding:1rem 1.25rem}',
  '.report-list a{color:var(--text-heading);font-weight:600;text-decoration:none}',
  '.report-list a:hover{color:var(--accent)}',
  '.report-list time{color:var(--text-muted);font-size:.9em;margin-left:.75rem}',
  '.report-list p{color:var(--text-muted);margin:.5rem 0 0}',
].join('\n');

function escapeHtml(s) {
  return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

/**
 * Directory index at public/reports/index.html (`/reports/`). Built from
 * each report's frontmatter, newest first, and rendered through the same
 * page template as articles. Like the reports themselves it is reachable
 * only by direct link: nothing links to it from nav/listings/search.
 */
function buildReportsIndex(paths, buildContext, reports) {
  const sorted = [...reports].sort((a, b) =>
    String(b.date).localeCompare(String(a.date)) || String(b.slug).localeCompare(String(a.slug)));
  const items = sorted.map(r =>
    `<li><a href="reports/${escapeHtml(r.slug)}/">${escapeHtml(r.title)}</a> <time>${escapeHtml(r.date)}</time> <p>${escapeHtml(r.description)}</p></li>`);
  const listing = items.length
    ? `<ul class="report-list">${items.join('')}</ul>`
    : '<p>暂无报告</p>';
  const fm = { title: 'Reports', hero_title: 'Reports', hero_sub: REPORTS_INDEX_INTRO };
  const contentHtml = `${buildHero(fm)}<div class="wrap">${listing}</div>`;
  const context = buildContext({
    title: 'Reports',
    description: REPORTS_INDEX_INTRO,
    PAGE_STYLE: REPORTS_INDEX_STYLE,
    toc: false,
  });
  let page = assemblePage(paths.templates, contentHtml, context);
  page = page.replace('<!-- INJECT toc_sidebar -->', '').replace('<!-- INJECT toc_toggle -->', '');
  writePublic(paths.public, 'reports/index.html', page);
  return sorted.length;
}

function buildReports(paths, allPosts, buildContext, options) {
  const reportsDir = path.join(paths.src, 'reports');
  const entries = fs.existsSync(reportsDir)
    ? fs.readdirSync(reportsDir, { withFileTypes: true })
        .filter(e => e.isDirectory() && !e.name.startsWith('_') && !e.name.startsWith('.'))
    : [];
  if (!entries.length) {
    const indexed = buildReportsIndex(paths, buildContext, []);
    return { built: 0, reused: 0, total: 0, copied: 0, canvases: 0, indexed };
  }

  const files = [];
  const reportMetas = [];
  let copied = 0;
  for (const entry of entries) {
    const slugDir = path.join(reportsDir, entry.name);
    const indexFile = path.join(slugDir, 'index.html');
    if (!fs.existsSync(indexFile)) continue;
    files.push(indexFile);
    const fm = parseFrontmatter(fs.readFileSync(indexFile, 'utf8')).data;
    reportMetas.push({
      slug: entry.name,
      title: fm.title || fm.hero_title || entry.name,
      description: fm.description || fm.hero_sub || '',
      date: String(fm.date || '').slice(0, 10),
    });
    // Report-local assets ship verbatim next to the index (reports/<slug>/…).
    // No WebP conversion, no variant/srcset registration — authors write their
    // own width/height on these (see docs/REPORTS.md).
    for (const file of walkFiles(slugDir)) {
      if (file === indexFile) continue;
      const rel = path.relative(reportsDir, file).split(path.sep).join('/');
      const target = path.join(paths.public, 'reports', rel);
      fs.mkdirSync(path.dirname(target), { recursive: true });
      fs.copyFileSync(file, target);
      copied++;
    }
  }
  if (!files.length) {
    const indexed = buildReportsIndex(paths, buildContext, reportMetas);
    return { built: 0, reused: 0, total: 0, copied, canvases: 0, indexed };
  }

  // Public URL: reports/<slug>/index.html — relative asset URLs (site-root
  // based via <base href>) and TOC anchors work without extra options.
  const opts = Object.assign({}, options, {
    onlyFiles: files,
    // index.html everywhere: must take the article branch, never the site-index one.
    forceArticle: true,
    onOutputPath(file) {
      const slug = path.basename(path.dirname(file));
      return 'reports/' + slug + '/index.html';
    },
  });
  const stats = buildArticles(paths, allPosts, buildContext, 0, opts);
  const builtOutputs = files.map(f => 'reports/' + path.basename(path.dirname(f)) + '/index.html');
  const canvases = prerenderJsonCanvases(paths, paths.public, builtOutputs);
  const indexed = buildReportsIndex(paths, buildContext, reportMetas);
  return { built: stats.built, reused: stats.reused, total: stats.total, copied, canvases, indexed };
}

module.exports = { buildReports, buildReportsIndex, REPORTS_INDEX_INTRO };
