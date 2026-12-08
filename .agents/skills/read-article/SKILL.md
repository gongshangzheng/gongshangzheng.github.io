---
name: read-article
description: |
  单篇论文深度阅读与博客发布：明确问题与方法缺口 → 原文双通道提取（deepxiv + doc-intake）→
  主 agent 一次直读全文（按模式产出 `paper-brief.md`、共写草稿或教学式 HTML）→
  轻量审校 → 发布与交叉回链。直接通过 html-blog 发表。
  被 academic-survey 并行调用时使用 `collect` 模式产出 `paper-brief.md`；
  为草稿共写时使用 `draft` 模式。
  强制触发：用户要求参考、阅读、核对、下载、总结或比较某篇论文原文时，
  即使最终任务是回答问题、补充草稿、更新笔记或 OpenSpec，也先启动 Stage 1 原文整理。
  触发词：原文、原始论文、论文原文、参考这篇论文、按论文原文、读这篇论文、帮我看看这篇、总结这篇、
  read the original paper、refer to the paper、read this paper、深读、解读、精读、存到草稿。
metadata:
  default-enabled: true
  replaces: [capture-and-summarize, article-research]
---
## Python 环境

需要运行 Python 脚本或安装 Python 包时，默认使用全局虚拟环境：

- Python: `~/.venv/bin/python`
- Pip: `~/.venv/bin/pip`

除非用户明确要求使用其他环境，或正在检查系统 Python，否则不要使用裸 `python`、`python3`、`pip` 或 `pip3`。

# Read Article — 单篇论文深度阅读

将**单篇论文**一次读透：先回答“作者解决什么问题、为什么重要、现有方法缺口在哪里”，再经双通道提取全文并在当前上下文直接阅读，按模式交付 `paper-brief.md`（`collect`）、完整深读草稿（`draft`）或经 OpenSpec 确认后的教学式 HTML 长文（`full`）。

## 强制触发门禁：先整理原文，再执行主任务

只要用户要求依据具体论文的**原文**做工作（阅读、核对、下载、讲解、引用、比较或补入笔记/草稿/OpenSpec），必须先执行 Stage 1 原文提取。先读摘要、网页或既有 PDF 都不能替代这一步；`collect` 与 `draft` 模式同样受此门禁约束。

对于 arXiv 论文，Stage 1 首选 **deepxiv + doc-intake 双通道**；若来源非 arXiv 或 deepxiv 失败，按 `phases/extraction.md` 降级链提取并将成功/失败状态写入 `extraction-log.md`。

## 阅读起点与共享前置

1. **先回答“为什么需要这篇论文”**：基于摘要、引言与问题定义核实三点并写明原文位置（章节/段落/页码）：
   - **问题是什么**：具体任务/瓶颈、输入输出与适用场景；
   - **为什么重要/难**：影响面与核心难点；
   - **现有方法缺口**：已有路线做到哪一步、具体局限是什么。
   待核实项先回原文补读，不以作者贡献宣称或方法名倒推动机。
2. **表格素材**：处理论文表格（`doc_intake.py render-table` 编译裁边或回源整理可编辑表格）前，读取 [`references/tables.md`](references/tables.md)。
3. **库内检索**（`full` 规划前必做）：按 [`pre-generation-search.md`](../blog-rules/references/pre-generation-search.md) 检索站内已有文章与草稿，判断新建、扩充或接力草稿并收集交叉引用。

---

## 外部模式

| 模式 | 触发场景 | 执行范围 | 交付产物 |
|------|---------|---------|---------|
| `full`（默认） | 用户要求写博客解读 | Stage 1 → 2 → 3 → 4 | `/tmp/doc-intake-arxiv/<slug>/` + WeKnora `研究素材` + assets 仓的 `media/images/<slug>/` + OpenSpec change + `src/pages/<slug>.html` |
| `collect` | `academic-survey` 并行深读或只需结构化拆解 | Stage 1 + 一次直读 | `/tmp/doc-intake-arxiv/<slug>/paper-brief.md` + WeKnora `研究素材` 归档（不建 change，不写 `src/pages/`） |
| `draft` | "存到草稿/为草稿调研/填充草稿小节" | Stage 1 + 一次直读共写 | `drafts/<slug>.*` 实质草稿 + 仅草稿引用的 assets 仓的 `media/images/<slug>/` + WeKnora `研究素材`（不产 HTML） |

---

