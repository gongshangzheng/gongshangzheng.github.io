# 设计：媒体仓改名 images → assets

## 选 `assets` 而不是 `media` 或 `blog-media`

仓内路径已经镜像了整个博客仓的布局：`media/`、`drafts/assets/`、`src/assets/`、`src/pages/` 都在里面。若改名为 `media`，URL 会读成 `.../media@main/media/images/...`，两个 media 叠在一起，而且 `drafts/assets/` 这类路径仍然与仓名不符。`assets` 同时覆盖图片、音频、视频、PDF 与草稿素材，与 README 的「media assets」表述一致。

`blog-media` 更明确但更长，且同样漏掉 `drafts/assets/` 的语义。取 `assets`。

## 顺序：先改名再改引用，中间留一次短窗口

两种顺序都可行：

1. 先改引用再改名：`assets` 地址在改名完成前不存在，站点从 push 到改名之间所有图片 404。
2. 先改名再改引用：旧 `images` 地址是否继续可用取决于 jsDelivr 对 GitHub 跳转的处理。

选 2，并且把「改名 + 改引用 + push」压在一次会话里完成。窗口期从改名到 Pages 部署完成，约 3 到 5 分钟。选择这个顺序的理由是：如果 jsDelivr 会跟随 GitHub 的仓库跳转，窗口期里旧地址仍然 200，等于零中断；若不会跟随，中断时长也只是这一次部署的时长。反过来选 1，中断时长无法压缩。

## 旧地址能否继续解析：必须实测

GitHub 为仓库重命名保留 web 与 git 的跳转，但 jsDelivr 是按 `user/repo` 解析后回源取文件的，它是否跟随跳转没有可靠文档。因此不改名直接假定「会跟随」，也不假定「必然断」，而是先用一个一次性探针仓实测：

- 建临时刻名相同的公开仓（如 `gongshangzheng/jsdelivr-rename-probe`），放一个文件，确认 jsDelivr 走 `@main` 取到。
- 改名为第二个名字，等 1 分钟，再用旧名字与新名字各取一次。
- 记录三次响应码与 `date`、`x-jsdelivr` 相关响应头，作为 `reports/` 证据后删仓。

探针结论决定发布策略：若旧地址继续 200，发布窗口可以更从容；若旧地址立刻 404，则把「改名」与「push 新引用」之间的间隔压到最小。

## 替换方式：按基底字符串替换，不做正则语义推断

1 919 处引用的形态有 `<img src>`、`<a href>`、`<video src>`、`audio_src:`、markdown 图片、org 文档、CI 注释与测试夹具，逐类改容易漏。统一按字符串 `gh/gongshangzheng/images@` → `gh/gongshangzheng/assets@` 替换，覆盖面由一次全局 grep 兜底；替换后跑 `grep -c` 对比前后计数是否一致（除新增文档里的说明性提及）。

代码里的 5 处常量另行手改，并在替换后 grep 全仓确认 `gongshangzheng/images` 只出现在历史文档与本次 change 目录中。

## 回滚

- 仓库层：把 GitHub 仓名改回 `images`，GitHub 会恢复原跳转。
- 内容层：revert 一次提交即可，替换是一次 commit 内的纯文本改动，无数据迁移。
- 两者可以独立回滚，因此不需要在发布前备份仓内文件。
