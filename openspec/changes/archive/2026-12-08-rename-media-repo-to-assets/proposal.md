# 媒体仓改名 images → assets

## Why

`gongshangzheng/images` 现在装的不只是图片：14 首文章背景音乐、22 个 PDF 与 MP4、`drafts/` 与 `src/assets/` 下的素材都在里面，README 自己写的是「Blog media assets migrated out of gongshangzheng.github.io」，名字只覆盖了其中一类。

名字错位的代价集中在三处：一是每次讨论「某类文件该不该放这个仓」都要先解释一遍仓库定位（2026-12-08 补入 14 首 bgm 时就是这样）；二是在 `AGENTS.md`、skill 文档和 CI 注释里，`images` 与「媒体资产」被反复并列书写，读起来自相矛盾；三是仓名会出现在 1919 处页面 URL 里，任何一个读者点开图片地址都能看到这个矛盾。

这项改动只解决命名，不改变文件布局、不改变引用路径结构，因此是一次纯机械替换加一次彻底验证。

## What Changes

- GitHub 侧把仓库 `gongshangzheng/images` 改名为 `gongshangzheng/assets`（GitHub 会为重命名保留 web 与 git 跳转）。
- 全站把 `gh/gongshangzheng/images@` 改写为 `gh/gongshangzheng/assets@`，实测基数是 1919 处、350 个文件（311 个页面、12 个 openspec、7 个 skill、4 个 drafts 等）。
- 代码里 5 处硬编码的 CDN 基底同步更新：`scripts/build-cdn-variants.js` 的 `CDN_VARIANT_BASE` 与 `RAW_VARIANT_BASE`、`scripts/media-dims-manifest.js` 的 URL 模板、`lib/lint-html.js` 的 `OWN_CDN`、`lib/media-images.js` 的 `OWN_CDN_RE`；另同步 `deploy.yml`、`tests/media-srcset.test.js` 与 README 中的说明文字。
- 改名后重新跑 `node build.js` 与 `node tests/run.js`，并重生成 `data/media-dims.json`、`data/media-variants.json`（两者按仓内相对路径取值，键不受改名影响，但要确认生成器输出的 URL 基底已换）。
- 更新本机所有 clone 的 `origin` 地址（GitHub 跳转会兜住旧地址，但不应长期依赖跳转）。

## Capabilities

### New Capabilities

None。这是资产定位与引用基底的改名，不新增对外能力契约。

## Impact

- 受影响代码：`lib/media-images.js`、`lib/lint-html.js`、`scripts/build-cdn-variants.js`、`scripts/media-dims-manifest.js`、`.github/workflows/deploy.yml`、`tests/media-srcset.test.js`。
- 受影响内容：350 个含 CDN 引用的文件。
- 不受影响：`data/media-dims.json` 与 `data/media-variants.json` 的键（仓内相对路径）、images/assets 仓内的文件布局、`.cache/` 派生逻辑。
- 失效风险：jsDelivr 按 `user/repo` 解析路径，仓库改名后旧 URL 能否继续解析必须以实测为准（见 tasks M1），不能靠 GitHub 的跳转推断。
