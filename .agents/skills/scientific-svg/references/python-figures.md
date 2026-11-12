# Python data figures

Quick reference for the matplotlib path described in `SKILL.md`. Quantitative
figures are reproducible artifacts, not screenshots.

## Start every script the same way

```python
import matplotlib
matplotlib.use("Agg")                      # renders without a display; no plt.show()
import matplotlib.pyplot as plt

plt.style.use(".agents/skills/scientific-svg/scripts/cv-figure.mplstyle")

from matplotlib import font_manager
CJK = ("PingFang SC", "Heiti SC", "Noto Sans CJK SC", "Noto Sans SC",
       "WenQuanYi Zen Hei", "Source Han Sans SC")
installed = {f.name for f in font_manager.fontManager.ttflist}
cjk = next((n for n in CJK if n in installed), None)
if cjk is None:
    raise RuntimeError("no CJK font; install fonts-noto-cjk (candidates: " + ", ".join(CJK) + ")")
plt.rcParams["font.sans-serif"] = [cjk, "DejaVu Sans"]
```

The style file already sets `pdf.fonttype: 42` (PDF text stays editable) and
`axes.unicode_minus: False` (CJK fonts lack U+2212).

## Physical width, not guessed size

| Target | Width | 300 dpi pixels |
| --- | --- | --- |
| single column | 89 mm | 1051 |
| double column | 183 mm | 2161 |
| slide half | 160 mm | 1890 |

```python
WIDTH_MM = 89
fig, ax = plt.subplots(figsize=(WIDTH_MM / 25.4, WIDTH_MM / 25.4 * 0.4))
...
fig.savefig("out/rtf.svg", format="svg")
fig.savefig("out/rtf.png", format="png", dpi=300)
```

Never enable `savefig.bbox: tight`: it crops the canvas and an 89 mm figure
leaves as ~77 mm (measured: 907 px instead of 1051 px).

## Curve with an error band

```python
ax.plot(t, mean, color="#0072B2", label="AvatarForcing")
ax.fill_between(t, mean - std, mean + std, color="#0072B2", alpha=0.18, linewidth=0)
ax.axhline(1.0, color="#D55E00", linestyle="--", linewidth=1.0, label="RTF = 1.0")
ax.set_xlabel("wall clock (s)"); ax.set_ylabel("RTF"); ax.legend(loc="best")
```

## Grouped bars

```python
x = range(len(labels)); w = 0.36
ax.bar([i - w/2 for i in x], af,    w, label="AvatarForcing", color="#0072B2")
ax.bar([i + w/2 for i in x], ditto, w, label="Ditto",        color="#D55E00")
ax.set_xticks(list(x)); ax.set_xticklabels(labels)
```

## Confusion matrix

```python
from matplotlib.colors import LinearSegmentedColormap
cm = [[812, 18], [31, 764]]                       # raw counts, not pre-normalised
ax.imshow(cm, cmap=LinearSegmentedColormap.from_list("blue", ["#ffffff", "#0072B2"]))
for i, row in enumerate(cm):
    for j, value in enumerate(row):
        ax.text(j, i, f"{value}", ha="center", va="center",
                color="white" if value > 800 else "#1e2b40")
```

A diverging color scale must be symmetric (`vmin=-vmax`) so zero sits in the
middle of the ramp.

## Declarative figures

When the same figure appears a second time, describe it in `figure.json` instead
of writing another script:

```bash
.venv/bin/python scripts/figure_spec.py --spec figure.json          # render
.venv/bin/python scripts/figure_spec.py --spec figure.json --dry-run
```

Supported `kind` values: `line`, `bar`, `matrix`, `heatmap`. Unknown keys,
missing data sources and out-of-set kinds exit non-zero with the offending key —
they never render a partial figure. Multi-panel compositions stay hand-written.

For `matrix` and `heatmap`, provide one long-form CSV with row names in
`x.field`, column names in `y.field`, and numbers in `value_field`. Every
combination of the observed rows and columns must be explicitly present:

```csv
row,col,value
a,x,1
a,y,0
b,x,0
b,y,2
```

Explicit zeros are preserved. Supplying only `a,x,1` and `b,y,2` fails with
`missing matrix cells: [('a', 'y'), ('b', 'x')]` and writes no SVG/PNG for that
figure. Missing observations are not zero; do not fabricate values to fill gaps.

## Symptoms and causes

| Symptom | Cause | Fix |
| --- | --- | --- |
| Figure exports narrower than requested | `savefig.bbox: tight` in the style | remove it; lay out with `tight_layout()` |
| Grid color or palette silently default | `#` starts a comment in `.mplstyle`; `#d9dee6` is parsed as empty | write values without `#` and read `rcParams` back in a test |
| CJK text becomes boxes | no CJK font installed | probe and raise, never fall back silently |
| PDF text not selectable | default Type 3 outlines | `pdf.fonttype: 42` |
| Numbers disagree with the report | data came from memory, not a file | commit the input, or record the exact re-run command |
