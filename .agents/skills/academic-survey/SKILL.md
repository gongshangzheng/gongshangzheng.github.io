---
name: academic-survey
description: |
  博客仓库的学术综述（Survey）写作与发布；只查论文或通用调研用全局 academic-research。四阶段流程：
  1. 多数据库检索与分层论文池 → 2. 多 subagent 并行 `read-article collect` 直读全文产出 `paper-brief.md` →
  3. 跨论文主题重组、OpenSpec 草稿门禁与 HTML 写作 → 4. 轻量审校与发布。
  不按单篇论文罗列流水账，按任务/技术路线/对比矩阵/时间线/开放问题重构综述。
  触发词：写综述博客、把学术调研发布到博客、更新博客 survey、academic survey article。
  注意：单篇论文深读直接用 read-article。
metadata:
  default-enabled: true
  replaces: [arxiv-search]
---
## Python 环境

需要运行 Python 脚本或安装 Python 包时，默认使用全局虚拟环境：

- Python: `~/.venv/bin/python`
- Pip: `~/.venv/bin/pip`

除非用户明确要求使用其他环境，或正在检查系统 Python，否则不要使用裸 `python`、`python3`、`pip` 或 `pip3`。

# Academic Research — 学术领域深度调研

对学术主题进行系统检索、并行深读与跨论文重组，交付结构化 HTML 综述或系列专题（通过 `html-blog` 直接发布）。

## 模式与共享引用

| 模式 | 触发场景 | 执行阶段 | 默认交付 |
|---|---|---|---|
| `survey-full`（默认） | 新写或系统重写学术综述 | Stage 1 → 4 | `src/pages/<slug>.html`（或系列 + Hub） |
| `paper-pool` | 只需检索清单与领域地图 | Stage 1 | `/tmp/doc-intake-survey/<topic>/paper-pool.md` |
| `deep-read` | 已有论文池，并行深读产出简报 | Stage 2 | 各论文 `paper-brief.md` + WeKnora `研究素材` |
| `revision` | 升级或修复已有综述 HTML | 旧文核查 + Stage 3–4 | 更新后的 HTML 与构建校验 |

**共享引用**（按需读取）：
- 检索入口与记录规范：[`references/scholarly-search.md`](references/scholarly-search.md)（学术检索由全局 `~/.agents/skills/academic-research/SKILL.md` 负责，库内 `arxiv-paper-digest` 补充 arXiv 字段检索）
- 单篇深读规范：[`../read-article/SKILL.md`](../read-article/SKILL.md)（Stage 2 使用其 `collect` 模式）
- 库内检索、草稿与 OpenSpec 门禁、系列、配图与发布：[`pre-generation-search.md`](../blog-rules/references/pre-generation-search.md)、[`openspec-gate.md`](../blog-rules/references/openspec-gate.md)、[`series-rules.md`](../blog-rules/references/series-rules.md)、[`image-priority.md`](../blog-rules/references/image-priority.md)、[`publishing.md`](../blog-rules/references/publishing.md)
- 分类与 `sub_id`：[`../blog-categories/SKILL.md`](../blog-categories/SKILL.md)；HTML 组件与写入：[`../html-blog/SKILL.md`](../html-blog/SKILL.md)

---

## Stage 1 · 多源检索与论文池