## 四阶段管线

默认由当前 agent 一次性直读全文完成理解与写作。仅当存在官方代码仓且用户关心实现细节，或论文多图需要专门筛选裁图时，才按需启用 `subagents/code-analysis.md` 或 `subagents/image-collection.md`。

### Stage 1 · 素材提取（`phases/extraction.md`）

1. **前置查库**：先检索本机 WeKnora `研究素材`（或 `论文库`）是否已存有该 `slug` 的 `sources/<slug>.md` 与 `meta.md`，避免重复抓取；按需选专属 slug（如 `maskgit-2022`）。
2. **工作区初始化与双通道提取**（arXiv 论文）：
   ```bash
   SLUG="<slug>"
   mkdir -p "/tmp/doc-intake-arxiv/${SLUG}"/{sources,figures,images}
   deepxiv paper <arxiv-id> --head > "/tmp/doc-intake-arxiv/${SLUG}/sources/${SLUG}.sections.json"
   deepxiv paper <arxiv-id> --raw  > "/tmp/doc-intake-arxiv/${SLUG}/sources/${SLUG}.md"
   ~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py \
     arxiv <arxiv-id> --slug "${SLUG}" --assets-only [--html] [--pdf]
   ```
   非 arXiv 本地文档走 `doc_intake.py extract <file> -o .../sources/`，网页用 `web_fetch`。候选 WebP 统一输出至 `/tmp/doc-intake-arxiv/<slug>/images/`。
3. **配图优先级**（详见 `~/gongshangzheng.github.io/.agents/skills/blog-rules/references/image-priority.md`）：用户截图 > arXiv source 原图 > arXiv HTML 原图 > 官方仓库图 > `doc_intake.py crop-figures` 高 DPI bbox 裁图 > 原生矢量绘制（`~/.agents/skills/report-figures/SKILL.md` / Mermaid / JSXGraph）> 公开搜图。**学术场景完全禁止 AI 生图与低分辨率整页预览图**。
4. **校验与归档**：确认 Markdown 非空、关键原图宽度建议 ≥ 1200 px、清理 `*_artifacts` 临时目录；记录 `extraction-log.md` 与 `meta.md`（标题/作者/单位/摘要/时间/代码仓/素材索引与 `https://arxiv.org/e-print/<id>` 链接）。将合规文本（`meta.md`、`sources/<slug>.md` 及 `paper-brief.md`）归档至 WeKnora `研究素材`。后续跨仓查看 `.tex` 源码时执行：
   `~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py arxiv-tmp <arxiv-id> --slug <slug> --from-weknora`。

- **`collect` 模式出口**：直读全文与重要图表后，直接撰写单一 `/tmp/doc-intake-arxiv/<slug>/paper-brief.md` 并归档至 WeKnora `研究素材`，不建临时拆分目录。`paper-brief.md` 必须包含：
  1. **问题、动机与方法缺口**（附章节/页码锚点）；
  2. **核心机制、完整流程与关键公式**（保留符号定义、损失系数与必要推导）；
  3. **训练与推理配置**（标注训练 10 项与实验/推理 6 项基础设置的披露状态与具体数值、硬件型号及显存/延迟）；
  4. **主结果与消融关键数值**（含基准对比表要点与失败案例/局限性）；
  5. **高频关联引用论文**（供综述回流补充）与 **候选配图清单**（文件名、`caption`、来源锚点、推荐用途）；
  6. **Survey 额外字段**（若目标为综述/review）：研究范围、taxonomy、数据集、指标、代表方法表、局限与 5–10 条可引用 claim。
  所有数值与论断须附可回源锚点（章节标题 / 图表编号 / 行号 / URL）。`collect` 到此结束。

- **`draft` 模式出口**：先读全文建立「问题—动机—缺口」，参考 [深读模板](../blog-drafts/templates/paper-reading-deep.org) 与 [方法讲解共享规则](../blog-rules/references/method-explanation.md)，按六段结构共写草稿：**问题与任务 → 核心要点与方法（先流程后公式推导）→ 训练 → 推理 → 实验 → 总结**。将用户的提问编入对应技术章节并在写作记录中标明落点（除非只问局部问题，不用问答合集或资料卡替代完整理解）。按获准单元分段共写停审，保留必要原图原表；**仅将草稿实际引用的 WebP 图片**从 `/tmp/doc-intake-arxiv/<slug>/images/` 复制到 assets 仓的 `media/images/<slug>/`。不产 HTML、不发布。

