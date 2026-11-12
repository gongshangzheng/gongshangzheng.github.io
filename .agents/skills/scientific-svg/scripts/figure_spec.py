#!/usr/bin/env python3
"""Render data figures from a declarative figure.json.

The declaration describes WHAT to draw (data sources, series, axes, output
names, physical width); this module does the drawing. Anything the schema cannot
express belongs in a hand-written script, not in a bigger schema -- see
references/figure-spec.md.

Usage:
    python3 figure_spec.py --spec figure.json [--dry-run]

Unknown keys, missing data sources and out-of-set `kind` values are errors: a
typo must fail loudly instead of silently producing a different figure.
Requires matplotlib (the shared `.venv` at the main checkout provides it).
"""
from __future__ import annotations

import argparse
import csv
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import figure_style as fs  # noqa: E402

TOP_KEYS = {"width_mm", "height_ratio", "output_dir", "figures"}
FIGURE_KEYS = {
    "id",
    "kind",
    "title",
    "x",
    "y",
    "series",
    "rolling_window",
    "hlines",
    "save",
    "value_field",
    "labels",
}
KINDS = {"line", "bar", "matrix", "heatmap"}


class SpecError(Exception):
    """Raised for every declaration mistake; never swallowed."""


def _reject_unknown(obj: dict, allowed: set[str], where: str) -> None:
    unknown = set(obj) - allowed
    if unknown:
        raise SpecError(f"{where}: unknown key(s) {sorted(unknown)}; allowed {sorted(allowed)}")


def _read_csv(path: Path) -> dict[str, list[str]]:
    if not path.is_file():
        raise SpecError(f"data source not found: {path}")
    with path.open(newline="", encoding="utf-8") as handle:
        reader = csv.DictReader(handle)
        columns: dict[str, list[str]] = {name: [] for name in reader.fieldnames or []}
        for row in reader:
            for name in columns:
                columns[name].append(row[name])
    return columns


def _floats(columns: dict[str, list[str]], field: str, where: str) -> list[float]:
    if field not in columns:
        raise SpecError(f"{where}: field '{field}' missing (have {sorted(columns)})")
    try:
        return [float(v) for v in columns[field]]
    except ValueError as error:
        raise SpecError(f"{where}: field '{field}' has a non-numeric value") from error


def _rolling(values: list[float], window: int) -> list[float]:
    if window <= 1:
        return values
    out: list[float] = []
    for i in range(len(values)):
        start = max(0, i - window + 1)
        chunk = values[start : i + 1]
        out.append(sum(chunk) / len(chunk))
    return out


def _axis_spec(spec: dict, key: str, where: str) -> tuple[str, str]:
    value = spec.get(key)
    if not isinstance(value, dict) or "field" not in value:
        raise SpecError(f"{where}: '{key}' must be {{'field': ..., 'label': ...}}")
    _reject_unknown(value, {"field", "label"}, f"{where}.{key}")
    return value["field"], value.get("label", value["field"])


def _series(spec: dict, where: str, base: Path) -> list[dict]:
    series = spec.get("series")
    if not isinstance(series, list) or not series:
        raise SpecError(f"{where}: 'series' must be a non-empty list")
    out = []
    for i, item in enumerate(series):
        if not isinstance(item, dict):
            raise SpecError(f"{where}.series[{i}]: must be an object")
        _reject_unknown(item, {"label", "source", "style"}, f"{where}.series[{i}]")
        if "source" not in item:
            raise SpecError(f"{where}.series[{i}]: 'source' is required")
        style = item.get("style", "primary")
        if style not in fs.COLORS:
            raise SpecError(f"{where}.series[{i}]: unknown style '{style}' (have {sorted(fs.COLORS)})")
        out.append(
            {
                "label": item.get("label", Path(item["source"]).stem),
                "path": base / item["source"],
                "style": style,
            }
        )
    return out


