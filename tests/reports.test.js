/**
 * Reports — link-only pages under src/reports/<slug>/index.html.
 *
 * Asserts both halves of the contract:
 *   (a) the report is built to reports/<slug>/index.html and goes through the
 *       full article pipeline (hero, TOC, MathJax, mermaid);
 *   (b) it appears in no listing: home page, posts index, feed.xml, search
 *       index, post index, post-graph data, sitemap.
 */

const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { buildReports } = require('../lib/reports');

const REPORT_SLUG = '2026-12-09-cyberverse-dpo-duplex';

function makeBase(root) {
  const templates = path.join(root, 'templates');
  const publicDir = path.join(root, 'public');
  fs.mkdirSync(templates, { recursive: true });
  fs.mkdirSync(publicDir, { recursive: true });
  fs.writeFileSync(path.join(templates, '_base.html'),
    '<!DOCTYPE html><html><head><meta charset="utf-8"><base href="/"><title>{{title}}</title></head>\n<body><!-- INJECT header --><!-- INJECT content --><!-- INJECT toc_sidebar --><!-- INJECT toc_toggle --><!-- INJECT audio --></body></html>');
  fs.writeFileSync(path.join(templates, '_header.html'), '<header></header>');
  fs.writeFileSync(path.join(templates, '_footer.html'), '<footer></footer>');
  return { templates, publicDir };
}

/** One report page with arbitrary body + frontmatter; returns build helpers. */
function buildOneReport(body, fmExtra = '') {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'reports-mech-'));
  const { templates, publicDir } = makeBase(root);
  const reportDir = path.join(root, 'src', 'reports', 'mech-report');
  fs.mkdirSync(reportDir, { recursive: true });
  fs.writeFileSync(path.join(reportDir, 'index.html'),
    '---\ntitle: "机制检测报告"\ndate: 2026-12-09\n' + fmExtra + '---\n' + body + '\n');
  const paths = { root, src: path.join(root, 'src'), pages: path.join(root, 'src', 'pages'), templates, public: publicDir };
  const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
  const stats = buildReports(paths, [], buildContext, {});
  return {
    stats,
    read() {
      return fs.readFileSync(path.join(publicDir, 'reports', 'mech-report', 'index.html'), 'utf8');
    },
    clean() { fs.rmSync(root, { recursive: true, force: true }); },
  };
}

function buildSiteFixture() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'reports-test-'));
  const templates = path.join(root, 'templates');
  const publicDir = path.join(root, 'public');
  fs.mkdirSync(templates, { recursive: true });
  fs.mkdirSync(publicDir, { recursive: true });
  fs.writeFileSync(path.join(templates, '_base.html'),
    '<!DOCTYPE html><html><head><meta charset="utf-8"><base href="/"><title>{{title}}</title></head>\n<body><!-- INJECT header --><!-- INJECT content --><!-- INJECT toc_sidebar --><!-- INJECT toc_toggle --><!-- INJECT audio --></body></html>');
  fs.writeFileSync(path.join(templates, '_header.html'), '<header></header>');
  fs.writeFileSync(path.join(templates, '_footer.html'), '<footer></footer>');

  const reportDir = path.join(root, 'src', 'reports', REPORT_SLUG);
  fs.mkdirSync(reportDir, { recursive: true });
  fs.writeFileSync(path.join(reportDir, 'index.html'),
    '---\n' +
    'title: "CyberVerse DPO：判别反馈与双工修图的对齐报告"\n' +
    'description: "robot report fixture"\n' +
    'date: 2026-12-09\n' +
    'toc: true\n' +
    'mathjax: true\n' +
    '---\n' +
    '<div class="ch"><h2 class="ch-title">方法</h2><p>偏好损失 $L(\\theta)$ 见下。</p>' +
    '$$\\mathcal{L}(\\theta) = \\beta \\log \\pi$$' +
    '<div class="mermaid">graph TD\nA --> B</div>' +
    '<h2 id="sec-2">第二段</h2><p>结论。</p></div>\n');
  // _template and dot-dirs must never be built.
  fs.mkdirSync(path.join(root, 'src', 'reports', '_template'), { recursive: true });
  fs.writeFileSync(path.join(root, 'src', 'reports', '_template', 'index.html'), '---\ntitle: x\n---\n<p>t</p>');

  // A home page + a posts index, so the no-listing assertions run against
  // real generator output instead of hand-written strings.
  const pagesDir = path.join(root, 'src', 'pages');
  fs.mkdirSync(pagesDir, { recursive: true });
  fs.writeFileSync(path.join(pagesDir, 'index.md'),
    '---\ntitle: "Home"\nhero_title: "Home"\n---\n<p>home body</p>');
  fs.writeFileSync(path.join(pagesDir, 'about.html'), '<p>about</p>');
  fs.writeFileSync(path.join(pagesDir, '2026-01-01-regular.html'),
    '---\ntitle: "普通文章"\ncreated_at: "2026-01-01"\n---\n<p>body</p>');

  return { root, templates, publicDir };
}

