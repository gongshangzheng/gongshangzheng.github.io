# Three.js 试点验收证据

## 1.1 改动前视觉基线

- 工作区 `feat/threejs-pilot`，源码基准 `54a9212e4`。`npm ci` 后 `node build.js` 成功，构建 815 个文章页；以 `node preview.js` 提供 `http://localhost:4000/determinant-linear-algebra.html`。
- 使用 Impeccable 4.8 + Ego Lite，`detect --json --viewport 1280x800`。扫描前只在临时构建 HTML 的 `head` 中设置 `localStorage.theme` 和 `html.dark`，扫描后恢复构建文件；未改源码或检测器配置。
- 亮色主发现 56：`low-contrast` 47、`nested-cards` 8、`undersized-ui-text` 1；另有对比度提醒 5、孤行提醒 1。低对比主要在标签、章节标题、表头、PDF 卡标题和关联卡片中。
- 暗色主发现 17：`low-contrast` 8、`nested-cards` 8、`undersized-ui-text` 1；另有对比度提醒 7、孤行提醒 1。低对比集中于 PDF 标签及一条 PDF 渲染失败提示。两种主题的字号发现都是原有关联卡片中 MathJax 的 `det`；嵌套卡片来自原有例题、PDF 卡和复习区。
- 检测器两次均退出 `2`（完成扫描且有既有主发现，不是扫描失败）。本次对比的完整临时 JSON 为 `/tmp/threejs-pilot-baseline-light.json` 和 `/tmp/threejs-pilot-baseline-dark.json`。

## 1.2–1.3 依赖与演示场景

- `assets/demos/vendor/three-0.187.0/README.md` 列出版本化来源和 SHA-256。Node 的 ESM 解析检查加载了 `REVISION=187`、`WebGLRenderer` 和 `OrbitControls`；入口与控件解析到同一入口/最小化 core，没有另一个 core。
- `node build.js` 成功。Ego Lite 通过 `/assets/demos/linear-transform/index.html` 渲染画布；真实鼠标拖动前后截图 SHA-256 不同。通过页面初始化钩子记录 `requestAnimationFrame`，首次绘制与拖动均为 0 次（画布按事件重绘）。
- 用演示页矩阵数值在浏览器中算得 `det(A)=1.5`；按输入 `(0,0,0), (0,0,1), (0,1,0), (0,1,1), (1,0,0), (1,0,1), (1,1,0), (1,1,1)` 排序，输出为 `(0,0,0), (0,0,1.5), (0.5,1,0), (0.5,1,1.5), (1,0,0), (1,0,1.5), (1.5,1,0), (1.5,1,1.5)`。`scene.js` 使用同一行序矩阵逐点变换，随后才给两个形状加展示位移。

## 1.4 静态预览

从同一浏览器场景的初始正交视角截出两个形状，加上「变换前 · 单位立方体」「变换后 · 体积 × 1.5」标签，用 `cwebp -q 90` 转为 704 × 325 WebP（11,252 字节）。打开源图检查，两种形状和标签均可辨认，截图未分别缩放两组形状。

## 2.1 点击加载

在本地预览用临时最小 HTML 测试 `assets/js/three-demo-loader.js`：加载器执行后按钮可见、iframe 为 0；聚焦按钮连续按两次 Enter 后恰有 1 个 iframe，`title` 为「单位立方体的三维线性变换」，iframe 与父页面同为 `http://localhost:4000`，`aria-expanded=true`。验证后移除临时 HTML。

## 2.2 文章接入

`config.json` 只注册 `data-threejs-demo=` → `js/three-demo-loader.js`，并以 `rg -l -F 'data-threejs-demo=' src/pages` 核实仅 `src/pages/determinant-linear-algebra.html` 含标记。`git diff` 核对原章节和 JSXGraph 无改动；预览图及图注直接写入 HTML，不依赖 JavaScript。

## 3.1 站点测试

`node tests/run.js`：231/231 通过，0 失败。

## 3.2 构建和体积

`node build.js` 成功，`npm run perf:check` 通过；文章 lint 无错误（保留原有标签数量提醒）。核实 `public/` 有预览、演示页、场景脚本、样式、加载器和全部模块，生成的试点文章含预期加载器标签。

用 Node `zlib.gzipSync`（级别 9）测构建产物：Three.js WebGL 入口、core 和 `OrbitControls` 合计 855,165 B 原始 / 204,242 B gzip；加上演示 HTML、JS、CSS、文章加载器及静态图，合计 873,406 B / 219,020 B。点击前试点文章仅新增 990 B 原始加载器和一张 11,252 B 的 WebP（不计文章 HTML 的少量标记），不请求 3D 代码。现有构建器把正文第一张图设为高优先级；本试点没有改动这条规则。gzip 是本地比较值，不等于托管侧实际传输。

## 3.3 浏览器网络回归

Ego Lite 使用同一 `public/`，禁用缓存并查看 Resource Timing：`/index.html` 与 `/jsxgraph-gallery.html` 都没有请求加载器、演示页或演示模块。真实拖动 JSXGraph 画廊的正弦波滑块，参数从 2 变成 5。试点文章点击前只有 `assets/js/three-demo-loader.js`，且 iframe 数量是 0；按 Enter 后加载同源演示页、`demo.css`、`scene.js`、`OrbitControls.js`、WebGL 入口和最小化 core，全部来自 `localhost:4000`，并进入可拖动状态。

## 3.4 不支持 JavaScript 或 WebGL

用 Ego Lite 的 `Emulation.setScriptExecutionDisabled` 禁用页面脚本后导航：WebP 已加载，替代文本和 1.5 倍体积说明可见，按钮隐藏、无 iframe。重新启用 JS 后，仅在演示文档模拟平台不提供 WebGL（`getContext('webgl*')` 返回 `null`）；开启后出现「无法显示 3D 演示，请查看文章里的静态图。」，画布区域保持隐藏，父页面仍有原图和图注。验证后移除浏览器初始化钩子。

## 3.5 视觉与窄屏

- 用与 1.1 相同的 Impeccable/Ego Lite 设置，在 1280 × 800 复查：文章亮色主发现 56 项、暗色 17 项，主发现的规则和选择器与各自基线相同；独立演示在两种主题下均为 0 主发现和 0 提醒。复查期间的主题强制只作用在临时构建 HTML，已恢复。
- 在 390 × 844 的 Chromium 视口中启用触摸输入：点按文章按钮成功打开演示。画布收到实际 `pointerType='touch'` 的移动事件，手势前后截图不同；在画布外滑动后，父页面 `scrollY` 从 3167.5 增至 3385。演示容器和 iframe 内容均为 350 px 宽、`scrollWidth=350`，未引入横向溢出。原文章在此视口已有 565 px 的文档滚动宽度，移除演示的临时对照页数值相同；没有改动既有布局。
- 演示文字最小 16 px；实测对比度最低为亮色 5.93:1、暗色 7.22:1；只有一个 `h1`。文章按钮 16 px，图注上方内边距 12 px。依据 `.agents/skills/site-design-language/SKILL.md` 的可读性下限，新增部分达到要求。
