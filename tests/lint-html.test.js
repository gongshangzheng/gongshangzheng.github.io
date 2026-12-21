/**
 * lint-html unit tests
 * Run with: node tests/run.js
 */

const assert = require('assert');
const fs = require('fs');
const path = require('path');

// Import the linter functions by extracting them from lint-html.js
// We'll use child_process for the CLI entry point, but test the core logic inline.

const LINT_HTML = path.join(__dirname, '..', 'lib', 'lint-html.js');
const { collectPageStats, expandPatterns } = require(LINT_HTML);

// ── Helper: run linter as CLI and capture output ──
function runLint(filePathOrArgs) {
  const { execSync } = require('child_process');
  const cmdArgs = Array.isArray(filePathOrArgs)
    ? filePathOrArgs.map((a) => `"${a}"`).join(' ')
    : `"${filePathOrArgs}"`;
  try {
    const out = execSync(`node "${LINT_HTML}" ${cmdArgs}`, { encoding: 'utf8', timeout: 10000 });
    return { exitCode: 0, output: out };
  } catch (err) {
    return { exitCode: err.status || 1, output: err.stdout || '', stderr: err.stderr || '' };
  }
}

// ── Helper: create a temp HTML file ──
const tmpDir = path.join(__dirname, '__tmp_lint_test__');
function writeTmp(name, content) {
  if (!fs.existsSync(tmpDir)) fs.mkdirSync(tmpDir, { recursive: true });
  const p = path.join(tmpDir, name);
  fs.writeFileSync(p, content);
  return p;
}
function cleanTmp() {
  if (fs.existsSync(tmpDir)) fs.rmSync(tmpDir, { recursive: true });
}

const tests = {

  // ===== Depth Tracking =====

  'depth check: well-formed file passes': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-title">Hello</div>
  <div class="def-box">
    <p>Content</p>
  </div>
</div>
</div>`;
    const f = writeTmp('ok.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Should pass with exit 0');
    assert(!result.output.includes('NEGATIVE'), 'Should have no negative depth');
    cleanTmp();
  },

  'depth check: extra closing div detected': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-title">Hello</div>
</div>
</div>
</div>`;
    const f = writeTmp('extra_close.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Should fail with non-zero exit');
    assert(result.output.includes('NEGATIVE') || result.output.includes('Extra'), 'Should report depth error');
    cleanTmp();
  },

  'depth check: unclosed div detected': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="def-box">
    <p>Content</p>
</div>
</div>`;
    const f = writeTmp('unclosed.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Should fail');
    assert(result.output.includes('Unclosed') || result.output.includes('Final depth'), 'Should report unclosed div');
    cleanTmp();
  },

  // ===== Frontmatter =====

  'frontmatter: malformed YAML is detected': () => {
    const html = `---
title Test without colon
updated_at: 2026-06-06T00:00:00
---
<div class="wrap"></div>`;
    const f = writeTmp('bad_yaml.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Malformed YAML should fail');
    assert(result.output.includes('Malformed YAML frontmatter line'), 'Should report malformed YAML line');
    cleanTmp();
  },

  'frontmatter: missing closing delimiter is detected': () => {
    const html = `---
title: Missing close
<div class="wrap"></div>`;
    const f = writeTmp('missing_yaml_close.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Missing closing frontmatter delimiter should fail');
    assert(result.output.includes('has no closing'), 'Should report missing closing delimiter');
    cleanTmp();
  },

  // ===== Custom Shortcodes =====

  'shortcodes: paired shortcode nesting passes': () => {
    const html = `---
title: Test
---
<div class="wrap">
{{< details summary="hello" >}}
<div class="def-box"><p>x</p></div>
{{< /details >}}
</div>`;
    const f = writeTmp('paired_shortcode.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Paired shortcode should pass');
    cleanTmp();
  },

  'shortcodes: mismatched close is detected': () => {
    const html = `---
title: Test
---
<div class="wrap">
{{< details summary="hello" >}}
<div class="def-box"><p>x</p></div>
{{< /mermaid >}}
</div>`;
    const f = writeTmp('bad_shortcode_close.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Mismatched shortcode close should fail');
    assert(result.output.includes('Shortcode close mismatch'), 'Should report shortcode mismatch');
    cleanTmp();
  },

  'shortcodes: self-closing shortcode passes': () => {
    const html = `---
