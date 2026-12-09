# Frontmatter Reference

## Supported Formats

### YAML (---)

```yaml
---
title: "Article Title"
description: "SEO description"
date: 2025-01-21
tags: [AI, History]
categories: [Research]
draft: false
toc: true
mathjax: true
page_style: |
  .hero { height: 55vh; }
hero_title: "Custom Hero"
hero_sub: "Subtitle here"
hero_tagline: "Additional context"
audio_src: "./audio/bgm.mp3"
---

Content body...
```

### TOML (+++)

Single-line (all on one line):

```
+++ title = "Article Title" date = 2025-01-01 tags = [AI, History] +++
```

Multi-line (each key on own line):

```toml
+++
title = "Article Title"
date = 2025-01-01
tags = [AI, History]
+++
```

## Fields

| Field | Type | Description |
|-------|------|-------------|
| `title` | string | Page title |
| `description` | string | Meta description for SEO |
| `date` | string | Publication date (YYYY-MM-DD) |
| `tags` | string (array-like) | Comma-separated or `[a, b, c]` format |
| `categories` | string (array-like) | Same as tags |
| `draft` | string (`true`/`false`) | Exclude from build (YAML only) |
| `toc` | string (`true`/`false`) | Show table of contents |
| `mathjax` | string (`true`/`false`) | Inject MathJax CDN |
| `page_style` | string | Inline CSS for hero height etc. |
| `hero_title` | string | Override title in hero section |
| `hero_sub` | string | Hero subtitle |
| `hero_tagline` | string | Hero tagline |
| `audio_src` | string | Background music URL |

## Arrays (tags, categories)

Tags and categories are stored as raw strings and parsed at render time via `parseListField()`:

```js
// YAML: tags: [AI, History, Tech]  → parseListField → ['AI', 'History', 'Tech']
// TOML: tags = [AI, History]       → parseListField → ['AI', 'History']
// Raw:  tags: AI, History, Tech    → parseListField → ['AI', 'History', 'Tech']
```

## Reports

Reports live in `src/reports/<slug>/index.html` and build to `public/reports/<slug>/index.html`.
They run the same article pipeline (frontmatter → hero → body → TOC → template →
optional-mechanism injection) but are **never listed anywhere**: no home page, no posts list,
no RSS, no taxonomy pages, no search index, no post graph. They are reachable only by direct
link (`/reports/<slug>/`). See `docs/REPORTS.md`.

Report frontmatter supports the article fields: `title`, `description`, `date`,
`toc`, `mathjax`, `css_modules`, `hero_title`, `hero_sub`, `hero_tagline`, `page_style`.
Do not use `tags` / `aliases` on reports — they have no taxonomy membership and would
not generate any entry anyway.
