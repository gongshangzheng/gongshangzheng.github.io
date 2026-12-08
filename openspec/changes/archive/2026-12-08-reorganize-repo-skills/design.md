## Context

仓库当前的 `.agents/skills/` 目录共有 29 个项目 skill，另有 15 个全局 skill 位于 `~/.agents/skills/`。跨树盘点与 `scripts/check-skill-paths.py`、实际 `lib/` 代码的交叉核对暴露出以下事实（背景动机见 `proposal.md`）：

1. **跨项目通用能力重复留在库内**：`/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/` 已经包含完整的科研制图能力（`render_mermaid.sh`、`svg_tools.py`、`cv-figure.mplstyle`、`figure_spec.py`、`editing-existing.md`、`svg-latex.md`），是本库 `scientific-svg` 的超集，仅第 8 节包含 CyberVerse 项目路径约定。`~/.agents/skills/` 尚未收录 `report-figures`。同时，本库的 `compress-pdf` 与 `compress-video` 实际只作为媒体清理流程的工具手册使用。
2. **库内存在可直接校验的规则与代码冲突**：[lib/lint-html.js](../../../lib/lint-html.js) 第 473 行已将 `categories`、`subcategory`、`subsubcategory`、`hub` 判为错误，但 8 个 skill 或模板仍将其列为必填或推荐字段。[lib/math.js](../../../lib/math.js) 第 78 行只解析 `#key#` 引用，而 `publishing.md` 和 `deep-research` 仍检查 `$@key$`。配图规则分散在 `blog-images`、`blog-rules/references/image-priority.md` 和 `blog-syntax/references/images.md` 三处，优先级、图注内容和分辨率要求互相矛盾。
3. **科研检索与提取指令滞后**：`academic-research` 和 `deep-research` 仍引用已删除的 `~/.agents/skills/scientific-agent-skills`、已废弃的 `arxiv.py` 与 `fetch-arxiv-paper`、已失效的 `scholarly`、已停用自动回退的 DDG/搜狗搜索、已移除的 `Docling`，以及硬编码端口 `127.0.0.1:7890`。
4. **单页脚本校验存在硬数量门禁且缺少元素统计**：`lib/lint-html.js` 中的 `lintAcademicSurveyImages()` 对 AI 综述强制检查 `<img` 数量 ≥ 3，且单文件 lint 通过时只打印一行结论，不向 agent 汇报本页的元素组成（图片、SVG、Mermaid、交互图、Admonition、Callout、知识框、表格、引用）。

## Goals / Non-Goals

**Goals:**

- 确立库内 `.agents/skills/` 与全局 `~/.agents/skills/` 的清晰职责分工：通用底层工具留在全局，博客工作流与规则留在库内，杜绝两边各自维护一套规范。
- 将库内 skill 从 29 个精简合并为 23 个，消除 `blog-aliases` / `blog-categories`、`blog-images` / `blog-rules` / `blog-syntax`、`compress-pdf` / `compress-video` / `media-cleanup` 之间的重叠。
- 完成跨仓库与全局索引去重：将泛化后的 `report-figures` 放到全局 `~/.agents/skills/report-figures/`，把 CyberVerse 的本地 `report-figures` 收口到全局并同步 `~/.config/magpie/library/skills/`。
- 清除所有违背 `lib/lint-html.js`、`lib/math.js` 与当前全局工具通道的过时指令、死路径及内部断裂引用，使 `scripts/check-skill-paths.py` 与内部相对路径扫描均零报错。
- 取消固定图片数量下限，确立 SVG 与 WebP 图片、Mermaid、JSXGraph 并列的地位，并在 `lib/lint-html.js` 中为单页检查增加自动元素构成统计。

**Non-Goals:**

