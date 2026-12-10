# Reports — link-only pages

Reports are rich HTML pages the bot (tortor) publishes under `src/reports/<slug>/index.html`
(or `.md`). They build to `public/reports/<slug>/index.html` and are reachable **only by
direct link** — they never appear on the home page, posts list, RSS feed, taxonomy pages,
search index (`search-index.json`), post index, post graph, or sitemap. `_template/` and any
dot/underscore-prefixed directory under `src/reports/` is skipped by the build.

## Where reports live

```
src/reports/
  _template/                     ← copy this directory to start a new report (never built)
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

1. `cp -r src/reports/_template src/reports/<YYYY-MM-DD-topic>`
2. Edit `index.html`: frontmatter (`title`, `description`, `date`, `toc: true`,
   `mathjax: true` only when the page really has math), hero fields, body.
3. Figures: prefer site media (`media/images/<topic>/fig.webp` — gets WebP variants,
   srcset, width/height automatically). For report-local files use
   `reports/<slug>/assets/fig.png` and write `width`/`height` yourself — that folder is
   copied verbatim, not converted or registered anywhere.
4. Architecture diagrams: static SVG is the baseline — a `.drawio.svg` (draw.io export
   with embedded XML) or plain `.svg` is referenced with a normal `<img
   src="media/images/.../arch.svg">`. The image pipeline never converts SVG to WebP
   (`IMAGE_EXT` excludes it) and never attaches srcset to it; dimensions are still
   measured (`DIMENSION_EXT` includes svg) so width/height injection works.
5. `node build.js` — the report is picked up automatically; no registration anywhere.

## Optional mechanisms (load only when used)

Reports reuse the article pipeline's on-demand mechanism injection
(`config.json` → `shortcode_deps` plus the MathJax/Prism gates in
`lib/generators/articles.js`). There is no report-specific loader. A mechanism
loads only when the built page contains its marker:

| Mechanism    | Author writes                                   | Detected marker |
|--------------|--------------------------------------------------|-----------------|
| Mermaid      | `{{< mermaid >}}…{{< /mermaid >}}` or `<div class="mermaid">` | `class="mermaid"` |
| three.js     | `<div data-threejs-demo="assets/demos/x/index.html">` | `data-threejs-demo=` |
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
`text | file | link | group`). Use it when a report needs free-form layout, references to
site files, or a canvas the reader can keep editing in Obsidian. For the canonical
flow/relation diagrams in prose, mermaid remains the default — a `.canvas` under
`assets/` is the escape hatch, not the default.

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

## Never listed — enforced

`src/reports/` is walked only by `lib/reports.js` (called from `build.js` right after
`buildSlides`). `collectPosts`, the posts page, taxonomy pages, feeds, search index,
post index and post-graph DB all read `src/pages/` only, so a report cannot leak into
any of them. `tests/reports.test.js` builds a fixture report and asserts the output
exists while the home page, posts index, feed.xml, search index, post index and the
whole rest of `public/` contain neither its title nor its path.
