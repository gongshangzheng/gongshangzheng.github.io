---
name: blog-drafts
description: |
  管理待完成博客的 brainstorming 草稿。草稿存放在 `~/gongshangzheng.github.io/drafts/`（.org 为默认格式，
  .md 可选），frontmatter + 正文，记录目标位置、进度、状态。通过 git 跟踪草稿版本，
  对照已发布文章判断需要回补哪些信息。脚本在 `.agents/skills/blog-drafts/scripts/`（draft.py 做
  new/list/show/set/set-all/archive/delete/factcheck，draft-convert.py 做 md↔org 互转）。
  不直接写 HTML——写正文交给 read-article / html-blog / academic-survey 等上游 skill。
  草稿目录不进 build.js，不部署到 gh-pages。
---

# blog-drafts — 博客草稿管理

草稿是"想法的版本"，已发布文章是"想法的落地产物"；两者都由 git 跟踪，可对草稿与文章做 gap 分析。`drafts/` 不进 `build.js`，不部署。

## 用户草稿先于 OpenSpec 文章大纲

要在 OpenSpec `design.md` 规划文章章节，必须先有用户本人撰写的实质草稿（空白模板、只有标题、原文摘录、agent 代写提纲都不算）。没有草稿时可先读资料、核对引用并给「候选大纲 · 供更新草稿」，不替用户改草稿。Design、正文写作与审校持续对照草稿；规则见 [`../blog-rules/references/openspec-gate.md`](../blog-rules/references/openspec-gate.md)。

撰写或修改草稿标题前读 [`../blog-rules/references/title-style.md`](../blog-rules/references/title-style.md)；授权共写论文/方法时读 [`../blog-rules/references/method-explanation.md`](../blog-rules/references/method-explanation.md) 与 `read-article` 的 `draft` 模式。用户要求参考具体论文原文时先调用 `read-article`（先整理原文再写草稿）。带大纲草稿共写默认逐段审核：一次只写一个小节，等用户确认后再继续，除非用户明确要求一次写完。

## 资产与模板

- 图片与小型 PDF 放本仓 `media/images/<slug>/`、`media/pdf/`，草稿用站内相对路径；>15 MB 参考 PDF 与论文提取笔记放 WeKnora `研究素材`；临时候选放 `/tmp/doc-intake-arxiv/<slug>/`，只把实际引用的图复制进 `media/images/<slug>/`。不要用 CDN 绝对 URL。
- 模板在 `templates/`（每种有 `.org` 与 `.md`）：
  - `brainstorm`（默认）：几乎空白，正文由用户自己写；
  - `plan`：详细分节规划；
  - `paper-reading-deep.org`：论文笔记默认模板（六部分深读）；
  - `paper-note`：仅用户明确要求「快读/简记」时使用。
- 模板必须包含 `__SLUG__`、`__TITLE__`、`__NOW__` 占位符；修改模板后用 `draft.py new tmp-check --template <name>` 验证 `#+TITLE:` 是真实标题并删除该草稿。

## 脚本

```bash
D=~/.venv/bin/python3; S=.agents/skills/blog-drafts/scripts
$D $S/draft.py new <slug> [--title T] [--type T] [--template brainstorm|plan|paper-note] [--format org|md] [--source URL] [--tags a,b]
$D $S/draft.py list [fields] [--status S]
$D $S/draft.py show <slug>
$D $S/draft.py set <slug> status=outlining progress=20
$D $S/draft.py set-all status=archived --status review-ready
$D $S/draft.py archive|unarchive|delete <slug>
$D $S/draft.py factcheck <slug>          # 打印草稿 + 启发式提取候选事实
$D $S/draft-convert.py <slug> --to org|md [--replace] [--dry-run]
```

`set` 的值：标量直写；`tags` 用逗号分隔；`pin` 用 `true`/`false`；脚本自动刷新 `updated_at`。草稿 YAML 字段：`slug`、`title`、`type`（paper-reading / survey-chapter / original / hub / translation / course-note）、`status`（idea → outlining → drafting → review-ready → published → archived）、`progress` 0-100、`target_alias`、`target_sub_id`、`target_hub`（系列）、`pin`、`source_url`、`tags`、`created_at`、`updated_at`、`published_at`、`published_file`。

## 事实性核查

1. 运行 `draft.py factcheck <slug>`。
2. 派 factcheck subagent（模板 `subagents/factcheck.md`）：区分事实陈述与个人笔记/疑问；用权威来源核对并分级 P0/P1/P2/正确/未核实，附原文、结果、URL、修复建议。
3. 默认只在对话报告，不自动改草稿；用户要存档才写 `drafts/<slug>.factcheck.md`。

## 发布交接与论文笔记

按 `type` 交接：`paper-reading` → `read-article`；`survey-chapter` / `original` / `translation` → `html-blog`；`course-note` → `course-notes`。把 `slug` / `target_alias` / `target_sub_id` / `tags` / `pin` / `target_hub` / `source_url` 作为 frontmatter 输入；写完 `src/pages/<slug>.html` 后用 `draft.py set <slug> status=published progress=100 published_at=... published_file=src/pages/<slug>.html` 回填。草稿不删，保留归档。

论文笔记默认 `paper-reading-deep.org`（通过 `read-article` `draft` 模式分段共写）；仅用户明确说快读/简记时用 `paper-note`，流程见 `subagents/paper-note.md`。草稿操作只用脚本；新建草稿默认 `.org`，仅显式 `--format md` 才生成 markdown；不要手动编辑 frontmatter；`drafts/_template.md` 已废弃。