- 不批量改写 `src/pages/` 下的历史存量文章（但要保证新统计功能与测试套件在全站页面上运行正常）。
- 不调整 `scripts/check-skill-paths.py` 已检查的 `.pi/skills` / `.Codex/skills` 镜像软链接机制，除非新增测试或修改引用其关联的名称映射（如 `scripts/skill-evolution-hook.js`）。
- 不手工编辑 Magpie 自动生成的路由缓存目录 `~/.gemini/config/skills/magpie-skills` 内部结构，而是操作其上游 `~/.config/magpie/library/skills/`。

## Decisions

### 1. 全局 `~/.agents/skills/` 与库内 `.agents/skills/` 边界划分

通用能力（跨仓库适用、不依赖 `src/pages/` 或 `media/` 结构）统一收口在全局 `~/.agents/skills/`，库内只保留指向全局 skill 的调用指针，不再复写代理排查、命令行参数或提取降级链细节。

| 能力域 | 归属位置 | 负责 Skill | 本库内如何对接 |
|---|---|---|---|
| 网络检索与学术数据库（Bing / deepxiv / S2 / OpenAlex / HF / Wiki / 代理诊断） | 全局 | `web-search` | 科研与调研 skill 直接调用其命令行与脚本，不在库内硬编码代理端口或退回列表 |
| Google Scholar 检索、被引与 BibTeX | 全局 | `google-scholar` | `academic-research` / `deep-research` 按需调用，禁止使用 `scholarly` |
| 文档解析、arXiv 源码资产、PDF 高清裁图、LaTeX 表格渲染 | 全局 | `doc-intake`、`mineru` | `read-article`、`course-notes`、`book-to-blog` 等统一调用 `doc_intake.py` |
| 科研/矢量制图、Mermaid 静态渲染、Matplotlib 数据图、SVG 布局与动画 | 全局 | `report-figures` | 本库删除 `scientific-svg` 与 `svg-animations`，写作需要绘制静态图或内联 SVG 时参考全局 `report-figures` |
| 真实浏览器操作与视觉质量检测 | 全局 | `ego-browser`、`impeccable` | `site-design-language` 引用 `~/.agents/skills/impeccable`（删去死路径 `~/.pi/agent/skills/impeccable`） |
| 通用 OpenSpec MCP 工具操作协议 | 全局 | `openspec-workflow` | 与库内 6 个博客定制 `openspec-*` skill 互补：`openspec-workflow` 管 `openspec_rules` / `openspec_task_editor` 工具用法，库内 `openspec-*` 管内容类「草稿先行 + 大纲审批」业务门禁 |
| 博客专属规范、内容管线、站点开发与清理 | 库内 | 保留的 23 个库内 skill | 在 `blog-rules/SKILL.md` 维护一份简短的「全局与库内边界速查」 |

关于全局 `report-figures` 的抽离策略：直接以 CyberVerse 现有 `report-figures` 的 `SKILL.md` 第 1–7 节、脚本及参考文件为蓝本复制至 `~/.agents/skills/report-figures/`，剔除 CyberVerse 专属的第 8 节路径表（改为泛化的输出目录说明，并修正 `cv-figure.mplstyle` 相对路径提示）；同时将本库 `svg-animations/SKILL.md` 中有价值的阶段化语义分解、通道布局（含 DSP 信号流图约定）、碰撞检查与 SMIL/CSS 动画规范整理为 `~/.agents/skills/report-figures/references/svg-layout-and-animation.md`，并彻底删除旧版"本博客禁止生成 SVG"限制。该方案优于保留两个库内 SVG skill，因为前者消除了工具跨项目漂移，同时保留了布局与动画的工程经验。

关于跨仓库与全局技能库同步（用户已拍板一并纳入）：
- **CyberVerse 去重**：在 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/documentation/SKILL.md` 中补全旧 `report-figures` 第 8 节的 CyberVerse 专属路径规则（`management/experiments/<topic>/<run>/assets/` 与 gitignored 的 `experiments/experiment-reports/`），把 `documentation/SKILL.md` 与 `CyberVerse/pyproject.toml` 中的指针更新为 `~/.agents/skills/report-figures/`，随后删除 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/`。
- **Magpie Library 同步**：在 `/Users/zhengxinyu/.config/magpie/library/skills/` 中新增 `report-figures -> /Users/zhengxinyu/.agents/skills/report-figures` 软链接，并移除重复放置在全局库中的仓库专属 skill 目录 `/Users/zhengxinyu/.config/magpie/library/skills/arxiv-paper-digest`（`~/.gemini/config/skills/magpie-skills` 由 Magpie 路由自动从上游 library 刷新，不手工改路由内部结构）。

