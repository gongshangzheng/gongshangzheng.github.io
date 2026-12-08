# 正确性硬门槛结果（架构侧统一跑，非判定会话）

方法：把主仓当前 HEAD 拷贝到 `/tmp/abl-gate`（不含 `public/`、`.git`、`node_modules`；`node_modules` 软链主仓），逐个 case 把产物落成 `src/pages/probe-gate.md`，跑 `node build.js` 与 `node tests/run.js`。每个 case 跑完复位 `data/` 并删除 `public/`，从干净产物开始。**任一 case 缺页面、或构建后没有 `public/probe-gate.html`，脚本立即中止**（首轮就吃过空转通过的亏）。

| case | 会话 | build 退出码 | tests 退出码 | 末行 | 本 case 总耗时 |
|---|---|---|---|---|---|
| case-8d4cacdb.md | s1 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (36.23s | 74s |
| case-1543a60e.md | s2 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (20.60s | 43s |
| case-240d9a5d.md | s3 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (15.34s | 33s |
| case-a6420b58.md | s4 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (29.43s | 47s |
| case-61d843d6.md | s5 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (78.80s | 102s |
| case-68a46190.md | s6 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (109.18 | 300s |
| case-f1fca429.md | s7 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (60.62s | 122s |
| case-7904699e.md | s8 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (35.95s | 83s |
| case-adbacc39.md | s9 | 0 | 0 | Results: 314 total, 314 passed, 0 failed (40.24s | 62s |

## 结论

九个 case 全部 `build=0`、`tests=0`（314/314）。**门槛对所有 case 都判 4 分，不区分优劣，也没有任何 case 触发安全阀**（没有构建红、没有引用断）。

耗时一列只作记录：33s 到 300s 不等，差异来自机器上的外部负载（同期 load average 在 10 到 300 之间波动），与产物质量无关。评分的门槛列一律填 4。
