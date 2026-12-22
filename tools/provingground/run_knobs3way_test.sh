#!/bin/bash
# run.sh runs the knobs3way check first: a failing check stops the start (card cfg3arm). Offline: the check command is a stub
# and the run stops before any go build, so nothing is built or started.
set -u
here=$(cd "$(dirname "$0")" && pwd); t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
printf '#!/bin/sh\necho "arm x: undeclared knob"\nexit 1\n' >"$t/bad"; printf '#!/bin/sh\nexit 0\n' >"$t/ok"; chmod +x "$t/bad" "$t/ok"
fail=0
out=$(PG_MIN_MB=0 PG_DIR="$t/w" PG_KNOBS3WAY="$t/bad" "$here/run.sh" -tier fast 2>&1); rc=$?
{ [ "$rc" -eq 1 ] && [ ! -e "$t/w/bin/d2scenario" ] && echo "$out" | grep -q 'knobs3way check FAILED'; } || { echo "FAIL: bad arm did not stop the start (rc=$rc)"; fail=1; }
out=$(PG_MIN_MB=0 PG_DIR="$t/w" PG_KNOBS3WAY="$t/bad" "$here/run.sh" -dry-run -tier fast 2>&1)
echo "$out" | grep -q 'knobs3way check FAILED' || { echo "FAIL: dry-run did not print the result"; fail=1; }
[ -e "$t/w/bin/d2scenario" ] || { echo "FAIL: dry-run did not continue"; fail=1; }
rm -rf "$t/w"
out=$(PG_MIN_MB=0 PG_DIR="$t/w" PG_KNOBS3WAY="$t/ok" "$here/run.sh" -dry-run -tier fast 2>&1)
echo "$out" | grep -q 'knobs3way check ok' || { echo "FAIL: ok check not printed"; fail=1; }
[ "$fail" -eq 0 ] && echo "run_knobs3way_test: ok"; exit $fail
