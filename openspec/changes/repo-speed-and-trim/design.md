# 设计：部署提速与死代码清理

## 为什么不做「100 倍」

实测基线：冷构建 20.9s、热构建 4.7s、测试 13.7s、部署 1m46s ~ 3m。构建本身已经很快，把 4.7s 变成 47ms 不现实，把 20.9s 变成 0.2s 需要换掉整套页面生成模型，且换完也不会让部署更快——部署的大头不在构建。

把时间按步骤摊开，十倍级收益只可能来自两处：装依赖与逐图 HEAD 校验。这次两处都动了，实测结果：

| 步骤 | 改前 | 改后 |
|---|---|---|
| 装依赖 | 约 40s（回源） | 1s（命中 npm cache + `--prefer-offline`） |
| 构建 | 9 ~ 20s | 9s |
| CDN 派生图校验 | 约 260s（975 次 HEAD） | 0s（无图改动，直接跳过） |
| 测试 | 4 ~ 14s | 4s |
| 部署总计 | 1m46s ~ 3m | **42s** |

所以目标从来不是「100 倍」，而是「让每次 push 的时间与实际改动成比例」。

## `--only-changed` 的边界

只校验改动的图有一个天然缺口：如果有人在 `assets` 仓回滚或删除了一个旧文件，而本仓没有任何对应提交，这次校验不会发现。用三种情形兜住：

1. 首次 push / 手动触发（没有 `before` SHA）→ 全量校验；
2. `data/media-variants.json` 或 `data/media-dims.json` 自身改动 → 全量校验（「改了清单却没发图」正是要抓的漂移）；
3. 其余 push → 只校验涉及的原图与其派生档。

这不是无缝的，所以写进 proposal 的 Impact，而不是藏在实现里。

## 拆掉 `public/media` 缓存

缓存 `public/media` 制造了一种假象：站点上有文件、仓里没有。664 处 PDF 嵌入失效之所以长期没被发现，就是因为它。删掉这条缓存路径的同时把 cache key 从 `media/**` 换成两份清单——媒体不在仓里了，key 再盯着 `media/**` 只会得到恒定的哈希。

## 死代码为什么「没有」

第一版盘点报出「27 个孤儿模块、5,677 行」，那是错的：依赖解析时把 `require` 解析成了绝对路径，却拿它和相对路径的键做比较，于是所有被 `build.js` 正常 require 的模块都被判成孤儿。修正后：70 个文件、14,476 行，孤儿只有 `lib/lint-html.js` 一个，而它是 `npm run lint` 的入口。

教训写在这里而不是只写在提交信息里：**任何「X% 是死代码」的结论，先用一个已知活着的模块做阳性对照**。这次的正对照就是 `lib/config.js`——它被 `build.js` 第一行 require，如果盘点说它死了，盘点就是坏的。

## 删的动作怎么分批

1. 一次性迁移脚本：确认无引用、无文档提及、且对应迁移已完成，按批删；
2. 疑似死 CSS 类：逐个在模板、页面、JS 拼接、数据生成里确认，一次删一批并在构建后人工看 3 个代表页面；
3. 多余导出：纯机械，删完跑测试即可。

每批都必须 `node build.js` 与 `node tests/run.js` 全绿才提交。不做「先删再修」。

## 工具备注：本阶段 orch 的可用边界（2026-12-08 实测）

派单前踩了两个坑，已上报 orch 侧架构会话（`t1x3`），结论记录在此以便后续会话不再重踩：

1. **`orch wave` 在本机不可用**：`orch init --tools pi` 写入的 `wave-guard.sh` 调用 `orch wave --check-plan` / `--check-merge`，而当前 CLI 的 `orch wave` 不支持这两个选项，preflight 直接 `exit 2` 且不打印 violation 记录。orch 侧已确认为真 bug 并立项（根因在其 `src/integrations/pi/sync.ts` 的受管模板写死了 `check_flag`）。在此之前用 `orch run --task id:<org-id> --driver herdr` 逐任务派单。
2. **worker 首次启动会停在 `Trust project folder?`**：无人应答时 ledger 变 `needs-human`，而 `orch run` 仍以 `exit 0` 返回。当前绕行是 dispatch 后立刻 `hc keys <term> enter`。orch 侧有意不自动信任（避免把安全决策变成默认），正在改为「派发前 fail-closed 并给出显式确认命令」。
