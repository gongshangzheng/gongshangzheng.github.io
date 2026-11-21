## Why

用户指出现有行列式笔记顺序杂乱，正文又多次嵌入只列主题的课件页。用户在共写中明确要求先讲几何意义，同时把独立完成三阶计算作为同等重要的目标。

## What Changes

### 文章清单

| slug | 标题（含系列编号） | 类型 | 目标位置 | 产出物 |
|---|---|---|---|---|
| `determinant-linear-algebra` | 行列式——线性代数第二章 | 既有课程笔记重整 | `categories/数学/线性代数`；保留 `sub_id: 20`；Hub `linear-algebra-hub` | `src/pages/determinant-linear-algebra.html` |

- **更新**：从面积倍率和定向开场；随后用同一个三阶例子对照余子式展开与消元；再用相交、重合、平行说明方程组的解，把伴随矩阵、主子式和一般定义放在选读部分。
- **配图与课件**：采用审阅通过的几何图、余子式图和经确认后的方程组三联图；保留现有 Three.js 演示。去掉不支撑当前论述的整页嵌入，改用已逐页核对的轻量出处。
- **草稿与导航**：以现有共写草稿为写作依据；维持 slug、文章标题、章节编号、Hub 与前后章链接。`scripts/check-sub-id.py --category 线性代数 --suggest` 给出新篇建议编号 90，本次原位更新，不重新分配。

## Capabilities

### New Capabilities

- `determinant-course-note`：规定本篇课程笔记的阅读顺序、可复算例题、配图和课件引用的交付要求。

### Modified Capabilities

无。不更改 Three.js 试点、媒体构建或站点组件的通用契约。

## Impact

- `src/pages/determinant-linear-algebra.html` 更新一篇；`media/images/determinant-linear-algebra/` 增加审阅通过的静态图版本。
- `drafts/determinant-linear-algebra.org` 和 `drafts/assets/determinant-linear-algebra/review/` 继续保留来源与审图记录；不需要另建 raw 草稿。
- 用站点测试、`node build.js`、性能门禁与亮暗主题视觉复查验收。不涉及修改依赖、构建器、全站样式或其他章节的数学内容。
