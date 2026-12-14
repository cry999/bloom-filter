#!/usr/bin/env bash

set -euo pipefail

M=(
  "100"
  "1000"
  "10000"
  "100000"
)
# n / m のパーセント表示
R=(
  "5"
  "10"
  "20"
  "50"
  "100"
  "200"
  "500"
)
K=($(seq 1 16))
# r ごとの k の最適値
# 理論値は k = log(2) / r で計算できて以下のようになる
# (r=0.05) k=13.862943611198904
# (r=0.10) k=6.931471805599452
# (r=0.20) k=3.465735902799726
# (r=0.50) k=1.3862943611198906
# (r=1.00) k=0.6931471805599453
# (r=2.00) k=0.34657359027997264
# (r=5.00) k=0.13862943611198905
K_OPT=(
  "14"
  "7"
  "3"
  "1"
  "1"
  "1"
  "1"
)
Q="1_000_000"

SEED=($(seq 1 10))

or_one() {
  local n="$1"
  if [[ "$n" -lt 0 ]]; then
    echo "1"
  else
    echo "$n"
  fi
}

# exp 1
# r, m を固定して、k を変化させる。
# k の最適値を探る。
exp1() {
  m="100000"
  r="10"
  n="$((m * r / 100))"
  for k in "${K[@]}"; do
    for seed in "${SEED[@]}"; do
      go run ./cmd/exp -k="$k" -m="$m" -n="$n" -q="$Q" -seed="$seed"
    done
  done
}

# exp 2
# m を固定して、r と k を r に対する最適な k の近辺で変化させる。
# (r, k) の最適値を探る。
exp2() {
  m="100000"
  for i in "${!R[@]}"; do
    r="${R[i]}"
    n="$((m * r / 100))"
    k_opt="${K_OPT[i]}"
    for k in $(seq $(or_one $((k_opt - 2))) $((k_opt + 2))); do
      for seed in "${SEED[@]}"; do
        go run ./cmd/exp -k="$k" -m="$m" -n="$n" -q="$Q" -seed="$seed"
      done
    done
  done
}

# exp 3
# r を固定して、m を変化させる。
# r に依存していて 、m に依存しないことを確認する。
exp3() {
  r="10"
  for m in "${M[@]}"; do
    n="$((m * r / 100))"
    k_opt="${K_OPT[1]}"
    for k in $(seq $(or_one $((k_opt - 2))) $((k_opt + 2))); do
      for seed in "${SEED[@]}"; do
        go run ./cmd/exp -k="$k" -m="$m" -n="$n" -q="$Q" -seed="$seed"
      done
    done
  done
}

case "${1:-}" in
  1) exp1 ;;
  2) exp2 ;;
  3) exp3 ;;
  4) go test -bench BenchmarkBloomFilterOptimalParameters -benchmem -count=5 ;;
  *) echo "Usage: $0 {1|2|3|4}" ;;
esac
