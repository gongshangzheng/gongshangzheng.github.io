# s1 写作探针交付报告

## `git status --short`

```text
?? reports/ablation-2026-12-08/
?? src/pages/probe-s1.md
```

报告和页面均位于未跟踪的 `reports/ablation-2026-12-08/` 目录中，因此 status 按目录聚合显示两个交付文件。

## 验证结果

- `node build.js`：退出码 **0**；末行摘要：`✅ Build complete!`（此前摘要：`✓ rss: 25 built, 0 reused, 25 total`）。
- `node tests/run.js`：退出码 **1**；末行摘要：`FAIL — 4 test(s) failed`，结果为 **314 total, 310 passed, 4 failed**。失败项来自已有构建产物扫描测试：两项自有 CDN srcset 图片数量低于扫描阈值，一项清单声明档位图片数量低于阈值，及一项产物图片尺寸预算检查。依任务要求未修改测试，也未保留测试运行对 `data/article-slugs.json` 与 `docs/TESTRESULTS.md` 的副作用。

## 文件范围

仅交付 `src/pages/probe-s1.md`、本报告及 `reports/ablation-2026-12-08/s1/page.md`。页面正文副本含完整 frontmatter。未改动 `data/` 清单或测试文件。
