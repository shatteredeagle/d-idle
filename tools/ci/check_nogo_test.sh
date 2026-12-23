#!/usr/bin/env bash
# Offline test of the go-less path of tools/ci/check.sh (card gatemarkers): with no go on PATH a go-only check prints one
# visible SKIPPED line and the summary counts it, instead of skipping silently. Runs the real skip/summary helpers and the
# real areas block, cut out of check.sh (a whole check.sh run takes minutes); the Windows block is asserted from the source.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
sh=$root/tools/ci/check.sh
bin=$(mktemp -d); trap 'rm -rf "$bin"' EXIT
for t in bash; do ln -s "$(command -v $t)" "$bin/$t"; done
helpers=$(sed -n '/^skipped=0$/,/^summary()/p' "$sh"); areas=$(sed -n '/^# --- areas manifest/,/^# --- contracts/p' "$sh")
[ -n "$helpers" ] && [ -n "$areas" ] || { echo "FAIL: could not cut the blocks out of check.sh"; exit 1; }
out=$(PATH=$bin bash -c "fail=0; bad() { echo \"FAIL: \$*\"; fail=1; }; $helpers
$areas
summary; exit \$fail" 2>&1); rc=$?
[ "$rc" = 0 ] || { echo "FAIL: go-less run failed (rc $rc)"; fail=1; }
printf '%s\n' "$out" | grep -q '^SKIPPED: areas manifest vs lanes.tsv (go is not on PATH)$' || { echo "FAIL: no SKIPPED line"; fail=1; }
printf '%s\n' "$out" | grep -q '^1 check(s) SKIPPED: go is not on PATH' || { echo "FAIL: no SKIPPED count in the summary"; fail=1; }
grep -q 'else skip "windows-check' "$sh" || { echo "FAIL: windows-check has no skip branch"; fail=1; }
[ -z "$(PATH=$bin bash -c "skipped=0; $helpers
summary")" ] || { echo "FAIL: summary prints with nothing skipped"; fail=1; }
[ $fail = 0 ] && echo "check_nogo_test: ok"; exit $fail
