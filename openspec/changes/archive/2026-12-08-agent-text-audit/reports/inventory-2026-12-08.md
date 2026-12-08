# agent 面向文本编目（2026-12-08）

扫描范围：`.agents/skills/**/*.md|org`、`AGENTS.md`、`docs/*.md`、`openspec/specs/*.md`，共 **126 个文件、545KB**。
引用计数：该文件路径/文件名在其他文件正文中被提到的次数（文内引用），以及在 `lib/ scripts/ tests/ .github/` 里被提到的次数（代码引用）。

> 注意：`SKILL.md` 是靠 frontmatter 的 `description` 被检索命中的，**不以文件名被引用**是正常现象，不能直接判为死文本。判断死文本要看 reference/phases 这类被主动读取的文件。

## 体量前 20

| bytes | 文内引用 | 代码引用 | 代码块 | 硬约束词 | 文件 |
|---:|---:|---:|---:|---:|---|
| 24654 | 20 | 0 | 8 | 41 | `.agents/skills/html-blog/SKILL.md` |
| 23658 | 0 | 0 | 9 | 24 | `.agents/skills/openspec-explore/SKILL.md` |
| 21955 | 18 | 0 | 50 | 1 | `.agents/skills/blog-syntax/references/plots.md` |
| 20165 | 20 | 1 | 43 | 32 | `.agents/skills/blog-syntax/references/html-components.md` |
| 19473 | 0 | 0 | 4 | 24 | `.agents/skills/openspec-archive-change/SKILL.md` |
| 17535 | 0 | 0 | 5 | 21 | `.agents/skills/openspec-propose/SKILL.md` |
| 17016 | 0 | 0 | 4 | 15 | `.agents/skills/openspec-sync-specs/SKILL.md` |
| 13901 | 1 | 0 | 8 | 7 | `.agents/skills/blog-drafts/SKILL.md` |
| 13128 | 4 | 0 | 6 | 8 | `.agents/skills/site-dev/SKILL.md` |
| 13034 | 0 | 0 | 5 | 1 | `.agents/skills/openspec-apply-change/SKILL.md` |
| 11819 | 0 | 0 | 2 | 12 | `.agents/skills/openspec-update-change/SKILL.md` |
| 10985 | 11 | 0 | 3 | 1 | `.agents/skills/blog-categories/references/subcategory-organization.md` |
| 10730 | 16 | 0 | 11 | 10 | `.agents/skills/blog-categories/SKILL.md` |
| 10664 | 0 | 0 | 5 | 40 | `.agents/skills/historical-narrative/SKILL.md` |
| 10321 | 1 | 0 | 5 | 20 | `.agents/skills/course-notes/SKILL.md` |
| 9780 | 6 | 0 | 1 | 8 | `.agents/skills/read-article/SKILL.md` |
| 9227 | 6 | 0 | 11 | 14 | `.agents/skills/course-notes/references/note-structure.md` |
| 8737 | 24 | 0 | 13 | 5 | `.agents/skills/blog-syntax/references/mermaid.md` |
| 8584 | 0 | 0 | 1 | 4 | `.agents/skills/github-repo-read/SKILL.md` |
| 7738 | 2 | 0 | 12 | 20 | `.agents/skills/course-notes/phases/composition.md` |

## 零引用的非入口文件（8 个，20KB）

这些文件既不被他文提及，也不被代码提及。SKILL.md 已排除（按 description 检索命中）。

| bytes | 文件 |
|---:|---|
| 5658 | `docs/PERF-BASELINE.md` |
| 5389 | `.agents/skills/arxiv-paper-digest/README_EN.md` |
| 3040 | `docs/skill-lint-update-patches.md` |
| 2342 | `.agents/skills/arxiv-paper-digest/src/crawler/RSS_PARSING.md` |
| 2332 | `.agents/skills/arxiv-paper-digest/src/crawler/USAGE.md` |
| 1075 | `docs/DEPLOY.md` |
| 1050 | `docs/slide-compiler.md` |
| 478 | `.agents/skills/historical-narrative/phases/org-note.md` |

## 已可机械化的候选（第二批）

| 规则 | 现在写在哪 | 可落地的检查 |
|---|---|---|
| 相对 `media/` 引用必须为 0 | 已落地 | `tests/repo-invariants.test.js`（ratchet） |
| 媒体仓旧名不回流 | 已落地 | 同上 |
| 页面不写 Mac 绝对路径 | 已落地 | 同上（17 页债单） |
| frontmatter 必填字段 | `blog-syntax/SKILL.md` | 测试遍历 `src/pages`，断言字段齐全 |
| `sub_id` 同级唯一 | `blog-categories/SKILL.md` | 测试读 `data/*.json` 断言唯一 |
| slug 唯一且与文件名映射一致 | `data/article-slugs.json` | 测试断言双向一致 |
| 图片必有 width/height | `perf-budget` 已有部分 | 并入现有门禁 |
| `srcset` 档位必须在清单内 | `media-srcset.test.js` 已部分覆盖 | 扩展到全部页面 |

## 判断类（暂保留）

- 写作风格与句型约束（`blog-rules`、`AGENTS.md` 的写作要求）
- 配图来源优先级（`image-priority.md`）：涉及版权与可获取性的取舍
- OpenSpec 审批节点与豁免（`blog-rules/references/openspec-gate.md`）
