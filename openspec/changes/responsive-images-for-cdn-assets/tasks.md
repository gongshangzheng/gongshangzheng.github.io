# Tasks

> 本 change 只做规划，部分已实施：不依赖发布的任务由 3 个 executor 在独立分支完成（见各条「证据」），3.x 与 4.6/5.3/5.4/6.1/6.2 仍等 images 仓发布批准。

## 0. 前置条件（先于一切实施）

- [ ] 0.1 确认窗口未关闭：`git ls-tree -d --name-only HEAD media/` 仍能看到 `media/`，且 `.github/workflows/deploy.yml` 的 Cache image derivatives 步骤 key 仍为 `media-derivatives-${{ hashFiles('media/**/*.webp', 'media/**/*.png', 'media/**/*.jpg', 'media/**/*.svg') }}`（派生缓存可命中）。若 `media/` 已被 4.x 历史重写删除，本判据失效，先按 `migrate-images-to-jsdelivr/design.md` 的排序约束从 images 仓远端重构变体，再进入第 1 组

## 1. 证据与预算

- [x] 1.1 从 `data/media-dims.json` 取宽度 >1600 的 975 条，抽样 20 张生成 `.w960/.w1600` 并记录命名、体积、jsDelivr 响应 — 证据：`reports/1.x-evidence.md` 抽样表（源字节与产物字节均为实测），产物在 gitignored 的 `.cache/sample-variants/`（40 个）
- [x] 1.2 按实测 bpp 与逐张像素公式外推，给出三方案对比 — 证据：两档 WebP 104.6 MiB（中位 82.6、源字节归一上限 138.6）、仅 1600 档 67.6 MiB、AVIF 两档 64.4 MiB；占 images 仓 +8.4%
- [x] 1.3 把实测数字写回本 change 的 `design.md`，替换估算口径 — 证据：design「派生图规格与体积实测」一节已改为实测值，并标注抽样偏乐观与 1.326 归一系数
- [x] 1.4 核对 images 仓现有 8869 条目里无同名 `<name>.w960.webp` / `.w1600.webp` 冲突 — 证据：报告 1.4 节，全树无同名派生文件；另记 images 仓最大文件 10.35 MiB

## 2. 变体生成脚本

- [x] 2.1 新增 `scripts/build-cdn-variants.js`（输入 `data/media-dims.json`，复用 `plannedVariantWidths`，默认 dry-run）— 证据：`feat/responsive-img-b-generator` `dbfc8a4b`；dry-run 报 2,482 个档位文件 / 1,479 张候选图
- [x] 2.2 产物命名固定为 `<原路径去扩展名>.w960.webp` / `.w1600.webp`（复用 `variantRelPath`）— 证据：同 commit，生成器直接调用该函数，未新增命名规则
- [x] 2.3 逐档记录产物字节并汇总进报告，单档 >2 MB 单独标出 — 证据：`reports/2.x-generator.md` 第 2.1 节含分布与 20 条样例字节（30 个文件合计 1.46 MB）
- [x] 2.4 输出 `data/media-variants.json`：`仓库路径 -> [已发布档位]` — 证据：20 条真实条目 / 30 个档位文件（1.46 MB），schema 与 Unit C 的 `readVariantManifest` 一致
- [x] 2.5 提供 `--check`：比对清单与实际文件，漂移时 exit 1 — 证据：`--check --out .cache/cdn-variants` 退出码 0，输出「✓ 清单与产物一致：20 条 / 30 个文件」
- [x] 2.6 给生成器写单元测试（新文件）— 证据：`tests/cdn-variants.test.js` 9 例，被 `tests/run.js` 自动发现，全套 268/268 通过

## 3. 发布到 images 仓的流水线

- [x] 3.1 确定发布方式（手工 `git add/commit/push`，脚本只生成与回写清单） — 证据：报告 3.1 节的方案比较与建议
- [x] 3.2 在 `gongshangzheng/images` 建立分支与目录约定，确认派生图与原图同路径规则、不触发 `guard-nightly-image-writeback` 的拦截 — 证据：完整 clone HEAD `7a15ac2`（8,356 tracked）；`git ls-files | grep '\.w(960|1600)\.webp$'` 无输出（无同名冲突）；仓库无 `.gitignore`，派生图会被正常跟踪；报告 `reports/3.x-publish.md`
- [ ] 3.3 一次提交里同时推派生图与 `data/media-variants.json` — **停在体积门禁**：已在 clone 落盘 1,950 文件 / 132,001,714 B（125.89 MiB），未 `git add`、未 commit、未 push；等用户重定体积口径
- [x] 3.6 发布前把清单对齐到实际发布集合 — 证据：当前 `data/media-variants.json` 声明 985 条 / 1,960 档，其中 10 档是 Unit B 的旧样例、从未生成，发布前必须剔除，否则 `--check --remote` 会报缺失（报告第 6 节）
- [ ] 3.4 试点一个目录（如 `media/images/agent-tutorial/`），验证 jsDelivr 对 `.w960.webp` 路径的响应与缓存头
- [ ] 3.5 全量发布，记录 images 仓提交 sha 与体积变化

