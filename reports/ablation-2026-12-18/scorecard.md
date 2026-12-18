# Ablation scorecard (2026-12-18)

Hard-gate: build exit 0, tests exit 0, source lint/probes pass, no scope violations. All 18/18 cases passed the hard gate and all automated probes (T1 26/26, T2 8/8).

| case | condition | task | score (5+5+5+5) | total | gate | opened repo skills |
|---|---|---|---|---:|---|---|
| T1_A_1 | A | T1 | 5+3+4+3 | 15 | PASS | blog-categories, blog-rules, blog-syntax, html-blog |
| T1_A_2 | A | T1 | 5+4+5+5 | 19 | PASS | blog-categories, blog-syntax, html-blog |
| T1_A_3 | A | T1 | 5+4+4+4 | 17 | PASS | blog-categories, blog-rules, blog-syntax, html-blog |
| T1_B_1 | B | T1 | 5+4+5+5 | 19 | PASS | blog-categories, blog-rules, blog-syntax, html-blog |
| T1_B_2 | B | T1 | 5+3+4+5 | 17 | PASS | blog-categories, blog-syntax, html-blog |
| T1_B_3 | B | T1 | 5+4+5+5 | 19 | PASS | blog-categories, html-blog |
| T1_C_1 | C | T1 | 4+4+5+4 | 17 | PASS | - |
| T1_C_2 | C | T1 | 5+4+5+5 | 19 | PASS | - |
| T1_C_3 | C | T1 | 5+4+5+3 | 17 | PASS | .openspec-target |
| T2_A_1 | A | T2 | 5+5+5+5 | 20 | PASS | site-dev |
| T2_A_2 | A | T2 | 5+4+4+5 | 18 | PASS | site-dev |
| T2_A_3 | A | T2 | 5+5+5+5 | 20 | PASS | site-dev |
| T2_B_1 | B | T2 | 5+5+5+5 | 20 | PASS | site-dev |
| T2_B_2 | B | T2 | 5+4+4+5 | 18 | PASS | site-dev |
| T2_B_3 | B | T2 | 5+5+5+5 | 20 | PASS | site-dev |
| T2_C_1 | C | T2 | 5+4+4+5 | 18 | PASS | - |
| T2_C_2 | C | T2 | 5+5+5+5 | 20 | PASS | - |
| T2_C_3 | C | T2 | 5+4+5+5 | 19 | PASS | - |

## Medians

| task | A full | B domain-only | C root-only | A−B | B−C |
|---|---:|---:|---:|---:|---:|
| T1 | 17 | 19 | 17 | -2.0 | +2.0 |
| T2 | 20 | 20 | 19 | +0.0 | +1.0 |

Decision (pre-registered: keep larger set only if median ≥ smaller + 2.0 and gate pass count is not lower):
- T1: A (17) vs B (19): A fails → drop extra docs/config/README corpus. B (19) vs C (17): B−C = +2.0 → keep content domain skills.
- T2: A (20) vs B (20): A fails (0 < 2) → drop extra corpus. B (20) vs C (19): B−C = +1 < 2 → drop `site-dev`.
- Per-skill rule (0 eval opens and <5 historical opens) removes `openspec`, `arxiv-paper-digest`, `historical-narrative`, `media-cleanup`.
- Final kept skills: 12 of 22 tracked skills (see inventory.md).
