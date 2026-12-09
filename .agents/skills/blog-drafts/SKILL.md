---
name: blog-drafts
description: |
  管理待完成博客的 brainstorming 草稿。草稿存放在 `~/gongshangzheng.github.io/drafts/`（.org 为默认格式，
  .md 可选），frontmatter + 正文，记录目标位置、进度、状态。通过 git 跟踪草稿版本，
  对照已发布文章判断需要回补哪些信息。脚本在 `.agents/skills/blog-drafts/scripts/`（draft.py 做
  new/list/show/set/set-all/archive/delete/factcheck，draft-convert.py 做 md↔org 互转）。
  不直接写 HTML——写正文交给 read-article / html-blog / academic-survey 等上游 skill。
  草稿目录不进 build.js，不部署到 gh-pages。
version: 1.2.0
category: blog-workflow
tags: [blog, drafts, brainstorming, planning]
---

## Python 环境

- Python: `~/.venv/bin/python`
- Pip: `~/.venv/bin/pip`

不要使用裸 `python`、`python3`、`pip` 或 `pip3`。

## 脚本位置

本 skill 的脚本在 `.agents/skills/blog-drafts/scripts/`（仓库根相对路径），**不在仓库根 `scripts/` 下**。
下文所有命令都假设从仓库根目录（`~/gongshangzheng.github.io`）执行：

```bash
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py list
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft-convert.py <slug> --to md
```

> 仓库根 `scripts/` 是站点级脚本（check-sub-id.py、check-figure-whitespace.py 等），与草稿管理无关。图片转换已收口到全局 `~/.agents/skills/doc-intake/`。
> 旧的 `scripts/draft-convert.py`（pandoc 版）已删除，由 skill 目录的纯 Python 版取代。

---

# blog-drafts — 博客草稿管理

**草稿是"想法的版本"，已发布文章是"想法的落地产物"。** git 同时跟踪两者，可从草稿演进反推
博客需要回补的内容。

### 内容写作门禁：用户草稿先于 OpenSpec 文章大纲

草稿进入 OpenSpec 后仍是正文的持续内容依据：Design 逐篇链接实际草稿并注明对应小节，正文写作及审校必须同时对照草稿与已确认 Design，不能获得大纲后丢弃草稿中的解释、例子和推导。详见 `../blog-rules/references/openspec-gate.md` 的「草稿贯穿规划、写作与审校」。

凡是要在 OpenSpec `design.md` 中规划文章章节，必须先有用户本人撰写的实质草稿。草稿可粗糙、未完成，重点是保留用户自己的问题意识、论点或解释；空白 brainstorm 模板、只有章节标题、原文摘录和 agent 代写提纲都不算。此后再创建/更新 OpenSpec change 并据草稿整理大纲；最终正文必须等对应 change 已存在且大纲获用户确认后才能写。

没有草稿也可以先读资料、核对引用并给出「候选大纲 · 供更新草稿」，供用户取舍并补充自己的解释和例子。默认在对话中交付，不替用户修改草稿；正式 OpenSpec 大纲仍须等用户实质草稿。详见共享门禁：`../blog-rules/references/openspec-gate.md`。

```
drafts/<slug>.org  (brainstorming，#+frontmatter+org，git 跟踪，不部署；默认格式)
                   (或 <slug>.md，YAML+markdown，显式 --format md 时生成)
       │  status: idea → outlining → drafting → review-ready → published
       ▼
src/pages/<slug>.html  (已发布，build 部署到 gh-pages)
```

`drafts/` 不进 build.js（build 只读 `src/pages/`），不部署。`drafts/` 未被 gitignore，git 跟踪。

## 资产文件夹

草稿引用的图片与小型 PDF 与已发布页面 `src/pages/` 共用同一套 `media/` 目录：

```
media/
├── images/<slug>/<file>.webp   # 图片统一入口（WebP 格式）
└── pdf/<file>.pdf              # 可随文发布的小型参考 PDF（≤ 15 MB）
```

