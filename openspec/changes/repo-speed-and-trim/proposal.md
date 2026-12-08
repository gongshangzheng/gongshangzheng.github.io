# 部署提速与死代码清理

## Why

一次 Pages 部署耗时 1m46s ~ 3m，而构建本身只要 9–20 秒。时间花在两处与内容无关的地方：装依赖，以及为 975 张派生图逐个发 jsDelivr HEAD（约 260 秒）。这两个代价对每次 push 都全额支付，包括只改了一篇文章错别字的 push。

同时仓库里 664 处 PDF 嵌入曾靠 Actions 缓存里的 `public/media` 侥幸可用——缓存把「仓里没有这些文件」这个事实遮住了。提速的过程顺手把这个假象拆掉。

关于「删掉一半代码」：实测不支持这个前提。70 个 JS 文件、14,476 行，按 require/import 建图后**没有死模块**（唯一无人 import 的 `lib/lint-html.js` 是 `npm run lint` 的入口）；41 个「无人引用的导出」多数只是同文件内部使用。可删的底料在别处：一次性迁移脚本、疑似死 CSS 类、多余导出。

## What Changes

- `scripts/build-cdn-variants.js` 新增 `--only-changed <ref>`：按 `git diff <ref>..HEAD` 过滤清单键，无改动时 0.3 秒退出；清单或尺寸清单自身改动时自动退回全量，因为「改了清单却没发派生图」正是要抓的漂移。
- `deploy.yml`：`npm ci --prefer-offline --no-audit --no-fund`；CDN 校验改为只跑改动；Actions 缓存去掉 `public/media`（改缓尺寸/变体计算结果，key 从 `media/**` 改为两份清单）。
- 死代码核实报告（只盘点不删）：模块图无死模块、一次性脚本清单、疑似死 CSS 类清单。

## Capabilities

### New Capabilities

None。这是构建与 CI 的耗时优化，不改变对外能力。

## Impact

- 部署总时长：**1m46s ~ 3m → 42s**（实测 run `48009376206`）。其中 CDN 校验从约 260s 降到 0s（本次无图改动），装依赖 1s，构建 9s，测试 4s。
- 风险点：`--only-changed` 只校验改动图，若有人在 `assets` 仓回滚了旧文件而本仓没有对应提交，这一步不会红。这类漂移由全量校验（首次 push / 手动触发 / 清单改动）兜住，不是完全无缝。
- 删除动作尚未执行：等 CSS 与一次性脚本的核实报告确认后分批删，每批都要 `node build.js` + `node tests/run.js` 全绿。
