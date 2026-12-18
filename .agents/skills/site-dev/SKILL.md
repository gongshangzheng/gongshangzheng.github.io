---
name: site-dev
description: |
  静态博客站点开发指南。覆盖构建管线（build.js）、模板系统、shortcode 机制、
  processBody 替换规则、frontmatter 格式、布局规则、搜索系统、taxonomy 系统、
  测试规范、主题系统和 GitHub Actions 部署。
  用于修改构建逻辑、调试模板、新增 shortcode、修改 lib/ 模块或排查构建错误。
  触发词：build.js、构建、shortcode、模板、lib/、site build、构建错误、测试。
---
## Python 环境

需要运行 Python 脚本或安装 Python 包时，默认使用全局虚拟环境：

- Python: `~/.venv/bin/python`
- Pip: `~/.venv/bin/pip`

除非用户明确要求使用其他环境，或正在检查系统 Python，否则不要使用裸 `python`、`python3`、`pip` 或 `pip3`。

# Static HTML Blog Generator — Site Development Guide

纯 HTML/CSS/JS 静态博客生成器。无框架运行时，构建脚本用 Node.js 把 Markdown 和预渲染 HTML 编译成 GitHub Pages 站点。

---

## 强制规则

1. **每次修改 lib/ 或 src/ 后必须跑测试**：`node tests/run.js`，全部测试全绿才能继续
2. **修改行为必须同步更新测试**：改了 lib/ 里的函数行为，对应 tests/ 里的断言必须一起改，不许留红灯
3. **不许留 debug 脚本**：调试完删除临时脚本，不要 commit `debug-*.js`
4. **构建验证**：改完后跑 `node build.js` 确认无报错，build.js 自带 pre-build 测试门禁
5. **一次性迁移/清理不要写进长期构建脚本**：如迁移 `assets/images`、清理旧产物目录、批量修正历史文件等，只能用临时脚本或一次性命令完成；完成后删除临时脚本。`build.js` 只保留每次构建都必须执行的长期通用逻辑。
6. **交付前检查无关 diff**：执行 `git status --short` 和 `git diff --stat`。如果出现 `.cache`、`public/`、大量图片删除、无关历史文章批量变化等与当前任务无关的改动，先还原或向用户说明，禁止混入本次提交。

---

## 架构

```
build.js              # 入口：tests → clean → copy → collect → build
preview.js            # 本地预览服务器（监听 src/lib/assets/data + 查询参数与路径安全校验）
lib/
  config.js               # CONFIG, PATHS, RECENT_COUNT
  parser.js               # parseFrontmatter (YAML/TOML), parseListField, render
  generator.js            # 聚合生成器入口（委托 lib/generators/*）
  generators/             # articles.js, feeds.js, meta.js, page.js, post-graph.js, post-list.js, scripts.js, taxonomy-pages.js, transform.js
  taxonomy.js             # 分类路径解析与翻译注册表
  article-slugs.js        # 中文标题转拼音 slug 注册表
  lint-html.js            # Frontmatter/HTML/Shortcode/图片格式校验，单页模式自动输出元素构成统计
  math.js                 # LaTeX 公式与 #key# 引用预处理
  replace.js              # processBody (wiki/arxiv/github links), processShortcodes
  toc.js                  # processHeadings, buildTocHtml, buildTocSidebar, buildTocTree
  plot-assets.js          # buildPlotAssets, injectPlotAssets — functionplot/jsxgraph 资产注入
  shortcodes/plots.js     # functionplot / jsxgraph shortcode 处理
  slides.js               # 独立横向幻灯片构建
  reports.js              # link-only 报告页构建（src/reports/<slug>/index.html，见 docs/REPORTS.md）
  canvas/jsoncanvas.js    # JSON Canvas 渲染核心（浏览器 runtime 内嵌 + Node 预渲染共用，见 docs/REPORTS.md）
  media-images.js         # media/images 资源收集与转换；srcset 候选来源（清单 vs public/）
  build-cache.js          # sha1/statSignature、目录签名、build-manifest.json 读写
  build-fingerprint.js    # 全局指纹：模板/lib/config/三张 data 注册表 → combined，决定整站是否重建
  utils.js                # copyDir, walkDir, writePublic（临时文件 + renameSync 原子写入）
src/
  reports/                # link-only 报告页源码（<slug>/index.html + 可选 assets/；_template/ 与 ./_ 开头目录跳过；不进任何列表）
  templates/
    _base.html            # <base href>, Tailwind CDN, Prism.js, 字体, CSS
    _header.html          # 导航栏 + 移动端 TOC drawer + 搜索框 + back-to-top 浮标
    _footer.html          # 页脚（不含重复 #back-to-top）
  media/                  # 媒体（新建媒体放这里，页面用 media/... 相对路径引用）
  pages/                  # 博客源页面（*.html / *.md）
  presentations/          # 独立网页 PPT 源码（<slug>/index.html + images/，直拷至 public/presentations/，可通过 frontmatter `ppt` 链接）
  slides/                 # 独立幻灯片源码
assets/
  css/
    modules/              # 全站样式模块源文件；构建时合并为 public/assets/css/hugo-theme.css
    plots.css             # functionplot / jsxgraph 样式
    slides.css            # 幻灯片样式
  js/                     # 站点前端运行时脚本（dark-mode, search, citation, toc 等）
public/                   # 构建输出（git deploy 目标，CI 自动生成）
tests/
  run.js                  # 测试运行器（自动发现 tests/*.test.js）
  *.test.js               # generator / lint-html / parser / perf-budget / post-graph-db / replace / slides / taxonomy-alias-redirect / toc / build-fingerprint
  repo-invariants.test.js # 仓库级不变量：相对 media 引用为 0、旧仓名不回流、Mac 路径只减不增（债单在 data/known-*.txt）
  properties.test.js      # 性质测试：frontmatter 与行尾无关、slug 唯一、清单形状（对应历史复发过的坏法）
```

