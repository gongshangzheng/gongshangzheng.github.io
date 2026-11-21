# Tool sources — 2026-11-16

## Magpie

Official: https://usemagpie.ai/zh/ ; https://github.com/yetone/magpie . README retrieved via GitHub API. MIT project. Image: https://usemagpie.ai/img/picker-dark.png (`site/public/img/picker-dark.png` in official repository); official model-picker screenshot, converted to WebP without content edits.

Verified: local conversion between Responses, Chat Completions, Anthropic Messages and Gemini; per-agent model selection; routing groups and intent routing; usage/cost/cache observation; desktop, CLI and TUI; macOS/Windows/Linux. Masking is OFF by default; rules may miss values; inspect output and do not promise perfect privacy. Subscription reuse is an advertised feature, subject to provider terms.

Comparison boundary: CC Switch official README https://github.com/farion1231/cc-switch also offers a local proxy, protocol conversion, failover and usage tools; do not present those as exclusive Magpie features. Describe Magpie's advanced routing/observation/privacy workflow as the reason to consider it.

## cmux

Official: https://cmux.com/ ; https://github.com/manaflow-ai/cmux . Native macOS terminal using libghostty; vertical workspaces, splits, notification hooks/OSC, browser, CLI and socket. Notification status requires a supported signal/hook, not arbitrary semantic understanding.

Image: https://cmux.com/_next/static/immutable/media/landing-image.1y26igml71ekg.png ; official landing screenshot, converted to WebP. Project identifies itself as GPL-licensed; image cited as official product-interface illustration, not independently relicensed.

## Herdr

Official: https://herdr.dev/ ; https://herdr.dev/tui ; https://github.com/herdrdev/herdr-app ; https://github.com/herdrdev/herdr . Apache 2.0 projects. TUI and App are separate clients with separate backends and do not share sessions. App agents run in herdr-core; app closure preserves running processes, host reboot does not. App status uses OSC 7501. Mac Apple silicon, Linux x86_64/arm64, Windows x86_64. SSH machine access.

Image: https://herdr.dev/showcase/herdrdev-herdr-layout-examples-code-a517a6b7-tile.webp ; official Herdrdev Code layout in https://herdr.dev/layouts/herdrdev/code/ . It illustrates the App, not TUI. Source commit 0ec967640bf854ffb839e9af06c1e0c328bc9815, layout code/layouts/code.json. Original WebP retained.

## Scope and execution

The earlier draft-disposition item 6.1 belongs to the previous publication round and remains pending. The user's explicit approval starts the independent section 7 increment; this increment does not change that draft or imply its approval.

The original material-collection subagent `/root/tool_sources` failed with upstream authentication/service errors and supplied no usable evidence. All facts above were checked by the primary agent against the official pages.

## Validation

- `node lib/lint-html.js src/pages/agent-tutorial.html`: pass.
- All citation keys resolve to `.sources`; all three new media files exist and were visually inspected. Built HTML contains one image per tool with dimensions 880×1110, 3840×2224 and 960×600.
- `node build.js`: pass; `node tests/run.js`: 232/232 pass.
- `openspec validate agent-tutorial --strict`: pass.
- Impeccable desktop 1280×800: 35 findings; one primary line-length warning selects the pre-existing product-collage caption. Remaining findings are pre-existing inline-code contrast and reference wrapping advisories. No selector points to the added sections.
- Impeccable mobile 390×844: 33 advisories, no primary findings.
- Reports: `/tmp/agent-tutorial-impeccable.json`, `/tmp/agent-tutorial-impeccable-mobile.json`; test log `/tmp/agent-tutorial-tests.log`; build log `/tmp/agent-tutorial-build.log`.
- No commit or push performed. Existing unrelated dirty work preserved.

Independent reviewer `/root/article_review` also failed with an upstream authentication error and produced no review. Task 7.5 remains unchecked. Primary-agent source comparison and mechanical validation are complete; later checks were executed before this upstream failure was delivered, and remain recorded as actual completed evidence rather than implying a passed review gate.
