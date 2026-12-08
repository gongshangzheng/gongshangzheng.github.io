## Purpose

取消静态博客页面对固定配图数量（如至少三张图）的硬性拦截，确立原生 SVG 与位图图片、Mermaid、JSXGraph 并列的地位，并在单页语法检查脚本 `lib/lint-html.js` 中自动输出当前页面的结构与元素构成统计，供写作与审校流程固定核对。

## ADDED Requirements

### Requirement: 页面语法检查取消固定配图数量下限并支持 SVG 并列展示
`lib/lint-html.js` 与相关博客写作规范 MUST NOT 将"图片少于固定张数（如 3 张）"作为页面 lint 报错或发布硬阻断条件，且 MUST 将原生内联 `<svg>` 及 `.svg` 图片视为与 WebP 位图、Mermaid、JSXGraph 并列的合法视觉元素。

#### Scenario: 不足三张图的 AI 综述页可通过语法检查
- **WHEN** 对包含少于 3 张 `<img>`（例如 0 张位图但包含 Mermaid 或内联 SVG）的 AI 综述 HTML 页面运行 `node lib/lint-html.js <file>`
- **THEN** 脚本不输出配图数量不足的 Error，只要语法结构与 Frontmatter 合法即以退出码 0 通过

### Requirement: 单页检查自动统计并汇报页面元素构成
`lib/lint-html.js` MUST 提供页面元素统计函数并在跳过 `<pre>`、`<code>`、`<script>`、`<style>` 与 HTML 注释后准确统计单页的视觉与结构元素数量：位图图片（非 `.svg` 的 `<img>`）、SVG 图形（含 `.svg` 引用的 `<img>` 与非 UI 图标的内联 `<svg>`）、Mermaid 图表、JSXGraph/FunctionPlot 绘图、Admonition 提示块、Callout 块、知识框（`def-box` / `theorem-box` / `example-box` / `info-box` / `review-box`）、表格，以及正文 `#key#` 引用次数与 `.sources` 条目数。

#### Scenario: 统计内联 SVG 时自动排除 Admonition 装饰图标
- **WHEN** 页面包含 2 个带 `<svg class="icon">` 的 Admonition 提示块以及 1 个正文手绘 `<svg viewBox="...">` 示意图
- **THEN** 元素统计报告记录 `Admonition: 2` 且 `SVG: 1`，不将提示块内置小图标计入正文 SVG 插图数

#### Scenario: 代码示例与 HTML 颜色值不被误计入统计
- **WHEN** 页面在 `<pre><code>` 中示范 `<div class="callout">` 或在样式属性中出现 `#1a1028`
- **THEN** 元素统计不把代码块内的示例标记和属性内的十六进制颜色计入 `callout` 或正文 `#key#` 引用次数

### Requirement: 单页模式强制输出统计而批量构建保持精简输出
调用 `node lib/lint-html.js` 检查单个文件或显式传入 `--stats` 参数时，CLI MUST 在输出中附带该页的元素统计摘要（即使错误数与警告数均为 0）；在 `build.js` 等多文件批量调用且未指定 `--stats` 时，CLI MUST 保持原有精简汇总输出以兼容既有构建日志解析。

#### Scenario: 单页写完后执行语法检查与元素汇报
- **WHEN** agent 写完单篇 `src/pages/<slug>.html` 后运行 `node lib/lint-html.js src/pages/<slug>.html`
- **THEN** 终端除输出语法错误与警告结果外，始终打印该页的视觉元素（图片/SVG/Mermaid/绘图）、结构组件（Admonition/Callout/知识框/表格）和引用/来源统计数据

#### Scenario: 批量校验所有页面时保持构建日志精简
- **WHEN** `build.js` 运行 `node lib/lint-html.js src/pages/*.html`（多文件无 `--stats` 参数）
- **THEN** 仅汇总语法错误与警告，不逐页输出长统计条目

### Requirement: 写作与发布 skill 固定嵌入单页统计检查环节
`html-blog`、`blog-rules/references/publishing.md`、`blog-syntax` 以及各内容生产 skill MUST 将运行单页 `node lib/lint-html.js src/pages/<slug>.html` 并查看其汇报的元素统计列为每篇文章交付前的固定步骤。

#### Scenario: 检查写作规范中的交稿检查清单
- **WHEN** 阅读 `html-blog/SKILL.md` 或 `blog-rules/references/publishing.md` 的交付验证环节
- **THEN** 清单明确要求在单页写作或改写完成后运行单文件 `node lib/lint-html.js src/pages/<slug>.html` 并核对自动输出的页面元素构成统计，同时不再包含"至少 3 张图"的强制数量门槛
