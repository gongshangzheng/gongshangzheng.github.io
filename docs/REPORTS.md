# Reports — direct links and the reports directory

Reports are rich HTML pages authored under `src/reports/<slug>/index.html`.
Use `.agents/skills/site-report/SKILL.md` for report writing and verification, and the global
`report-figures` skill for diagram and plot production. The current report builder requires
`index.html` as its entry point. Reports build to `public/reports/<slug>/index.html`, are publicly accessible by URL and listed at `/reports/`. They never appear on the home page, posts list, RSS feed, taxonomy pages,
search index (`search-index.json`), post index, post graph, or sitemap. `_template/` and any
dot/underscore-prefixed directory under `src/reports/` is skipped by the build.

## Where reports live

```
src/reports/
  _template/                     ← frontmatter and component examples (never built)
    index.html
    arch.example.svg
  2026-12-09-cyberverse-dpo-duplex/
    index.html                   ← one page per report; the directory name is the slug
    assets/                      ← report-local figures (optional)
      margin-gap.png
      arch.svg
```

URL after build: `/reports/<slug>/`. Because the base template sets `<base href="/">`,
all relative URLs resolve from the site root.

## How they are linked

`lib/reports.js` also builds a directory index at `public/reports/index.html` (`/reports/`):
newest first by frontmatter `date`, each entry linking to `reports/<slug>/` with its `title`,
date, and `description`, rendered through the same page template as articles. The index is
link-only exactly like the reports themselves — it is generated only by `buildReports`, is not
added to `config.json` nav, and never enters the home page, posts list, RSS, taxonomy, search
index, or post graph; reach it by direct link (`/reports/`), and it shows「暂无报告」when no
report exists yet.

Distribute direct links, e.g.
`https://gongshangzheng.github.io/reports/2026-12-09-cyberverse-dpo-duplex/`.
An article may link to a report with a plain `<a href="reports/<slug>/">…</a>`;
reports may link back to articles the same way (`posts`/slugs still resolve because
reports run the full body pipeline, including `[[slug]]` xrefs).

## How to add one

1. For a new report, create `src/reports/<YYYY-MM-DD-topic>/index.html` using the frontmatter from `src/reports/_template/index.html`. Choose or combine body fragments from [the site-report templates](../.agents/skills/site-report/templates/). Replace all writing prompts; do not copy the demo assets. A short brief uses the same build as a long research report. Worker notes remain intermediate material.
2. Edit `index.html`: frontmatter (`title`, `description`, `date`, `toc: true`,
   `mathjax: true` only when the page really has math), hero fields, body.
3. Figures: prefer site media (`media/images/<topic>/fig.webp` — gets WebP variants,
   srcset, width/height automatically). For report-local files use
   `reports/<slug>/assets/fig.png` and write `width`/`height` yourself — that folder is
   copied verbatim, not converted or registered anywhere.
4. Architecture diagrams: static `.drawio.svg` via `<img>` is the offline-safe baseline
   for multi-module system architectures, multi-stage dataflows, and streaming timelines
   (authored via `report-figures` `drawio_tools.py`, keeping `.spec.json` and
   `.drawio.svg` in `assets/` or `media/images/`). For other diagram types, reserve Mermaid
   for simple linear flows, sequences, and Gantt charts, and reserve `three.js`
   (`data-threejs-demo`) for 3D geometric, spatial, or pose interactive demos. When
   comparing prior papers whose original figures exist in WeKnora assets or `media/`,
   embed those figures directly. At build time, the image pipeline skips WebP conversion
   and `srcset` generation for SVG (`IMAGE_EXT` excludes it), while still measuring SVG
   dimensions (`DIMENSION_EXT` includes `svg`) so `width` and `height` injection works.
5. `node build.js` — the report is picked up automatically; no registration anywhere.

## Optional mechanisms (load only when used)

Reports reuse the article pipeline's on-demand mechanism injection
(`config.json` → `shortcode_deps` plus the MathJax/Prism gates in
`lib/generators/articles.js`). There is no report-specific loader. A mechanism
loads only when the built page contains its marker:

