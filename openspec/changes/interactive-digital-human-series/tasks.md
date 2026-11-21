## 1. 计划与素材

- [x] 1.1 确认系列归属与编号：运行 `~/.venv/bin/python scripts/check-sub-id.py --category 可交互式数字人` 确认新路径无冲突，在 `data/category-names.json` 注册 `"可交互式数字人": "interactive-digital-human"`；判据：注册表条目存在，Hub sub_id 0、章节 10–50 无占用。
- [x] 1.2 补齐论文引用链：以 Avatar Forcing（2601.00664）、ViCo（2307.02090）、ECHO（2603.17427）为入口，用 `s2.py --citations` 与 `--references` 各取一轮，记录新增候选与引用计数；判据：`drafts/` 素材稿列出候选清单（arXiv id、标题、引用数、发现路径），重复项合并。
- [x] 1.3 检索 X 与闭源项目：按项目名与作者名用 `open-websearch search "site:x.com <项目>"`，必要时用 ego-browser 打开；记录作者、日期、引句与"官方声称"标注；判据：素材稿列出至少 5 个闭源或产品线索，每条带来源与证据等级，无来源的不写。
- [x] 1.4 核验指标计算方式：对 LSE-D/LSE-C、AVOffset/AVConf、CPBD、E-Consis 提示模板四项，读原论文方法节或官方代码；判据：素材稿逐项写清公式或明确"未核验"，并记录依据位置。
- [x] 1.5 补齐原文与图片：为确定深读的论文建立 `raw/<slug>/`（deepxiv 正文 + arXiv source tarball 原图）；判据：每篇至少 1 张核心原图落到 `raw/<slug>/images/`，提取命令与来源记录在素材稿。
- [x] 1.6 更新素材稿：把 1.2–1.5 的结果并入 `drafts/digital-human/avatar-interaction-motion-research.org`，保持"论文事实／官方声称／项目观察／未核验"四类标注；判据：素材稿覆盖 R1–R6 六个问题，缺口清单同步更新。
- [x] 1.6 更新素材稿：把 1.2–1.5 的结果并入 `drafts/digital-human/avatar-interaction-motion-research.org`，并落盘 10 份结构化素材原始包（`00-index.md` 至 `09-multimodal.md`，涵盖状态知识、情绪、多模态、时序全双工、指标、闭源对比），保持"论文事实／官方声称／项目观察／未核验"四类标注；判据：素材稿覆盖 R1–R7 问题，缺口清单同步更新。
- [x] 1.7 用户草稿：用户把自己对系列的判断与例子写入 `drafts/digital-human/`（素材稿不能代替，现已归入 `drafts/digital-human/` 子目录，包含长时漂移与动力学状态空间抗漂移体系稿 `avatar-motion-drift-analysis.org` 及级联物理极限与原生音视频统一范式稿 `avatar-unified-audio-visual-paradigm.org`）；判据：存在用户撰写或确认的实质草稿小节，覆盖目标层级（世界模型为上位总目标，数字人为子模块，流式为使能条件）、交互核心（状态知识信息/情绪/模态/时序）、交互边界与指标取舍四个关键论点。
- [ ] 1.8 **审批门禁**：据 1.7 的草稿在 `design.md` 补全「文章内容大纲」（逐篇章节骨架、素材来源、必备表·公式·图），取得用户确认；判据：用户确认原话记录在 `design.md` 或 `evidence`，未确认不得进入第 2 组。

## 2. 逐篇写作

