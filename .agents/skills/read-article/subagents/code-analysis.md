---
name: read-article-code-analysis
description: Stage 2 可选 subagent：官方代码仓库深度核对（先装最小依赖并 smoke test）。
trigger: read-article 有官方代码仓且用户关注实现细节/复现时按需启用
---

# 可选 Subagent · 代码仓库分析

> 仅在存在官方仓库且需要核对实现细节时启用。输出 `/tmp/doc-intake-arxiv/<slug>/code-analysis.md` 并归档至 WeKnora `研究素材`。禁止创建 OpenSpec change 或修改 `src/pages/`。

## 输入

- 论文标题与 Slug：`<title>` / `<slug>`
- 仓库 URL 或本地路径：`<repo-url>`（默认浅克隆到 `/tmp`，用户要求保存才放 `~/code`）
- 论文全文/摘要：`/tmp/doc-intake-arxiv/<slug>/sources/<slug>.md` 或 `paper-brief.md`（也可查 WeKnora `研究素材`）

## 前置门禁：最小依赖与 smoke test

1. 检查 `pyproject.toml`、`requirements.txt`、`environment.yml`、`package.json` 等依赖入口。
2. 在隔离环境中安装与核对目标相关的最小依赖；若因 CUDA 权重、私有 key 或重型 C 扩展无法安装，明确写清跳过原因与未验证边界。
3. 执行轻量 smoke test（关键模块 import、`--help`、配置加载）。**未实际读过的源码或未通过 smoke test 的运行链路，严禁写成"已验证实现"**。

## 分析内容

1. **仓库定位**：仓库 URL、commit hash、是否官方实现、框架版本、阅读状态（浅读/深读）及依赖安装/smoke test 实况。
2. **目录与调用链**：核心模块划分；训练、推理、评估脚本入口及从数据输入到前向/损失的主调用链。
3. **论文与代码对齐检查**：模块 → `path/to/file.py:line` 映射表；关键公式与张量 `(B, C, H, W)` 维度对照；找出论文未写明但代码有的工程细节（离散化、归一化、隐含默认值或论文表述偏差）。
4. **超参数与复现门槛**：列出配置文件关键超参数默认值、显存/硬件要求、权重与数据获取坑点；记下可用官方图片线索（不直接使用未本地化路径）。

## 输出规范

- 所有代码结论必须附 `path/to/file.py:line_number` 与精确符号名；
- 张量形状用 `(B, C, H, W)` 格式；
- 不改写仓库文件，只产出 `/tmp/doc-intake-arxiv/<slug>/code-analysis.md`。