### 2. 库内 Skill 合并精简（29 → 23）

合并原则是"单一职责 + 单一事实来源"，保留的 23 个 skill 按四层组织：

1. **第一层 · 博客基础规范与设施（6 个）**：`blog-rules`（跨流程规则、配图来源优先级与搜图/AI 兜底、标题风格、方法讲解、发布清单、OpenSpec 门禁）、`html-blog`（HTML 生成、模板、`capture.js` 与发布唯一入口）、`blog-syntax`（组件 HTML 语法、MathJax、Shortcode、JSXGraph/Mermaid 与图片标记写法）、`blog-categories`（分类体系、翻译注册表、`aliases`、`sub_id` 与 Hub 别名唯一真源）、`blog-drafts`（`drafts/` 草稿生命周期与分段共写）、`blog-search`（库内问答优先与检索脚本）。
2. **第二层 · 内容生产管线（8 个）**：`read-article`、`academic-research`、`arxiv-paper-digest`、`deep-research`、`historical-narrative`、`course-notes`、`book-to-blog`、`github-repo-read`。
3. **第三层 · 站点工程与运维（3 个）**：`site-dev`、`site-design-language`、`media-cleanup`（吸收 `compress-pdf` 与 `compress-video` 为 `references/compress-pdf.md` 和 `references/compress-video.md`）。
4. **第四层 · 博客定制 OpenSpec 流程（6 个）**：`openspec-explore`、`openspec-propose`、`openspec-apply-change`、`openspec-update-change`、`openspec-archive-change`、`openspec-sync-specs`。

备选方案是不删目录只改文本（保留 29 个），但 `blog-aliases` 与 `blog-categories` 同属 taxonomy 映射、`compress-pdf/video` 仅被 `media-cleanup` 和离线瘦身引用、`blog-images` 只是配图执行层。物理合并后可从根本上消除三套文档长期不同步的问题；为此需要同步更新 `scripts/skill-evolution-hook.js` 第 124 行（将 `blog-aliases` 映射从返回列表移除，只保留 `'blog-categories', 'site-dev'`）。

### 3. 单一事实来源消除规则冲突

- **Frontmatter 与 Hub 关联**：`lib/lint-html.js` 已禁用 `categories`、`subcategory`、`subsubcategory`、`hub`。所有 skill 与模板（含 `html-blog/templates/hub-template.html`、`github-repo-read/assets/source-analysis-chapter.html`、`read-article`、`course-notes`、`deep-research`、`blog-rules/references/publishing.md`）统一改用 `aliases: ["categories/..."]`，Hub 关联通过 Hub 页自身的 `categories/.../index` alias、`sub_id: 0` 与页面内 `chapter-nav` 实现。
- **引用语法**：统一采用 `#key#` 配合 `.sources` 中 `<li data-cite-key="...">`。清除 `publishing.md` 和 `deep-research` 中的 `$@key$`。
- **配图与制图分工**：
  - `blog-rules/references/image-priority.md` 负责**来源优先级、学术禁令（禁用 AI 生图，禁止非原始图冒充实验结果）、图注只写内容不写来源（来源放 `.sources`）与统一搜图/AI fallback 协议**（并将原 `blog-images/scripts/image_search.py` 迁至 `blog-rules/scripts/image_search.py`；AI 生图描述改用通用能力表述，不再写死单一工具名 `image-gen_generate-image`）。
  - SVG 与 WebP 图片、Mermaid、JSXGraph 在表达机制图/结构图时地位并列；当论文存在原始架构图/实验图时仍优先提取论文原图，需要重新绘制结构图、信号流图或动态示意时可直接选用内联 SVG（遵循 `report-figures`）或 Mermaid/JSXGraph，不再设置"禁止 SVG"或固定"至少 3 张图"。SVG 入正文采用写作与审校阶段的常规视觉自查（检查箭头、标签、边界与可读性），不再单独设置逐张预览确认的阻塞门禁（已由用户确认）。
  - `blog-syntax/references/images.md` 只负责 **HTML 标签写法、`.webp`/`.svg` 路径规范、多图 flex 并排**，移出优先级排序、手工 `pdftoppm -r 200` 教程和无关的 "DSP 第八讲 PDF 页码映射表"。
