# 主流交互规范参考（阅读型静态博客）

修改本仓库的交互组件（折叠、导航、目录、弹出预览、筛选、对话框、按钮）时，先对齐本文件的规范。

## 1. 渐进式显隐与低干扰原则（Progressive Disclosure）

- 默认阅读态保持低视觉噪声：辅助控件（复制、锚点、章节折叠）不在正文行尾或标题右侧常驻带边框按钮。
- 使用 hover / focus-visible 按需显现辅助指示符；当某项处于**非默认状态**（例如章节已折叠、筛选已生效、面板已收起）时，**常显**轻量状态指示符（符合 Nielsen *Visibility of System Status*）。

## 2. 章节折叠规范

- **指示符位置**：放在标题**左侧 gutter**（正文左缘外侧），所有层级垂直对齐在同一条基线；禁止放在标题右侧。
- **文本可复制性**：标题文字本身保持普通可选中文本，**不设置为可点击折叠**（避免拖选复制标题时误触折叠或阻碍选中）。
- **独立触发按钮**：使用透明无边框的 `<button type="button" class="heading-collapse-trigger" aria-expanded="true|false">` 单独置于标题内部最前侧并定位到左侧 gutter，既不覆写 heading 语义（符合 WAI-ARIA APG），也不占用标题正文宽度。
- **状态表达**：
  - 展开且未 hover：隐藏指示符，保持阅读流干净。
  - hover 到标题行或按钮获焦：左侧淡入 `▾`。
  - 已折叠：左侧常显 `▸`，标题可适度弱化提示下方有隐藏内容。
- **触屏设备**：不依赖 hover 暴露功能；已折叠态常显 `▸`，按钮保持可点击尺寸。

## 3. 点击目标、焦点与键盘可达性（WCAG 2.2）

- **触控目标尺寸**：移动端独立按钮与图标控件尽量达到 44×44 CSS px（最低不低于 WCAG 2.2 AA 的 24×24 CSS px，并保留间距）。
- **焦点可见性**：所有可交互元素必须有清晰的 `:focus-visible` 轮廓（如 `outline: 2px solid var(--link-color); outline-offset: 2px`），禁止 `outline: none` 且无替代样式。
- **键盘操作**：所有可用鼠标触发的控件必须支持 `Enter` / `Space`；弹出层、抽屉与灯箱支持 `Escape` 关闭并把焦点归还触发元素。

## 4. 对比度与状态色（WCAG 2.2 AA）

- 正文文字对比度（< 18.66px）：≥ 4.5:1（亮/暗主题均需通过）。
- 大字号文字与关键非文本 UI 边界（图标、焦点环、控件边框）：≥ 3:1。
- 状态表达不单靠颜色：错误、折叠、选中等状态同时配合形状、图标、文字或 `aria-*` 属性。

## 5. 反馈、防误触与一致性

- **即时反馈**：点击、切换、复制、筛选等操作在 100ms 内给出视觉反馈（状态切换、图标变化或轻量提示）。
- **一致性与标准**（Nielsen *Consistency and Standards*）：同类操作全站使用相同符号与位置（例如 `▸`/`▾` 表示折叠/展开，左侧 gutter 放置结构级控制）。
- **尊重动效偏好**：过渡动画保持克制（120–200ms），并在需要时尊重 `@media (prefers-reduced-motion: reduce)`。

## 6. 参考标准

- **WAI-ARIA Authoring Practices Guide (APG)**：Disclosure / Accordion 模式（`https://www.w3.org/WAI/ARIA/apg/patterns/`）
- **WCAG 2.2 Level AA**：Contrast Minimum (1.4.3), Non-text Contrast (1.4.11), Focus Visible (2.4.7), Target Size Minimum (2.5.8)（`https://www.w3.org/TR/WCAG22/`）
- **Nielsen 10 Usability Heuristics**：状态可见性、一致性与标准、极简美学（`https://www.nngroup.com/articles/ten-usability-heuristics/`）
- **Fitts's Law**：增大高频/主控点击目标热区，减少精确定位成本。
