## 背景与现状核对

- 仓库实际结构：`media/`（图片、视频、PDF）、`drafts/assets/`、`src/`（Hugo 页面）、`scripts/`、`openspec/`
- 分支是 `main`（不是 `master`），HEAD 为每日自动提交（`Nightly auto sync`）
- 图片统计（HEAD，2026-12-06）：8213 个，约 1145MB；`media/` 7633 个、`drafts/` 565 个
- 未使用 Git LFS（无 `.gitattributes` 过滤规则）

## 设计判断

**为什么不走 LFS**：LFS 只是把内容搬到配额区，GitHub Free 的 LFS 配额只有 1 GiB 存储 + 1 GiB/月流量，3GB 图片会持续产生费用；而 jsDelivr 分发免费、GitHub 存储不计仓库体积之外的额外配额。

**为什么用独立仓而不是同仓另一分支**：jsDelivr 按 `<user>/<repo>@<ref>/<path>` 取文件，独立仓能把"仓库体积"与"媒体体积"彻底分开，且历史清理只需重写本仓。

**为什么必须搬走而不是删除**：博客已发布的文章依赖这些图片，任何一张缺失都会造成线上红叉。迁移的唯一安全前提是目标仓里"一张不少"，数量必须核对到 8213。

## 落点

| 内容 | 落点 |
|---|---|
| 8213 张图片 | `gongshangzheng/images`（公开），路径保持原样 |
| 引用 | 全部改写为 `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/<原路径>` |
| 本文档 | `openspec/changes/migrate-images-to-jsdelivr/` |

## 并行与独占

- 独占：本 change 的文件；`media/`、`drafts/assets/` 的引用改写
- 不可并行：搬图（1.x）→ 改引用（2.x）→ 验证（3.x）严格串行，前者是后者的事实基础
- 第 4 节（历史重写）是**人工闸门**：必须由人确认 1–3 全部有证据后才执行，且执行前要有独立 mirror 备份

## 风险

- 单文件超过 20MB 时 jsDelivr 不代理，需要单独确认（`media/videos/*.mp4` 里有 21.1MB 的 `lip-sync-safari.m4v`）
- filter-repo 重写会让所有已有克隆失效，需在完成后通知各机器重新 clone
- GitHub `diskUsage` 字段是惰性统计，推送后不会立刻反映真实体积

## Nightly 自动提交复查（2026-12-07）

**结论：会写回。** 名为 `Nightly auto sync` 的提交不在本仓 `.github/workflows/` 里，由仓外调度器在 00:00–00:05 之间触发（83 次提交中 00:01 有 46 次）。它按整个工作区提交，不区分文本与二进制：83 次提交共带入 5037 处图片变更（5028 个不同路径），其中 `media/images` 4613、`drafts/assets` 401、`drafts/_assets` 11、`src/assets` 1、`src/pages` 1；单次最多带入 2275 张（`8e7c41f3`，2026-10-16）。

推送端的图片由「每日历史小知识」定时任务抓取：它把 Wikimedia Commons 图片或 mmx 生图写进 `src/assets/media/images/daily-history.jpg`，沙盒限制时还会在 `src/pages/src/assets/media/images/` 留副本；抓图来源与限制见 `src/assets/media/images/.daily-history-log.md`、`src/assets/media/images/daily-history.txt`、`src/assets/media/daily-history/run-log.md`。当前 HEAD 上不属于本次迁移范围的媒体还有 `src/assets/` 7 个（2.67MB）、`src/pages/src/` 1 个（1.41MB）、`drafts/_assets/` 11 个（7.11MB）、根目录 2 张截图（0.35MB）。

因此迁移完成后，夜间提交仍会把新图写回本仓；调整方案另开 `openspec/changes/guard-nightly-image-writeback/`（暂存阶段拦截媒体、每日历史配图落 images 仓、清理越界媒体）。

## 顺带发现：响应式图片回归（2026-12-07）

迁移把 `src/pages` 里的 `media/...` 相对引用改成 jsDelivr 绝对 URL，打断了「引用 → 派生图 → srcset」这条链路。

**迁移前的链路**：相对引用被 `scanReferencedMedia` 的 `media/...` 正则命中，图片进入变体队列生成 `.w960/.w1600`；`enhanceImgTags` 再用同一个 `src` 查尺寸表，注入 width/height 与 `srcset`。

**迁移后断在哪一环**：CDN 绝对 URL 不匹配 `scanReferencedMedia` 的正则，因此不再生成派生图；`enhanceImgTags` 拿 CDN URL 也查不到尺寸表，width/height 与 srcset 一起消失。实测 1809 个自有 CDN `<img>` 里只有 11 个带 width+height，这 11 个的尺寸来自正文里手写的属性，不是注入结果；srcset 为 0。