---

## 响应式图片（srcset）

`enhanceImgTags` 为每张 `<img>` 写 `width`/`height`（消灭 CLS）与 `srcset`/`sizes`，候选来源按以下优先级择一：

1. **`data/media-variants.json`（长期方案）**：`仓库路径 → [已发布档位]`，由变体脚本写入、随派生图同一次提交发布。清单内容参与全局指纹（见「增量构建与全局指纹」），所以「只发布派生图、不改正文」也会让全部页面重建。清单命中的路径输出**自有 CDN 绝对 URL**，host 与 ref 直接取自 `src`（当前 `@main`），因此一条 `<img>` 里不会混两个 ref。构建只读清单，不探测网络。文件缺失/损坏/非对象一律读成空清单，构建行为退回到第 2 条。
2. **`publicDir`（过渡期）**：清单未覆盖的路径，才回到「派生图文件真实存在于 `public/` 才声明」的站点侧 `media/...w960.webp` 候选。这是 3 个页面（`agent-tutorial`、`determinant-linear-algebra`、`kv-cache-fundamentals`）当前的来源，不要为了「干净」删掉。

共同约束：档位由 `plannedVariantWidths(dim, widths)` 决定（原图更宽才出档），同一档位不重复，原图始终作为上界候选，`sizes` 固定为 `IMG_SIZES`。矢量 `.svg`（含 `.drawio.svg`）在 `lib/media-images.js` 中不生成位图派生档位与 `srcset`。基于这一构建行为，`scripts/check-perf-budget.js` 在检查超过 `1600px` 的 `<img>` 时豁免 `.svg` 文件，对其余位图继续强制要求多档 `srcset`。测试用 `MEDIA_VARIANTS_FILE` 指向 fixture 清单，见 `tests/media-srcset.test.js`。

---

## 构建流程

```bash
node build.js          # 完整构建（自动先跑测试）
node tests/run.js      # 仅跑测试
FORCE_BUILD=1 node build.js  # 跳过测试强制构建（仅紧急用）
```

