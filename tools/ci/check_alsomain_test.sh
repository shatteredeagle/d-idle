#!/usr/bin/env bash
# Offline test of the shared() helper of tools/ci/check.sh (card alsomain): a failing shared-state check is rerun on a main tree
# and reported as "also fails on main" or "only on this branch"; a passing check prints nothing and never makes the main tree.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
sh=$root/tools/ci/check.sh
helper=$(sed -n '/^main_tree=""$/,/^}$/p' "$sh"; sed -n '/^shared() {$/,/^}$/p' "$sh")
[ -n "$helper" ] || { echo "FAIL: could not cut shared() out of check.sh"; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bad" "$tmp/good"
printf '#!/bin/sh\nexit 1\n' >"$tmp/bad/chk"; printf '#!/bin/sh\nexit 0\n' >"$tmp/good/chk"; chmod +x "$tmp"/*/chk
run() { # <main dir> <cwd dir> -> output and exit code of: shared fake ./chk
  ALSOMAIN_DIR=$1 bash -c "fail=0; $helper
cd $2; shared fake ./chk; echo rc=\$? fail=\$fail"; }
out=$(run "$tmp/bad" "$tmp/bad"); echo "$out" | grep -q 'fake: also fails on main' && echo "$out" | grep -q 'fail=1' || { echo "FAIL: both sides: $out"; fail=1; }
out=$(run "$tmp/good" "$tmp/bad"); echo "$out" | grep -q 'fake: only on this branch' && echo "$out" | grep -q 'fail=1' || { echo "FAIL: branch only: $out"; fail=1; }
out=$(run "$tmp/bad" "$tmp/good"); [ "$out" = "rc=0 fail=0" ] || { echo "FAIL: pass case: $out"; fail=1; }
for n in cardstate docs_hygiene knobbudget pointercount literalcount; do grep -q "^shared $n " "$sh" || { echo "FAIL: $n not wrapped"; fail=1; }; done
[ $fail = 0 ] && echo "check_alsomain_test: ok"; exit $fail