### Stage 2 · 直读、规划与写作（`full`）

1. **草稿先行与 OpenSpec 门禁**（必读 [`openspec-gate.md`](../blog-rules/references/openspec-gate.md)）：
   - 先检索 `drafts/` 确认存在用户实质草稿（非空白模板或原文摘录）。若尚未就绪，先交付提取素材、答疑与候选大纲，请用户更新草稿后再建正式大纲。
   - 运行 `openspec new change "<slug>"`（多篇用主题名），按 [`templates/content-change/`](../blog-rules/templates/content-change/) 填写 `proposal.md` / `design.md` / `tasks.md`。
   - `design.md` 的「核心问题与解法速览」和「文章内容大纲」是唯一规划载体：写清问题—动机—缺口、按数据流梳理的主要模块与原文定位、逐节结构、必备公式/表格/配图计划。区分论文事实与编辑归纳，避免把代理指标夸大为真实语义能力。
   - 经用户 Q&A 并正式确认 `design.md` 后再写入 `src/pages/`；若用户确认后结构有实质调整，先跑 `openspec-update-change`。（上游综述 change 已批复或用户明确豁免确认时，仍须建 change 且保留 Stage 3 审校。）
2. **可选辅助 lane**：仓库复现细节丰富时按需委派 `subagents/code-analysis.md`（先在隔离环境装最小依赖并做 smoke test，未通过不得写为已验证实现）；多图需专门裁选时委派 `subagents/image-collection.md`。
3. **撰写完整 HTML**（进入前必读 `~/gongshangzheng.github.io/.agents/skills/html-blog/SKILL.md` 与 [`phases/html-writing.md`](phases/html-writing.md)）：
   - 运行 `node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --notify` 生成 `src/pages/<slug>.html` 骨架。
   - **四合一写作依据**：`design.md` 已确认规划 + 链接的原始草稿（保留用户的直觉、例子、推导与教学顺序）+ `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`（及 WeKnora 原文）+ 可选 `paper-brief.md`/`code-analysis.md`。
   - 遵循 [`method-explanation.md`](../blog-rules/references/method-explanation.md) 与 **Motivation → Intuition → Mechanism** 教学递进（推荐 7-Part 骨架，可按论文实际合并章节并在 `design.md` 说明）；公式先讲意图再列 MathJax（`\(...\)` / `\[...\]`）并解释符号；表格必须指出关键数字说明什么。
   - **两步配图入库**：仅将 HTML 实际引用的 `.webp` 从 `/tmp/doc-intake-arxiv/<slug>/images/` 复制到 assets 仓的 `media/images/<slug>/`；可与原生 SVG（`report-figures`）/ Mermaid / JSXGraph 并列使用。用 `read` 工具结合正文与图注理解关键图片再落笔。
   - 正文重要事实句加 `#key#` 对应文末 `.sources li[data-cite-key]`，文末附 `.chapter-nav`。

### Stage 3 · 轻量审校（`full`，见 [`references/review-checklist.md`](references/review-checklist.md)）

1. **自动化检查前置**：先运行 `node lib/lint-html.js src/pages/<slug>.html`、`node build.js`、`npm test`、检查图片文件存在且 `> 1KB`。
2. **主 agent 一次过聚焦复核**：对照原文与 `design.md`/草稿核查核心贡献、抽查 5 项数值 + 核心公式与损失系数、推理硬件不臆造、来自 `.tex` `%` 注释代码的事实显式注明非发表正文、训练 10 项/实验 6 项披露表、草稿覆盖、术语译法，并用 `read` 视觉抽查 ≥ 2 张图/关键 SVG。
3. **按需升级**：仅当文章很长或高密度数值逐条核对工作量大时，按需委派 [`subagents/review-fidelity.md`](subagents/review-fidelity.md)（只出 P0/P1/P2 清单，不改文件）。P0 问题必须全部修复并重跑 `node build.js` 才能进入 Stage 4。

### Stage 4 · 发布与维护（`full`）

遵照 [`publishing.md`](../blog-rules/references/publishing.md) 与 [`references/cross-linking.md`](references/cross-linking.md)：
1. 用 `~/.venv/bin/python3 ~/gongshangzheng.github.io/scripts/check-sub-id.py --category <关键词> --suggest` 检查并分配 `sub_id`；若匹配同分类专题 Hub 页，同步更新 `chapter-list` 与相邻文章的 `.chapter-nav` 双向卡片。
2. 运行 `~/.venv/bin/python3 ~/gongshangzheng.github.io/scripts/cross-link.py` 补全站内 `.sources` 与正文首次出现链接。
3. 最后运行 `node build.js`、`npm test` 并检查 `git diff` 范围。

