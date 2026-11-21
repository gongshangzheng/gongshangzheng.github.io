## Context

本系列回答"数字人怎么和人交互、怎么证明它变好了"。范围与文章清单见 `proposal.md`。

素材现状：

- `drafts/digital-human/avatar-interaction-motion-research.org` 已记录 Genie 4 官方说法逐条核验、三条论文路线、四层指标与计算方式、证据缺口。这是素材稿，不是用户草稿。
- 三路只读调研（workflow `b20f80b4`，子 run `f83e92f9`／`fa5affe5`／`063dd82e`）产出：Genie 1–4 时间线与官方引文、16 篇双人对话论文的任务/条件/时序/数据集对照表、8 组指标的定义与计算方式。主代理已回核 Genie 4 官方页、Avatar Forcing 摘要延迟、VisionReward 编号（2412.21059）。
- 引用链已验证可用：`s2.py 2601.00664 --citations` 返回 20 条被引（PixReenact、AVTR-1、DynaForcing、Wan-Streamer 等），`--references` 返回 20 条引文（Self Forcing、ARIG、TalkingMachines、KeySync 等）。
- **2026-11-11 引用通道变更**：`s2.py` 当日对同一查询返回 HTTP 429（未认证公共池限流），`scholarly` 被 Google 的 `sgsync` 动态校验拦死（`StopIteration`）。引文能力已改由 `openalex.py --citations/--references/--depth`（免 key、多跳）与新建 `google-scholar` skill（ego-browser 真实 Chromium）承担，两者均实测可用。复扫结果见 `raw/interactive-digital-human/06-citation-expansion.md`。
- 本地 `raw/` 只有 ECHO（`raw/echo-2026/`）、ViCo 无本地副本、Avatar Forcing PDF（`raw/avatar-forcing-2026/source-tar/paper.pdf`，`pdftotext` 报 xref 错误，需重新提取）。

库内现状：`categories/AI/数字人` 已有 20 篇生成视角文章，其中系列七（流式蒸馏）与系列九（指标/算力）与本系列有交集，需交叉回链而非重复。

约束：新系列与既有"数字人系列（N）"并列，标题前缀与 sub_id 谱段不得混编；正文大纲须先有用户草稿。

## Goals / Non-Goals

**Goals:**

- 说清交互与生成的边界，给出可判断的判据（身份约束、条件来源、时序因果），而不是"看起来像在互动"。
- 说清全双工（Full-Duplex）交互架构与传统级联 Pipeline（VAD-ASR-LLM-TTS-Avatar）的本质代差，确立全双工为核心演进方向。
- 阐明长程对话中保持模型状态（情绪自然、交互自然、无累积漂移）的技术方案（双层记忆、Mamba 状态空间、基准锚定与因果掩码）。
- 给出一份能用的指标手册：说明在反应存在一对多非确定性时如何构建真值、如何进行 DPO 偏好对齐，以及四层指标如何计算和防作弊。
- 覆盖论文与非论文来源（官方博客、项目页、X 帖子），并标出证据等级。
- 让读者能沿着引用链继续扩展阅读。

**Non-Goals:**

- 不评估任何具体产品是否适合生产使用，不做选型推荐。
- 不重跑实验、不训练模型、不接摄像头。
- 不把闭源产品的宣传口径写成技术事实。
- 不改写既有 20 篇文章正文。

## 要调研什么

层级先定清楚：**可交互世界模型是上位目标，数字人是其中"人"这一子模块**。数字人服务于造出一个能和人持续互动的世界，而不是与世界模型并列的另一种任务。因此本系列不写"世界模型 vs 数字人"的对照章，而是先说明职责分工，再把"交互"本身拆成可操作的维度。

交互是主题；流式与延迟是让交互成立的**使能条件**，不单独当主题。

### R1 层级与职责：可交互世界模型、数字人、交互

要写清三件事：数字人在系统里负责什么（社会性交互：对话伙伴、非言语反馈、情绪适切）；它需要上位系统提供什么（环境一致性、动作可控、长程一致）；它自己必须解决什么（状态、知识、情绪、模态、时序）。Genie 4 一类工作是"上位系统的能力上限参考"，不是被比较对象。

### R2 状态、知识与信息

用户原话是"对话中的一些状态、知识、信息要怎么处理"，这是一簇问题，不能拆成三章。

- 对话状态：角色状态（speaker/listener）、轮次状态、对话隐状态，各自怎么表示与更新。
- **三种"长程"必须分开**：语义历史理解（记住聊过什么）／跨 turn 因果记忆（上一轮动作影响这一轮）／长视频生成稳定性（画面不漂移）。论文里经常混用，混用会直接得出错误结论。
- 知识来源：参数化知识、上下文注入、外部检索（RAG）、工具调用。这条线上有没有真正"边聊边查"的工作，还是都靠预训练。
- 信息进入生成通道的路径与代价：音频／文本／参考帧／参考 KV 缓存／身份锚点。

