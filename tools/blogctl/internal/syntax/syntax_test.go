package syntax

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderMarkdown(t *testing.T) {
	src := "# Title\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n<div class=\"custom\">raw</div>\n"
	out, err := RenderMarkdown(src)
	if err != nil {
		t.Fatalf("RenderMarkdown error: %v", err)
	}
	for _, want := range []string{"<h1>Title</h1>", "<table>", "<th>A</th>", "<td>2</td>", `<div class="custom">raw</div>`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
}

func TestTransformMath(t *testing.T) {
	in := strings.Join([]string{
		`<p>Inline \(a < b\) and price $5 vs $10 ($$not math$$).</p>`,
		`<p style="text-align:center">\[x > 0\]</p>`,
		`<img alt="mapping \(z=e^{sT}\)">`,
		`<pre><code>\(not_math\) and \[also_not\]</code></pre>`,
		`<script>const s = "\(js\)";</script>`,
		`<style>.x::after { content: "\(css\)"; }</style>`,
	}, "\n")

	out := TransformMath(in)
	for _, want := range []string{
		`<span class="math-inline">\(a &lt; b\)</span>`,
		`price $5 vs $10 ($$not math$$).`,
		`<div class="math-block" style="text-align:center">\[x &gt; 0\]</div>`,
		`<img alt="mapping \(z=e^{sT}\)">`,
		`<pre><code>\(not_math\) and \[also_not\]</code></pre>`,
		`<script>const s = "\(js\)";</script>`,
		`<style>.x::after { content: "\(css\)"; }</style>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
	if strings.Contains(out, `<p style="text-align:center"><div`) {
		t.Errorf("wrapping <p> was not absorbed around math-block:\n%s", out)
	}
}

func TestProcessLinks(t *testing.T) {
	postMap := map[string]string{
		"系列（一）：线性代数基础": "linear-algebra-basics",
		"Signal Processing":      "signal-processing",
	}
	var misses []string
	onMiss := func(title, url string) {
		misses = append(misses, title+"->"+url)
	}

	in := `<p>Cite [@vaswani2017] and keep [[sec:intro]] [[fig:arch]] [[tab:metrics]]. ` +
		`Refs: [[@系列（一）：线性代数基础]], [[@线性代数基础|LA]], [[@Signal Processing]], [[@Missing Topic|Fallback]]. ` +
		`Internal: [[./other.html#sec1|Other]], [[#Local Heading]].</p>` +
		`<pre><code>[@ignored] [[@Ignored]]</code></pre>` +
		`<span class="math-inline">\(a[@b]\)</span>`

	out := ProcessLinks(in, postMap, onMiss)
	for _, want := range []string{
		`<cite data-cite-key="vaswani2017">vaswani2017</cite>`,
		`[[sec:intro]]`,
		`[[fig:arch]]`,
		`[[tab:metrics]]`,
		`<a href="./linear-algebra-basics.html" class="xref" data-xref-title="系列（一）：线性代数基础">系列（一）：线性代数基础</a>`,
		`<a href="./linear-algebra-basics.html" class="xref" data-xref-title="线性代数基础">LA</a>`,
		`<a href="./signal-processing.html" class="xref" data-xref-title="Signal Processing">Signal Processing</a>`,
		`<a href="./missing-topic.html" class="xref" data-xref-title="Missing Topic">Fallback</a>`,
		`<a href="./other.html#sec1" class="jump-internal">Other</a>`,
		`<a href="#Local-Heading" class="jump-internal">#Local Heading</a>`,
		`<pre><code>[@ignored] [[@Ignored]]</code></pre>`,
		`<span class="math-inline">\(a[@b]\)</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
	if len(misses) != 1 || misses[0] != "Missing Topic->./missing-topic.html" {
		t.Errorf("unexpected misses: %v", misses)
	}
}

func TestProcessDirectives(t *testing.T) {
	in := strings.Join([]string{
		`{{< mermaid >}}`,
		`  graph TD`,
		`    A --> B`,
		`{{< /mermaid >}}`,
		`{{< plot title="Demo" >}}board.create('point',[0,0]);{{< /plot >}}`,
		`{{< plot engine="functionplot" title="Sin" fn="sin(x)" >}}`,
		`{{< doc src="pdf/lec.pdf" page=3 title="Lecture" mode="card" >}}`,
		`{{< doc src="pdf/lec.pdf" page=4 title="Embed" mode="embed" >}}`,
		`{{< doc src="pdf/lec.pdf" pages="2-3" title="Canvas" mode="canvas" >}}`,
		`{{< embed provider="bilibili" id="BV1xx411c7mD" page=2 title="Video" >}}`,
		`{{< embed provider="pdf" src="pdf/slides.pdf" page=5 title="Slides" >}}`,
		`{{< list "categories/AI" sort="sub_id" >}}`,
		`{{< graph "tags/AI" height=600 depth=1 >}}`,
		`{{< details summary="No" >}}ignored{{< /details >}}`,
		`{{< bg yellow >}}ignored{{< /bg >}}`,
		`<pre><code>{{< mermaid >}}raw{{< /mermaid >}}</code></pre>`,
	}, "\n")

	out := ProcessDirectives(in)
	for _, want := range []string{
		"<div class=\"mermaid\">graph TD\n  A --> B</div>",
		`data-jsxgraph`,
		`data-functionplot`,
		`class="doc-ref docref"`,
		`class="doc-page doc-page-iframe"`,
		`data-docpage-pdf="media/pdf/lec.pdf" data-docpage-page="2"`,
		`data-docpage-pdf="media/pdf/lec.pdf" data-docpage-page="3"`,
		`https://player.bilibili.com/player.html?bvid=BV1xx411c7mD&amp;page=2&amp;high_quality=1&amp;danmaku=0`,
		`media/pdf/slides.pdf#page=5`,
		`<div class="sortable-list" data-sortable-list data-query="categories/AI" data-sort="sub_id"></div>`,
		`<div class="post-graph" data-post-graph data-query="tags/AI" data-height="600" data-depth="1"></div>`,
		`{{< details summary="No" >}}ignored{{< /details >}}`,
		`{{< bg yellow >}}ignored{{< /bg >}}`,
		`<pre><code>{{< mermaid >}}raw{{< /mermaid >}}</code></pre>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
}

func TestProcessHeadingsAndTOC(t *testing.T) {
	in := strings.Join([]string{
		`<div class="ch-title">Not a heading</div>`,
		`<div class="section-title">Also not a heading</div>`,
		`<div class="info-box"><h3>Excluded</h3></div>`,
		`<h2>Intro</h2>`,
		`<h3 data-collapsed="true">Setup</h3>`,
		`<h4>Details</h4>`,
		`<h3>Setup</h3>`,
	}, "\n")

	out, headings := ProcessHeadings(in)
	if len(headings) != 4 {
		t.Fatalf("expected 4 headings, got %d: %+v", len(headings), headings)
	}
	if headings[0].Level != 2 || headings[0].ID != "Intro" {
		t.Errorf("unexpected first heading: %+v", headings[0])
	}
	if headings[1].Level != 3 || !headings[1].Collapsed || headings[1].ID != "Setup" {
		t.Errorf("unexpected second heading: %+v", headings[1])
	}
	if headings[2].Level != 4 || headings[2].ID != "Details" {
		t.Errorf("unexpected third heading: %+v", headings[2])
	}
	if headings[3].Level != 3 || headings[3].ID != "Setup-2" {
		t.Errorf("unexpected fourth heading: %+v", headings[3])
	}
	if !strings.Contains(out, `<div class="ch-title">Not a heading</div>`) {
		t.Errorf("div.ch-title should remain untouched")
	}
	if !strings.Contains(out, `<div class="info-box"><h3>Excluded</h3></div>`) {
		t.Errorf("excluded container heading should remain untouched")
	}

	toc := RenderTOCHTML(headings)
	for _, want := range []string{
		`<nav id="toc-nav" class="toc-tree">`,
		`toc-collapsed`,
		`href="#Intro" data-level="2"`,
		`href="#Details" data-level="4"`,
		`href="#Setup-2" data-level="3"`,
	} {
		if !strings.Contains(toc, want) {
			t.Errorf("expected %q in TOC:\n%s", want, toc)
		}
	}
}

func TestNumbering(t *testing.T) {
	in := strings.Join([]string{
		`<div data-auto-sec>`,
		`<p>See [[sec:intro]], [[sec:method]], [[sec:detail]], [[fig:arch]], [[tab:perf]].</p>`,
		`<p><a href="#detail">jump [[sec:detail]]</a></p>`,
		`<h2 id="sec-intro">Introduction</h2>`,
		`<h3 id="method">Method</h3>`,
		`<h4 id="detail">Detail</h4>`,
		`<div class="sources"><h3>Sources</h3></div>`,
		`<section data-appendix="A"><h2 id="app-a">Appendix A</h2><h3 id="app-a-1">Extra</h3></section>`,
		`<figure data-fig-key="arch"><figcaption>[[fig:arch]] Overview</figcaption></figure>`,
		`<table data-tab-key="perf"><caption>[[tab:perf]] Results</caption></table>`,
		`</div>`,
	}, "\n")

	out, err := ApplyNumbering(in)
	if err != nil {
		t.Fatalf("ApplyNumbering error: %v", err)
	}
	for _, want := range []string{
		`<a class="sec-ref" href="#sec-intro">第 1 章</a>`,
		`<a class="sec-ref" href="#method">第 1.1 节</a>`,
		`<a class="sec-ref" href="#detail">第 1.1.1 节</a>`,
		`<a href="#detail">jump 第 1.1.1 节</a>`,
		`<h2 id="sec-intro">1. Introduction</h2>`,
		`<h3 id="method">1.1 Method</h3>`,
		`<h4 id="detail">1.1.1 Detail</h4>`,
		`<div class="sources"><h3>Sources</h3></div>`,
		`<h3 id="app-a-1">A.1 Extra</h3>`,
		`<figcaption>图 1 Overview</figcaption>`,
		`<caption>表 1 Results</caption>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}

	if _, err := ApplyNumbering(`<p>[[fig:missing]]</p>`); err == nil {
		t.Errorf("expected error for missing figure reference")
	}
	if _, err := ApplyNumbering(`<figure data-fig-key="a"></figure><figure data-fig-key="a"></figure>`); err == nil {
		t.Errorf("expected error for duplicate figure key")
	}
	if _, err := ApplyNumbering(`<div data-auto-sec><p>[[sec:nope]]</p></div>`); err == nil {
		t.Errorf("expected error for missing section reference")
	}
}

func TestDetectAssets(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "..", "..", "config.json")
	rules, err := LoadShortcodeDeps(cfgPath)
	if err != nil {
		t.Fatalf("LoadShortcodeDeps(%s): %v", cfgPath, err)
	}
	if len(rules) == 0 {
		t.Fatal("expected shortcode_deps rules from config.json")
	}

	html := `<div class="mermaid">graph TD</div>` +
		`<figure data-jsxgraph></figure>` +
		`<figure data-functionplot></figure>` +
		`<figure data-docpage-pdf="media/a.pdf"></figure>` +
		`<pre><code class="language-go">fmt.Println("hi")</code></pre>` +
		`<span class="math-inline">\(x^2\)</span>`

	deps := DetectAssets(html, rules)
	if !deps.HasMath || !deps.HasCode {
		t.Errorf("expected HasMath and HasCode true, got %+v", deps)
	}
	if HasMathMarkup(`<p>Costs $5 to $10.</p>`) {
		t.Errorf("literal dollar signs should not be detected as math markup")
	}
	joinedCSS := strings.Join(deps.CSS, ",")
	if strings.Count(joinedCSS, "css/modules/plots.css") != 1 {
		t.Errorf("expected deduplicated plots.css, got %v", deps.CSS)
	}
	if len(deps.CDN) != 1 || !strings.Contains(deps.CDN[0], "pdfjs-dist") {
		t.Errorf("expected pdfjs CDN dep, got %v", deps.CDN)
	}
}

func TestCanvas(t *testing.T) {
	raw := `{
		"nodes": [
			{"id":"g1","type":"group","x":0,"y":0,"width":500,"height":240,"label":"Flow"},
			{"id":"n1","type":"text","x":20,"y":40,"width":180,"height":100,"text":"**Start** here","color":"1"},
			{"id":"n2","type":"file","x":260,"y":40,"width":180,"height":100,"file":"media/demo.png"},
			{"id":"n3","type":"link","x":260,"y":150,"width":180,"height":60,"url":"https://example.com"}
		],
		"edges": [
			{"id":"e1","fromNode":"n1","fromSide":"right","toNode":"n2","toSide":"left","label":"next"}
		]
	}`

	c, err := ParseCanvas([]byte(raw))
	if err != nil {
		t.Fatalf("ParseCanvas error: %v", err)
	}
	svg, err := RenderCanvasSVG(c)
	if err != nil {
		t.Fatalf("RenderCanvasSVG error: %v", err)
	}
	for _, want := range []string{
		`<svg `,
		`class="json-canvas-svg"`,
		`<strong>Start</strong>`,
		`<image href="media/demo.png"`,
		`<a href="https://example.com"`,
		`>next</text>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("expected %q in SVG:\n%s", want, svg)
		}
	}
	outline := CanvasToOutline(c)
	for _, want := range []string{"分组：Flow", "**Start** here", "文件：media/demo.png", "链接：https://example.com", "（next）"} {
		if !strings.Contains(outline, want) {
			t.Errorf("expected %q in outline:\n%s", want, outline)
		}
	}
}
