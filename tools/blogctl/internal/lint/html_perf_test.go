package lint

import (
	"bytes"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func ruleSet(findings []Finding) map[string]bool {
	m := make(map[string]bool, len(findings))
	for _, f := range findings {
		m[f.Rule] = true
	}
	return m
}

func TestHTMLWellFormedPasses(t *testing.T) {
	raw := `---
title: "Valid Page"
aliases: [categories/AI/Topic]
---
<div class="wrap">
<div class="ch fade-in">
  <h2>Hello</h2>
  <div class="def-box">
    <p>Inline math $a < b$ is safe.</p>
    <details><summary>note</summary>
    <div class="photo"><img src="media/images/demo.webp" width="800" height="400"></div>
    <div class="cap">Caption</div>
    </details>
    {{< mermaid >}}
    graph LR
      A --> B
    {{< /mermaid >}}
    {{< plot title="Demo" height="300" >}}
    board.create('point', [0, 0]);
    {{< /plot >}}
    {{< doc src="pdf/demo.pdf" page=1 >}}
    {{< embed type="video" src="media/videos/demo.mp4" >}}
    {{< list category="AI" >}}
    {{< graph category="AI" >}}
  </div>
</div>
</div>
`
	findings := CheckHTMLSource("ok.html", raw)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", findings)
	}
}

func TestHTMLTagShortcodeAndImageRules(t *testing.T) {
	raw := `---
title: "Broken Page"
categories: [AI]
---
<div class="wrap">
{{< plot title="x" >}}
<p>text</div>
{{< /mermaid >}}
<figure><img src="https://evil.example/a.png"></figure>
<figcaption>bad cap</figcaption>
<img src="/media/images/lead.webp">
</div>
<p>after wrap</p>
`
	findings := CheckHTMLSource("broken.html", raw)
	got := ruleSet(findings)
	want := []string{
		"fm-deprecated-field",
		"html-tag-mismatch",
		"html-shortcode-mismatch",
		"html-image-figure",
		"html-image-figcaption",
		"html-image-hotlink",
		"html-image-non-webp",
		"html-image-leading-slash",
	}
	for _, r := range want {
		if !got[r] {
			t.Errorf("missing expected rule %q; got findings=%+v", r, findings)
		}
	}
}

func TestHTMLOrthogonalHeadingAndDirectiveRules(t *testing.T) {
	raw := `---
title: "Heading and Directive Checks"
aliases: [categories/AI/Topic]
---
<div class="wrap">
<h1>Forbidden Body H1</h1>
<h2>Section</h2>
<h4>Skipped H3</h4>
<h3>Valid Child</h3>
<h2>Reset To H2</h2>
<h3>Normal H3</h3>
<h4>Normal H4</h4>
{{< doc src="pdf/a.pdf" page=2 >}}
{{< /doc >}}
{{< unknown >}}
{{< plot title="Unclosed" >}}
board.create('point', [1, 1]);
</div>
`
	findings := CheckHTMLSource("orthogonal.html", raw)
	got := ruleSet(findings)
	want := []string{
		"html-heading-h1",
		"html-heading-skip",
		"html-shortcode-mismatch",
		"html-shortcode-unknown",
		"html-shortcode-unclosed",
	}
	for _, r := range want {
		if !got[r] {
			t.Errorf("missing expected rule %q; got findings=%+v", r, findings)
		}
	}

	skipCount := 0
	for _, f := range findings {
		if f.Rule == "html-heading-skip" {
			skipCount++
		}
	}
	if skipCount != 1 {
		t.Fatalf("expected exactly 1 heading skip finding, got %d (%+v)", skipCount, findings)
	}
}

func TestHTMLFrontmatterErrors(t *testing.T) {
	badYAML := "---\ntitle No Colon\n---\n<div class=\"wrap\"></div>\n"
	got := ruleSet(CheckHTMLSource("yaml.html", badYAML))
	if !got["html-frontmatter-yaml"] {
		t.Fatalf("expected html-frontmatter-yaml, got %v", got)
	}

	unclosed := "---\ntitle: Missing Close\n<div class=\"wrap\"></div>\n"
	got = ruleSet(CheckHTMLSource("unclosed.html", unclosed))
	if !got["html-frontmatter-delimiter"] {
		t.Fatalf("expected html-frontmatter-delimiter, got %v", got)
	}
}

func TestSVGAndPlaceholderRules(t *testing.T) {
	raw := `---
title: "SVG and Placeholders"
aliases: [categories/AI/Topic]
---
<div class="wrap">
<svg viewBox="0 0 400 200">
  <rect x="40" y="60" width="200" height="40"/>
  <line x1="120" y1="10" x2="120" y2="180"/>
  <line x1="10" y1="10" x2="50" y2="50" marker-end="url(#arrow)"/>
  <text x="10" y="20">① x_1 <tspan dy="4"></tspan> 边界说明：note</text>
  <div>html in svg</div>
</svg>
<p>See {{sec:intro}}, {{fig:arch}}, and {{tab:metrics}}.</p>
<pre>
<code>{{sec:ignored-in-pre}}</code>
</pre>
<p>Inline code <code>{{fig:ignored-in-code}}</code> is skipped.</p>
<!-- {{tab:ignored-in-comment}} -->
</div>
`
	findings := CheckHTMLSource("svg.html", raw)
	got := ruleSet(findings)
	want := []string{
		"svg-html-tag",
		"svg-circled-digit",
		"svg-empty-tspan-dy",
		"svg-boundary-note",
		"svg-raw-math",
		"svg-diagonal-connector",
		"svg-guide-over-box",
		"placeholder-unexpanded",
	}
	for _, r := range want {
		if !got[r] {
			t.Errorf("missing expected rule %q; got findings=%+v", r, findings)
		}
	}

	placeholderCount := 0
	for _, f := range findings {
		if f.Rule == "placeholder-unexpanded" {
			placeholderCount++
		}
	}
	if placeholderCount != 3 {
		t.Fatalf("expected exactly 3 unexpanded placeholders, got %d (%+v)", placeholderCount, findings)
	}
}

