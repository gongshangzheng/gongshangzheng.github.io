---
name: openspec
description: OpenSpec CLI entry point for this project. Use when the user asks for OpenSpec work, where a change stands, or what to do next; read openspec/config.yaml and openspec/changes/<name>/ first, then use the openspec CLI.
allowed-tools: Bash(openspec:*)
---

# OpenSpec

Project state lives in `openspec/specs/` (current behavior) and `openspec/changes/<name>/` (planned changes, Org artifacts). Read `openspec/config.yaml` for project artifact rules and `openspec list --json` for active changes.

Common commands:

```bash
openspec list --json
openspec status --change "<name>" --json
openspec instructions <artifact> --change "<name>" --json
openspec task list --change "<name>"
openspec task next --start --change "<name>" --json
openspec validate <name> --strict
openspec archive <name>
```

- Content changes (articles, paper notes, reports, courses): follow `.agents/skills/blog-rules/references/openspec-gate.md` and use the templates in `.agents/skills/blog-rules/templates/content-change/`.
- For other changes, use the standard proposal/design/specs/tasks flow.
- Never create Markdown task checkboxes; use the Org task CLI.
