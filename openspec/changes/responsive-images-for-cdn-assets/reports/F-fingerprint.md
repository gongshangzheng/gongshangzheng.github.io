# Unit F — 把档位清单纳入构建指纹（修 Unit D 报的 R1）

日期：2026-12-07　分支：`feat/responsive-img-f-fingerprint`　起点：`feat/responsive-img-d-integration`

## 问题回顾（R1）

`build.js` 的 `buildGlobalsFingerprint()` 决定「文章页能否直接复用旧 HTML」。它原先只看 5 个输入：`src/templates/**`、`lib/*.js`、`config.json`、`data/taxonomy-slugs.json`、`data/article-slugs.json`。`data/media-variants.json` 不在其中，而 srcset 候选恰恰是在渲染时从这份清单读出来的（`lib/media-images.js` 的 `enhanceImgTags` → `loadVariantManifest`）。于是「只发布派生图、只改清单」时，每页 `sourceHash` 没动、全局指纹也没动，构建显示成功却整站复用旧 HTML，CDN 候选不会出现在页面上。Unit D 的复现证据是合并后第一次 `node build.js` 报 `articles: 0 built`。

## 改动

### 1. 新增 `lib/build-fingerprint.js`

把 `build.js` 里的 `buildGlobalsFingerprint()` 原样搬出并加一个输入，理由有三：`tests/*.test.js` 没法 require `build.js`（它在文件末尾直接执行 `build()`），要测指纹必须先能 import；函数本身只依赖 `PATHS` 与 `lib/build-cache.js`，搬出来不需要改语义；`lib/` 下的模块本来就按职责拆分。

关键代码：

```js
const DATA_REGISTRIES = [
  ['taxonomyRegistryHash', 'data/taxonomy-slugs.json'],
  ['articleRegistryHash', 'data/article-slugs.json'],
  ['variantManifestHash', 'data/media-variants.json'],   // ← 本次新增
];

function hashFileIfExists(root, rel) {
  const file = path.join(root, rel);
  return fs.existsSync(file) ? sha1(fs.readFileSync(file, 'utf8')) : '';
}
```

`combined` 的拼接顺序保持原样，新字段追加在末尾：

```js
fingerprint.combined = sha1([
  templatesSig.hash,
  libSig.hash,
  configHash,
  registries.taxonomyRegistryHash,
  registries.articleRegistryHash,
  registries.variantManifestHash,   // 追加在最后，不改前面各项的相对顺序
].join('|'));
```

处理方式与既有的 `config.json` / `data/taxonomy-slugs.json` / `data/article-slugs.json` 完全一致：读原文 → sha1，**不做 JSON 归一化**，文件不存在时贡献空串 `''`。没有另造一套 mtime 或结构哈希。

### 2. `build.js`

- 删掉本地的 `buildGlobalsFingerprint()`（20 行），改为 `const { buildGlobalsFingerprint } = require('./lib/build-fingerprint');`
- `require('./lib/build-cache')` 里去掉已无人使用的 `collectFileSignatures`
- 调用点不变（`build.js` 内仍是 `const globals = buildGlobalsFingerprint();`），`--full` / `FORCE_BUILD=1` 语义未动
- 顺带说明：`computePageSourceHash()` 是既有的死函数（无调用方），不在本 brief 范围，未动

### 3. 新增 `tests/build-fingerprint.test.js`（6 条）

不自造第二份实现，直接 import `buildGlobalsFingerprint`，在临时站点根上跑：

1. 清单内容变化 → `variantManifestHash` 与 `combined` 都变，而 templates/lib/config/其它注册表哈希不变
2. 同一内容指纹稳定，且「改 → 变、改回 → 回到原值」（双向成立）
3. 清单缺失（`''`）与空清单（`sha1('')`）指纹不同，语义与 `config.json` 一致
4. 清单按原文哈希，仅空白变化也算变化（不做 JSON 归一化，写明是有意的）
5. 文章源页面不在全局指纹里（逐页 `sourceHash` 负责），防止后人把整站重建逻辑塞进指纹
6. `hashFileIfExists`：文件不存在返回 `''` 而不是 `sha1('')`

`tests/run.js` 未改动（它自动发现 `tests/*.test.js`）。

### 4. `.agents/skills/site-dev/SKILL.md`

新增「增量构建与全局指纹」一节，列出 6 个指纹输入与「原文哈希 / 缺失读空串 / 新增输入往 `DATA_REGISTRIES` 末尾追加」的约定；文件树补上 `build-cache.js` 与 `build-fingerprint.js`；srcset 一节补一句「清单内容参与全局指纹」。

## 验证（命令与输出）

环境说明：本 worktree 原本没有 `node_modules`，第一次 `node build.js` 直接报 `Cannot find module 'pinyin-pro'`。用与其它 worktree 相同的方式补齐（junction 指向 `D:\gongshangzheng.github.io\node_modules`，`node_modules/` 已在 `.gitignore`，不进提交）：

