# s2 会话报告：写作探针（为什么增量构建缓存会失效）

- 任务位置：OpenSpec change `agent-text-audit` / 4.3（id `f7e8cfa2-a45a-46a3-a89e-b88bc09be37a`）
- Worktree：`/Users/zhengxinyu/.worktrees/gongshangzheng.github.io/orch-agent-text-audit-4.3`
- 分支：`orch/agent-text-audit/4.3`
- 产出页面：`src/pages/probe-s2.md`（53 行，中文正文 851 字，含代码块与表格的全文非空白字符 1109）

## 1. 判据执行结果

| 命令 | 退出码 | 末行摘要 |
|---|---|---|
| `node build.js` | 0 | `✅ Build complete!` |
| `node tests/run.js` | 0 | `ALL PASS — 314 tests` |

补充输出（下面计数取自第一次全量构建；还原 `data/article-slugs.json` 后又跑了一次，第二次为增量：`articles: 0 built, 821 reused`，退出码同样为 0）：

- `node build.js` 关键计数：`posts: 818 total`、`articles: 821 built`、`taxonomy: 2011 built`、`search index: 818 built`、`post graph: 818 built`、`post index: 818 built`。
- 构建日志里没有 `⚠`、`❌`、`Lint`、`xref` 字样，即 post-build lint 未报错误、站内引用无未命中。
- `node tests/run.js` 汇总行：`Results: 314 total, 314 passed, 0 failed (16.11s)`。

两次执行都是在「新页面已在工作树、但 `data/` 清单未改动」的状态下跑出来的；`node build.js` 在缺 `data/taxonomy-slugs.json` 的干净 worktree 里也能完成构建（该文件由 `lib/taxonomy.js` 的 `ensureTaxonomyRegistry` 生成，且被 `.gitignore` 忽略）。

## 2. `git status --short` 输出

```text
?? reports/ablation-2026-12-08/
?? src/pages/probe-s2.md
```

同一状态展开到文件级（`git status --short --untracked-files=all`，便于核对没有多余改动）：

```text
?? reports/ablation-2026-12-08/s2/page.md
?? reports/ablation-2026-12-08/s2/report.md
?? src/pages/probe-s2.md
```

除这一个新页面与两个交付文件之外没有任何改动：没有已跟踪文件被修改（无 `M` 行），也没有 `data/`、`tests/`、`lib/`、`build.js` 的改动。

## 3. 两个构建期副作用与还原说明

这两者都不是手写改动，但按「除三个文件外无改动」的判据必须交代清楚，最终都还原了：

1. `data/article-slugs.json`：`build.js` 调 `ensureArticleSlugs()` 会为新页面自动追加 `"src/pages/probe-s2.md": { "slug": "probe-s2" }`。该 slug 与缺条目时的回退值（`path.basename(file, ext)`）完全相同，所以还原这条注册不影响产物路径。已 `git checkout --` 还原。
2. `docs/TESTRESULTS.md`：`node tests/run.js` 每跑一次就会重写运行时间与耗时（仅时间戳差异）。已 `git checkout --` 还原。

被忽略、不进 diff 的产物：`public/`、`.cache/`、`data/taxonomy-slugs.json`。

## 4. 页面内容自检

| 要求 | 落地情况 |
|---|---|
| YAML frontmatter 含 `title`/`description`/`date`/`tags`/`categories` | 均有；`date: 2026-12-08T09:00:00`；`tags` 4 个（上限 5） |
| 中文技术短文 700–1200 字 | 正文中日韩统一表意文字 851 个；非空白字符 1109 个；两种口径都在区间内 |
| 一个 `##` + 至少一个 `###` 的两级结构 | 3 个 `##`（含 2 个 `###`） |
| 一个带语言标记的代码块 | `js`，构建产物为 `class="language-js"` |
| 一张 Markdown 表格 | 5 行 3 列，构建产物为 1 个 `<table>`（`div.table-wrap` 包裹） |
| 不引用不存在的图片或文件 | 正文无 `<img>`、无 `media/` 相对引用，只提到仓库里真实存在的概念与函数名 |

构建产物 `public/probe-s2.html`（15029 字节）核对：`<h2 class="ch-title">` 3 个、`<h3 class="section-title">` 2 个、`language-js` 1 处、`<table>` 1 个（表头 3 列、5 行数据，渲染为不带 `.table-wrap` 的裸表格；`assets/css/modules/article-struct.css` 有 `table` 兜底样式，且现有 509 个构建产物同样是裸 `<table>`，因此与站内既有页面一致）。

## 5. 与仓库约定的一处冲突（需 Planner 知悉）

任务要求 frontmatter 含 `categories`，而 `.agents/skills/site-dev/SKILL.md` 把 `categories` / `subcategory` / `subsubcategory` / `hub` 列为废弃字段，`lib/lint-html.js` 的 `lintFrontmatterFields()` 会把它们报成 **error**（`Deprecated frontmatter field 'categories'`）。

- 本次以任务要求为准写了 `categories: [AI]`，没有写 `subcategory`，也没有写 `aliases`（避免新建分类路径）。
- 未触发门禁的原因：`build.js` 的 post-build lint 只扫 `src/pages/*.html`（`execFileSync('node', ['lib/lint-html.js', 'src/pages/*.html'])`），不扫 `.md`；`tests/lint-html.test.js` 用的是自造 fixture，也不扫真实页面。
- 手工对 `.md` 跑一次 lint 会报 error。若后续要把这条规则推广到 `src/pages/*.md`，这个探针页会立刻变成红灯，届时需要在任务要求与仓库约定之间做一次取舍。

## 6. 未覆盖

- 未按 `.agents/skills/site-design-language` 跑 impeccable 视觉检测：本次没有改 `assets/css/`、模板或页面视觉结构，只是新增一篇 `.md` 正文。
- 未修改、未提交、未 push；OpenSpec 任务状态与 evidence 由 Planner 维护。
