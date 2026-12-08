# agent 面向文本的可执行化审计

## Why

仓库里面向 agent 的文本共 126 个文件、545KB（`.agents/skills/` 172KB 实测 wc 计 740KB 含代码与模板；纯文档见 `reports/inventory-2026-12-08.md`）。它们与代码、测试、CI 并行维护，已经出现过三类事故：

1. **文本说的事代码已经做了**：`site-dev/SKILL.md` 曾描述 `build.js` 的 23 步流程，其中两步（`convertMediaImagesToWebP`、`copyDir(media)`）在媒体外置后已空转。
2. **文本说的事代码没做**：媒体落点一直写着 `media/images/<slug>/`，而本仓从 2026-12-07 起就没有 `media/`，按文本操作会把媒体写回本仓并被 nightly 提交。
3. **文本与文本互相矛盾**：`images` 仓名与「媒体资产」定位并存，同一件事在三份 skill 里三种说法。

这三类都能用「把可执行的部分搬进代码」根治，剩下真正需要判断的部分才值得占用上下文窗口。

## What Changes

- 编目：给出每个文件、字节数、被引用次数（文内 / 代码内），并标注可机械化的候选规则。见 `reports/inventory-2026-12-08.md`。
- 第一批可执行化已落地：`tests/repo-invariants.test.js` 把三条常年靠口头约定的规则变成断言——相对 `media/` 引用为 0、媒体仓旧名 `images` 不回流、Mac 绝对路径只减不增（两份债单 `data/known-relative-media-refs.txt`、`data/known-mac-paths.txt`，按 ratchet 只许缩小）。当前欠账 0 / 0 / 17 个页面。
- 第二批候选（待逐条落地）：frontmatter 必填字段与取值域、`sub_id` 同级唯一、aliases 与分类注册表一致、slug 唯一性、图片必须有 width/height、`srcset` 档位必须来自清单、CDN URL 必须指向 `assets` 仓且路径存在。
- 消融实验：按预注册规则决定剩余文本的去留（规则见 `design.md`，结论回填 `reports/ablation-*.md`）。

## Capabilities

### New Capabilities

None。这是文档与校验的治理，不改变对外能力契约。

## Impact

- 已有测试从 287 增至 291（新增 4 条仓库不变量）。
- 文本删改会直接降低每个会话的上下文成本，但**不可机械化的判断部分必须保留**：写作风格、配图优先级、OpenSpec 审批流程的取舍属于此类。
- 消融实验需要在**互相隔离的干净会话**里跑，当前 harness 无子 agent 派发能力（见 `design.md` 的可执行性一节），该阶段标记为 WAITING。
