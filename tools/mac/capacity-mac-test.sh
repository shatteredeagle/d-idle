#!/bin/bash
# Offline test of capacity-mac.sh with the MAC_* hooks (runs on any OS). Exit 0 when every case matches.
here=$(cd "$(dirname "$0")" && pwd); st=$(mktemp -d); fail=0
c() { want=$1; shift; env MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=5700 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$@" "$here/capacity-mac.sh" --add 1 >/dev/null; rc=$?
	[ "$rc" = "$want" ] || { echo "FAIL want $want got $rc: $*"; fail=1; }; rm -f $st/s; }
c 0
c 75 MAC_FREE_PCT=20
c 75 MAC_RUNNING=4
c 0 MAC_RUNNING=3
c 75 MAC_LOAD1=25
c 0 MAC_LOAD1=16
c 75 MAC_MEMGB=8 MAC_RUNNING=1 MAC_SLOT_CAP=1
c 0 MAC_MEMGB=8 MAC_FREE_PCT=60
# swap growth: a first call records the baseline, a second call 1 GB higher is refused
MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=5000 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$here/capacity-mac.sh" >/dev/null
MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=6000 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$here/capacity-mac.sh" >/dev/null; [ $? = 75 ] || { echo "FAIL swap growth"; fail=1; }
# build dir per job: two jobs must never share the d2bot binary (one run once ran the wrong code)
grep -q '^export PG_DIR=\$ML/pg/\$job ' "$here/pg-mac.sh" || { echo "FAIL pg-mac.sh PG_DIR is not keyed by job"; fail=1; }
rm -rf "$st"; [ $fail = 0 ] && echo "capacity-mac-test: ok"; exit $fail
