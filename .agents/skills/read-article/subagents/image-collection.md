---
name: read-article-image-collection
description: Stage 2 可选 subagent：论文或叙事长文的候选配图筛选、bbox 裁图与 WebP 转换。
trigger: read-article 多图筛选时按需启用；可被 historical-narrative 复用
---

# 可选 Subagent · 配图采集与筛选

> 仅在图表数量多、需要集中提纯高清原图与候选清单时启用。候选 WebP 输出到 `/tmp/doc-intake-arxiv/<slug>/images/`，**仅在实际入稿引用时**才复制选定文件进 assets 仓的 `media/images/<slug>/`。

## 优先级与红线

| 优先级 | 来源 | 说明 |
|---|---|---|
| S | 用户截图/笔记图 | 最高优先级 |
| A | arXiv source tarball 原图 | 首选，PDF/EPS/PNG 原始素材 |
| B | arXiv / 官方 HTML 原图 | 核实 HTTP 200 真实图像 |
| C | 官方仓库 / 项目页 | 浅克隆本地提取，严禁 hotlink 第三方 URL；入库后只引用自有 CDN |
| D | PDF 高 DPI bbox 裁图 | `doc_intake.py mineru-layout` + `crop-figures --dpi 300` |
| E | 公开搜图 / 矢量重绘 | 见 `blog-rules/references/image-priority.md` 与 `report-figures` |
| 禁止 | AI 生图 / 144 DPI 整页预览 / 第三方外链 hotlink | 绝不采纳（清理 `*_artifacts`）；自有 CDN `cdn.jsdelivr.net/gh/gongshangzheng/assets@...` 属允许引用方式 |

## 执行步骤

1. **汇总候选原图**：查看 `/tmp/doc-intake-arxiv/<slug>/{figures,images}/` 现有文件；缺失时按优先级 B→C→D 补齐：
   ```bash
   # D 项兜底示例：按 layout JSON 高清裁图并转候选 WebP
   ~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py crop-figures \
     /tmp/doc-intake-arxiv/<slug>/sources/<slug>-layout.json \
     --pdf /tmp/doc-intake-arxiv/<slug>/sources/<slug>.pdf \
     -o /tmp/doc-intake-arxiv/<slug>/figures/ --dpi 300

   ~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py convert-figures \
     /tmp/doc-intake-arxiv/<slug>/figures/ -o /tmp/doc-intake-arxiv/<slug>/images/
   ```
2. **质量与视觉核查**：检查每个候选 `.webp` 文件大小 **> 1 KB**、关键图宽度建议 **≥ 1200 px**，并用 `read` 工具逐张视觉检查关键图确认非空白、无裁切截断、文字可读。
3. **两步入库（不批量复制未使用图）**：列出每张图的用途与目标章节，仅将主稿/草稿确定引用的图片复制到 `/Volumes/LEGION_PSSD/assets/media/images/<slug>/`（如本轮只出清单，不写入该仓）。

## 输出（写 `/tmp/doc-intake-arxiv/<slug>/image-collection.md`）

按候选表记录：`文件名 | 来源锚点 | 尺寸/大小 | 目标章节与替代文字说明 | 推荐图注（不写来源）` + 对应 `.photo` / `.cap` HTML 片段与来源记录（供文末 `.sources` 使用）。
