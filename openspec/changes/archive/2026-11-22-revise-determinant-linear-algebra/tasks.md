## 1. 计划与素材

- [x] 1.1 核对 `drafts/determinant-linear-algebra.org`、`drafts/assets/determinant-linear-algebra/review/`、现有演示页和 `design.md` 所列课件页；将草稿小节、图源文件、实际 PDF 页及支持的说法登记在 `evidence.md`，不把目录页当出处。
- [x] 1.2 对照 `src/pages/determinant-linear-algebra.html` 与 `linear-algebra-hub.html`，运行 `~/.venv/bin/python scripts/check-sub-id.py --category 线性代数`；证据确认原位更新的 slug、alias、`sub_id: 20` 及前后章导航不需要重分配。
- [x] 1.3 **审批门禁**：取得用户对 `design.md`「文章内容大纲」及 [方程组三联图](../../../../drafts/assets/determinant-linear-algebra/review/equation-intersections-preview.png) 的明确确认，将批准的范围及图版本记入 `evidence.md`；未确认不得进入第 2 组。
- [x] 1.4 在改动正文前构建当前基线，对 `/determinant-linear-algebra.html` 运行 Impeccable 的亮暗主题检查，并将视口和原有发现记入 `evidence.md`，供 4.3 对照。

## 2. 逐篇写作

- [x] 2.1 从审阅通过的三张图导出 `media/images/determinant-linear-algebra/{area-and-orientation,cofactor-expansion,equation-intersections}.webp`，保留草稿 SVG；证据为三个可打开的成品与同名批准预览的一致性检查。
- [x] 2.2 依据已批准大纲及共写稿逐节重整 `src/pages/determinant-linear-algebra.html`；检查原标题、slug、`sub_id: 20`、数学排版选项和 Three.js 点击加载标记仍在，三张图各自位于对应解释之后，后续定义保留为选读。

## 3. 统一 Review

- [x] 3.1 对 `src/pages/determinant-linear-algebra.html` 核对数学与来源；在 `evidence.md` 记录两套三阶计算、三组方程、伴随矩阵和半正定反例的验算，以及正文实际引用的 PDF 页，不留错误或无法追溯的公式出处。
- [x] 3.2 对照 `design.md` 和 `drafts/determinant-linear-algebra.org` 核查 `src/pages/determinant-linear-algebra.html` 的教学完整性；逐节记录要点、图与经过说明的省略项，读者无需打开课件即可复算。
- [x] 3.3 对 `src/pages/determinant-linear-algebra.html` 运行 `node lib/lint-html.js` 并修复新问题；证据确认标题和图片结构、替代文本、引用标记以及章节导航符合仓库规范，不再嵌整页 PDF。

## 4. 发布与构建

- [x] 4.1 运行 `node tests/run.js`，将通过数和失败数记入 `evidence.md`；必须无失败。
- [x] 4.2 运行 `node build.js` 与 `npm run perf:check`，在 `evidence.md` 记录构建结果，并核对 `public/` 中原文章路径、三个 WebP、Three.js 演示和引用的本地 PDF 均可访问。
- [x] 4.3 用本地预览复查 `/determinant-linear-algebra.html`，在 `evidence.md` 保存与 1.4 同口径的亮暗主题 Impeccable 对照和 390 px 窄屏检查；无新增视觉问题，数学和配图不溢出，图可放大，Three.js 仍须点击才加载。

## 5. Hub 与交叉回链

- [x] 5.1 从 `linear-algebra-hub.html`、`matrix-operations.html` 和 `analytic-geometry.html` 核对现有入链，并从原文核对章节返回链接与正文交叉引用；把可用路径记入 `evidence.md`，无需全站重写。

## 6. 草稿状态回填

- [x] 6.1 按 `blog-drafts` 流程在 `drafts/determinant-linear-algebra.org` 回填真实状态；核对原始解释与审图记录保留，未获发布授权或未发布时不标 `published`。
