package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gongshangzheng.github.io/tools/blogctl/internal/render"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func setupSyntheticSite(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	writeTestFile(t, filepath.Join(root, "config.json"), `{
  "site": {
    "title": "Test Blog",
    "description": "Synthetic test site",
    "author": "Tester",
    "url": "https://example.com",
    "base_url": "/"
  },
  "recent_posts": 5,
  "nav": [{"name": "Posts", "link": "posts/"}],
  "shortcode_deps": []
}`)

	writeTestFile(t, filepath.Join(root, "src/templates/_base.html"), `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>{{title}}</title><link rel="stylesheet" href="assets/css/hugo-theme.css"><style>{{PAGE_STYLE}}</style></head>
<body>
<!-- INJECT header -->
<!-- INJECT toc_sidebar -->
<!-- INJECT toc_toggle -->
<div id="main-wrapper"><!-- INJECT content --></div>
<!-- INCLUDE footer -->
<!-- INJECT audio -->
</body>
</html>`)
	writeTestFile(t, filepath.Join(root, "src/templates/_header.html"), `<nav>{{#nav}}<a href="{{url}}">{{name}}</a>{{/nav}}</nav>`)
	writeTestFile(t, filepath.Join(root, "src/templates/_footer.html"), `<footer>&copy; {{year}} {{author}}</footer>`)

	writeTestFile(t, filepath.Join(root, "assets/css/css-manifest.json"), `{"always":["base"],"optional":{}}`)
	writeTestFile(t, filepath.Join(root, "assets/css/modules/base.css"), `body { margin: 0; }`)
	writeTestFile(t, filepath.Join(root, "assets/js/runtime/nav.js"), `console.log("nav");`)

	writeTestFile(t, filepath.Join(root, "src/pages/index.md"), `---
title: Home
---
{{RECENT_POSTS}}`)

	writeTestFile(t, filepath.Join(root, "src/pages/post-a.md"), `---
title: Post A
description: First post
tags: [go]
aliases: ["categories/AI/NLP"]
sub_id: 10
created_at: 2026-01-01
---
## Intro

Hello **world** with math \(x^2\).

{{< mermaid >}}
graph LR
  A --> B
{{< /mermaid >}}`)

	writeTestFile(t, filepath.Join(root, "src/pages/post-b.html"), `---
title: Post B
description: Second post
tags: [blog]
aliases: ["categories/AI/NLP", "old-b"]
sub_id: 20
created_at: 2026-01-02
---
<h2>See Also</h2>
<p>Link to [[@Post A]].</p>`)

	writeTestFile(t, filepath.Join(root, "src/pages/excluded.md"), `---
title: Excluded
excluded: true
---
Should not appear.`)

	writeTestFile(t, filepath.Join(root, "src/reports/sample/index.html"), `---
title: Sample Report
date: 2026-01-03
description: Report with canvas
---
<div data-json-canvas="reports/sample/diagram.canvas"></div>`)
	writeTestFile(t, filepath.Join(root, "src/reports/sample/diagram.canvas"), `{
  "nodes": [{"id":"n1","type":"text","x":0,"y":0,"width":200,"height":80,"text":"Node One"}],
  "edges": []
}`)

	writeTestFile(t, filepath.Join(root, "src/slides/demo.html"), `---
title: Demo Deck
---
<section>Slide 1</section>`)

	cache := render.NewCache(filepath.Join(root, ".cache/mermaid"))
	if err := cache.Put(render.HashSource("graph LR\n  A --> B"), render.DualSVG{
		Light: `<svg data-theme="light"></svg>`,
		Dark:  `<svg data-theme="dark"></svg>`,
	}); err != nil {
		t.Fatalf("seed mermaid cache: %v", err)
	}

	return root
}

func TestBuildFullAndIncremental(t *testing.T) {
	root := setupSyntheticSite(t)

	sum1, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("first build failed: %v", err)
	}
	if sum1.Posts != 2 {
		t.Fatalf("expected 2 posts (excluded skipped), got %d", sum1.Posts)
	}
	if sum1.MermaidHits != 1 || sum1.MermaidMiss != 0 {
		t.Fatalf("expected 1 mermaid cache hit and 0 misses, got hits=%d miss=%d", sum1.MermaidHits, sum1.MermaidMiss)
	}
	if sum1.Slides != 1 {
		t.Fatalf("expected 1 slide deck, got %d", sum1.Slides)
	}

	postABytes, err := os.ReadFile(filepath.Join(root, "public/post-a.html"))
	if err != nil {
		t.Fatalf("read post-a.html: %v", err)
	}
	postAHTML := string(postABytes)
	if !strings.Contains(postAHTML, `class="mermaid-dual"`) || !strings.Contains(postAHTML, `class="math-inline"`) {
		t.Fatalf("post-a.html missing mermaid dual SVG or math-inline:\n%s", postAHTML)
	}

	for _, rel := range []string{
		"public/index.html",
		"public/posts/index.html",
		"public/tags/index.html",
		"public/tags/go/index.html",
		"public/categories/index.html",
		"public/categories/ai/nlp/index.html",
		"public/old-b/index.html",
		"public/rss.xml",
		"public/feed.xml",
		"public/search-index.json",
		"public/post-index.json",
		"public/post-graph-index.json",
		"public/assets/data/category-tree.json",
		"public/reports/index.html",
		"public/reports/sample/index.html",
		"public/slides/index.html",
		"public/slides/demo.html",
		"data/taxonomy-slugs.json",
		"data/article-slugs.json",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected output %s to exist: %v", rel, err)
		}
	}

	rssBytes, _ := os.ReadFile(filepath.Join(root, "public/rss.xml"))
	if !strings.Contains(string(rssBytes), "<title>Post A</title>") {
		t.Fatalf("rss.xml missing Post A:\n%s", rssBytes)
	}

	searchBytes, _ := os.ReadFile(filepath.Join(root, "public/search-index.json"))
	var searchItems []map[string]any
	if err := json.Unmarshal(searchBytes, &searchItems); err != nil {
		t.Fatalf("parse search-index.json: %v", err)
	}
	if len(searchItems) != 2 {
		t.Fatalf("expected 2 search items, got %d", len(searchItems))
	}

	reportBytes, _ := os.ReadFile(filepath.Join(root, "public/reports/sample/index.html"))
	if !strings.Contains(string(reportBytes), `class="json-canvas-static"`) || !strings.Contains(string(reportBytes), "Node One") {
		t.Fatalf("report missing prerendered canvas SVG:\n%s", reportBytes)
	}

	// Incremental rebuild with no changes should reuse everything.
	sum2, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("second build failed: %v", err)
	}
	if sum2.Articles.Built != 0 || sum2.Articles.Reused != sum1.Articles.Total {
		t.Fatalf("expected full article cache reuse, got %+v", sum2.Articles)
	}
	if sum2.Taxonomy.Built != 0 || sum2.Taxonomy.Reused == 0 {
		t.Fatalf("expected taxonomy cache reuse, got %+v", sum2.Taxonomy)
	}
	if sum2.Search.Built != 0 || sum2.Search.Reused != 2 {
		t.Fatalf("expected search cache reuse, got %+v", sum2.Search)
	}

	// Editing one post should rebuild only that post.
	writeTestFile(t, filepath.Join(root, "src/pages/post-a.md"), `---
title: Post A
description: Updated first post
tags: [go]
aliases: ["categories/AI/NLP"]
sub_id: 10
created_at: 2026-01-01
---
## Intro

Updated body.`)

	sum3, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("third build failed: %v", err)
	}
	if sum3.Articles.Built != 1 {
		t.Fatalf("expected exactly 1 rebuilt article, got %+v", sum3.Articles)
	}
}