const tests = {
  'reports: builds report page with full article pipeline, skips _template'() {
    const { root, templates, publicDir } = buildSiteFixture();
    try {
      const paths = { root, src: path.join(root, 'src'), pages: path.join(root, 'src', 'pages'), templates, public: publicDir };
      const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
      const allPosts = [];
      const stats = buildReports(paths, allPosts, buildContext, {});
      assert.equal(stats.built, 1, JSON.stringify(stats));

      const page = fs.readFileSync(path.join(publicDir, 'reports', REPORT_SLUG, 'index.html'), 'utf8');
      // Full article pipeline applied:
      assert(page.includes('<base href="/">'), 'base template applied');
      assert(page.includes('CyberVerse DPO'), 'frontmatter title used');
      assert(page.includes('class="hero"'), 'hero rendered from frontmatter');
      assert(page.includes('<h2 class="ch-title" id="方法"'), 'heading anchors processed');
      assert(page.includes('<aside id="toc-sidebar"'), 'TOC sidebar built');
      assert(page.includes('window.MathJax'), 'mathjax: true + math markup → MathJax injected');
      assert(page.includes('<pre class="mermaid"'), 'mermaid div processed');
      assert(!page.includes('meta-tag" data-cat='), 'no taxonomy links for uncategorized report');
      assert(!fs.existsSync(path.join(publicDir, 'reports', '_template', 'index.html')), '_template skipped');

      // Directory index at /reports/ — same page template, link-only.
      const indexFile = path.join(publicDir, 'reports', 'index.html');
      assert(fs.existsSync(indexFile), 'reports index built');
      const index = fs.readFileSync(indexFile, 'utf8');
      assert(index.includes('<base href="/">'), 'index uses the page template');
      assert(index.includes('临时报告归档'), 'index intro line present');
      assert(index.includes(`href="reports/${REPORT_SLUG}/"`), 'index links to the report slug');
      assert(index.includes('CyberVerse DPO'), 'index shows the report title');
      assert(index.includes('<time>2026-12-09</time>'), 'index shows the report date');
      assert(index.includes('robot report fixture'), 'index shows the report description');
      assert(!index.includes('id="toc-sidebar"'), 'index has no TOC sidebar (toc: false)');
    } finally { fs.rmSync(root, { recursive: true, force: true }); }
  },

  'reports: auto-number figures and tables from placeholders'() {
    const { read, clean } = buildOneReport(
      '<div class="photo" id="fig-b"><div class="cap">{{fig:b}} B 图</div></div>' +
      '<p>先引用 {{fig:a}}，再看 {{tab:t}}。</p>' +
      '<div class="photo" id="fig-a"><div class="cap">{{fig:a}} A 图</div></div>' +
      '<div class="table-wrap" id="tab-t"><table><thead><tr><th>{{tab:t}} 表头</th></tr></thead><tbody><tr><td>x</td></tr></tbody></table></div>'
    );
    try {
      const html = read();
      assert(html.includes('<div class="cap">图 1 B 图</div>'));
      assert(html.includes('<div class="cap">图 2 A 图</div>'));
      assert(html.includes('<p>先引用 图 2，再看 表 1。</p>'));
      assert(html.includes('<th>表 1 表头</th>'));
    } finally { clean(); }
  },

  'reports: never listed anywhere — home, posts, feed, search, post index, graph, sitemap'() {
    const { root, templates, publicDir } = buildSiteFixture();
    try {
      const paths = { root, src: path.join(root, 'src'), pages: path.join(root, 'src', 'pages'), templates, public: publicDir };
      const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
      const { buildArticles, buildPostsPage, buildSearch, buildIndex, buildRss } = require('../lib/generator');
      const allPosts = [{
        sourcePath: 'src/pages/2026-01-01-regular.html',
        slug: '2026-01-01-regular',
        title: '普通文章',
        description: '',
        tags: [], categoryPath: ['AI'], categoryPaths: [['AI']], categories: ['AI'],
        created_at: '2026-01-01', updated_at: '2026-01-01', url: './2026-01-01-regular.html',
      }];
      buildArticles(paths, allPosts, buildContext, 5, {});
      buildPostsPage(paths, allPosts, buildContext);
      buildSearch(paths, allPosts, buildContext);
      buildIndex(paths, allPosts, buildContext);
      buildRss(paths, allPosts, buildContext);

      const reportTitle = 'CyberVerse DPO：判别反馈与双工修图的对齐报告';
      const reportPath = `reports/${REPORT_SLUG}`;
      const needles = [reportTitle, reportPath];
      const surfaces = {
        'public/index.html (home)': path.join(publicDir, 'index.html'),
        'public/posts/index.html': path.join(publicDir, 'posts', 'index.html'),
        'public/feed.xml': path.join(publicDir, 'feed.xml'),
        'public/search-index.json': path.join(publicDir, 'search-index.json'),
        'public/post-index.json': path.join(publicDir, 'post-index.json'),
      };
      for (const [name, file] of Object.entries(surfaces)) {
        assert.ok(fs.existsSync(file), `${name} missing`);
        const text = fs.readFileSync(file, 'utf8');
        for (const needle of needles) {
          assert(!text.includes(needle), `${name} contains report reference: ${needle}`);
        }
        // The new /reports/ index must not leak into any listing either:
        // zero references to reports/ anywhere on these surfaces.
        assert(!text.includes('reports/'), `${name} contains a reports/ reference`);
      }
      // Post-graph index (written by build.js, not the fixture generators):
      // cover it whenever it exists.
      const postGraphFile = path.join(publicDir, 'post-graph-index.json');
      if (fs.existsSync(postGraphFile)) {
        assert(!fs.readFileSync(postGraphFile, 'utf8').includes('reports/'), 'post-graph-index.json contains a reports/ reference');
      }
      // Whole public tree: nothing else (taxonomy pages, post-graph data,
      // sitemap if present) may reference the report either.
      const walkFiles = (dir, out = []) => {
        for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
          const full = path.join(dir, e.name);
          if (e.isDirectory()) walkFiles(full, out);
          else out.push(full);
        }
        return out;
      };
      const offenders = [];
      for (const file of walkFiles(publicDir)) {
        if (file.includes(path.join('reports', REPORT_SLUG))) continue;
        // reports/index.html is the one allowed referencing surface.
        if (file === path.join(publicDir, 'reports', 'index.html')) continue;
        const text = fs.readFileSync(file, 'utf8');
        for (const needle of needles) {
          if (text.includes(needle)) offenders.push(path.relative(publicDir, file) + ' → ' + needle);
        }
      }
      assert.deepEqual(offenders, [], offenders.slice(0, 5).join('\n'));
    } finally { fs.rmSync(root, { recursive: true, force: true }); }
  },

  'reports index: lists every report newest-first; empty case says 暂无报告'() {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'reports-index-'));
    try {
      const { templates, publicDir } = makeBase(root);
      const mk = (slug, title, date, description) => {
        const dir = path.join(root, 'src', 'reports', slug);
        fs.mkdirSync(dir, { recursive: true });
        fs.writeFileSync(path.join(dir, 'index.html'),
          `---\ntitle: "${title}"\ndescription: "${description}"\ndate: ${date}\n---\n<p>body</p>`);
      };
      mk('2026-01-01-old', '旧报告', '2026-01-01', 'old desc');
      mk('2026-02-02-new', '新报告', '2026-02-02', 'new desc');
      const paths = { root, src: path.join(root, 'src'), pages: path.join(root, 'src', 'pages'), templates, public: publicDir };
      const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
      const stats = buildReports(paths, [], buildContext, {});
      assert.equal(stats.indexed, 2, JSON.stringify(stats));
      const index = fs.readFileSync(path.join(publicDir, 'reports', 'index.html'), 'utf8');
      for (const needle of ['href="reports/2026-01-01-old/"', 'href="reports/2026-02-02-new/"', '旧报告', '新报告', '<time>2026-01-01</time>', '<time>2026-02-02</time>', 'old desc', 'new desc']) {
        assert(index.includes(needle), `index missing: ${needle}`);
      }
      assert(index.indexOf('reports/2026-02-02-new/') < index.indexOf('reports/2026-01-01-old/'), 'newest report first');
    } finally { fs.rmSync(root, { recursive: true, force: true }); }

    const empty = fs.mkdtempSync(path.join(os.tmpdir(), 'reports-index-empty-'));
    try {
      const { templates, publicDir } = makeBase(empty);
      fs.mkdirSync(path.join(empty, 'src', 'reports'), { recursive: true });
      const paths = { root: empty, src: path.join(empty, 'src'), pages: path.join(empty, 'src', 'pages'), templates, public: publicDir };
      const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
      const stats = buildReports(paths, [], buildContext, {});
      assert.equal(stats.indexed, 0, JSON.stringify(stats));
      const index = fs.readFileSync(path.join(publicDir, 'reports', 'index.html'), 'utf8');
      assert(index.includes('暂无报告'), 'empty index says 暂无报告');
      assert(!index.includes('report-list'), 'empty index has no report list');
    } finally { fs.rmSync(empty, { recursive: true, force: true }); }
  },

  // Pages already load optional mechanisms on demand (config.json shortcode_deps
  // + mathjax gating). Reports reuse that same pipeline, so a page without the
  // markers must ship zero mechanism references — this is the contract that
  // keeps 200KB reports from dragging mermaid/three/MathJax onto every reader.
  'reports: plain page loads zero mechanisms (no mermaid/three/mathjax/drawio/plots/json-canvas)'() {
    const b = buildOneReport('<div class="ch"><p>只有文字和一张普通图片。</p></div>');
    try {
      assert.equal(b.stats.built, 1, JSON.stringify(b.stats));
      const page = b.read();
      for (const banned of ['mermaid.min.js', 'mermaid-init.js', 'viewer-static.min.js', 'drawio-init.js', 'three-demo-loader.js', 'functionplot-runtime.js', 'jsxgraph-runtime.js', 'window.MathJax', 'tex-svg.js', 'jsoncanvas-runtime.js']) {
        assert(!page.includes(banned), `plain report must not reference ${banned}`);
      }
    } finally { b.clean(); }
  },

  'reports: mathjax page gets the vendored tex-svg from local assets'() {
    const b = buildOneReport('<p>公式 $$E=mc^2$$ 成立</p>', 'mathjax: true\n');
    try {
      const page = b.read();
      assert(page.includes('assets/js/mathjax/tex-svg.js'), 'MathJax entry loads from the vendored local copy');
      assert(!page.includes('cdn.jsdelivr.net/npm/mathjax'), 'MathJax must not come from the CDN (offline build must still typeset)');
      assert(page.includes('loader: {paths: {mathjax'), 'loader.paths.mathjax pinned to the local directory');
    } finally { b.clean(); }
  },

  'reports: mermaid page gets mermaid assets from the shared registry'() {
    const b = buildOneReport('<div class="mermaid">graph TD\nA --> B</div>');
    try {
      const page = b.read();
      assert(page.includes('assets/js/mermaid.min.js'), 'mermaid library injected from local assets');
      assert(!page.includes('cdn.jsdelivr.net/npm/mermaid'), 'mermaid must not come from the CDN (a blocked CDN once blanked the page)');
      assert(page.includes('mermaid-init.js'), 'mermaid runtime injected');
    } finally { b.clean(); }
  },

  // Regression (2026-12-10 blank-page bug): .fade-in content must not depend
  // on JS to become visible. The hidden state is gated behind .js-reveal,
  // which only the inline bootstrap in _base.html adds.
  'fade-in: hidden state gated behind .js-reveal, bootstrap runs before the stylesheet'() {
    const css = fs.readFileSync(path.join(__dirname, '..', 'assets/css/modules/layout.css'), 'utf8');
    assert(/\.js-reveal \.fade-in \{[^}]*opacity:\s*0/.test(css), 'hidden state scoped to .js-reveal');
    assert(!/^\.fade-in\s*\{/m.test(css), 'no bare .fade-in rule hiding content without JS');
    assert(fs.existsSync(path.join(__dirname, '..', 'assets/js/mermaid.min.js')), 'vendored local mermaid.min.js exists');
    const base = fs.readFileSync(path.join(__dirname, '..', 'src/templates/_base.html'), 'utf8');
    const markAt = base.indexOf("classList.add('js-reveal')");
    assert(markAt >= 0, '_base.html adds js-reveal');
    assert(markAt < base.indexOf('assets/css/hugo-theme.css'), 'js-reveal bootstrap runs before the stylesheet link');
  },

  'reports: mathjax only with both flag and markup'() {
    const withBoth = buildOneReport('<p>公式 $$E=mc^2$$ 成立</p>', 'mathjax: true\n');
    try {
      assert(withBoth.read().includes('window.MathJax'), 'flag + markup → MathJax');
    } finally { withBoth.clean(); }
    const markupOnly = buildOneReport('<p>公式 $$E=mc^2$$ 成立</p>');
    try {
      assert(!markupOnly.read().includes('window.MathJax'), 'markup without flag → no MathJax');
    } finally { markupOnly.clean(); }
  },

  'reports: drawio marker injects the vendored viewer from the shared registry'() {
    const b = buildOneReport('<div data-drawio="reports/x/arch.svg"></div>');
    try {
      const page = b.read();
      assert(page.includes('assets/js/drawio-viewer/viewer-static.min.js'), 'vendored draw.io viewer injected from local assets');
      assert(!page.includes('viewer.diagrams.net'), 'draw.io viewer must not come from the CDN (a blocked CDN once blanked the page)');
      assert(page.includes('drawio-init.js'), 'draw.io fallback runtime injected');
    } finally { b.clean(); }
  },

  'reports: json-canvas marker injects the runtime; prerender injects static noscript inside the container'() {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'reports-canvas-'));
    try {
      const { templates, publicDir } = makeBase(root);
      const reportDir = path.join(root, 'src', 'reports', 'canvas-report');
      fs.mkdirSync(path.join(reportDir, 'assets'), { recursive: true });
      fs.writeFileSync(path.join(reportDir, 'assets', 'board.canvas'), JSON.stringify({
        nodes: [
          { id: 'g1', type: 'group', x: 20, y: 20, width: 300, height: 200, text: '流程' },
          { id: 't1', type: 'text', x: 40, y: 60, width: 120, height: 120, text: '# 甲' },
          { id: 't2', type: 'text', x: 180, y: 60, width: 120, height: 120, text: '乙' },
        ],
        edges: [{ id: 'e1', fromNode: 't1', toNode: 't2', fromSide: 'right', toSide: 'left', label: '→' }],
      }));
      fs.writeFileSync(path.join(reportDir, 'index.html'),
        '---\ntitle: "画布报告"\ndate: 2026-12-09\n---\n<div data-json-canvas="reports/canvas-report/assets/board.canvas"></div>');
      const paths = { root, src: path.join(root, 'src'), pages: path.join(root, 'src', 'pages'), templates, public: publicDir };
      const buildContext = (page = {}) => ({ base_url: '/', title: 't', description: 'd', ...page });
      const stats = buildReports(paths, [], buildContext, {});
      assert.equal(stats.canvases, 1, JSON.stringify(stats));
      const page = fs.readFileSync(path.join(publicDir, 'reports', 'canvas-report', 'index.html'), 'utf8');
      assert(page.includes('jsoncanvas-runtime.js'), 'json-canvas runtime injected from the shared registry');
            const cStart = page.indexOf('data-json-canvas="reports/canvas-report/assets/board.canvas"');
      const seg = page.slice(cStart, cStart + 6000);
      const staticAt = seg.indexOf('json-canvas-static');
      const noscriptAt = seg.indexOf('<noscript>');
      assert(staticAt >= 0 && noscriptAt >= 0 && staticAt < noscriptAt, 'static layer is OUTSIDE noscript (visible with JS too)');
      assert(seg.includes('分组：流程'), 'readable outline in noscript');
    } finally { fs.rmSync(root, { recursive: true, force: true }); }
  },

  'json-canvas renderer: nodes, edges, colors, outline'() {
    const { renderCanvas, canvasToOutline } = require('../lib/canvas/jsoncanvas');
    const svg = renderCanvas({
      nodes: [
        { id: 'g1', type: 'group', x: 0, y: 0, width: 300, height: 200, text: 'G' },
        { id: 't1', type: 'text', x: 10, y: 30, width: 100, height: 80, color: '1', text: '甲' },
        { id: 'l1', type: 'link', x: 150, y: 30, width: 120, height: 60, url: 'https://example.com/a' },
      ],
      edges: [{ id: 'e1', fromNode: 't1', toNode: 'l1', fromSide: 'right', toSide: 'left', label: '走向' }],
    }, {});
    assert(svg.includes('<svg'), 'renders svg');
    assert(svg.includes('甲') && svg.includes('https://example.com/a'), 'text + link nodes rendered');
    assert(svg.includes('marker-end'), 'edge with arrowhead');
    assert(svg.includes('走向'), 'edge label');
    const outline = canvasToOutline({
      nodes: [{ id: 't1', type: 'text', x: 0, y: 0, width: 10, height: 10, text: 'hello world' }],
      edges: [],
    });
    assert(outline.includes('hello world'), 'outline carries node text');
  },

  // Layer rule: the static pre-render is the visible layer. The runtime must
  // never replace a container that already has one — only enhance it. Live
  // render is reserved for containers without a static layer.
  'reports: runtime never replaces a pre-rendered container (vm behavioral test)'() {
    const vm = require('vm');
    const srcText = fs.readFileSync(path.join(__dirname, '..', 'assets/js/jsoncanvas-runtime.js'), 'utf8');

    function fakeSvg() {
      return {
        viewBox: { baseVal: { x: 0, y: 0, width: 600, height: 300 } },
        style: {},
        querySelectorAll: () => [],
        addEventListener: () => {},
        setAttribute: () => {},
        getBoundingClientRect: () => ({ width: 600, height: 300 }),
      };
    }
    function fakeEl(hasStatic) {
      const svg = fakeSvg();
      return {
        dataset: { jsonCanvas: 'reports/x/board.canvas' },
        classList: { added: [], add(c) { this.added.push(c); } },
        htmlWrites: 0,
        innerHTMLValue: hasStatic ? '<div class="json-canvas-static"><svg>STATIC</svg></div>' : '',
        get innerHTML() { return this.innerHTMLValue; },
        set innerHTML(v) { this.htmlWrites++; this.innerHTMLValue = v; },
        querySelector(sel) {
          if (sel === '.json-canvas-static') return hasStatic ? { tagName: 'DIV' } : null;
          if (sel === '.json-canvas-static svg') return hasStatic ? svg : null;
          return null;
        },
        replaceChildren(...kids) { this.htmlWrites++; this.kids = kids; },
      };
    }
    const staticEl = fakeEl(true);
    const plainEl = fakeEl(false);
    const fetched = [];
    const sandbox = {
      console,
      window: { open: () => {} },
      document: {
        baseURI: 'http://localhost/',
        querySelectorAll: (sel) => (sel === '[data-json-canvas]' ? [staticEl, plainEl] : []),
        createElement: () => ({ append: () => {}, style: {}, setAttribute: () => {} }),
        createTextNode: (t) => ({ text: t }),
      },
      fetch: (url) => { fetched.push(url); return Promise.resolve({ ok: true, json: async () => ({ nodes: [], edges: [] }) }); },
      URL,
    };
    sandbox.window.document = sandbox.document;
    const run = vm.runInNewContext(srcText, sandbox, { timeout: 5000 });
    return Promise.resolve(run).then(() => new Promise(r => setImmediate(r))).then(() => {
      assert.equal(staticEl.htmlWrites, 0, 'pre-rendered container innerHTML must be untouched');
      assert(staticEl.innerHTML.includes('STATIC'), 'static svg preserved verbatim');
      assert.equal(fetched.length, 1, 'fetch happens only for the unprerendered container');
      assert(plainEl.htmlWrites >= 1 && plainEl.innerHTML.includes('json-canvas-static'), 'unprerendered container gets the live render');
    });
  },

  'json-canvas renderer: text wraps by width, truncates with ellipsis, keeps full text in <title>'() {
    const { renderCanvas } = require('../lib/canvas/jsoncanvas');
    const longText = '很长的说明文字。'.repeat(20);
    const svg = renderCanvas({
      nodes: [{ id: 't1', type: 'text', x: 0, y: 0, width: 140, height: 80, text: longText }],
      edges: [],
    }, {});
    assert(svg.includes('<title>' + '很长的说明文字。'.repeat(20) + '</title>'), 'full text in <title>');
    assert(svg.includes('…'), 'ellipsis when truncated');
    assert(svg.includes('font-size:11px'), 'font shrank to the 11px floor');
    assert(svg.includes('x="8"'), '8px padding inside the border');
    const foLines = (svg.match(/<br>/g) || []).length + 1;
    assert(foLines <= 5, 'line count bound by height: ' + foLines);
  },

  // SVG baseline: the image pipeline must neither convert SVGs to WebP nor
  // drop srcset claims onto them. IMAGE_EXT deliberately excludes svg.
  'media pipeline: svg passes through untouched'() {
    const { IMAGE_EXT, DIMENSION_EXT, plannedVariantWidths } = require('../lib/media-images');
    assert(!IMAGE_EXT.test('media/images/x/arch.drawio.svg'), 'IMAGE_EXT excludes svg → no WebP conversion, no variants');
    assert(DIMENSION_EXT.test('media/images/x/arch.drawio.svg'), 'svg dims are still measured for width/height');
    assert.deepEqual(plannedVariantWidths({ width: 3000, height: 1000 }), [960, 1600]);
    assert(!IMAGE_EXT.test('a.w960.webp') === false, 'sanity: raster variants still recognized');
    const { convertMediaImagesToWebP } = { convertMediaImagesToWebP: null };
    const src = require('fs').readFileSync(path.join(__dirname, '..', 'build.js'), 'utf8');
    assert(src.includes("CONVERTIBLE = /\\.(png|jpe?g|pdf|gif)$/i"), 'build.js CONVERTIBLE regex leaves svg alone');
  },
};

module.exports = { tests, name: 'reports' };