**已修复的部分**（本仓 commit `9a009b68`）：`cdnToRepoPath` 把 CDN URL 反查成仓库路径，`readDimsManifest` 从 `data/media-dims.json`（1740 条）取尺寸，`enhanceImgTags` 改以仓库路径为键；新增的 `publicDir` 选项让 srcset 只写 `public/` 里确实存在的派生图。修复后 width+height 覆盖 1809/1809，srcset 出现在 19 个 `<img>`、3 个页面上——这 19 个正好是原图仍在 `media/`、派生图仍被生成的图。

**尚未解决的部分**：1000 张 >1600px 的自有大图没有多档 srcset。派生图仍只在站点侧生成，`scanReferencedMedia` 仍不认 CDN 引用，所以这批图的 `.w960/.w1600` 根本不存在，`publicDir` 检查只会诚实地不声明它们。

**门禁数字怎么读（本地，无 CI 缓存）**：`scripts/check-perf-budget.js` 的「>1600px 图片需多档 srcset」只在标签已带 `width` 时才判定。基线对照用 `11a435d1` 的 lib 代码重建后跑 `node scripts/check-perf-budget.js --check`，得 `errors=1`、`largeWithoutSrcset=3`、`withWidthHeight=11/1810`；修复后 `errors=1`、`largeWithoutSrcset=1000`。同一项检查从 3 处变成 1000 处，是尺寸终于可见后测量口径暴露出来的存量缺口，不是本次修复新引入的缺陷，也没有把原本通过的检查变红。

**CI 现状（2026-12-07 修正）**：GitHub CI 上 `9a009b68` 的 Build and Deploy 是 success，`11a435d1` 与 `9e672d00` 才是 failure。绿的原因不是站点真的具备响应式图，而是缓存把缺口盖住了。`.github/workflows/deploy.yml` 的 Cache image derivatives 步骤把 `public/media` 一起缓存，key 取 `media/**/*` 的哈希，`restore-keys` 是 `media-derivatives-`；本次迁移没有删除 `media/` 原图，key 不变，每次构建都命中旧缓存，带回来的 `public/media` 里仍有迁移前生成的 `.w960/.w1600`。`enhanceImgTags` 的 `publicDir` 检查因此找得到候选，perf 门禁随之通过。

本地没有这份缓存，`ensureVariants` 又只对 `scanReferencedMedia` 命中的 32 张图生成派生图，所以本地跑同一个门禁会如实报出 1000 处。两份结果对不上，差别在缓存而不在代码；CI 绿的只是缓存，不是能力。

**排序约束**：`responsive-images-for-cdn-assets` 必须在 4.x 历史重写之前落地。缓存里的派生图是靠 `media/` 原图算出来的，两者同源：4.x 删掉原图后缓存 key 立刻失配，`restore-keys` 只能拿到迁移后的快照，`public/media` 不再带派生文件。那一刻 CI 会转红，线上也真的缺少变体（尺寸注入不受影响，srcset 消失），之后要补变体只能从 images 仓远端重新构造。换句话说，重写一次就同时失去缓存掩体和本地原图，修复窗口随之关闭。

**明确否决的路线**：在 `scripts/check-perf-budget.js` 里给自有 CDN 图登记豁免。它改的是测量口径而不是内容，还得连带改 `tests/`，等于把缺口藏起来。

### 三条候选路线

| 路线 | 做法 | 优点 | 代价 |
|---|---|---|---|
| A1 站点侧派生 | build 时按清单把自有 CDN 原图下载到 `.cache/`，生成 `.w960/.w1600` 发布到 `public/media/...`，srcset 指本站 | 不动 images 仓与正文，派生图路径与现在一致 | gh-pages 重新背上 MB 级派生图体积，迁移「本仓回到纯文本量级」的目标被反向抵消；构建依赖网络，离线构建退化 |
| A2 局部派生 | 只给每页第一屏的大图派生，其余不派生 | 改动面最小 | 门禁仍需按页维护例外，治标不治本；同一篇文章内行为不一致 |
| A3 变体随原图进 images 仓（选定） | 在 `gongshangzheng/images` 里生成并提交 `.w960/.w1600`，srcset 候选直接指 jsDelivr | 本仓保持纯文本量级；构建无网络依赖；jsDelivr 分发与缓存免费，和原图同仓同路径规则 | images 仓体积增长；需要变体生成与发布流水线，并与 `data/media-dims.json` 保持同步；20MB 单文件上限约束仍在 |

A3 立为后续 change `openspec/changes/responsive-images-for-cdn-assets/`，本 change 不实现。

## Open Questions

- 超过 20MB 的单文件（21.1MB 的 m4v、10.4MB 的 pdf）是否改用 GitHub Release 资产分发，需要实测 jsDelivr 行为后决定
