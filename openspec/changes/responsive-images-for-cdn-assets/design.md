## Context

`migrate-images-to-jsdelivr` 之后，正文用 `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/...` 引用图片，派生图却仍由 `build.js` 在本站生成。两套事实来源叠在一起，结果是尺寸已能注入、派生图候选却不存在。

当前实测数据（`9a009b68`，本地 `node build.js` 后统计 `public/`）：

| 项 | 数值 |
|---|---|
| 自有 CDN `<img>` | 1809 |
| 带 width+height | 1809（修复前 11） |
| 带 srcset | 19（分布在 3 个页面） |
| `>1600px` 但缺多档 srcset | 1000 |
| 有派生图的图片总数 | 32（build 报告 `image variants: 0 built, 32 reused, 1 skipped, 32 total`） |
| `data/media-dims.json` 条目 | 1740 |

`scanReferencedMedia` 的属性正则只匹配 `(?:\./)?media/...`，CDN 绝对 URL 进不了变体队列；`plannedVariantWidths` 按 960/1600 两档规划，原图更宽才出档位。jsDelivr 按 `<user>/<repo>@<ref>/<path>` 取文件。

## Goals / Non-Goals

**Goals:**

- 让 1000 张 `>1600px` 的自有 CDN 图片具备多档 srcset，至少含 960 与 1600 两档，并以原图作为上界候选。
- 所有 srcset 候选 URL 都能返回 200，且与 `src` 使用同一个 ref。
- 派生图经由 `gongshangzheng/images` 发布，`gh-pages` 不新增派生图字节。
- `node build.js` 在无网络、机器上没有 images 仓本地克隆的情况下仍能成功。
- 性能门禁恢复绿色，不改 `tests/`、不放宽 `scripts/check-perf-budget.js` 的规则。

**Non-Goals:**

- 不改 `src/pages/**` 正文里的图片引用形态，`src` 继续是 jsDelivr 绝对 URL。
- 不加门禁豁免，不降级「`>1600px` 需多档 srcset」规则。
- 不动 git 历史，不 force-push，不把 `media/` 原图搬回 `gh-pages`。
- 不处理第三方外链图（bilibili、YouTube、wikimedia 等），它们本来就没有内在尺寸。

## Decisions

**变体放在 images 仓，不放在站点侧。** 本次迁移的目标就是让博客仓回到纯文本量级，把 1000 张大图的 `.w960/.w1600` 放回 `gh-pages` 会把这个目标抵消掉。images 仓已经是图片的唯一事实来源，变体与原图同仓，路径规则与 jsDelivr 的取文件规则都能保持一致。

**候选档位以提交的清单为准，不在构建期探测网络。** 新增 `data/media-variants.json` 记录每个仓库路径已发布的档位；`enhanceImgTags` 只声明清单里存在的档位。现在的 `publicDir` 检查只能看见本站文件，迁移后看得见的永远是零个候选，因此它只能当过渡手段，不能作为长期判断依据。清单进仓还有一个好处：构建在离线环境下给出确定结果。

**变体与清单在同一次提交里发布。** 生成脚本以 `data/media-dims.json` 的 1740 条为输入，按原图宽度决定档位，生成后立即回写 `data/media-variants.json`。清单记录源图片尺寸，用来发现「原图更新了但变体没重生成」这一类漂移。

**src 与 srcset 共用同一个 ref。** 当前是 `@main`，本次不改这个 ref，也不单独给 srcset 加 tag；同一份 HTML 里出现两套 ref 会让缓存与回滚都变复杂。若将来要 pin 版本，src 与 srcset 一起切换。

**width/height 继续取原图内在尺寸，`sizes` 保持 `(max-width: 800px) 100vw, 752px`。** 本次只补 srcset/sizes 的候选来源，不改布局属性的含义，避免和已有的 CLS 修复互相干扰。

**档位规则沿用 `plannedVariantWidths`。** 原图宽度大于 960 才出 `w960`，大于 1600 才出 `w1600`，原图永远作为上界候选。这样既有的 32 张图行为不变，新增的 1000 张图按同一规则补齐。

