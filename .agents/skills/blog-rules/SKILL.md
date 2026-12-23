---
name: blog-rules
description: |
  博客系列文章规则、配图来源优先级与搜图兜底、发布流程、OpenSpec 内容门禁及全局/库内边界的共享引用源。
  本 skill 不被直接触发，只被 html-blog / blog-drafts 在需要时读取。
---

# Blog Rules — 共享引用与边界总览

本 skill 存放博客写作的跨 skill 共享规则、配图获取脚本与内容类 OpenSpec 模板。各上游 skill 在需要时读取对应参考文件，不各自内联重复副本。

## 引用文件与脚本索引

| 文件 | 内容 | 被谁引用 |
|------|------|---------|
| `references/title-style.md` | 标题精简、准确、直接：对象与范围、必要限定、章节标题及自查 | 所有内容类 skill；`html-blog`、`blog-drafts` 为必读入口 |
| `references/method-explanation.md` | 方法类草稿与正文：任务→流程→机制直觉/例子→公式，以及可理解性审校 | `blog-drafts`、`html-blog` |
| `references/series-rules.md` | 系列文章 `sub_id`、Hub 页、标题前缀、跨篇连续性 | 所有支持系列输出的内容类 skill |
| `references/image-priority.md` | 配图来源优先级、学术禁 AI 图、图注内容规范、SVG 并列与视觉自查、搜图与 AI 兜底 | 所有配图场景（原 `blog-images` 已并入） |
| `scripts/image_search.py` | DDGS 网络图片搜索与下载脚本（配合 `~/.venv/bin/python`） | 需搜索公开真实配图时 |
| `references/publishing.md` | 单页语法检查与统计、`build.js` + `git push` 发布流程、邮件通知 | 所有发布 HTML 的 skill |
| `references/pre-generation-search.md` | 生成前库内检索（新建 / 扩充 / 接力草稿判定） | 所有内容生成类 skill |
| `references/openspec-gate.md` | 内容类产出的 OpenSpec 门禁（草稿前的资料提取与候选大纲、何时建 change、草稿先行、正式审批与豁免） | 所有内容类 skill |
| `templates/content-change/` | 内容类 change 的 `proposal.org` / `design.org` / `tasks.org` 模板 | 创建内容类 OpenSpec change 时 |

## 全局 Skill 与库内 Skill 边界速查

跨项目通用能力保留在全局 `~/.agents/skills/`，本仓库 `.agents/skills/` 只保留静态博客工作流与规则，避免重复维护：

| 能力域 | 唯一归属 | 调用入口 |
|------|---------|---------|
| 学术文献检索与引文（PubMed / DeepXiv / S2 / OpenAlex / Google Scholar） | 全局 | `~/.agents/skills/academic-research/SKILL.md` |
| 通用网页搜索（Bing / HF / Wiki / 代理诊断） | 全局 | `~/.agents/skills/web-search/SKILL.md` |
| 文档解析、arXiv 源码资产、PDF 高清裁图、LaTeX 表格渲染 | 全局 | `~/.agents/skills/doc-tools/SKILL.md` 与 `mineru` |
| 科研制图、手写可编辑 SVG（含信号流/布局/动画）、Mermaid 静态渲染、Matplotlib 数据图 | 全局 | `~/.agents/skills/report-figures/SKILL.md` |
| 真实浏览器自动化与视觉质量检测 | 全局 | `~/.agents/skills/ego-browser/` 与 `~/.agents/skills/impeccable/` |
| OpenSpec 操作入口 | 全局 CLI | `openspec` 命令（`openspec --help`）|
| 博客内容类 OpenSpec 门禁（草稿准备、实质草稿与正式大纲审批） | 库内 | `.agents/skills/blog-rules/references/openspec-gate.md` + `openspec/config.yaml` |
| 博客基础规范、内容生产管线 | 库内 | 本仓库 `.agents/skills/` 的 `html-blog` / `blog-rules` / `blog-syntax` / `blog-categories` / `blog-drafts` |

## 统一资产与知识归属边界

