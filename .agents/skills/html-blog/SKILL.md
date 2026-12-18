---
name: html-blog
description: |
  管理并发布静态 HTML 博客文章到 ~/gongshangzheng.github.io。
  本 skill 是所有博客 HTML 生成的唯一入口，负责创建、frontmatter 规范和发布流程。
  上游 skill（academic-survey、arxiv-paper-digest、course-notes、github-repo-read、historical-narrative、read-article）通过本 skill 发布文章。
  MANDATORY TRIGGERS: 发布到博客, 写博客, 同步到博客, 更新博客, blog, 博客, post article, write blog, publish blog, 生成 HTML, 发布 HTML
version: 3.2.0
category: html-generation
tags: [html, blog, publish, mathjax]
documentation: |
  博客 HTML 写作与发布的唯一事实来源。语法细节按需读取 blog-syntax；分类规则读取 blog-categories；
  共享规则、配图来源、发布流程与 OpenSpec 内容门禁读取 blog-rules。
---

# HTML Blog — 写作与发布指南

所有生成 HTML 的 skill 必须通过本 skill 发布文章。模板由本 skill 维护：`templates/article-template.html`、`templates/hub-template.html`、`templates/course-note-section-template.html`、`templates/algorithm-template.html`。

## 前置

- **库内检索**：开始生成前按 [`blog-rules/references/pre-generation-search.md`](../blog-rules/references/pre-generation-search.md) 判断新建、扩充或接力草稿，并收集可交叉引用的已有文章。
- **OpenSpec 与草稿门禁**：写入或实质改写 `src/pages/*.html` 前必须有对应 OpenSpec change；文章大纲必须基于用户此前撰写的实质草稿并获用户确认。见 [`blog-rules/references/openspec-gate.md`](../blog-rules/references/openspec-gate.md)。
- **标题风格**：拟定或修改标题前读 [`blog-rules/references/title-style.md`](../blog-rules/references/title-style.md)。
- **教程写作**：撰写或重构工具使用教程时读 [`references/tutorial-writing.md`](references/tutorial-writing.md)。

## 创建与 frontmatter

```bash
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> [--hub] [--course] [--algorithm] [--notify]
```

`capture.js` 生成 `src/pages/<slug>.html`，按参数选择模板并写入 `created_at` / `updated_at`。两个时间戳格式为 `YYYY-MM-DDTHH:mm:ss`；`created_at` 首次写入后不改，`updated_at` 每次编辑后手动更新（构建不会自动更新）。`--course` 会预填 `categories/课程/<课程名>`，数学型课程必须改为 `categories/数学/<课程名>`。`--algorithm` 预填 `categories/编程/算法` 与 `mathjax: true`。

必填与常用字段：`title`、`description`、`created_at`、`updated_at`、`aliases`（分类路径，见 blog-categories）、`tags`（3-5 个）、`sub_id`（系列文章必填）、`mathjax`（含公式必须 `true`）、`css_modules`、`hero_title` / `hero_sub` / `hero_tagline`、`papers`（论文解读必填 arXiv/DOI）、`repos`（源码解读必填 GitHub）、`pin`、`notify`。废弃字段 `categories` / `subcategory` / `subsubcategory` / `hub` 会被 `lib/lint-html.js` 报错。

Hub 页（同一专题 ≥5 篇文章的索引页）使用 `--hub` 模板 `templates/hub-template.html`，保留其三标签结构（`sortable-list` / `.period-card` 卡片 / `post-graph`）；别名与 `sub_id` 规则见 blog-categories。

## 正文规范

- 正文只含 frontmatter 与正文，不含 `<html>` / `<head>` / `<nav>` / `<footer>` / `<script>`；构建器注入骨架。
- **引用**：事实性陈述用 `#key#` 标注，底部 `.sources` 中每个 `<li>` 带 `data-cite-key="slugifyKey(key)"`（例：`Chen et al., 2025` → `Chen-et-al.-2025`）。纯文本 `(Author, Year)` 不会生成引用链接。
- **小节标题 class**：二级小节用 `<h3 class="section-title">`，三级小节用 `<h4 class="ch-section">`；`.info-box` / `.def-box` / `.theorem-box` / `.example-box` / `.sources` 内部标题除外。
- **数学公式**：`mathjax: true` 后使用 `$...$` 或 `$$...$$`；display math 独占一行，禁止包在 `<p>`、`<span>`、`<a>` 或属性里。
- **组件语法**：全部组件、shortcode、图片、Mermaid、JSXGraph、课件、MathJax 细节读取 blog-syntax 的 `references/`（`html-components.md`、`syntax.md`、`mathjax.md`、`plots.md`、`mermaid.md`、`docref.md`、`images.md`）；禁止凭记忆写组件，可用 `~/.venv/bin/python3 scripts/component-snippet.py <组件名>` 取模板。
- **CSS 模块**：只编辑 `assets/css/modules/*.css`，模块归类见 `assets/css/css-manifest.json`，不要编辑构建产物 `hugo-theme.css`。shortcode 依赖由 `config.json` 的 `shortcode_deps` 自动注入；`course` / `timeline` / `media` 需在 frontmatter 声明 `css_modules`。
- **结构原则**：章节多时用 `.ch` / `h3.section-title` / `h4.ch-section` 分层，不用平铺；核心定义/定理/一句话要点用内容块；同一章 ≥2 道例题用 `code-tabs collapsible example-tabs` 包裹；文章类型专用结构见各自 skill；组件安排读 [`blog-syntax/references/component-selection-guide.md`](../blog-syntax/references/component-selection-guide.md)。

## 修订与发布

1. 每完成或实质改写一篇，运行 `node lib/lint-html.js src/pages/<slug>.html` 并核对输出的元素统计。
2. 运行 `node build.js` 验证构建；发布流程与 `notify` 邮件通知见 [`blog-rules/references/publishing.md`](../blog-rules/references/publishing.md)。
3. 上游 skill 发布时：用 `capture.js` 建骨架，frontmatter 以本 skill 为准，组件以 blog-syntax 为准；`papers` / `repos` 按文章类型填入；系列文章保持同一 `aliases` 路径与核心 tag，导航与 `sub_id` 规则见 blog-categories。手动维护的 Hub 页在分类路径新增文章时需同步更新卡片/列表并重新构建。
