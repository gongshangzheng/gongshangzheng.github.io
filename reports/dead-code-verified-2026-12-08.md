# 死代码与一次性脚本核实（2026-12-08）

## 引用方

- 死代码盘点：`reports/dead-code-2026-12-08.md`（模块图）
- 本文件：CSS 死类与一次性脚本，用单次扫描的 token 计数判定。

## 模块图结论

70 个 JS 文件、14,476 行；按 require/import 建图后**没有死模块**——唯一无人 import 的 `lib/lint-html.js` 是 `npm run lint` 的入口。
第一版盘点报「27 个孤儿 5,677 行」是错的：依赖解析把 require 解析成绝对路径却与相对键比较，全部误判。

## 疑似死 CSS 类：34 个（token 计数 ≤1，即只在 CSS 定义处出现）

`cat-count`，`douban_item--date`，`douban_item--excerpt`，`douban_item--image`，`douban_item--meta`，`douban_show`，`edgeLabel`，`empty-mark`，`imp-arrow`，`imp-axis`，`imp-axis-head`，`imp-axis-label`，`imp-base-dot`，`imp-label`，`imp-shaft`，`imp-tick`，`imp-tick-label`，`impulse-svg`，`impulse-svg-wrap`，`meta-tags`，`ppt-ref`，`sub-count`，`sub-label`，`taxonomy-tone-amber`，`taxonomy-tone-blue`，`taxonomy-tone-cyan`，`taxonomy-tone-green`，`taxonomy-tone-neutral`，`taxonomy-tone-purple`，`taxonomy-tone-rose`，`taxonomy-tone-teal`，`toc-h3`，`toc-h4`，`todo`

## 需要二次确认的类：68 个（token 计数 2–3，可能是 JS 拼接或数据生成）

`anchor-icon`，`britain`，`cat-name`，`category-breadcrumb`，`category-breadcrumb-current`，`category-breadcrumb-sep`，`category-browser-bar`，`category-browser-list`，`category-file-link`，`china`，`cite-popover-key`，`cite-popover-muted`，`cite-popover-text`，`cite-reference`，`cite-reference-highlight`，`doc-pages`，`doc-ref-page`，`doc-ref-source`，`douban_item`，`douban_item--title`，`europe`，`float-music`，`googleslides-embed`，`hub-callout`，`innerlink-card`，`is-visible`，`japan`，`jump-internal`，`jxgbox`，`lite-youtube-iframe-container`，`mermaid-d--dark`，`mermaid-dual`，`mobile-toc-header`，`nodeLabel`，`period-link`，`post-graph-canvas`，`post-graph-empty`，`post-graph-tooltip`，`reading-time`，`result-date`，`search-dropdown-inner`，`search-input-wrap`，`search-kbd`，`search-meta`，`search-wiki`，`site-nav`，`slides-error`，`slides-frame`，`slides-page`，`slides-presentation`，`slides-title`，`subcat-heading`，`tagline`，`taxonomy-card-head`，`taxonomy-chip-sm`，`taxonomy-desc`，`taxonomy-empty`，`taxonomy-grid`，`taxonomy-heading`，`taxonomy-hero`，`taxonomy-icon`，`taxonomy-index`，`taxonomy-subgrid-nested`，`taxonomy-title`，`taxonomy-title-wrap`，`toc-main-section`，`toc-section`，`toc-title`

## 一次性迁移脚本

| 除自身外被引用 | 行数 | 文件 |
|---:|---:|---|
| 0 | 204 | `scripts/migrate-to-alias-paths.py` |
| 0 | 326 | `scripts/migrate-to-deep-paths.py` |

## 二次核实：以构建产物为准

把 `public/**/*.html`（58MB 语料）当作「实际渲染」基准，再与 `templates/`、`lib/`、`assets/js/` 合并，重新统计 CSS 类：

- CSS 定义类名 306 个，产物+模板+JS 完全不出现的 38 个
- 其中 **`nodeLabel`、`edgeLabel`（mermaid.css）不能删**：这两个类由 mermaid 运行时生成到 SVG 上，静态语料里当然看不到。这类「第三方库运行时打上的类名」是 CSS 死类判定的主要陷阱
- 其余 36 个按模块分布：`douban_*` 7 个（豆瓣收藏卡，页面已不用）、`imp-*`/`impulse-svg*` 11 个（脉冲示意图）、`cat-*`/`sub-*`/`icon-item`/`empty-mark` 8 个（hero 卡）、`nav-music-btn`/`nav-toc-btn`/`toc-h3`/`toc-h4`/`innerlink-card`/`period-link`/`ppt-ref`/`todo`/`meta-tags`/`lite-youtube-iframe-container` 各 1–2 个

删除这 36 个属于**视觉变更**，按项目规定必须构建后用 impeccable 检测器复核至少 3 个代表页面，因此不在本轮执行。

## 本轮已删

| 行数 | 文件 | 依据 |
|---:|---|---|
| 204 | `scripts/migrate-to-alias-paths.py` | 一次性迁移（frontmatter → aliases），迁移早已完成，全仓无引用 |
| 326 | `scripts/migrate-to-deep-paths.py` | 一次性迁移（2 级 → 3 级分类路径），同上 |

删除后 `node build.js` 退出码 0，`node tests/run.js` 298/298。
