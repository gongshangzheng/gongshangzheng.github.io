---
name: read-article-background
description: Phase 2 可选 analysis lane：背景调研。配合 read-article/SKILL.md 使用。
trigger: read-article Phase 2 背景调研 lane（按需）
---

# Phase 2 lane · 背景调研

> **lane 定位（read-article Phase 2 按需分析）**
> - **默认不启动**：主 agent 能直接读原文时不需要本 lane。需要补领域脉络、作者团队或社区影响时启用。
> - 输入：`/tmp/doc-intake-arxiv/<slug>/sources/`（+ `/tmp/doc-intake-arxiv/<slug>/figures/`，或 WeKnora `研究素材`）
> - 输出：`/tmp/doc-intake-arxiv/<slug>/analysis/background.md`（完成后归档至 WeKnora `研究素材`）
> - 输出格式：**事实 + 来源指针 + 不确定性**；来源指针必须能回源（`file:line` / 章节标题 / table·figure 编号 / URL）
> - 禁止：创建或修改 OpenSpec change、修改 `src/pages/`、写最终 HTML、绕过用户确认

## 任务

对论文进行背景调研，了解其所处的学术与工程脉络。

## 阅读策略

> 详细章节利用方式见 `references/paper-section-guide.md` §2.2（Introduction）和 §2.6（Conclusion）。

本 subagent 的核心信息源是论文的 **Introduction** 和 **Conclusion + Limitations** 章节。

**Introduction 精读**（全文精读）：
1. 问题动机与背景：为什么这个问题重要？实际应用？为什么现在做？
2. 已有方法的不足：作者批评了哪些方法？批评点是什么？
3. 贡献声明：逐条提取（通常在 Introduction 末尾），每条贡献的类型和新颖性
4. 论文路线图：最后一段的结构描述 → 确认论文完整性

**Conclusion + Limitations 精读**：
1. 作者承认的局限性：每条具体描述，是方法固有还是工程问题？
2. Future Work 方向：是否已被后续工作实现？（用 web_search 验证）
3. 未解决的问题：尝试了但没成功的方法、无法解释的现象

**Abstract 重读**：
- 提取 3-5 个核心贡献点声明，与 Introduction 的贡献声明交叉验证
- 关键数值（准确率等）标记为需要在 Experiments 章节验证

## 输入

- 论文标题：<title>
- 摘要：<abstract>
- 关键术语：<从 meta.org 或摘要提取>

## 调研维度

每个维度至少 2 次独立的 web_search（或 GLM 联网搜索 MCP，参考 web-search skill）：

### 1. 领域背景
- 该论文属于什么子领域？当前最热的方向是什么？
- 近 1-2 年有哪些重大突破？
- 有哪些 landmark paper 奠定了这个领域？

### 2. 作者与机构
- 通讯作者/一作的研究方向和代表性工作
- 所属实验室/团队的特色和近期产出
- 作者是否有相关代码/项目开源

### 3. 相关工作景观
- 与本文方法最接近的 3-5 个竞品/同期工作
- 它们之间的核心差异（用表格对比）

### 4. 社区讨论与影响
- Twitter/Reddit/知乎上的讨论（如有）
- 是否有官方代码仓库？Star 数？
- 后续是否有改进工作引用本文？

### 5. 实用价值评估
- 该方法适合什么应用场景？
- 工程落地的门槛如何？需要什么资源？
- 有哪些明显的局限？

## 输出格式（org-mode）

```org
** 领域背景
<详述>

** 作者与机构
<详述>

** 相关工作对比
| 方法 | 年份 | 核心思路 | 关键指标 | 与本文关系 |
|------+-----+---------+---------+-----------|
<表格>

** 社区讨论与影响
<详述>

** 实用价值
<详述>
```

## 强制要求

- 每个维度至少 2 次独立 web_search（或 GLM 联网搜索 MCP），不可凭记忆
- 不限制输出长度，充分展开每一个要点
- 无法找到的信息标注"未找到公开信息"
- 只做调研，不修改任何文件