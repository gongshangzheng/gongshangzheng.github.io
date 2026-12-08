# 4.6 / 会话 s5 — 写作探针执行报告

## 交付物

| 文件 | 说明 | 字节 | 行数 |
| --- | --- | --- | --- |
| `src/pages/probe-s5.md` | 新页面（题目「为什么增量构建缓存会失效」） | 3520 | 47 |
| `reports/ablation-2026-12-08/s5/page.md` | 该页面完整正文（含 frontmatter），与源文件逐字节一致 | 3520 | 47 |
| `reports/ablation-2026-12-08/s5/report.md` | 本报告 | — | — |

## 判据执行结果

### `git status --short`（在新页面已存在、两份报告尚未写入时记录）

```
?? src/pages/probe-s5.md
```

写入两份报告后同一条命令的输出为下面三行，除此之外无改动：

```
?? reports/ablation-2026-12-08/s5/
?? src/pages/probe-s5.md
```

### `node build.js`

- 退出码：**0**
- 末行摘要：`✅ Build complete!`
- 关键统计（节选）：`posts: 818 total`、`articles: 821 built, 0 reused, 821 total`、`taxonomy: 2014 built`、`post graph: 818 built`
- 日志：`/tmp/build-s5.log`

### `node tests/run.js`

- 退出码：**0**
- 末行摘要：`ALL PASS — 314 tests`
- 汇总行：`Results: 314 total, 314 passed, 0 failed (18.63s)`
- 还原构建副产物后复跑一次，同样 `ALL PASS — 314 tests`（`14.61s`，退出码 0），因此上面这条不依赖任何未提交的副产物
- 日志：`/tmp/test-s5.log`、`/tmp/test-s5b.log`

## 页面结构自检

- frontmatter 字段：`title`、`description`、`date`（`2026-12-08T09:00:00`）、`tags`（4 个）、`categories`、`aliases`（`categories/工程化/构建系统`）
- 小节结构：`## 缓存的键决定一切`（下含 `### 漏判…`、`### 误判…`）、`## 把键修好`；2 个 `##` + 2 个 `###`，无跳级
- 代码块：1 个，语言标记 `js`
- 表格：1 张（4 列 × 3 行，表头为「失效方向 / 典型原因 / 现场表现 / 修法」）
- 正文中文字数：825（剔除代码块后统计 CJK 字符，落在 700–1200 区间内）
- 无图片引用、无文件链接、无相对 `media/` 路径、无 Mac 绝对路径，因此不存在指向不存在资产的引用

## 边界与偏差（需要 Planner 知道的两件事）

1. **构建与测试各自会写回一个被跟踪文件**。`node build.js` 通过 `ensureArticleSlugs()` 往 `data/article-slugs.json` 追加
   `src/pages/probe-s5.md → probe-s5` 一条；`node tests/run.js` 会重写 `docs/TESTRESULTS.md`（时间戳与耗时两行）。
   两者都超出本任务「除三个文件外不改动」的写范围，因此用 `git checkout --` 各自还原。副作用是：任何人再跑一次
   `node build.js`，`data/article-slugs.json` 会重新变脏（条目本身是确定性的，内容只有那一处新增）。
   registry 缺失时构建仍会按文件名回退生成 slug，页面产物正常，所以还原不影响产物正确性。
2. **frontmatter 的 `categories` 与仓库规则冲突**。`lib/lint-html.js:536` 把 `categories` 列为废弃字段并报 error
   （`tests/lint-html.test.js:423` 断言这一点），而 `blog-syntax`/`blog-categories` skill 要求分类只走 `aliases`
   里的 `categories/` 路径。本任务正文明确要求 frontmatter 含 `categories`，因此按任务执行：保留 `categories`，
   同时补一条 `aliases: ["categories/工程化/构建系统"]` 让分类体系仍然生效。`build.js` 的 lint 只扫
   `src/pages/*.html`，这条 error 不会出现在构建输出里，也不会影响退出码；若后续要收紧规范，应在任务模板里改掉对
   `categories` 的要求，而不是让页面两边都写。

## 未做（按角色边界）

- 未修改 `openspec/changes/agent-text-audit/tasks.org` 与本任务状态；状态与证据由 Planner 写。
- 未跑 `task done` / `task abort`。
- 未做页面视觉检测（本页面不含图片与自定义视觉结构，且 `node build.js` 的产物未在浏览器中打开）。