**build.js 流程**：
1. `runTests()` — 全部回归测试门禁
2. `rm public/` — 清理旧构建
3. `convertMediaImagesToWebP()` — 把 `media/images/` 里的 PNG/JPG/PDF 用 `cwebp` 转成 WebP 并改文章引用，转换成功后删掉原文件；`originals/` 子目录被显式跳过，用来留原图。
4. `copyDir(assets)` — 复制 `assets/` 下 CSS/JS/图标到 `public/assets/`，跳过 `css/hugo-theme.css`、`css/css-manifest.json` 与 `css/modules/`
5. `copyDir(PATHS.media → public/media)` — 只复制页面实际引用的媒体（`scanReferencedMedia()` 扫描 `src/pages` 与 `src/reports` 的 `src`/`href`/`poster`/`data-drawio` 等 `media/…` 引用，加 `readMediaKeepList()` 的白名单）；`media/` 不存在时空转。旧版本按目录全量复制，7696 个文件里 5956 个没有任何页面指向
6. `collectPosts(rawByFile)` — 遍历 `src/pages/` 收集文章元数据，并缓存全文供后续步骤复用（`writePublic` 采用 `fs.renameSync` 原子写入）
7. `buildArticles()` — 为每篇文章生成完整 HTML（frontmatter → hero → body（含 `.ch fade-in` 归一化）→ TOC → meta → footer → sidebar；shortcode 依赖由 `lib/config.js` 的 `SHORTCODE_DEPS` 驱动，无 `lib/shortcode-deps.js`）
8. `buildReports()` — 构建 `src/reports/<slug>/index.html` → `public/reports/<slug>/index.html`，并把报告本目录 assets 原样复制；报告复用 buildArticles 管线（`onlyFiles` + `forceArticle` + `onOutputPath` 三个选项），但永不进入首页/posts/RSS/taxonomy/search/post-graph。构建后由 `buildReportsIndex`（同文件）从各报告 frontmatter 生成 link-only 目录页 `public/reports/index.html`（`/reports/`，经 `assemblePage` 同模板渲染，按 date 新→旧；无报告时显示「暂无报告」），同样不进任何列表与导航
9. `buildPostsPage()` — 生成 `posts.html` 列表页
10. `buildTaxonomyPages()` — 生成 `tags/` 与多层 `categories/` 索引页
11. `buildSearch()` — 生成 `search-index.json`（客户端搜索用）
12. `buildIndex()` — 生成 `post-index.json`（slug → title 映射）
13. Post-build lint：`node lib/lint-html.js src/pages/*.html` 批量校验（单页模式可输出元素构成统计）

---

## 增量构建与全局指纹

构建靠 `.cache/build-manifest.json` 复用旧产物：每页存 `sourceHash`（正文原文的 sha1），全局存一个 `globalFingerprint`。两者任一变化，该页才重建。

全局指纹由 `lib/build-fingerprint.js` 的 `buildGlobalsFingerprint()` 计算，输入按固定顺序拼接后取 sha1（**顺序参与哈希**，重排会让所有既有缓存失效一次）：

| 输入 | 字段 | 为什么进指纹 |
|------|------|--------------|
| `src/templates/**` | `templatesHash` | 模板决定整页骨架 |
| `lib/*.js` | `libHash` | 生成器逻辑决定输出 |
| `config.json` | `configHash` | 站点配置决定导航/排序 |
| `data/taxonomy-slugs.json` | `taxonomyRegistryHash` | 分类 slug 进 URL |
| `data/article-slugs.json` | `articleRegistryHash` | 文章 slug 进 URL |
| `data/media-variants.json` | `variantManifestHash` | srcset 候选来源；不改正文也必须重写页面 |

约定：这些文件都是提交在仓库里的文本，按**原文内容**哈希（不做 JSON 归一化），不看 mtime；文件不存在时贡献空串 `''`（因此「文件缺失」与「空文件」指纹不同，多付一次重建，与既有注册表语义一致）。新增同类输入时往 `lib/build-fingerprint.js` 的 `DATA_REGISTRIES` 末尾追加，并同步 `tests/build-fingerprint.test.js`。

---

## Generator 核心函数（lib/generator.js）

