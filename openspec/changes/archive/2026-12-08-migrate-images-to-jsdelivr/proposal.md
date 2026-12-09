## Why

本仓（Hugo 博客）2026-12-06 时 `diskUsage` 约 3.1GB，其中 HEAD 上就有 8213 张图片（`media/` 7633 张、`drafts/assets/` 565 张，合计约 1145MB），其余体积分散在历史提交里。git 对图片/视频的 delta 压缩几乎无效，导致：

- 每次 `clone` 要拉 4.5GB 工作区，CI 与本地预览都慢
- 图片一改就多一份新 blob，历史只增不减
- GitHub Pages 发布链路每次都携带全部媒体

图片本质是"外部分发资产"，不需要跟文章版本绑在同一个 git 历史里。

## What Changes

- 新建公开仓 `gongshangzheng/images`，按原相对路径存全部 8213 张图片（**搬走，不是删除**）
- 仓库内所有图片引用改为 jsDelivr CDN 地址
  `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/<原路径>`
- 本地构建/抽样验证通过后，用 `git filter-repo` 把图片从本仓历史剥离，force-push `main`
- 完成后本仓只保留文本与代码，媒体走 CDN

## 非目标

- 不改文章内容与语义
- 不动 `openspec/`、`src/`、`scripts/` 等与图片无关的部分
- 不引入付费存储或需要备案的域名
- 不处理 `media/videos/*.mp4`、`media/pdf/*.pdf` 之外的二进制（这两类在本次范围内，因为同属 7633 个文件）

## 状态更新（2026-12-09）：本轮迁移已被撤销

主人决定回到仓内媒体：每张新图都要先推图床仓再用 CDN 地址，摩擦过大；仓内媒体唯一的代价是本地磁盘，可以接受，仓库变大也接受。

本次撤销做了什么：把 `media/` 从 `gongshangzheng/assets` 复制回本仓、`src/pages` 的 1843 处 jsDelivr 地址改回 `media/…` 相对路径、`lib/replace.js` 的 `MEDIA_CDN` 前缀清空（短代码生成的地址随之变本地）、派生图（`.w960`/`.w1600`）改回由 `build.js` 生成到 `public/media/`，并删掉 CI 里校验图床派生图与 `data/media-variants.json` 一致的步骤。

不要重跑这套迁移。派生图清单 `data/media-variants.json` 与尺寸清单 `data/media-dims.json` 仍在，但含义已变：前者记录本地派生的宽度档位，不再对应远端发布物。
