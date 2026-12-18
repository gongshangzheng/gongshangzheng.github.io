# Project instructions

## Durable project knowledge

- Keep project-specific facts and workflow decisions in this repository's `AGENTS.md`, not the central personal memory store.
- All agents must use `<repo>/.agents/skills/<name>/SKILL.md` for project skills. Do not create or maintain project skills under `.Codex/` or `.codex/`.
- `.agents/skills/` is the single source of truth for every tool. Tool-specific skill dirs that a writer insists on (for example `.pi/skills/`) must be symlinks to `../../.agents/skills/<name>`, never real copies. Pi and Codex resolve these symlinks to the same real path, so duplicate-name collisions disappear and the tracked `.agents` edition (including the blog gates) always wins. OpenSpec regenerates `.pi/skills/openspec-*`, so re-check the symlinks after `openspec update`.
- Write `AGENTS.md` instructions in English. Keep examples in their original language when needed to preserve their meaning.

## Reports

- Use `.agents/skills/site-report/SKILL.md` for every kind of report or brief, regardless of topic or length, including standalone investigations, comparisons, audits, reviews, proposals, results, and multi-agent syntheses. Infer the deliverable from the user's intent even when they do not say “report”, “HTML”, or `src/reports/`. Choose or combine body templates from that skill.
- The coordinating agent verifies and synthesizes worker notes into the final page. Temporary Markdown, logs, and chat summaries are intermediate material. When asked to fold findings into an existing report, update the relevant claims and cross-link any companion brief. Respect explicit read-only, chat-only, private, and alternative-format requests; do not turn a simple answer or an internal worker handoff into a public page.
- Deliver the complete report as `src/reports/<YYYY-MM-DD-topic>/index.html`, with a concise chat summary and a file or verified preview link. Use `docs/REPORTS.md` for the build contract and the global `report-figures` skill for figures.
- Reports are publicly reachable by direct link and listed at `/reports/`, while remaining outside article discovery surfaces. Link-only distribution provides no access control.

## Architecture navigation contract

- **Consult before editing**: Before adding, moving, deleting, or rewiring `build.js`, `lib/` generators/helpers, `src/templates/`, `assets/`, or `scripts/` utilities, read `.agents/skills/site-dev/SKILL.md`.
- **Sync after editing**: Whenever a change alters those structural modules, build stages, or data artifacts (for example `config.json`, `assets/css/css-manifest.json`, or `data/article-slugs.json`), update `.agents/skills/site-dev/SKILL.md` in the same change and run `node tests/run.js`.

## Visual changes

- Any change that touches `assets/css/`, page templates, or the visual structure of a page must be re-checked with the impeccable detector before it is committed: `IMPECCABLE_BROWSER="/Applications/ego lite.app/Contents/MacOS/ego lite" ~/.agents/skills/impeccable/scripts/impeccable detect http://localhost:4000/<page>` after `node build.js`.
- The quantitative floors (contrast, minimum functional font size, line width, heading order, caption spacing) live in `.agents/skills/site-design-language/SKILL.md`. Cite them instead of re-deriving them, and do not go below them.
- Detector ignores are shared decisions: add them to the tracked `.impeccable/config.json` with a documented reason, never to the gitignored `config.local.json`.

## Research delegation

- Delegate material collection and other token-intensive preparatory work to subagents using **Luna (`magpie/auto/gpt-6-luna`)** by default. In Pi, use `agent: "worker"` with `model: "magpie/auto/gpt-6-luna"`; the bare model name `gpt-6-luna` is not registered. This includes literature searches, official model/version checks, downloading and extracting papers, collecting original figures, and inventorying existing notes.
- Give each subagent explicit responsibility and separate output paths. Tell them that others are working in the repository and that they must preserve others' edits.
- The primary agent integrates the findings, checks evidence and version boundaries, and owns the article's argument, mathematical reasoning, draft, and OpenSpec consistency.
- Follow the `read-article` source extraction workflow for papers. Record official URLs and figure locations; distinguish original architecture diagrams from capability examples. When no public architecture diagram or technical report is found, record that gap rather than inventing one.

