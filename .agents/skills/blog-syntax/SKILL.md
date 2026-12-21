---
name: blog-syntax
description: |
  博客 HTML 写作的正交语法规范参考库。
  包含原生标题层级、数学公式、引用与链接、正交指令、视觉容器与图片规则。
  发布流程见 blog-rules skill。
  MANDATORY TRIGGERS: 博客语法, HTML 组件, 写作语法, component syntax, html component, mathjax rule, directive, blog reference
version: 2.0.0
category: blog-syntax
tags: [blog, syntax, html, components, reference]
---


# 博客语法规范参考库

> 本 skill 是博客 HTML 写作正交语法规范的统一存放处。
> 写博客时需要查阅具体组件语法、公式规则或指令参数，按需读取下方对应文件。

---

## 写作关键规则（始终遵守）

### 标题层级

- `h1`：由页面模板从 frontmatter `title` 自动输出，正文**禁止**出现 `<h1>`
- `h2`：章（TOC level 2）
- `h3`：节（TOC level 3）
- `h4`：小节（TOC level 4）
- 禁止跳级（例如 `h2` 后直接跟 `h4`）

### 数学公式

- 行内公式：`\(...\)`
- 独立公式：`\[...\]`（多行推导使用 `\begin{aligned}...\end{aligned}`）

### 链接与引用

- 文献引用：`[@key]`
- 交叉引用：`[[sec:key]]` / `[[fig:key]]` / `[[tab:key]]`
- 站内文章引用：`[[@标题]]` 或 `[[@标题|文字]]`
- 内部跳转链接：`[[path#anchor|文字]]`

### 正交指令

- 成对指令（必须闭合）：`{{< mermaid >}}...{{< /mermaid >}}`、`{{< plot >}}...{{< /plot >}}`
- 自闭合指令（不要写结束标签）：`{{< doc ... >}}`、`{{< embed ... >}}`、`{{< list ... >}}`、`{{< graph ... >}}`

### 视觉容器

- 折叠块：原生 `<details><summary>标题</summary>...</details>`
- 行内高亮：原生 `<mark>文字</mark>`
- 语义容器：HTML 标签 + CSS class（如 `.def-box`、`.info-box`、`.theorem-box`、`.example-box`、`.review-box`、`.sources`）

### 图片与矢量图

- 使用 `<div class="photo">` + `<div class="cap">`，**禁止** `<figure>` / `<figcaption>`
- 位图使用 `.webp` 格式（**禁止** `.png` / `.jpg`），矢量图可用 `.svg` 或内联 `<svg>`
- 图片资产存放于 `media/images/<slug>/`，正文引用不带前导 `/`
- **禁止**第三方外链 hotlink；外部图片必须下载到 `media/images/<slug>/`
- `.cap` 只描述图片内容，出处统一写入 `.sources`

### Frontmatter

- **禁止** `hub`、`categories`、`subcategory`、`subsubcategory` 字段，分类通过 `aliases` 中的 `categories/` 路径配置
- `title` 必填

### 标签闭合

- `<div>` 必须用 `</div>` 闭合，**禁止**用 `</p>` 闭合 `<div>`

---

## 写作流程与校验

| 阶段 | 操作 | 命令/文件 |
|------|------|----------|
| **1. 写前规划** | 确定文章所需容器与结构 | `references/component-selection-guide.md` |
| **2. 写组件与语法** | 查阅链接、引用、指令语法 | `references/syntax.md`、`references/html-components.md` |
| **3. 写公式** | 确认 LaTeX 语法 | `references/mathjax.md` |
| **4. 画图与媒体** | 图表指令与图片排布 | `references/mermaid.md`、`references/plots.md`、`references/images.md` |
| **5. 写完校验** | 运行 Go `blogctl` 检查与构建 | `blogctl lint --file <file>` / `blogctl build --full --root .` |

---

## 参考文件索引

| 文件 | 内容 |
|------|------|
| `references/syntax.md` | 正交语法总览：标题、公式、链接与引用、指令、视觉容器 |
| `references/component-selection-guide.md` | 组件选择决策与常见错误 |
| `references/html-components.md` | 语义容器 HTML 结构与 CSS class |
| `references/mathjax.md` | 数学公式分隔符与排版规范 |
| `references/mermaid.md` | Mermaid 图表语法 |
| `references/plots.md` | 交互式绘图指令参数 |
| `references/images.md` | 图片标签与多图排版 |
| `references/style.md` | 调色板、排版规范与 CSS 模块 |