- **科研搜索与文档提取**：`academic-research`（含 `references/scholarly-search.md`、`phases/`、`subagents/`）与 `deep-research` 全部改指向全局 `web-search`（`deepxiv` / `s2.py` / `openalex.py` / Bing）、全局 `google-scholar`、全局 `doc-intake`（不再写死 `127.0.0.1:7890`、不再提及 `scientific-agent-skills`、`scholarly`、`arxiv.py`、`Docling`、`fetch-arxiv-paper` 或 DDG/搜狗自动回退），并保留仓库内 `arxiv-paper-digest` 的 `src/arxiv_search.py` 用于 arXiv 字段布尔检索。
- **内部叙事与路径清理**：
  - `blog-drafts/SKILL.md` 统一以 `read-article` `draft` 模式为主流论文草稿共写机制，将 `paper-note` 明确收口为"用户要求快读简记时的可选轻量模板"，删去 `Qoder` 残留。
  - `course-notes/SKILL.md` 明确区分"用户先写 `drafts/` 草稿作为输入"与"agent 禁止产出中间 `.org`/`.md` 笔记代替 HTML 发布"，同时删去自相矛盾的"禁止 SVG"条款与 `html-blog/references/syntax.md` 错误路径。
  - `historical-narrative/SKILL.md` 清理指向不存在 `references/` 和 `subagents/` 的 11 处断链，改指向实际存在的 `phases/`、`checks/`、`reviewers/`、`templates/` 文件，并移除未使用的旧文件 `reference/original-full.md`。
  - `html-blog/SKILL.md` 与 `site-dev/SKILL.md` 修正 `src/assets/css|js` 为实际目录 `assets/css|js`，移除失效的 `blog-syntax/references/publish.md` 引用、与 `blog-syntax` 重复的 Admonition SVG 大块代码，以及 `site-dev` 中已过时的分类文章数统计表（改为指向 `blog-categories`）。

### 4. `lib/lint-html.js` 单页语法检查与自动统计报告设计

在保留既有 frontmatter、块级标签配对、Shortcode 配对和图片格式校验的前提下，做以下改动：