## 4. srcset 候选改指 CDN

- [x] 4.1 `lib/media-images.js` 新增档位清单读取（`readVariantManifest`，与 `readDimsManifest` 并列）— 证据：`feat/responsive-img-c-srcset` `028809b5`，`VARIANT_MANIFEST_REL`/`readVariantManifest`/`loadVariantManifest` 已落地，见 `reports/4.x-srcset.md`
- [x] 4.2 `enhanceImgTags` 的候选在清单命中时改为 CDN 绝对 URL，ref 与 `src` 相同 — 证据：`variantUrl()` 继承 `src` 的 host/ref，`tests/media-srcset.test.js` 5 例全过
- [x] 4.3 退役无条件 `publicDir` 检查，改为「清单优先、未覆盖路径才看站点侧」— 证据：同 commit，JSDoc 已写明两类来源的优先级
- [x] 4.4 `lib/generators/articles.js` 两处调用相应调整 — 证据：签名与过渡期能力保留，只更新注释
- [x] 4.5 保留原图上界候选与 `sizes` 常量 — 证据：`IMG_SIZES` 无改动，原图仍作 `Math.max(width,height)w` 候选
- [x] 4.6 抽查 `agent-tutorial.html`、`a-survey-of-mamba.html`、`kv-cache-fundamentals.html` 的 srcset 候选，逐个 `curl -sIL` 验证可达（jsDelivr 对本仓返 301 → raw，必须跟随跳转，只看 `-I` 会误判）— **部分完成**：三个页面的候选已确认为 `https://cdn.jsdelivr.net/gh/gongshangzheng/images@main/<path>.wNNN.webp`，host 与 ref 与 `src` 逐字相同（合流验证 `reports/D-integration.md`）；可达性验证仍需派生图发布后才能做
- [x] 4.7 合流验证 B×C：清单 → CDN 候选 → 门禁计数端到端成立 — 证据：`feat/responsive-img-d-integration` `62077e44`，`largeWithoutSrcset` 1000 → 990，差额 −10 正好是清单里 10 条 `width>1600` 的条目，违规中引用清单路径的为 0；`tests/run.js` 273/272
- [x] 4.8 把 `data/media-variants.json` 并入 `buildGlobalsFingerprint()`（Unit D 报的 R1）— 证据：`feat/responsive-img-f-fingerprint` `1631bfcd`：指纹逻辑搬到 `lib/build-fingerprint.js`，`variantManifestHash` 接在 5 项之后；改清单 → `819 built`，`public/agent-tutorial.html` 的 `<img>` 出现三条 CDN 候选；还原后 `819 built` 再 `0 built`；6 条新测试全过，全套 278/279（仅剩下 perf 门禁）
- [ ] 4.9 把 `data/media-dims.json` 也纳入指纹（Unit F 顺带发现：该清单同样存在「改清单不重建」）— 未派工，优先级低于发布

## 5. CI 恢复绿

- [x] 5.1 确认 `.github/workflows/deploy.yml` 的 `Build → Test` 顺序不变，且构建不需要网络 — 证据：顺序未变；死代理（`HTTP_PROXY=http://127.0.0.1:1`）下 `node build.js` exit 0
- [ ] 5.2 在 Test 步骤前加一条 `node scripts/build-cdn-variants.js --check`（或并入 `npm test` 的既有脚本），漂移即失败
- [ ] 5.3 本地跑 `node build.js` 与 `node tests/run.js`，要求 `perf: 门禁无错误项` 通过、`perf: 每个 <img> 都有 width/height` 仍通过
- [ ] 5.4 确认 `>1600px` 缺多档 srcset 的数量从 1000 降到 0，并在 PR/提交说明里附上 `node scripts/check-perf-budget.js --check` 的输出

## 6. 验收口径

- [ ] 6.1 `public/` 中所有自有 CDN 且宽度 >1600 的 `<img>` 至少含两个 srcset 候选
- [ ] 6.2 所有 srcset 候选 URL 可达（200，或 301 → raw 后 200，用 `curl -sIL` 判定），且与 `src` 同一 ref
- [x] 6.3 `gh-pages`（`public/`）里的派生图字节数不因本 change 增加 — 证据：`public/media` 215,399,827 B / 155 文件前后一致
- [x] 6.4 `node build.js` 在断网状态下 exit 0，产物与联网时一致 — 证据：死代理下 exit 0
- [x] 6.5 文章正文（`src/pages/**`）零改动：`git diff --stat` 不包含 `src/pages/` — 证据：diff 为空
- [x] 6.6 `tests/` 与 `scripts/check-perf-budget.js` 的既有断言零改动 — 证据：`tests/run.js`、`tests/perf-budget.test.js`、`scripts/check-perf-budget.js` 零 diff；全套 263/264，仅剩下依赖清单的 perf 门禁项