---

## Frontmatter 规范

**标题格式**（详见 `~/gongshangzheng.github.io/.agents/skills/blog-rules/references/series-rules.md`）：

| 类型 | 格式 | 示例 |
|------|------|------|
| 系列章节 | `<子分类>系列（序号）：主题` | `红外图像压缩系列（二）：学习式压缩` |
| 论文精读 | `<子分类>论文精读（序号）：论文名，副标题` | `红外图像压缩论文精读（三）：FreqKD，频率解耦蒸馏` |
| 工程解读 | `<子分类>工程解读（序号）：主题` | `数字人工程解读（一）：实时驱动管线` |
| 独立单篇 | 清晰直白标题 | `TiTok：1D 视觉分词器综述` |

- `tags`：3–5 个（硬上限 5）；`papers` 必填 arXiv/DOI 链接；有代码则填 `repos`；含公式填 `mathjax: true`。
- `aliases` 与 `sub_id`：分类由 `aliases` 中 `categories/...` 路径指定（参见 `~/gongshangzheng.github.io/.agents/skills/blog-categories/SKILL.md`），同级 `sub_id` 从 10 开始步长 10（同一 3 级路径内正文 10–90、精读 100+）。禁止使用废弃字段 `categories` / `subcategory` / `subsubcategory` / `hub`。
- **可选 `paper_*` 字段**（构建系统自动渲染顶部「论文信息」卡，勿在正文手写重复）：`paper_title`、`paper_authors`、`paper_affiliation`、`paper_venue`、`paper_doi`、`paper_url`、`paper_code`。

---

## 脚本边界与质量底线

| 脚本/工具 | 职责 | 边界 |
|---|---|---|
| `~/.agents/skills/doc-intake/scripts/doc_intake.py` | 统一提取 `extract`/`arxiv`/`arxiv-tmp`/`crop-figures`/`render-table`/`convert-figures` | 未显式传 `--media-dir` 时只写 `/tmp/doc-intake-arxiv/<slug>/` |
| `~/.agents/skills/weknora/scripts/weknora.py ingest-raw` | 归档 `meta.md`、`sources/<slug>.md`、`paper-brief.md` 与 `source.tar` 链接 | 写入本机 WeKnora `研究素材` |
| `scripts/check-sub-id.py` / `scripts/cross-link.py` | `sub_id` 冲突检查与站内交叉回链 | 不改动正文语义 |
| `node lib/lint-html.js` / `node build.js` / `npm test` | 语法配对、元素统计、站点构建与测试 | 单页写完即检 |

| 质量指标 | 最低门槛 |
|---|---|
| HTML 正文总量 | 常规论文 ≥ 3000 字；复杂系统/综述 ≥ 4000 字 |
| 推荐分段字数 | Part 1+2 ≥ 500；Part 3 方法 ≥ 1000；Part 4 训练 ≥ 500（含 10 项披露表）；Part 5 推理 ≥ 500（实时 ≥ 700）；Part 6 实验 ≥ 600（含 6 项披露表）；Part 7 讨论 ≥ 300；代码分析（若有）≥ 400 |
| 图示、公式与引用 | 原图与原生 SVG / Mermaid / JSXGraph 并列；≥ 2 完整公式（MathJax 标准命令）；≥ 3 具体超参数；≥ 1 baseline 数值表；≥ 1 消融发现；重要事实全带 `#key#` |

---

## 故障处理

- **deepxiv 不可用或解析失败**：先跑 `doc_intake.py extract <pdf> -o /tmp/doc-intake-arxiv/<slug>/sources/`，失败兜底用 `pdftotext -layout <pdf> .../sources/<slug>.md`。若本地 MinerU 报 `quality_tier_unavailable`，提示用户选择下载本地权重、`--tier flash` 或授权云端 `--remote`。
- **仅提供标题**：通过 `web-search` 查找 arXiv / Semantic Scholar 链接后正常启动 Stage 1。
- **审校发现缺口**：直接回 `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`（或 WeKnora `研究素材`）补齐原文证据后修正 HTML。
