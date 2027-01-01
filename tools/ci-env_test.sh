#!/bin/bash
# Test for tools/ci-env.sh. Run: bash tools/ci-env_test.sh
cd "$(dirname "$0")/.." || exit 1
fail=0
bad() { echo "FAIL: $*"; fail=1; }
out=$(D2_DATA_DIR=/x D2_MPQ_DIR=/tmp D2_TABLES_DIR=/tmp tools/ci-env.sh sh -c 'echo "data=${D2_DATA_DIR-unset} mpq=$D2_MPQ_DIR tables=$D2_TABLES_DIR flags=$GOFLAGS"; [ -d "$D2_TABLES_DIR" ] && echo isdir; ls -A "$D2_TABLES_DIR" | wc -l')
case $out in *"data=unset"*) ;; *) bad "D2_DATA_DIR not unset: $out" ;; esac
case $out in *"mpq=/tmp "*|*"mpq=/tmp/d2mpq"*) bad "D2_MPQ_DIR leaked: $out" ;; esac
case $out in *"/absent"*) ;; *) bad "D2_MPQ_DIR is not the absent path: $out" ;; esac
case $out in *"-skip=^TestFloorsReport\$"*) ;; *) bad "skip flag missing: $out" ;; esac
case $out in *isdir*) ;; *) bad "tables dir missing: $out" ;; esac
[ "$(printf '%s\n' "$out" | tail -1)" = 0 ] || bad "tables dir not empty"
# the temp dir is removed afterwards
d=$(tools/ci-env.sh sh -c 'echo $D2_TABLES_DIR'); [ -e "$d" ] && bad "temp dir $d left behind"
# exit code passes through
tools/ci-env.sh sh -c 'exit 7'; [ $? = 7 ] || bad "exit code not passed through"
# GOFLAGS is kept
GOFLAGS=-count=1 tools/ci-env.sh sh -c 'echo $GOFLAGS' | grep -q -- '-count=1 -skip' || bad "GOFLAGS not preserved"
# no args is a usage error
tools/ci-env.sh >/dev/null 2>&1; [ $? = 2 ] || bad "no-arg exit code"
# source mode gives an argv prefix
r=$(. tools/ci-env.sh; "${CI_ENV[@]}" sh -c 'echo $D2_MPQ_DIR'); case $r in */absent) ;; *) bad "source mode: $r" ;; esac
# same snippet as prequeue.sh (and the private gate wrapper when present)
a=$(sed -n "s/^CI_ENV_SNIP=//p" tools/ci-env.sh); b=$(sed -n "s/^GATE_CI_SNIP=//p" tools/prequeue.sh | head -1)
[ -n "$a" ] && [ "$a" = "$b" ] || bad "snippet differs from tools/prequeue.sh"
[ $fail = 0 ] && echo "ci-env_test: ok"
exit $fail
