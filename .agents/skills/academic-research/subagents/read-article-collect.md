# Read-Article Collect Mode Subagent

## 任务

调用 read-article SKILL 读取指定论文（collect 模式）。

## 输入

- `论文列表`: 1-3 篇论文的 arXiv ID 和标题
- `研究领域`: 当前调研主题

## 执行步骤

对每篇论文：
1. 生成 slug
2. 执行 Phase 1（素材获取）：使用 `deepxiv paper <arxiv-id> --raw` 与全局 `~/.agents/skills/doc-intake/scripts/doc_intake.py arxiv <arxiv-id> --slug <slug> --assets-only` 双通道提取正文、源码包、候选图片（转 WebP 暂存 `/tmp/doc-intake-arxiv/<slug>/images/`）并生成 `extraction-log.md`；失败时按 `read-article/phases/extraction.md` 降级到 arXiv HTML → `doc_intake.py extract` → `pdftotext -layout`。不得只用 abstract、搜索片段或项目页简介替代全文
3. 执行 Phase 2（按需分析）：按论文复杂度选 direct / assisted / deep；survey/长文建议启用 background + methodology + experiment + citation lane
4. 执行 Phase 3（synthesis 导航索引）：生成 `/tmp/doc-intake-arxiv/<slug>/synthesis.md`（仅索引，不复制内容），随正文与 analysis 一并归档至 WeKnora `研究素材`
5. 自查：检查质量，补充缺口（collect 不创建发布文章 change、不写 HTML）

## 输出

每篇论文产出：
- `/tmp/doc-intake-arxiv/<slug>/`（临时工作区：`sources/` + `analysis/` + `images/` + `synthesis.md`）与 WeKnora `研究素材` 持久化条目

## 约束

- collect 模式：默认不执行最终主文 HTML、博客发布、邮件发送，不产出 org-roam 笔记；也不得写入 `src/pages/`。若上游需要可构建的 HTML 参考材料（如 `core-survey-reference`），应改用 read-article `full` 模式，走上游已批准 change 的审批路径
- 中间文件优先写原始来源指针：`file_path:start_line-end_line`、source/HTML/PDF URL、章节标题、figure/table 编号、公式编号；不要只写缩略摘要
- 不限制任何 subagent 的输出长度，但应避免复制整篇原文；长内容用指针回源
- 充分榨取每篇论文的信息
- 只在 `/tmp/doc-intake-arxiv/<slug>/`（与 WeKnora `研究素材`）产出收集与分析内容；collect 模式不得写入 `src/pages/`（需要 HTML 时改用 full 模式）
- collect 模式不执行 check-sub-id.py 和 cross-link.py（这些是 full 模式 Phase 7 的步骤）