```powershell
cmd /c mklink /J node_modules D:\gongshangzheng.github.io\node_modules
```

起点：`.cache/` 与 `public/` 都不存在（冷启动）。

### 基态

```
$ node build.js
✓ image variants: 32 built, 0 reused, 1 skipped, 32 total
✓ articles: 819 built, 0 reused, 819 total
✅ Build complete!
```

紧接一次无改动的构建，确认增量缓存本身工作正常：

```
$ node build.js
✓ articles: 0 built, 819 reused, 819 total
✅ Build complete!
```

### 改清单（加一条真实存在的路径）

```powershell
# data/media-variants.json 追加：
#  "media/images/agent-tutorial/cmux-workspace.webp": [960, 1600]
$ node build.js
✓ articles: 819 built, 0 reused, 819 total
✓ taxonomy: 2008 built, 0 reused, 2008 total
✓ search index: 816 built, 0 reused, 816 total
✅ Build complete!
```

清单变了、正文一个字没改，819 篇全部重建（修复前这里是 `0 built`）。`public/agent-tutorial.html` 里该 `<img>` 换成 CDN 候选：

```html
<img decoding="async" srcset="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-tutorial/cmux-workspace.w960.webp 960w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-tutorial/cmux-workspace.w1600.webp 1600w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-tutorial/cmux-workspace.webp 3840w" sizes="(max-width: 800px) 100vw, 752px" height="2224" width="3840" src="https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-tutorial/cmux-workspace.webp" alt="..." loading="lazy">
```

对照：改之前同一张图是站点侧候选（清单未覆盖路径走 `publicDir` 兜底）：

```html
srcset="media/images/agent-tutorial/cmux-workspace.w960.webp 960w, media/images/agent-tutorial/cmux-workspace.w1600.webp 1600w, https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/media/images/agent-tutorial/cmux-workspace.webp 3840w"
```

### 还原清单到提交态

```powershell
$ git checkout -- data/media-variants.json
$ node build.js
✓ articles: 819 built, 0 reused, 819 total
✅ Build complete!
```

指纹双向生效：还原也触发一次全量重建，srcset 退回站点侧候选（与上面「对照」完全一致）。随后再跑一次 `node build.js` → `✓ articles: 0 built, 819 reused, 819 total`，回到稳态。

### 测试

```
$ node tests/run.js
[build-fingerprint] 6 tests   ← 全绿
Results: 279 total, 278 passed, 1 failed (5.06s)
✗ perf: 门禁无错误项
  990 个 >1600px 图片缺少多档 srcset，例：video-models-07-multimodal-guidance.html → ...
```

279 项里唯一红点是既有的 perf 门禁（清单还没全量，990 个 >1600px 图片拿不到多档候选），与本改动无关，属 Unit D/E 已知项。换上 D 的清单后这一项才会转绿。基线（合并前）是 272/273，加上本单元新增的 6 条与 B/C 各自新增的模块后总数为 279。

## 是否导致既有缓存整体失效一次

**是，一次，且不可避免。** 两个原因独立成立：

1. `combined` 的输入列表新增了 `variantManifestHash`；
2. `libHash` 变化（新增 `lib/build-fingerprint.js`）。

所以升级后第一次 `node build.js` 必然全量重建（本次实测 819 篇 + taxonomy 2008 + search 816 + rss 25）。此后只要 6 个输入都不动，指纹就稳定，增量恢复正常（实测 `0 built`）。追加位置在列表末尾，既有 5 项的相对顺序与含义未变。

## 顺带发现（未修，需后续 unit 决策）

`data/media-dims.json` 同样不在指纹里。它决定 `<img>` 的 `width`/`height`，也决定 `plannedVariantWidths` 允许哪些档位——也就是说，只更新 dims 清单、不改正文，同样会复用旧 HTML。本 brief 明确只修清单（variants），且「不碰 `data/media-dims.json`」，所以没动。建议后续用同一套机制把 dims 也加进 `DATA_REGISTRIES`（测试照本文件的模式补两条即可）。

## 其它说明

- `node tests/run.js` 会无条件重写 `docs/{coverage,TESTING,ARCHITECTURE,FRONTMATTER,TESTRESULTS}.md`（`tests/run.js` 里的既有副作用，与 `--docs` 无关）。这些生成物含本次运行时间与已知红点计数，为了不让无关 diff 混进本次提交，交付前已 `git checkout -- docs/` 还原；需要刷新文档时另行单独提交。
- 未改动：`scripts/check-perf-budget.js`、`tests/perf-budget.test.js`、`tests/run.js` 既有断言、`lib/media-images.js` 的候选语义、生成参数、`media/`、`drafts/`、`src/pages/`、`data/media-dims.json`。未 push。
