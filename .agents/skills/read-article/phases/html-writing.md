---
name: read-article-html-writing
description: Stage 2 HTML 撰写与教学结构规范，配合 read-article/SKILL.md 与 html-blog/SKILL.md 使用。
---

# Stage 2 · HTML 撰写

> **前置条件**：
> 1. 已读取 `~/gongshangzheng.github.io/.agents/skills/html-blog/SKILL.md`
> 2. OpenSpec change 的 `design.md`「文章内容大纲」已获用户确认
> 3. 写作依据齐全：`design.md` + 链接的 `drafts/` 原始草稿 + `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`（或 WeKnora `研究素材`）+ 可选 `paper-brief.md`

写作时逐章对照原始草稿中的思考、直觉、例子与推导，遵守 [`openspec-gate.md`](../../blog-rules/references/openspec-gate.md) 与 [`method-explanation.md`](../../blog-rules/references/method-explanation.md)，由主 agent 直接完成完整 HTML 撰写。

---

## 1. 创建骨架与 Frontmatter

```bash
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --notify
```

产出 `~/gongshangzheng.github.io/src/pages/<slug>.html` 后按 `SKILL.md`「Frontmatter 规范」填全字段：

```yaml
---
title: "<按系列或独立规范命名>"
description: "一句话概括论文核心贡献"
created_at: <YYYY-MM-DDTHH:mm:ss>
updated_at: <YYYY-MM-DDTHH:mm:ss>
tags: [<领域>, <方法>, <关键技术>]  # 3-5 个，硬上限 5
aliases: ["categories/AI/<从 blog-categories 选取>"]
papers: ["https://arxiv.org/abs/xxxx.xxxxx"]
repos: []
sub_id: <步长 10，经 check-sub-id.py 校验>
paper_title: "<论文原标题>"
paper_authors: "<作者>"
paper_affiliation: "<单位>"
paper_venue: "<期刊/会议 + 年份>"
paper_url: "https://arxiv.org/abs/xxxx.xxxxx"
paper_code: "<开源状态或仓库 URL>"
mathjax: true
hero_title: "<论文短标题>"
hero_sub: "<会议/年份 · 团队>"
hero_tagline: "<核心贡献一句话>"
---
```

> 不使用 `categories` / `subcategory` / `subsubcategory` / `hub` 等废弃字段；填写 `paper_*` 后勿在正文重复手写论文信息 `info-box`。

---

## 2. 教学式深度写作与组件运用

目标读者具备 ML/DL 基础但不熟悉当前细分方向。每个核心章节采用 **Motivation → Intuition → Mechanism** 三层递进：先交代上代方法的瓶颈与需求，再用类比建直觉，最后展开架构设计、公式（先意图再数学式再符号说明）与工程取舍。禁用"X 提出了 Y、使用了 Z、取得了好结果"式的平铺摘要与公式轰炸。

| 组件 | 用途与节奏 |
|------|-----------|
| `.ch` + `.ch-title` | 每个逻辑大节（引言/问题/方法/训练/推理/实验/讨论） |
| `.ch-subtitle` / `<h3 class="section-title">` | 节内子模块划分 |
| `.def-box` / `.theorem-box` | 核心定义、损失函数、优化目标、定理分析 |
| `.callout` / `admonition` | 一句话关键发现或反直觉结论（`.callout`）；复现技巧与局限警告（`admonition tip/warning`） |
| `.example-box` / `code-tabs` | 具体计算示例或关键代码段（同一 `ch` ≥ 2 例需用 `code-tabs collapsible example-tabs`） |
| `.table-wrap` | 方法对比、训练/实验配置表、消融表；每个表格后须点明数字揭示的结论 |
| `.photo` + `.cap` | 论文原图紧跟相关段落；`.cap` 只描述图示内容，出处入 `.sources` |
| `.quote` / `{{< details >}}` | 关键原文逐字引用；次要证明推导与完整伪代码折叠收纳 |
| `{{< mermaid >}}` / `{{< jsxgraph >}}` / 原生 `<svg>` | 流程架构、数学曲线与机制示意，与原图并列使用（详见 `blog-syntax` 与 `~/.agents/skills/report-figures/SKILL.md`） |

```html
<!-- 示例：先讲意图，再用 def-box 包裹公式 -->
<p>为了让编码器学到通用表示，作者最小化重建均方误差并加入权重衰减防止过拟合：</p>
<div class="def-box">
  <h3>重建损失函数</h3>
  <p style="text-align:center">\[ L = \frac{1}{N}\sum_{i=1}^{N}\|f(x_i) - y_i\|^2 + \lambda\|\theta\|^2 \]</p>
  <p>其中 \(f\) 为编码器，\(x_i, y_i\) 为输入与目标，\(\lambda\) 为正则权重。</p>
</div>
```