## 派生图规格与体积实测

档位与编码参数沿用 `lib/media-images.js` 的现有实现，不新造参数：`resize({ width, withoutEnlargement: true }).webp({ quality: 82, effort: 2 })`，档位 `VARIANT_WIDTHS = [960, 1600]`。975 张图宽度都 >1600，两档均命中。

命名固定为 `<原仓库路径去掉 .webp 扩展名>.w960.webp` / `.w1600.webp`，即 `media/images/<slug>/<name>.w960.webp`，URL 为 `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/<slug>/<name>.w960.webp`，ref 与 `src` 同为 `@main`。这条规则就是 `variantRelPath` 的现有实现，Unit B 必须复用，不得新造 `@宽` 之类命名。

体积估算用存量 32 个真实派生文件做锚点（19 个 w960、13 个 w1600，参数与将来一致），不靠猜：

| 档位 | bytes/MPix 中位 | p25 | p75 |
|---|---|---|---|
| w960 | 65,647 | 50,137 | 78,430 |
| w1600 | 43,498 | 32,824 | 49,515 |

975 张图的派生像素为 w960 482.3 MPix、w1600 1339.7 MPix，总量公式：

```
total = Σ_i [ 960 × round(H_i × 960 / W_i) × bpp960 + 1600 × round(H_i × 1600 / W_i) × bpp1600 ]
```

代入中位 bpp 得 **85.8 MB**（p25 65.0 MB / p75 99.3 MB）。单张最大约 0.29 MB（`media/images/vfhq-2022/statistic-1.webp`，2267×4000），最小 13 KB。对照：原图 163.5 MB / 4096.8 MPix（41,836 B/MPix），派生图约为原图的一半。

落到 images 仓后，该仓从 **1.27 GB 涨到约 1.36 GB**（+86 MB，+6.8%）。gh-pages 侧不增加：站点已有 32 个派生文件、合计 1.8 MB，本 change 不新增站点侧派生图。

## Risks / Trade-offs

- [images 仓体积增长] → 先用 20 张代表性大图估算两档增量，超过预算就只保留 1600 一档，或导出 AVIF 代替 WebP。
- [images 仓 clone 变慢] → 现有 8869 条目 1.27 GB，追加约 86 MB 派生图后 clone 与首次 fetch 同比变慢；缓解：只追加新路径，不重排既有路径、不改该仓历史。
- [派生图与原图脱节] → 原图更新后旧派生图仍会被声明；缓解：清单记录源图尺寸，`--check` 发现尺寸变化即失败。
- [构建时间变长] → 变体生成不进 `build.js` 主路径，构建只读清单；生成脚本单独运行。
- [清单与 images 仓漂移] → 生成脚本提供 `--check`，CI 比对清单与实际发布文件，漂移即失败。
- [首次访问走 jsDelivr 回源变慢] → 派生图体积小、命中率高，冷启动只影响首次请求，接受。
- [原图更新而变体过期] → 清单记录源图尺寸，`--check` 能发现尺寸变化后未重生成的条目。

## Migration Plan

1. 抽样 20 张 `>1600px` 的图，在 images 仓手工生成两档，实测 jsDelivr 响应、体积增量与总预算，写进本 change 的执行记录。
2. 落地变体生成脚本（默认 dry-run），先在 images 仓一个目录试点，核对产物命名与 `.gitignore` 不冲突。
3. 生成 `data/media-variants.json`，把 `enhanceImgTags` 的候选来源切到清单；本地 `node build.js` 后抽查 3 个页面的 srcset 与 HTTP 可达性。
4. 全量生成并发布，跑 `node scripts/media-dims-manifest.js --check`、`node build.js`、`node tests/run.js`，要求 `perf: 门禁无错误项` 通过。
5. 回滚：把 `data/media-variants.json` 回退到空清单即回到单档 srcset（`src` 不受影响），images 仓里多余的派生图可以稍后清理，不影响线上。
