## Why

行列式笔记已经解释了三维线性变换如何改变体积，但文字不能让读者从不同角度检查同一物体的变形。用一篇现有文章试点 Three.js，验证三维交互能否补充讲解，同时不增加普通文章的加载成本。

## What Changes

- 在行列式笔记的「几何意义」处嵌入演示。读者可比较单位立方体变换前后的形状，并拖动视角观察；不重写原文或新增文章。
- 先显示带文字说明的静态图，读者点击「打开 3D 演示」后才请求三维演示及其依赖。无法运行时仍可看静态图。
- 固定并自托管一份 Three.js；将相机、拖动和画布尺寸逻辑留在独立演示内。保留现有 JSXGraph、全站模板和共享脚本，不迁移已有图表。

## Capabilities

### New Capabilities

- `interactive-3d-demo`：在静态文章内按点击加载一个三维演示，保留无需 JavaScript 或 WebGL 的读图途径。

### Modified Capabilities

无。既有 `site-performance`、`site-visual-quality` 和 `figure-presentation` 要求仍适用。

## Impact

影响范围限于 `src/pages/determinant-linear-algebra.html` 的一处组件、对应配图、`assets/` 下的演示及依赖，以及 `config.json` 中只匹配该组件的加载声明。沿用现有静态资产发布路径，不增加 npm 安装依赖，不修改构建器或 GitHub Pages 工作流。
