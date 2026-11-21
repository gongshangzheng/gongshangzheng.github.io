## Why

库内 `categories/AI/数字人` 已有 20 篇（系列一至十九），但主线是"生成得像"：唇部重绘、动作空间、3DGS/NeRF、整帧生成、流式蒸馏、身份一致性、指标与产品图谱。这些文章回答"怎么把一个人生成出来"，没有系统回答"它能不能和人交互"——谁决定何时开口、被打断怎么办、听到对方说话时脸上该有什么反应、这些能力怎么测。

缺口具体有四处。第一，交互与生成的边界没有讲清：世界模型（Genie 系列）与数字人都属于"外部事件进入正在生成的流"，但任务目标不同，混为一谈会把环境一致性误当人物交互能力。第二，架构演进方向没有梳理透彻：传统数字人多为 Pipeline 级联拼装（VAD $\to$ ASR $\to$ LLM $\to$ TTS $\to$ 单向播报），延迟高且无法做到自主掌控话轮；而以全双工（Full-Duplex）与长程状态维持为代表的原生交互架构正在成为核心研究方向。第三，指标没有分层且缺乏真值对齐分析：现有文章把 FID、LSE-D、CSIM 与 rPCC、人评混为一谈，面对“反应具有一对多非确定性”的交互现实，未能解释模型如何避免平均脸崩溃、如何构建真值与进行偏好对齐。第四，闭源产品（如 Higgs Realtime Duplex）的能力只有宣传口径，缺少可核验的事实基线。

本批内容补这四个缺口。已有素材：`drafts/digital-human/avatar-interaction-motion-research.org` 记录了 Genie 4 官方说法核验、全双工协议与长程状态维持、三条论文路线与指标总账；三路只读调研（run `b20f80b4`）给出论文表、数据集表与指标计算方式；Semantic Scholar 引用链可从 Avatar Forcing（2601.00664）扩展出同族论文。

## What Changes

### 文章清单

| slug | 标题（含系列编号） | 类型 | 目标位置 | 产出物 |
|------|------------------|------|---------|--------|
| `interactive-digital-human-hub` | 可交互式数字人系列总览：从"生成得像"到"接得住" | 系列总览 | `categories/AI/数字人/可交互式数字人`；sub_id 0 | `src/pages/interactive-digital-human-hub.html` |
| `interactive-digital-human-state` | 可交互式数字人系列（一）：状态、知识与记忆——数字人到底记住了什么 | 系列章节 | 同上；sub_id 10 | `src/pages/interactive-digital-human-state.html` |
| `interactive-digital-human-emotion` | 可交互式数字人系列（二）：情绪与表达——从多模态感知到情感适切驱动 | 系列章节 | 同上；sub_id 20 | `src/pages/interactive-digital-human-emotion.html` |
| `interactive-digital-human-modality` | 可交互式数字人系列（三）：多模态协调——通道定义、解耦融合与冲突容错 | 系列章节 | 同上；sub_id 30 | `src/pages/interactive-digital-human-modality.html` |
| `interactive-digital-human-timing` | 可交互式数字人系列（四）：话轮与时序——全双工交互、自主附和与流式使能 | 系列章节 | 同上；sub_id 40 | `src/pages/interactive-digital-human-timing.html` |
| `interactive-digital-human-metrics` | 可交互式数字人系列（五）：交互能力怎么测——四层指标、非确定性真值与防作弊手册 | 系列章节 | 同上；sub_id 50 | `src/pages/interactive-digital-human-metrics.html` |
| `interactive-digital-human-products` | 可交互式数字人系列（六）：产业现状与工程实态——全双工基座对决级联 Pipeline | 系列章节 | 同上；sub_id 60 | `src/pages/interactive-digital-human-products.html` |

- **新增**：上表 7 篇（Hub + 6 篇章节）。系列归属新三级分类 `categories/AI/数字人/可交互式数字人`，与既有"数字人系列（一）…（十九）"并列而不混编，避免标题前缀与 sub_id 谱段冲突。
- **更新**：既有 `digital-human-streaming-distillation.html`（系列七）与 `digital-human-training-inference-benchmark.html`（系列九）在发布后补交叉回链，指向本系列对应章节；本轮不改其正文。
- **草稿**：`drafts/digital-human/avatar-interaction-motion-research.org` 继续作为素材稿累积核验记录；正文大纲确认前不改写为文章稿。
- **Hub**：新建 `interactive-digital-human-hub`，发布时同步 chapter-list、阅读路径与关系图。

## Capabilities

### New Capabilities

- `interactive-digital-human-series`：本系列作为一组可验收交付，要求每篇的来源可追溯、论文事实与官方声称分离、指标给出计算方式与适用边界、系列编号与 Hub 收录一致。

### Modified Capabilities

无。既有文章与分类规范不变；新分类需在 `data/category-names.json` 注册英文 slug，属于本批交付的一部分。

## Impact

- `src/pages/`：新增 7 个 HTML；不改既有文章正文。
- `drafts/digital-human/`：数字人专属草稿子目录，包含主素材稿 `avatar-interaction-motion-research.org`、长时漂移与动力学状态空间抗漂移体系稿 `avatar-motion-drift-analysis.org`、以及级联架构物理极限与原生统一音视频世界模型范式转移稿 `avatar-unified-audio-visual-paradigm.org`；发布后回填状态。
- `raw/`：为确定的重点论文建立 `raw/<slug>/`，已包含正文与 WebP 原图：
  - `raw/interactive-echo/`（ECHO 2603.17427）
  - `raw/interactive-vico/`（ViCo 2307.02090）
  - `raw/interactive-avatar-forcing/`（Avatar Forcing 2601.00664）
  - `raw/interactive-digital-human/`（落盘的 10 份结构化素材原始包：00 至 09）
- `data/category-names.json`：已完成注册 `"可交互式数字人": "interactive-digital-human"`。
- 构建验证：`node build.js`、`scripts/check-sub-id.py`、`scripts/lint-html.js`。
- **不涉及**：后端、模型代码、已发布文章正文改写、部署。

## 已决事项（用户 2026-11-12 确认采纳默认）

1. 系列归属：新建三级分类 `categories/AI/数字人/可交互式数字人`，sub_id 0 + 10–60，不与既有“数字人系列（N）”混编。
2. 篇数与拆分：根据用户指导彻底重构为 6 章 + Hub。世界模型为上位总目标，流式作为时序使能条件，聚焦状态/知识/信息、情绪、模态、时序全双工、指标和现状。引用图谱与待读清单并入 Hub 附录。
3. 闭源产品一章的范围：收录厂商能力声称但一律标“官方声称”，并与可核验的技术细节分列。
4. X 帖子边界：作为行业动向与线索，不作为技术事实依据。
