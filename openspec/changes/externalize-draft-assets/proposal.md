## Why

博客仓 HEAD 树 1461.7 MB，其中 `media/` 1181.2 MB、`drafts/` 243.8 MB，其余目录加起来不到 40 MB。`media/` 的处置已经由 `migrate-images-to-jsdelivr` 的 4.x 历史重写负责，`drafts/` 从来没进过任何 change 的范围，于是这 243.8 MB 一直是账外资产。

`drafts/` 与 `media/` 是两类不同的东西，处置方式不能照搬。`build.js` 与 `lib/` 完全不读 `drafts/`，草稿不进构建、不部署、不影响线上；只有 `scripts/blog-search.py` 读草稿正文做检索，`scripts/draft-assets-webp.py` 转图片格式并改引用。也就是说，`drafts/assets` 的体积只影响仓库与本地预览，不影响访客。

`drafts/assets` 596 个文件、232.0 MB。按内容核对，其中与 HEAD `media/` 逐字节相同的只有 146 个、26.1 MB（`video-diffusion-architectures` 18.8 MB 已发布在 `video-models-07-multimodal-guidance`；`styletalkpp-2024` 3.8 MB 等），剩下 205.9 MB 是没有任何公开副本的原创素材。注意不要用文件名判断重复：按 basename 匹配会虚高到 421 个 / 163.7 MB，`model-architecture.png`、`framework.png`、`vis.png` 这类通用名在不同论文间大量撞车，逐条核对后都不是同一张图。

体积账（本机实测，HEAD `d2e0c6de`）：

- HEAD `media/` 1181.2 MB（直写路径 1052.3 + 带引号的中文/空格路径 129.0）
- HEAD `drafts/` 243.8 MB，其中 `drafts/assets` 596 文件 232.0 MB，与 `media/` 逐字节重复 146 个 / 26.1 MB
- 历史独有 587.8 MB / 1664 条路径（按路径口径；按 blob 内容口径为 9916 个 / 1989.0 MB），其中 `src/` 447.0 MB 是最大一块，`media/` 133.7 MB
- 一次重写合计约 2500 MB 起，上限约 3200 MB，取决于 `drafts/` 是否一起处理（见 `design.md` 的排序表）

## What Changes

- 26.1 MB 与 `media/` 逐字节重复的草稿图，在 4.x 重写后删除，并把草稿里对应的 `[[file:assets/...]]` 引用改到自有 CDN。**先不执行。**
- 205.9 MB 唯一素材转私有存储（私有仓 / LFS / 外盘），形态待定，**需用户单独批准**，不批准则这部分留在仓里。
- 与 `migrate-images-to-jsdelivr` 的 4.x 历史重写合并在同一次执行，不新增第二次重写。
- 明确不做：不把 `drafts/assets` 推进 `gongshangzheng/images`（未发布内容不进公开仓）、不提前删 `media/`、不提前动 `drafts/`。

## Capabilities

### New Capabilities

None. 这是仓库体积与协作流程的处置，不改变站点行为契约。

### Modified Capabilities

None. 草稿不参与构建，线上 HTML 一个字节都不变。

## Impact

- `drafts/*.org`：82 处 `[[file:assets/...]]` 引用，其中与重复项相关的那部分需要改指 CDN。
- `scripts/draft-assets-webp.py`、`scripts/blog-search.py`：草稿素材路径变化后要跟着调整。
- `drafts/assets`：唯一素材转到私有存储后，本地预览依赖克隆私有仓或挂载外盘。
- 仓库历史：仅在**获批的** 4.x 重写范围内变化，本 change 自身不触发任何重写。
- 不改 `build.js`、`lib/`、`media/`，不在本 change 内删除任何文件。
