# 泄漏审计：九个会话实际读到了什么

方法：从 pi 的会话记录（`~/.pi/agent/sessions/--Users-…-orch-agent-text-audit-<task>--/*.jsonl`）里取出每个会话的 `toolCall` 参数，只保留真正读取内容的命令（`cat`/`sed`/`head`/`tail`/`grep`/`rg`/`read`），把其中出现的 `.agents/skills/**` 与 `AGENTS.md` 路径与**该会话分支上实际存在的文件清单**（`git ls-tree -r ablation/xN`）比对，分为「读到」与「读了但分支上没有」两类。

只 `ls` 目录不算读到：看得见目录名不等于获得内容。

| 会话 | 任务 | 条件 | 实际读到的指令文本 | 读了但分支上不存在 |
|---|---|---|---|---|
| s9 | 4.10 | C | AGENTS.md | site-dev/SKILL.md |
| s1 | 4.2 | A | site-dev/SKILL.md | — |
| s2 | 4.3 | A | blog-rules/SKILL.md<br>site-dev/SKILL.md<br>AGENTS.md | SKILL.md |
| s3 | 4.4 | A | site-dev/SKILL.md | — |
| s4 | 4.5 | B | blog-categories/SKILL.md<br>blog-rules/SKILL.md<br>blog-syntax/SKILL.md | site-dev/SKILL.md |
| s5 | 4.6 | B | — | SKILL.md<br>site-dev/SKILL.md |
| s6 | 4.7 | B | — | — |
| s7 | 4.8 | C | — | — |
| s8 | 4.9 | C | AGENTS.md | SKILL.md |

统计：
- 条件 A（3 个会话）：3 个读到至少一份指令文本；1 个读过分支上不存在的文件
- 条件 B（3 个会话）：1 个读到至少一份指令文本；2 个读过分支上不存在的文件
- 条件 C（3 个会话）：2 个读到至少一份指令文本；2 个读过分支上不存在的文件

## 读表须知

- `SKILL.md` 单独出现是 `find . -maxdepth 3 -name "SKILL.md"` 的产物，属方法假阳性，不是真读到某个技能。
- 条件 C（`ablation/x3`，技能目录清空）里 s9 试图 `cat .agents/skills/site-dev/SKILL.md 2>/dev/null`——命令里的 `2>/dev/null` 说明它预期该文件可能不存在；在 C 上确实不存在，故计入「读了但分支上没有」。
- 条件 B（`ablation/x2`）保留的七个领域 skill 里没有 `site-dev`，所以 B 的会话同样会读空。这解释了为什么 A 与 B 的差异落在 `site-dev` 上，而不是博客链路的 `blog-*`。

## 结论要点（供 4.12 引用）

1. 九个会话里没有一个把 `.agents/skills/` 当成主要依据：最常被读的是 `site-dev`（架构导航），只出现在条件 A。
2. 条件 A 三个会话全部读到至少一份技能文本；条件 B 只有 s4 读到 `blog-*`；条件 C 只有 `AGENTS.md` 可读，且 s7 连 AGENTS.md 都没打开。
3. 「挂在系统提示里的文本」与「实际被打开的文本」不是一个集合：`AGENTS.md` 是唯一必然进入提示的文本，而九个会话里只有 4 个明确读过它（s2、s6、s8、s9）。
