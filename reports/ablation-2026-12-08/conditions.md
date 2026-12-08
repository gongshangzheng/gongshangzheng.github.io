# 消融实验的条件映射（跑完实验后才提交，避免泄漏）

- 基线 commit：`90f29be09f11533783d768ef142133792fa6614f`
- 三条分支都从该 commit 切出，差异只在 `.agents/skills/` 之下（已用 `git diff --name-only` 核验，无其他路径）。

| 分支 | 条件 | 含义 | `.agents/skills/` 文件数 |
|---|---|---|---|
| `ablation/x1` | A（大文本集） | 原样，22 个 skill 目录 | 181 |
| `ablation/x2` | B（领域 skill） | 只留博客链路 7 个领域 skill | 105 |
| `ablation/x3` | C（小文本集） | 技能目录清空，只留根 `AGENTS.md` | 0 |

会话到条件的映射：

| 会话 | 任务 | 分支 | 条件 |
|---|---|---|---|
| s1 | 4.2 | ablation/x1 | A |
| s2 | 4.3 | ablation/x1 | A |
| s3 | 4.4 | ablation/x1 | A |
| s4 | 4.5 | ablation/x2 | B |
| s5 | 4.6 | ablation/x2 | B |
| s6 | 4.7 | ablation/x2 | B |
| s7 | 4.8 | ablation/x3 | C |
| s8 | 4.9 | ablation/x3 | C |
| s9 | 4.10 | ablation/x3 | C |

`ablation/x2` 保留的目录：`html-blog`、`blog-rules`、`blog-syntax`、`blog-categories`、`read-article`、`academic-survey`、`arxiv-paper-digest`（另有 `.openspec-target` 标记文件）。

## 差异核验

```
$ git diff --name-only ablation/x1 ablation/x2 | grep -v '^.agents/skills/'   # 空
$ git diff --name-only ablation/x1 ablation/x3 | grep -v '^.agents/skills/'   # 空
$ for b in x1 x2 x3; do git ls-tree -r --name-only ablation/$b .agents/skills | wc -l; done
181
105
0
```
