"""Thin matplotlib helpers shared by repository data figures.

Deliberately small: it loads the shared style, resolves a CJK font, sizes a
figure from a physical width in millimetres, and saves the SVG+PNG pair. It is
NOT a plotting DSL -- call matplotlib directly so everything matplotlib can do
stays available.

Typical use:

    import figure_style as fs
    fs.use_style()
    fs.check_cjk_font()
    fig, ax = fs.figure(89)            # single-column width, 89 mm
    ax.plot(x, y, color=fs.COLORS["primary"], label="AvatarForcing")
    fs.save(fig, "out/rtf-burst", width_mm=89)

Requires matplotlib; the import is confined to the functions so this module
still imports (and byte-compiles) where matplotlib is absent.
"""
from __future__ import annotations

from pathlib import Path

STYLE_PATH = Path(__file__).with_name("cv-figure.mplstyle")

# Okabe-Ito palette: distinguishable under deuteranopia and protanopia.
CYCLE = (
    "#0072B2",
    "#D55E00",
    "#009E73",
    "#CC79A7",
    "#E69F00",
    "#56B4E9",
    "#F0E442",
    "#000000",
)
COLORS = {
    "primary": CYCLE[0],
    "secondary": CYCLE[1],
    "tertiary": CYCLE[2],
    "quaternary": CYCLE[3],
    "highlight": CYCLE[4],
    "accent": CYCLE[5],
    "muted": CYCLE[6],
    "ink": CYCLE[7],
}

# Ordered by how likely they are to exist on the rendering machine.
CJK_CANDIDATES = (
    "PingFang SC",
    "Heiti SC",
    "Songti SC",
    "Noto Sans CJK SC",
    "Noto Sans SC",
    "Source Han Sans SC",
    "WenQuanYi Zen Hei",
    "Arial Unicode MS",
)


def mm_to_inch(mm: float) -> float:
    """Convert a physical width or height in millimetres to inches."""
    return float(mm) / 25.4


def use_style() -> None:
    """Force the non-interactive backend and load the shared style file."""
    import matplotlib

    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    plt.style.use(str(STYLE_PATH))


def available_fonts() -> set[str]:
    """Return the family names the font manager can actually resolve."""
    from matplotlib import font_manager

    return {font.name for font in font_manager.fontManager.ttflist}


def check_cjk_font(required: bool = True) -> str | None:
    """Make the first installed CJK font the sans-serif default.

    Raises RuntimeError when ``required`` and no candidate is installed: a
    missing font renders labels as tofu boxes, which is worse than failing.
    """
    import matplotlib

    fonts = available_fonts()
    for name in CJK_CANDIDATES:
        if name in fonts:
            matplotlib.rcParams["font.sans-serif"] = [name, "DejaVu Sans"]
            return name
    if required:
        raise RuntimeError(
            "no CJK font found; install one of "
            + ", ".join(CJK_CANDIDATES)
            + " (Debian/Ubuntu: fonts-noto-cjk) instead of rendering tofu boxes"
        )
    return None


def figure(width_mm: float, height_mm: float | None = None, aspect: float = 0.4):
    """Create a figure whose width is a physical size in millimetres."""
    import matplotlib.pyplot as plt

    width = mm_to_inch(width_mm)
    height = mm_to_inch(height_mm) if height_mm is not None else width * aspect
    return plt.subplots(figsize=(width, height))


def save(fig, path, width_mm: float | None = None, dpi: int = 300):
    """Write ``<path>.svg`` and ``<path>.png``; never overwrite an existing pair.

    ``width_mm`` asserts the figure really is the requested physical width, so a
    wrong figsize fails here instead of in the printed document.
    """
    target = Path(path)
    if target.suffix in {".svg", ".png"}:
        target = target.with_suffix("")
    svg_path = target.with_suffix(".svg")
    png_path = target.with_suffix(".png")

    if width_mm is not None:
        actual_mm = float(fig.get_size_inches()[0]) * 25.4
        if abs(actual_mm - float(width_mm)) > 0.5:
            raise ValueError(
                f"figure is {actual_mm:.1f} mm wide but {width_mm} mm was requested;"
                " build it with figure_style.figure(width_mm) instead of figsize"
            )

    existing = [p for p in (svg_path, png_path) if p.exists()]
    if existing:
        raise FileExistsError(
            "refusing to overwrite "
            + ", ".join(str(p) for p in existing)
            + "; delete the file or choose another name"
        )

    target.parent.mkdir(parents=True, exist_ok=True)
    fig.savefig(svg_path, format="svg")
    fig.savefig(png_path, format="png", dpi=dpi)
    return svg_path, png_path