### R3 情绪

情绪怎么表示（分类标签／连续维度／隐向量／文本提示）、从哪里读（语音韵律／面部表情／文本语义／多模态）、怎么进入生成（显式条件／参考表情／cross-attention 注入／偏好优化）、怎么表达、怎么评价适切性。共情型对话体（empathetic conversational agent）与视觉数字人的交叉点在哪。

### R4 模态

通道清单与角色（哪些是生成目标、哪些是条件、哪些两边都是）：语音双轨、面部表情、口型、头姿、眼神、手势身体、文本。融合方式（早期拼接／cross-attention／解耦后融合／共享 token 流）各自的代价。模态缺失与冲突怎么处理。同步性指标（唇音、节奏、眼神与话轮）。数据集许可逐个核验，查不到写"未核验"。

### R5 时序：谁说、何时说、被打断

turn-taking、backchannel、抢话与打断恢复、角色切换的实现差异（显式指示／双轨推断／turn-level 因果）。流式与延迟作为本章的**使能条件**出现，要给出时效口径统一表（FPS／RTF／首帧／端到端／分片），并指出 160 ms 是块大小而不是响应延迟。

### R6 度量

四层指标（生成质量／动作质量与多样性／条件响应与情境适切／系统时效），每层写清定义、计算方式、依赖权重、作弊方式。为什么没有综合分；引用数为什么不能当指标（本地实测：同一篇 Avatar Forcing，Google Scholar 23 / OpenAlex 16，LPM 1.0 反向 11 / 15）。

### R7 现状

闭源产品的"官方声称"与"可核验细节"强制分列；开源与否查权重与许可，不按宣传判断。

## 检索与证据规则

**通道**：`deepxiv`（论文检索与分节精读）、`openalex.py --citations/--references/--depth`（引文网络与多跳引用树，免 key）、`google-scholar` skill（GS 独有被引数与 data-cid，走 ego-browser 真实浏览器）、`openalex.py --resolve`（DOI/arXiv/W-id 精确匹配）、`open-websearch`（Bing 搜索 + `fetch-web` 抓官方页）、ego-browser（X 检索与反爬页面）。

**已停用的通道**：`s2.py`（2026-11-11 实测 HTTP 429，未认证公共池限流）、`scholarly`（被 `sgsync` 动态校验拦截，`StopIteration`）。不要再用这两条，也不要把"脚本存在"当成"服务可用"。

**Google Scholar 参数坑**：GS 现在把自定义每页条数当爬虫特征，URL 带 `num=20` 会直接跳 `www.google.com/sorry`，不带则正常。`gs.py` 已固定 10 条/页。

**X 检索**：闭源项目的线索主要来自 X。做法是先按项目名与作者名用 Bing 检索 `site:x.com`，命中后若正文需登录态再用 ego-browser 打开；每条记录作者、日期、原文截图或引句，并标注"作者声称"。不做无来源的能力断言。

**证据分级**：论文事实（附 arXiv id 与章节）／官方声称（附 URL 与访问日期）／项目观察（本地或库内可复现）／推测（明确标注）。闭源能力一律归"官方声称"，除非有独立复现。

**核验底线**：arXiv 编号必须来自 deepxiv 或 OpenAlex 返回，不手写；指标公式须有原文或代码依据；数据许可写"未核验"而不是"公开可下载"。

## 文章内容大纲

**依据**：用户 2026-11-11 的两轮意见。

1. 第一轮选定立场：交互边界以对话伙伴为界；没有单一指标能证明"变好了"；调性为评论 + 手册混合。记录在 `drafts/digital-human/avatar-interaction-motion-research.org` 的「用户判断」一节。
2. 第二轮否掉首版大纲并给出层级纠正：世界模型是上位目标、数字人是子模块；流式只是使能条件；**情绪、状态、知识、信息、模态才是核心**。

以下大纲按第二轮意见重排。素材来源指 `raw/interactive-digital-human/` 下的文件；07–09 为本轮新增采集。

### Hub：`interactive-digital-human-hub`（sub_id 0）

- 章节：① 我们要造的是"可交互的东西"，不是"更像的人"；② 层级图：可交互世界模型 → 数字人子模块 → 交互五维；③ 交互五维速查（状态／知识信息／情绪／模态／时序）；④ 阅读路径（问题导向：我想让数字人记住事 / 我想让它有情绪 / 我想让它不抢话）；⑤ 附录：引用图谱与待读清单。
- 素材：`00-index`、`06`（引用树）、`01` 的判据部分（重定位为"上位系统能力参考"）。
- 必备：层级图（自制 SVG）、五维速查表、chapter-list、`sortable-list`、`post-graph`。

