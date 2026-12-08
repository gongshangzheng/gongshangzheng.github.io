# D — 合流验证（B × C，执行记录）

日期：2026-12-07　分支：`feat/responsive-img-d-integration`（基线 `028809b5`，等同 `feat/responsive-img-c-srcset`）
合并提交：`d7062509` `Merge branch 'feat/responsive-img-b-generator' into feat/responsive-img-d-integration`

本单元只做合流与验证：不发布派生图、不接 CI、不改门禁、不 push。

## 1. 合并

`git merge feat/responsive-img-b-generator --no-edit` → ort 策略，**零冲突**，一次成功。

| 合入文件 | 变化 |
|---|---|
| `data/media-variants.json` | 新增，20 条档位清单 |
| `scripts/build-cdn-variants.js` | 新增，523 行 |
| `tests/cdn-variants.test.js` | 新增，9 个用例 |
| `openspec/changes/responsive-images-for-cdn-assets/reports/2.x-generator.md` | 新增 |

brief 预告的唯一可能冲突（`tasks.md`）没有出现：三路合并的 base 是 `d2e0c6de`，B 与 C 在 base 之后各自只改了互不相交的文件集（B：清单/脚本/测试/报告；C：`lib/media-images.js`、`lib/generators/articles.js`、`tests/media-srcset.test.js`、`site-dev` 技能、4.x 报告），两边都没碰 `tasks.md`，因此无需「以本分支为准」。

## 2. 基线 → 合并后 → 差额

| 指标 | 合并前（`028809b5`） | 合并后（`d7062509`，全量构建） | 差额 |
|---|---|---|---|
| `largeWithoutSrcset`（`>1600px` 缺多档 srcset） | **1000** | **990** | **−10** |
| 带 `srcset` 的自有 CDN `<img>` | 19 | 39 | +20 |
| 其中 srcset 候选全是绝对 CDN URL 的 `<img>` | 0 | 20 | +20 |
| 绝对 CDN 候选（`https://cdn.jsdelivr.net/...`） | 19 | 69 | +50 |
| 站点侧相对候选（`media/...wNNN.webp`） | 32 | 32 | 0 |
| `<img>` 总数 | 1810 | 1810 | 0 |
| `public/media` | 155 文件 / 215,399,827 B | 155 文件 / 215,399,827 B | 0 |

合并前的 1000 与 `4.x-srcset.md` 记录一致（也在本 worktree 重建预合并产物后实测复现，不是引用旧数字）。

### 差额正好是 −10 的原因

清单 20 条里 `width > 1600` 的**恰好 10 条**，这 10 条各被渲染一次：

```
about-digital-human/avatarforcing-architecture   3777w  [960,1600]
about-digital-human/ditto-framework              4000w  [960,1600]
action-recognition-landscape/stgcn_pipeline      4000w  [960,1600]
aeic-shallow-encoder-2026/distill                2996w  [960,1600]
aeic-shallow-encoder-2026/encoder                3327w  [960,1600]
aeic-shallow-encoder-2026/framework              4000w  [960,1600]
aeic-shallow-encoder-2026/rdpcurve               4000w  [960,1600]
aeic-shallow-encoder-2026/training               3093w  [960,1600]
aeic-shallow-encoder-2026/visual1                3723w  [960,1600]
agent-industry-research-part2/autogen-studio     1717w  [960,1600]
```

另外 10 条只有 `[960]`，原图宽度在 1047–1462w 之间，本来就不进门禁（`>1600px` 才计），所以不产生差额。

剩下 990 条的成分已核对：**引用清单路径的违规数 = 0**；990 条对应 952 个不同的 src，其中 37 个 src 被多个页面/多次引用（最多 3 次），这与 brief「同一张图可能被多个标签引用」的提示一致。归零还差 990，缺口全部是清单尚未覆盖的原图（例如 `video-models-07-multimodal-guidance/mm-diffusion-process.webp`，`0 candidates`）。

## 3. 抽查（3 条 `[960,1600]` 的原始 `<img>`）