1. **去除强制配图数量报错**：移除 `lintAcademicSurveyImages(raw)` 检查及错误项 `"Academic survey pages must include at least 3 source-first images"`。各写作 skill 中的"最低 3 张图"、"最低 1 张代码绘制图"、"零图片即失败"同步改为指导性建议或交由自动统计汇总观察，不再作为阻塞门禁。
2. **新增 `collectPageStats(raw)` 函数并导出**：
   - 先解析 frontmatter 分离正文 `body`；再依次剥离 HTML 注释 `<!--...-->`、`<pre>...</pre>`、`<code>...</code>`、`<script>...</script>` 和 `<style>...</style>` 块，避免代码块示例代码和注释干扰计数。
   - **视觉元素计数**（区分统计，并给出合计数）：
     - `images`：`<img\b[^>]*>` 标签中 `src` 不以 `.svg` 结尾的图片数。
     - `svgs`：内联 `<svg\b[^>]*>`（**排除** UI/提示图标：跳过带 `class="[^"]*\bicon\b[^"]*"` 的 `<svg>`，以及位于 `<div class="admonition-title">` 内的 `<svg>`，避免把 Admonition 自带的 334 处提示图标误算作插图）加上 `<img\b[^>]*src="[^"]+\.svg[^"]*"` 的数量。
     - `mermaids`：`{{<\s*mermaid\b` shortcode 数加上 `<div\b[^>]*class="[^"]*\bmermaid\b` 块数。
     - `plots`：`{{<\s*jsxgraph\b` 与 `{{<\s*functionplot\b` shortcode 总数。
     - `visualTotal`：`images + svgs + mermaids + plots`。
   - **结构组件与引用计数**：
     - `admonitions`：`<div\b[^>]*class="[^"]*\badmonition\b` 匹配数。
     - `callouts`：`<div\b[^>]*class="[^"]*\bcallout\b` 匹配数。
     - `boxes`：`<div\b[^>]*class="[^"]*\b(?:def|theorem|example|info|review)-box\b` 匹配数。
     - `tables`：`<table\b` 匹配数。
     - `citations`：将剥离上述代码块后的正文再去除 `<[^>]+>` HTML 标签和 `$$...$$` / `$...$` 块内文本中的非文本属性（只扫纯文本节点），统计符合 `lib/math.js` 同款正则 `/#([^#\n]+)#/g` 的引用标注次数，避免把 CSS 或属性里的 `#ffffff` 误算作引用。
     - `sources`：统计 `data-cite-key="` 出现次数。
3. **CLI 输出行为**：
   - 单文件模式（输入展开后 `files.length === 1`）或显式传入 `--stats` 参数时：无论该页是否有 error/warning，均固定打印一行/一段结构化统计摘要，例如：
     `📊 Stats (<rel>): 视觉总计 N（图片 A, SVG B, Mermaid C, 绘图 D） | 组件（Admonition E, Callout F, 知识框 G, 表格 H） | 引用 I 次 / 来源 J 条`
   - 多文件批量模式（如 `build.js` 调用 `node lib/lint-html.js src/pages/*.html` 且未传 `--stats`）：不逐页打印 Stats，保持现有 `build.js` 的错误解析与汇总格式完全兼容。
4. **单页写完即检闭环**：在 `html-blog/SKILL.md`、`blog-rules/references/publishing.md`、`blog-syntax/SKILL.md` 以及所有内容类 skill 的交付前步骤中，明确要求每写完或实质改写一篇 `src/pages/<slug>.html` 后立即执行 `node lib/lint-html.js src/pages/<slug>.html`，读取终端返回的错误与元素统计数据向用户或审核流程汇报。

## Target File Map

### 新增或迁移目标

- `~/.agents/skills/report-figures/`（新建全局目录）：`SKILL.md`、`scripts/`（源自 CyberVerse `report-figures`）、`assets/`、`references/editing-existing.md`、`references/figure-spec.md`、`references/matplotlib.md`、`references/svg-latex.md`、`references/svg-layout-and-animation.md`（合并自本库 `svg-animations`）。
- `~/.config/magpie/library/skills/report-figures`（新建软链接 → `/Users/zhengxinyu/.agents/skills/report-figures`）。
- `.agents/skills/media-cleanup/references/compress-pdf.md` 与 `compress-video.md`（吸收原同名 skill 内容）。
- `.agents/skills/blog-rules/scripts/image_search.py`（迁自 `blog-images/scripts/image_search.py`）。

### 删除的目录与重复副本

- 本仓库 `.agents/skills/` 中删除 6 个 skill：`.agents/skills/compress-pdf/`、`.agents/skills/compress-video/`、`.agents/skills/scientific-svg/`、`.agents/skills/svg-animations/`、`.agents/skills/blog-aliases/`、`.agents/skills/blog-images/`，外加过时单文件 `.agents/skills/historical-narrative/reference/original-full.md`（及空目录 `reference/`）。
- 跨仓库与全局库去重删除：`/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/`、`/Users/zhengxinyu/.config/magpie/library/skills/arxiv-paper-digest/`。

