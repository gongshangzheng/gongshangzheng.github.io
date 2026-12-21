/**
 * TOC (Table of Contents) Generator
 *
 * - processHeadings: single combined regex preserves document order
 * - buildTocTree → renderTocNode: proper nested <ul>/<li> structure
 * - Collapsible parents via .toc-toggle button + .toc-collapsed class
 */

// Slugify heading text for use as ID (preserves CJK characters)
const { getCategoryPaths } = require('./category-paths');

// Shared category tree delivered once per site, fetched on demand by the browser.
const CATEGORY_TREE_PATH = 'assets/data/category-tree.json';

function slugify(text) {
  return text
    .trim()
    .replace(/[^\p{L}\p{N}\s-]/gu, '')
    .replace(/\s+/g, '-')
    .replace(/^-+|-+$/g, '')
    .substring(0, 60) || 'section';
}

function withCollapseAttrs(attrs) {
  let collapsible = true;
  let collapsed = false;
  const cleanAttrs = attrs.replace(/\s+([^\s=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g, (attribute, name, double, single, bare) => {
    name = name.toLowerCase();
    const value = (double ?? single ?? bare ?? '').trim().toLowerCase();
    if (name === 'data-collapsible') collapsible = value !== 'false';
    else if (name === 'data-collapsed') collapsed = value === 'true';
    else return attribute;
    return '';
  });
  return `${cleanAttrs} data-collapsible="${collapsible}" data-collapsed="${collapsible && collapsed}"`;
}

// Add IDs to headings in HTML body and return modified HTML + heading data
function processHeadings(bodyHtml) {
  const headings = [];
  let counter = {};

  // --- Outline normalization ---
  // 站点写作习惯是用 `###` 写节标题（`####` 写小节），导致页面大纲是 h1 → h3 的跳级。
  // 470 个页面的节标题还写在卡片组件里（info-box / callout / sources …），它们不进 TOC，
  // 但检测器按 DOM 顺序照样会看到 h1 后紧跟 h3。所以先把被排除容器剔除，再对齐：只改标签、
  // 不改视觉（样式类仍按原层级取，被排除容器里的标题也按同一偏移平移）。
  const shiftHeadingTags = (html) => {
    if (!outlineShift) return html;
    return html.replace(/<(h[2-6])([^>]*)>([\s\S]*?)<\/\1>/gi, (m, tag, attrs, content) => {
      const lv = parseInt(tag[1], 10);
      const out = Math.max(2, lv - outlineShift);
      if (out === lv) return m;
      // 用 data-outline-in 与正文标题区分：组件内部标题不参与大纲排版补偿
      const cleanAttrs = (attrs || '').replace(/\s*data-outline-(?:from|in)="[^"]*"/gi, '');
      return `<h${out}${cleanAttrs} data-outline-in="${lv}">${content}</h${out}>`;
    });
  };


  // --- Placeholder excluded containers so their inner headings are skipped ---
  // section is a main content structure - its headings MUST be in the TOC, not excluded
  const excludedClassRegex = /(?:^|\s)(?:info-box|def-box|theorem-box|example-box|review-box|callout|admonition|table-wrap|photo|quote|sources|chapter-nav)(?:\s|$)/;
  let placeholderHtml = bodyHtml;
  const placeholders = [];

  let scanIdx = 0;
  while (scanIdx < placeholderHtml.length) {
    const divIdx = placeholderHtml.indexOf('<div class="', scanIdx);
    if (divIdx === -1) break;
    const classStart = divIdx + 12;
    const classEnd = placeholderHtml.indexOf('"', classStart);
    if (classEnd === -1) { scanIdx = classStart; continue; }
    const classVal = placeholderHtml.substring(classStart, classEnd);
    if (excludedClassRegex.test(classVal)) {
      const gt = placeholderHtml.indexOf('>', classEnd);
      if (gt === -1) { scanIdx = classEnd; continue; }
      let depth = 1, i = gt + 1;
      while (i < placeholderHtml.length && depth > 0) {
        if (placeholderHtml.substring(i, i + 5) === '<div ') {
          const nextGt = placeholderHtml.indexOf('>', i);
          // Unclosed tag: stop scanning instead of resetting i to 0 forever.
          if (nextGt === -1) break;
          depth++;
          i = nextGt + 1;
        }
        else if (placeholderHtml.substring(i, i + 5) === '<div>') { depth++; i += 5; }
        else if (placeholderHtml.substring(i, i + 6) === '</div>') { depth--; i += 6; }
        else i++;
      }
      const ph = `<!--TOC_EXCLUDE_${placeholders.length}-->`;
      placeholders.push(placeholderHtml.substring(divIdx, i));
      placeholderHtml = placeholderHtml.substring(0, divIdx) + ph + placeholderHtml.substring(i);
      scanIdx = divIdx + ph.length;
    } else {
      scanIdx = classEnd;
    }
  }

  // --- Outline offset ---
  // DOM 归一（不让检测器看到 h1→h3 跳级）与 TOC 层级是两件事，必须分开算：
  // · 标签：整页标题上移到「第一个正文标题 = h2」，这样 h1 → h2 → h3 不跳级；
  // · TOC：页面用 `.ch-title` 当章（本身就是 level 2）时，正文标题要从 level 3 起算，
  //   否则 h3 会被压成 level 2、与章标题撞级，目录就变成一层平铺。
  // 把被排除容器里的 h3（例如 sources 卡的「参考来源」）算进「第一个标题」也不行，同样会压平目录，
  // 所以偏移在剔除容器之后再算。
  const hasChapterTitles = /<div[^>]*class="[^"]*\bch-title\b[^"]*"/i.test(placeholderHtml);
  const firstVisibleLevel = (() => {
    const m = /<h([2-6])[\s>]/i.exec(placeholderHtml);
    return m ? parseInt(m[1], 10) : null;
  })();
  const outlineShift = firstVisibleLevel === null ? 0 : Math.max(0, firstVisibleLevel - 2);
  // 有章标题时，第一个正文标题当作「节」（level 3），更深的标题保持相对顺序
  const sectionShift = hasChapterTitles ? Math.max(0, Math.max(3, firstVisibleLevel || 3) - 3) : 0;
  const tocLevelFor = (level) => {
    if (level <= 2) return 2; // h2 本身就是章，不后移
    return hasChapterTitles ? Math.max(3, level - sectionShift) : Math.max(2, level - outlineShift);
  };
  for (let p = 0; p < placeholders.length; p++) placeholders[p] = shiftHeadingTags(placeholders[p]);

  // --- Single combined regex: .ch-title divs, .ch-subtitle divs, .section-title divs, AND h2-h6, processed in document order ---
  //   Group 1: div opening tag (ch-title)     Group 2: div content
  //   Group 3: div opening tag (ch-subtitle)   Group 4: div content
  //   Group 5: div opening tag (section-title) Group 6: div content
  //   Group 7: h tag name                     Group 8: h attributes   Group 9: h content
  const processed = placeholderHtml.replace(
    /<(div[^>]*class="[^"]*\bch-title\b[^"]*"[^>]*)>(.*?)<\/div>|<(div[^>]*class="[^"]*\bch-subtitle\b[^"]*"[^>]*)>(.*?)<\/div>|<(div[^>]*class="[^"]*\bsection-title\b[^"]*"[^>]*)>(.*?)<\/div>|<(h[2-6])([^>]*)>(.*?)<\/\7>/gi,
    (match, chOpen, chContent, subOpen, subContent, secOpen, secContent, hTag, hAttrs, hContent) => {
      if (chOpen !== undefined) {
        // .ch-title element → level 2
        const text = chContent.replace(/<[^>]*>/g, '').trim();
        if (!text) return match;
        let baseId = slugify(text);
        if (!baseId) baseId = 'chapter';
        counter[baseId] = (counter[baseId] || 0) + 1;
        const id = counter[baseId] > 1 ? `${baseId}-${counter[baseId]}` : baseId;
        headings.push({ level: 2, text, id });
        return `<${withCollapseAttrs(`${chOpen} id="${id}"`)}>${chContent}</div>`;
      } else if (subOpen !== undefined) {
        // .ch-subtitle element → level 3
        const text = subContent.replace(/<[^>]*>/g, '').trim();
        if (!text) return match;
        let baseId = slugify(text);
        if (!baseId) baseId = 'section';
        counter[baseId] = (counter[baseId] || 0) + 1;
        const id = counter[baseId] > 1 ? `${baseId}-${counter[baseId]}` : baseId;
        headings.push({ level: 3, text, id });
        return `<${withCollapseAttrs(`${subOpen} id="${id}"`)}>${subContent}</div>`;
      } else if (secOpen !== undefined) {
        // .section-title element → level 3
        const text = secContent.replace(/<[^>]*>/g, '').trim();
        if (!text) return match;
        let baseId = slugify(text);
        if (!baseId) baseId = 'section';
        counter[baseId] = (counter[baseId] || 0) + 1;
        const id = counter[baseId] > 1 ? `${baseId}-${counter[baseId]}` : baseId;
        headings.push({ level: 3, text, id });
        return `<${withCollapseAttrs(`${secOpen} id="${id}"`)}>${secContent}</div>`;
      } else {
        // h2-h6 heading
        const level = parseInt(hTag[1]);
        const text = hContent.replace(/<[^>]*>/g, '').trim();
        let baseId = slugify(text);
        if (!baseId) baseId = 'section';
        counter[baseId] = (counter[baseId] || 0) + 1;
        const id = counter[baseId] > 1 ? `${baseId}-${counter[baseId]}` : baseId;
        const outLevel = Math.max(2, level - outlineShift);
        headings.push({ level: tocLevelFor(level), text, id });
        // Strip any existing id/class from attrs to avoid duplicates
        const cleanAttrs = (hAttrs || '').replace(/\s*id="[^"]*"/gi, '').replace(/\s*class="[^"]*"/gi, '');
        // Map 原层级→样式类（h2→ch-title, h3→section-title, h4→ch-section），
        // 归一后标签变了，但排版仍按原层级取用
        const classMap = { 2: 'ch-title', 3: 'section-title', 4: 'ch-section' };
        const headingClass = classMap[level] || '';
        const classAttr = headingClass ? ` class="${headingClass}"` : '';
        // data-outline-from 记录原层级，供 CSS 在标签变化后锁回原排版
        const dataAttr = outlineShift > 0 ? ` data-outline-from="${level}"` : '';
        return `<h${outLevel}${withCollapseAttrs(`${cleanAttrs}${classAttr}${dataAttr} id="${id}"`)}>${hContent}</h${outLevel}>`;
      }
    }
  );

  // Restore excluded containers
  let finalHtml = processed;
  for (let p = placeholders.length - 1; p >= 0; p--) {
    // Use a function replacement so '$$' inside excluded blocks (MathJax display
    // delimiters) is restored literally; string replacement would collapse '$$'
    // to '$' per JavaScript replacement semantics.
    finalHtml = finalHtml.replace(`<!--TOC_EXCLUDE_${p}-->`, () => placeholders[p]);
  }

  return { html: finalHtml, headings };
}

// --- Tree builder ---

function buildTocTree(headings) {
  const root = { children: [] };
  const stack = [{ node: root, level: 0 }];

  for (const h of headings) {
    const node = { ...h, children: [] };
    while (stack.length > 1 && stack[stack.length - 1].level >= h.level) {
      stack.pop();
    }
    stack[stack.length - 1].node.children.push(node);
    stack.push({ node, level: h.level });
  }

  return root.children;
}

function renderTocNode(node) {
  const hasChildren = node.children && node.children.length > 0;
  const collapsedClass = node.collapsed ? ' toc-collapsed' : '';

  let html = '<li';
  if (hasChildren) html += ` class="toc-parent${collapsedClass}"`;
  html += '>';

  // Toggle arrow BEFORE link — visible and inline
  if (hasChildren) {
    html += '<button class="toc-toggle" aria-label="展开/折叠"><svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"/></svg></button>';
  } else {
    html += '<span class="toc-dot"></span>';
  }

  const activeClass = node.active ? ' class="active"' : '';
  html += `<a href="${node.href || `#${node.id}`}" data-level="${node.level}"${activeClass}>${node.text}</a>`;

  if (hasChildren) {
    html += '<ul class="toc-children">';
    for (const child of node.children) {
      html += renderTocNode(child);
    }
    html += '</ul>';
  }

  html += '</li>';
  return html;
}

function buildTocHtml(headings) {
  if (headings.length === 0) return '';
  const tree = buildTocTree(headings);

  let html = '<nav id="toc-nav" class="toc-tree"><ul>';
  for (const node of tree) {
    html += renderTocNode(node);
  }
  html += '</ul></nav>';
  return html;
}

function escapeHtml(text) {
  return String(text || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

const { createTaxonomyResolver } = require('./taxonomy');
const defaultTaxonomy = createTaxonomyResolver();

function isSamePost(post, currentPost) {
  if (!post || !currentPost) return false;
  if (post.slug && currentPost.slug && post.slug === currentPost.slug) return true;
  if (post.url && currentPost.url && post.url === currentPost.url) return true;
  return false;
}

function buildCategoryTree(posts, currentPost = null, taxonomy = defaultTaxonomy) {
  const root = { children: {}, posts: [] };

  for (const p of posts || []) {
    const categoryPaths = getCategoryPaths(p).length ? getCategoryPaths(p) : (p.categories || []).map(name => [name]);
    for (const segments of categoryPaths) {
      if (!segments.length) continue;
      let node = root;
      for (let i = 0; i < segments.length; i++) {
        const seg = segments[i];
        if (!node.children[seg]) {
          node.children[seg] = {
            name: seg,
            posts: [],
            children: {},
            depth: i + 1,
            pathSegments: segments.slice(0, i + 1),
          };
        }
        if (!node.children[seg].posts.some(existing => existing.slug === p.slug)) node.children[seg].posts.push(p);
        node = node.children[seg];
      }
    }
  }

  function sortPosts(arr) {
    return arr.slice().sort((a, b) => {
      if (typeof a.sub_id === 'number' && typeof b.sub_id === 'number') return a.sub_id - b.sub_id;
      if (typeof a.sub_id === 'number') return -1;
      if (typeof b.sub_id === 'number') return 1;
      return (b.created_at || '').localeCompare(a.created_at || '');
    });
  }

  function buildNode(node, level) {
    const childNames = Object.keys(node.children).sort();
    const directPosts = node.posts.filter(p => getCategoryPaths(p).some(path =>
      path.length === node.depth && node.pathSegments.every((seg, index) => path[index] === seg)
    ) || (!getCategoryPaths(p).length && (p.categories || []).length === node.depth));
    const containsCurrent = node.posts.some(post => isSamePost(post, currentPost));

    // Build child folder nodes
    const childNodes = childNames.map(name => buildNode(node.children[name], level + 1));

    // Build post nodes for direct posts
    const postNodes = sortPosts(directPosts).map(post => ({
      type: 'post',
      level: level + 1,
      text: post.title || post.slug || 'Untitled',
      href: post.url || `./${post.slug}.html`,
      active: isSamePost(post, currentPost),
      children: [],
    }));

    // If there are both direct posts and children, group direct posts under "系列文章"
    let allChildren = childNodes;
    if (directPosts.length && childNames.length) {
      allChildren = [{
        type: 'folder',
        level: level + 1,
        text: '系列文章',
        slug: '_direct',
        collapsed: !directPosts.some(post => isSamePost(post, currentPost)),
        children: postNodes,
      }, ...childNodes];
    } else if (directPosts.length) {
      allChildren = postNodes;
    }

    const slug = taxonomy.getNameSlug(node.name);
    return {
      type: 'folder',
      level: level,
      text: node.name,
      slug: slug,
      collapsed: !containsCurrent,
      children: allChildren,
    };
  }

  return Object.keys(root.children).sort().map(name => {
    return buildNode(root.children[name], 1);
  });
}

function buildCategoryHtml(posts, currentPost = null, taxonomy = defaultTaxonomy, options = {}) {
  // The sidebar only needs the current article's own category path: the full
  // tree is fetched by the browser from one shared JSON. Rebuilding the whole
  // site tree here used to cost one O(posts) pass per article.
  const initialPath = getInitialCategoryPath(currentPost);
  const hasCategories = initialPath.length > 0 ||
    (Array.isArray(posts) && posts.some(p => getCategoryPaths(p).length > 0 || (Array.isArray(p.categories) && p.categories.length > 0)));
  if (!hasCategories) return '';
  const dataInitialPath = escapeHtml(JSON.stringify(initialPath));
  const treeSrc = escapeHtml(options.treeSrc || CATEGORY_TREE_PATH);
  let html = `<nav id="category-nav" class="toc-tree category-nav category-browser" data-initial-path="${dataInitialPath}" data-src="${treeSrc}">`;
  html += '<div class="category-browser-bar"><button class="category-back" type="button" disabled>← 返回</button><div class="category-breadcrumb">Categories</div></div>';
  html += '<div class="category-browser-list"></div>';
  html += '<noscript><div class="category-browser-note"><a href="./categories/index.html">查看分类索引</a></div></noscript>';
  html += '</nav>';
  return html;
}

/** Category name path of the article being rendered, e.g. ['AI', '图像压缩']. */
function getInitialCategoryPath(currentPost) {
  if (!currentPost) return [];
  const paths = getCategoryPaths(currentPost);
  if (paths.length) return paths[0].slice();
  return Array.isArray(currentPost.categories) ? currentPost.categories.slice() : [];
}

// --- Sidebar wrapper ---

function buildTocSidebar(headings, posts = [], currentPost = null, taxonomy = defaultTaxonomy, options = {}) {
  const tocContent = buildTocHtml(headings);

  // Show the full site category tree (all top-level categories).
  // Non-current branches collapse by default via buildCategoryTree's
  // `collapsed: !containsCurrent`, so the sidebar stays navigable.
  const categoryContent = buildCategoryHtml(posts, currentPost, taxonomy, options);
  if (!tocContent && !categoryContent) return { sidebar: '', toggle: '' };

  const sidebar = `
<aside id="toc-sidebar" class="toc-sidebar toc-collapsed">
  ${tocContent ? `<div class="toc-section toc-main-section"><div class="toc-header">
    <span class="toc-title">目录</span>
  </div>
  <div class="toc-content toc-section-content">
    ${tocContent}
  </div></div>` : ''}
  ${tocContent && categoryContent ? '<div class="toc-split-handle" title="拖动调整目录与 Categories 高度" role="separator" aria-orientation="horizontal"></div>' : ''}
  ${categoryContent ? `<div class="toc-section categories-section"><div class="toc-header categories-header">
    <span class="toc-title">Categories</span>
  </div>
  <div class="toc-content toc-section-content categories-content">
    ${categoryContent}
  </div></div>` : ''}
  <div class="toc-resize-handle" title="拖动调整宽度"></div>
</aside>
`;

  const toggle = `
<button id="toc-toggle-btn" class="toc-toggle-btn" aria-label="切换目录">
  <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 18 9 12 15 6"></polyline></svg>
</button>`;

  return { sidebar, toggle };
}

module.exports = { processHeadings, buildTocHtml, buildTocSidebar, buildTocTree, buildCategoryHtml, buildCategoryTree, CATEGORY_TREE_PATH };