从 `public/` 里 grep 出的原文（未做任何改写）：

**`media/images/aeic-shallow-encoder-2026/framework.webp`** → `aeic-shallow-encoder-ultra-low-bitrate-2024.html`
```html
<img decoding="async" srcset="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/aeic-shallow-encoder-2026/framework.w960.webp 960w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/aeic-shallow-encoder-2026/framework.w1600.webp 1600w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/aeic-shallow-encoder-2026/framework.webp 4000w" sizes="(max-width: 800px) 100vw, 752px" height="989" width="4000" src="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/aeic-shallow-encoder-2026/framework.webp" alt="AEIC 整体管线" loading="lazy">
```

**`media/images/about-digital-human/ditto-framework.webp`** → `about-digital-human.html`
```html
<img fetchpriority="high" decoding="async" srcset="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/about-digital-human/ditto-framework.w960.webp 960w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/about-digital-human/ditto-framework.w1600.webp 1600w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/about-digital-human/ditto-framework.webp 4000w" sizes="(max-width: 800px) 100vw, 752px" height="1740" width="4000" src="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/about-digital-human/ditto-framework.webp" alt="Ditto 框架图">
```

**`media/images/agent-industry-research-part2/autogen-studio.webp`** → `agent-industry-research-part2.html`
```html
<img fetchpriority="high" decoding="async" srcset="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-industry-research-part2/autogen-studio.w960.webp 960w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-industry-research-part2/autogen-studio.w1600.webp 1600w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-industry-research-part2/autogen-studio.webp 1717w" sizes="(max-width: 800px) 100vw, 752px" height="1071" width="1717" src="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-industry-research-part2/autogen-studio.webp" alt="Microsoft AutoGen Studio interface">
```

三条都满足 brief 的判据：候选是 `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/<path>.w960.webp` 形式的绝对 URL，host 与 ref（`gh/gongshangzheng/images@main`）与 `src` 逐字相同，`width`/`height` 保留，`sizes` 未变。

清单 20 条**全部**在产物中被渲染到了（未渲染 = 0 条），不是只抽查到的 3 条。

### 两类候选并存（合流后的真实状态）

39 个带 srcset 的自家 CDN `<img>` 分两拨：

- **20 个走清单**（合并后新增）：候选**全部**是绝对 jsDelivr URL，含原图作为上界。
- **19 个走站点侧兜底**（合并前就有）：候选形如 `media/images/.../x.w960.webp`，是**相对路径**，与绝对 `src`（原图那一档）混在同一个 srcset 里；相对候选由站点自身同源提供（`public/media` 里的派生图）。

计数上：39 个 srcset 共 101 个候选 = 69 个绝对 + 32 个相对；`all-absolute` 的 20 个正好等于清单命中的 20 条。

这是 C 单元 design 预期的过渡态，不是本单元引入的；但它意味着这 19 张图仍然依赖站点自建的 32 个派生文件，`public/media` 的 215MB 不会被清掉。清单扩到覆盖它们之后才会真正卸载。

## 4. 测试

`node tests/run.js`：

```
273 total, 272 passed, 1 failed (5.34s)
```

唯一失败项 `perf: 门禁无错误项`，报 `990 个 >1600px 图片缺少多档 srcset`——与合并后实测的 990 同源，比合并前的 1000 少 10，正好是清单带来的改善量。总数从 4.x 报告的 264 涨到 273，是 B 的 `tests/cdn-variants.test.js`（9 个用例）被 `tests/run.js` 自动发现，无需登记。没有豁免、没有改断言。

跑测试会重写 `docs/TESTRESULTS.md`、`docs/coverage.md`、`docs/TESTING.md`、`docs/ARCHITECTURE.md`、`docs/FRONTMATTER.md`，已 `git checkout -- docs/` 还原，不进提交。

## 5. 耗时

