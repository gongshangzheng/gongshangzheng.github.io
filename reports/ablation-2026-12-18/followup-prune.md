# Follow-up prune (2026-12-18, after user challenge)

Rule applied to the 12 skills left after the first report:
delete a remaining skill if it was (a) opened in 0 blinded-eval transcripts, (b) opened in fewer than 10 of the 67 all-time repository sessions, and (c) has no executable script/template imported or referenced by repository code/tests/kept skills.

Evidence (all-time session opens from pi session tool calls, 67 repo sessions):

| skill | all-time opens | eval opens | unique executable asset | decision |
|---|---:|---:|---|---|
| academic-survey | 5 | 0 | none | delete |
| course-notes | 7 | 0 | none | delete |
| github-repo-read | 5 | 0 | unused HTML assets only | delete |
| site-report | 5 | 0 | templates not referenced by code/tests | delete |
| html-blog | 14 | 9/9 T1 A/B | 4 templates + capture.js | keep |
| blog-rules | 21 | 5/6 T1 A/B | content-change templates + image_search.py | keep |
| blog-syntax | 13 | 5/6 T1 A/B | component-snippet.py + fix-article.py symlinked from scripts/ | keep |
| blog-categories | 9 | 6/6 T1 A/B | none | keep (opened in eval) |
| blog-drafts | 14 | 0 | draft.py, draft-convert.py, templates | keep |
| blog-search | 12 | 0 | none (wrapper for scripts/blog-search.py) | keep |
| read-article | 14 | 0 | none | keep |
| site-design-language | 13 | 0 | none | keep |

Result: 8 skills remain. Repo skill description budget dropped from 3,709 to 2,394 chars (baseline 6,721).

Also checked but left untouched: `.pi/skills/orch*` (7 files, managed by `orch init --tools pi`, 6 role skills have `disable-model-invocation: true`), `.aone_copilot/memories/` (40 tracked Aone Copilot memory files, not skills; a separate memory store not loaded by pi).
