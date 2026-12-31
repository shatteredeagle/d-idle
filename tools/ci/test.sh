#!/usr/bin/env bash
# Blocking test run: everything except the quarantined tests (tools/ci/flaky.txt), then each quarantined
# test is run and retried once; it only fails the build if it fails twice.
# Usage: tools/ci/test.sh   (env: PKGS=./..., PAR=4, SHARD=I/N)
# PKGS is the scope printed by tools/ci/ciscope.py as go_pkgs (go list style, space separated); unset means the whole repo.
# SHARD=I/N runs only shard I of N (tools/ci/shard.py: deterministic, weight-balanced; CI job test-go, card citestsplit).
# Precedence (card ciscope): scope first, then shard the in-scope packages (shard.py --only); a shard that gets none exits 0.
# The quarantine retries run in shard 1 only, so a quarantined test is not run N times.
set -u
cd "$(dirname "$0")/../.."
pkgs="${PKGS:-./...}"; par="${PAR:-4}"
retries=1
if [ -n "${PKGS:-}" ] && [ "$PKGS" != "./..." ]; then
  # drop build-tag-only packages (tools/rigs/*): go test on one fails with 'build constraints exclude all Go files'; before shard.py --only
  pkgs=$(python3 -I tools/ci/ciscope.py --filter $PKGS) || { echo "FAIL: ciscope --filter"; exit 2; }
  [ -n "$pkgs" ] || { echo "scoped run: no package with Go files under the default tags"; exit 0; }
fi
if [ -n "${SHARD:-}" ]; then
  case "$SHARD" in [0-9]*/[0-9]*) ;; *) echo "bad SHARD=$SHARD (want I/N)"; exit 2 ;; esac
  scoped=0; [ -n "${PKGS:-}" ] && [ "$PKGS" != "./..." ] && scoped=1
  if [ $scoped = 1 ]; then
    pkgs=$(python3 -I tools/ci/shard.py "${SHARD%/*}" "${SHARD#*/}" --only $pkgs) || { echo "FAIL: shard.py $SHARD --only"; exit 2; }
    [ -n "$pkgs" ] || { echo "scoped run: shard $SHARD has no package"; exit 0; }
  else
    pkgs=$(python3 -I tools/ci/shard.py "${SHARD%/*}" "${SHARD#*/}") || { echo "FAIL: shard.py $SHARD"; exit 2; }
    [ -n "$pkgs" ] || { echo "shard $SHARD is empty"; exit 2; }
  fi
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
    # a scoped run (PKGS from tools/ci/ciscope.py) retries only the quarantined tests whose package is in the scope
    case "$pkg" in ./...) ;; *) case " $pkgs " in *" $pkg "*|*" ./... "*) ;; *) continue ;; esac ;; esac
    go test -short -count=1 -run "^$name\$" "$pkg" && continue
    echo "flaky $name failed, retrying once"
    go test -short -count=1 -run "^$name\$" "$pkg" || { echo "FAIL: flaky test $name failed twice"; fail=1; }
  done < tools/ci/flaky.txt
fi
exit $fail
