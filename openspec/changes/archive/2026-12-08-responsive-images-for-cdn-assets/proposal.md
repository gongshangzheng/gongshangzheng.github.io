## Why

文章图片已经外置到 `gongshangzheng/images`，派生图却仍由本站生成，同一个问题被拆到了两个地方。`scanReferencedMedia` 只匹配 `media/...` 相对引用，迁移后正文里的 `src` 是 jsDelivr 绝对 URL，本仓的变体队列因此看不到这 1809 张图。

尺寸注入已经在 `9a009b68` 修好（1809 个自有 CDN `<img>` 全部带 width+height），但派生图不存在，`>1600px` 的 1000 张大图仍然拿不到多档 srcset，`tests/perf-budget.test.js` 的门禁项从 3 处违规涨到 1000 处。证据与门禁口径的变化见 `openspec/changes/migrate-images-to-jsdelivr/design.md`「顺带发现：响应式图片回归（2026-12-07）」。

## What Changes

- 在 `gongshangzheng/images` 侧生成并提交 `.w960/.w1600` 派生图，路径规则沿用现在的 `<原路径>.w960.webp` / `<原路径>.w1600.webp`。
- 新增变体生成与档位清单的入口，产物推送到 images 仓；本仓不再依赖 `public/media` 侧派生。
- `lib/media-images.js` 的 srcset 候选从本站 `media/...` 改为自有 CDN 绝对 URL，档位以清单为准，不再靠 `publicDir` 判断。
- `data/media-dims.json` 的生成脚本扩展到同时覆盖派生图与 images 仓现状。
- 性能门禁恢复绿色：`>1600px` 图缺多档 srcset 的数量从 1000 降到 0，且不改 `tests/`、不放宽 `scripts/check-perf-budget.js` 的规则。

## Capabilities

### New Capabilities

None. 这里是构建管线的实现约束，不新增对外能力契约。

### Modified Capabilities

None. 页面 URL、HTML 结构与现有 `<img>` 语义保持不变，改变的只是 srcset 候选来自哪个域名。

## Impact

- `lib/media-images.js`：srcset 候选生成与尺寸/档位数据来源，`enhanceImgTags` 的 `publicDir` 参数退役或改为读取档位清单。
- `scripts/`：新增变体生成与发布脚本，现有 `scripts/media-dims-manifest.js` 扩展档位字段。
- `data/media-dims.json` 及新增的档位清单：提交物，随图片变化。
- `gongshangzheng/images`：新增派生图文件，仓库体积增长。
- `.github/workflows/deploy.yml`：评估是否需要在构建前同步派生图状态；`Build → Test` 的顺序不变。
- **落地顺序约束**：本 change 必须在 `migrate-images-to-jsdelivr` 的 4.x 历史重写之前落地。重写会删除 `media/` 原图，CI 的 `public/media` 派生缓存随之 key 失配，`srcset` 候选一起消失；届时变体只能从 `gongshangzheng/images` 远端重构。
- 边界：不改 `src/pages/**` 正文、不改 `tests/`、不改 `scripts/check-perf-budget.js` 的规则、不动 git 历史。