| 函数 | 用途 |
|------|------|
| `renderPostList(posts)` | 渲染文章卡片列表 HTML |
| `loadTemplate(templatesDir, name)` | 加载 src/templates/ 模板 |
| `processIncludes(content, templatesDir)` | 处理模板 include |
| `assemblePage(templatesDir, contentHtml, context)` | 组装完整页面（header + content + footer） |
| `buildHero(fm)` | 根据 frontmatter 构建 hero 区域 |
| `estimateReadingTime(html)` | 估算阅读时长 |
| `transformLatex(bodyHtml)` | LaTeX 公式预处理 |
| `transformMarkdownTables(bodyHtml)` | Markdown 表格转 HTML |
| `extractFirstDiv(html, className)` | 提取指定 class 的首个 div（如 `.stats`） |
| `formatDateTime(val)` | 日期格式化 |
| `taxonomySlug(name)` | 分类/标签 slug 化 |
| `categoryUrl(category)` | 分类 URL 生成 |
| `subcategoryUrl(category, subcategory)` | 子分类 URL 生成 |
| `buildCategoryBreadcrumb(cats, subcat)` | 分类面包屑导航 |
| `buildArticleMeta(fm, bodyHtml)` | 文章元信息栏（标签、日期、阅读时长） |
| `buildPdfJsScript()` | PDF.js 渲染脚本 |
| `buildArticleFooter(fm)` | 文章底部 footer（分类面包屑、相邻文章导航） |
| `buildArticles(paths, allPosts, buildContext, recentCount)` | 批量构建所有文章页 |
| `buildPostsPage(paths, allPosts, buildContext)` | 构建文章列表页 |
| `buildTaxonomyPages(paths, allPosts, buildContext)` | 构建 tags + categories 索引页 |
| `buildSearch(paths, allPosts)` | 生成 search-index.json |
| `buildIndex(paths, allPosts)` | 生成 post-index.json |

---

## 源文件类型

| 扩展名 | 处理方式 |
|--------|---------|
| `.md`  | marked.parse → processShortcodes → processBody |
| `.html`| 原样透传 → processShortcodes → processBody |

两种文件共享后续管线：fade-in 注入 → processHeadings → extractFirstDiv → 布局组装。

---

## Shortcode 系统

`processShortcodes()` 在 `lib/replace.js` 中实现，`lib/shortcodes/plots.js` 处理绘图类 shortcode。

| Shortcode | 语法 | 用途 |
|-----------|------|------|
| `bg` | `{{< bg yellow >}}text{{< /bg >}}` | 彩色背景高亮 |
| `details` | `{{< details summary="标题" >}}内容{{< /details >}}` | 可折叠块 |
| `bilibili` | `{{< bilibili BV1xx411c7 >}}` | B 站视频嵌入 |
| `youtube` | `{{< youtube dQw4w9WgXcQ "标题" >}}` | YouTube 视频嵌入 |
| `video` | `{{< video "url.mp4" >}}` | 本地视频播放器 |
| `docref` | `{{< docref "path.pdf" page=12 title="标题" >}}` | 轻量课件引用卡片（同上，走 CDN） |
| `docpage` | `{{< docpage "path.pdf" page=12 title="标题" >}}` | 沉浸式 PDF 页面渲染（`mediaUrl()` 把相对路径与 `/media/…` 一并展开成自有 CDN 绝对 URL） |
| `docpages` | `{{< docpages "path.pdf" pages="2,4-6" title="标题" >}}` | 多页 PDF 渲染 |
| `mermaid` | `{{< mermaid >}}graph TD...{{< /mermaid >}}` | Mermaid 流程图（库为本地 vendored `assets/js/mermaid.min.js`，`config.json` 的 `shortcode_deps.js` 引用、无 CDN 条目；2026-12-10 起，CDN 阻塞曾导致整页空白） |
| `functionplot` | `{{< functionplot title="..." height="300" >}}JS{{< /functionplot >}}` | 数学函数图 |
| `jsxgraph` | `{{< jsxgraph title="..." height="300" >}}JS{{< /jsxgraph >}}` | 交互式几何图 |

---

## processBody 替换规则

`processBody()` 在 `lib/replace.js` 中实现，处理以下内联语法：

| 语法 | 替换为 |
|------|--------|
| `==text==` | `<mark>text</mark>` 高亮文字 |
| `[[arxiv 2401.1234]]` | arXiv 论文链接 |
| `[[arxiv 2401.1234 pdf]]` | arXiv PDF 链接 |
| `[[github user/repo]]` | GitHub 仓库链接 |
| `[[google 搜索词]]` | Google 搜索链接 |
| `[[wiki Title]]` | Wikipedia 链接（默认 en） |
| `[[wiki Title.zh]]` | 中文 Wikipedia 链接 |
| `[[wiki Title.en]]` | 英文 Wikipedia 链接 |
| `[[slug\|显示文字]]` | 站内文章链接（xref 解析） |
| `[[slug#anchor]]` | 站内文章锚点链接 |
| `[[D-...]]` | 隐藏元素（display:none） |
| `[[file.png 宽度\|说明]]` | wiki 风格图片 |
| 行首 `·` | 无序列表项 |

---

## Frontmatter

三种格式：

```yaml
# YAML
---
title: "标题"
date: 2025-01-01
tags: [AI, History]
mathjax: true
---
```