title: Test
---
<div class="wrap">
{{< docpage "pdf/dsp/第七讲2.pdf" page=8 title="第一页" >}}
</div>`;
    const f = writeTmp('self_closing_shortcode.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Self-closing shortcode should pass');
    cleanTmp();
  },

  // ===== Single-line Containers =====

  'single-line containers: ch-label/ch-title/ch-subtitle do not affect depth': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-label">Part 0</div>
  <div class="ch-title">Title Here</div>
  <div class="ch-subtitle">Subtitle</div>
  <p>Content</p>
</div>
</div>`;
    const f = writeTmp('single_line.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Single-line divs should not affect depth');
    cleanTmp();
  },

  // ===== Real-world Pattern =====

  'real pattern: def-box + callout + example-box nesting': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-label">Part 0</div>
  <div class="ch-title">Definition</div>
  <div class="def-box">
    <h3>Definition</h3>
    <p>A FIR filter has finite impulse response.</p>
  </div>
  <div class="callout">This is a note.</div>
  <div class="example-box">
    <h3>Example</h3>
    <p>Solve this.</p>
    <div class="callout">Key point inside example.</div>
  </div>
</div>
</div>`;
    const f = writeTmp('nesting.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Should handle nested containers correctly');
    cleanTmp();
  },

  'real pattern: block leak from missing open tag': () => {
    const html = `---
title: Test
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-title">Leak Test</div>
    <h3>Orphan heading</h3>
    <p>This h3 has no parent def-box.</p>
  </div>
  <div class="def-box">
    <h3>Normal</h3>
  </div>
</div>
</div>`;
    const f = writeTmp('leak.html', html);
    const result = runLint(f);
    // The orphan content doesn't cause a depth error per se,
    // but the structure is semantically wrong.
    // The linter should at least not crash.
    assert.ok(result.output !== undefined, 'Should not crash on malformed HTML');
    cleanTmp();
  },

  // ===== Academic Survey & SVG Parity =====

  'academic survey: passes without fixed image quota': () => {
    const html = `---
title: "数字人总报告"
description: "AI 论文综述"
aliases: ["categories/AI/test"]
tags: [数字人, 论文综述]
---
<div class="ch fade-in"><p>Survey content.</p></div>`;
    const f = writeTmp('survey_without_images.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'AI survey without 3 images should pass without quota error');
    cleanTmp();
  },

  'svg parity: .svg img and inline svg pass and count toward stats': () => {
    const html = `---
title: "SVG Test"
aliases: ["categories/AI/test"]
tags: [svg]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="media/images/a/arch.svg" alt="arch" loading="lazy">
    <div class="cap">架构图</div>
  </div>
  <svg viewBox="0 0 100 100"><rect x="0" y="0" width="10" height="10" fill="#1a1028" /></svg>
</div>
</div>`;
    const f = writeTmp('svg_parity.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Both .svg img and inline <svg> should pass lint');
    const stats = collectPageStats(html);
    assert.equal(stats.images, 0);
    assert.equal(stats.svgs, 2);
    assert.equal(stats.visualTotal, 2);
    assert.equal(stats.citations, 0, 'Hex color in SVG attribute should not count as citation');
    cleanTmp();
  },

  // ===== Image Format =====

  'image: <figure> tag is rejected': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <figure class="paper-figure">
    <img src="media/images/a/test.webp" alt="test" loading="lazy">
  </figure>
</div>
</div>`;
    const f = writeTmp('figure_tag.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, '<figure> should fail');
    assert(result.output.includes('Use <div class="photo"> instead of <figure>'), 'Should report <figure> error');
    cleanTmp();
  },

  'image: .png src is rejected': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="media/images/a/test.png" alt="test" loading="lazy">
  </div>
</div>
</div>`;
    const f = writeTmp('png_img.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, '.png image should fail');
    assert(result.output.includes('Image must be WebP format'), 'Should report WebP requirement');
    cleanTmp();
  },

  'image: .jpg src is rejected': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="media/images/a/test.jpg" alt="test" loading="lazy">
  </div>
</div>
</div>`;
    const f = writeTmp('jpg_img.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, '.jpg image should fail');
    assert(result.output.includes('Image must be WebP format'), 'Should report WebP requirement');
    cleanTmp();
  },

  'image: leading slash in img src is warned': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="/media/images/a/test.webp" alt="test" loading="lazy">
  </div>
