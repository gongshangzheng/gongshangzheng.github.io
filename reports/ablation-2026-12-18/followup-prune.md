# Follow-up correction: recent usage matters (2026-12-18)

## What went wrong in the second round

A second-round rule keyed only on all-time session opens (< 10 of 67) plus zero blind-eval opens deleted `academic-survey`, `course-notes`, `github-repo-read` and `site-report`. That ignored recency: the repository skill tree and these workflows are recent, and the user pointed out `site-report` had just been used.

## Recent-usage check (window: 2026-12-11 .. 2026-12-18, 26 sessions)

| skill | all-time opens | recent opens | recent rate | verdict |
|---|---:|---:|---:|---|
| site-report | 5 | 5 | 19.2% | recently active — restored |
| github-repo-read | 6 | 5 | 19.2% | recently active — restored |
| academic-survey | 5 | 4 | 15.4% | recently active — restored |
| course-notes | 7 | 3 | 11.5% | recently active — restored |
| html-blog | 14 | 8 | 30.8% | keep |
| blog-rules | 21 | 9 | 34.6% | keep |
| blog-syntax | 13 | 5 | 19.2% | keep |
| blog-categories | 9 | 1 | 3.8% | keep (opened in 6/6 T1 A/B eval runs) |
| blog-drafts | 14 | 5 | 19.2% | keep |
| blog-search | 12 | 6 | 23.1% | keep |
| read-article | 14 | 8 | 30.8% | keep |
| site-design-language | 13 | 10 | 38.5% | keep |

All four deleted skills were opened in 11.5%–19.2% of sessions in the last seven days, so the second-round deletion was reverted and all four restored. Cumulative counts since 2026-12-08 were misleading because several opens are concentrated in the most recent sessions.

## `.aone_copilot`

Deleted per user instruction: 40 tracked files, ~164 KB of Aone Copilot memory markdown. It is not loaded by pi and is not a skill; the skill-evolution hook exclusion for the path was removed too.

## Final state

12 skills remain; repo skill description budget 6,721 -> 3,703 chars; skill markdown 744 -> 454 KB; first-round deletions (`site-dev`, `openspec`, `arxiv-paper-digest`, `historical-narrative`, `media-cleanup`, 12 stock `openspec-*` subskills) and docs/config pruning stand.
