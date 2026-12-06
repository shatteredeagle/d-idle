#!/bin/bash
# Writes MIRROR_FACTS.json at the repo root: what git says about this tree NOW, for a lab that mirrors the tree without .git
# (tools/labmac.sh run, tools/labwin.sh run; card mirrorfacts, docs/process/run-labels.md "Mirrors without .git").
#   tools/mirrorfacts.sh [--out FILE]     prints one summary line on stderr; exit 4 when git cannot answer
# Fields: commit (HEAD), clean (git status --porcelain empty, untracked files count), on_main (HEAD is an ancestor of origin/main after a
# fetch; false when the fetch fails), register_hash (sha256 of the sorted "sha256  path" lines of data/seeds/heldout.json and
# heldout.d/*.json; internal/scenario.RegisterHash computes the same), facts_hash (sha256 of "commit|clean|on_main|register_hash").
# It never claims clean or on_main it did not see. The file is gitignored (it must not dirty the tree) and sent to the mirror explicitly.
set -u
repo=$(cd "$(dirname "$0")/.." && pwd); cd "$repo" || exit 2
out=$repo/MIRROR_FACTS.json
[ "${1:-}" = --out ] && out=${2:?--out FILE}
commit=$(git rev-parse HEAD 2>/dev/null) || { echo "mirrorfacts: not a git checkout" >&2; exit 4; }
st=$(git status --porcelain 2>/dev/null) || { echo "mirrorfacts: git status failed" >&2; exit 4; }
clean=false; [ -z "$st" ] && clean=true
on_main=false
if git fetch -q origin 2>/dev/null && git merge-base --is-ancestor "$commit" origin/main 2>/dev/null; then on_main=true; fi
reg=$(for f in data/seeds/heldout.json data/seeds/heldout.d/*.json; do [ -f "$f" ] && sha256sum "$f"; done | LC_ALL=C sort -k2 | sha256sum | cut -d' ' -f1)
fh=$(printf '%s|%s|%s|%s' "$commit" "$clean" "$on_main" "$reg" | sha256sum | cut -d' ' -f1)
tmp=$out.tmp.$$
printf '{"version":1,"commit":"%s","clean":%s,"on_main":%s,"register_hash":"%s","facts_hash":"%s"}\n' "$commit" "$clean" "$on_main" "$reg" "$fh" > "$tmp" && mv "$tmp" "$out" || { rm -f "$tmp"; exit 4; }
echo "mirrorfacts: ${commit:0:12} clean=$clean on_main=$on_main register=${reg:0:12}" >&2
