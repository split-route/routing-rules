#!/usr/bin/env bash
# Compiles the sing-box source rule-sets cmd/build wrote ($1/{geosite,geoip}/<tag>.json) into the
# publish tree ($2/sing-box/{geosite,geoip}/{geosite,geoip}-<tag>.srs), in parallel, with sing-box.
# Run it from the repo root after `go run ./cmd/build`.
set -euo pipefail
src=${1:-build/src}
tree=${2:-out/tree}
jobs=$(nproc 2>/dev/null || sysctl -n hw.ncpu)
rm -rf "$tree/sing-box"
mkdir -p "$tree/sing-box/geosite" "$tree/sing-box/geoip"

export TREE=$tree
find "$src" -name '*.json' -print0 | xargs -0 -P "$jobs" -n 1 sh -c '
  kind=$(basename "$(dirname "$1")")
  n=$(basename "${1%.json}")
  sing-box rule-set compile --output "$TREE/sing-box/$kind/$kind-$n.srs" "$1"' _

# Format version 1 only: Karing'"'"'s bundled core rejects version 2.
n=0
for f in "$tree"/sing-box/*/*.srs; do
  [ "$(head -c 4 "$f" | od -An -tx1 | tr -d ' \n')" = "53525301" ] || { echo "::error::$f is not rule-set format version 1"; exit 1; }
  n=$((n + 1))
done
[ "$n" -eq "$(find "$src" -name '*.json' | wc -l)" ] || { echo "::error::compiled $n rule-sets, expected one per source"; exit 1; }
echo "compiled $n .srs files"