- [ ] 2.1 `interactive-digital-human-hub`：按已批准大纲写作，含系列定位、可交互世界模型与数字人子模块层级图、五维交互速查、chapter-list、阅读路径、引用图谱附录。
- [ ] 2.2 `interactive-digital-human-state`：状态、知识与记忆（INFP、ECHO、EmotiveTalk、Genie 1–4、OmniMate），涵盖三种"长程"（语义回忆/跨turn因果/长视频稳定）区分与混用代价、长记忆检索池（Memory Bank）与关键帧回流（Keyframe Recycling）防漂移、离散潜在动作模型（LAM/VQ）与 LLM 词表原生对齐、外挂异步多模态大模型（MLLM Guardian）全局监护与状态软重置、知识来源与注入代价。
- [ ] 2.3 `interactive-digital-human-emotion`：情绪与表达（EMOdiffhead、EmotiveTalk、ECHO、SadTalker、GLARE），涵盖情绪表示谱系、破除大模型只能出文字误区（四种工程提取稠密情感向量 $y^{\text{emo}}$ 路径）、情感惯性与衰减机制（慢时钟循环状态维持跨轮次共情）、生理微动态与蜡像化破解（眼球跳视 Saccades、自发眨眼与呼吸基底注入）、适切性与跨模态一致性评测。
- [ ] 2.4 `interactive-digital-human-modality`：多模态协调（INFP、ECHO、ViCo、DyaPlex、ViBES），涵盖通道清单（输入/输出/双向）、动作表征选择（像素空间 vs 动作隐空间 vs 离散动作 Token 的算力与漂移权衡）、融合方式谱系（拼接/Cross-Attention/SDCM解耦融合/统一Dyadic Token）、模态缺失与冲突容错、同步性指标与数据集许可核验（Seamless Interaction 300h、ViCo-X、DyConv 等）。
- [ ] 2.5 `interactive-digital-human-timing`：话轮与时序（全双工协议 vs 传统级联 Pipeline、DyaPlex、INFP、Higgs 理念、Wan-Streamer、OmniMate），涵盖自主话轮感知（Turn-taking）、轻声附和（Backchanneling）、打断恢复；流式与因果蒸馏演进链（Self Forcing $\to$ Causal Forcing $\to$ Avatar Forcing $\to$ DynaForcing）作为使能条件，Blockwise Look-ahead Mask 消除跳变抖动数学原理、跨块潜特征缓存复用（Chunk-wise Latent Cache Reuse）以及 OmniMate 生成进度控制器（GPC）。
- [ ] 2.6 `interactive-digital-human-metrics`：交互能力怎么测（四层指标手册：生成质量/动作多样性/条件响应适切/系统时效），一对多非确定性真值对齐、Diffusion-DPO 条件丢弃偏好优化、反事实干预测试（表情翻转与强行打断）、各层作弊陷阱清单、引用数不能作为质量指标的本地实测证据。
- [ ] 2.7 `interactive-digital-human-products`：产业现状与工程实态，涵盖 Boson Higgs Duplex 原生全双工基座对决传统 WebRTC 拼装 Pipeline、官方声称与可核验细节严格分离、读者可复现验证清单。

## 3. 统一 Review

- [ ] 3.1 三维度审校并修复 P0/P1：保真度（arXiv 编号、公式、引文与访问日期逐条回核）、完整性（对照 design 检查章节与图表）、HTML 与站点规范（frontmatter／组件／MathJax／`node build.js`）。

## 4. 发布与构建

- [ ] 4.1 `node build.js` 无错误，`scripts/lint-html.js` 通过。
- [ ] 4.2 7 篇写入 `src/pages/`，引用使用 `#key#` 语法且 `.sources` 每条带 `data-cite-key`。
- [ ] 4.3 质量核查：指标章公式 ≥4 且每个指标有陷阱说明；论文章每篇目标论文至少被引用一次；关键定量结果 ≥5 个且带出处。

## 5. Hub 与交叉回链

- [ ] 5.1 Hub 完成 `chapter-list` 收录、阅读路径与 `sortable-list`／`post-graph` 更新。
- [ ] 5.2 在 `digital-human-streaming-distillation.html` 与 `digital-human-training-inference-benchmark.html` 补指向本系列的回链；`scripts/cross-link.py` 补全 `.sources`。

## 6. 草稿状态回填

- [ ] 6.1 发布后回填 `drafts/digital-human/avatar-interaction-motion-research.org`、`drafts/digital-human/avatar-motion-drift-analysis.org` 与 `drafts/digital-human/avatar-unified-audio-visual-paradigm.org` 的 `status`／`progress`／`published_file`，并在素材稿记录本 change 的归档条件。