def _draw_line(ax, spec: dict, where: str, base: Path) -> None:
    x_field, x_label = _axis_spec(spec, "x", where)
    y_field, y_label = _axis_spec(spec, "y", where)
    window = int(spec.get("rolling_window", 0))
    for item in _series(spec, where, base):
        columns = _read_csv(item["path"])
        xs = _floats(columns, x_field, f"{where}:{item['label']}")
        ys = _floats(columns, y_field, f"{where}:{item['label']}")
        color = fs.COLORS[item["style"]]
        ax.plot(xs, ys, color=color, alpha=0.35, linewidth=0.7)
        if window > 1:
            ax.plot(xs, _rolling(ys, window), color=color, linewidth=1.8, label=f"{item['label']} (rolling mean)")
        else:
            ax.plot(xs, ys, color=color, linewidth=1.8, label=item["label"])
    for line in spec.get("hlines", []):
        _reject_unknown(line, {"y", "label", "kind"}, f"{where}.hlines[]")
        ax.axhline(
            float(line["y"]),
            color=fs.COLORS["secondary"] if line.get("kind") == "dashed" else fs.COLORS["ink"],
            linestyle="--" if line.get("kind") == "dashed" else "-",
            linewidth=1.0,
            label=line.get("label"),
        )
    ax.set_xlabel(x_label)
    ax.set_ylabel(y_label)


def _draw_bar(ax, spec: dict, where: str, base: Path) -> None:
    x_field, x_label = _axis_spec(spec, "x", where)
    y_field, y_label = _axis_spec(spec, "y", where)
    items = _series(spec, where, base)
    width = 0.8 / len(items)
    categories: list[str] = []
    for index, item in enumerate(items):
        columns = _read_csv(item["path"])
        categories = columns.get(x_field, [])
        values = _floats(columns, y_field, f"{where}:{item['label']}")
        offsets = [i + (index - (len(items) - 1) / 2) * width for i in range(len(values))]
        ax.bar(offsets, values, width, label=item["label"], color=fs.COLORS[item["style"]])
    ax.set_xticks(range(len(categories)))
    ax.set_xticklabels(categories)
    ax.set_xlabel(x_label)
    ax.set_ylabel(y_label)


def _matrix_values(spec: dict, where: str, base: Path) -> tuple[list[list[float]], dict]:
    items = _series(spec, where, base)
    if len(items) != 1:
        raise SpecError(f"{where}: matrix/heatmap needs exactly one series")
    columns = _read_csv(items[0]["path"])
    field = spec.get("value_field")
    if not field:
        raise SpecError(f"{where}: matrix/heatmap needs 'value_field'")
    rows: dict[str, dict[str, float]] = {}
    row_field, col_field = _axis_spec(spec, "x", where)[0], _axis_spec(spec, "y", where)[0]
    row_names_raw = columns.get(row_field, [])
    col_names_raw = columns.get(col_field, [])
    values_raw = columns.get(field, [])
    if not (len(row_names_raw) == len(col_names_raw) == len(values_raw)):
        raise SpecError(f"{where}: columns {row_field}, {col_field}, {field} have different lengths")
    for row_name, col_name, value in zip(row_names_raw, col_names_raw, values_raw, strict=True):
        rows.setdefault(row_name, {})[col_name] = float(value)
    col_names = sorted({c for entry in rows.values() for c in entry})
    row_names = sorted(rows)
    missing = [(r, c) for r in row_names for c in col_names if c not in rows[r]]
    if missing:
        raise SpecError(f"{where}: missing matrix cells: {missing}")
    matrix = [[rows[r][c] for c in col_names] for r in row_names]
    return matrix, {"rows": row_names, "cols": col_names}


