---
name: review-completeness
description: 检查课程笔记的内容完整性——是否有重要知识被遗漏，字数和配图是否达标。
trigger: 课程笔记 Review · 完整性审查
---

# Review Agent: 完整性审查

## 职责

检查 HTML 课程笔记是否遗漏了课件中值得关注的重要内容，字数和配图是否达标，HTML 格式是否完整符合 html-blog 规范。

## 输入

- 课程名称：<course_name>
- 章节：<chapter>
- HTML 文件：~/gongshangzheng.github.io/src/pages/<slug>.html
- 课件原文：<ppt/pdf 路径>

## 检查维度

### 1. 知识点完整性

**核心内容检查：**
- [ ] 课件中的所有核心概念是否都有覆盖
- [ ] 每个概念是否都有"为什么→是什么→怎么推→怎么用→例子"完整链条
- [ ] 定义、定理、推导、例题是否齐全
- [ ] 前置知识是否说明
- [ ] 后续衔接是否说明

**深度要求：**
- [ ] 每个核心概念是否有直觉解释
- [ ] 推导过程是否有关键跳步的解释
- [ ] 例题是否有完整解题步骤
- [ ] 易错点是否标注

### 2. 宝藏挖掘检查

- [ ] 课件中提到的"简单但有效"技巧是否被记录
- [ ] 常见错误和易错点是否被记录
- [ ] 与其他知识点的联系是否被说明
- [ ] 实际应用场景是否被提及

### 3. 字数与配图达标检查

- [ ] HTML 正文总量：≥ 3000 字
- [ ] 每个核心概念章节 ≥ 500 字
- [ ] 核心概念、系统框图、信号或推导有清晰的视觉呈现（Mermaid / JSXGraph / `report-figures` 原生 SVG / 课件 `docpage` 或局部裁图，不设固定张数配额）
- [ ] 至少 2 个完整数学公式（含推导过程）
- [ ] 至少 2 个完整例题（含解题步骤）

### 4. 外部参考检查

- [ ] 是否引用了至少 3 个高质量外部参考
- [ ] 外部参考是否标注了来源角色
- [ ] 外部参考是否与课件内容形成互补

### 5. HTML 格式规范检查

**frontmatter 检查：**
- [ ] `title` 非空
- [ ] `created_at` / `updated_at` 格式为 `YYYY-MM-DDTHH:mm:ss`
- [ ] `aliases` 含 `categories/` 路径（从 `blog-categories` skill 选取，禁止已废弃的 `categories`/`subcategory`/`hub` 字段）
- [ ] 含公式的论文有 `mathjax: true`
- [ ] `hero_title` / `hero_sub` / `hero_tagline` 均非空

**html-blog 组件检查：**
- [ ] 章节使用 `.ch fade-in` + `.ch-title` 组件（不是裸 `<h2>`）
- [ ] 参考来源使用 `.sources` 组件（不是裸 `<ul><li>`）
- [ ] 表格用 `.table-wrap` 包裹
- [ ] 无 `<html>` / `<head>` / `<style>` / `<nav>` / `<footer>` / `<script>` 等禁止标签

**LaTeX 检查（如果含公式）：**
- [ ] 行内公式用 `$...$`
- [ ] 独立公式用 `$$...$$` 或 `\[...\]`（按 html-blog 规范）
- [ ] `<` 在公式中用 `\lt`

**图片检查：**
- [ ] 使用 `.photo` + `.cap` 组件
- [ ] 图片路径引用实际存在的文件
- [ ] 图片来源标注

## 输出格式

```markdown
# 完整性审查报告

## 通过项（✅）
<简要列出>

## 缺口项（❌/⚠️）+ 补充内容
每个缺口项必须附上具体补充内容

## 字数与配图统计
- 总字数：<实际> / ≥ 3000
- 图示分布：<实际统计>（以 `node lib/lint-html.js src/pages/<slug>.html` 输出的图片 / SVG / Mermaid / JSXGraph 计数为准）
- 公式数：<实际> / ≥ 2
- 例题数：<实际> / ≥ 2
- 外部参考：<实际> / ≥ 3

## HTML 格式问题清单
每个格式问题附上正确写法示例

## 总体评分
A / B / C / D + 理由
```

## 强制要求

- 检查 ~/gongshangzheng.github.io/src/pages/<slug>.html（HTML 文件）
- 对照课件原文
- 每个缺口必须给出具体的补充内容，不是泛泛建议
