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
- For data plots, this skill is not the tool: write the plot with the repository's own Python toolchain, then come back here only to place the resulting SVG in a multi-panel composition. Journal dimensions, honest axes, and quantitative color scales follow the target venue's requirements, not this file. This is background for diagrams, not a prerequisite for ordinary SVG authoring.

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

## Revising an existing figure

Read [editing existing diagrams](references/editing-existing.md) when revising scientific figures. It covers state semantics, consistent comparison panels, renderer-specific glyph/subscript checks, and staged replacement without losing editable sources.

## Review the result

Render the SVG/PDF/PNG and view it at the intended paper width. Check arrow routing, alignment, formula size and baseline, clipping, superscripts, glyphs, and label legibility. `inspect` validates a deliberately restricted static SVG subset; it does not certify layout, scientific accuracy, accessible reading order, font availability, or compatibility with every editor. Preserve source SVG, original formula fragments, generated `.tex`, and composition JSON with the final export.