- **图片路径**：图片先进入 `gongshangzheng/assets` 仓（本地 clone `/Volumes/LEGION_PSSD/assets`）的 `media/images/<slug>/`，草稿里用 CDN 绝对 URL 引用：`![描述](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/<file>.webp)`。草稿与本仓都不存 `media/`，相对路径 `../media/...` 已经无法解析。
- **构建与清理隔离**：`build.js` 仅把 `src/pages/` 实际引用的媒体打包进 `public/media/`（草稿独有资产不会提前泄露到线上）；`media-cleanup` 同时扫描 `drafts/`，草稿引用的 `media/` 文件不会被误删。发布交接给 `html-blog` 时无需二次拷贝。
- **大型 PDF 与研究素材**：超过 15 MB 的参考 PDF（如教程幻灯片、整本书籍）与论文提取正文、分析笔记统一存入本机 **WeKnora `研究素材`**；临时解压、提取与候选 WebP 图暂存放在 `/tmp/doc-intake-arxiv/<slug>/`（仅将草稿实际引用的图片复制进 assets 仓的 `media/images/<slug>/`，本地 clone `/Volumes/LEGION_PSSD/assets`）。
- **历史兼容**：既有 `drafts/assets/<slug>/` 保持只读兼容；新草稿图片一律放入 assets 仓的 `media/images/<slug>/`，并按 CDN 绝对 URL 引用。
- **大图压缩**：候选图片先在 `/tmp/doc-intake-arxiv/<slug>/images/` 压缩转为 WebP（`doc_intake.py convert-figures`），选定引用后再放入 assets 仓的 `media/images/<slug>/`。

## 模板

模板在 `.agents/skills/blog-drafts/templates/`（不在 `drafts/` 里），每种风格各有 `.org` 和 `.md` 两版：

| 模板 | 风格 | 用途 |
|---|---|---|
| `brainstorm.org` / `brainstorm.md` | **默认**，几乎空白（frontmatter + 标题 + 空白正文） | 自由 brainstorming，不限制思考 |
| `plan.org` / `plan.md` | 详细分节（核心问题/大纲/关键素材/TODO） | 规划文章结构 |
| `paper-reading-deep.org` | 深度论文笔记结构（全局/任务形式化/关键机制/训练/实验/结论） | **论文笔记默认模板**；系统梳理论文问题、方法与证据，不写 HTML |
| `paper-note.org` / `paper-note.md` | 论文快读结构（问题/贡献/模型/训练/实验/总结） | 仅在用户明确要求快速阅读、快读或简记时使用，不作为默认模板 |

**两种格式**：
- `.org`（**默认，`draft.py new` 不加 `--format` 时生成 org**）：用 `#+TITLE:` / `#+SLUG:` 等 `#+` 属性行做 frontmatter，正文是 org（`*` 标题、`**` 子节）。
- `.md`：用 YAML `---` frontmatter，正文是 markdown（`#` 标题、`##` 子节），需显式 `--format md`。
- 脚本自动按扩展名解析对应 frontmatter 格式；`list/show/set/archive` 等都能混合处理 `.org` 和 `.md`。
- **格式互转**：`draft-convert.py <slug> --to org|md [--replace] [--dry-run]`，纯 Python 无 pandoc 依赖，详见下文「格式互转」。

> **模板占位符约定**：模板必须包含 `__SLUG__`、`__TITLE__`、`__NOW__` 三个占位符，`draft.py new`
> 只替换这三个标记。缺少任一个会被直接拒绝（不落文件），因为旧版 `paper-reading-deep.org` 用了
> `<论文标题>` 这种写法，导致 `--title` 被静默忽略、草稿里留下字面量占位符。新增或修改模板后用
> `draft.py new tmp-check --template <name>` 跑一次再删除，确认 `#+TITLE:` 是真实标题。

> **设计理念**：brainstorm 模板刻意几乎空白——草稿正文由**用户自己写**，模板只提供 frontmatter
> 骨架，不预设章节结构以免限制思考。需要结构化规划时用 `plan` 模板。

### 带大纲草稿的分段共写与审核

当用户要求基于已确认的大纲共同撰写学习笔记、主题草稿或其他分章节内容时，默认采用逐段审核，不要一次性写完整篇：

1. 开始每个写作单元前，简要说明本段对应的大纲位置、目标和范围。
2. 一次只写一个小节，或一个同等规模、边界清晰的内容块；完成后交给用户审阅，不继续写后续章节。
3. 根据用户意见修改当前段。用户确认该段并表示继续后，再开始下一段；无需对用户已明确批准的内容反复索要确认。
4. 如果反馈意味着要改变章节顺序、核心解释或整体大纲，先概述拟议调整并与用户对齐，再按更新后的结构继续。
5. 只有用户明确要求一次性产出完整草稿时，才覆盖上述默认节奏；不得把普通的“继续”误解为允许一次写完整篇。

本规则适用于带大纲的草稿共写，不改变 brainstorm 正文由用户自行记录的默认设计，也不替代论文深读、HTML 撰写等上游 skill 自己的审核流程。

### 草稿标题风格

