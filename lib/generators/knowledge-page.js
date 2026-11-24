/**
 * Static Knowledge Hub page builder (/knowledge/index.html).
 *
 * Reads committed data/knowledge-manifest.json + knowledge-scope.json
 * (never touches local WeKnora secrets or network endpoints during build).
 */

const fs = require('fs');
const path = require('path');
const { writePublic } = require('../utils');
const { assemblePage } = require('./page');
const { escapeHtml } = require('./transform');

function readJsonSafe(filePath, fallback) {
  if (!fs.existsSync(filePath)) return fallback;
  try {
    const parsed = JSON.parse(fs.readFileSync(filePath, 'utf8'));
    return parsed && typeof parsed === 'object' ? parsed : fallback;
  } catch (_) {
    return fallback;
  }
}

function normalizeTextList(raw) {
  if (!Array.isArray(raw)) return [];
  const seen = new Set();
  const out = [];
  for (const val of raw) {
    const s = String(val || '').trim();
    if (s && !seen.has(s.toLowerCase())) {
      seen.add(s.toLowerCase());
      out.push(s);
    }
  }
  return out;
}

function safeExternalUrl(raw) {
  const url = String(raw || '').trim();
  if (/^https?:\/\//i.test(url)) return url;
  return '';
}

function renderKnowledgeContent(manifest, scope) {
  const items = Array.isArray(manifest && manifest.items) ? manifest.items : [];
  const title = (scope && scope.title) || (manifest && manifest.scope && manifest.scope.title) || '知识库';
  const description = (scope && scope.description)
    || (manifest && manifest.scope && manifest.scope.description)
    || '从本地 WeKnora 统一知识库筛选公开的学术论文、技术网页与资料索引。';

  const scopeKbs = normalizeTextList((scope && scope.kb_names) || (manifest && manifest.scope && manifest.scope.kb_names));
  const scopeTags = normalizeTextList((scope && scope.tags) || (manifest && manifest.scope && manifest.scope.tags));
  const generatedRaw = String((manifest && manifest.generated_at) || '');
  const generatedDate = generatedRaw ? generatedRaw.slice(0, 10) : '';

  const scopeChips = [];
  if (scopeKbs.length) {
    scopeChips.push(`<span class="knowledge-scope-chip">范围库：${escapeHtml(scopeKbs.join(' / '))}</span>`);
  }
  if (scopeTags.length) {
    scopeChips.push(`<span class="knowledge-scope-chip">筛选标签：${escapeHtml(scopeTags.join(', '))}</span>`);
  }

  const metaParts = [`<span>共 ${items.length} 条公开资料</span>`];
  if (generatedDate) {
    metaParts.push(`<span>同步日期：${escapeHtml(generatedDate)}</span>`);
  }

  const headerHtml = [
    '<header class="knowledge-header">',
    '  <div class="knowledge-title-row">',
    `    <h1 class="knowledge-title">${escapeHtml(title)}</h1>`,
    '  </div>',
    `  <p class="knowledge-lead">${escapeHtml(description)}</p>`,
    '  <div class="knowledge-meta-strip">',
    `    ${metaParts.join('')}`,
    `    ${scopeChips.join('')}`,
    '  </div>',
    '</header>',
  ].join('\n');

  if (!items.length) {
    const tagHint = scopeTags.length ? scopeTags.join(', ') : 'public';
    const emptyHtml = [
      '<section class="knowledge-empty" aria-label="公开知识库说明">',
      '  <h2>当前暂无已公开条目</h2>',
      `  <p>本页仅展示带有指定公开筛选标签（当前配置为 <code>${escapeHtml(tagHint)}</code>）的资料，因此未打标的个人文献与内部草稿不会出现在公开站点中。</p>`,
      '  <p>在 WeKnora 本地主库中为条目添加公开标签后，运行 <code>npm run knowledge:sync &amp;&amp; node build.js</code> 即可更新这里。</p>',
      '</section>',
    ].join('\n');
    return `<div class="main-content"><div class="knowledge-hub" id="knowledge-hub">\n${headerHtml}\n${emptyHtml}\n</div></div>`;
  }

  const kbNames = Array.from(new Set(items.map((it) => String(it.kb_name || '').trim()).filter(Boolean))).sort();
  const tagCounts = new Map();
  for (const item of items) {
    for (const tag of normalizeTextList(item.tags)) {
      tagCounts.set(tag, (tagCounts.get(tag) || 0) + 1);
    }
  }
  const topTags = Array.from(tagCounts.entries())
    .sort((a, b) => (b[1] - a[1]) || a[0].localeCompare(b[0]))
    .slice(0, 18)
    .map(([name]) => name);

  const kbButtonsHtml = kbNames.length > 1
    ? [
        '<div class="knowledge-filter-groups" role="group" aria-label="按知识库筛选">',
        '  <span class="knowledge-filter-label">知识库：</span>',
        '  <button type="button" class="knowledge-chip is-active" data-filter-kb="all" aria-pressed="true">全部</button>',
        ...kbNames.map(
          (kb) => `<button type="button" class="knowledge-chip" data-filter-kb="${escapeHtml(kb)}" aria-pressed="false">${escapeHtml(kb)}</button>`
        ),
        '</div>',
      ].join('\n')
    : '';

  const tagButtonsHtml = topTags.length > 1
    ? [
        '<div class="knowledge-filter-groups" role="group" aria-label="按标签筛选">',
        '  <span class="knowledge-filter-label">标签：</span>',
        '  <button type="button" class="knowledge-chip is-active" data-filter-tag="all" aria-pressed="true">全部</button>',
        ...topTags.map(
          (tag) => `<button type="button" class="knowledge-chip" data-filter-tag="${escapeHtml(tag)}" aria-pressed="false">${escapeHtml(tag)}</button>`
        ),
        '</div>',
      ].join('\n')
    : '';

  const controlsHtml = [
    '<section class="knowledge-controls" aria-label="筛选知识条目">',
    '  <div class="knowledge-search-row">',
    '    <input id="knowledge-search" class="knowledge-search-input" type="search" placeholder="搜索标题、摘要或标签…" aria-label="搜索公开知识条目" autocomplete="off">',
    `    <span id="knowledge-visible-count" class="knowledge-result-count">显示 ${items.length} / ${items.length} 条</span>`,
    '  </div>',
    kbButtonsHtml,
    tagButtonsHtml,
    '</section>',
  ].filter(Boolean).join('\n');

  const cardHtmlList = items.map((item) => {
    const itemTitle = String(item.title || item.id || '未命名资料');
    const kbName = String(item.kb_name || '').trim();
    const fileType = String(item.file_type || item.source_type || '').trim().toUpperCase();
    const tags = normalizeTextList(item.tags);
    const excerpt = String(item.description || item.excerpt || '').trim();
    const dateStr = String(item.updated_at || item.created_at || '').slice(0, 10);
    const extUrl = safeExternalUrl(item.source_url);
    const titleNode = extUrl
      ? `<a href="${escapeHtml(extUrl)}" target="_blank" rel="noopener noreferrer">${escapeHtml(itemTitle)}</a>`
      : escapeHtml(itemTitle);
    const searchBlob = [itemTitle, excerpt, kbName, tags.join(' ')].join(' ').toLowerCase();

    const badges = [];
    if (kbName) badges.push(`<span class="knowledge-badge">${escapeHtml(kbName)}</span>`);
    if (fileType) badges.push(`<span class="knowledge-badge">${escapeHtml(fileType)}</span>`);
    for (const tag of tags.slice(0, 6)) {
      badges.push(`<span class="knowledge-badge">${escapeHtml(tag)}</span>`);
    }
    const extLinkHtml = extUrl
      ? `<a class="knowledge-ext-link" href="${escapeHtml(extUrl)}" target="_blank" rel="noopener noreferrer">查看原文</a>`
      : '';

    return [
      `<article class="knowledge-card" data-kb="${escapeHtml(kbName)}" data-tags="${escapeHtml(tags.join('\x1f'))}" data-search="${escapeHtml(searchBlob)}">`,
      '  <div class="knowledge-card-head">',
      `    <h2 class="knowledge-card-title">${titleNode}</h2>`,
      dateStr ? `    <span class="knowledge-card-date">${escapeHtml(dateStr)}</span>` : '',
      '  </div>',
      excerpt ? `  <p class="knowledge-card-excerpt">${escapeHtml(excerpt)}</p>` : '',
      '  <div class="knowledge-card-meta">',
      `    ${badges.join('')}`,
      `    ${extLinkHtml}`,
      '  </div>',
      '</article>',
    ].filter(Boolean).join('\n');
  });

  const filteredEmptyHtml = [
    '<section id="knowledge-filtered-empty" class="knowledge-empty" hidden>',
    '  <h2>没有匹配当前条件的公开条目</h2>',
    '  <p>可以清空搜索词，或者切回上方的全部标签筛选。</p>',
    '</section>',
  ].join('\n');

  return [
    '<div class="main-content">',
    '  <div class="knowledge-hub" id="knowledge-hub">',
    headerHtml,
    controlsHtml,
    `    <div class="knowledge-list">\n${cardHtmlList.join('\n')}\n    </div>`,
    filteredEmptyHtml,
    '  </div>',
    '</div>',
  ].join('\n');
}

function buildKnowledgePage(paths, buildContext) {
  const manifestPath = path.join(paths.root, 'data', 'knowledge-manifest.json');
  const scopePath = path.join(paths.root, 'knowledge-scope.json');
  const manifest = readJsonSafe(manifestPath, { items: [], scope: {} });
  const scope = readJsonSafe(scopePath, {});

  const title = (scope && scope.title) || 'Knowledge';
  const description = (scope && scope.description) || 'Public knowledge base index';
  const contentHtml = renderKnowledgeContent(manifest, scope);

  let page = assemblePage(paths.templates, contentHtml, buildContext({
    title,
    description,
  }));

  const themeCssTag = '<link rel="stylesheet" href="assets/css/hugo-theme.css">';
  page = page.replace(
    themeCssTag,
    `${themeCssTag}\n<link rel="stylesheet" href="assets/css/modules/knowledge.css">`
  );

  const bodyEndIdx = page.lastIndexOf('</body>');
  if (bodyEndIdx >= 0) {
    page = page.slice(0, bodyEndIdx) + '<script defer src="assets/js/knowledge-page.js"></script>\n' + page.slice(bodyEndIdx);
  }

  writePublic(paths.public, 'knowledge/index.html', page);
  const count = Array.isArray(manifest && manifest.items) ? manifest.items.length : 0;
  return { total: count };
}

module.exports = {
  buildKnowledgePage,
  renderKnowledgeContent,
  safeExternalUrl,
};
