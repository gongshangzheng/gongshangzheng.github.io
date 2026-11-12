---
name: scientific-svg
description: Draw and edit scientific SVG figures, model architectures, method diagrams, and multi-panel compositions; insert LaTeX equations as vector paths and export PDF/PNG. Use for SVG authoring, formula placement, editable vector figures, or SVG export problems. For quantitative statistical plots, use the repository's normal plotting toolchain instead; this skill covers vector figure composition.
---

# Scientific SVG

Create a real, editable SVG source and inspect the exported figure. Prefer native SVG geometry for architecture and method diagrams; do not replace requested vector artwork with AI-generated bitmaps.

## Choose the path

- Draw diagram shapes, connections, labels, panels, and annotations directly in SVG. Read [the SVG and LaTeX guide](references/svg-latex.md) for geometry, typography, composition, and formula choices.
- Use `scripts/svg_tools.py formula` to turn a trusted LaTeX math fragment into self-contained vector glyphs. Keep the generated `.tex` alongside the SVG; paths preserve appearance but are not editable equation text.
- Use `compose` for multi-panel figures or inserting formula SVGs. It inlines source SVGs, namespaces IDs and local references, and rejects missing references and out-of-canvas placements.
- Use `inspect` before export and `export --backend ...` for PDF/PNG. Missing dependencies and conversion warnings are errors, not permission to switch engines or remove formulas.
- For data plots (metric curves, bars, confusion matrices, heatmaps), use the Python path in [Python data figures](#python-data-figures) below: same shared style, physical width, SVG + PNG. Hand-drawing axes is wrong, and so is shipping an unreproducible bitmap.

## Run the tools

Use an available Python 3.11+ interpreter; commands below assume the working directory is this skill folder. The CLI accepts absolute input/output paths. `doctor` reports dependencies without installing anything. Export resolves a backend automatically: `cairosvg` when its package is installed, otherwise `inkscape`, otherwise `rsvg-convert`; pass `--backend` to force one. Every other operation uses the standard library plus the named executables.

```bash
python3 scripts/svg_tools.py doctor
python3 scripts/svg_tools.py prepare /path/new-figure-directory
python3 scripts/svg_tools.py formula --input /path/equation.txt --output /path/equation.svg
python3 scripts/svg_tools.py compose --spec /path/composition.json --output /path/figure.svg
python3 scripts/svg_tools.py inspect /path/figure.svg
python3 scripts/svg_tools.py export /path/figure.svg --backend cairosvg --output /path/figure.pdf --width-mm 89
python3 scripts/svg_tools.py export /path/figure.svg --backend cairosvg --output /path/preview.png --width-mm 89 --dpi 300
```

Every output must be new; overwrites are refused. Formula conversion supports math fragments with `amsmath`/`amssymb`, not complete documents, custom preambles, TikZ, PSTricks, or external images. It explicitly skips PostScript specials because this route is for pure math. Use only trusted TeX: `-no-shell-escape` is not an isolation boundary. The commands do not make network requests, but TeX/font tooling may have its own local configuration.

`prepare` creates a new directory with an editable encoder/decoder SVG, a math fragment, and a composition JSON. Run `formula` to produce `equation.svg` there, then `compose` to build the figure. No cloud service or API key is needed. See the guide for the tested local CairoSVG invocation and limitations of importing third-party SVG.

## Python data figures

Axes, ticks, colorbars and legends come from the data. Use matplotlib, not SVG.

Non-negotiables:

- **Script committed.** The plotting script lives next to the figure or under `scripts/`; small inputs (a few hundred KB of CSV/JSON) are committed too. Script present but input missing is not reproducible.
- **Shared style.** Start with `matplotlib.use("Agg")` and `plt.style.use("scripts/cv-figure.mplstyle")`. Never set font sizes, line widths or hex colors per script. Take colors from the Okabe-Ito palette (`#0072B2 #D55E00 #009E73 #CC79A7 #E69F00 #56B4E9 #F0E442 #000000`).
- **Width first.** `figsize=(WIDTH_MM / 25.4, WIDTH_MM / 25.4 * ratio)`; single column 89 mm, double 183 mm, slides ~160 mm. Export `.svg` plus `.png` at 300 dpi (89 mm at 300 dpi is 1051 px).
- **No tight bbox.** `savefig.bbox: tight` crops the canvas, so an 89 mm figure silently exports at ~77 mm. Use `fig.tight_layout()` or `layout="constrained"`.
- **CJK labels.** Probe the font list (`PingFang SC`, `Heiti SC`, `Noto Sans CJK SC`, `Noto Sans SC`, `WenQuanYi Zen Hei`, `Source Han Sans SC`) and raise if none is installed instead of printing tofu boxes.
- **Declarative when repeated.** For the second figure of the same family, describe it in `figure.json` and render with `scripts/figure_spec.py` (see [references/python-figures.md](references/python-figures.md)). Anything the schema cannot express stays hand-written.
- **Style changes are repo-wide.** Editing `cv-figure.mplstyle` means re-rendering every affected figure in the same commit.

Setup (one environment, at the repository's main checkout): `uv venv .venv --python 3.13 && uv pip install matplotlib`, then run everything with `.venv/bin/python`. Tests: `.venv/bin/python -m pytest scripts/test_figure_style.py -q`.

## Revising an existing figure

Read [editing existing diagrams](references/editing-existing.md) when revising scientific figures. It covers state semantics, consistent comparison panels, renderer-specific glyph/subscript checks, and staged replacement without losing editable sources.

## Review the result

Render the SVG/PDF/PNG and view it at the intended paper width. Check arrow routing, alignment, formula size and baseline, clipping, superscripts, glyphs, and label legibility. `inspect` validates a deliberately restricted static SVG subset; it does not certify layout, scientific accuracy, accessible reading order, font availability, or compatibility with every editor. Preserve source SVG, original formula fragments, generated `.tex`, and composition JSON with the final export.
