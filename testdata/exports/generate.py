# Copyright 2026 Vlad-Andrei Minciunescu
# SPDX-License-Identifier: Apache-2.0

import matplotlib

matplotlib.use("svg")

import matplotlib.pyplot as plt

SALT = "svgsanitize"
QUARTERS = ["Q1", "Q2", "Q3", "Q4"]


def save(figure, name):
    figure.savefig(name + ".svg", format="svg", metadata={"Date": None})
    plt.close(figure)


def bar_chart():
    figure, axes = plt.subplots(figsize=(3, 2))
    axes.bar(QUARTERS, [3, 5, 4, 7], color="#3b6fb6", hatch="//", edgecolor="white")
    axes.set_title("Orders")
    return figure


def line_chart():
    figure, axes = plt.subplots(figsize=(3, 2))
    axes.plot([1, 2, 3, 4], [2, 3, 5, 4], marker="o", color="#b63b6f", label="this year")
    axes.plot([1, 2, 3, 4], [1, 2, 2, 3], marker="s", linestyle="--", color="#6f6f6f", label="last year")
    axes.legend()
    axes.grid(True, alpha=0.3)
    return figure


def heatmap():
    figure, axes = plt.subplots(figsize=(2, 2))
    axes.imshow([[0, 1, 2], [3, 4, 5], [6, 7, 8]], cmap="viridis")
    axes.set_xticks([])
    axes.set_yticks([])
    return figure


with plt.rc_context({"svg.hashsalt": SALT}):
    save(bar_chart(), "matplotlib-bar-chart")
    save(heatmap(), "matplotlib-heatmap")

with plt.rc_context({"svg.hashsalt": SALT, "svg.fonttype": "none"}):
    save(line_chart(), "matplotlib-line-chart-text")
