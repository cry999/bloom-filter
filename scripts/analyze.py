#!/usr/bin/env python3

import csv
import math
import statistics
import sys

T_CRITICAL_95 = {
    1: 12.706,
    2: 4.303,
    3: 3.182,
    4: 2.776,
    5: 2.571,
    6: 2.447,
    7: 2.365,
    8: 2.306,
    9: 2.262,
    10: 2.228,
    11: 2.201,
    12: 2.179,
    13: 2.160,
    14: 2.145,
    15: 2.131,
    16: 2.120,
    17: 2.110,
    18: 2.101,
    19: 2.093,
    20: 2.086,
    21: 2.080,
    22: 2.074,
    23: 2.069,
    24: 2.064,
    25: 2.060,
    26: 2.056,
    27: 2.052,
    28: 2.048,
    29: 2.045,
    30: 2.042,
}


def t_critical_95(sample_count: int) -> float:
    degrees_of_freedom = sample_count - 1
    if degrees_of_freedom < 1:
        return math.inf
    if degrees_of_freedom <= 30:
        return T_CRITICAL_95[degrees_of_freedom]

    # Critical values decrease as the degrees of freedom increase. Using the
    # value at the lower end of each range gives a conservative interval.
    if degrees_of_freedom <= 40:
        return T_CRITICAL_95[30]
    if degrees_of_freedom <= 60:
        return 2.021  # df=40
    if degrees_of_freedom <= 120:
        return 2.000  # df=60
    if degrees_of_freedom <= 1_000:
        return 1.980  # df=120
    return 1.962  # df=1,000; approaches 1.960 as df increases


def required_sample_count(sample_std: float, target_half_width: float) -> int:
    lo, hi = 2, 1_000
    while hi - lo > 1:
        x = (lo + hi) // 2

        m = t_critical_95(x) * sample_std / math.sqrt(x)
        if m > target_half_width:
            lo = x
        else:
            hi = x

    return hi


if len(sys.argv) < 2:
    print("Usage: python analyze.py <target csv>")
    sys.exit(1)
filename = sys.argv[1]

Key = tuple[int, int, int]

p: dict[Key, list[float]] = {}
t: dict[Key, float] = {}
with open(filename) as f:
    r = csv.reader(f)

    for l in r:
        k, m, n = map(int, l[0:3])
        key = (k, m, n)
        p.setdefault(key, []).append(float(l[6]))
        t[key] = float(l[7])


p_avg = {k: statistics.mean(v) for k, v in p.items()}
p_std = {k: statistics.stdev(v) if len(v) >= 2 else math.nan for k, v in p.items()}

conf_half_width = {
    k: t_critical_95(len(v)) * p_std[k] / math.sqrt(len(v)) for k, v in p.items()
}

for k, v in p.items():
    required = required_sample_count(p_std[k], 0.05)
    fix = str(required) if required - len(v) > 0 else "-"

    print(
        ",".join(
            [
                f"{k[0]}",  # n: 挿入されているデータ数
                f"{k[1]}",  # k: ハッシュ関数の数
                f"{k[2]}",  # m: ビット配列のサイズ
                f"{len(v)}",  # (n, k, m) に対するサンプル数
                f"{p_avg[k]:.6f}",  # 平均偽陽性率
                f"{p_std[k]:.6f}",  # 標準偏差
                f"{conf_half_width[k]:.6f}",  # 信頼区間の半幅
                f"{p_avg[k] - conf_half_width[k]:.6f}",  # 信頼区間の下限
                f"{p_avg[k] + conf_half_width[k]:.6f}",  # 信頼区間の上限
                f"{t[k]}",  # 偽陽性の理論値 (近似)
                fix,  # 必要なサンプル数が足りない場合はその数を表示、十分な場合は "-" を表示
            ]
        ),
    )
