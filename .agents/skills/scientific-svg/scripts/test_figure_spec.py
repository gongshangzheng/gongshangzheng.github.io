"""Regression checks for matrix data integrity, using real CSVs and the CLI."""
import json
import subprocess
import sys
from pathlib import Path

import pytest

import figure_spec


SCRIPT = Path(__file__).with_name("figure_spec.py")


def matrix_spec(tmp_path, kind, rows):
    (tmp_path / "data.csv").write_text("row,col,value\n" + rows, encoding="utf-8")
    figure = {
        "id": "matrix-output",
        "kind": kind,
        "x": {"field": "row"},
        "y": {"field": "col"},
        "value_field": "value",
        "series": [{"source": "data.csv"}],
    }
    path = tmp_path / "figure.json"
    path.write_text(json.dumps({"width_mm": 89, "figures": [figure]}), encoding="utf-8")
    return path, figure


@pytest.mark.parametrize("kind", ["matrix", "heatmap"])
def test_cli_rejects_missing_cells_without_writing_output(tmp_path, kind):
    path, _ = matrix_spec(tmp_path, kind, "a,x,1\nb,y,2\n")
    result = subprocess.run(
        [sys.executable, str(SCRIPT), "--spec", str(path)],
        capture_output=True, text=True, timeout=30, check=False,
    )
    assert result.returncode == 1, result.stdout + result.stderr
    assert "missing matrix cells" in result.stderr
    assert "('a', 'y')" in result.stderr
    assert "('b', 'x')" in result.stderr
    assert not (tmp_path / "matrix-output.svg").exists()
    assert not (tmp_path / "matrix-output.png").exists()


def test_complete_matrix_preserves_explicit_zero(tmp_path):
    _, figure = matrix_spec(tmp_path, "matrix", "a,x,1\na,y,0\nb,x,0\nb,y,2\n")
    values, labels = figure_spec._matrix_values(figure, "figure", tmp_path)
    assert values == [[1.0, 0.0], [0.0, 2.0]]
    assert labels == {"rows": ["a", "b"], "cols": ["x", "y"]}


@pytest.mark.parametrize("kind", ["matrix", "heatmap"])
def test_complete_matrix_cli_writes_both_outputs(tmp_path, kind):
    path, _ = matrix_spec(tmp_path, kind, "a,x,1\na,y,0\nb,x,0\nb,y,2\n")
    result = subprocess.run(
        [sys.executable, str(SCRIPT), "--spec", str(path)],
        capture_output=True, text=True, timeout=30, check=False,
    )
    assert result.returncode == 0, result.stdout + result.stderr
    assert "<svg" in (tmp_path / "matrix-output.svg").read_text(encoding="utf-8")
    assert (tmp_path / "matrix-output.png").read_bytes().startswith(b"\x89PNG\r\n\x1a\n")
