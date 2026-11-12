"""Tests for the shared figure helpers.

Run with the main checkout's environment:

    .venv/bin/python -m pytest .agents/skills/report-figures/scripts/test_figure_style.py -q
"""
import struct

import pytest

figure_style = pytest.importorskip(
    "figure_style",
    reason="figure_style must sit next to this test (same directory)",
)


@pytest.fixture(scope="module", autouse=True)
def _style():
    figure_style.use_style()


def test_mm_to_inch_is_exact():
    assert figure_style.mm_to_inch(25.4) == 1.0
    assert figure_style.mm_to_inch(89) == pytest.approx(3.5039, abs=1e-4)


def test_figure_width_follows_requested_millimetres():
    fig, _ = figure_style.figure(89)
    try:
        assert fig.get_size_inches()[0] * 25.4 == pytest.approx(89, abs=1e-6)
        assert fig.get_size_inches()[1] * 25.4 == pytest.approx(89 * 0.4, abs=1e-6)
    finally:
        fig.clear()


def test_save_writes_vector_and_bitmap_with_expected_pixel_width(tmp_path):
    fig, ax = figure_style.figure(89)
    ax.plot([0, 1], [0, 1])
    svg_path, png_path = figure_style.save(fig, tmp_path / "curve", width_mm=89, dpi=300)
    fig.clear()

    assert svg_path.suffix == ".svg" and svg_path.stat().st_size > 0
    assert "<svg" in svg_path.read_text(encoding="utf-8")[:2000]

    header = png_path.read_bytes()[:33]
    width = struct.unpack(">I", header[16:20])[0]
    # 89 mm at 300 dpi is 1051.18 px; matplotlib rounds to whole pixels.
    assert width == pytest.approx(89 / 25.4 * 300, abs=2)


def test_save_refuses_to_overwrite(tmp_path):
    fig, ax = figure_style.figure(89)
    ax.plot([0, 1], [1, 0])
    figure_style.save(fig, tmp_path / "dup", width_mm=89)
    fig.clear()

    fig2, ax2 = figure_style.figure(89)
    ax2.plot([0, 1], [0, 1])
    with pytest.raises(FileExistsError, match="refusing to overwrite"):
        figure_style.save(fig2, tmp_path / "dup", width_mm=89)
    fig2.clear()


def test_save_rejects_figure_that_is_not_the_requested_width(tmp_path):
    import matplotlib.pyplot as plt

    fig, _ = plt.subplots(figsize=(10, 4))  # 254 mm wide, not 89 mm
    with pytest.raises(ValueError, match="mm wide but"):
        figure_style.save(fig, tmp_path / "wrong", width_mm=89)
    plt.close(fig)


def test_check_cjk_font_fails_loudly_when_no_candidate_exists(monkeypatch):
    monkeypatch.setattr(figure_style, "available_fonts", lambda: {"DejaVu Sans"})
    with pytest.raises(RuntimeError, match="no CJK font found"):
        figure_style.check_cjk_font()


def test_check_cjk_font_uses_installed_candidate(monkeypatch):
    import matplotlib

    monkeypatch.setattr(figure_style, "available_fonts", lambda: {"Noto Sans CJK SC"})
    assert figure_style.check_cjk_font() == "Noto Sans CJK SC"
    assert matplotlib.rcParams["font.sans-serif"][0] == "Noto Sans CJK SC"


def test_style_file_actually_applies_its_values():
    """Guards the mplstyle parsing traps: '#' starts a comment, so a colour value
    written as `#d9dee6` is silently emptied, and `cycler(color: [...])` is not
    valid syntax. Both failures are only visible by reading rcParams back."""
    import matplotlib

    figure_style.use_style()
    assert matplotlib.rcParams["grid.color"] == "#d9dee6"
    assert matplotlib.rcParams["axes.prop_cycle"].by_key()["color"][0] == "#0072B2"
    assert matplotlib.rcParams["font.size"] == 9.0
    assert matplotlib.rcParams["pdf.fonttype"] == 42
    assert matplotlib.rcParams["savefig.bbox"] is None, (
        "savefig.bbox must not be 'tight': it crops the canvas and breaks the"
        " physical-width contract"
    )
