---
name: blog-rules
description: |
  博客系列文章规则、配图来源优先级与搜图兜底、发布流程、OpenSpec 内容门禁及全局/库内边界的共享引用源。
  本 skill 不被直接触发，只被 html-blog / read-article / academic-survey /
  historical-narrative / course-notes / github-repo-read 在需要时读取。
---

# Blog Rules — 共享引用与边界总览

本 skill 存放博客写作的跨 skill 共享规则、配图获取脚本与内容类 OpenSpec 模板。各上游 skill 在需要时读取对应参考文件，不各自内联重复副本。

## 引用文件与脚本索引

| 文件 | 内容 | 被谁引用 |
|------|------|---------|
| `references/title-style.md` | 标题精简、准确、直接：对象与范围、必要限定、章节标题及自查 | 所有内容类 skill；`html-blog`、`blog-drafts` 为必读入口 |
| `references/method-explanation.md` | 方法类草稿与正文：任务→流程→机制直觉/例子→公式，以及可理解性审校 | `read-article`、`blog-drafts` |
| `references/series-rules.md` | 系列文章 `sub_id`、Hub 页、标题前缀、跨篇连续性 | 所有支持系列输出的内容类 skill |
| `references/image-priority.md` | 配图来源优先级、学术禁 AI 图、图注内容规范、SVG 并列与视觉自查、搜图与 AI 兜底 | 所有配图场景（原 `blog-images` 已并入） |
| `scripts/image_search.py` | DDGS 网络图片搜索与下载脚本（配合 `~/.venv/bin/python`） | 需搜索公开真实配图时 |
| `references/publishing.md` | 单页语法检查与统计、`build.js` + `git push` 发布流程、邮件通知 | 所有发布 HTML 的 skill |
| `references/pre-generation-search.md` | 生成前库内检索（新建 / 扩充 / 接力草稿判定） | 所有内容生成类 skill |
| `references/openspec-gate.md` | 内容类产出的 OpenSpec 门禁（草稿前的资料提取与候选大纲、何时建 change、草稿先行、正式审批与豁免） | 所有内容类 skill 与博客定制 `openspec-*` |
| `templates/content-change/` | 内容类 change 的 `proposal.md` / `design.md` / `tasks.md` 模板 | 创建内容类 OpenSpec change 时 |

## 全局 Skill 与库内 Skill 边界速查

跨项目通用能力保留在全局 `~/.agents/skills/`，本仓库 `.agents/skills/` 只保留静态博客工作流与规则，避免重复维护：

| 能力域 | 唯一归属 | 调用入口 |
|------|---------|---------|
| 学术文献检索与引文（PubMed / DeepXiv / S2 / OpenAlex / Google Scholar） | 全局 | `~/.agents/skills/academic-research/SKILL.md` |
| 通用网页搜索（Bing / HF / Wiki / 代理诊断） | 全局 | `~/.agents/skills/web-search/SKILL.md` |
| 文档解析、arXiv 源码资产、PDF 高清裁图、LaTeX 表格渲染 | 全局 | `~/.agents/skills/doc-intake/SKILL.md` 与 `mineru` |
| 科研制图、手写可编辑 SVG（含信号流/布局/动画）、Mermaid 静态渲染、Matplotlib 数据图 | 全局 | `~/.agents/skills/report-figures/SKILL.md` |
| 真实浏览器自动化与视觉质量检测 | 全局 | `~/.agents/skills/ego-browser/` 与 `~/.agents/skills/impeccable/` |
| OpenSpec MCP 工具操作协议（`openspec_rules` / `openspec_task_editor`） | 全局 | `~/.agents/skills/openspec-workflow/SKILL.md` |
| 博客内容类 OpenSpec 门禁（草稿准备、实质草稿与正式大纲审批） | 库内 | `.agents/skills/openspec-{explore,propose,apply-change,update-change,archive-change,sync-specs}/` |
| 博客基础规范、内容生产管线、站点开发与媒体清理 | 库内 | 本仓库 `.agents/skills/` 其余 15 个博客专属 skill |

## 统一资产与知识归属边界

- **媒体一律在媒体仓，本仓没有 `media/`**：`src/pages/` 与 `drafts/` 用到的位图、音频、视频与可随文发布的小型 PDF（≤ 15 MB）全部存放在 `gongshangzheng/assets` 仓（本地 clone `/Volumes/LEGION_PSSD/assets`），路径镜像原布局 assets 仓的 `media/images/<slug>/`、`media/audio/`、`media/pdf/`、`media/videos/`。本仓只留文本与代码，正文与草稿一律用 CDN 绝对 URL 引用；新增媒体要先推该仓再引用，尺寸与档位由 `data/media-dims.json`、`data/media-variants.json` 提供。往本仓写 `media/` 会被 nightly 的 `git add -A` 当普通文件提交，等于把外置的媒体搬回来。
- **研究文本与大型参考文档入 WeKnora**：论文正文提取、分析笔记、`meta.md` 及 > 15 MB 参考 PDF 统一归档至本机 **WeKnora `研究素材`**；临时提取与源码包按需在 `/tmp/doc-intake-arxiv/<slug>/` 处理（`doc_intake.py arxiv` / `arxiv-tmp`）。

## skill 路径口径

引用其他 skill 时，路径 MUST 指到该 skill **实际所在的那棵树**（判据 = 它的 `SKILL.md` 在哪）：

| skill 类型 | 写法 | 例 |
|-----------|------|-----|
| 库内 skill | `~/gongshangzheng.github.io/.agents/skills/<name>/...` | `html-blog`、`read-article`、`blog-rules`、`blog-categories` |
| 全局工具 skill | `~/.agents/skills/<name>/...` | `academic-research`、`web-search`、`doc-intake`、`report-figures` |
| 仅其他 harness 有的 skill | 指向其所属树（如 `~/.hanako/skills/<name>/...`） | `org-roam-capture`、`send-email` |

**禁止**在 `~/.agents/skills/` 下建指向库内 skill 的软链接来“兼容”旧路径：既会与库内 skill 撞名，也掩盖真实路径问题。

校验命令：`~/.venv/bin/python3 scripts/check-skill-paths.py`（死路径与镜像违规均为 0 时退出码 0，已列入发布前验证清单）。