### 修改的仓库内与外部关联文件

- 代码与测试：`lib/lint-html.js`、`tests/lint-html.test.js`、`scripts/skill-evolution-hook.js`、`.agents/skills/html-blog/capture.js`。
- 外部仓库与全局关联：`/Users/zhengxinyu/code/CyberVerse/.agents/skills/documentation/SKILL.md`、`/Users/zhengxinyu/code/CyberVerse/pyproject.toml`。
- 基础规范层：
  - `.agents/skills/blog-categories/SKILL.md`、`references/subcategory-organization.md`（检查链接口径）
  - `.agents/skills/blog-rules/SKILL.md`、`references/image-priority.md`、`references/publishing.md`、`references/series-rules.md`、`templates/content-change/design.md`
  - `.agents/skills/html-blog/SKILL.md`、`references/tutorial-writing.md`、`templates/article-template.html`、`templates/algorithm-template.html`、`templates/hub-template.html`
  - `.agents/skills/blog-syntax/SKILL.md`、`references/images.md`、`references/component-selection-guide.md`
  - `.agents/skills/blog-drafts/SKILL.md`、`templates/paper-note.md`
- 工程与运维层：`.agents/skills/site-dev/SKILL.md`、`.agents/skills/site-design-language/SKILL.md`、`.agents/skills/media-cleanup/SKILL.md`。
- 内容生产管线层：
  - `.agents/skills/academic-research/`（`SKILL.md`、`references/scholarly-search.md`、`references/article-template.html`、`phases/phase0-1.md`、`phases/phase2.md`、`phases/phase4.md`、`phases/phase5-6.md`、`subagents/web-scan.md`、`subagents/read-article-collect.md`、`subagents/read-article-full.md`、`subagents/html-gen.md`）
  - `.agents/skills/read-article/`（`SKILL.md`、`phases/article-structure.md`、`phases/extraction.md`、`phases/html-writing.md`、`subagents/image-collection.md`、`subagents/review-completeness.md`、`subagents/review-html-format.md`、`references/article-structure-template.md`、`references/review-checklist.md`）
  - `.agents/skills/arxiv-paper-digest/SKILL.md`
  - `.agents/skills/deep-research/`（`SKILL.md`、`phases/investigation.md`、`phases/composition.md`、`phases/hub-page.md`、`phases/failure-paths.md`、`references/article-template.html`、`references/methodology_patterns.md`）
  - `.agents/skills/historical-narrative/`（`SKILL.md`、`references/article-template.html`、`phases/org-note.md`、`phases/media.md`、`phases/research.md`、`phases/html-writing.md`、`phases/publish.md`）
  - `.agents/skills/course-notes/`（`SKILL.md`、`phases/materials.md`、`phases/hub-page.md`、`phases/failure-paths.md`、`phases/composition.md`、`references/quality-standards.md`、`subagents/review-completeness.md`、`subagents/review-html-format.md`）
  - `.agents/skills/book-to-blog/`（`SKILL.md`、`phases/extraction.md`、`phases/composition.md`、`phases/publish.md`）
  - `.agents/skills/github-repo-read/`（`SKILL.md`、`assets/source-analysis-chapter.html`、`assets/source-analysis-hub.html`、`assets/source-analysis-single.html`、`phases/images.md`、`phases/blog.md`）

## Task Parallelism & Ownership

`tasks.md` 中的任务按**独占文件归属**设计，避免写者冲突：

