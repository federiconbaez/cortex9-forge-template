#!/usr/bin/env bash
# Runs the Go mutation gate N times and checks that every run produced the
# same per-package result (same mutants, same statuses, same signature).
# Usage: mutation-go-stability.sh [runs]   (default 3)
set -uo pipefail
runs="${1:-3}"
root="$(git rev-parse --show-toplevel)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
for i in $(seq 1 "$runs"); do
  "$root/scripts/mutation-go.sh" "$tmp/run$i" >"$tmp/summary$i.txt" 2>"$tmp/err$i.txt" || { echo "run $i failed:"; cat "$tmp/err$i.txt"; cat "$tmp/summary$i.txt"; exit 1; }
  echo "run $i:"; sed 's/^/  /' "$tmp/summary$i.txt"
done
for i in $(seq 2 "$runs"); do
  if ! diff -q "$tmp/summary1.txt" "$tmp/summary$i.txt" >/dev/null; then
    echo "UNSTABLE: run 1 and run $i differ" >&2
    diff "$tmp/summary1.txt" "$tmp/summary$i.txt" >&2
    exit 1
  fi
done
echo "STABLE: $runs runs produced identical results"
