#!/bin/bash
# Offline test of tools/winlab/pg-winlab.sh and tools/labwin.sh (card venuslab): the busy answer, the usage exits, the syntax.
set -u
here=$(cd "$(dirname "$0")" && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
ok() { echo "ok    $1"; }
bad() { echo "FAIL  $1"; fail=1; }
bash -n "$here/pg-winlab.sh" && bash -n "$here/../labwin.sh" && ok syntax || bad syntax
VENUSLAB_HOME=$t VENUSLAB_SLOTS=0 bash "$here/pg-winlab.sh" capacity 1 >"$t/out" 2>&1; rc=$?
[ $rc = 75 ] && grep -q "cap 0" "$t/out" && ok "no slot under a cap of 0: exit 75" || bad "cap 0 gave rc $rc: $(cat "$t/out")"
VENUSLAB_HOME=$t VENUSLAB_SLOTS=3 bash "$here/pg-winlab.sh" capacity 1 >"$t/out" 2>&1; rc=$?
{ [ $rc = 0 ] && grep -q "venuslab ok" "$t/out"; } || { [ $rc = 75 ] && grep -q "venuslab busy" "$t/out"; } && ok "capacity answers ok or busy (rc $rc)" || bad "capacity rc $rc: $(cat "$t/out")"
bash "$here/pg-winlab.sh" nonsense >/dev/null 2>&1 < /dev/null; [ $? = 2 ] && ok "unknown kind: exit 2" || bad "unknown kind"
LABWIN_ENV=/nonexistent env -u LABWIN_SSH bash "$here/../labwin.sh" status >/dev/null 2>&1; [ $? != 0 ] && ok "labvenus without config stops" || bad "labvenus without config ran"
exit $fail
