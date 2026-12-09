---
name: blog-drafts-paper-note
description: 用户明确要求快读或简记时，从论文提取核心信息并写入结构化草稿（paper-note 模板）。轻量读纸支路：不分多个 subagents，只产出草稿笔记，不写 HTML。
trigger: 用户明确要求快速读/快读/简记 / blog-drafts paper-note 流程
---

# 论文快读草稿 (paper-note)

## 定位

`paper-note` 是论文笔记默认深度流程之外的轻量支路，仅在用户明确要求快速阅读、快读或简记时触发。目标是把一篇论文的核心信息快速写进 `drafts/` 草稿。**不**分多个 subagents，不写 HTML，不跑 Review pipeline。默认论文笔记应使用 `paper-reading-deep.org`，详见 `blog-drafts/SKILL.md` 与模板文件。

适合场景：
- 用户明确要求快速阅读或简记，先记下核心内容
- 用户明确要求轻量笔记，之后再决定是否深入整理

不适用：
- 未指定快读方式的一般“读论文/写论文笔记”请求；这类请求默认走 `paper-reading-deep.org`
- 不能仅因为已有草稿是 brainstorming 格式，就自动选择快读模板

## 流程

### Step 1：提取论文

用 deepxiv + doc-intake 双通道下载 source tarball + 提取图片 + 正文（公式无损）：

```bash
cd ~/gongshangzheng.github.io
mkdir -p /tmp/doc-intake-arxiv/<slug>/sources
deepxiv paper <arxiv-id> --raw > /tmp/doc-intake-arxiv/<slug>/sources/<slug>.md
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py \
  arxiv <arxiv-id> --slug <slug> --assets-only
```

脚本输出：
- `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`：paper 正文 Markdown
- `/tmp/doc-intake-arxiv/<slug>/figures/`：原始图片
- `/tmp/doc-intake-arxiv/<slug>/images/`：候选 WebP 图片（按需筛选后再复制进 assets 仓的 `media/images/<slug>/`）
- `/tmp/doc-intake-arxiv/<slug>/extraction-log.md`：提取日志

### Step 2：阅读论文正文

读 `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`（或 WeKnora `研究素材` 中已归档条目），重点提取：

| 字段 | 来源章节 |
|------|---------|
| 问题 | Abstract + Introduction |
| 目标/贡献 | Abstract + Contributions 列表 |
| 模型结构 | Methodology / Architecture / Method |
| 训练流程 | Implementation Details / Training |
| 实验结果 | Experiments / Results / Ablation |
| 总结 | Conclusion / Limitations |

**不需要**读 Related Work（太长，浪费时间）。

### Step 3：新建草稿

仅在用户明确要求快读且尚无对应草稿时新建：

```bash
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py new <slug> \
  --title "<论文标题简称>" \
  --type paper-reading \
  --template paper-note \
  --source <arxiv-url> \
  --tags <tag1,tag2,tag3>
```

新建前先检查是否已有草稿；已有草稿时应保留并填充，不重复创建。`--template paper-note` 使用快读模板；一般论文笔记应选择 `paper-reading-deep.org`，而非本流程。

### Step 4：填写草稿正文

按模板各节填写，原则：

- **简短**：每节 2-5 句话，不需要详细覆盖所有细节
- **抓重点**：哪个设计最有意思？什么结果最关键？
- **写给自己**：用自己的话，不抄原文
- **图片**：最多选 1-2 张最重要的图（架构图 + 对比图）
- **待读/疑问**：把没弄懂或想追读的点记到 `- [ ]` 列表

填写完后更新状态：

```bash
~/.venv/bin/python3 .agents/skills/blog-drafts/scripts/draft.py set <slug> status=outlining progress=30
```

### Step 5：按需复制图片并归档文本（可选）

仅挑选草稿正文实际要引用的 1–2 张候选 WebP，从 `/tmp/doc-intake-arxiv/<slug>/images/` 复制进 assets 仓的 `media/images/<slug>/`（本地 clone `/Volumes/LEGION_PSSD/assets`；未使用的候选图留在 `/tmp/` 即可）：

```bash
mkdir -p /Volumes/LEGION_PSSD/assets/media/images/<slug>
cp /tmp/doc-intake-arxiv/<slug>/images/<selected-fig>.webp /Volumes/LEGION_PSSD/assets/media/images/<slug>/
```

草稿正文用 CDN 绝对 URL `![描述](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/<selected-fig>.webp)` 引用，并将 `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md` 按需归档至 WeKnora `研究素材`。

---

## 草稿 frontmatter 填写指引

| 字段 | 填法 |
|------|------|
| `slug` | `<论文名缩写>-<年份>`，如 `dystream-2025` |
| `title` | 论文标题中文简称，如 `DyStream：流式双人数字人` |
| `type` | `paper-reading` |
| `target_alias` | 从 `blog-categories` 选，如 `categories/AI/数字人` |
| `target_hub` | 系列 Hub 页 slug，如 `digital-human-hub`；独立论文省略 |
| `source_url` | arXiv abs 链接 |
| `tags` | 3-5 个，与论文主题一致 |

---

## 强制要求

- 草稿写入 `drafts/`，配图放入 assets 仓的 `media/images/<slug>/`，临时原文保存在 `/tmp/doc-intake-arxiv/<slug>/`，不写入 `src/pages/`
- 草稿正文写自己的理解，不要复制粘贴原文大段落
- 图片最多 2 张（选最能说明问题的）
- 不需要完整覆盖所有细节，以后精读时再补
