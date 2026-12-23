# 文章生成前置：库内检索

> 所有负责生成/发布博客文章的 skill，在开始生成前**必须**先做库内检索，避免重复创作 + 收集关联文章。
> 本文件是各生成 skill 共享的前置步骤说明。

## 何时做

每个生成 skill 的**分析/素材就绪后、动笔写作前**（read-article 中即 Phase 4 创建 OpenSpec change 并规划文章之前；其他 skill 对应各自的写作前置阶段）。

## 检索步骤

1. **抽取主题关键词 + 同义词**（中英文、缩写、别名）。如"Ditto / 扩散分词器 / discrete diffusion tokenizer"。
2. **调用 `blogctl search`**（默认扫描 page / report / slide / draft 四个 scope，即 `src/pages/`、`src/reports/`、`src/slides/` 与 `drafts/`；可用 `--in draft` 限定范围）：
   ```bash
   blogctl search --query "<主题>" --json
   blogctl search --query "<同义词>" --in draft --json
   ```
3. **定位并读取匹配到的文章/草稿**（章节号与构建管线一致，草稿同样适用）：
   ```bash
   blogctl file show <slug>            # 列出章节编号
   blogctl file show <slug> 3.2        # 读取第 3.2 节正文
   ```

## 三种结果 → 三种动作

| 库内已有 | 动作 |
|---|---|
| 已发布同主题**专题文章** | 扩充该文章（补内容/补章节），不新建。**告知用户**并切换到扩充流程。 |
| 已有同主题**草稿** | 扩充该草稿 brainstorming，走该草稿的发布流程（见 blog-drafts skill）。 |
| 只有**零散提及**（局部段落/代码示例） | 新建，但在正文/`.sources` 交叉引用这些相关文章。 |
| **完全没有** | 新建。 |

## 产出

- **去重决策**（新建 / 扩充 / 接力草稿）——明确告知用户，不让用户重复要求。
- **关联文章列表**（slug + 标题）——正文里用 `[[@标题]]` 站内引用、`.sources` 加 `data-cite-key`、或正文首次提及时链接到精读文章（见 read-article Phase 7.2 交叉引用回链）。

## 违反典型（禁止）

- 用户让写"Ditto 论文精读"，库里已有 `paper-ditto.html` —— 跳过检索直接新建 = 重复创作。
- 用户问"XX 怎么实现"，库里已有深度文章 —— 跳过库内直接 WebSearch = 违反库内问答优先（见 blog-search skill）。

## 与各 skill 的衔接

- 生成 skill 在**写作前置阶段**调用本流程（read-article 为 Phase 4 之前），把"去重决策 + 关联文章列表"作为写作输入。
- 若决策为"扩充已有文章"，切换到该文章的维护流程（git diff 找 gap → 补内容），不重新走完整生成管线。
- 若决策为"接力草稿"，调 blog-drafts skill 的 sync 流程，从草稿 brainstorming 起步。
