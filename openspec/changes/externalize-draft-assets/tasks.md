# Tasks

> 本 change 只做规划，尚未实施。所有条目保持未勾选状态，不删除任何文件、不执行任何历史重写。
>
> 不在前置条件里的一项：`media/videos/digital-human-demo-gallery/lip-sync-safari.m4v`（21.1 MB）。它在 `src/pages` 零引用，jsDelivr 不代理也不影响线上，删 `media/` 后只是躺在 images 仓里。真要上线这段视频时再单独走 GitHub Release 资产。

## 0. 前置条件（依次满足才可进入第 4 组）

- [ ] 0.1 `responsive-images-for-cdn-assets` 已落地，且 `node scripts/check-perf-budget.js --check` 显示 `>1600px` 缺多档 srcset 为 0；否则删 `media/` 会让 CI 从绿转红、线上同时丢掉 srcset
- [ ] 0.2 用户书面批准 4.x 历史重写（人工闸门），且重写前的独立 mirror 备份已完成并验证可恢复
- [ ] 0.3 205.9 MB 唯一素材的私有落点已确定并经用户批准（私有仓 / LFS / 外盘）；未批准则本 change 收窄为「1a/1b + 26.1 MB 删除」，`drafts/assets` 原样保留，收尾记录里写明体积仍为 232.0 MB

## 1. 账目与判重

- [ ] 1.1 复算体积账并留存输出：HEAD 树 1461.7 MB、`media/` 1181.2 MB（直写 1052.3 + 带引号路径 129.0）、`drafts/` 243.8 MB、`drafts/assets` 232.0 MB、历史 `media/` 2511.0 MB、历史独有 587.8 MB / 1664 条（其中 `src/` 447.0 MB）
- [ ] 1.2 生成 sha1 判重清单：预期 146 个文件 / 26.1 MB，逐条给出「草稿路径 → `media/` 落点」，供人工核对
- [ ] 1.3 在 `drafts/*.org` 的 82 处 `[[file:assets/...]]` 里，标出指向重复项、需要改写的条目
- [ ] 1.4 输出 450 个 / 205.9 MB 唯一素材清单（596 − 146），作为 3.x 的搬运范围

## 2. 26.1 MB 重复项（重写后执行，现在不做）

- [ ] 2.1 重写前把这 146 个文件移出工作区到 `.cache/draft-assets-dupes/`，不提交，保留到重写验收通过
- [ ] 2.2 4.x 重写完成后删除对应路径，`git ls-tree -r HEAD drafts/assets | wc -l` 核对减少量
- [ ] 2.3 把 1.3 标出的草稿引用改写为自有 CDN 绝对 URL（路径沿用 `media/` 里的原路径）
- [ ] 2.4 抽查 3 个草稿（至少含 `video-diffusion-architectures`、`styletalkpp-2024`）的 org 预览，确认图片仍能显示

## 3. 205.9 MB 唯一素材（阻塞，需用户批准）

- [ ] 3.1 待决：私有仓 / LFS / 外盘——记录用户的选择、理由与费用影响
- [ ] 3.2 落地私有存储，并把 `drafts/assets` 引用改到克隆或挂载后的路径
- [ ] 3.3 确认至少一份异地备份，记录备份位置与恢复步骤
- [ ] 3.4 未获批准时：跳过 3.1–3.3，`drafts/assets` 保持现状，仅在收尾记录里写明「205.9 MB 仍留在仓内」

## 4. 与 4.x 合流（一次重写，禁止拆成多次）

- [ ] 4.1 生成单次 filter-repo 的路径清单：`media/` 全量 + 历史死路径（`src/` 447.0 MB、其余 8.1 MB）+ `drafts/assets`（仅在 3.x 完成后加入）
- [ ] 4.2 在 mirror 副本上 dry-run，核对移除量：不含 drafts 为 2966.1 MB，含 drafts 为 3207.2 MB（`media/` 的 2511.0 MB 已含其历史独有 133.7 MB，不可重复计）
- [ ] 4.3 人工闸门确认后执行；重写后核对 HEAD 树 280.5 MB（不含 drafts）/ 48.5 MB（含 drafts），diskUsage 估算 ≈ 387 MB / ≈ 169 MB
- [ ] 4.4 确认 CI 的 `Cache image derivatives` key 变化后重新构建，`perf: 门禁无错误项` 仍通过；通知各机器重新 clone

## 5. 验收

- [ ] 5.1 线上零变化：重写前后 `public/` 逐文件比对（忽略构建时间戳字段）
- [ ] 5.2 草稿预览两态记录：在线（CDN 引用）可用；离线时缺哪些图，是否可接受
- [ ] 5.3 `git count-objects -vH` 与 GitHub `diskUsage` 与本文档估算对齐，偏差超过 10% 时写明原因
- [ ] 5.4 收尾记录：实际移除量、实际体积、与排序表估算的逐项偏差
