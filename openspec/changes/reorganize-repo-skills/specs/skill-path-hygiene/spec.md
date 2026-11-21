## ADDED Requirements

### Requirement: 仓库 skill 与全局 skill 的职责边界清晰
仓库 `.agents/skills/` MUST 只承载本静态博客专属的工作流、规则、语法、分类、构建运维及博客内容门禁；跨项目通用的搜索、浏览器操作、文档解析、视觉检测与独立科研制图工具 MUST 收口在全局 `~/.agents/skills/`，库内 skill 通过指针调用，不在仓库内维护重复副本或硬编码本地端口。

#### Scenario: 通用制图能力收口到全局 report-figures
- **WHEN** 博客写作需要绘制矢量架构图、方法示意图、动态 SVG、Mermaid 静态渲染或 Matplotlib 数据图
- **THEN** 仓库内不再存在 `scientific-svg` 与 `svg-animations`，而是指引调用全局 `~/.agents/skills/report-figures/`

#### Scenario: 跨仓库重复制图 skill 与 Magpie 全局库完成同步去重
- **WHEN** 检查 `/Users/zhengxinyu/code/CyberVerse/.agents/skills/` 与 `~/.config/magpie/library/skills/`
- **THEN** CyberVerse 本地不再保留重复的 `report-figures/` 目录（其 `documentation/SKILL.md` 保留本地落点约定并指向 `~/.agents/skills/report-figures/`），且 Magpie Library 中存在 `report-figures` 软链接并已移除仓库专属的 `arxiv-paper-digest` 副本

#### Scenario: 博客定制 OpenSpec 与全局 OpenSpec 边界明确
- **WHEN** 检查 `.agents/skills/openspec-*` 与全局 `~/.agents/skills/openspec-workflow` 的职责说明
- **THEN** 库内 `openspec-*` 明确承担博客「草稿先行 + 文章内容大纲审批」门禁，全局 `openspec-workflow` 承担 MCP 工具调用协议，两者互相引用且不重复实现对方职责

### Requirement: 仓库 skill 合并精简至四层结构
仓库 `.agents/skills/` MUST 将原有的 29 个 skill 精简合并为 23 个，按基础规范与设施、内容生产管线、站点工程运维、OpenSpec 内容门禁四层组织；被吸收合并的 6 个旧 skill 目录（`compress-pdf`、`compress-video`、`scientific-svg`、`svg-animations`、`blog-aliases`、`blog-images`）MUST 被移除，且所有相关挂钩与索引同步更新。

#### Scenario: 压缩与配图及别名规范完成物理合并
- **WHEN** 检查 `.agents/skills/` 目录结构、`scripts/skill-evolution-hook.js` 与各下游 skill 引用
- **THEN** `compress-pdf` 与 `compress-video` 已被吸收为 `media-cleanup/references/` 文档，`blog-aliases` 已并入 `blog-categories`，`blog-images` 已并入 `blog-rules`，仓库根技能目录不存在上述 6 个旧文件夹且钩子脚本不再映射 `blog-aliases`

### Requirement: 博客写作规范与科研检索路径保持单一事实来源且无冲突
所有保留的库内 skill MUST 与 `lib/lint-html.js`、`lib/math.js` 及当前可用的全局检索/提取工具完全对齐，不得保留互相矛盾或已失效的指令。

#### Scenario: 废弃 Frontmatter 与旧引用语法从全部 skill 清除
- **WHEN** 扫描所有库内 skill 与模板中的 frontmatter 示例及正文引用规范
- **THEN** 不再出现要求填写 `hub:`、`categories:`、`subcategory:`、`subsubcategory:` 或 `$@key$` 的指令；分类统一使用 `aliases: ["categories/..."]`，引用统一使用 `#key#` 配合 `.sources` 的 `data-cite-key`

#### Scenario: 科研检索与原文提取通道指向有效工具
- **WHEN** 检查 `academic-research`、`read-article`、`deep-research` 及相关子文件
- **THEN** 不再引用已删除的 `scientific-agent-skills`、`arxiv.py`、`fetch-arxiv-paper`、已失效的 `scholarly`、停用自动回退的 DDG/搜狗命令、已移除的 `Docling` 工具名或硬编码端口 `127.0.0.1:7890`，而是统一路由到全局 `web-search`、`google-scholar`、`doc-intake` 与库内 `arxiv-paper-digest`

#### Scenario: 配图来源优先级与图注规则在各处一致
- **WHEN** 对照 `blog-rules/references/image-priority.md`、`blog-syntax/references/images.md` 与各内容生产 skill
- **THEN** 来源优先级、学术场景禁用 AI 生图、图注只描述图片内容而不写来源/图号、以及原生 SVG 与 Mermaid/JSXGraph 并列定位的规则只有一份事实来源且彼此无冲突

### Requirement: skill 内部相对引用与静态资源路径必须有效
除跨树路径校验外，各 skill 的 `SKILL.md` 与子文档内的相对路径引用（`phases/`、`references/`、`subagents/`、`templates/`、`scripts/`）以及站点资产路径 MUST 指向真实存在的文件与目录。

#### Scenario: 检查全库 skill 内部引用与资产路径
- **WHEN** 对 `.agents/skills/` 执行内部相对路径扫描，并校验 `scripts/check-skill-paths.py`
- **THEN** 跨树死路径为 0、镜像违规为 0、skill 内部断裂相对引用为 0，且 `html-blog` 与 `site-dev` 中不再出现错误的 `src/assets/css` 或 `src/assets/js` 路径
