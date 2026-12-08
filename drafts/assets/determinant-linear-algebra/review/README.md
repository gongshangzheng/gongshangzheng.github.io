# 行列式配图候选

## 保向、反向与压扁

- 源文件：[`area-and-orientation.svg`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/area-and-orientation.svg)，原生矢量几何与可编辑文字。
- 渲染预览：[`area-and-orientation-preview.png`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/area-and-orientation-preview.png)，用 `rsvg-convert` 2.61.3、300 dpi 导出，2162 × 811 px。
- 前两格使用同一轮廓，改用列顺序的颜色和转向箭头区分；最后一格画出两个共线向量及整个像线段的终点 `(6,3)`。三格坐标比例一致。不把原单位正方形放进同一坐标框，避免与变换后的图形重叠。
- 验算列向量端点及行列式 `+3`、`−3`、`0`，并在 880 px 预览检查了箭头、标签和边界。横排压缩到 390 px 时小字偏小；正式入文时应提供窄屏纵排，或提供可放大的原图链接并检查实际可读性。
- 状态：用户已确认开篇图；本地修订版已采用，尚未发布。

## 按首行展开：删行、删列与位置符号

- 源文件：[`cofactor-expansion.svg`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/cofactor-expansion.svg)，原生矢量几何与可编辑文字。
- 渲染预览：[`cofactor-expansion-preview.png`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/cofactor-expansion-preview.png)，用 `rsvg-convert` 2.61.3、300 dpi 导出，2162 × 882 px。
- 两格沿用草稿的同一三阶矩阵。虚线框表示删去的行和列，实线方框点出参与展开的元素；保留元素按原顺序放入右侧小矩阵。位置符号只出现在展开项中，不混入余子式。第三项为零，在图下统一交代。
- 已核对两个保留矩阵、余子式、位置符号和总和，并检查 760 px 渲染中的上下标、标签、框线和箭头。
- 状态：用户已确认余子式图；本地修订版已采用，尚未发布。

## 方程组的解：相交、重合与平行

- 源文件：[`equation-intersections.svg`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/equation-intersections.svg)；渲染预览：[`equation-intersections-preview.png`](https://cdn.jsdelivr.net/gh/gongshangzheng/assets@main/drafts/assets/determinant-linear-algebra/review/equation-intersections-preview.png)，`rsvg-convert` 2.61.3、300 dpi，2162 × 865 px。
- 固定第一式，三格共用坐标网格；第二格只画一条直线，并标明两个方程重合。第三格把第一式也写成 `4x + 2y = 10`，方便与 `4x + 2y = 9` 对照，且未人为拉开两线。
- 已精确核对各线段端点和交点 `(2,1)`，并检查 900 px 渲染中的标注、引线和边界。手机宽度下仍建议纵排或提供可放大的原图链接，并验证实际字号。
- 状态：用户已确认方程组三联图；本地修订版已采用，尚未发布。
