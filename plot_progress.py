"""Draws progress.png from results.tsv. Needs matplotlib."""
import csv
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.ticker import FuncFormatter

HERE = Path(__file__).parent
INK, MUTED, GREEN = "#191919", "#666666", "#008a17"

with open(HERE / "results.tsv", newline="") as f:
    rows = list(csv.DictReader(f, delimiter="\t"))
points = [(i, float(r["test_ms"]), r) for i, r in enumerate(rows) if r["status"] != "crash"]
kept = [p for p in points if p[2]["status"] == "keep"]
discarded = [p for p in points if p[2]["status"] == "discard"]

fig, ax = plt.subplots(figsize=(16, 8))
ax.set_yscale("log")
ax.scatter([p[0] for p in discarded], [p[1] for p in discarded],
           c="#a3a29c", s=50, zorder=4, label="Discarded", edgecolors="white", linewidths=1)
ax.scatter([p[0] for p in kept], [p[1] for p in kept],
           c=GREEN, s=75, zorder=4, label="Kept", edgecolors="white", linewidths=1.5)
# Carry the best time on to the last experiment.
ax.step([p[0] for p in kept] + [len(rows) - 1], [p[1] for p in kept] + [kept[-1][1]],
        where="post", color=GREEN, linewidth=2, alpha=0.7, zorder=3, label="Running best")

for i, ms, r in kept:
    name = r["description"].split(" (")[0]
    ax.annotate(f"{name}, {ms:,.0f} ms" if ms >= 1 else f"{name}, {ms:.3f} ms", (i, ms),
                textcoords="offset points", xytext=(6, 7), fontsize=10, color=INK,
                rotation=30 if i else 0, rotation_mode="anchor", ha="left", va="bottom")

ax.set_title(f"Sorting autoresearch: {len(rows)} runs, {len(kept) - 1} improvements over the baseline",
             fontsize=15, color=INK)
ax.set_xlabel("Experiment # (0 = baseline)", fontsize=12, color=INK)
ax.set_ylabel("TestSort50000Numbers time, ms (log scale, lower is better)", fontsize=12, color=INK)
ax.yaxis.set_major_formatter(FuncFormatter(lambda v, _: f"{v:,.0f}" if v >= 1 else f"{v:g}"))
ax.yaxis.set_minor_locator(plt.NullLocator())
ax.set_xticks(range(0, len(rows), 2))
ax.set_xlim(-0.6, len(rows) + 1.5)
ax.set_ylim(0.01, 100_000)
ax.tick_params(colors=MUTED, labelsize=11)
ax.grid(True, alpha=0.2)
ax.set_axisbelow(True)
for side in ("top", "right"):
    ax.spines[side].set_visible(False)
ax.legend(loc="upper right", fontsize=11, frameon=False)

fig.savefig(HERE / "progress.png", dpi=150, bbox_inches="tight", facecolor="white")
print("Saved progress.png")
