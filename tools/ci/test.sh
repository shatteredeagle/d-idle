#!/usr/bin/env bash
# Blocking test run: everything except the quarantined tests (tools/ci/flaky.txt), then each quarantined
# test is run and retried once; it only fails the build if it fails twice.
# Usage: tools/ci/test.sh   (env: PKGS=./..., PAR=4, SHARD=I/N)
# SHARD=I/N runs only shard I of N (tools/ci/shard.py: deterministic, weight-balanced; CI job test-go, card citestsplit).
# The quarantine retries run in shard 1 only, so a quarantined test is not run N times.
set -u
cd "$(dirname "$0")/../.."
pkgs="${PKGS:-./...}"; par="${PAR:-4}"
retries=1
if [ -n "${SHARD:-}" ]; then
  case "$SHARD" in [0-9]*/[0-9]*) ;; *) echo "bad SHARD=$SHARD (want I/N)"; exit 2 ;; esac
  pkgs=$(python3 -I tools/ci/shard.py "${SHARD%/*}" "${SHARD#*/}") || { echo "FAIL: shard.py $SHARD"; exit 2; }
  [ -n "$pkgs" ] || { echo "shard $SHARD is empty"; exit 2; }
  [ "${SHARD%/*}" = 1 ] || retries=0
fi
names=$(grep -v '^\s*#' tools/ci/flaky.txt | awk -F'\t' 'NF>=3{print $1}' | paste -sd'|')
fail=0
if [ -n "$names" ]; then
  go test -short -count=1 -p "$par" -skip "^($names)\$" $pkgs || fail=1
else
  go test -short -count=1 -p "$par" $pkgs || fail=1
fi
if [ -n "$names" ] && [ "$retries" = 1 ]; then
  # tab-separated: name, package
  while IFS=$'\t' read -r name pkg _; do
    case "$name" in ''|'#'*) continue ;; esac
    [ -n "${pkg:-}" ] || pkg=./...
    go test -short -count=1 -run "^$name\$" "$pkg" && continue
    echo "flaky $name failed, retrying once"
    go test -short -count=1 -run "^$name\$" "$pkg" || { echo "FAIL: flaky test $name failed twice"; fail=1; }
  done < tools/ci/flaky.txt
fi
exit $fail