拟定或修改草稿、章节标题前，读取 [标题风格共享规则](../blog-rules/references/title-style.md)：精简、准确、直接，点明对象与核心问题，保留必要限定；不要为追求短标题删掉内容边界。

### 学习型草稿的方法讲解

用户授权共写论文或技术方法时，读取并遵循 [方法讲解共享规则](../blog-rules/references/method-explanation.md)。先让读者走通完整流程，再逐个解释机制为何需要，例子和直觉在公式前；用户认可的清楚答疑应融入草稿的组织顺序。保留原图、推导与实验，不把草稿当成只有术语和数值的摘录。

### 用户理解不是完整论文结构

用户先提供一段理解或几个疑问、再授权共写论文草稿时，将其作为关注重点，按 `read-article` 的「draft 模式 · 论文草稿共写」展开，默认使用 `templates/paper-reading-deep.org`。草稿应覆盖问题、核心要点、训练、推理、实验和总结；用户问题融入对应章节。不能只改写用户段落或追加简短答疑就视为论文草稿完成。保留原有逐段审阅节奏，不因整体结构完整而一次写完；仅在用户明确要求局部修改或快读时缩小范围。

### 草稿涉及具体论文原文时

当用户要求参考、阅读、核对、下载或依据某篇具体论文原文写草稿时，立即调用 `read-article` skill 的 `draft` 模式；对 arXiv 论文，先走 deepxiv + `doc_intake.py arxiv --assets-only` 双通道完成正文和源码/图片整理（见 `../read-article/SKILL.md` Phase 1），再阅读原文并填入草稿。不能因为任务最终产物是 brainstorm 草稿，就跳过论文提取脚本。详见 `../read-article/SKILL.md` 的「强制触发：先整理原文，再执行主任务」。

## 管理脚本 `draft.py`

所有草稿操作走脚本：

```bash
# 新建草稿（默认 org 格式 + brainstorm 模板）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py new <slug> [--title T] [--type T] [--alias A] [--pin] [--source URL] [--tags t1,t2] [--template brainstorm|plan] [--format org|md]

# 列出草稿（默认显示 slug,status,progress,pin,title；可指定字段；可按 status 过滤）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py list [fields] [--status S]
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py list status,pin,tags
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py list --status idea

# 查看单个草稿
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py show <slug>

# 修改单个草稿的 YAML 字段（可一次多个 field=value）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set <slug> status=outlining progress=20
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set <slug> tags=学习,费曼,记忆
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set <slug> pin=true

# 批量修改所有草稿（可按 status 过滤）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set-all status=archived --status review-ready

# 归档（移到 drafts/archive/，标 status=archived）/ 恢复
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py archive <slug>
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py unarchive <slug>

# 删除（默认询问确认，-y 跳过）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py delete <slug> [-y]

# 事实性核查（打印草稿 + 启发式提取候选事实陈述，供 agent 核查）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py factcheck <slug>
```

## 格式互转 `draft-convert.py`

md ↔ org 互转，**纯 Python 实现，无 pandoc 依赖**（脚本：`.agents/skills/blog-drafts/scripts/draft-convert.py`）：

```bash
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft-convert.py <slug> --to org      # .md → .org
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft-convert.py <slug> --to md       # .org → .md
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft-convert.py <slug> --to md --dry-run   # 只看结果不写文件
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft-convert.py <slug> --to md --replace    # 转完删源文件
```

**行为**：
- frontmatter 在 YAML（`---` 块）↔ `#+KEY:` 属性行之间转换，字段完整保留、顺序规范化，`updated_at` 自动刷新。
- 资产路径（`assets/<slug>/...`）不变，两边共享。
- 默认保留源文件（两格式并存时 `find_draft` 按 `.org` → `.md` 顺序查找）；目标文件已存在则拒绝覆盖。
- 转换是**语句子集**，够用于 brainstorming 草稿，不是完整 markdown/org 解析器：

| 语法 | markdown | org |
|---|---|---|
| 标题 | `#` / `##` / `###` | `*` / `**` / `***` |
| 代码块 | ` ```lang ` | `#+BEGIN_SRC lang` / `#+END_SRC` |
| 图片 | `![alt](path)` | `[[file:path]]`（org 无 alt 槽位，alt 丢失） |
| 链接 | `[text](url)` | `[[url][text]]` |
| 加粗/斜体/行内代码 | `**b**` / `*i*` / `` `c` `` | `*b*` / `/i/` / `~c~` |

- 不转换的语法（列表、引用、表格、数学公式等）原样保留——草稿场景下两边都可作为纯文本读。

