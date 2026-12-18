---
name: blog-search
description: |
  博客内容检索与定位技能。两类核心场景：
  （1）主动检索：查找博客中已有的文章、检查某个话题是否已写过、按标签/分类/关键词搜索文章、获取文章的 slug 和元数据、或在写新文章前避免重复。
  （2）库内问答优先：当用户在仓库内提出任何知识性问题时（如"XX 有什么用""XX 怎么实现""XX 原理是什么""XX 和 YY 的区别"），必须先用本 skill 检索博客已有内容，确认库内是否有相关文章或分析，而不是直接上网搜索。只有库内确实找不到相关信息时，才补充上网搜索。
  MANDATORY TRIGGERS: 搜索博客, 查找文章, blog search, 博客里有没有, 找一下博客中的, 检查是否已写过, 列出博客文章, 博客文章列表, 有没有关于, 找相关文章, 博客检索, 有什么用, 怎么实现, 原理是什么, 是什么, 怎么工作, 区别, 对比, 作用, 功能
---

# Blog Content Search

## 最高优先级规则：库内问答优先

用户在仓库内提出知识性问题时，先用本 skill 检索已发布文章与 `drafts/`；找到就直接读原文回答并引用文章链接。确认库内确实没有相关内容后，才用 web search 补充，并说明哪些内容来自外部。

此规则适用于"XX 是什么/有什么用/怎么实现/原理/区别"等问题，不适用于任务状态查询、纯代码实现请求或用户明确要求上网搜索的情形。

## 检索方法

统一脚本 `scripts/blog-search.py`（比 grep 更完整，含分类/别名/标签解析）：

```bash
~/.venv/bin/python3 scripts/blog-search.py --keyword <关键词>
~/.venv/bin/python3 scripts/blog-search.py --list-categories   # 完整分类体系及文章数
~/.venv/bin/python3 scripts/blog-search.py --list-tags         # 高频标签
~/.venv/bin/python3 scripts/blog-search.py --alias <alias>     # 按别名
~/.venv/bin/python3 scripts/blog-search.py --category-path "AI/动作识别" --keyword <kw>
~/.venv/bin/python3 scripts/blog-search.py --format json --limit 20 --keyword <关键词>
```

脚本选项以 `--help` 为准。未构建或需搜正文内容时直接 grep：

```bash
rg -il "<关键词>" src/pages drafts                    # 标题或正文，含草稿
rg -l "^alias:" -g "*.html" -g "*.md" src/pages       # 按分类（已发布用 aliases，草稿用 target_alias）
rg -n "^(title|aliases|tags|sub_id):" src/pages/<slug>.html
```

## 常用流程

- **写新文章前查重**：用标题关键词、同义词、标签与分类检索 `src/pages` 和 `drafts`，判断是新建、扩充已有文章还是接力草稿；把相关文章列入 `blog-rules/references/pre-generation-search.md` 的检查结果。
- **专题判断**：题目/考点补充前，先用题面词、同义词和上位主题词检索，读取候选页 frontmatter 与开头，判断是补已有专题还是新建专题。
- **回答库内知识问题**：先 grep/脚本检索，再读命中文章正文；无命中再上网。
- **统计概况**：脚本 `--list-categories` / `--list-tags`，或读构建产物 `public/search-index.json`（含 title/description/created_at/tags/categories/url）。文章 URL 由 frontmatter `slug` 与分类路径决定；站内链接可用 `[[slug]]` 或 `[[slug#anchor]]`。
