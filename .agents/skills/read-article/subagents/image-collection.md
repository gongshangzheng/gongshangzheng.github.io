---
name: read-article-image-collection
description: Phase 2 可选 analysis lane：配图采集与筛选。
trigger: read-article Phase 2 配图 lane（按需）；也被 historical-narrative 等 skill 复用
---

# Phase 2 lane · 配图采集

> **lane 定位（read-article Phase 2 按需分析）**
> - **默认不启动**：图片较多、需要系统筛图时启用。
> - 输入：`/tmp/doc-intake-arxiv/<slug>/sources/` + `/tmp/doc-intake-arxiv/<slug>/figures/`（或 WeKnora `研究素材`）
> - 输出：`/tmp/doc-intake-arxiv/<slug>/analysis/image-collection.md`（候选图清单）与 `/tmp/doc-intake-arxiv/<slug>/images/`（候选 WebP；仅将实际选用的图复制到 `media/images/<slug>/`）
> - 输出格式：**候选图清单 + 来源锚点 + 价值判断 + 目标章节映射**；每张图说明它能替代哪段文字
> - 禁止：AI 生图、低分辨率 144 DPI 整页渲染图（`*_artifacts`）、hotlink 远程 URL、自行改画数据、创建或修改 OpenSpec change、写最终 HTML
> - 配图优先级与转换规则见 `~/gongshangzheng.github.io/.agents/skills/blog-rules/references/image-priority.md`；本文件下文保留具体命令
> - 说明：旧编号中的「Phase 5f」表示它曾经是写作 subagent；现在它是 Phase 2 的按需 analysis lane，图片在 Phase 6 由主 agent 入稿

## 任务

收集、下载、处理候选图片，并给出配图清单与目标章节建议。

## 输入

- 论文标题：<title>
- Slug：<slug>
- 配图计划：来自已确认大纲的必备元素 + 相关 analysis lane（methodology / experiment）中的 `[配图 N：描述（来源）]` 标注
- 代码仓库：本地路径（若有）

## 配图优先级

| 优先级 | 来源 | 说明 |
|--------|------|------|
| 🥇 | 用户截图/笔记中的图片 | 最高优先级：用户已有的截图、标注图、笔记插图 |
| 🥈 | arXiv e-print tarball 原始图 | **arXiv 论文默认首选**。下载 `https://arxiv.org/e-print/<id>`，解压后从 `figures/` 提取 PDF/PNG。用 doc_intake.py convert-figures 一键转 WebP（300 DPI）。详见 Phase 1 extraction.md 优先级 A |
| 🥉 | arXiv HTML 页面中的配图 | source tarball 不可用或缺图时，从论文 HTML 版提取 figure URL |
| 第四 | GitHub repo 中的配图 | README/docs/assets/images 中的官方图 |
| 第五 | PDF 高 DPI bbox 裁图（脚本） | tarball/HTML/repo 都拿不到图时的兜底。用 doc_intake.py crop-figures 读版面 JSON（mineru-layout 产物）的 image 块 bbox，PyMuPDF 在源 PDF 上 300-400 DPI clip 渲染。详见 Phase 1 extraction.md 优先级 D |
| 第六 | 矢量绘制（原生 SVG / Mermaid / JSXGraph） | 与原图并列使用：原生 SVG（全局 `~/.agents/skills/report-figures/SKILL.md`）或 Mermaid / JSXGraph 用于架构流、机理示意图与函数曲线 |
| 第七 | 网络搜图 | 可靠公开来源的补充图，较少使用，必须本地化并在文末 `.sources` 记录出处 |
| ❌ | 低分辨率整页/区域渲染图（`_artifacts`/144 DPI 截图） | **禁止用于最终配图**。遇到矢量 PDF figure 容易空白或裁错。需要 PDF 裁图时，必须走第五项 `doc_intake.py crop-figures`（基于 `mineru-layout` 坐标 JSON + PyMuPDF 300-400 DPI 渲染） |
| ❌ | AI 生图 | 完全禁止 |

> ⚠️ **关键教训**：arXiv 论文的 figure 通常是 PDF 格式（矢量图），不是 PNG。如果只下载 .tex 源文件而不提取 `figures/` 目录中的 PDF 并转换格式，就会退回 PDF 裁图兜底。**错误做法**是直接使用低分辨率 144 DPI 整页/区域导出截图（遇到矢量 figure 常空白或裁错）；**正确做法**是使用 `doc_intake.py crop-figures`——基于 `mineru-layout` 版面 JSON 在源 PDF 上做 PyMuPDF 300-400 DPI clip 渲染，矢量内容能完整还原。优先级：tarball 原图 > 脚本化高清裁图 > 网络搜图。

## 禁止事项

- 禁止使用低分辨率整页/区域导出图（`*_artifacts/` 等 144 DPI 产物）作为最终配图
- 禁止 AI 生图
- 禁止 hotlink 远程 URL（必须下载到本地）
- ✅ **允许**：`doc_intake.py crop-figures` 的脚本化高清 bbox 裁图（`mineru-layout` 坐标 + PyMuPDF 高清渲染），以及 `~/.agents/skills/report-figures/SKILL.md` 原生 SVG / Mermaid / JSXGraph 示意图

## 工作流程

### 1. 检查已有图片

