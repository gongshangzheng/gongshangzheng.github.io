---
name: blog-categories
description: |
  博客分类与排序体系的唯一事实来源。
  统一管理：基于 aliases 中 `categories/` 路径的任意深度分类体系、翻译注册表 data/category-names.json、
  搜索别名（aliases）、taxonomy 索引页替换、Hub 页别名、sub_id 同级排序规则，以及 sortable-list/post-graph 短代码。
  所有需要填写或校验分类、aliases、sub_id 的 skill（html-blog、read-article、academic-survey 等）必须读取本 skill。
  MANDATORY TRIGGERS: 分类, category, categories, subcategory, subsubcategory, 博客分类, 分类体系, 选分类, 归类, categorize, aliases, alias, 别名, sub_id, taxonomy index, Hub 别名, 索引页替换, sortable-list, post-graph
---

# 博客分类体系

## 核心设计

- **alias 路径即分类**：每个非 `/index` 的 `categories/` alias 是一条分类路径；一篇文章可属于多条路径。
- **翻译注册表**：`data/category-names.json` 存中文名→英文 slug；无翻译时回退拼音。显示用中文，URL 用 slug。
- **sub_id** 只用于同父节点下的排序。
- 废弃 frontmatter 字段 `categories` / `subcategory` / `subsubcategory` / `hub` 会被 `lib/lint-html.js` 报错，一律改用 `aliases`。

## 路径与 aliases

```yaml
aliases: ["categories/AI/动作识别/动作识别论文精读", "搜索别名1"]
sub_id: 10
```

- 路径段数决定层级深度：`categories/AI` 顶层，`categories/AI/动作识别` 二级，依此类推。
- `aliases` 同时设置搜索别名（非 `categories/` 或 `tags/` 开头的中文/英文词），搜索框可命中。
- Hub 页用 `/index` 别名接管 taxonomy 索引页，并同时写入普通路径：`aliases: ["动作识别", "categories/AI/动作识别/index", "categories/AI/动作识别"]`，`sub_id: 0`；同样适用于 `tags/Mamba/index`。
- 短代码 `{{< sortable-list "categories/AI" >}}`、`{{< post-graph "categories/数学" >}}` 在构建时展开为文章列表/关系图。

现有分类查询：`~/.venv/bin/python3 scripts/blog-search.py --list-categories`。新建或判断归类前，读取 `references/subcategory-organization.md` 查看对应分类的描述、谱段、已发布文章与 `sub_id` 清单。

## 归类与新建规则

| 文章类型 | alias 路径 |
|----------|-----------|
| 单篇论文深度解读 / 横向综述 | `categories/AI/{对应子分类}` |
| 数学型课程笔记 | `categories/数学/{对应子分类}` |
| 非数学课程笔记 | `categories/课程/{对应子分类}` |
| 历史叙事 | `categories/历史/{对应子分类}` |
| 其他 | 按主题归入已有路径 |

- 优先归入已有路径；确实无合适路径时新建。新分类名用中文 2–6 字或英文专有名词，必须是可复用领域名。
- 新增分类名后：在 `data/category-names.json` 添加 `"中文名": "english-slug"`，删除 `data/taxonomy-slugs.json` 缓存，运行 `node build.js`，确认 `public/categories/` 生成英文 slug。只改注册表不删缓存会复用旧拼音 slug（`tests/properties.test.js` 检查缓存与注册表一致）。
- 未在 `references/subcategory-organization.md` 登记的路径按“无系列组织”处理：不填 `sub_id`，标题不加编号前缀。

## sub_id 同级编号

分类索引页按 `sub_id` 升序（缺失按创建时间倒序）。每条同级路径独立从 10 开始、步长 10：

| 内容类型 | sub_id |
|---------|--------|
| Hub / 总览入口 | `0`（并接管索引页） |
| 系列章节 / 正文 | `10, 20, 30...` |
| 同路径多谱段 | 正文 `10–90`，精读 `100+` |

- 分配前先查已有编号：`~/.venv/bin/python3 scripts/check-sub-id.py --category <分类关键词> --suggest`，并对照 `references/subcategory-organization.md`；冲突先修旧文。
- 系列文章每篇必须填 `sub_id`；总览篇 `sub_id: 0` 并用 `categories/.../index` 接管索引页。
- 禁止步长 ≠ 10，禁止旧版跨系列分段编号（`1000-1999` 等）。
