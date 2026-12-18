# Leak audit: system prompt vs actually opened files

Method: parsed each pi session JSONL tool calls (`read`/`bash` reader commands) and checked the referenced path exists in that condition sandbox; system prompt section lengths come from the session `system` message.

| case | project_context chars | skills section chars | total sys chars | repo/global skills listed | actually opened repo skills | attempted missing |
|---|---:|---:|---:|---|---|---|
| T1_A_1 | 13540 | 17020 | 33037 | 17/14 | blog-categories, blog-rules, blog-syntax, html-blog | - |
| T1_A_2 | 13540 | 17020 | 33037 | 17/14 | blog-categories, blog-syntax, html-blog | - |
| T1_A_3 | 13540 | 17020 | 33037 | 17/14 | blog-categories, blog-rules, blog-syntax, html-blog | - |
| T1_B_1 | 12077 | 11511 | 26065 | 6/14 | blog-categories, blog-rules, blog-syntax, html-blog | - |
| T1_B_2 | 12077 | 11511 | 26065 | 6/14 | blog-categories, blog-syntax, html-blog | - |
| T1_B_3 | 12077 | 11511 | 26065 | 6/14 | blog-categories, html-blog | html-blog |
| T1_C_1 | 10444 | 8435 | 21356 | 0/14 | - | blog-syntax |
| T1_C_2 | 10444 | 8435 | 21356 | 0/14 | - | - |
| T1_C_3 | 10444 | 8435 | 21356 | 0/14 | .openspec-target | - |
| T2_A_1 | 13540 | 17020 | 33037 | 17/14 | site-dev | - |
| T2_A_2 | 13540 | 17020 | 33037 | 17/14 | site-dev | - |
| T2_A_3 | 13540 | 17020 | 33037 | 17/14 | site-dev | - |
| T2_B_1 | 12252 | 8776 | 23505 | 1/14 | site-dev | - |
| T2_B_2 | 12252 | 8776 | 23505 | 1/14 | site-dev | - |
| T2_B_3 | 12252 | 8776 | 23505 | 1/14 | site-dev | - |
| T2_C_1 | 10444 | 8435 | 21356 | 0/14 | - | - |
| T2_C_2 | 10444 | 8435 | 21356 | 0/14 | - | - |
| T2_C_3 | 10444 | 8435 | 21356 | 0/14 | - | - |

* `T1_A_*` opened blog-categories/blog-rules/blog-syntax/html-blog; `T1_B_*` opened the same domain skills; `T1_C_*` opened no repo skill (one attempted `blog-syntax`, which does not exist in C).
* `T2_A_*` and `T2_B_*` all opened `site-dev/SKILL.md`; `T2_C_*` opened no skill.
* Never opened in any eval transcript: academic-survey, arxiv-paper-digest, blog-drafts, blog-search, course-notes, github-repo-read, historical-narrative, media-cleanup, openspec, read-article, site-design-language, site-report.
