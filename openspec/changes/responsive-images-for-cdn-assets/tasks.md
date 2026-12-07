# Tasks

> 本 change 只做规划，尚未实施。所有条目保持未勾选状态。

## 0. 前置条件（先于一切实施）

- [ ] 0.1 确认窗口未关闭：`git ls-tree -d --name-only HEAD media/` 仍能看到 `media/`，且 `.github/workflows/deploy.yml` 的 Cache image derivatives 步骤 key 仍为 `media-derivatives-${{ hashFiles('media/**/*.webp', 'media/**/*.png', 'media/**/*.jpg', 'media/**/*.svg') }}`（派生缓存可命中）。若 `media/` 已被 4.x 历史重写删除，本判据失效，先按 `migrate-images-to-jsdelivr/design.md` 的排序约束从 images 仓远端重构变体，再进入第 1 组

## 1. 证据与预算

- [ ] 1.1 从 `data/media-dims.json` 取宽度 >1600 的 1000 条，抽样 20 张在 `gongshangzheng/images` 手工生成 `.w960/.w1600`，记录命名、体积、jsDelivr 200 响应
- [ ] 1.2 按抽样均值估算全量两档的增量体积，与 images 仓现状对比，给出「两档 / 仅 1600 / 转 AVIF」的取舍结论
- [ ] 1.3 把 1.1、1.2 的实测数字写回本 change 的 `design.md`，替换估算口径
- [ ] 1.4 确认 `>20MB` 源图清单（迁移文档记录 21.1MB 的 `lip-sync-safari.m4v` 等），标记为不生成候选

## 2. 变体生成脚本

- [ ] 2.1 新增 `scripts/build-cdn-variants.js`，以 `data/media-dims.json` 为输入，按 `plannedVariantWidths` 规则决定档位，默认 dry-run
- [ ] 2.2 产物命名沿用 `lib/media-images.js` 的 `variantRelPath`（`<path>.w960.webp`），保证与现有 32 张图规则一致
- [ ] 2.3 生成前做体积检查，超过 jsDelivr 20MB 上限的档位跳过并记入清单的 `skipped` 字段
- [ ] 2.4 输出 `data/media-variants.json`：`仓库路径 -> [已发布档位]`，同时记录源图尺寸用于漂移检测
- [ ] 2.5 提供 `--check`：比对清单与 images 仓实际文件，漂移时 exit 1
- [ ] 2.6 给 `scripts/build-cdn-variants.js` 写单元测试（放 `tests/`，新文件，不改现有测试）

## 3. 发布到 images 仓的流水线

- [ ] 3.1 确定发布方式：手工 `git -C <images 仓> add/commit/push`，还是脚本内嵌推送；先按手工执行，脚本只负责生成与清单回写
- [ ] 3.2 在 `gongshangzheng/images` 建立分支与目录约定，确认派生图与原图同路径规则、不触发 `guard-nightly-image-writeback` 的拦截
- [ ] 3.3 一次提交里同时推派生图与 `data/media-variants.json`，保证 HTML 引用的候选在发布时已存在
- [ ] 3.4 试点一个目录（如 `media/images/agent-tutorial/`），验证 jsDelivr 对 `.w960.webp` 路径的响应与缓存头
- [ ] 3.5 全量发布，记录 images 仓提交 sha 与体积变化

## 4. srcset 候选改指 CDN

- [ ] 4.1 `lib/media-images.js` 新增档位清单读取（`readVariantManifest` 之类），与 `readDimsManifest` 并列
- [ ] 4.2 `enhanceImgTags` 的候选从 `variantRelPath(repoPath, w)` 改为 CDN 绝对 URL，ref 与 `src` 相同（当前 `@main`）
- [ ] 4.3 退役 `publicDir` 存在性检查，改成「清单里有的档位才声明」，更新函数注释与 JSDoc
- [ ] 4.4 `lib/generators/articles.js` 两处 `enhanceImgTags` 调用相应调整（`publicDir` 参数的去留）
- [ ] 4.5 保留「原图作为上界候选」的行为，`sizes` 常量不动
- [ ] 4.6 抽查 `agent-tutorial.html`、`a-survey-of-mamba.html`、`kv-cache-fundamentals.html` 的 srcset 候选，逐个 `curl -I` 验证 200

## 5. CI 恢复绿

- [ ] 5.1 确认 `.github/workflows/deploy.yml` 的 `Build → Test` 顺序不变，且构建不需要网络
- [ ] 5.2 在 Test 步骤前加一条 `node scripts/build-cdn-variants.js --check`（或并入 `npm test` 的既有脚本），漂移即失败
- [ ] 5.3 本地跑 `node build.js` 与 `node tests/run.js`，要求 `perf: 门禁无错误项` 通过、`perf: 每个 <img> 都有 width/height` 仍通过
- [ ] 5.4 确认 `>1600px` 缺多档 srcset 的数量从 1000 降到 0，并在 PR/提交说明里附上 `node scripts/check-perf-budget.js --check` 的输出

## 6. 验收口径

- [ ] 6.1 `public/` 中所有自有 CDN 且宽度 >1600 的 `<img>` 至少含两个 srcset 候选
- [ ] 6.2 所有 srcset 候选 URL 返回 200，且与 `src` 同一 ref
- [ ] 6.3 `gh-pages`（`public/`）里的派生图字节数不因本 change 增加
- [ ] 6.4 `node build.js` 在断网状态下 exit 0，产物与联网时一致
- [ ] 6.5 文章正文（`src/pages/**`）零改动：`git diff --stat` 不包含 `src/pages/`
- [ ] 6.6 `tests/` 与 `scripts/check-perf-budget.js` 的既有断言零改动
