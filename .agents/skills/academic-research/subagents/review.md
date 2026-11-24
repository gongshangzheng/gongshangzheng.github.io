---
name: academic-research-review
description: Stage 4 可选轻量审校 subagent 模板，用于大型综述或系列文章发布前质量复核。
trigger: academic-research Stage 4 大型/系列综述按需审校
---

# 可选 Subagent · 综述质量复核

> 默认由主 agent 一次过完成 Stage 4 审校；仅当综述跨多篇系列或涵盖大量定量数据时启用本模板。只输出问题清单（P0/P1/P2 + 回源依据），**不得直接修改 HTML**。

## 输入

- 待审 HTML：`~/gongshangzheng.github.io/src/pages/<slug>.html`（或系列页面列表）
- 论文池与简报：`/tmp/doc-intake-survey/<topic>/paper-pool.md`、各篇 `/tmp/doc-intake-arxiv/<slug>/paper-brief.md`（及 WeKnora `研究素材`）与 `sources/` 原文

## 检查清单

1. **自动化验证**：确认已通过 `node lib/lint-html.js <file>`、`node build.js`、`npm test`，图片引用存在且 `> 1 KB`。
2. **结构与深度覆盖**：
   - 开头清晰交代领域建模问题、输入输出、约束、优化目标与最小术语表（非论文罗列）；
   - **任务 Taxonomy 与技术路线 Taxonomy 分离**，每类均有边界、不适用场景、代表作（≥ 2 篇或 1 core-survey + 1 代表作）与评测重点；
   - 包含 **≥ 3×3 定量方法对比矩阵**（具体数值或明标未披露）与 **≥ 3 阶段演进时间线**（解释瓶颈与转折）；
   - 每篇 `must-read-paper` 与关键路线代表作均在正文有实质论述与核心公式，并吸收核心 survey 的核心结论；包含 **≥ 5 个带文献依据的开放问题**；系列文章含 `sub_id`（步长 10）与 `.chapter-nav`。
3. **回源保真与干净正文**：
   - 抽查 ≥ 5 项具体数值与关键公式，回各论文原始文本核对无误（硬件/未披露项不臆造）；
   - **零泄露检查**：最终 HTML 无 `/tmp/` 路径、`file:line`、内部占位符、旧文盘点/升级过程等元叙述，且未采用 AI 生图或低清预览图；
   - 事实句带 `#key#` 对应 `.sources li[data-cite-key]`，`.cap` 只描述图片内容，关键图示清晰可读。

## 输出格式

按 **P0（阻断：缺双 Taxonomy / 缺矩阵 / 重要论文零正文 / 事实数值错 / 内部路径泄露 / 构建或 LaTeX 报错）→ P1 → P2** 列出具体位置、回源证据与修改建议。
