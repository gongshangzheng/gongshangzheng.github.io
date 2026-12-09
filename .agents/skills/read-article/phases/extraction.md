---
name: read-article-extraction
description: Stage 1 素材获取参考，配合 read-article/SKILL.md 使用。
---

# Stage 1 · 素材获取

## 表格素材入口

原始 `.tex` 源码随 `arxiv-tmp` 保留；图床图片不替代结构化表格。需要引用论文原表时读取 [`../references/tables.md`](../references/tables.md)，使用 `doc_intake.py render-table` 编译选定 LaTeX 片段并裁白边，或回源核对后整理为 Markdown / Org 表格并标注来源与删选范围。

## 1.1 生成 slug 与初始化工作区

```bash
# 示例："MaskGIT: Masked Generative Image Transformer" → maskgit-2022
SLUG="<slug>"
WORK_DIR="/tmp/doc-intake-arxiv/${SLUG}"
mkdir -p "${WORK_DIR}"/{sources,figures,images}
```

运行前先用全局 `weknora` skill（`python3 ~/.agents/skills/weknora/scripts/weknora.py search "<关键词>" --kb 研究素材` / `论文库`）及检查 `/tmp/doc-intake-arxiv/<slug>/` 是否已有内容；若需要保护已有同名目录，选用更具体的论文专属 slug。

## 1.2 提取命令与降级链

底层提取全部收口至全局 `~/.agents/skills/doc-intake/scripts/doc_intake.py`（环境：`~/.venv/bin/python3`）：

1. **arXiv 论文双通道（首选）**：
   ```bash
   # ① 章节地图与无损公式全文（deepxiv）
   deepxiv paper <arxiv-id> --head > "${WORK_DIR}/sources/${SLUG}.sections.json"
   deepxiv paper <arxiv-id> --raw  > "${WORK_DIR}/sources/${SLUG}.md"
   # 超长论文局部补读：deepxiv paper <arxiv-id> --section "<准确章节名>"

   # ② 源码包 / 原图 / 候选 WebP / extraction-log（全部暂存 /tmp/doc-intake-arxiv/<slug>/）
   ~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py \
     arxiv <arxiv-id> --slug "${SLUG}" --assets-only [--html] [--pdf]
   ```
   若 deepxiv 失败，依次降级：source `.tex` + pandoc → arXiv HTML → MinerU PDF → `pdftotext -layout`，并将失败原因与替代来源写入 `extraction-log.md`。

2. **非 arXiv 文档与网页**：
   - 本地 PDF / Office / EPUB / RTF / HTML / CSV：`~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py extract "<url 或本地路径>" -o "${WORK_DIR}/sources/"`
   - 网页：`web_fetch` 抓正文；核实为真实图像（HTTP 200 且为 PNG/JPEG/WebP/SVG/PDF）后下载到 `figures/` 并转为候选 WebP。
   - PDF 兜底：`doc_intake.py extract` 获取文本；需要版面坐标供高精度裁图时运行 `doc_intake.py mineru-layout "<pdf>" -o "${WORK_DIR}/sources/${SLUG}-layout.json"`；纯文本终极兜底 `pdftotext -layout /tmp/${SLUG}.pdf "${WORK_DIR}/sources/${SLUG}.md"`。

## 1.3 配图来源优先级与转换

候选 WebP 全部暂存在 `/tmp/doc-intake-arxiv/<slug>/images/`；**只有草稿或正文实际引用的图片，才复制到 assets 仓的 `media/images/<slug>/`（本地 clone `/Volumes/LEGION_PSSD/assets`）**。