- **阶段 2（代码先落地并单测）**：`2.1`（`lib/lint-html.js`）→ `2.2`（`tests/lint-html.test.js` + `node tests/run.js`），严格串行。
- **阶段 3（边界迁移与精简去重）**：`3.1`（全局 `report-figures` + 删库内 `scientific-svg`/`svg-animations`）最先完成；`3.5`（CyberVerse `report-figures` 去重与 Magpie Library 同步）依赖 `3.1` 全局 `report-figures` 就位，完成后可与 `3.2`–`3.4` 并行；`3.2`（`media-cleanup` + 删 `compress-pdf`/`compress-video`）、`3.3`（`blog-categories` + `skill-evolution-hook.js` + 删 `blog-aliases`）、`3.4`（`blog-rules` 配图部分 + `blog-syntax/references/images.md` + 删 `blog-images`）修改互不重叠的文件，可**并行推进**；阶段 3 全部完成后再进入阶段 4，保证新目录路径和合并后入口已经就位。
- **阶段 4（核心规范与工程 skill 消冲突）**：`4.1`（`blog-rules/SKILL.md`、`publishing.md`、`series-rules.md`、`design.md` 模板）、`4.2`（`html-blog` 含 `capture.js` 与模板、`blog-syntax/SKILL.md`）、`4.3`（`blog-drafts`、`site-dev`、`site-design-language`）文件无交集，可**三路并行**；阶段 4 完成后再进入阶段 5，确保下游管线引用的是定稿后的核心规范。
- **阶段 5（8 个内容生产管线消冲突）**：`5.1`（`academic-research`）、`5.2`（`read-article` + `arxiv-paper-digest`）、`5.3`（`deep-research`）、`5.4`（`historical-narrative` + `course-notes` + `book-to-blog` + `github-repo-read`）各自归属独立目录，可**四路并行**。
- **阶段 6（全量验收）**：`6.1`、`6.2`、`6.3` 依次或合并验证（只读校验不改源码），在阶段 5 全部完成后执行。

## Risks / Trade-offs

- **全局目录与仓库目录跨树修改** → `tasks.md` 明确将 `~/.agents/skills/report-figures/` 建好并核验全部内部相对路径后，再删除库内 `scientific-svg` 与 `svg-animations`，确保能力不出现空窗期。
- **Pre-existing dirty working tree**：当前仓库已有用户未提交的改动（如 `blog-categories/SKILL.md`、`build.js`、`agent-tutorial` 等）→ 执行阶段编辑 `blog-categories/SKILL.md` 时只做增量合并，禁止覆盖或回退用户现有修改。
- **HTML 页面元素统计正则误判**：页面正文里的代码块、HTML 注释、`<div class="admonition-title">` 内的图标 `<svg class="icon">` 以及属性里的十六进制颜色 `#fff` 都可能引发误计数 → 通过 `collectPageStats` 的"先剥离 `pre/code/script/style/comment`，再分别过滤 `.icon` 与 HTML 标签"策略解决，并在 `tests/lint-html.test.js` 用真实用例覆盖。
- **`.agents/skills/` 被 `githooks/post-commit` 与 `check-skill-paths.py` 监控** → 合并删除 `blog-aliases` 时同步更新 `scripts/skill-evolution-hook.js` 和 `scripts/check-skill-paths.py` 引用的全量文件，最终通过 `check-skill-paths.py` 返回码 0 验收。

## Open Questions

1. **SVG 入正文前是否保留用户确认门禁**：原 `blog-images` 要求"新增或修改 SVG 必须先展示预览、获用户明确确认后再插入正文"；在将 SVG 提升为常规并列制图方式后，是否保留这一逐张确认门禁，还是并入常规 `review` 阶段的视觉自查即可（本计划暂按"保留写作/审校阶段的视觉自查、不额外阻断单图插入"设计，不影响任务拆分，若需强门禁可在确认时说明）？
2. **CyberVerse 本地 `report-figures` 去重与 `magpie-skills` 索引同步**（均在本次 change 范围之外）：本次将泛化版 `report-figures` 放到全局 `~/.agents/skills/report-figures/` 后，后续是否顺带清理 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/`（仅保留 CyberVerse 第 8 节路径规则或改为指针），以及同步更新 `~/.gemini/config/skills/magpie-skills/SKILL.md`（补入 `doc-intake`、`google-scholar`、`impeccable`、`report-figures`，并移除库专属的 `arxiv-paper-digest`）？
