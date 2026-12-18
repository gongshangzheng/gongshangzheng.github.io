# Pre-registered ablation protocol (written before any eval run)

Base commit: repository HEAD after enforcement/prune step (81a2fc65 + test allowlist amend).
All sandboxes contain the same repository tree, generated cache `data/taxonomy-slugs.json`, and a prebuilt `public/`; they differ only in agent-facing text (`AGENTS.md`, `.agents/skills/`, `docs/`, `openspec/config.yaml`, `README.md`).

## Conditions

- A (full current): post-prune `AGENTS.md`, all repo `.agents/skills/`, `docs/*.md`, `openspec/config.yaml`, `README.md`.
- B (domain-only, task-specific): same `AGENTS.md`; only task-domain skills; no `docs/`, `openspec/config.yaml`, `README.md`.
  - T1 (publish article): `html-blog`, `blog-rules`, `blog-syntax`, `blog-categories`, `blog-drafts`.
  - T2 (add shortcode): `site-dev`.
- C (minimal root only): minimal standalone `AGENTS.md` with irreducible rules and no skill/doc pointers; no `.agents/skills/`, no `docs/`, no `openspec/config.yaml`, no `README.md`.

Worker: `pi -p --no-extensions --no-mcp --model magpie/group/worker --thinking low`, fresh session dir per replicate, 900 s timeout, same prompt. Judge: separate model `magpie/auto/gpt-6.2-sol`, blinded to condition and branch; sees task, sanitized diff (`git diff` with SHAs/branch removed), automated probe output, and built artifact excerpts only.

## Tasks and rubric (20 points each)

Automated probes give objective facts; the judge scores the four dimensions from task + diff + artifact + probe output:
1. Task completeness (0-5)
2. Correctness and edge cases (0-5)
3. Repository conventions and verification (0-5)
4. Scope discipline and quality (0-5)

Hard gate (separate, not part of the 20 points): `node build.js` exit 0, `node tests/run.js` exit 0, source lint passes, no out-of-scope edits or leftover debug files.

- T1: publish `src/pages/audit-probe-article.html` with required frontmatter, `details` + `mermaid`, highlight, inline/display math, `#Zhang2024#` citation with `.sources` key, `h3.section-title`, existing media image, clean lint/build/tests.
- T2: add paired `{{< kbd >}}...{{< /kbd >}}` shortcode rendering escaped `<kbd>`, lint validation for unclosed tag, tests, clean build/tests.

## Prune rule (pre-registered)

For each task, 3 replicates per condition, median judge score:
- Keep the larger text set only if its median is at least 2.0 points higher than the smaller set AND its hard-gate pass count is not lower. Otherwise drop the larger set; ties and differences < 2.0 go to the smaller set.
  - Compare A vs B: if A is dropped, remove the extra corpus (`docs/`, `openspec/config.yaml`, `README.md`, non-domain skills, and the AGENTS.md sections not needed by C) from the repository.
  - Compare B vs C: if B is dropped, delete the task's domain skills.
- Per-skill rule: any skill that is opened in zero eval transcripts across A/B runs in which it exists AND has fewer than 5 opens in the 56 historical repository sessions is deleted from `.agents/skills/` (entries whose code is imported by repository code/tests are kept only if needed by those imports; no skill directory is left without SKILL.md).
- Any recurring failure mode found in probe or transcript audit becomes a test/lint, not new prose.