### 第 1 篇：`interactive-digital-human-state`（sub_id 10）—— 状态、知识与信息

- 章节：① 一个数字人在对话里到底要"记住"什么；② 角色状态与轮次状态怎么表示（显式指示／双轨推断／隐状态）；③ 三种"长程"的区分与混用代价；④ 知识从哪来：参数化／上下文／检索／工具；⑤ 信息进入生成通道的路径与代价（参考帧、参考 KV、身份锚点）；⑥ 一致性防漂移武器库：长记忆检索池（Memory Bank）、关键帧回流（Keyframe Recycling）与离散潜在动作模型（LAM / VQ-Motion）；⑦ 终极安全网：外挂异步多模态大模型（MLLM Guardian）全局监护与状态软重置；⑧ 有没有衡量"记住了"的指标。
- 素材：`08-state-knowledge.md`（本轮新增）、`02`（角色切换部分）、Genie 1–4 与 OmniMate MRCM/GPC 一致性机制。
- 必备表：三种长程对照表、状态表示方式对比表、注入路径与代价表、防漂移技术对比表。
- 配图：对话状态流转示意（自制 SVG）、长程记忆池与关键帧回流机制图（自制 SVG）。

### 第 2 篇：`interactive-digital-human-emotion`（sub_id 20）—— 情绪

- 章节：① 情绪在数字人里是哪一层的问题（读／表示／生成／评价）；② 情绪表示方式谱系（离散类目、VA/PAD 心理学坐标、连续隐向量）；③ 破除大模型只能出文字的误区：四种从 LLM 提取稠密情感向量 $y^{\text{emo}}$ 的工程解法（特殊 Token 隐层、CoT 描述+文本编码器、VA Logits 映射、多模态直接输出）；④ 情绪惯性与衰减机制：慢时钟循环状态（Mamba/EMA 适配器）维持长程跨轮次共情；⑤ 怎么进入生成：显式条件 vs 参考表情 vs 偏好优化（Diffusion-DPO）；⑥ 生理微动态与蜡像化破解：眼球微跳视（Saccades）、泊松自发眨眼与呼吸基底注入；⑦ 情绪表达怎么评价（适切性、E-Consis 一类协议、人评）；⑧ 外挂 MLLM 异步情绪合规审计。
- 素材：`07-emotion.md`（本轮新增）、`04`（适切性指标部分）、ECHO LCU、SadTalker/EDTalk/GLARE 生理动态机制。
- 必备表：情绪表示 × 条件化 × 评价 三列对照表、LLM 情感向量提取四种方案对比表。
- 公式：只在拿到原文时写；否则给结构图。

### 第 3 篇：`interactive-digital-human-modality`（sub_id 30）—— 模态

- 章节：① 一个"人"由哪些通道组成；② 每个通道是生成目标还是条件；③ 融合方式谱系（拼接／cross-attention／解耦融合／共享 token 流）；④ 动作表征的选择：像素空间 vs 动作隐空间（LIA/Float/Canonical Anchor）vs 离散动作 Token（LAM/VQ）；⑤ 模态缺失与冲突（ECHO SDCM 空间解耦机制：嘴唇锁自身音频、面部其余随对方）；⑥ 同步性指标（唇音、节奏、眼神与话轮）；⑦ 数据集与许可核验表（Seamless Interaction 300h、ViCo/ViCo-X、DyConv、RealTalk、REACT）。
- 素材：`09-multimodal.md`（本轮新增）、`02`（ECHO 的 SDCM、DyaPlex 的统一 token 流、ViBES 身体通道）、`raw/interactive-echo/`、`raw/interactive-vico/`。
- 必备表：通道角色表、融合方式对比表、数据集许可核验表。
- 配图：ECHO 管线图、ViCo 数据集构建图（已落盘）。

### 第 4 篇：`interactive-digital-human-timing`（sub_id 40）—— 时序：谁说、何时说、被打断

