#!/usr/bin/env python3

import csv
import math
import re
import statistics
from pathlib import Path

import matplotlib.pyplot as plt
import numpy as np
from matplotlib import axes

fig, ax = plt.subplot_mosaic([["exp1", "exp2"], ["exp3", "exp4"]])
fig.set_size_inches(14, 10)


def file_not_found(ax: axes.Axes, exp: int, path: Path) -> None:
    ax.text(
        0.5,
        0.5,
        f"run: ./scripts/experiment.sh {exp} > {path}",
        ha="center",
        va="center",
        wrap=True,
    )
    ax.set_title(f"exp {exp}")
    ax.set_axis_off()


def plot_exp1(ax: axes.Axes) -> None:
    filename = Path("output/analyze-1.csv")
    if not filename.exists():
        file_not_found(ax, 1, filename)
        return

    x: list[int] = []
    y: list[float] = []
    e: list[float] = []
    t: list[float] = []
    m = 0
    r = 0.00
    with filename.open() as f:
        for l in csv.reader(f):
            m = int(l[1])
            r = int(l[2]) / int(l[1])
            x.append(int(l[0]))
            y.append(float(l[4]))
            e.append(float(l[6]))
            t.append(float(l[9]))

    ax.plot(x, t, color="red", label="asymptotic theoretical rate", linestyle=":")
    ax.errorbar(x, y, yerr=e, fmt="o", color="black", capsize=4, label="observed mean")

    k_opt = math.log(2) / r
    ax.axvline(k_opt, color="blue", label="optimal k", linestyle="--")

    ax.set_xlabel("k")
    ax.set_ylabel("false positive rate [%]")
    ax.set_title(f"exp 1 [m = {m}, r = {r:.2f}]")
    ax.legend()


def plot_exp2(ax: axes.Axes) -> None:
    filename = Path("output/analyze-2.csv")
    if not filename.exists():
        file_not_found(ax, 2, filename)
        return

    x: dict[int, list[int]] = {}
    y: dict[int, list[float]] = {}
    e: dict[int, list[float]] = {}
    m = 0
    with filename.open() as f:
        for l in csv.reader(f):
            m = int(l[1])
            r = int(l[2]) * 100 // int(l[1])
            x.setdefault(r, []).append(int(l[0]))
            y.setdefault(r, []).append(float(l[4]))
            e.setdefault(r, []).append(float(l[6]))

    for r in sorted(x.keys()):
        ax.errorbar(
            x[r],
            y[r],
            yerr=e[r],
            marker="o",
            capsize=3,
            label=f"r = {r / 100}",
        )

    ax.set_xlabel("k")
    ax.set_ylabel("false positive rate [%]")
    ax.set_title(f"exp 2 [m = {m}]")
    ax.legend()


# 実験 3
def plot_exp3(ax: axes.Axes) -> None:
    filename = Path("output/analyze-3.csv")
    if not filename.exists():
        file_not_found(ax, 3, filename)
        return

    x: list[int] = []
    y: list[float] = []
    e: list[float] = []
    t: float = 0.0
    with filename.open() as f:
        for l in csv.reader(f):
            x.append(int(l[1]))
            y.append(float(l[4]))
            e.append(float(l[6]))
            t = float(l[9])

    # 理論値の描画
    k, r = 7, 0.10
    rx = np.logspace(
        np.log10(min(x)),
        np.log10(max(x)),
        200,
    )
    ry = (1 - (1 - 1 / rx) ** (k * r * rx)) ** k * 100
    ax.plot(rx, ry, color="blue", label="finite-size theoretical rate", linestyle="--")
    ax.axhline(t, color="red", label="asymptotic theoretical rate", linestyle=":")

    # 実験値の描画
    ax.errorbar(x, y, yerr=e, fmt="o", color="black", capsize=10)
    ax.set_title(f"exp 3 [r = {r:.2f}, k = {k}]")
    ax.set_xlabel("m")
    ax.set_xscale("log")
    ax.set_ylabel("false positive rate [%]")
    ax.grid(True)
    ax.legend()


def plot_exp4(ax: axes.Axes) -> None:
    filename = Path("output/result-4.txt")
    if not filename.exists():
        file_not_found(ax, 4, filename)
        return

    pattern = re.compile(
        r"^BenchmarkBloomFilterOptimalParameters/"
        r"r=(?P<r>[^/]+)/k=(?P<k>\d+)/"
        r"(?P<operation>.+)-\d+\s+\d+\s+"
        r"(?P<ns>[0-9.]+)\s+ns/op"
    )
    samples: dict[tuple[float, int, str], list[float]] = {}
    with filename.open() as f:
        for line in f:
            match = pattern.match(line)
            if match is None:
                continue
            key = (
                float(match.group("r")),
                int(match.group("k")),
                match.group("operation"),
            )
            samples.setdefault(key, []).append(float(match.group("ns")))

    if not samples:
        raise ValueError(f"no benchmark results found in {filename}")

    operations = ("Add", "MaybeContains/Present", "MaybeContains/Absent")
    labels = {
        "Add": "Add",
        "MaybeContains/Present": "lookup (present)",
        "MaybeContains/Absent": "lookup (absent)",
    }
    for operation in operations:
        rows = sorted(
            (r, k, values) for (r, k, op), values in samples.items() if op == operation
        )
        x = [r for r, _, _ in rows]
        y = [statistics.mean(values) for _, _, values in rows]
        error = [
            2.776 * statistics.stdev(values) / math.sqrt(len(values))
            if len(values) >= 2
            else 0.0
            for _, _, values in rows
        ]
        ax.errorbar(x, y, yerr=error, marker="o", capsize=4, label=labels[operation])

    conditions = sorted({(r, k) for r, k, _ in samples})
    ax.set_xscale("log")
    ax.set_xticks(
        [r for r, _ in conditions],
        [f"{r:g}\n(k={k})" for r, k in conditions],
    )
    ax.set_xlabel("r = n / m")
    ax.set_ylabel("time [ns/op]")
    ax.set_title("exp 4 [n = 100000]")
    ax.grid(True)
    ax.legend()


plot_exp1(ax["exp1"])
plot_exp2(ax["exp2"])
plot_exp3(ax["exp3"])
plot_exp4(ax["exp4"])

fig.tight_layout()
fig.savefig("output/experiments.png", dpi=200)
if "agg" not in plt.get_backend().lower():
    plt.show()