```toml
# TOML 单行
+++ title = "标题" date = 2025-01-01 tags = [AI, History] +++

# TOML 多行
+++
title = "标题"
date = 2025-01-01
+++
```

关键字段：title, date, created_at, updated_at, tags, aliases, sub_id, description, pin, mathjax, page_style, hero_title, hero_sub, hero_tagline, audio_src, draft, toc, notify（`categories`/`subcategory`/`subsubcategory`/`hub` 为历史废弃字段，`lib/lint-html.js` 会报 error）。`pin: true` 会让文章进入首页 Pinned 置顶区。

---

## 布局规则

文章页面（非 index/about）的核心布局逻辑在 `buildArticles` 里：

1. `extractFirstDiv(bodyHtml, 'stats')` — 提取 `.stats` div（年表页面的统计栏）
2. 检查剩余内容是否以 `<div class="wrap">` 开头（hasSourceWrap）
3. **hasSourceWrap=true**：stats 放 wrap 外，meta 和 footer 插入 wrap 内部
4. **hasSourceWrap=false**：stats 放 wrap 外，整个 body+meta+footer 包在新生成的 `.wrap` 里
5. footer（含 `<hr>` + 分类面包屑 + 相邻文章导航）始终在 `.wrap` 内部

---

## 搜索系统

**构建端**：`buildSearch()` 生成 `search-index.json`，包含所有文章的 title, description, created_at, tags, categories, subcategory, url。

**客户端**：`dark-mode.js` 实现搜索下拉框：
- 点击搜索按钮或 `Cmd/Ctrl + K` 打开
- 输入关键词 → 客户端过滤 `search-index.json` → 显示匹配文章
- 支持键盘导航（↑↓ + Enter）

**辅助索引**：`buildIndex()` 生成 `post-index.json`（仅 title + slug，用于站内链接解析）。

---

## 分类体系

全站分类体系、路径规范、翻译注册表、`aliases` 索引页替换与 `sub_id` 排序规则统一维护在 [blog-categories skill](../blog-categories/SKILL.md)（不要在本文件重复抄录分类计数表）。文章归类一律使用 frontmatter `aliases: ["categories/..."]`，禁止填写已废弃的 `categories`、`subcategory`、`subsubcategory`、`hub` 字段。

---

## 已修复的关键 Bug（回归测试覆盖）

| Bug | 根因 | 修复方式 |
|-----|------|---------|
| 页面内容 3x 重复 | `String.replace('</head>', injectStr)` 中 injectStr 含 `</head>` | 改用 `indexOf + slice` |
| 双层 wrap div | extractFirstDiv 后 body 里残留 wrap | hasSourceWrap 检测 |
| TOML 多行 body 提取为空 | `lines2.slice(bodyIdx+1)` 计算错误 | 改用 `indexOf('+++', ...)` + substring |
| extractFirstDiv 找不到带属性的 div | 搜索 `<div class="stats">` 不匹配 `<div class="stats" id="x">` | 搜索 `class="stats"` 不带 `>`，单独找 `>` |
| article-footer 在 wrap 外 | hasSourceWrap 分支把 footer 追加到 wrap 的 `</div>` 之后 | lastIndexOf('</div>') 定位并插入 |
| MathJax 配置被 CDN 覆盖 | CDN `<script>` 在 `window.MathJax` 配置之前 | 调换顺序：config 先，CDN 后 |
| 亮色模式代码文字看不见 | prism-tomorrow 是暗色主题，亮底浅字 | `html:not(.dark) pre code { color: #24292e !important }` |
| 整页空白（JS 被墙/失败时正文不可见） | `.fade-in { opacity: 0 }` 无条件隐藏正文，揭示依赖 `runtime.bundle.js` 的 IntersectionObserver；页头阻塞脚本卡住时 `visible` 永不加上 | 隐藏态改为 `.js-reveal .fade-in`（`assets/css/modules/layout.css`），`src/templates/_base.html` 的 `<head>` 首行内联脚本加 `js-reveal` 类；无 JS 时正文直接可见（回归测试在 `tests/reports.test.js`） |

---

## 测试约定

`node scripts/check-perf-budget.js --check` 按 gzip 体积检查构建产物：普通 HTML 页上限 40 KB（40,960 字节，2% 迟滞带），首页 15 KB，模板 12 KB。`data/perf-heavy-pages.txt` 中的正文特重页低于预算的 98% 时须移除豁免；模板开销仍须达标。

