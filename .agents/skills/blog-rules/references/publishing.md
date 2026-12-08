# 发布流程

> 本文档是博客发布的唯一事实来源。所有 skill 的发布步骤必须遵循本文档。

---

## 单页检查与元素统计（每篇必做）

每写完或实质改写一篇 `src/pages/<slug>.html` 后，**固定执行**单文件语法校验与元素构成统计：

```bash
node lib/lint-html.js src/pages/<slug>.html
```

单文件运行时脚本会自动检查 frontmatter、标签/Shortcode 闭合、图片格式，并在末尾向 agent 汇报本页元素统计（视觉元素：位图 / SVG / Mermaid / 绘图；结构组件：Admonition / Callout / 知识框 / 表格；正文 `#key#` 引用次数与 `.sources` 条目数）。发现 error 必须修复后重跑，直到返回码为 0 并确认统计结果与文章内容相符。

---

## 发布前验证清单

进入发布前，必须逐项确认：

| # | 检查项 | 验证方法 |
|---|--------|---------|
| 1 | Review 已全部完成并处理 | 所有 P0/P1 问题已修复 |
| 2 | 单页语法校验与统计通过 | `node lib/lint-html.js src/pages/<slug>.html` 退出码 0，并核对自动汇报的元素统计 |
| 3 | 引用使用 `#key#` 语法 | `grep -c '#[^#\n]\+#' src/pages/<slug>.html` > 0（且已去掉 `<pre>/<code>` 误计，可对照第 2 项 stats 输出） |
| 4 | `.sources` 列表每条有 `data-cite-key` | `grep 'data-cite-key'` 数量与正文引用来源对应（参考第 2 项 stats 输出） |
| 5 | 视觉元素已本地化并完成自查 | 位图位于 assets 仓的 `media/images/<slug>/` 且为 `.webp`；`.svg`/内联 SVG/Mermaid/JSXGraph 渲染无遮挡或越界 |
| 6 | 字数与内容密度达标 | 结合文章类型核对正文深度与覆盖范围 |
| 7 | MathJax 语法正确 | 无裸 `λ`、`_`、`->` 等被 mark 误识别，无 `<p>$$...$$</p>` |
| 8 | frontmatter 完整且无废弃字段 | `updated_at` 已更新；无 `categories`/`subcategory`/`subsubcategory`/`hub` |
| 9 | 正文无元叙述 | 无“这篇专门讲”“按要求生成”“旧文”等任务过程表述 |
| 10 | skill 交叉引用路径可解析 | 若本次改动了 skill 文档，跑 `~/.venv/bin/python3 scripts/check-skill-paths.py` 确认退出码 0（死路径与镜像违规均为 0） |

---

## 创建 HTML 骨架

```bash
# 普通文章
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug>

# 需要邮件通知
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --notify

# Hub 页
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --hub

# 课程笔记
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --course
```

输出路径：`~/gongshangzheng.github.io/src/pages/<slug>.html`

---

## 构建验证

```bash
cd ~/gongshangzheng.github.io
node build.js
```

预期：所有 tests passed，零失败。若出现 ERROR 或 WARN，必须修复后再发布。

---

## Git 发布

```bash
cd ~/gongshangzheng.github.io
git add -A
git commit -m "post: <标题>"
git push
```

---

## 验证发布结果

```text
https://gongshangzheng.github.io/<slug>.html
```

---

## 邮件通知

由 `html-blog` 统一控制。创建文章时使用 `--notify` 参数即可：

```bash
node ~/gongshangzheng.github.io/.agents/skills/html-blog/capture.js <slug> --notify
```

`html-blog` 发布流程会自动检查 frontmatter 中的 `notify` 字段并发送通知。**上游 skill 不要自行调用 `send.py`。**

---

## 发布后 Hub 更新

若新文章的 `aliases` 分类路径匹配某个手动维护的 Hub 页：

1. 在 Hub 页追加或更新 `chapter-list`
2. 更新阅读路径和显示编号
3. 同步检查 `sub_id` 排序一致性（`~/.venv/bin/python3 scripts/check-sub-id.py --category <分类关键词>`）
4. 重新 `node build.js`

若无匹配 Hub 页则跳过。

---

## 系列文章发布额外步骤

系列文章（≥ 2 篇）发布时：

1. 所有文章在 `aliases` 中共享同一 `categories/...` 路径（禁止再写 `categories:`、`subcategory:` 或 `hub:` 字段）
2. 每篇文章有唯一 `sub_id`（参见 `series-rules.md` 与 `blog-categories/SKILL.md`）
3. Hub 总览篇在 `aliases` 中设置 `categories/.../index` 接管 taxonomy index，并设 `sub_id: 0`
4. 篇间关联通过 `chapter-nav` HTML 链接与站内 `[[@...]]` 实现
5. 编号与 Hub 一致性检查（参见 `series-rules.md`）

详见 `~/gongshangzheng.github.io/.agents/skills/blog-rules/references/series-rules.md`。
