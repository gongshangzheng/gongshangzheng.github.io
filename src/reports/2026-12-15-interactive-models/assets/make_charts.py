import os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import matplotlib.dates as mdates
from matplotlib import font_manager as fm
from datetime import date

STYLE = os.path.expanduser("~/.agents/skills/report-figures/scripts/cv-figure.mplstyle")
if os.path.exists(STYLE):
    plt.style.use(STYLE)

for name in ["PingFang SC", "Heiti SC", "Hiragino Sans GB", "Noto Sans CJK SC", "Arial Unicode MS"]:
    try:
        fm.findfont(name, fallback_to_default=False)
        plt.rcParams["font.family"] = name
        break
    except Exception:
        continue
else:
    raise RuntimeError("No CJK font found")
plt.rcParams["axes.unicode_minus"] = False

BLUE, ORANGE, GREEN, PURPLE = "#0072B2", "#D55E00", "#009E73", "#CC79A7"

events = [
    (date(2024, 2, 5), "Genie 1（生成式交互环境）", "blue"),
    (date(2024, 8, 27), "GameNGen（DOOM 扩散引擎）", "orange"),
    (date(2024, 10, 31), "Oasis（Minecraft 实时世界）", "orange"),
    (date(2024, 12, 4), "Genie 2（可玩 3D 环境）", "blue"),
    (date(2025, 6, 20), "Matrix-Game / Hunyuan-GameCraft", "green"),
    (date(2025, 8, 5), "Genie 3（720p · 24 FPS）", "blue"),
    (date(2025, 8, 18), "Matrix-Game 2.0（25 FPS · 开源）", "green"),
    (date(2025, 12, 16), "WorldPlay（长期几何一致性）", "purple"),
    (date(2026, 2, 2), "Causal Forcing（因果蒸馏）", "green"),
    (date(2026, 4, 10), "Matrix-Game 3.0（720p 长时记忆）", "green"),
    (date(2026, 6, 10), "Oasis 3（物理 AI · API）", "orange"),
    (date(2026, 8, 30), "Matrix-Game 3.5（patch memory）", "green"),
    (date(2026, 10, 20), "Matrix-Game 4.0（引擎 + 渲染）", "green"),
    (date(2026, 10, 27), "Genie 4（原生音频与对话）", "blue"),
]
colors = {"blue": BLUE, "orange": ORANGE, "green": GREEN, "purple": PURPLE}

fig, ax = plt.subplots(figsize=(183 / 25.4, 183 / 25.4 * 0.62))
ys = list(range(len(events)))
for y, (d, label, c) in zip(ys, events):
    ax.plot([date(2023, 10, 1), d], [y, y], color="#e2e8f0", lw=1.0, zorder=1)
    ax.scatter([d], [y], s=34, color=colors[c], zorder=3)
ax.set_yticks(ys)
ax.set_yticklabels([e[1] for e in events], fontsize=7.4)
ax.invert_yaxis()
ax.set_xlim(date(2023, 10, 1), date(2027, 2, 1))
ax.xaxis.set_major_locator(mdates.MonthLocator(bymonth=[1, 4, 7, 10]))
ax.xaxis.set_major_formatter(mdates.DateFormatter("%Y-%m"))
ax.tick_params(axis="x", labelsize=7, rotation=30)
ax.spines[["top", "right"]].set_visible(False)
ax.grid(axis="x", color="#e2e8f0", lw=0.6)
ax.set_axisbelow(True)
fig.tight_layout()
for ext in ["svg", "png"]:
    fig.savefig(f"timeline.{ext}", dpi=300, bbox_inches="tight")
plt.close(fig)

years = ["2022", "2023", "2024", "2025", "2026"]
iwm = [0, 1, 5, 16, 93]
ivg = [1, 2, 3, 15, 44]
fig, ax = plt.subplots(figsize=(183 / 25.4, 183 / 25.4 * 0.40))
x = range(len(years)); w = 0.38
b1 = ax.bar([i - w/2 for i in x], iwm, w, color=BLUE, label="interactive world model")
b2 = ax.bar([i + w/2 for i in x], ivg, w, color=ORANGE, label="interactive video generation")
for bars in (b1, b2):
    for b in bars:
        h = b.get_height()
        ax.annotate(str(int(h)), (b.get_x() + b.get_width()/2, h), textcoords="offset points", xytext=(0, 2), ha="center", fontsize=7)
ax.set_xticks(list(x)); ax.set_xticklabels(years, fontsize=8)
ax.set_ylim(0, 104)
ax.set_ylabel("arXiv 匹配条目数", fontsize=8)
ax.legend(fontsize=7, frameon=False, loc="upper left")
ax.spines[["top", "right"]].set_visible(False)
ax.tick_params(axis="y", labelsize=7.5)
fig.tight_layout()
for ext in ["svg", "png"]:
    fig.savefig(f"arxiv_growth.{ext}", dpi=300, bbox_inches="tight")
plt.close(fig)
print("ok")
