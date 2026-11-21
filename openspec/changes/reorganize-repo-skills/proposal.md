## Why

本仓库的 `.agents/skills/` 目前包含 29 个 skill，在长期迭代后出现了四类结构性问题：通用工具与博客流程混杂（且与全局 `~/.agents/skills/` 及其他仓库存在重复）、多个核心规范之间存在直接冲突、大量引用仍指向已删除或废弃的脚本与路径，以及单页产出缺少统一的语法校验与元素构成统计。

具体来说，`compress-pdf`、`compress-video`、`scientific-svg` 和 `svg-animations` 属于跨项目通用工具，不应占据仓库级 skill 入口；同时，`blog-aliases` 与 `blog-categories`、`blog-images` 与 `blog-rules` 职责重叠。另一方面，多个上游 skill 仍要求填写被 `lib/lint-html.js` 判错的废弃 frontmatter 字段（`hub`、`categories`、`subcategory`）、使用失效的 `$@key$` 引用语法，或调用已失效的 `scientific-agent-skills`、`scholarly` 和 `Docling` 路径。

## What Changes

- **划清库内与全局边界并精简数量（29 → 23）**：
  - **BREAKING** 提升通用制图能力到全局 `~/.agents/skills/report-figures/`（整合跨项目仓库 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/` 的 §§1–7 与本库 `svg-animations` 的布局、碰撞检查和动画参考），删除库内 `scientific-svg` 与 `svg-animations`。
  - **BREAKING** 将 CyberVerse 本地的 `.agents/skills/report-figures/` 去重收口至全局 `~/.agents/skills/report-figures/`（CyberVerse 独有的输出落点保留在 `documentation/SKILL.md`），并在 Magpie Library `~/.config/magpie/library/skills/` 建立 `report-figures` 软链接，同时移除重复挂在库外的 `arxiv-paper-digest`。
  - **BREAKING** 将 `compress-pdf` 与 `compress-video` 降格为媒体清理管道内部参考文档，迁入 `.agents/skills/media-cleanup/references/` 并删除这两个独立 skill。
  - **BREAKING** 将 `blog-aliases` 并入 `blog-categories`，由 `blog-categories` 统一管理分类路径、翻译注册表、`aliases`、`sub_id` 与 Hub 别名规则，更新 `scripts/skill-evolution-hook.js` 并删除 `blog-aliases`。
  - **BREAKING** 将 `blog-images` 并入 `blog-rules`（迁移 `image_search.py` 并统一 `references/image-priority.md`），瘦身 `blog-syntax/references/images.md`（仅保留 HTML 排布与容器写法，删除重复优先级规则与无关的 DSP 第八讲页码表），删除 `blog-images`。
- **消除规则冲突与失效引用**：
  - 清除所有仍要求 `hub:`、`categories:`、`subcategory:`、`$@key$` 的过时规则（包括 `html-blog/capture.js` 与各类文章模板），统一对齐 `aliases: ["categories/..."]` 与 `#key#`。
  - 对齐科研检索与文档提取路径：移除已不存在的 `scientific-agent-skills`、`arxiv.py`、`scholarly`、`DDG/搜狗自动回退`、`fetch-arxiv-paper`、`Docling` 与硬编码代理 `127.0.0.1:7890`，统一路由到全局 `web-search`、`google-scholar`、`doc-intake` 与库内 `arxiv-paper-digest`。
  - 修复 `scripts/check-skill-paths.py` 报出的死路径、`historical-narrative` 内部 11 处断链、`html-blog` 与 `site-dev` 中错误的 `src/assets/` 路径，以及 `blog-drafts` / `course-notes` 的内部表述冲突。
- **更新 SVG 策略与单页自动检查统计**：
  - 将 SVG 纳入与 WebP 图片、Mermaid、JSXGraph 并列的常规视觉元素，撤销 `svg-animations` / `course-notes` 对手写 SVG 的禁止规则。
  - 移除 `lib/lint-html.js` 和各内容 skill 中"至少 3 张图"等固定图片数量下限，改为在单页写作完成后固定执行 `node lib/lint-html.js <page>` 并自动输出结构与元素统计报告（图片、SVG、Mermaid、交互图、Admonition、Callout、知识框、表格、引用与来源数）。

### 仓库 Skill 精简去向表（29 → 23）

| 原 Skill | 处置方式 | 目标位置 / 归属层级 |
|---|---|---|
| `compress-pdf` | 吸收后删除 | 并入 `.agents/skills/media-cleanup/references/compress-pdf.md` |
| `compress-video` | 吸收后删除 | 并入 `.agents/skills/media-cleanup/references/compress-video.md` |
| `scientific-svg` | 升级后删除 | 能力由全局 `~/.agents/skills/report-figures/` 承接 |
| `svg-animations` | 吸收后删除 | 布局、信号流与动画规则并入 `~/.agents/skills/report-figures/references/svg-layout-and-animation.md` |
| `blog-aliases` | 合并后删除 | 并入 `.agents/skills/blog-categories/SKILL.md` |
| `blog-images` | 合并后删除 | 并入 `.agents/skills/blog-rules/`（脚本与配图策略） |
| `blog-rules`, `html-blog`, `blog-syntax`, `blog-categories`, `blog-drafts`, `blog-search` | 保留并消冲突 | 第一层：博客基础规范与底层设施（6 个） |
| `read-article`, `academic-research`, `arxiv-paper-digest`, `deep-research`, `historical-narrative`, `course-notes`, `book-to-blog`, `github-repo-read` | 保留并消冲突 | 第二层：按输入源划分的内容生产管线（8 个） |
| `site-dev`, `site-design-language`, `media-cleanup` | 保留并更新 | 第三层：站点开发、视觉规范与运维清理（3 个） |
| `openspec-explore`, `openspec-propose`, `openspec-apply-change`, `openspec-update-change`, `openspec-archive-change`, `openspec-sync-specs` | 保留（注明边界） | 第四层：含博客内容门禁的 OpenSpec 流程（6 个） |

## Capabilities

### New Capabilities

- `page-lint-stats`: 单页 HTML 语法检查后的自动元素统计与无固定配图配额校验，覆盖 `lib/lint-html.js` 的元素计数逻辑、UI 图标过滤、单页/批量输出模式，以及写作完成后的强制调用流程。

### Modified Capabilities

- `skill-path-hygiene`: 在原有跨树路径可解析与镜像软链接要求之上，新增库内与全局 skill 职责边界、29 → 23 合并去重后的单一事实来源约束、消除失效科研检索路径与废弃 frontmatter 冲突，以及内部相对引用有效性要求。

## Impact

- **仓库内受影响文件**：`.agents/skills/` 下全部被保留与被删除目录（29 → 23）、`html-blog/capture.js` 与各模板文件、`scripts/skill-evolution-hook.js`、`lib/lint-html.js`、`tests/lint-html.test.js`。
- **全局与跨仓库联动**：新建全局 `~/.agents/skills/report-figures/`；清理 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/report-figures/`（将输出落点规则保留于 `CyberVerse/.agents/skills/documentation/SKILL.md` 并更新 `CyberVerse/pyproject.toml` 注释指针）；同步 `~/.config/magpie/library/skills/`（补充 `report-figures` 软链接并移除重复的 `arxiv-paper-digest`）。
- **构建与测试**：保留已有 `node tests/run.js` 回归测试套件与 `node build.js` 批量构建检查；单页语法检查增加统计输出但不破坏批量构建解析逻辑。