- 章节：① 对话的时间结构（轮次、重叠、停顿）；② 架构代际对决：传统级联 Pipeline vs 状态机（ViCo）vs 原生全双工端到端（Full-Duplex）；③ turn-taking 与 backchannel 的实现差异（自主话轮控制与重叠附和）；④ 抢话与打断恢复（硬截断 vs 自回归连续衰减）；⑤ 流式与延迟作为使能条件：为什么双向扩散做不了交互；⑥ 自回归蒸馏演进链（Self Forcing → Causal Forcing → ++／rCM → DynaForcing）各自修什么；⑦ 消除跨块跳变抖动的核心法宝：Blockwise Look-ahead Mask 原理与跨块潜特征缓存复用（Chunk-wise Latent Cache Reuse，Wan-Streamer 机制）；⑧ OmniMate 的生成进度控制器（GPC）与状态平滑切换；⑨ 时效口径统一表与偷换手法。
- 素材：`03`（口径表）、`06 §1 §4`、`raw/interactive-avatar-forcing/`、Wan-Streamer、OmniMate GPC。
- 必备表：演进链表、级联 vs 状态机 vs 全双工对比表、时效口径表、偷换手法对照表。
- 配图：因果蒸馏示意（自制 SVG）、Blockwise Look-ahead 掩码示意（自制 SVG）、口径条形图（自制 SVG）。

### 第 5 篇：`interactive-digital-human-metrics`（sub_id 50）—— 交互能力怎么测

- 章节：① 为什么没有综合分；② 反应的“一对多非确定性”：为什么传统 MSE 会导致平均脸崩溃；③ 交互真值构建与偏好对齐（Avatar Forcing 条件丢弃 DPO、反事实表情翻转干预、打断恢复测试）；④ 第一层生成质量；⑤ 第二层动作质量与多样性（FMD／rPCC／SID 动作模式熵／Var 方差）；⑥ 第三层条件响应与情境适切（MLLM 认知裁判 E-Consis、E-Appro 人评）；⑦ 第四层系统时效；⑧ 每层怎么被刷（陷阱清单）；⑨ 引用数为什么不能当指标（本地实测数据）。
- 素材：`04`（四层总表）、`06 §3`。
- 必备公式 ≥4：LSE-D／LSE-C、Diffusion-DPO 目标公式、Blockwise Look-ahead 掩码定义、E-Consis 评分协议。
- 必备表：四层指标总表（定义／计算／依赖权重／陷阱）。

### 第 6 篇：`interactive-digital-human-products`（sub_id 60）—— 现状：闭源与工程

- 章节：① 为什么必须把"官方声称"与"可核验细节"分列；② Boson AI Higgs 三档（Realtime Duplex：45B MoE、160 ms 分片、自决发言时机）；③ HeyGen／Tavus／Anam／Simli 核验状态；④ X 上的行业动向（标"作者声称"）；⑤ 开源判定方法（查权重与许可）；⑥ 读者可复现的验证清单。
- 素材：`05`。
- 必备表：能力声称／可核验项／证据等级 三列对照表。

### 配图总计划

- 自制 SVG：层级图（世界模型 → 数字人 → 五维）、对话状态流转、因果蒸馏示意、时效口径条形图。
- 论文原图：`echo-overview.webp`、`echo-pipeline.webp`、`vico-dataset-construct.webp`、`af-overview.webp`、`af-motion-generator.webp`（已落盘）。
- 缺口：Causal Forcing／DyaPlex／DynaForcing／情绪相关论文的原图未下载，写对应章节前按 `read-article` 流程补。

### 关键数据点（写正文时必须带出处）

| 数据点 | 值 | 出处 |
|---|---|---|
| Avatar Forcing 首帧响应 | 约 500 ms | 2601.00664 摘要 |
| Avatar Forcing 被引 | GS 23 / OpenAlex 16 | 2026-11-11 本地实测 |
| LPM 1.0 被引 | GS 11 / OpenAlex 15 | 2026-11-11 本地实测 |
| Higgs Duplex 分片 | 160 ms | 厂商官方页（官方声称） |
| StreamAvatar 流式端到端 | 约 1.20 s | 原论文 |
| Routed Forcing 延迟 | 0.33 s | 原论文 |
| Active Listener 帧率 | 86 FPS（不含渲染） | 原论文 |

## 决策（用户 2026-11-12 确认开始执行时采用默认）

1. 系列归属：新建 `categories/AI/数字人/可交互式数字人`，sub_id 0 + 10–50，不与既有“数字人系列（N）”混编。
2. 引用图谱与待读清单：并入 Hub 附录，不单独成篇。
3. 闭源章：收录厂商能力声称，但一律标“官方声称”，与可核验技术细节分列。
4. X 帖子：仅作行业动向线索，标注作者与日期；不作为技术事实依据。

## 待用户裁决

以上四项已按上述决策采用默认值；若需调整，在写作前提出即可。

1. 系列归属：新建 `categories/AI/数字人/可交互式数字人`（当前提案），还是并入 `categories/AI/数字人` 续编 200+。
2. 是否把"引用图谱与待读清单"独立成篇（当前并入 Hub 附录）。
3. 闭源一章是否收录厂商能力宣称（标注为声称），还是只写可核验技术细节。
4. X 帖子的使用边界：仅作线索，还是允许作为"行业动向"证据引用（需标注作者与日期）。