## 事实性核查（factcheck）

对草稿里的事实性陈述做核查，参考 read-article 的 `review-fidelity` 思路（P0/P1/P2 分级、回权威来源
核查），但对象是用户 brainstorming 草稿——可能含学习中的误解，所以要区分"事实陈述"与"个人笔记/疑问"。

**流程**：

1. 跑 `~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py factcheck <slug>`——打印草稿全文 + 启发式提取的候选事实
   陈述（含数字/URL/定义动词"是/为/叫做"等的行）。
2. 派 **factcheck subagent**（模板 `subagents/factcheck.md`）：
   - 逐句区分：事实陈述（定义/数值/归属/时间线/引用）需核查；个人笔记/观点/TODO 疑问跳过。
   - 对每条事实陈述用 web_search 查权威来源（arXiv / 官方文档 / 教科书 / Wikipedia）核对。
   - 分级 P0（错误）/ P1（不精确）/ P2（可改进）/ ✅正确 / 未核实。
   - 报告按 P0→P1→P2→未核实 顺序，每条附原文+结果+来源 URL+修复建议。
3. 默认在对话里报告（不污染 drafts/）；用户要存档再写 `drafts/<slug>.factcheck.md`。
4. **不自动改草稿**——用户看完报告自己决定改不改（草稿正文由用户写）。

触发场景："核查这篇草稿的事实"/"这篇草稿有没有写错"/"factcheck <slug>"。

`set` 的 value 规则：标量直接写；`tags` 用逗号分隔（脚本转成 `[a, b, c]`）；`pin` 用 `true`/`false`。
脚本每次修改会自动更新 `updated_at`。

## YAML 字段

| 字段 | 必填 | 说明 |
|---|---|---|
| `slug` | ✅ | 与未来 `src/pages/<slug>.html` 一致 |
| `title` | ✅ | 拟定标题，可随时改 |
| `type` | ✅ | `paper-reading` / `survey-chapter` / `original` / `hub` / `translation` / `course-note` |
| `status` | ✅ | `idea` → `outlining` → `drafting` → `review-ready` → `published` |
| `progress` | ✅ | 0-100 |
| `target_alias` | ✅ | 目标分类路径（从 blog-categories skill 选） |
| `target_sub_id` | ✅ | 数字或 `auto`（发布前用 `scripts/check-sub-id.py --category <关键词>` 分配） |
| `target_hub` | 系列 ✅ | 系列枢纽页 slug，独立文章省略 |
| `pin` | 可选 | `true`/`false`，发布后是否首页 Pinned 置顶（对应 html-blog 的 `pin` 字段） |
| `source_url` | 可选 | 论文/资料来源链接（arXiv/DOI）。非正式资料也可放正文末尾"参考资料"节 |
| `tags` | ✅ | 3-5 个，与未来 frontmatter 一致 |
| `created_at` / `updated_at` | ✅ | ISO 时间戳，精确到秒 |
| `published_at` / `published_file` | 发布后 ✅ | 发布时间 / `src/pages/<slug>.html` |

frontmatter 之后是 markdown brainstorming——**由用户自己写**。参考资料放正文末尾"参考资料"节。

## 状态流转

| 状态 | 含义 |
|---|---|
| `idea` | 有个想法，brainstorm 中 |
| `outlining` | 大纲成型 |
| `drafting` | 正文写作中（交给上游 skill） |
| `review-ready` | HTML 写完待 review |
| `published` | 已发布到 `src/pages/`（回填 `published_at` + `published_file`） |
| `archived` | 归档（`drafts/archive/`），不删，保留 brainstorming 史 |

## 发布交接

草稿只管 brainstorming。写正文时按 `type` 交接给上游 skill：

| type | 写正文的 skill |
|---|---|
| `paper-reading` | read-article |
| `survey-chapter` / `original` | html-blog |
| `translation` | html-blog |
| `course-note` | course-notes |

交接时传草稿的 `slug` / `target_alias` / `target_sub_id` / `tags` / `pin` / `target_hub` / `source_url`
作为 frontmatter 输入。上游 skill 写完 `src/pages/<slug>.html` 后回填草稿：

```bash
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set <slug> status=published progress=100 \
  published_at=<时间> published_file=src/pages/<slug>.html
```

草稿保留在 `drafts/` 作 brainstorming 归档，不删。

## git 版本管理 → gap 分析