- 测试文件在 `tests/*.test.js`，由 `node tests/run.js` 自动发现并运行
- `lint-html.test.js` 覆盖 Frontmatter、标签/Shortcode 闭合、图片格式，以及单页/批量模式下的 `collectPageStats` 元素统计
- `toc.test.js` 和 `parser.test.js` 直接 require `lib/` 模块；`replace.test.js` 为自运行式
- `processHeadings` 用一个合并正则按**文档顺序**同时处理 `.ch-title` / `.ch-subtitle` / `.section-title` 与 `h2–h6`，headings 数组就是文档顺序
- `processHeadings` 的**标签归一**与 **TOC 层级**分开算：标签上移到「第一个正文标题 = h2」以满足大纲不跳级；TOC 层级另算——页面用 `.ch-title` 当章（本身 level 2）时正文标题从 level 3 起（`tocLevelFor`），否则会被压成 level 2、与章标题撞级而让目录平铺。计算偏移前先剔除 `info-box`/`sources` 等容器，否则卡片里的 h3 会把整页 h3 压到 level 2。回归测试在 `tests/toc.test.js` 的两个 `sources box` / `h4 sections` 用例
- slugify 保留大小写（`Section` 不是 `section`）
- 新增功能必须加对应测试

---

## 主题系统

- CSS 变量驱动：`:root` 定义亮色，`html.dark` 覆盖为暗色
- 默认暗色（`<html class="dark">`），dark-mode.js 读取 localStorage 切换
- Tailwind CDN（darkMode: 'class'），Prism.js tomorrow 主题
- 字体：LXGW Marker Gothic（标题）+ 朱雀仿宋（正文），通过 `<link>` 标签加载

---

## 部署

- GitHub Actions → Pages artifact 直接部署（**不再维护 `gh-pages` 分支**）
- 线上地址：https://gongshangzheng.github.io/
- `config.json` 里 `base_url: "/"` 对应根路径 GitHub Pages
- 站点标题："Thus Spoke Zachary"，作者 "Xinyu ZHENG"

### 自动编译上传流程

```
修改文件 → git push origin main → GitHub Actions 触发 → build → 上传 Pages artifact → deploy-pages 发布
```

**触发条件**：`.github/workflows/deploy.yml`
- `on.push.branches: [main]` —— 每次 push 到 main 自动触发
- `workflow_dispatch` —— 支持手动触发

**工作流步骤**：
1. Checkout 代码（`fetch-depth: 1`）
2. Setup Node.js 20 + npm 缓存
3. `npm ci --prefer-offline`
4. 只有本次 push 改了图片时才安装依赖并校验新图边距
5. `npm run build`
6. （已取消）曾经在部署里校验图床派生图与清单一致的那一步，随 2026-12-09 撤销 CDN 迁移一起移除，派生图改由 build 生成。
7. `npm test`
8. `upload-pages-artifact` 上传 `public/`
9. `deploy-pages` 发布

**重跑失败的部署（坑）**：`gh run rerun --failed` 会让整个 job 重新执行一次，**包括上传**，于是同一个 run 里出现两个同名 `github-pages` 工件，`deploy-pages@v4` 会以 `Multiple artifacts named "github-pages" were unexpectedly found` 拒绝。正确做法是先删干净工件再全量重跑：

```bash
RID=<run-id>
for id in $(gh api repos/gongshangzheng/gongshangzheng.github.io/actions/runs/$RID/artifacts --jq '.artifacts[].id'); do
  gh api -X DELETE repos/gongshangzheng/gongshangzheng.github.io/actions/artifacts/$id >/dev/null
done
gh run rerun $RID          # 全量重跑，不要用 --failed
```

正常一次的耗时约 42s（2026-12-08 实测：`13:56:37 → 13:57:19`）。

**本地验证**（push 前建议执行）：
```bash
node build.js       # 编译 + 测试
npm run serve       # 本地预览（preview.js --watch，端口 4000，监听 src/lib/assets/data 与根配置，支持查询参数与路径边界校验）
npx serve public    # 纯静态预览（无热重载，备选）
```

**注意**：`public/` 由 CI 自动生成，不要手动修改后提交到 main。改源码 → push → 等 Actions 绿勾 → 线上自动更新。
