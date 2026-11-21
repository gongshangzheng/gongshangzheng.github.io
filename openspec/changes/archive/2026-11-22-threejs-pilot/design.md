## Context

`src/pages/determinant-linear-algebra.html` 的 Part 1 已解释 `|det(A)|` 是体积倍率。试点只在这段文字的符号列表后放入一个组件，不改原文、目录或元数据，因此不需要另立文章大纲。现有 `build.js` 把根目录 `assets/` 复制到 `public/assets/`；`lib/generators/articles.js` 按 `config.json` 的标记为使用组件的页面注入脚本。

## Goals / Non-Goals

**Goals:** 复用已有构建和加载机制；让读者用同一视角比较两个形状；为试点保留可复查的数学、体积和网络证据。

**Non-Goals:** 不做通用短代码、矩阵编辑器、全站 3D 集成或 JSXGraph 迁移。不用贴图、外部模型或自动旋转。

## Decisions

### 静态预览留在文章，点击后再创建 iframe

沿用正文图样式，先展示带尺寸和替代文本的静态图。图注明示「变换前」「变换后」和体积倍率；不靠颜色区分。`config.json` 仅按 `data-threejs-demo=` 注入一个小加载器。加载器启用原生按钮，首次激活时才创建有 `title` 的同源 iframe；禁用 JS 时只呈现可用的静态阅读内容。不预置带 `src` 的 iframe：`loading="lazy"` 只能延迟到视口附近，不能保证点击前零请求。

iframe 把画布和交互样式与文章隔开。静态预览留在父页面，即使演示页面或脚本加载失败也不消失。演示页在成功渲染前保留文字状态，遇到模块或 WebGL 初始化错误时提示返回静态图，并保留控制台错误。读者拖动或窗口尺寸变化时再渲染，不启动常驻动画循环。

### 用一次剪切加一次缩放来验证体积倍率

采用列向量约定：`A = [[1, 0.5, 0], [0, 1, 0], [0, 0, 1.5]]`，把 `[0,1]³` 的八个顶点逐个变换为 `A·v`。例如 `(0,1,0)` 变为 `(0.5,1,0)`，`(1,1,1)` 变为 `(1.5,1,1.5)`；行列式是 `1.5`。两个形状并排显示，使用同一相机和比例尺；用于并排展示的位移不参与线性变换。剪切让变形容易看出，缩放则让体积倍率不只是 `1`；单次固定变换也比可编辑矩阵更适合验证此试点。

### 一份可追溯的库，不改安装过程

固定 Three.js `0.187.0`。自托管 WebGL 的两个最小化模块和同版本 `OrbitControls`，保留 MIT 许可证；通过演示页的 import map 解析 `three`，并把 WebGL 入口指向同版本的最小化 core，避免它默认导入较大的 `three.core.js`。记录原始 URL、文件校验和和唯一被改写的导入路径。不使用运行时 CDN，也不提交完整 npm 包。此前三个候选库文件合计约 855 KB 原始大小、204 KB gzip，作为估算；实际候选交付包以构建产物复测。gzip 数据用于比较，不把它当成 GitHub Pages 实际在线传输量。

### 文件落点与执行顺序

- `assets/demos/linear-transform/index.html`、`scene.js`、`demo.css`：演示页、场景与交互、演示页样式，沿用 `assets/` 的静态复制。
- `assets/demos/vendor/three-0.187.0/`：三个库文件、`LICENSE` 和 `README.md`（来源、校验和、改写说明）。
- `media/images/determinant-linear-algebra/linear-transform-preview.webp`：带前后标签的静态预览，沿用 `media/images/<slug>/` 结构。
- `assets/js/three-demo-loader.js`、`config.json`、`src/pages/determinant-linear-algebra.html`：分别负责首次点击加载、按标记注入、以及正文中的单处演示入口。
- `evidence.md`：记录数学检查、构建体积、浏览器请求和视觉复查结果，不提交生成的 `public/`。

试点由一个写者串行完成。先核验依赖文件，再用场景的坐标和措辞生成静态图；图和演示路由确定后才接文章。构建、网络与视觉复查共用同一份 `public/`，不并行重建，也不拆给多个写者。证据分别来自依赖清单、顶点和视角检查、构建产物、浏览器网络面板与检测器报告。

## Risks / Trade-offs

- 读者第一次点击仍需下载并初始化 WebGL → 只在激活后下载；在文件和网络证据中分开报告实际体积。
- 浏览器可能不支持 WebGL 2 → 默认可看同一变换的静态图；试点不增加第二套三维渲染后端。

## Migration Plan

不需要数据迁移。通过既有构建验证并随站点发布；若需撤回，移除文章中的演示组件、对应注册项和试点资产即可，现有绘图和其他页面保持不变。