## Research materials

- Papers live in exactly one place: the WeKnora `论文库` (full text + abstract card, keyed by arXiv ID). Ingest with `weknora.py ingest-paper --kb 论文库 --arxiv <id> --apply`; when an abstract-only card already owns the ID, add `--force` to replace it with the full text.
- **Do not recreate a `raw/` directory.** It was retired on 2026-12-05: it was gitignored, so the extracted text existed only on one machine, and it duplicated every paper a second time next to the knowledge base. Save reading notes as wiki cards, not as files under a research scratch tree.
- To inspect a paper's LaTeX source, fetch it on demand with `doc_intake.py arxiv-tmp <arxiv-id>` (writes to `/tmp`, cleared on reboot) and discard it afterwards.
- Search both knowledge stores before answering from memory: WeKnora for long text (`weknora.py search`, chunk-level results with scores) and Refto for saved webpages (`refto__search_items`, item-level). Neither replaces the other: a 2026-12-05 check found a paper in Refto that the paper KB did not hold.

## Media assets

- Images, PDFs, audio and video live in this repo under `media/` — `media/images/<topic>/`, `media/audio/`, `media/pdf/`, `media/videos/`. Pages reference them with repo-relative paths (`src="media/images/<slug>/<file>.webp"`), and the build publishes the referenced ones to `/media/…`.
- Adding a new figure: put the file in `media/images/<topic>/`, reference it as `media/images/<topic>/<file>.webp`, and add its pixel size to `data/media-dims.json`. `node build.js` generates the `.w960`/`.w1600` derivative tiers itself, so there is nothing to upload anywhere.
- Source originals live in `media/images/<topic>/originals/`. `build.js` auto-converts PNG/JPG/PDF under `media/images/` to WebP and deletes the converted original, but it explicitly skips `originals/` — so the untouched source file survives a build there. Keep the original when the conversion is lossy or the source matters for a later re-crop; `originals/` is never published (nothing references it).
- `data/media-dims.json` holds intrinsic pixel sizes. `lib/media-images.js` turns those plus the generated derivatives into `srcset`/`sizes`; a missing entry means the `<img>` gets no `width`/`height` and the perf gate fails, so add the dimensions when you add the image.
- 2026-12-09: the project reverted from the separate `gongshangzheng/assets` jsDelivr host back to in-repo media (owner's decision: hosting every new image externally was too much friction, and local disk is affordable). Do not re-run the CDN migration; the note is in `openspec/changes/archive/2026-12-08-migrate-images-to-jsdelivr/`.

## Writing requirements

1. Make connections between sentences explicit. When two statements appear consecutively and the second does not directly continue the first, insert a sentence explaining their relationship. Readers should not have to infer whether the relationship is contrast, cause and effect, or additional information. Apply the same rule to questions and answers: after posing a question, include at least one intervening sentence before developing the answer.

2. Limit modifiers to two nested levels. Modifiers preceding a noun must not exceed two levels of nesting. If three or more levels are needed, first explain the innermost concept in a separate sentence, then build outward. Do not use stacked constructions such as “用户行为数据分析模型优化方案”.

3. Within a paragraph, use no more than two sentences that pair an abstract subject with an action verb. Examples include “这个框架吞噬了…”, “这条规则抓住了…”, and “这个机制驱动了…”. Each may work individually, but repeated use increases the reader's cognitive load. For any further sentences of this kind, use a concrete person, object, or situation as the subject instead.

4. Check word pairings after writing. Review every sentence's noun–verb combinations and consider whether people would naturally say them in everyday conversation. Replace combinations that would sound unnatural when spoken. If the individual words are familiar but sound awkward together, rewrite the expression.
