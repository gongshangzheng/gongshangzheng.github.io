---
name: site-dev
description: |
  静态博客构建与站点开发。修改 build.js、lib/、src/templates/、assets/ 或 scripts/ 前读取；
  覆盖测试门禁、构建验证、lint-html 与部署排障。
  触发词：build.js、构建、shortcode、模板、lib/、site build、构建错误、测试。
---

# Site Development

## Commands

```bash
node lib/lint-html.js src/pages/<slug>.html   # 源文件语法/frontmatter/shortcode 检查
node tests/run.js                             # 全部测试（自动发现 tests/*.test.js）
node build.js                                 # 构建（先跑测试；FORCE_BUILD=1 可跳过）
npm run perf:check                            # 构建产物体积预算
npm run serve                                 # 本地预览 :4000
```

## Rules

- Change behavior and its test together; `node build.js` already gates on `node tests/run.js`. New tests go in `tests/<name>.test.js` exporting `{ tests, name }`.
- Delete temporary/debug scripts before finishing; check `git status --short` and `git diff --stat` for unrelated changes (`.cache/`, `public/`, media churn) and revert them.
- One-off migrations or cleanups never go into `build.js`; use a temporary command and delete it. Keep only logic every build needs.
- Never commit `public/`; CI builds and deploys it.

## Where the logic lives

- `build.js` is the pipeline entry; `lib/generators/*` build pages; `lib/replace.js` owns `processBody`/`processShortcodes`; `lib/lint-html.js` owns source validation; `lib/media-images.js` owns image dimensions/srcset; `config.json` owns `shortcode_deps`.
- Global fingerprint inputs and caching live in `lib/build-fingerprint.js` and `lib/build-cache.js`; tests pin their contracts. Read the relevant `lib/` module and its test instead of relying on memorized details.

## Deployment rerun pitfall

Failed deploy reruns must not use `gh run rerun --failed`: it uploads a second `github-pages` artifact and `deploy-pages` refuses duplicates. Delete the run's artifacts first, then `gh run rerun <run-id>`.
