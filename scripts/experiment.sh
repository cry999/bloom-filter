#!/usr/bin/env bash

set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir" || exit 1

M=(
  "1000"
  "10000"
  "100000"
  "1000000"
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

SEED_MAX=10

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
  local m="100000"
  local r="10"
  local n="$((m * r / 100))"
  for k in "${K[@]}"; do
    local seed
    for ((seed=1; seed <= SEED_MAX; seed++)); do
      go run ./cmd/exp -k="$k" -m="$m" -n="$n" -q="$Q" -seed="$seed"
    done
  done
}

# exp 2
# m を固定して、r と k を r に対する最適な k の近辺で変化させる。
# (r, k) の最適値を探る。
exp2() {
  local m="100000"
  for i in "${!R[@]}"; do
    local r="${R[i]}"
    local n="$((m * r / 100))"
    local k_opt="${K_OPT[i]}"
    for k in $(seq $(or_one $((k_opt - 2))) $((k_opt + 2))); do
      local seed
      for ((seed=1; seed <= SEED_MAX; seed++)); do
        go run ./cmd/exp -k="$k" -m="$m" -n="$n" -q="$Q" -seed="$seed"
      done
    done
  done
}

# exp 3
# r を固定して、m を変化させる。
# r に依存していて 、m に依存しないことを確認する。
exp3() {
  local r="10"
  local k_opt="${K_OPT[1]}"

  for m in "${M[@]}"; do
    n="$((m * r / 100))"

    local seed_max
    if [[ "$m" -eq "${M[0]}" ]]; then
      # seed_max=180
      seed_max=20
    elif [[ "$m" -eq "${M[1]}" ]]; then
      # seed_max=20
      seed_max=10
    else
      seed_max=$SEED_MAX
    fi

    local seed
    for ((seed=1; seed <= seed_max; seed++)); do
      go run ./cmd/exp -k="$k_opt" -m="$m" -n="$n" -q="$Q" -seed="$seed"
    done
  done
}

case "${1:-}" in
  1) exp1 ;;
  2) exp2 ;;
  3) exp3 ;;
  4) go test -run '^$' -bench BenchmarkBloomFilterOptimalParameters -benchmem -count=5 ;;
  *) echo "Usage: $0 {1|2|3|4}" ;;
esac