- **媒体就在本仓 `media/`**：`src/pages/` 与 `drafts/` 用到的位图、音频、视频与可随文发布的小型 PDF（≤ 15 MB）放在 `media/images/<slug>/`、`media/audio/`、`media/pdf/`、`media/videos/`，正文与草稿一律用站内相对路径引用（`src="media/images/<slug>/<file>.webp"`）。派生档位由 `build.js` 生成到 `public/media/`，尺寸登记在 `data/media-dims.json`；2026-12-09 已撤销 jsDelivr 图床方案，不要再写 CDN 绝对 URL，也不要把图放进别的仓。
- **研究文本与大型参考文档入 WeKnora**：论文正文提取、分析笔记、`meta.md` 及 > 15 MB 参考 PDF 统一归档至本机 **WeKnora `研究素材`**；临时提取与源码包按需在 `/tmp/doc-intake-arxiv/<slug>/` 处理（见全局 `doc-tools` skill）。

## skill 路径口径

引用其他 skill 时，路径 MUST 指到该 skill **实际所在的那棵树**（判据 = 它的 `SKILL.md` 在哪）：

| skill 类型 | 写法 | 例 |
|-----------|------|-----|
| 库内 skill | `~/gongshangzheng.github.io/.agents/skills/<name>/...` | `html-blog`、`blog-rules`、`blog-syntax`、`blog-categories`、`site-report` |
| 全局工具 skill | `~/.agents/skills/<name>/...` | `academic-research`、`web-search`、`doc-tools`、`report-figures` |
| 仅其他 harness 有的 skill | 指向其所属树（如 `~/.hanako/skills/<name>/...`） | `org-roam-capture`、`send-email` |

**禁止**在 `~/.agents/skills/` 下建指向库内 skill 的软链接来“兼容”旧路径：既会与库内 skill 撞名，也掩盖真实路径问题。

校验命令：`blogctl lint --json`（覆盖仓库路径引用、skill 元信息/预算、重复目录软链、`data/media-dims.json`、`sub_id` 与断链）。

## `blogctl` CLI 入口（统一运维与检查）

新增的 Go CLI（`tools/blogctl/`，构建后 `blogctl`）汇总状态机与静态检查入口。根目录解析优先级：`--root` > `$BLOGCTL_ROOT` > 已保存根（`~/.blogctl/root`，`blogctl root init <dir>` 一次） > 从当前目录向上找 `config.json`。保存后可在任意目录运行。
内容范围（scope）：`page`（src/pages 已发布文章）、`report`（src/reports 报告）、`slide`（src/slides 幻灯片）、`draft`（drafts 草稿，.md/.org）。需要范围限制的命令用 `--in <逗号分隔 scope>`，默认全部。
- `blogctl --skill`：查看全部命令与契约（按 Scope 分组）
- `blogctl lint [--root <dir>] [--file <path>] [--perf] [--json]`：frontmatter / `sub_id` / 内部链接 / skill 路径 / agent-text 不变量 / HTML·SVG·占位符 / 性能预算
- `blogctl media ingest <src> --out-dir <dir> [--dims <path>] [--key <rel>] [--json]`：WebP 与多档派生图生成及尺寸登记
- `blogctl render mermaid <html> --cache-dir <dir> [--mmdc] [--out <file>] [--json]`：Mermaid 双主题 SVG 缓存替换
- `blogctl search [--query <q>] [--tag <t>] [--category <c>] [--in <scopes>] [--root <dir>] [--json]`：库内文章/报告/幻灯片/草稿检索，默认覆盖全部 scope
- `blogctl file list [--in <scopes>] [--json]`：内容文件清单；`blogctl file tree [--in <scopes>] [--depth <n>]`：目录树；`blogctl file show <slug|title|path> [chapter] [--in <scopes>]`：列出章节编号，或打印某一节正文（如 `blogctl file show motar-2026 2.1 --in draft`）
- `blogctl serve [--root <dir>] [--dir <public>] [--addr <host:port>] [--port <n>] [--watch]`：本地预览服务器
- `blogctl draft create --title <t> [--store <path>] [--json]`：在状态机中登记草稿实体
- `blogctl root init <dir>` / `root show` / `root clear`：保存、查看与清除全局博客根目录

Windows 下用 `go build -o "$env:USERPROFILE\go\bin\blogctl.exe" ./cmd/blogctl` 安装（`go\bin` 已在 PATH）；Mac 上位于 `~/.local/bin/blogctl`。旧的 Python 校验/检索脚本、`agent-text` 旧测试以及 `blog-search` / `blog-drafts` skill 已全部退役移除。
