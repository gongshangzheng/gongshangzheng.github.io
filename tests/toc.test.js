/**
 * TOC (Table of Contents) unit tests
 * Run with: node tests/run.js
 */

const assert = require('assert');
const { createTaxonomyResolver } = require('../lib/taxonomy');
const { processHeadings, buildTocHtml, buildTocSidebar } = require('../lib/toc');

const tests = {

  // ===== slugify (implicit via processHeadings) =====

  'processHeadings: adds IDs to h2-h6 preserving case': () => {
    const html = `<h2>Introduction</h2><h3>Background</h3><h2>Conclusion</h2>`;
    const { html: out, headings } = processHeadings(html);
    assert(out.includes('id="Introduction"'));
    assert(out.includes('id="Background"'));
    assert(out.includes('id="Conclusion"'));
    assert.equal(headings.length, 3);
  },

  'processHeadings: CJK characters preserved in IDs': () => {
    const html = `<h2>扩散模型的过程</h2>`;
    const { html: out, headings } = processHeadings(html);
    assert(out.includes('id="扩散模型的过程"'), 'CJK ID should be preserved');
    assert.equal(headings[0].id, '扩散模型的过程');
  },

  'processHeadings: duplicate heading IDs deduplicated with counter': () => {
    const html = `<h2>Section</h2><h2>Section</h2>`;
    const { html: out, headings } = processHeadings(html);
    // IDs are case-sensitive (not lowercased) — but duplicates still get -2 suffix
    assert(out.includes('id="Section"'));
    assert(out.includes('id="Section-2"'));
    assert.equal(headings[0].id, 'Section');
    assert.equal(headings[1].id, 'Section-2');
  },

  'processHeadings: strips HTML tags from heading text for slug': () => {
    const html = `<h2><em>Italic</em> and <strong>Bold</strong></h2>`;
    const { html: out, headings } = processHeadings(html);
    // Tags stripped → "Italic and Bold" → "Italic-and-Bold" (case preserved)
    assert(out.includes('id="Italic-and-Bold"'), `Expected id="Italic-and-Bold", got: ${headings[0].id}`);
  },

  'processHeadings: empty heading text is processed (added to headings)': () => {
    const html = `<h2></h2><p>Other</p>`;
    const { html: out, headings } = processHeadings(html);
    // Empty text → slugify returns '' → counter increments → 'section'
    // But empty text still results in a headings entry (text = '')
    assert.equal(headings.length, 1);
    assert.equal(headings[0].text, '');
  },

  'processHeadings: whitespace-only heading gets default id': () => {
    const html = `<h2>   </h2>`;
    const { headings } = processHeadings(html);
    // Whitespace-only text → slugify trims → '' → counter increments → 'section'
    assert.equal(headings.length, 1);
    assert.equal(headings[0].id, 'section');
  },

  'processHeadings: only processes h2-h6 (not h1)': () => {
    const html = `<p>Paragraph</p><h2>Title</h2><h1>Skip H1</h1>`;
    const { html: out, headings } = processHeadings(html);
    assert(out.includes('<p>Paragraph</p>'));
    assert(out.includes('id="Title"'));
    assert.equal(headings.length, 1);
    assert.equal(headings[0].text, 'Title');
  },

  'processHeadings: existing IDs are replaced by generated slugs': () => {
    // Existing id attribute is stripped and replaced with generated slug
    const html = `<h2 id="my-id">Custom ID</h2>`;
    const { html: out } = processHeadings(html);
    assert(out.includes('id="Custom-ID"'));
    assert(!out.includes('id="my-id"'), 'Existing ID should be replaced by slugify');
    // Should not produce double id attributes
    const idCount = (out.match(/\bid="/g) || []).length;
    assert.equal(idCount, 1, 'Should have exactly one id attribute, got: ' + out);
  },

  'processHeadings: .ch-title elements processed as level 2': () => {
    const html = `<div class="ch-title">Chapter One</div>`;
    const { html: out, headings } = processHeadings(html);
    assert(out.includes('id="Chapter-One"'), `Expected id="Chapter-One", got: ${out.substring(0, 100)}`);
    assert.equal(headings[0].level, 2);
    assert.equal(headings[0].text, 'Chapter One');
  },

  'processHeadings: .section-title elements processed as level 3': () => {
    const html = `<div class="section-title">Section One</div>`;
    const { html: out, headings } = processHeadings(html);
    assert(out.includes('id="Section-One"'), `Expected id="Section-One", got: ${out.substring(0, 100)}`);
    assert.equal(headings[0].level, 3);
    assert.equal(headings[0].text, 'Section One');
  },

  'processHeadings: headings inside content boxes are excluded from TOC': () => {
    const html = `
      <div class="ch-title">Main Chapter</div>
      <div class="def-box"><h3>Definition Title</h3><p>Definition body.</p></div>
      <div class="theorem-box"><h3>Theorem Title</h3><p>Theorem body.</p></div>
      <div class="example-box"><h4>Example Detail</h4><p>Example body.</p></div>
      <h3>Visible Section</h3>
    `;
    const { html: out, headings } = processHeadings(html);
    assert.equal(headings.length, 2);
    assert.deepEqual(headings.map((heading) => heading.text), ['Main Chapter', 'Visible Section']);
    assert(!out.includes('id="Definition-Title"'));
    assert(!out.includes('id="Theorem-Title"'));
    assert(!out.includes('id="Example-Detail"'));
  },

  // ===== heading collapse attributes =====

  'processHeadings: native and legacy outline headings get default collapse attributes': () => {
    const html = `<h2>Native</h2><div class="ch-title">Chapter</div><div class="ch-subtitle">Subtitle</div><div class="section-title">Section</div><h3>Sub Native</h3>`;
    const { html: out, headings } = processHeadings(html);
    assert.equal(headings.length, 5);
    assert.equal((out.match(/data-collapsible="true"/g) || []).length, 5, out);
    assert.equal((out.match(/data-collapsed="false"/g) || []).length, 5, out);
    assert.equal((out.match(/data-collapsible=/g) || []).length, 5, out);
    assert.equal((out.match(/data-collapsed=/g) || []).length, 5, out);
  },

  'processHeadings: author collapse overrides are preserved and disabling collapse forces expanded': () => {
    const html = `<h2 data-collapsed="true">Collapsed</h2><h2 data-collapsible="false" data-collapsed="true">Locked Open</h2><div class="ch-title" data-collapsed=true>Legacy Collapsed</div><div class="section-title" data-collapsible="false" data-collapsed="true">Legacy Locked</div>`;
    const { html: out } = processHeadings(html);
    assert(out.includes('id="Collapsed" data-collapsible="true" data-collapsed="true"'), out);
    assert(out.includes('id="Locked-Open" data-collapsible="false" data-collapsed="false"'), out);
    assert(out.includes('id="Legacy-Collapsed" data-collapsible="true" data-collapsed="true"'), out);
    assert(out.includes('id="Legacy-Locked" data-collapsible="false" data-collapsed="false"'), out);
    assert.equal((out.match(/data-collapsible=/g) || []).length, 4, out);
    assert.equal((out.match(/data-collapsed=/g) || []).length, 4, out);
  },

  'processHeadings: invalid values and unrelated attributes preserve the collapse defaults': () => {
    const html = `<h2 data-collapsible="yes" data-collapsed='true'>Invalid Collapsible</h2><h3 data-collapsed="maybe" data-collapsible-example="false" title=' data-collapsed="true"'>Invalid Collapsed</h3>`;
    const { html: out } = processHeadings(html);
    assert(out.includes('id="Invalid-Collapsible" data-collapsible="true" data-collapsed="true"'), out);
    assert(out.includes('id="Invalid-Collapsed" data-collapsible="true" data-collapsed="false"'), out);
    assert(out.includes(`data-collapsible-example="false" title=' data-collapsed="true"'`), out);
  },

  'processHeadings: page title and headings outside the outline get no collapse attributes': () => {
    const html = `<h1>Page Title</h1><h2>Main</h2><div class="def-box"><h3>Inside Box</h3></div>`;
    const { html: out, headings } = processHeadings(html);
    assert.equal(headings.length, 1);
    assert(out.includes('<h1>Page Title</h1>'), out);
    assert(out.includes('<h3>Inside Box</h3>'), out);
    assert.equal((out.match(/data-collapsible=/g) || []).length, 1, out);
  },

  // ===== buildTocHtml =====

  'buildTocHtml: empty headings returns empty string': () => {
    const out = buildTocHtml([]);
    assert.equal(out, '');
  },

  'buildTocHtml: single heading': () => {
    const out = buildTocHtml([{ level: 2, text: 'Intro', id: 'Intro' }]);
    assert(out.includes('href="#Intro"'));
    assert(out.includes('>Intro<'));
  },

  'buildTocHtml: nested structure with proper ul nesting': () => {
    const headings = [
      { level: 2, text: 'Chapter 1', id: 'Chapter-1' },
      { level: 3, text: 'Section 1.1', id: 'Section-1-1' },
      { level: 3, text: 'Section 1.2', id: 'Section-1-2' },
      { level: 2, text: 'Chapter 2', id: 'Chapter-2' },
    ];
    const out = buildTocHtml(headings);
    assert(out.includes('href="#Chapter-1"'));
    assert(out.includes('href="#Section-1-1"'));
    assert(out.includes('href="#Chapter-2"'));
    assert(out.includes('<ul>'));
  },

  // ===== buildTocSidebar =====

  'buildTocSidebar: returns sidebar and toggle': () => {
    const headings = [{ level: 2, text: 'Intro', id: 'Intro' }];
    const { sidebar, toggle } = buildTocSidebar(headings);
    assert(sidebar.includes('toc-sidebar'));
    assert(sidebar.includes('href="#Intro"'));
    assert(toggle.includes('toc-toggle-btn'));
  },

  'buildTocSidebar: empty headings returns empty strings': () => {
    const { sidebar, toggle } = buildTocSidebar([]);
    assert.equal(sidebar, '');
    assert.equal(toggle, '');
  },

  'buildTocSidebar: sidebar has correct id/class attributes': () => {
    const { sidebar } = buildTocSidebar([{ level: 2, text: 'Test', id: 'Test' }]);
    assert(sidebar.includes('id="toc-sidebar"'));
    assert(sidebar.includes('class="toc-sidebar'));
    assert(sidebar.includes('toc-header'));
    assert(sidebar.includes('toc-content'));
    assert(sidebar.includes('id="toc-nav"'));
  },

  'buildTocSidebar: toggle is a button with SVG': () => {
    const { toggle } = buildTocSidebar([{ level: 2, text: 'Test', id: 'Test' }]);
    assert(toggle.includes('id="toc-toggle-btn"'));
    assert(toggle.includes('toc-toggle-btn'));
    assert(toggle.includes('<svg'));
  },

  // ===== round-trip: processHeadings + buildTocSidebar =====

  'round-trip: headings survive processHeadings then buildTocSidebar': () => {
    const html = `<h2>First</h2><h3>Sub</h3><h2>Second</h2>`;
    const { headings } = processHeadings(html);
    const { sidebar } = buildTocSidebar(headings);
    assert(sidebar.includes('href="#First"'));
    assert(sidebar.includes('href="#Sub"'));
    assert(sidebar.includes('href="#Second"'));
    assert.equal(headings.length, 3);
  },

  // ===== long heading truncation =====

  'processHeadings: very long heading truncated to 60 chars': () => {
    const longTitle = 'A'.repeat(100);
    const html = `<h2>${longTitle}</h2>`;
    const { headings } = processHeadings(html);
    assert(headings[0].id.length <= 60);
  },

  // ===== .ch-title edge cases =====

  'processHeadings: .ch-title with special characters': () => {
    const html = `<div class="ch-title">AI & ML: 深度学习 (2024)</div>`;
    const { headings } = processHeadings(html);
    assert.equal(headings.length, 1);
    assert.equal(headings[0].level, 2);
    // Colon and parens stripped by slugify, CJK preserved
    assert(headings[0].id.includes('AI'));
    assert(headings[0].id.includes('深度学习'));
  },

  'processHeadings: .ch-title inside .ch fade-in wrapper': () => {
    const html = `<div class="ch fade-in"><div class="ch-label">Chapter 1</div><div class="ch-title">The Title</div><div class="ch-date">2024</div></div>`;
    const { html: out, headings } = processHeadings(html);
    assert.equal(headings.length, 1);
    assert.equal(headings[0].text, 'The Title');
    assert.equal(headings[0].level, 2);
    assert(out.includes('id="The-Title"'));
  },

  // ===== deep heading nesting =====

  'buildTocHtml: deep nesting h2 > h3 > h4 > h5 > h6': () => {
    const headings = [
      { level: 2, text: 'H2', id: 'h2' },
      { level: 3, text: 'H3', id: 'h3' },
      { level: 4, text: 'H4', id: 'h4' },
      { level: 5, text: 'H5', id: 'h5' },
      { level: 6, text: 'H6', id: 'h6' },
    ];
    const out = buildTocHtml(headings);
    assert(out.includes('href="#h2"'));
    assert(out.includes('href="#h6"'));
    // Nested <ul> elements should balance
    const ulCount = out.split('<ul').length - 1;
    const closeUlCount = out.split('</ul>').length - 1;
    assert.equal(ulCount, closeUlCount, 'opening and closing <ul> should match');
    // Every parent should have a toggle button
    const toggleCount = (out.match(/class="toc-toggle"/g) || []).length;
    assert.equal(toggleCount, 4, '4 parent levels (h2-h5) should have toggle buttons');
    // Leaf node (h6) should have a dot, not a toggle
    const h6Idx = out.indexOf('>H6<');
    const beforeH6 = out.substring(Math.max(0, h6Idx - 100), h6Idx);
    assert(!beforeH6.includes('toc-toggle'), 'h6 leaf should not have a toggle');
    assert(beforeH6.includes('toc-dot'), 'h6 leaf should have a toc-dot');
  },

  'buildTocHtml: data-level attribute on each link': () => {
    const headings = [
      { level: 2, text: 'H2', id: 'h2' },
      { level: 3, text: 'H3', id: 'h3' },
      { level: 4, text: 'H4', id: 'h4' },
    ];
    const out = buildTocHtml(headings);
    assert(out.includes('data-level="2"'), 'h2 should have data-level=2');
    assert(out.includes('data-level="3"'), 'h3 should have data-level=3');
    assert(out.includes('data-level="4"'), 'h4 should have data-level=4');
  },

  // ===== mixed .ch-title and h2 =====

  'processHeadings: mixed chapter, section-title and headings preserve document order': () => {
    // Combined regex processes all heading types in document order
    const html = `<h2>Chapter H2</h2><div class="ch-title">Chapter Title</div><div class="section-title">Section Title</div><h3>Subsection</h3><h4>Detail</h4>`;
    const { headings, html: out } = processHeadings(html);
    assert.equal(headings.length, 5);
    assert.equal(headings[0].text, 'Chapter H2');
    assert.equal(headings[0].level, 2);
    assert.equal(headings[1].text, 'Chapter Title');
    assert.equal(headings[1].level, 2);
    assert.equal(headings[2].text, 'Section Title');
    assert.equal(headings[2].level, 3);
    assert.equal(headings[3].text, 'Subsection');
    assert.equal(headings[3].level, 3);
    assert.equal(headings[4].text, 'Detail');
    assert.equal(headings[4].level, 4);
    assert(out.includes('class="section-title"'));
    assert(out.includes('class="ch-section"'));
  },

  'processHeadings: chapter + section titles stay 2/3 when a sources box opens the page': () => {
    // Regression: the sources box's <h3> used to be read as "document's first heading",
    // shifting every h3 to level 2 and flattening the TOC against .ch-title.
    const html = `<div class="sources"><h3>参考来源</h3></div>` +
      `<div class="ch-title">章一</div><h3 class="section-title">节一</h3><h4>小节一</h4>`;
    const { headings, html: out } = processHeadings(html);
    assert.deepEqual(headings.map((h) => [h.text, h.level]), [
      ['章一', 2], ['节一', 3], ['小节一', 4],
    ]);
    // 标签仍要上移，否则检测器判 h1→h3 跳级；排版由 data-outline-from 锁回原层级
    assert(out.includes('<h2 class="section-title" data-outline-from="3"'), out);
  },

  'processHeadings: chapter titles plus h4 sections still land sections on level 3': () => {
    const html = `<div class="ch-title">章一</div><h4>节一</h4>`;
    const { headings } = processHeadings(html);
    assert.deepEqual(headings.map((h) => [h.text, h.level]), [['章一', 2], ['节一', 3]]);
  },

  'buildTocSidebar: sidebar contains closing aside tag': () => {
    const { sidebar } = buildTocSidebar([{ level: 2, text: 'Test', id: 'Test' }]);
    assert(sidebar.includes('</aside>'), 'sidebar should be properly closed');
  },

  'buildTocSidebar: category browser references shared tree instead of inlining it': () => {
    const taxonomy = createTaxonomyResolver({ version: 1, tags: {}, categories: {}, subcategories: {} });
    const posts = [{
      slug: 'demo',
      title: 'Demo',
      url: './demo.html',
      categoryPath: ['人工智能', '基础'],
      created_at: '2026-01-01'
    }];
    const { sidebar } = buildTocSidebar([], posts, posts[0], taxonomy);
    assert(!sidebar.includes('data-tree'), 'sidebar must not inline the category tree');
    assert(sidebar.includes('data-src="assets/data/category-tree.json'), sidebar);
    assert(sidebar.includes('data-initial-path='), sidebar);
    assert(sidebar.includes('<noscript>'), 'no-JS fallback link is required');
    // Current location is still resolved at build time, so the panel opens on the right level.
    assert(sidebar.includes('基础'), sidebar);
  },

  'buildTocSidebar: treeSrc option is propagated so the ?v= hash survives': () => {
    const taxonomy = createTaxonomyResolver({ version: 1, tags: {}, categories: {}, subcategories: {} });
    const posts = [{
      slug: 'demo',
      title: 'Demo',
      url: './demo.html',
      categoryPath: ['人工智能', '基础'],
      created_at: '2026-01-01'
    }];
    const { sidebar } = buildTocSidebar([], posts, posts[0], taxonomy, {
      treeSrc: 'assets/data/category-tree.json?v=abc1234567'
    });
    assert(sidebar.includes('data-src="assets/data/category-tree.json?v=abc1234567"'), sidebar);
    assert(!sidebar.includes('data-src="assets/data/category-tree.json"'), 'bare path must not be emitted when a versioned src is given');
  },

  'buildTocSidebar: data-initial-path comes from the current post alone': () => {
    const taxonomy = createTaxonomyResolver({ version: 1, tags: {}, categories: {}, subcategories: {} });
    const current = {
      slug: 'deep',
      title: 'Deep',
      url: './deep.html',
      categoryPath: ['AI', '图像压缩', '红外图像压缩'],
      created_at: '2026-01-01'
    };
    // Only the current post is passed: no site-wide tree is needed any more.
    const { sidebar } = buildTocSidebar([], [current], current, taxonomy);
    assert(sidebar.includes('data-initial-path='), sidebar);
    assert(sidebar.includes('图像压缩') && sidebar.includes('红外图像压缩'), 'initial path keeps the full category path: ' + sidebar);
    assert(sidebar.includes('data-src="assets/data/category-tree.json"'), sidebar);
  },

  'buildTocSidebar: posts without categories emit no category browser': () => {
    const taxonomy = createTaxonomyResolver({ version: 1, tags: {}, categories: {}, subcategories: {} });
    const posts = [{ slug: 'plain', title: 'Plain', url: './plain.html', created_at: '2026-01-01' }];
    const { sidebar } = buildTocSidebar([{ level: 2, text: 'Intro', id: 'Intro' }], posts, posts[0], taxonomy);
    assert(sidebar.includes('toc-sidebar'));
    assert(!sidebar.includes('category-browser'), 'uncategorised article gets no category nav');
  },

  'processHeadings: unclosed <div class="…" tag does not hang': () => {
    const html = `<div class="info-box"><div class="stats"`;
    const { headings } = processHeadings(html);
    assert(Array.isArray(headings), 'processHeadings must return instead of looping');
  },

  'buildCategoryTree: folder slugs come from the taxonomy registry': () => {
    const { buildCategoryTree } = require('../lib/toc');
    const taxonomy = createTaxonomyResolver({ version: 1, tags: {}, categories: {}, subcategories: {} });
    const posts = [{
      slug: 'demo',
      title: 'Demo',
      url: './demo.html',
      categoryPath: ['人工智能', '基础'],
      created_at: '2026-01-01'
    }];
    const tree = buildCategoryTree(posts, null, taxonomy);
    const top = tree.find((n) => n.text === '人工智能');
    assert.ok(top, 'top-level folder missing');
    assert.equal(top.slug, 'ren-gong-zhi-neng');
    const child = (top.children || []).find((n) => n.text === '基础');
    assert.ok(child, 'child folder missing');
    assert.equal(child.slug, 'fundamentals');
  },

  // ===== tree structure =====

  'buildTocTree: h2 with h3 children': () => {
    const { buildTocTree } = require('../lib/toc');
    const headings = [
      { level: 2, text: 'A', id: 'a' },
      { level: 3, text: 'B', id: 'b' },
      { level: 3, text: 'C', id: 'c' },
      { level: 2, text: 'D', id: 'd' },
    ];
    const tree = buildTocTree(headings);
    assert.equal(tree.length, 2); // two top-level nodes
    assert.equal(tree[0].text, 'A');
    assert.equal(tree[0].children.length, 2); // B, C
    assert.equal(tree[0].children[0].text, 'B');
    assert.equal(tree[1].text, 'D');
    assert.equal(tree[1].children.length, 0);
  },

  'buildTocTree: skipped level (h2 → h4) still nests under h2': () => {
    const { buildTocTree } = require('../lib/toc');
    const headings = [
      { level: 2, text: 'A', id: 'a' },
      { level: 4, text: 'B', id: 'b' },
    ];
    const tree = buildTocTree(headings);
    assert.equal(tree.length, 1);
    assert.equal(tree[0].children.length, 1);
    assert.equal(tree[0].children[0].text, 'B');
    assert.equal(tree[0].children[0].level, 4);
  },

  'buildTocHtml: parent items have toc-parent class and toggle': () => {
    const headings = [
      { level: 2, text: 'Parent', id: 'p' },
      { level: 3, text: 'Child', id: 'c' },
    ];
    const out = buildTocHtml(headings);
    assert(out.includes('class="toc-parent"'), 'parent li should have toc-parent class');
    assert(out.includes('class="toc-toggle"'), 'parent should have toggle button');
    assert(out.includes('toc-children'), 'parent should have children ul');
  },
};

module.exports = { tests, name: 'toc' };