1. **前置查库与旧文盘点**：按 `pre-generation-search.md` 检索站内已有文章、草稿及 WeKnora `研究素材`/`论文库`。若属于综述更新（`revision` 或升级旧文），先读取旧文提取可保留数据与结构缺口，并牢记硬约束：**旧文盘点、写作策略与升级对比只留在内部工作区，最终 HTML 直接面向完全不知旧文的新读者论述主题本身**。
2. **多源检索**：按全局 `academic-research` 的 `pubmed.py`、DeepXiv、`s2.py`、`openalex.py`、Google Scholar 与 `arxiv-paper-digest` 组合检索 检索核心综述、里程碑工作与最新代表作，记录检索式与日期。
   ```bash
   cd ~/gongshangzheng.github.io/.agents/skills/arxiv-paper-digest && \
   .venv/bin/python -c '
   from src.arxiv_search import Query, Taxonomy, search_arxiv
   kw = "your topic keywords"
   for tag, q, n in [("S", Query.title(["survey","review","tutorial"]) & Query.abstract(kw) & Query.category(Taxonomy.cs), 10),
                     ("R", Query.abstract(kw) & ~Query.title(["survey","review"]) & Query.category(Taxonomy.cs), 20)]:
       for p in search_arxiv(q, max_results=n, sort_by="relevance" if tag=="S" else "submitted"):
           print(f"{tag} | {p.arxiv_id.split(\"/\")[-1]} | {p.title}")
   '
   ```
3. **分层论文池**：输出 `/tmp/doc-intake-survey/<topic>/paper-pool.md`，分四层标注并同步建论文级 todo：
   - `core-survey`（3–5 篇高质量综述）
   - `must-read-paper`（领域基石、里程碑与关键 SOTA）
   - `route-representative`（各分支路线典型方法）
   - `context-only`（背景与辅助对照）

---

## Stage 2 · 并行深读（Multi-Subagent Fan-Out）

将 `paper-pool.md` 中的论文分组并行派发给多个 subagent（模板见 [`subagents/paper-reader.md`](subagents/paper-reader.md)），每个 subagent 负责 1 篇重点论文（或 2–3 篇关联短文），调用 `read-article` 的 **`collect` 模式**直读全文：

1. **全文与原图提取**（arXiv 首选 `deepxiv` + `doc_intake.py arxiv --assets-only`，非 arXiv 走 `doc_intake.py extract`；先查 WeKnora 避免重复解析）：候选 WebP 暂存在 `/tmp/doc-intake-arxiv/<slug>/images/`。
2. **输出单一 `paper-brief.md`**：每个 subagent 直读全文后一次写出 `/tmp/doc-intake-arxiv/<slug>/paper-brief.md` 并归档至 WeKnora `研究素材`，包含问题/缺口、方法与公式、训练/推理与硬件配置、定量结果与消融、局限性、候选图清单、高频共引论文及原文锚点；`core-survey` 额外提取研究范围、双分类观点、数据集、指标、代表方法表与 5–10 条可引用 claim。
3. **引文回流**：若某篇前置论文被多篇核心文献共同高频引用而未入池，及时追加进 `paper-pool.md` 并补派深读。
4. **单篇精读按需发布**：Stage 2 默认产出 `paper-brief.md` 供综述整合；仅当用户明确需要单篇独立精读页时，再对指定论文额外执行 `read-article full`。

---

## Stage 3 · 主题重组、门禁与写作

### 3.1 跨论文重构原则（不罗列论文流水账）

主 agent 汇总全部 `paper-brief.md`（必要时回读 `sources/<slug>.md` 原文与公式细节），按认知逻辑重构整篇综述：

1. **开头 20% 建立基础框架**：清晰界定领域建模问题、输入输出、关键约束、优化目标、常见误解与最小术语表。
2. **双 Taxonomy 严格分离**：分别构建 **任务 Taxonomy**（应用任务/数据输入输出划分）与 **技术路线 Taxonomy**（表示/架构/优化范式划分），每个类别说明边界、不适用场景、代表论文（至少 2 篇或 1 篇核心综述 + 1 篇代表作）与评测重点。
3. **定量方法对比矩阵（≥ 3×3）**：横向对比表示形式、驱动信号、训练数据、输出形式、实时性/FPS/延迟、可控性、具体指标数值与工程可得性，未披露项明确标注。
4. **阶段演进时间线（≥ 3 个阶段，每段 ≥ 150 字）**：提炼每阶段的共同瓶颈、设计共识与范式转折原因，不按年份堆砌标题。
5. **重点论文与实验分析**：每篇 `must-read-paper` 与核心路线代表作均须在正文中给予实质论述（问题、相对变化、核心公式、关键证据与局限，而不只出现在表格），吸收核心 survey 的核心结论；包含**训练/实验配置披露表**。
6. **开放问题（≥ 5 个，每条 ≥ 50 字）**：说明为何仍未解决及背后文献证据。

