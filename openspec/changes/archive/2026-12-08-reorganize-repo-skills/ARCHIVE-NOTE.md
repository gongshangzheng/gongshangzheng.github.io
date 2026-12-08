# 归档说明（2026-12-08）

任务清单全部完成（见 tasks.md），工作已落地在仓库里。

**spec delta 未同步到主 specs**。原因：`openspec archive` 拒绝跨格式同步——本仓的主
specs 目录里 `build-pipeline-reliability`、`client-runtime-correctness` 等仍是
`spec.org`，而本 change 的 delta 是 `spec.md`，CLI 直接中止。实测比对：主 spec
`skill-path-hygiene` 未包含本 change 的 requirement；`page-lint-stats`、
`digital-human-survey-landscape` 在主 specs 里根本不存在。

因此这些 requirement 只保留在本归档目录的 `specs/` 下。若将来要让它们进入主
specs，需要先把主 specs 统一到同一格式，再手工合并。
