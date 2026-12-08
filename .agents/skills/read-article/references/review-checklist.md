# 轻量审校清单（Stage 3）

> read-article Stage 3 检查清单：先跑自动化脚本，再由主 agent 一次过聚焦人工复核。

**输入**：`src/pages/<slug>.html`、原文 `/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md`（或 WeKnora `研究素材`）、`openspec/changes/<change>/design.md` 及关联草稿。

---

## 一、自动化检查（前置必跑）

```bash
cd ~/gongshangzheng.github.io && \
  node lib/lint-html.js src/pages/<slug>.html && \
  node build.js && \
  npm test
```

- [ ] `lint-html.js` 零 error：无禁止标签（`html/head/body/nav/footer/script/style`）、标签配对完整、无废弃 frontmatter（`categories/subcategory/subsubcategory/hub`）、元素统计合理
- [ ] `node build.js` 与 `npm test` 全部通过
- [ ] `sub_id` 经 `~/.venv/bin/python3 scripts/check-sub-id.py --category <关键词>` 核验无冲突，步长 10
- [ ] Frontmatter `tags` 3–5 个（上限 5）、`papers`/`repos` 完整、含公式已设 `mathjax: true`
- [ ] 所有本地引用图片存在于 assets 仓的 `media/images/<slug>/` 且文件大小 > 1 KB（不含低清整页图或 AI 生图）

---

## 二、聚焦人工复核（主 agent 一次完成）

### A. 原文保真度
- [ ] 问题—动机—缺口与核心 Insight 忠于原文，无过度宣传或擅自外推
- [ ] **抽查 5 项具体数值**（主表指标、参数量、消融幅度、数据集规模、超参数 ≥ 3 个）与原文一致
- [ ] **抽查关键公式与损失函数**：符号、上下标、权重系数与原文一致；使用 MathJax 标准命令（不用 `\vp`/`\eps` 等缩写，`<` 写作 `\lt`）
- [ ] **推理与实验设置**：数据集、Baseline、评估指标及 **推理硬件 GPU 型号/数量** 与原文一致，未披露项明确标注，严禁臆造
- [ ] 若引用 `.tex` 源码中被 `%` 注释掉的内容，须明确标注"来自论文源码注释，非发表正文"
- [ ] 专业术语使用通行译法，英文缩写首次出现附全称；方法讲解已落实 [`method-explanation.md`](../../blog-rules/references/method-explanation.md)（先任务流程再直觉公式）

### B. 覆盖与结构
- [ ] 逐节对照已确认的 `design.md` 大纲与 `drafts/` 原始草稿：重要直觉、例子、推导与图表均已落实，无过程性元叙述残留
- [ ] 质量底线达标：正文 ≥ 3000 字（复杂系统/综述 ≥ 4000 字）；含训练配置 10 项披露表、实验配置 6 项披露表、baseline 数值对比表、消融发现与局限启发
- [ ] 章节结构规范：`.ch` + `.ch-title`、表格用 `.table-wrap`、`.chapter-nav` 带方向类

### C. 引用与视觉抽查
- [ ] 重要事实句使用 `#key#` 语法（非 `(Author, Year)`），且与文末 `.sources li[data-cite-key]` 一一对应，链接有效
- [ ] `.cap` 只描述图片自身内容（出处统一入 `.sources`）
- [ ] 用 `read` 工具**视觉抽查 ≥ 2 张图**（含关键原图或原生 SVG 渲染图），确认非空白、无裁切截断、文字可读

---

## 三、分级处理与可选升级

| 级别 | 判据 | 处理要求 |
|------|------|---------|
| **P0** | 事实/公式/硬件错误、标签不配对、废弃字段、build 失败、非标准 LaTeX | **必须修复并重跑 `node build.js` 才能进入 Stage 4** |
| **P1** | 字数不足、`tags` > 5、披露表/消融/局限缺失、视觉瑕疵 | 强烈建议修复；保留须注明理由 |
| **P2** | 措辞润色、图示可优化 | 按需调整 |

> 仅当文章极长、需要逐条回原文核对高密度数值时，才按需委派 [`../subagents/review-fidelity.md`](../subagents/review-fidelity.md) 辅助产出 P0/P1/P2 清单（subagent 不直接修改 HTML）。