| Mechanism    | Author writes                                   | Detected marker |
|--------------|--------------------------------------------------|-----------------|
| Mermaid      | `{{< mermaid >}}…{{< /mermaid >}}` or `<div class="mermaid">` | `class="mermaid"` |
| three.js     | `<div data-threejs-demo="reports/<slug>/assets/demo/index.html">` | `data-threejs-demo=` |
| functionplot | `{{< functionplot … >}}`                          | `data-functionplot` |
| jsxgraph     | `{{< jsxgraph … >}}`                              | `data-jsxgraph` |
| draw.io      | `<div data-drawio="…svg">`                        | `data-drawio=` |
| JSON Canvas  | `<div data-json-canvas="…canvas">`                | `data-json-canvas=` |
| docpage PDF  | `{{< docpage … >}}`                               | `data-docpage-pdf=` |
| post graph   | `{{< post-graph … >}}`                            | `data-post-graph` |
| MathJax      | `mathjax: true` **and** `$$…$$` in the body       | both required |
| Prism        | a fenced code block with `language-`              | `<pre><code class="language-…">` |
| CSS modules  | `css_modules: [name]` frontmatter                 | list in frontmatter |

To add a new mechanism, append an entry to `shortcode_deps` in `config.json`
(`detect` strings against the built HTML; optional `css` / `js` local files under
`assets/`, optional `cdn` scripts). Both articles and reports pick it up with no
further wiring. Tests in `tests/reports.test.js` pin the contract: a report page
without markers must reference none of the heavy scripts, and a page with a
marker gets exactly the registry entry's assets.

### draw.io interactive viewer

`data-drawio="<url to .drawio or .drawio.svg>"` loads `viewer-static.min.js` from
the diagrams.net CDN and renders an interactive viewer via `assets/js/drawio-init.js`
(`GraphViewer.createViewerForContainer`). If the CDN or its API is unavailable, the
element falls back to a static `<img>` with the same URL (or `data-drawio-fallback`),
so the diagram is never lost offline. Prefer the plain static `<img>` for reports;
use the interactive viewer only when zoom/layer-collapse is needed.

### JSON Canvas (.canvas)

JSON Canvas is the Obsidian open canvas format (`{nodes, edges}`, nodes of type
`text | file | link | group`). Use it under `assets/` when a report needs free-form
layout, references to site files, or a board that readers can continue editing in
Obsidian. Outside those specialized boards, select diagram formats by role: static
`.drawio.svg` via `<img>` is the baseline for multi-module system architecture diagrams,
Mermaid is for simple linear prose flows and sequences, and `three.js`
(`data-threejs-demo`) is for 3D geometric, spatial, or pose interactive demos.

`<div data-json-canvas="reports/<slug>/assets/board.canvas"></div>` loads
`assets/js/jsoncanvas-runtime.js` (only on pages with the marker). The runtime
fetches the `.canvas` JSON and renders it with a small framework-free renderer
(Node/`<noscript>` counterpart: `lib/canvas/jsoncanvas.js`, spliced into the runtime
at author time):

- **text** nodes render Markdown (build-time pre-render uses Node `marked`; the
  runtime re-renders with its own minimal styled output);
- **file** nodes show an image thumbnail when the file is an image
  (site-relative `media/...` or report-local `reports/<slug>/assets/...`),
  otherwise a filename badge;
- **link** nodes render as clickable cards;
- **group** nodes render a labelled dashed container behind the nodes;
- **edges** render as bézier curves with arrowheads, honoring
  `fromSide`/`toSide`, with their `label` at the midpoint.

If the fetch or JSON parse fails, the container shows「画布无法渲染，下载原始文件」with
the `.canvas` download link. At build time `lib/reports.js` pre-renders the same
SVG (with the site's `marked`) and injects it **inside** `<noscript>` together
with a readable outline (nodes/edges as text), so no-JS readers still see the
canvas and its contents.

## Excluded from article discovery — enforced

`src/reports/` is walked only by `lib/reports.js` (called from `build.js` right after
`buildSlides`). `collectPosts`, the posts page, taxonomy pages, feeds, search index,
post index and post-graph DB all read `src/pages/` only, so a report cannot leak into
any of them. `tests/reports.test.js` builds a fixture report and asserts the output
exists while the home page, posts index, feed.xml, search index, post index and the
whole rest of `public/` contain neither its title nor its path.
