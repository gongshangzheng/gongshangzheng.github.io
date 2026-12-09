# 配图优先级、获取与规范

> 本文档是博客配图来源优先级、搜图/AI 兜底、学术禁令与图注内容的**唯一事实来源**（原 `blog-images` skill 已并入本节，搜图脚本位于 `~/gongshangzheng.github.io/.agents/skills/blog-rules/scripts/image_search.py`）。
> HTML 标签容器与多图排布语法见 `~/gongshangzheng.github.io/.agents/skills/blog-syntax/references/images.md`。

---

## 一、来源优先级（所有场景）

| 优先级 | 来源 | 说明 |
|---|---|---|
| 1（首选） | 用户截图 / 笔记附图 | 用户已在会话、assets 仓的 `media/images/<slug>/` 或本地目录中提供的图 |
| 2 | 论文官方原始图 | 通过全局 `~/.agents/skills/doc-intake/` 提取 arXiv source tarball 原图（`doc_intake.py arxiv <id> --slug <slug> --assets-only`）、arXiv HTML 原图或论文官方项目页图 |
| 3 | 官方代码仓库配图 | 项目 GitHub README / `docs/` / `assets/` / `figures/` 中的官方架构图、效果对比图（必须下载到本地，禁止 hotlink）（引用阶段改用自有 CDN URL） |
| 4 | PDF 高清 bbox 裁图 | `doc_intake.py crop-figures`：读取 `mineru-layout` 坐标并用 PyMuPDF 在源 PDF 上按 300–400 DPI 裁剪渲染（含矢量图）；仅在拿不到源包原图时使用 |
| 5 | 矢量与代码绘图（并列） | 原生内联 `<svg>` / `.svg`（遵循全局 `~/.agents/skills/report-figures/`）、`{{< mermaid >}}`、`{{< jsxgraph >}}`、`{{< functionplot >}}`、以及 Python Matplotlib 定量图 |
| 6 | 网络搜索真实图片 | `scripts/image_search.py`（Wikimedia Commons / 官方站点 / 权威媒体等可靠公开图片） |
| 7（仅非学术） | AI 生成示意图 | 仅当非学术场景无可用真实图、或用户明确要求 AI 配图时使用 |

### 学术场景硬约束

- **禁止 AI 生图**：论文精读、学术综述等场景严禁使用 AI 生成图片，也不得以 AI 图冒充实验或事实证据。
- **原图与矢量并行**：当论文已有架构图或实验图时优先提取原图（不要用低质预览或 AI 图顶替）；需要重新绘制结构图、机制图或信号流图时，原生 SVG 与 Mermaid、JSXGraph 同等可用。
- **不设强制张数门禁**：配图服务于论证清晰度，不再以“至少 3 张图”或“零图片即失败”作为硬性报错门槛；写完单页后通过 `node lib/lint-html.js <page>` 查看视觉元素统计自查即可。
- **禁用低清中间图**：禁止将临时低分辨率预览截图或 PDF `pdfimages` 碎片切片直接放进正文；所有位图最终落入 assets 仓的 `media/images/<slug>/` 并转为 `.webp`（矢量图保留 `.svg` 或内联 `<svg>`）。

### 非学术场景补充约束

- 真实照片、官方图表和公共领域档案优先于 AI 生图。
- AI 生图必须视为示意图，并在图注末尾附加 `<em>（AI 生成图像）</em>`，不得伪装成真实摄影或实验证据。

---

## 二、SVG 与代码制图规范

- **何时用哪类**：函数与离散序列用 JSXGraph；流程、时序、架构与状态机优先 Mermaid；需要精确结构图、多面板示意、信号流图、公式矢量或动效时，遵循全局 `~/.agents/skills/report-figures/SKILL.md`（含 `references/svg-layout-and-animation.md`）手写可编辑 SVG 或由脚本导出。
- **视觉自查（替代阻塞式逐张审批）**：生成或修改 SVG、Mermaid、Matplotlib 图后，在写作与审校阶段自行检查渲染效果——确认无连线穿框、无标签遮挡、箭头方向与边距合理、暗色与亮色主题下均清晰可读即可，不再要求每插入一张 SVG 都先暂停等待用户单独确认。

---

## 三、正文图注与归属规范

- **图注只描述图片内容**：`.cap` 只写读者应看什么（图中对象、读图顺序以及教学示意/未按比例等科学含义限制）。
- **禁止把出处与制作过程写进图注**：不要在 `<div class="cap">` 里写图片来源 URL、作者、论文图号（如“（来源：XX, Fig.N）”）、版本许可，也不要写“转为 WebP / LaTeX 转矢量”等制作过程。所有文献出处、链接与许可说明统一写进文章底部的 `.sources` 列表。

---

## 四、网络搜图：`image_search.py`

脚本路径：`~/gongshangzheng.github.io/.agents/skills/blog-rules/scripts/image_search.py`（使用 `~/.venv/bin/python`；使用前需确认该环境已安装可选依赖 `~/.venv/bin/pip install ddgs requests`，否则会提示缺少 `ddgs` 依赖）。

```bash
# 基础搜索（仅输出 JSON）
~/.venv/bin/python ~/gongshangzheng.github.io/.agents/skills/blog-rules/scripts/image_search.py "秦始皇兵马俑"

# 搜索并下载到本地，之后使用 cwebp / doc-intake 转为 WebP
~/.venv/bin/python ~/gongshangzheng.github.io/.agents/skills/blog-rules/scripts/image_search.py "拿破仑 油画" \
  --size Wallpaper --type photo --max_results 5 \
  --download /Volumes/LEGION_PSSD/assets/media/images/<slug>/
```

常用参数：`--region`（`zh-cn` / `us-en`）、`--size`（`Small` / `Medium` / `Large` / `Wallpaper`）、`--type`（`photo` / `clipart` / `gif` / `transparent` / `line`）、`--layout`（`Square` / `Tall` / `Wide`）、`--license`（`any` / `Public` / `Share` / `Modify`）、`--download <dir>`、`--output <json>`。

下载后必须核对三项：来源权威且与正文事实一致、分辨率足够、格式已转为 `.webp`（`cwebp -q 80` 或通过 `doc_intake.py convert-figures`）且原件已清理。

---

## 五、非学术 AI 生图兜底链

1. **优先真实搜图**：先执行 `image_search.py` 并核验来源质量。
2. **当前会话内置 AI 生图能力（如可用）**：适合非学术概念插图、风格参考或局部重绘，生成后下载并转为 `.webp` 放入 assets 仓的 `media/images/<slug>/`。
3. **MiniMax CLI 备选**：`mmx image generate --prompt "画面描述" --aspect-ratio 16:9 --out output.png --quiet`（随后转 `.webp` 并删原 PNG）。
4. **均不可用时停止**：如实告知缺少合适配图或改用文本/表格表达，不强行塞入低质无关图片。