def _draw_matrix(ax, spec: dict, where: str, base: Path) -> None:
    matrix, meta = _matrix_values(spec, where, base)
    from matplotlib.colors import LinearSegmentedColormap

    cmap = LinearSegmentedColormap.from_list("muted_blue", ["#ffffff", fs.COLORS["primary"]])
    peak = max(max(row) for row in matrix) or 1.0
    ax.imshow(matrix, cmap=cmap)
    for row_index, cells in enumerate(matrix):
        for col_index, value in enumerate(cells):
            ax.text(
                col_index,
                row_index,
                f"{value:g}",
                ha="center",
                va="center",
                color="white" if value > peak * 0.6 else fs.COLORS["ink"],
            )
    ax.set_xticks(range(len(meta["cols"])))
    ax.set_xticklabels(meta["cols"])
    ax.set_yticks(range(len(meta["rows"])))
    ax.set_yticklabels(meta["rows"])


def _draw_heatmap(ax, spec: dict, where: str, base: Path) -> None:
    matrix, meta = _matrix_values(spec, where, base)
    peak = max(abs(v) for row in matrix for v in row) or 1.0
    image = ax.imshow(matrix, cmap="RdBu_r", vmin=-peak, vmax=peak, aspect="auto")
    ax.figure.colorbar(image, ax=ax, fraction=0.046, pad=0.04)
    ax.set_xticks(range(len(meta["cols"])))
    ax.set_xticklabels(meta["cols"])
    ax.set_yticks(range(len(meta["rows"])))
    ax.set_yticklabels(meta["rows"])


DRAWERS = {
    "line": _draw_line,
    "bar": _draw_bar,
    "matrix": _draw_matrix,
    "heatmap": _draw_heatmap,
}


def render(spec_path: Path, dry_run: bool = False) -> list[Path]:
    spec_path = spec_path.resolve()
    try:
        spec = json.loads(spec_path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        raise SpecError(f"{spec_path}: invalid JSON ({error})") from error
    if not isinstance(spec, dict):
        raise SpecError(f"{spec_path}: top level must be an object")
    _reject_unknown(spec, TOP_KEYS, str(spec_path))
    if "width_mm" not in spec:
        raise SpecError(f"{spec_path}: 'width_mm' is required")

    base = spec_path.parent
    out_dir = (base / spec.get("output_dir", ".")).resolve()
    width_mm = float(spec["width_mm"])
    ratio = float(spec.get("height_ratio", 0.4))

    fs.use_style()
    fs.check_cjk_font()
    import matplotlib.pyplot as plt

    written: list[Path] = []
    figures = spec.get("figures")
    if not isinstance(figures, list) or not figures:
        raise SpecError(f"{spec_path}: 'figures' must be a non-empty list")

    for index, figure in enumerate(figures):
        where = f"{spec_path.name}:figures[{index}]"
        if not isinstance(figure, dict):
            raise SpecError(f"{where}: must be an object")
        _reject_unknown(figure, FIGURE_KEYS, where)
        kind = figure.get("kind")
        if kind not in KINDS:
            raise SpecError(f"{where}: kind must be one of {sorted(KINDS)}, got {kind!r}")
        figure_id = figure.get("id")
        if not figure_id:
            raise SpecError(f"{where}: 'id' is required")

        fig, ax = fs.figure(width_mm, aspect=ratio)
        if figure.get("title"):
            ax.set_title(figure["title"])
        DRAWERS[kind](ax, figure, where, base)
        if kind == "line":
            handles, _ = ax.get_legend_handles_labels()
            if handles:
                ax.legend(loc="best")
        fig.tight_layout()

        if dry_run:
            plt.close(fig)
            print(f"would render {figure_id} ({kind}) at {width_mm} mm")
            continue
        svg_path, png_path = fs.save(fig, out_dir / figure_id, width_mm=width_mm)
        plt.close(fig)
        written.extend([svg_path, png_path])
        print(f"rendered {svg_path} and {png_path}")
    return written


def main() -> int:
    parser = argparse.ArgumentParser(description="Render figures from figure.json")
    parser.add_argument("--spec", required=True, type=Path)
    parser.add_argument("--dry-run", action="store_true")
    args = parser.parse_args()
    try:
        render(args.spec, args.dry_run)
    except SpecError as error:
        print(f"Error: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
