# 归档说明（2026-12-08）

## 结论文本

- **35 个叶子 raw DONE、7 个父任务未关闭、0 条验收证据**：本 change 的叶子在证据门禁
  上线之前就勾完了，因此 `openspec task ready` 报 36 条 missing_evidence。归档时用
  `--no-validate`，本文替代逐叶子证据，只记录本轮真实核对过的事实。

## 本轮实际核对（可复现）

| 事项 | 实测 |
|---|---|
| 变体生成脚本 | `scripts/build-cdn-variants.js`，26 KB，带 `--check`、`--remote`、`--only-changed` |
| 档位清单 | `data/media-variants.json` 975 个键，**每个键只有一个档位 1600** |
| 派生图已发布 | `~/code/assets` 里 `.w1600.webp` **975 个**，`.w960.webp` **0 个** |
| srcset 候选改指 CDN | `lib/media-images.js` 的 `OWN_CDN_RE` 匹配 `cdn.jsdelivr.net/gh/gongshangzheng/assets@<ref>/` |
| 性能门禁 | `node tests/run.js` 314/314；`perf: 门禁无错误项` 与「清单声明档位必须落到 srcset」两条断言均绿 |
| 构建 | `node build.js` 退出码 0 |

## 与提案的偏差（必须记下）

提案写的是「生成 `.w960` 与 `.w1600` 两档」。实际只生成了 **1600 一档**，959 窄档从未
发布，因此提案里「>1600px 的大图拿不到多档 srcset」这一条只解决了一半：现在这些图
有 srcset，但只有单档，等于把所有设备都指向同一张 1600 宽派生图。

性能门禁之所以是绿的，是因为门禁断言的是「清单声明了档位就必须出现在 srcset 里」，
而不是「必须有两档」。**这是口径决定的通过，不是目标达成。**

## 没有做的事

- 未追补 36 条叶子级证据；
- 未生成 `.w960` 档（若要补，需在 `scripts/build-cdn-variants.js` 调整档位规划，
  再重跑并重新提交清单与派生图）。