</div>
</div>`;
    const f = writeTmp('leading_slash.html', html);
    const result = runLint(f);
    assert(result.output.includes('should not start with'), 'Should warn about leading slash');
    cleanTmp();
  },

  'image: hotlink http URL is rejected': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="http://example.com/img.webp" alt="test" loading="lazy">
  </div>
</div>
</div>`;
    const f = writeTmp('hotlink.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Hotlink should fail');
    assert(result.output.includes('Hotlink not allowed'), 'Should report hotlink error');
    cleanTmp();
  },

  'image: correct <div class="photo"> + .webp passes': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <div class="photo">
    <img src="media/images/a/test.webp" alt="test" loading="lazy">
    <div class="cap">图 1：测试图片</div>
  </div>
</div>
</div>`;
    const f = writeTmp('correct_image.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Correct image format should pass');
    cleanTmp();
  },

  // ===== Frontmatter Fields =====

  'frontmatter: deprecated hub field is error': () => {
    const html = `---
title: Test
hub: some-hub
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap"></div>`;
    const f = writeTmp('hub_field.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Deprecated hub field should fail');
    assert(result.output.includes("Deprecated frontmatter field 'hub'"), 'Should report deprecated hub field');
    cleanTmp();
  },

  'frontmatter: deprecated categories field is error': () => {
    const html = `---
title: Test
categories: [AI]
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap"></div>`;
    const f = writeTmp('cat_field.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Deprecated categories field should fail');
    assert(result.output.includes("Deprecated frontmatter field 'categories'"), 'Should report deprecated categories field');
    cleanTmp();
  },

  'frontmatter: missing title is error': () => {
    const html = `---
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap"></div>`;
    const f = writeTmp('no_title.html', html);
    const result = runLint(f);
    assert.notEqual(result.exitCode, 0, 'Missing title should fail');
    assert(result.output.includes('Missing required frontmatter field: title'), 'Should report missing title');
    cleanTmp();
  },

  'frontmatter: tags > 5 is warning': () => {
    const html = `---
title: Test
aliases: ["categories/AI/test"]
tags: [a, b, c, d, e, f]
---
<div class="wrap"></div>`;
    const f = writeTmp('too_many_tags.html', html);
    const result = runLint(f);
    assert(result.output.includes('Tags count 6 exceeds max 5'), 'Should warn about too many tags');
    cleanTmp();
  },

  'frontmatter: valid frontmatter passes': () => {
    const html = `---
title: "Test Article"
aliases: ["categories/AI/test"]
tags: [test, example]
mathjax: true
---
<div class="wrap">
<div class="ch fade-in">
  <div class="ch-title">Hello</div>
  <p>Content</p>
</div>
</div>`;
    const f = writeTmp('valid_fm.html', html);
    const result = runLint(f);
    assert.equal(result.exitCode, 0, 'Valid frontmatter should pass');
    cleanTmp();
  },

  // ===== Page Element Stats =====

  'stats: excludes admonition icons, code blocks, comments, and hex colors': () => {
    const html = `---
title: "Stats Test"
aliases: ["categories/AI/test"]
tags: [test]
---
<div class="wrap">
<div class="ch fade-in">
  <!-- <img src="media/images/a/commented.webp"> -->
  <pre><code><div class="callout">fake</div> #FakeCite, 2025#</code></pre>
  <div class="admonition tip">
    <div class="admonition-title">
      <svg class="icon" viewBox="0 0 24 24"><path d="M0 0"/></svg>
      提示
    </div>
    <div class="admonition-content"><p>内容 #Author et al., 2025#</p></div>
  </div>
  <div class="callout" style="color:#ff00aa">真实要点</div>
  <div class="def-box"><h3>定义</h3></div>
  <div class="table-wrap"><table><tr><td>1</td></tr></table></div>
  <div class="photo"><img src="media/images/a/fig1.webp" loading="lazy"><div class="cap">图 1</div></div>
  {{< mermaid >}}flowchart TD; A-->B{{< /mermaid >}}
  {{< jsxgraph title="sin" >}}JXG{{< /jsxgraph >}}
  <div class="sources"><ul><li data-cite-key="Author-et-al.-2025"><a href="https://example.com">x</a></li></ul></div>
</div>
</div>`;
    const stats = collectPageStats(html);
    assert.equal(stats.images, 1);
    assert.equal(stats.svgs, 0, 'Admonition <svg class="icon"> must not count as SVG figure');
    assert.equal(stats.mermaids, 1);
    assert.equal(stats.plots, 1);
    assert.equal(stats.visualTotal, 3);
    assert.equal(stats.admonitions, 1, 'admonition-title must not double-count admonition');
    assert.equal(stats.callouts, 1);
    assert.equal(stats.boxes, 1);
    assert.equal(stats.tables, 1);
    assert.equal(stats.citations, 1);
    assert.equal(stats.sources, 1);
  },

  'stats CLI: single file always prints stats; multi-file prints only with --stats': () => {
    const pageA = `---
title: "Page A"
aliases: ["categories/AI/test"]
---
<div class="wrap"><div class="photo"><img src="media/images/a/1.webp"></div></div>`;
    const pageB = `---
title: "Page B"
aliases: ["categories/AI/test"]
---
<div class="wrap"><p>Text</p></div>`;
    const fa = writeTmp('page_a.html', pageA);
    const fb = writeTmp('page_b.html', pageB);

    const single = runLint(fa);
    assert.equal(single.exitCode, 0);
    assert(single.output.includes('📊'), 'Single-file run must print stats even with 0 errors');
    assert(single.output.includes('图片 1'), 'Stats should report 1 image');

    const multiCompact = runLint([fa, fb]);
    assert.equal(multiCompact.exitCode, 0);
    assert(!multiCompact.output.includes('📊'), 'Multi-file run without --stats should stay compact');

    const multiStats = runLint(['--stats', fa, fb]);
    assert.equal(multiStats.exitCode, 0);
    assert((multiStats.output.match(/📊/g) || []).length === 2, 'Multi-file run with --stats should print both');
    cleanTmp();
  },

  // ===== Pattern Expansion =====

  'expandPatterns: resolves globs without spawning a shell and treats special chars safely': () => {
    const f1 = writeTmp('a$1.html', '---\ntitle: A\n---\n<div class="wrap"></div>');
    const f2 = writeTmp('b.html', '---\ntitle: B\n---\n<div class="wrap"></div>');
    const expanded = expandPatterns([path.join(tmpDir, '*.html')]);
    assert.deepEqual(expanded.sort(), [f1, f2].sort());
    cleanTmp();
  },

  // ===== Inline SVG Hygiene =====

  'inline SVG: flags HTML tags, circled digits, prose boundary bars, and crossing guide lines': () => {
    const badHtml = `---
title: Test
---
<div class="wrap">
<svg viewBox="0 0 800 320">
  <rect x="100" y="180" width="300" height="50" />
  <text x="120" y="200">① 步骤</text>
  <text x="20" y="290">边界说明：不要塞进图里</text>
  <line x1="250" y1="20" x2="250" y2="260" />
  <line x1="20" y1="20" x2="90" y2="60" marker-end="url(#a)" />
  <p>bad wrap</p>
</svg>
</div>`;
    const f = writeTmp('bad_svg.html', badHtml);
    const badRes = runLint(f);
    assert.equal(badRes.exitCode, 1);
    assert(badRes.output.includes('<p>/<div>/<br>'));
    assert(badRes.output.includes('circled digit'));
    assert(badRes.output.includes('边界说明：'));
    assert(badRes.output.includes('Vertical SVG guide line'));
    assert(badRes.output.includes('Diagonal SVG connector'));

    const goodHtml = `---
title: Test
---
<div class="wrap">
<svg viewBox="0 0 800 320">
  <line x1="250" y1="20" x2="250" y2="170" />
  <rect x="100" y="180" width="300" height="50" />
  <text x="120" y="200">1. 步骤</text>
</svg>
</div>`;
    const g = writeTmp('good_svg.html', goodHtml);
    const goodRes = runLint(g);
    assert.equal(goodRes.exitCode, 0, goodRes.output);

    const warnHtml = `---
title: Test
---
<div class="wrap">
<svg viewBox="0 0 400 100">
  <text x="20" y="40">投影 W_K, W_V 与 R^256</text>
</svg>
</div>`;
    const w = writeTmp('warn_svg_math.html', warnHtml);
    const warnRes = runLint(w);
    assert.equal(warnRes.exitCode, 0, warnRes.output);
    assert(warnRes.output.includes('plain ASCII subscript/superscript'), warnRes.output);
    cleanTmp();
  },

  // ===== Cleanup =====

  'cleanup: temp files are removed': () => {
    cleanTmp();
    assert.ok(!fs.existsSync(tmpDir), 'Temp dir should be cleaned up');
  },
};

module.exports = { tests, name: 'lint-html' };
