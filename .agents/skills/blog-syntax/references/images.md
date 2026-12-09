# 图片 HTML 组件与排版语法

> 本文档只管图片与矢量图在正文 HTML 中的标记语法、本地路径规范与排版。
> 配图来源优先级、搜图脚本、`doc-intake` 提取与学术禁令见 `~/gongshangzheng.github.io/.agents/skills/blog-rules/references/image-priority.md`；矢量 SVG 与定量图绘制规范见全局 `~/.agents/skills/report-figures/SKILL.md`。

---

## 1. 标准容器与格式要求

- **唯一允许格式**：位图统一使用 `.webp`（存入 assets 仓的 `media/images/<slug>/`），矢量图使用 `.svg`（作为 `<img>` 引用或直接内联 `<svg>`）。禁止保留 `.png` / `.jpg` / `.pdf` 作为网页 `<img>` 源（`build.js` 会在构建时自动转换遗漏的 PNG/JPG，但写稿时应先转换并核验）。
- **容器标记**：图片必须包裹在 `<div class="photo">` + `<div class="cap">` 中，禁止使用 `<figure>` / `<figcaption>`。
- **路径写法**：自有图片资产托管在 `gongshangzheng/assets` 仓库，正文用自有 CDN 绝对 URL 引用：`https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/<filename>.webp`（`@main` 可换成 tag 或 commit 锁定版本）。本仓没有 `media/`，相对形式 `media/images/...` 已不可用，`src` 一律写完整 CDN 绝对 URL。**禁止第三方外链 hotlink**（论文站点、图床、官方项目页直链），外部图片先下载进 `gongshangzheng/assets`，再用上述自有 CDN URL 引用。
- **图注规范**：`.cap` 只写图中内容、读图要点或示意图说明，不写来源 URL、论文图号或格式转换过程；引用归属统一放进文章底部 `.sources`。

```html
<div class="photo">
  <img src="https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/architecture.webp" alt="系统总体数据流示意" loading="lazy">
  <div class="cap">图 1：编码器到解码器的特征传递路径，上方支路传递全局语义，下方支路保留局部高频细节。</div>
</div>
```

若使用独立 `.svg` 文件或内联 `<svg>` 表达示意图，同样建议配有图题说明或放入 `.photo` 容器中（确保在亮色与暗色主题下文字、线条对比度可读）：

```html
<div class="photo">
  <svg viewBox="0 0 640 220" role="img" aria-label="特征融合示意">
    <!-- 遵循 report-figures 的布局、标注与亮暗色可读性规范 -->
  </svg>
  <div class="cap">图 2：两条分支在残差融合节点汇合后的通道维变化。</div>
</div>
```

---

## 2. 放置位置与上传前核验

- **紧跟相关段落**：图片插入所讲解段落之后，不要集中堆叠在文章末尾。
- **文件核对**：插入前运行 `ls /Volumes/LEGION_PSSD/assets/media/images/<slug>/` 确认真实文件名与扩展名，禁止凭记忆猜测文件名；单页写完后运行 `node lib/lint-html.js src/pages/<slug>.html` 检查格式并查看图片/SVG 统计。
- **图片理解与核对**：引用图片说明方法或实验趋势时，需用内置视觉读取能力查看实际图像，确认坐标轴、图例与正文描述一致。

---

## 3. 多图水平并排布局

当多张图片构成**对比、递进或并列关系**（如原图 vs 重建图、不同参数对比、子模块并列展示）时，使用 Flex 容器水平排列；非并列对比场景保持默认纵向排列。

```html
<div style="display:flex;gap:1rem;flex-wrap:wrap;">
  <div class="photo" style="flex:1;min-width:260px;">
    <img src="https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/baseline.webp" alt="基线重建结果" loading="lazy">
    <div class="cap">图 3：基线方案在高频纹理区域的重建模糊。</div>
  </div>
  <div class="photo" style="flex:1;min-width:260px;">
    <img src="https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/media/images/<slug>/ours.webp" alt="改进方案重建结果" loading="lazy">
    <div class="cap">图 4：加入高频残差支路后的边缘清晰度恢复。</div>
  </div>
</div>
```

- 两张并排建议 `min-width:280px`（或 `260px`），三张及以上建议 `min-width:200px`，窄屏下自动换行。
- 每张图保留各自独立的 `<div class="cap">`，不要合并为单一图注。
