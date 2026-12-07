#!/bin/bash
# Offline test of labmac.sh prune / fetch --prune / the disk guard of run, with a fake ssh, rsync, labrun and df (runs on any OS). Exit 0 when all match.
here=$(cd "$(dirname "$0")" && pwd); st=$(mktemp -d); fail=0
export HOME=$st/hm PATH="$st/bin:$PATH" LABMAC_ENV=$st/env LABMAC_STATE=$st/state MACLAB_HOME=$st/hm/maclab MAC_STATE=$st/swap
export MAC_CORES=10 MAC_MEMGB=24 MAC_SWAP_MB=100 MAC_LOAD1=1 MAC_RUNNING=0 MAC_FREE_PCT=60 MAC_PS_FILE=$st/ps
mkdir -p "$st/bin" "$HOME/maclab/runs" "$LABMAC_STATE"; : > "$st/ps"
printf 'MACLAB_M4_LABRUN=m4x\nMACLAB_M4_SSH=fakehost\nMACLAB_M1_LABRUN=m1x\nMACLAB_M1_SSH=fakehost\n' > "$st/env"
# fake ssh: drop options and host, run the rest locally (stdin passes through)
printf '#!/bin/bash\nwhile [ "${1:-}" = -o ]; do shift 2; done; shift; exec bash -c "$*"\n' > "$st/bin/ssh"
printf '#!/bin/bash\nfor a; do last=$a; done; n=$#; src=${@:$n-1:1}; cp -a "$HOME/${src#*:}." "$last"\n' > "$st/bin/rsync"
printf '#!/bin/bash\ncase $1 in jobs) cat "$LABRUN_JOBS" 2>/dev/null ;; *) echo 20261207-000000-abcd ;; esac\n' > "$st/bin/labrun"
printf '#!/bin/sh\necho "Filesystem 1024-blocks Used Available Capacity Mounted"\necho "/dev/x 1 1 $(( (30 - 5 * $(ls "$MACLAB_HOME/runs" | wc -l)) * 1048576 )) 1%% /"\n' > "$st/bin/df"
chmod +x "$st/bin/"*; export LABRUN_JOBS=$st/jobs
age() { TZ=UTC touch -t "$(date -u -r $(( $(date +%s) - $2 * 3600 )) +%Y%m%d%H%M 2>/dev/null || date -u -d "@$(( $(date +%s) - $2 * 3600 ))" +%Y%m%d%H%M)" "$1"; }
mk() { d=$MACLAB_HOME/runs/$1; mkdir -p "$d"; echo x > "$d/log"; age "$d/log" "$2"; age "$d" "$2"; }
has() { [ -d "$MACLAB_HOME/runs/$1" ]; }
ok() { [ "$1" = "$2" ] || { echo "FAIL $3"; fail=1; }; }
cd "$here/.." || exit 2

mk 20261207-100000-aaaa 10; mk 20261207-100001-bbbb 10; mk 20261207-100002-cccc 2; mk 20261207-100003-dddd 10
echo "20261207-100003-dddd RUNNING m4x" > "$st/jobs"
out=$(tools/labmac.sh prune --host m4 --hours 6 2>&1)
has 20261207-100000-aaaa; ok $? 1 "old dir aaaa not pruned: $out"
has 20261207-100001-bbbb; ok $? 1 "old dir bbbb not pruned"
has 20261207-100002-cccc; ok $? 0 "young dir cccc pruned"
has 20261207-100003-dddd; ok $? 0 "dir of a running labrun job pruned"
echo "$out" | grep -q 'free [0-9]* GB' || { echo "FAIL no free-space line: $out"; fail=1; }
# a process that names the dir protects it too (ps); --hours 0 prunes everything else
echo "pg-mac.sh 20261207-100002-cccc" > "$st/ps"; : > "$st/jobs"
tools/labmac.sh prune --hours 0 >/dev/null 2>&1
has 20261207-100002-cccc; ok $? 0 "ps-protected dir pruned"; has 20261207-100003-dddd; ok $? 1 "dir 100003-dddd kept without a job"
tools/labmac.sh prune --hours x >/dev/null 2>&1; ok $? 2 "bad hours accepted"

# fetch --prune: the Mac copy goes only after a clean copy; plain fetch keeps it
rm -rf "$MACLAB_HOME/runs"/*; : > "$st/ps"; mk 20261207-100009-ffff 1; echo "20261207-100009-ffff m4 fakehost labrun/x" > "$LABMAC_STATE/20261207-100009-ffff"
tools/labmac.sh fetch 20261207-100009-ffff "$st/out1" >/dev/null 2>&1; has 20261207-100009-ffff; ok $? 0 "plain fetch removed the Mac copy"
tools/labmac.sh fetch 20261207-100009-ffff "$st/out2" --prune >/dev/null 2>&1
[ -f "$st/out2/log" ]; ok $? 0 "fetch --prune did not copy"; has 20261207-100009-ffff; ok $? 1 "fetch --prune kept the Mac copy"

# run: below 25 GB free it prunes finished runs first, then the capacity check (15 GB) decides
rm -rf "$MACLAB_HOME/runs"/*; for n in 1 2 3 4 5; do mk 20261207-1000$n-old$n 10; done   # 5 dirs = 5 GB free
out=$(tools/labmac.sh run run -id x 2>&1); ok $? 0 "run after prune failed: $out"
has 20261207-10001-old1; ok $? 1 "run did not prune old dirs"
rm -rf "$MACLAB_HOME/runs"/*; for n in 1 2 3 4 5; do mk 20261207-1000$n-new$n 1; done
out=$(tools/labmac.sh run run -id x 2>&1); ok $? 75 "run not refused with no prunable dirs: $out"
echo "$out" | grep -q 'disk free' || { echo "FAIL refusal does not name the disk: $out"; fail=1; }
rm -f MIRROR_FACTS.json; rm -rf "$st"; [ $fail = 0 ] && echo "labmac_test: ok"; exit $fail
