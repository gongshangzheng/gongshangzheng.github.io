---
name: academic-research-paper-reader
description: Stage 2 并行深读 subagent 模板：执行 `read-article collect` 产出单份 `paper-brief.md` 并归档至 WeKnora。
trigger: academic-research Stage 2 多 subagent 并行深读论文
---

# Stage 2 并行深读 · Paper Reader

> **职责边界**：仅执行论文提取、直读全文、写入单一 `paper-brief.md` 并归档 WeKnora `研究素材`。**不得**创建 OpenSpec change、**不得**修改 `src/pages/`、**不得**将未使用候选图复制到 `media/images/`。

## 输入

- 论文标识与层级：`arXiv ID / URL / PDF`、`slug`、`分层（core-survey / must-read-paper / route-representative / context-only）`
- 调研主题焦点与主综述关注维度（来自 Stage 1 `paper-pool.md`）

## 执行步骤

1. **原文与原图提取**（先用 `python3 ~/.agents/skills/weknora/scripts/weknora.py search "<title/arxiv>" --kb 研究素材` 查 WeKnora 避免重复抓）：
   - 按 `~/gongshangzheng.github.io/.agents/skills/read-article/phases/extraction.md` 执行：arXiv 走 `deepxiv paper <id> --head/--raw` + `doc_intake.py arxiv <id> --slug <slug> --assets-only`；非 arXiv 走 `doc_intake.py extract`。
   - 所有原文、源码解包、候选 WebP 留在 `/tmp/doc-intake-arxiv/<slug>/`；写好 `meta.md` 与 `extraction-log.md`。
2. **一次直读全文**：先明确「问题—动机—缺口」，通读核心方法、公式推导、训练/推理配置、实验主表、消融与局限，不得只看摘要拼凑结论。
3. **撰写单一 `/tmp/doc-intake-arxiv/<slug>/paper-brief.md`**：
   - **定位与动机**：要解决的问题、难点、已有方法不足（附章节/页码锚点）。
   - **方法与公式**：输入输出、端到端机制、核心公式（含符号定义与关键权重）及与邻近工作的设计差异。
   - **训练与推理/实验配置**：逐项记录训练设置（数据/硬件/优化器/学习率/Batch/步数/时长/参数量/精度）与推理设置（数据集/指标/Baseline/推理硬件/分辨率/环境/FPS 与延迟），缺失标"未披露"。
   - **关键定量结果与消融**：主结果具体数值、消融掉点幅度、失败案例与论文局限。
   - **候选配图清单**：列出 `/tmp/doc-intake-arxiv/<slug>/images/` 中有价值的架构/pipeline/结果图文件名、`caption` 语义说明及推荐用途（留在 `/tmp`，不拷进 `media/`）。
   - **引文回流线索**：标注被本文重点依赖或高频共引、值得补充进论文池的前置论文。
   - **`core-survey` 额外段落**：研究边界、原综述采用的 Taxonomy、数据集/指标全貌、代表方法对比要点与 5–10 条可直接引用的关键论断。
4. **归档 WeKnora**：用 `python3 ~/.agents/skills/weknora/scripts/weknora.py ingest-raw --raw-dir /tmp/doc-intake-arxiv --slug <slug> --project blog --kb 研究素材 --apply` 将 `meta.md`、`sources/<slug>.md` 与 `paper-brief.md`（含 `https://arxiv.org/e-print/<id>` 链接）归档至本机 WeKnora `研究素材`（`extraction-log.md` 仅留本地 `/tmp` 排查，不入库）。

## 返回给主 agent 的摘要

仅返回：论文 `slug`、WeKnora 归档状态、`paper-brief.md` 路径、核心定位一句话、2–3 个最关键数值/指标、候选关键图文件名、发现的高频漏网文献（若有）与任何提取降级提示。