```bash
git log -p drafts/<slug>.md          # brainstorming 演进史
git log -1 --format=%ci drafts/<slug>.md     # 草稿最近改动时间
git log -1 --format=%ci src/pages/<slug>.html  # 文章最近改动时间
# 草稿比文章新 → 有 brainstorming 没落到文章 → gap
```

## 触发场景

- "我想写一篇关于 XX 的博客" / "记个博客 idea" → `draft.py new`
- "看看我有哪些待写的博客" / "草稿列表" → `draft.py list`
- "更新这篇草稿的状态/进度" / "标记为已发布" → `draft.py set`
- "归档/删除这个草稿" → `draft.py archive` / `delete`
- "brainstorm" / "draft" / "待写" → 本 skill
- "读这篇论文/写论文笔记" + arXiv URL → 默认使用 **paper-reading-deep.org** 模板，填入已有草稿或按需新建深度论文笔记。
- 用户明确说“快速读/快读/简记” → **paper-note 流程**（见下文）

## 论文笔记默认流程：paper-reading-deep

新写论文笔记默认使用 `.agents/skills/blog-drafts/templates/paper-reading-deep.org`。若已有对应草稿，保留其 slug/frontmatter 与用户已有内容，按深度模板的六部分结构补充和整理正文；不要为了套模板覆盖已有信息。若需新建草稿，按 `paper-reading-deep.org` 的字段与结构创建。该流程只写草稿，不生成 HTML；详细阅读与填充可参考 `paper-reading-deep.org` 模板本身。

## paper-note：明确要求快读时使用

仅当用户明确要求“快速读”“快读”“简记”等轻量笔记时，使用 `paper-note` 模板记录论文核心要点；不写 HTML，不做多 subagent 分析。

详细流程见 `subagents/paper-note.md`。一句话总结：

```bash
# 1. 提取论文（正文与候选 WebP 原图均先放入 /tmp/doc-intake-arxiv/<slug>/；正文同步归档 WeKnora 研究素材）
cd ~/gongshangzheng.github.io
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py \
  arxiv <arxiv-id> --slug <slug>

# 2. 新建草稿（paper-note 模板，仅将实际选用的 1-2 张图从 /tmp/doc-intake-arxiv/<slug>/images/ 复制到 /Volumes/LEGION_PSSD/assets/media/images/<slug>/ 并以 CDN 绝对 URL 链接）
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py new <slug> \
  --title "<标题>" --type paper-reading --template paper-note --format md \
  --source "https://arxiv.org/abs/<id>" --tags "<tag1,tag2,tag3>"

# 3. 读 /tmp/doc-intake-arxiv/<slug>/sources/<slug>.md 或 WeKnora 研究素材中的论文正文，填写草稿各节（主 agent 按快读模板填充）
```

与 `read-article`（`draft` 模式 vs `full` 模式）的区别：

| | `paper-note`（快读简记） | `read-article`（`draft` 模式） | `read-article`（`full` 模式） |
|---|---|---|---|
| 目标 | 快速记轻量要点 | 按 `paper-reading-deep.org` 分段共写深读草稿 | 发布深度解读 HTML |
| subagents | 无（单次） | 主 agent 直读，按需委派 | direct 默认 0；复杂论文按需启 analysis lane |
| 产出 | `drafts/<slug>.md` / `.org` | `drafts/<slug>.org`（六部分深读） | `src/pages/<slug>.html` |
| 图片 | assets 仓 `media/images/<slug>/` | 同上 | 同上 |
| 后续 | 可升级为深读草稿或 HTML | 经 OpenSpec 大纲确认后交 `html-blog` | — |

## 强制要求

- **新建草稿默认生成 org 格式**（`draft.py new` 的 `--format` 默认 `org`）；需要 markdown 时必须显式 `--format md`，不要凭"已有草稿恰好是 md"就跟着建 md。
- **论文笔记默认使用 `paper-reading-deep.org`**，并通过 `read-article` `draft` 模式逐段共写；只有用户明确要求快读/简记时才使用 `paper-note`。
- 草稿操作只用 `draft.py` / `draft-convert.py`，不手动编辑 frontmatter（避免时间戳/格式漂移）。
- brainstorm 模板保持几乎空白——不预设章节限制用户思考。
- brainstorm 草稿正文由用户写，skill 不代写。**例外：用户授权的共写任务**——包括 `read-article` `draft` 模式逐段共写 `paper-reading-deep.org`，以及用户明确要求快读简记时由主 agent 填充 `paper-note` 模板。
- `drafts/_template.md` 已废弃（移到 skill 文件夹 templates/），不要再创建。
- 发布后不删草稿，保留作归档。