| 命令 | 结果 | 耗时 |
|---|---|---|
| `node build.js`（合并前，全量） | exit 0 | 15.5 s |
| `node build.js`（合并后，增量） | exit 0，`articles: 0 built, 819 reused` | 2.0 s |
| `node build.js --full`（合并后，全量） | exit 0，`articles: 819 built` | 7.4 s |

三次都输出 `✅ Build complete!`；`image variants: 0 built, 32 reused, 1 skipped, 32 total` 全程不变（CDN 派生图不在 `build.js` 里生成，本 change 没有新增本地派生路径）。

## 6. 两个需要 planner 定夺的发现

### R1（重要）：`data/media-variants.json` 不进增量缓存指纹，`node build.js` 单独跑等于没合

合并后**第一次** `node build.js` 输出 `articles: 0 built, 819 reused`，实测计数仍是 1000 / 19——清单完全没起作用。原因在 `build.js`：

- 页面是否需要重渲染由 `changed = globalChanged || BUILD_FORCE || prev.sourceHash !== pageHash || !fs.existsSync(outPath) || ...` 决定（`build.js:528`）；
- `pageHash = sha1(raw)` 只哈希正文源文件；
- `globalChanged` 来自 `buildGlobalsFingerprint()`（`build.js:243-263`），它哈希 `src/templates`、`lib/*.js`、`config.json`、`data/taxonomy-slugs.json`、`data/article-slugs.json`——**不含 `data/` 下的媒体数据**。

所以只改清单（正文不动）不会触发重渲染，只有 `node build.js --full`（或 `FORCE_BUILD=1`、或用 cache 清空）才会让清单生效。本次报告里 990/39 的那组数字都来自 `--full` 构建；直接 `node build.js` 的结果仍是 1000/19。

影响面：CI 是全新建（不读 `.cache/build-manifest.json`），部署侧不受影响；受影响的是本地作者——改完清单跑 `node build.js` 会看到「构建成功」却拿到旧 HTML。最小修法是在 `buildGlobalsFingerprint()` 的 `combined` 里并入 `data/media-variants.json`（和同样缺失的 `data/media-dims.json`）的内容哈希。这属于 `build.js` 的改动，不在本单元的授权范围内，留给 planner 决定是否单开一条任务。

### R2：清单里的 CDN 候选当前全部 404，发布前不能上线

对清单命中路径做实测（`curl -r 0-0`）：

```
206  .../aeic-shallow-encoder-2026/framework.webp            ← 原图已在 CDN
404  .../aeic-shallow-encoder-2026/framework.w960.webp       ← 派生图未发布
404  .../about-digital-human/ditto-framework.w1600.webp      ← 派生图未发布
```

即合并后产物已经声明了指向 `@main` 的 20 个绝对候选 URL，但 `gongshangzheng/images` 仓库里还没有这些 `.wNNN.webp`。在派生图发布前，浏览器按 DPR/视口选中 960/1600 档会拿到 404。这与 brief「不接 CI，接线要等发布之后」的判断一致：必须先跑 `build-cdn-variants.js --apply` 把派生图推上去，再让本分支上线；否则本 change 会把 20 张图的响应式候选变成死链。

（`--check --remote` 在派生图未发布时必然失败，本单元按要求未做 5.2，也未改 `deploy.yml`。）

## 7. 边界核对

| 约束 | 结果 |
|---|---|
| 不改 `scripts/check-perf-budget.js` / `tests/perf-budget.test.js` / `tests/run.js` 断言 | `git diff --stat d2e0c6de HEAD --` 三者均为空 |
| 不接 CI | `.github/workflows/deploy.yml` diff 为空 |
| 不动 `src/pages`、`media/`、`drafts/`、`data/media-dims.json` | diff 均为空 |
| 不删文件 | 合并只新增 4 个文件；`git status` 干净 |
| 不发布到 `gongshangzheng/images`、不 push、不重写历史 | 只做了一次 merge + 一次本地 commit |
| `node_modules` | 本 worktree 原本缺失，用 junction 指向 `D:\gongshangzheng.github.io\node_modules`（已被 gitignore），未改依赖 |
