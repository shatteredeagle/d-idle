#!/bin/bash
# Offline test of capacity-mac.sh with the MAC_* hooks (runs on any OS). Exit 0 when every case matches.
here=$(cd "$(dirname "$0")" && pwd); st=$(mktemp -d); fail=0
c() { want=$1; shift; env MAC_FREE_GB=100 MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=5700 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$@" "$here/capacity-mac.sh" --add 1 >/dev/null; rc=$?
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
MAC_FREE_GB=100 MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=5000 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$here/capacity-mac.sh" >/dev/null
MAC_FREE_GB=100 MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=6000 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 "$here/capacity-mac.sh" >/dev/null; [ $? = 75 ] || { echo "FAIL swap growth"; fail=1; }
# disk guard and prune: a fake df derives the free space from the run dirs left (30 GB minus 5 GB per dir)
fb=$st/bin; mkdir -p "$fb" "$st/ml/runs"
printf '#!/bin/sh\necho "Filesystem 1024-blocks Used Available Capacity Mounted"\necho "/dev/x 1 1 $(( (30 - 5 * $(ls "$MACLAB_HOME/runs" | wc -l)) * 1048576 )) 1%% /"\n' > "$fb/df"; chmod +x "$fb/df"
age() { TZ=UTC touch -t "$(date -u -r $(( $(date +%s) - $2 * 3600 )) +%Y%m%d%H%M 2>/dev/null || date -u -d "@$(( $(date +%s) - $2 * 3600 ))" +%Y%m%d%H%M)" "$1"; }
mk() { mkdir -p "$st/ml/runs/$1"; : > "$st/ml/runs/$1/log"; : > "$st/ml/runs/$1/RUN.txt"; age "$st/ml/runs/$1/log" "$2"; age "$st/ml/runs/$1/RUN.txt" "$2"; age "$st/ml/runs/$1" "$2"; }
pe() { env PATH="$fb:$PATH" MACLAB_HOME=$st/ml MAC_STATE=$st/s MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=5700 MAC_LOAD1=2 MAC_RUNNING=0 MAC_FREE_PCT=40 MAC_PS_FILE=$st/ps "$@"; }
: > "$st/ps"
mk job-old1 10; mk job-old2 10; mk job-young 1; mk job-running 10; mk job-keep 10; mk off-s1 10; mk off-s2 10
echo "/bin/bash tools/mac/pg-mac.sh job-running" > "$st/ps"; echo "official-drive off" >> "$st/ps"
out=$(pe "$here/capacity-mac.sh" --prune-only --hours 6 --keep job-keep)
for g in job-old1 job-old2; do [ ! -d "$st/ml/runs/$g" ] || { echo "FAIL $g not pruned"; fail=1; }; done
for g in job-young job-running job-keep off-s1 off-s2; do [ -d "$st/ml/runs/$g" ] || { echo "FAIL $g was pruned"; fail=1; }; done
echo "$out" | grep -q 'pruned job-old1' && echo "$out" | grep -q 'free [0-9]* GB' || { echo "FAIL prune output: $out"; fail=1; }
# guard: 4 dirs = 10 GB free; below 15 GB with only protected dirs -> NO naming the disk; with prunable old dirs the prune frees it -> OK
: > "$st/ps"; rm -rf "$st/ml/runs"/*; mk a1 1; mk a2 1; mk a3 1; mk a4 1
rm -f "$st/s"; out=$(pe "$here/capacity-mac.sh" --add 1); [ $? = 75 ] && echo "$out" | grep -q 'disk free' || { echo "FAIL disk guard: $out"; fail=1; }
mk b1 10; mk b2 10; mk b3 10
rm -rf "$st/ml/runs/a3" "$st/ml/runs/a4"; rm -f "$st/s"; out=$(pe "$here/capacity-mac.sh" --add 1); [ $? = 0 ] && [ ! -d "$st/ml/runs/b1" ] && [ -d "$st/ml/runs/a1" ] || { echo "FAIL guard prune-then-ok: $out"; fail=1; }
# build dir per job: two jobs must never share the d2bot binary (one run once ran the wrong code)
grep -q '^export PG_DIR=\$ML/pg/\$job ' "$here/pg-mac.sh" || { echo "FAIL pg-mac.sh PG_DIR is not keyed by job"; fail=1; }
rm -rf "$st"; [ $fail = 0 ] && echo "capacity-mac-test: ok"; exit $fail