1. **优先级 S（用户截图/笔记附图）**：复制原图到 `figures/` 后运行 `doc_intake.py convert-figures`。
2. **优先级 A（arXiv source tarball 原图，默认首选）**：上述 `arxiv --assets-only` 自动解压 `source-tar/`、提取 PDF/PNG/EPS 原图并输出候选 WebP 到 `images/`。
3. **优先级 B（arXiv / 官方 HTML 原图）**：source 缺图时抓 `https://arxiv.org/html/<arxiv-id>`，解析 `<img>` 真实 URL 后下载至 `figures/` 并转换。
4. **优先级 C（官方 GitHub 仓库 / 项目页图）**：浅克隆 `git clone --depth 1` 至 `/tmp/${SLUG}-repo` 收集 README/docs/figures/images 原图到本地再转 WebP（严禁 hotlink）（引用阶段改用自有 CDN URL）。
5. **优先级 D（PDF 高 DPI bbox 裁图）**：前三项皆缺时作为兜底，先记录 fallback 原因，再用 `mineru-layout` 坐标 JSON + `crop-figures` 按 300–400 DPI clip 渲染：
   ```bash
   ~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py crop-figures \
     "${WORK_DIR}/sources/${SLUG}-layout.json" \
     --pdf "${WORK_DIR}/sources/${SLUG}.pdf" \
     -o "${WORK_DIR}/figures/" --dpi 300
   ```
   检查生成的 `figures/figures-manifest.json`，标为 `blank_suspect: true` 的图需人工复核或提高 DPI。
6. **优先级 E（可靠公开搜图 & 矢量制图）**：见 [`../../blog-rules/references/image-priority.md`](../../blog-rules/references/image-priority.md) 与 `~/.agents/skills/report-figures/SKILL.md`（原生 SVG / Mermaid / JSXGraph）。

**图片转换与清理**：
```bash
~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py convert-figures \
  "${WORK_DIR}/figures/" -o "${WORK_DIR}/images/"
find "${WORK_DIR}/sources/" -name "*_artifacts" -type d -prune -exec rm -rf {} +
```

> 若转换器遇到单张超大图报错中止后续图片，必须在 `extraction-log.md` 记录部分失败并对遗漏图单独转换。学术场景完全禁止 AI 生图，禁止使用低分辨率整页渲染截图（`_artifacts/` 等 144 DPI 产物）。

## 1.4 产物校验、元数据与 WeKnora 归档

1. **质量校验**：
   - `sources/<slug>.md` 非空且前 40 行含实质正文；
   - JSON（`sections.json` / `layout.json`）语法有效；
   - 不存在 `sources/*_artifacts` 残留；
   - 候选图宽度建议 ≥ 1200 px（`PIL.Image.open` 确认；采用原生 SVG / Mermaid / JSXGraph 时允许 `images/` 为空）。
2. **必写本地日志与元数据**：
   - `extraction-log.md`（仅保存在 `/tmp/doc-intake-arxiv/<slug>/` 本地排查用，**不写入** WeKnora）：记录 deepxiv / source tar（含 `.tex` 与原图数）/ HTML / PDF / 遗漏图的尝试结果与回源指针；
   - `meta.md`：标题、作者、单位、摘要、发表时间、分类、代码仓 URL、素材索引表，以及 `https://arxiv.org/e-print/<arxiv-id>` 下载链接。
3. **WeKnora 持久化与按需重提**：用全局 `~/.agents/skills/weknora/scripts/weknora.py ingest-raw` 将 `meta.md`、`sources/<slug>.md`（以及 `collect` 模式的 `paper-brief.md`）归档至本机 WeKnora `研究素材`（`extraction-log.md` 与 `todo.md` 均不入库）；非 arXiv 超过 15 MB 的参考 PDF 用 `weknora.py ingest-paper --kb 研究素材 --pdf ... --apply` 入库（> 50 MB 存外置盘 `WeKnora/inbox/`），≤ 15 MB 随文发布 PDF 放 `media/pdf/`。日后查看 `.tex` 源码时执行：
   `~/.venv/bin/python3 ~/.agents/skills/doc-intake/scripts/doc_intake.py arxiv-tmp <arxiv-id> --slug <slug> --from-weknora`。
4. **官方代码仓**（仅在需要代码解读时）：默认浅克隆主分支到 `/tmp/<repo>`，只有用户明确要求保留到本地代码区时才存入 `~/code`。
