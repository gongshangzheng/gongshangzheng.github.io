# Project instructions

## Environment

- Run repository Python scripts with `~/.venv/bin/python` and `~/.venv/bin/pip`.

## Durable knowledge and skills

- Keep project-specific facts and workflow decisions in this `AGENTS.md`, not the central personal memory store.
- Project skills live only in `.agents/skills/<name>/SKILL.md`; never create copies under `.Codex/` or `.codex/`. Same-named entries in tool skill dirs (for example `.pi/skills/`) must be symlinks to `../../.agents/skills/<name>`; `tests/agent-text.test.js` enforces this and the skill-description budget.
- Write `AGENTS.md` instructions in English; keep examples in their original language when needed.

## Reports

- Use `.agents/skills/site-report/SKILL.md` for every report or brief (investigation, comparison, audit, review, proposal, results, synthesis), even when the user does not say “report”, “HTML”, or `src/reports/`. Choose or combine body templates there.
- Deliver `src/reports/<YYYY-MM-DD-topic>/index.html` with a concise chat summary and a file or verified preview link; use `docs/REPORTS.md` for the build contract and global `report-figures` for figures. Respect read-only, chat-only, private, and alternative-format requests.
- The coordinating agent verifies and synthesizes worker notes into the final page. Reports are publicly reachable and listed at `/reports/`, outside article discovery; link-only distribution has no access control.

## Architecture and visual changes

- Before editing `build.js`, `lib/`, `src/templates/`, `assets/`, or `scripts/`, read `.agents/skills/site-dev/SKILL.md` and the tests for the area.
- After changing `assets/css/`, page templates, or a page's visual structure, run `node build.js` and check with the impeccable detector: `IMPECCABLE_BROWSER="/Applications/ego lite.app/Contents/MacOS/ego lite" ~/.agents/skills/impeccable/scripts/impeccable detect http://localhost:4000/<page>`.
- Quantitative floors live in `.agents/skills/site-design-language/SKILL.md`; cite them instead of re-deriving. Detector ignores go in tracked `.impeccable/config.json` with a documented reason, never in `config.local.json`.

## Research delegation

- Delegate token-intensive material collection (literature search, official model/version checks, paper downloads/extraction, original figures, note inventories) to subagents with model `magpie/auto/gpt-6-luna` (`agent: "worker"` in Pi; bare `gpt-6-luna` is not registered).
- Give each subagent explicit responsibility and separate output paths; tell them others are working in the repository and must preserve others' edits.
- The primary agent checks evidence and version boundaries and owns the argument, mathematical reasoning, draft, and OpenSpec consistency.
- Follow the `read-article` extraction workflow for papers. Record official URLs and figure locations; distinguish original architecture diagrams from capability examples, and record gaps instead of inventing them.

## Research materials

- Papers live only in WeKnora `论文库`: `weknora.py ingest-paper --kb 论文库 --arxiv <id> --apply` (add `--force` to replace an abstract-only card).
- Do not recreate `raw/`; save reading notes as wiki cards.
- Inspect a paper's LaTeX source on demand with `doc_intake.py arxiv-tmp <arxiv-id>` (writes to `/tmp`) and discard it afterwards.
- Search both WeKnora (`weknora.py search`, long text) and Refto (`refto__search_items`, saved webpages) before answering from memory.

## Media assets

- Media lives in `media/` (`media/images/<topic>/`, `media/audio/`, `media/pdf/`, `media/videos/`); pages reference repo-relative paths such as `media/images/<slug>/<file>.webp`. `node build.js` generates WebP derivatives; register new image pixel sizes in `data/media-dims.json` (`tests/agent-text.test.js` enforces coverage).
- Keep untouched source files in `media/images/<topic>/originals/`; they are never published or converted.

## Writing requirements

1. Make connections between sentences explicit. When two statements appear consecutively and the second does not directly continue the first, insert a sentence explaining their relationship (contrast, cause and effect, or additional information). Apply this to questions and answers: after posing a question, include at least one intervening sentence before developing the answer.
2. Limit modifiers to two nested levels. If three or more layers are needed, first explain the innermost concept in a separate sentence, then build outward. Do not stack constructions such as “用户行为数据分析模型优化方案”.
3. Within a paragraph, use no more than two sentences that pair an abstract subject with an action verb (for example “这个框架吞噬了…”, “这条规则抓住了…”). For further sentences of this kind, use a concrete person, object, or situation as the subject.
4. Check word pairings after writing. Replace noun–verb combinations that would sound unnatural in everyday speech.
