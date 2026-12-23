# Project instructions

## Environment

- Run repository Python scripts with `~/.venv/bin/python` and `~/.venv/bin/pip`.
- `blogctl` (Go, source in `tools/blogctl/`) is the single CLI for build, lint, search, serve, and file inspection. Its saved repo root (`~/.blogctl/root`, set once via `blogctl root init <dir>`) lets every command run from any directory; scopes `page|report|slide|draft` restrict search and file listings via `--in`.
- Windows install: from `tools/blogctl`, `go build -o "$env:USERPROFILE\go\bin\blogctl.exe" ./cmd/blogctl`; macOS install target is `~/.local/bin/blogctl`.

## Durable knowledge and skills

- Keep project-specific facts and workflow decisions in this `AGENTS.md`, not the central personal memory store.
- Project skills live only in `.agents/skills/<name>/SKILL.md`; never create copies under `.Codex/` or `.codex/`. Same-named entries in tool skill dirs must be symlinks to `../../.agents/skills/<name>`; `blogctl lint` enforces this and the skill-description budget.
- Write `AGENTS.md` instructions in English; keep examples in their original language when needed.



## Research delegation

- Delegate token-intensive material collection (literature search, official model/version checks, paper downloads/extraction, original figures, note inventories) to subagents with model `magpie/auto/gpt-6-luna` (`agent: "worker"` in Pi; bare `gpt-6-luna` is not registered).
- Give each subagent explicit responsibility and separate output paths; tell them others are working in the repository and must preserve others' edits.
- The primary agent checks evidence and version boundaries and owns the argument, mathematical reasoning, draft, and OpenSpec consistency.
- Use the global `doc-tools` skill for paper extraction and recording official URLs and figure locations; distinguish original architecture diagrams from capability examples, and record gaps instead of inventing them.

## Research materials

- Papers live only in WeKnora `论文库`: `weknora.py ingest-paper --kb 论文库 --arxiv <id> --apply` (add `--force` to replace an abstract-only card).
- Do not recreate `raw/`; save reading notes as wiki cards.
- Inspect a paper's LaTeX source on demand with `doc_intake.py arxiv-tmp <arxiv-id>` (writes to `/tmp`) and discard it afterwards.
- Search both WeKnora (`weknora.py search`, long text) and Refto (`refto__search_items`, saved webpages) before answering from memory.

## Media assets

- Media lives in `media/` (`media/images/<topic>/`, `media/audio/`, `media/pdf/`, `media/videos/`); pages reference repo-relative paths such as `media/images/<slug>/<file>.webp`. `blogctl build` generates WebP derivatives; register new image pixel sizes in `data/media-dims.json` (`blogctl lint` enforces coverage).
- Keep untouched source files in `media/images/<topic>/originals/`; they are never published or converted.

## Writing requirements

1. Make connections between sentences explicit. When two statements appear consecutively and the second does not directly continue the first, insert a sentence explaining their relationship (contrast, cause and effect, or additional information). Apply this to questions and answers: after posing a question, include at least one intervening sentence before developing the answer.
2. Limit modifiers to two nested levels. If three or more layers are needed, first explain the innermost concept in a separate sentence, then build outward. Do not stack constructions such as “用户行为数据分析模型优化方案”.
3. Within a paragraph, use no more than two sentences that pair an abstract subject with an action verb (for example “这个框架吞噬了…”, “这条规则抓住了…”). For further sentences of this kind, use a concrete person, object, or situation as the subject.
4. Check word pairings after writing. Replace noun–verb combinations that would sound unnatural in everyday speech.