**大领域系列拆分**：当论文池 > 8 篇或涵盖多范式与理论/工程/选型多重目标时，在同一 `aliases` 分类路径下拆分为 **3–6 篇系列专题 + Hub 总览页**，遵守 `series-rules.md` 与 `blog-categories/SKILL.md`（`sub_id` 步长 10，开篇交代系列定位、文末加双向 `.chapter-nav`；如数字人统一用 `categories/AI/数字人`）。

### 3.2 草稿门禁、HTML 撰写与两步配图

1. **草稿与 OpenSpec 门禁**：`paper-pool` / `deep-read` 豁免。写 HTML 前先核对 `drafts/` 是否已有用户实质草稿，再建 OpenSpec change（`blog-rules/templates/content-change/`），在 `design.md` 写明文章结构大纲、系列定位（若拆分）与图文来源计划，经用户确认后才写入 `src/pages/`。
2. **直写 HTML**：读取 `html-blog/SKILL.md` 后用 `capture.js` 建骨架，主 agent 直接写入完整 HTML（≥ 6000 字，单个主子方向 ≥ 800 字，清晰使用 `h2`/`h3`/`h4` 层级）。
3. **两步配图入库**：从各论文 `/tmp/doc-intake-arxiv/<slug>/images/` 选取重要架构/pipeline/实验对比原图，**仅将正文实际引用的 `.webp` 复制进 assets 仓的 `media/images/<slug>/`**（重要论文优先配至少 1 张核心原图，不可取得时须配等效原生 SVG / Mermaid / JSXGraph 并说明替代理由）。遵循 `report-figures/SKILL.md`、`image-priority.md`；禁 AI 生图与低清预览图。
4. **引用与干净正文**：重要事实句用 `#key#` 对应 `.sources li[data-cite-key]`；公式使用标准 MathJax 命令（禁用 `\vp`/`\eps` 等非标准缩写）；`.cap` 只描述图片内容。**最终正文不得出现 `/tmp/` 路径、`file:line`、内部编号占位或写作过程元叙述**。

---

## Stage 4 · 轻量审校与发布

1. **自动化检查**：运行 `node lib/lint-html.js src/pages/<slug>.html`（检查标签配对、废弃 frontmatter 与元素统计）、`node build.js`、`npm test` 与 `scripts/check-sub-id.py`。
2. **主 agent 一次过聚焦审校**：回原始论文/简报抽查 ≥ 5 项具体数值与核心公式；逐一确认双 Taxonomy 分离、对比矩阵、所有重要论文都有正文论述与图示、`.sources` 一一对应、`read` 工具视觉检查核心图片/SVG。大型或系列综述可按需委派 [`subagents/review.md`](subagents/review.md) 输出 P0/P1/P2 清单。
3. **发布收尾**：修复 P0 后重跑 `node build.js`；更新匹配 Hub 页与相邻 `.chapter-nav`；运行 `~/.venv/bin/python3 ~/gongshangzheng.github.io/scripts/cross-link.py` 补全回链；按 `blog-rules/references/publishing.md` 完成发布校验。

---

## 失败边界（任一项未满足必须停下补齐）

- 重要论文或核心 survey 只读摘要、未走 `read-article collect` 原文深读；
- 正文按论文逐篇堆叠摘要，缺少问题定义、双 Taxonomy 分离、定量对比矩阵或开放问题；
- 关键数值/时间线无法回溯原始来源，或正文泄露 `/tmp/` 路径、`file:line`、旧文升级元叙述；
- 出现 AI 生图、低清预览图、失效图片路径、非标准 LaTeX 命令、`lint-html.js` 报错或构建失败。
