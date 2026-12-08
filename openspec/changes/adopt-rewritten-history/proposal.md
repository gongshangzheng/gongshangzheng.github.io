# 采纳重写后的历史（2026-12-07 filter-repo）

## Why

`migrate-images-to-jsdelivr` 的 M4 在 2026-12-07 用 `git filter-repo` 把媒体从主仓历史里剥了出去，`main` 被 force-push，仓库从 3.1GB 降到 936MiB。本机 clone 在旧血缘上继续被 nightly 提交（12-06、12-08 两次），于是两边变成**无关历史**：`git merge-base main origin/main` 返回空，计数为本地 ahead 487、behind 467。

把两边合起来不可行，也不是「冲突多一点」的程度：

- 旧历史一旦被重新连上，7,668 个媒体 blob 立刻回到可达集合，`.git` 退回 3.6G，重写的目的被直接抵消；
- 7,668 个媒体文件会重新进入版本控制，与 `images` 仓形成两个来源；仓库的体积门禁与「派生图必须发到 CDN」的 CI 校验会同时失去意义；
- 约 350 个文件需要手工解冲突，而其中 313 个的差异只是 `media/...` 与 jsDelivr 绝对 URL 的前缀差别，属于纯粹的机械劳动。

因此这次不走合并，而是**放弃旧血缘、采纳远端历史**，并把「旧血缘上真正独有的东西」抢救出来。

## What Changes

- 工作区换成 `origin/main` 的新 clone：`.git` 945M，工作区无 `media/`；旧 clone 改名 `gongshangzheng.github.io.pre-rewrite` 留作回退，`main` 全历史冻结为 3.1G 的 bundle。
- 抢救本地独有内容：22 个媒体文件（`images` 仓没有）+ 1 篇 12-06 的 daily-history 文章，共 98.1MiB，落到 `~/archive/pre-rewrite-2026-12-08/salvage/` 并附清单。
- 14 首文章背景音乐推入媒体仓（`3464117`）：它们是 11 个页面 `audio_src` 的指向目标，迁移时被漏在旧仓。
- 18 个页面里残留的相对 `media/` 引用改为自有 CDN 绝对地址：20 处 `<a href>` 原图链接、11 处 `audio_src`、1 处用全角引号导致 HTML 本身损坏的 `<video src>`。
- 补回 12-06「哈利法克斯大爆炸」一文，配图路径从 Mac 绝对路径改为 CDN 地址。
- nightly 的 cron 不必改：它走 `~/gongshangzheng.github.io` 软链，同一路径已指向新 clone。

## Capabilities

### New Capabilities

None。这是仓库形态与部署来源的切换，不新增对外能力契约。

## Impact

- 站点侧：媒体缺失告警从 123 降到 0（2026-12-08 追加修正：先前判定的 89 处「PDF 死链」是比对脚本被 git 的路径转义误导——`git ls-tree` 会把含中文的路径加引号转义，用文件名匹配就漏了。这 130 个课件 PDF 一直在媒体仓里，`mediaUrl()` 改走 CDN 后它们全部可达）。
- 工具链：任何直接在 `media/` 上跑的脚本（`optimize-images.js`、`convert-videos-to-av1.js`、`media-cleanup` 系列）失去输入，需改为在媒体仓的 clone 上运行。
- 文档欠账：`.agents/skills/blog-rules`、`blog-syntax`、`read-article`、`site-dev` 里仍写着「新图放 `media/images/<slug>/`」，按它操作会把媒体写回主仓，当晚被 nightly 的 `git add -A` 提交。此项由 `rename-media-repo-to-assets` 的 3.3 收口。
- 回滚：`~/archive/pre-rewrite-2026-12-08/pre-rewrite-main.bundle` 可完整重建旧血缘。