```bash
# 检查临时工作区与已入库媒体目录的图片
ls /tmp/doc-intake-arxiv/<slug>/images/
ls /tmp/doc-intake-arxiv/<slug>/figures/
ls ~/gongshangzheng.github.io/media/images/<slug>/ 2>/dev/null || true
```

### 2. 从 arXiv HTML 提取图片

```bash
# 下载 arXiv HTML 版中的图片
# 图片通常在 https://arxiv.org/html/<arxiv-id>/extracted/... 中
```

### 3. 从 GitHub repo 提取图片

```bash
# 从仓库的 README/docs/assets/images 目录复制
```

### 4. PDF 兜底裁图：用 `doc_intake.py crop-figures` 脚本化高清裁剪

当 tarball / HTML / repo 都拿不到图时，走 PDF 裁图兜底：

- ❌ **禁止**使用低分辨率 144 DPI 整页/区域自动导出截图（遇到矢量 figure 容易空白或裁错）。
- ✅ **允许** `doc_intake.py crop-figures`：读 `mineru-layout` 版面 JSON 的 image 块 bbox（向后兼容历史 JSON），用 PyMuPDF 在源 PDF 上 300-400 DPI clip 渲染，矢量内容正确，并产出 `figures-manifest.json`（含 page_no/bbox/caption）。

解析过程中若产生临时 `_artifacts/` 截图，用完须立即清理，不得混入 `figures/<slug>/`。

正确兜底做法（详见 Phase 1 extraction.md 优先级 D）：

```bash
# 先有版面 JSON（Phase 1 mineru-layout 已产出则跳过）
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py mineru-layout "<pdf>" \
  --output /tmp/doc-intake-arxiv/<slug>/sources/<slug>-layout.json

# 脚本化高清裁图 → PNG → 候选 WebP 暂存 /tmp/doc-intake-arxiv/<slug>/images/
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py crop-figures \
  /tmp/doc-intake-arxiv/<slug>/sources/<slug>-layout.json \
  --pdf /tmp/doc-intake-arxiv/<slug>/sources/<slug>.pdf \
  -o /tmp/doc-intake-arxiv/<slug>/figures/
```

首选仍是 arXiv e-print tarball 的 `figures/` 原始 PDF figure（用 doc_intake.py convert-figures 转 WebP），脚本裁图仅在拿不到 tarball 原图时使用。

### 5. 代码绘制（mermaid/jsxgraph）

对于论文没有但文章需要的架构图、流程图，用 mermaid 或 jsxgraph 绘制。

### 6. 转为候选 WebP 并按需复制到博客资源目录

```bash
SLUG="<slug>"
FIG_DIR="/tmp/doc-intake-arxiv/${SLUG}/figures"
CANDIDATE_IMG_DIR="/tmp/doc-intake-arxiv/${SLUG}/images"
MEDIA_DIR="$HOME/gongshangzheng.github.io/media/images/${SLUG}"

# 一键转换：PDF/EPS → WebP (300 DPI)，PNG/JPG → WebP（先输出到临时目录）
# 自动跳过非论文文件（acmart.pdf 等）；自动按优先级选择同名文件 PDF > PNG
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py convert-figures "$FIG_DIR" -o "$CANDIDATE_IMG_DIR"

# 仅将草稿或正文实际引用的图片从 $CANDIDATE_IMG_DIR 复制到 $MEDIA_DIR
# mkdir -p "$MEDIA_DIR" && cp "$CANDIDATE_IMG_DIR/<selected>.webp" "$MEDIA_DIR/"
```

### 7. 验证每张图片

`convert_figures.py`（doc-intake tools/） 已内置质量检查（文件 > 1KB、宽度 > 400px），但仍需手动验证：

```bash
ls -lh ~/gongshangzheng.github.io/media/images/${SLUG}/
# 检查所有图片维度
~/.venv/bin/python3 -c "
from PIL import Image
from pathlib import Path
d = Path('$HOME/gongshangzheng.github.io/media/images/${SLUG}')
for f in sorted(d.glob('*.webp')):
    img = Image.open(f)
    print(f'{f.name}: {img.size[0]}x{img.size[1]}')
"
```

每张图片必须：
- 文件确实存在（用 `ls` 确认）
- **文件大小 > 1KB**（小于 1KB 的 WebP 几乎必然是空白图——PerformRecast 的空白图片只有 46-90 字节）
- 宽度建议 ≥ 1200px（`convert_figures.py`（doc-intake tools/） 会在宽度 < 400px 时警告）
- **必须用 `read` 工具视觉验证至少 1 张图片**，确认内容不是空白或裁切错误

### 8. 生成图片 HTML 片段

每张图片生成对应的 HTML：

```html
<div class="photo">
  <img src="media/images/<slug>/<filename>" alt="描述" loading="lazy">
  <div class="cap">图 N：图片内容描述</div>
</div>
```

### 9. 图片理解

对于架构图、流程图等关键图片，用 `read` 工具读取图片（内置视觉模型）理解内容，确保写作内容与图片一致。

## 输出

1. 已下载到博客资源目录的图片文件列表
2. 每张图片的 HTML 片段
3. 关键图片的理解结果

## 强制要求

- 图示按论证需要配置（论文原图、原生 SVG、Mermaid 或 JSXGraph 并列使用，不设固定张数门禁）
- 每张引用的本地图片与 SVG 必须验证存在且清晰可读
- 来源与归属记录入素材清单与文末 `.sources`（不写进 `<div class="cap">`）
- 只做配图，不修改其他文件
