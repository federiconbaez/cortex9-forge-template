#!/usr/bin/env bash
# Mutation gate for Go with gremlins, configured to be deterministic:
#   - gremlins pinned to GREMLINS_VERSION (checked against the binary)
#   - GOFLAGS=-count=1: without it the Go test cache feeds gremlins a stale
#     coverage profile and the mutant list changes from run to run
#   - one worker and a fixed timeout coefficient
#   - a fixed package list
# Efficacy = detected / (detected + lived), where detected = KILLED + TIMED OUT.
# A timeout (infinite loop under the mutant) is a detection; counting it as
# one also removes the only timing-dependent status, so a loaded machine can
# no longer flip a mutant between KILLED and TIMED OUT. NOT COVERED mutants
# are reported but not counted, as gremlins does.
# Fails if the efficacy of any package is below MIN_EFFICACY.
#
# Usage: mutation-go.sh [output-dir]      (default: go/.mutation)
# Env:   MIN_EFFICACY (default 85), GREMLINS_VERSION (default v0.5.1)
# Prints one line per package and a signature: the sha256 of the sorted
# "file:line:col:type status" list, which is what the stability script compares.
set -euo pipefail

min="${MIN_EFFICACY:-85}"
want="${GREMLINS_VERSION:-v0.5.1}"
out="${1:-.mutation}"
# sim: only the files written for this template (checker, KV model, recorder,
# explorer). The scheduler, fault plan, network, trace, rng and clock files are
# adapted from cortex9-simtest-harness and are not mutation-gated here.
packages=(internal/domain internal/app internal/adapters/filestore sim)
sim_excludes=(-E 'scheduler\.go' -E 'faults\.go' -E 'network\.go' -E 'trace\.go' -E 'rng\.go' -E 'time\.go' -E 'errors\.go' -E 'ports\.go')

root="$(git rev-parse --show-toplevel)"
cd "$root/go"
mkdir -p "$out"

bin="$(command -v gremlins || true)"
[ -n "$bin" ] || { echo "mutation-go: gremlins not found (go install github.com/go-gremlins/gremlins/cmd/gremlins@$want)" >&2; exit 1; }
have="$(go version -m "$bin" | awk '$1 == "mod" && $2 == "github.com/go-gremlins/gremlins" {print $3}')"
[ "$have" = "$want" ] || { echo "mutation-go: gremlins is $have, expected $want" >&2; exit 1; }

export GOFLAGS="-count=1"
status=0
for p in "${packages[@]}"; do
  name="$(echo "$p" | tr / -)"
  json="$out/$name.json"
  extra=()
  [ "$p" = sim ] && extra=("${sim_excludes[@]}")
  gremlins unleash --workers 1 --timeout-coefficient 5 "${extra[@]}" -o "$json" "./$p" >"$out/$name.log" 2>&1 || {
    echo "mutation-go: gremlins failed on $p (see $out/$name.log)" >&2; status=1; continue; }
  python3 - "$json" "$p" "$min" <<'PY' || status=1
import hashlib, json, sys
d = json.load(open(sys.argv[1]))
minimum = float(sys.argv[3])
norm = {"KILLED": "DETECTED", "TIMED OUT": "DETECTED"}
rows = sorted(f"{f['file_name']}:{m['line']}:{m['column']}:{m['type']} {norm.get(m['status'], m['status'])}"
              for f in d['files'] for m in f['mutations'])
sig = hashlib.sha256("\n".join(rows).encode()).hexdigest()[:16]
count = {}
for r in rows:
    st = r.split(' ', 1)[1]
    count[st] = count.get(st, 0) + 1
detected, lived = count.get("DETECTED", 0), count.get("LIVED", 0)
eff = 100.0 * detected / (detected + lived) if detected + lived else 100.0
print(f"{sys.argv[2]}: efficacy {eff:.2f}% detected {detected} lived {lived} "
      f"not-covered {count.get('NOT COVERED', 0)} total {len(rows)} signature {sig}")
if eff < minimum:
    print(f"mutation-go: {sys.argv[2]} efficacy {eff:.2f}% is below the threshold {minimum}", file=sys.stderr)
    sys.exit(1)
PY
done
exit "$status"
