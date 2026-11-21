## 1. 基线与演示资产

- [x] 1.1 在试点 worktree 用 `node build.js` 生成改动前页面，对 `/determinant-linear-algebra.html` 记录亮色和暗色的 impeccable 基线；`evidence.md` 保留主题、视口及原有问题，供 3.5 对照。
- [x] 1.2 准备 `assets/demos/vendor/three-0.187.0/`；确认入口、core 和 `OrbitControls` 可解析到同版文件，并在目录内保留 MIT 许可证、来源 URL、校验和及导入改写说明。
- [x] 1.3 实现 `assets/demos/linear-transform/index.html`、`scene.js` 和 `demo.css`；通过本地 HTTP 预览确认两组形状能在同一视角下拖动观察、无常驻渲染循环，并在 `evidence.md` 核对八个 `A·v` 顶点及 `|det(A)| = 1.5`。
- [x] 1.4 生成 `media/images/determinant-linear-algebra/linear-transform-preview.webp`；打开源图即可辨认两个标签，并与 1.3 的形状、比例及体积倍率一致。

## 2. 接入现有文章

- [x] 2.1 实现 `assets/js/three-demo-loader.js`；最小 DOM 验证中，脚本初始化时不创建 iframe，原生按钮可用键盘激活，重复触发也至多创建一个带 `title` 的同源 iframe。
- [x] 2.2 在 `src/pages/determinant-linear-algebra.html` 加入静态图、图注和演示标记，并在 `config.json` 按该标记注册加载器；源文件复查确认仅该文章设置标记，且静态说明不依赖加载器，也未改写原章节或现有 JSXGraph 图。

## 3. 集成验收

- [x] 3.1 运行 `node tests/run.js`，将结果记录到 `evidence.md`；既有测试通过，不以跳过测试代替验收。
- [x] 3.2 运行 `node build.js` 和 `npm run perf:check`；确认 `public/` 包含演示、预览及全部模块，站点性能门禁通过；在 `evidence.md` 记录新增产物的实际原始和 gzip 体积。
- [x] 3.3 从同一份 `public/` 做浏览器网络回归；`evidence.md` 证明试点文章未点击时没有演示页或渲染依赖请求，点击后仅从同源加载；首页和 `/jsxgraph-gallery.html` 均无演示资源请求，且 JSXGraph 示例仍可操作。
- [x] 3.4 对 `/determinant-linear-algebra.html` 验证禁用 JS 和 WebGL 初始化失败两种情况；`evidence.md` 证明两者均保留可读静态预览，尝试渲染失败时另有文字提示，而不是空画布。
- [x] 3.5 对 `/determinant-linear-algebra.html` 和 `/assets/demos/linear-transform/index.html` 使用 `IMPECCABLE_BROWSER="/Applications/ego lite.app/Contents/MacOS/ego lite" ~/.agents/skills/impeccable/scripts/impeccable detect <URL>` 复查亮暗两种主题，再在窄屏实测按钮、触摸拖动和页面滚动；`evidence.md` 记录文章对照 1.1 无新增问题、演示满足 `site-design-language` 的可读性下限且没有横向溢出。
