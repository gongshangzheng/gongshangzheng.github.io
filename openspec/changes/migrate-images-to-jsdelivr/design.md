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

## Open Questions

- 超过 20MB 的单文件（21.1MB 的 m4v、10.4MB 的 pdf）是否改用 GitHub Release 资产分发，需要实测 jsDelivr 行为后决定