func TestPerfBudgetUnbuiltSkips(t *testing.T) {
	dir := t.TempDir()
	findings, metrics, err := CheckPerfBudget(dir, filepath.Join(dir, "missing.txt"), DefaultBudgets())
	if err != nil {
		t.Fatalf("CheckPerfBudget: %v", err)
	}
	if metrics.PublicExists {
		t.Fatalf("expected PublicExists=false")
	}
	if len(findings) != 1 || findings[0].Rule != "perf-skipped-unbuilt" {
		t.Fatalf("expected perf-skipped-unbuilt warning, got %+v", findings)
	}
}

func TestPerfBudgetHysteresisBand(t *testing.T) {
	budgets := DefaultBudgets()
	if budgets.Band != 0.02 {
		t.Fatalf("expected Band=0.02, got %v", budgets.Band)
	}

	synth := func(pagePath string, gzipBytes int, exempt bool) []Finding {
		chrome := 1024
		m := PerfMetrics{
			PublicExists: true,
			Pages: []PagePerfMetrics{{
				Path:            pagePath,
				Tier:            "page",
				Bytes:           gzipBytes * 4,
				GzipBytes:       gzipBytes,
				ChromeGzipBytes: &chrome,
			}},
			ThirdParty: map[string]int{},
		}
		var heavy []string
		if exempt {
			heavy = []string{pagePath}
		}
		return CheckPerfMetrics(m, budgets, heavy, "img { height: auto; }")
	}

	// Exempt at 0.97x -> ratchet passed error
	f := synth("a.html", int(float64(budgets.PageGzipBytes)*0.97), true)
	if !ruleSet(f)["perf-heavy-ratchet-passed"] {
		t.Fatalf("expected perf-heavy-ratchet-passed at 0.97x, got %+v", f)
	}
	// Exempt at 0.995x -> inside band, clean
	if f := synth("a.html", int(float64(budgets.PageGzipBytes)*0.995), true); len(f) != 0 {
		t.Fatalf("expected no findings at 0.995x exempt, got %+v", f)
	}
	// Exempt at 1.014x -> inside band, clean
	if f := synth("a.html", int(float64(budgets.PageGzipBytes)*1.014), true); len(f) != 0 {
		t.Fatalf("expected no findings at 1.014x exempt, got %+v", f)
	}
	// Non-exempt at 0.999x -> clean
	if f := synth("b.html", int(float64(budgets.PageGzipBytes)*0.999), false); len(f) != 0 {
		t.Fatalf("expected no findings at 0.999x non-exempt, got %+v", f)
	}
	// Non-exempt at 1.02x -> over budget
	f = synth("b.html", int(float64(budgets.PageGzipBytes)*1.02), false)
	if !ruleSet(f)["perf-page-budget"] {
		t.Fatalf("expected perf-page-budget at 1.02x, got %+v", f)
	}
}

func TestPerfBudgetBuiltDirectoryChecks(t *testing.T) {
	dir := t.TempDir()
	pub := filepath.Join(dir, "public")
	writeTestFile(t, filepath.Join(pub, "assets", "data", "category-tree.json"), `{"nodes":[]}`)
	writeTestFile(t, filepath.Join(pub, "assets", "css", "hugo-theme.css"), `body { color: #000; }`)
	writeTestFile(t, filepath.Join(pub, "media", "photo.webp"), "fake-webp")
	bigImg := bytes.Repeat([]byte("x"), 2*1024*1024+1)
	writeTestFile(t, filepath.Join(pub, "media", "huge.webp"), string(bigImg))

	writeTestFile(t, filepath.Join(pub, "index.html"), `<!doctype html>
<html><head>
<script src="https://cdn.jsdelivr.net/npm/prismjs@1.29.0/prism.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/mathjax@3/es5/tex-svg.js"></script>
<script src="https://unapproved.example/tracker.js"></script>
</head><body>
<div class="wrap" data-tree="inline">
  <img src="media/photo.webp">
  <img src="media/huge.webp" width="1800" height="900">
</div>
<footer class="site-footer"></footer>
</body></html>`)

	findings, metrics, err := CheckPerfBudget(pub, filepath.Join(dir, "heavy.txt"), DefaultBudgets())
	if err != nil {
		t.Fatalf("CheckPerfBudget: %v", err)
	}
	if !metrics.PublicExists {
		t.Fatalf("expected PublicExists=true")
	}

	got := ruleSet(findings)
	want := []string{
		"perf-third-party-domain",
		"perf-inline-data-tree",
		"perf-unneeded-prism",
		"perf-unneeded-mathjax",
		"perf-img-missing-dims",
		"perf-img-large-no-srcset",
		"perf-css-img-height-auto",
		"perf-single-image-budget",
	}
	sort.Strings(want)
	for _, r := range want {
		if !got[r] {
			var all []string
			for _, f := range findings {
				all = append(all, f.Rule)
			}
			t.Errorf("missing expected rule %q; got=%s", r, strings.Join(all, ","))
		}
	}
}