---

## 3. 推荐 7-Part 章节结构

允许根据论文实际合并调整（须记入 `design.md`），核心要素不缺：

1. **引言（≥ 250 字）**：一句话点明解决的问题、研究价值与核心 Insight 预告。
2. **问题分析 / Insight（≥ 250 字）**：已有方案缺口（对比表更佳）、本文突破口与类比直觉。
3. **方法核心（≥ 1000 字）**：端到端输入→输出全链路；逐模块拆解职责与设计动机；≥ 2 个完整 MathJax 公式（先意图后符号）；架构原图 + Mermaid/SVG 流程示意。
4. **Training Pipeline（≥ 500 字）**：数据、采样、条件与损失；**必须含训练配置披露表（10 项）**：训练数据 / 训练硬件 / 优化器 / 学习率 / Batch size / 训练步数 / 训练时长 / 模型参数量 / 精度格式 / Checkpoint 策略，缺失项明标"原文未披露"。
5. **Inference Pipeline（≥ 500 字，实时类 ≥ 700 字）**：输入准备 → 生成/解码 → 后处理；实时模型须交代 Streaming Pipeline（chunk、cache、causal mask、首帧延迟、RTF 等）。
6. **实验配置与分析（≥ 600 字）**：
   - **实验配置披露表（6 项）**：评测数据集 / 评测指标 / Baseline 方法 / **推理硬件** / 推理分辨率 / 推理环境（未提及严禁臆造 GPU）。
   - 主实验定量对比表（含具体数值与解读）、消融实验（去掉某模块后的掉点幅度）、定性与失败案例。
   - **数字人 / Talking Head 专项检查**：除 FID/FVD/LPIPS/PSNR 画质外，须覆盖音画同步（LSE-C/LSE-D/SyncNet）、身份一致（CSIM/ArcFace）、表情动作自然度、长时稳定性与实时性能（FPS/延迟/显存）；若论文仅报画质指标须明示盲区。
7. **讨论与总结（≥ 300 字）**：核心价值、边界局限（含源码实现隐含假设）与可操作的后续启发。

---

## 4. 配图选择、理解与入库

从 `/tmp/doc-intake-arxiv/<slug>/images/` 筛选正文（或草稿）实际引用的 `.webp` 配图，**按需逐张复制**进仓库：

```bash
mkdir -p /Volumes/LEGION_PSSD/assets/media/images/<slug>/
cp /tmp/doc-intake-arxiv/<slug>/images/<selected-fig>.webp /Volumes/LEGION_PSSD/assets/media/images/<slug>/
```

```html
<div class="photo">
  <img src="https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/<filename>" alt="描述" loading="lazy">
  <div class="cap">图 N：图片内容描述</div>
</div>
```

**图片理解协议**：插图前先用 `read` 工具直接查看图片（结合图题与正文对应段），识别模块、箭头、输入输出、坐标轴与数值趋势；视觉推断需与原文、表格及附录互相印证，不臆测图中未画出的细节。

---

## 5. 文末引用与章节导航

重要事实句在行内以 `#key#` 标注，文末列出 `.sources`（每条绑定 `data-cite-key`）并接 `.chapter-nav`：

```html
<div class="sources">
  <h3>参考来源</h3>
  <ul>
    <li data-cite-key="<Key>"><a href="https://arxiv.org/abs/XXXX.XXXXX" target="_blank">作者 et al. "论文标题." 会议 年份.</a></li>
  </ul>
</div>

<div class="chapter-nav">
  <a class="nav-card nav-prev" href="prev-article.html"><span class="nav-arrow">←</span><span class="nav-label">上一篇</span><span class="nav-title">上一篇标题</span></a>
  <a class="nav-card nav-hub" href="hub-page.html"><span class="nav-label">枢纽页</span><span class="nav-title">枢纽页标题</span></a>
  <a class="nav-card nav-next" href="next-article.html"><span class="nav-arrow">→</span><span class="nav-label">下一篇</span><span class="nav-title">下一篇标题</span></a>
</div>
```

> `.nav-card` 必须带方向类（`nav-prev` / `nav-hub` / `nav-next`）；无对应前后篇时可用 `<div class="nav-card current">` 或省略。写完即跑 `node lib/lint-html.js src/pages/<slug>.html` 检查结构与元素统计，再进入 Stage 3。
