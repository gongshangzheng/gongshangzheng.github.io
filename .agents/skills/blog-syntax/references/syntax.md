# 博客正交语法参考

本文档定义博客正文 HTML 的全部正交语法，由 Go `blogctl` 构建与校验。

---

## 原生标题层级

页面模板从 frontmatter 的 `title` 输出唯一 `<h1>`。正文标题从 `<h2>` 开始，按层级递增，禁止跳级：

| 层级 | 标签 | 用途 |
|------|------|------|
| Level 1 | 模板自动生成 `<h1>` | 文章标题（来自 frontmatter `title`） |
| Level 2 | `<h2>` | 章 |
| Level 3 | `<h3>` | 节 |
| Level 4 | `<h4>` | 小节 |

```html
<h2>模型结构</h2>
<h3>注意力机制</h3>
<h4>多头缩放点积</h4>
```

---

## 数学公式

- 行内公式：`\(...\)`
- 块级公式：`\[...\]`，多行推导在公式块内使用 `\begin{aligned} ... \end{aligned}`

```html
<p>缩放因子为 \(\frac{1}{\sqrt{d_k}}\)。</p>

\[
\begin{aligned}
\operatorname{Attention}(Q, K, V) &= \operatorname{softmax}\!\left(\frac{QK^\top}{\sqrt{d_k}}\right)V \\
d_k &= d_{\text{model}} / h
\end{aligned}
\]
```

---

## 链接与引用

### 文献引用 `[@key]`

正文使用 `[@key]` 引用文献，底部 `.sources` 列表中对应的 `<li>` 通过 `data-cite-key` 绑定同一 key 并包含原始链接。

```html
<p>该方法由 [@Chen-et-al.-2025] 提出。</p>

<div class="sources">
  <h3>参考来源</h3>
  <ul>
    <li data-cite-key="Chen-et-al.-2025">
      Chen, Z. et al. (2025). 论文标题.
      <a href="https://arxiv.org/abs/2503.06764" target="_blank">arXiv:2503.06764</a>
    </li>
  </ul>
</div>
```

### 交叉引用 `[[sec:key]]` / `[[fig:key]]` / `[[tab:key]]`

正文通过语义前缀引用章节、图片与表格：

```html
<p>推导见 [[sec:attention]]，结构见 [[fig:transformer]]，结果见 [[tab:ablation]]。</p>
```

### 站内文章引用 `[[@标题|文字]]`

引用站内其他文章时使用 `[[@标题]]` 或 `[[@标题|文字]]`：

```html
[[@ELF: Embedded Language Flows]]
[[@ELF: Embedded Language Flows|ELF 论文]]
```

### 内部跳转链接 `[[path#anchor|文字]]`

需要显式指定路径或页内锚点时使用 `[[path#anchor|文字]]`：

```html
[[posts.html|返回文章列表]]
[[japan-history.html#绳文|跳到绳文章节]]
```

---

## 指令 `{{< ... >}}`

指令分为成对指令与自闭合指令两类：

| 指令 | 闭合方式 | 用途 |
|------|---------|------|
| `{{< mermaid >}}...{{< /mermaid >}}` | 成对 | Mermaid 流程图、时序图、状态图等 |
| `{{< plot >}}...{{< /plot >}}` | 成对 | 交互式函数图、信号图与几何图 |
| `{{< doc ... >}}` | 自闭合 | 文档/课件引用或指定页展示 |
| `{{< embed ... >}}` | 自闭合 | 视频等外部或本地媒体嵌入 |
| `{{< list ... >}}` | 自闭合 | 按分类或条件渲染文章列表 |
| `{{< graph ... >}}` | 自闭合 | 渲染文章关系图谱 |

示例：

```html
{{< mermaid >}}
graph LR
  A[输入] --> B[编码器] --> C[输出]
{{< /mermaid >}}

{{< plot title="正弦函数" height="300" >}}
board.create('functiongraph', [x => Math.sin(x)]);
{{< /plot >}}

{{< doc src="pdf/course/ch01.pdf" page=12 title="第 12 页" >}}
{{< embed type="video" src="media/videos/<slug>/<file>.mp4" >}}
{{< list category="AI" >}}
{{< graph category="AI" >}}
```

---

## 视觉容器

优先使用原生 HTML 元素与语义 CSS class：

- 折叠块：原生 `<details>` + `<summary>`
- 行内高亮：原生 `<mark>`
- 知识框与语义容器：`<div class="def-box">`、`<div class="info-box">`、`<div class="theorem-box">`、`<div class="example-box">`、`<div class="review-box">`

```html
<details>
  <summary>点击展开推导细节</summary>
  <p>这里放置补充推导或验证步骤。</p>
</details>

<p>关键结论：<mark>归一化系数防止内积方差随维度线性增长</mark>。</p>
```
