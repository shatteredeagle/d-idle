#!/bin/bash
# Index one worktree with codegraph-d2 at nice 19; skips on high load or low disk.
# Usage: tools/codegraph-init.sh [--dir DIR]. Env: CG_LOAD_MAX (40), CG_LOADAVG_FILE, CG_DF_CMD, CG_MIN_FREE_GB (10), CG_BIN.
set -u
dir=.
if [ "${1:-}" = "--dir" ]; then dir=${2:-}; [ -n "$dir" ] || { echo "codegraph-init: --dir needs a path"; exit 2; }; fi
bin=${CG_BIN:-codegraph-d2}
command -v "$bin" >/dev/null 2>&1 || { echo "codegraph-init: $bin not found, nothing done"; exit 1; }
[ -d "$dir" ] || { echo "codegraph-init: no such directory $dir"; exit 2; }
load=$(cut -d' ' -f1 "${CG_LOADAVG_FILE:-/proc/loadavg}" 2>/dev/null)
max=${CG_LOAD_MAX:-40}
if [ -n "$load" ] && awk -v l="$load" -v m="$max" 'BEGIN{exit !(l>=m)}'; then
  echo "codegraph-init: skipped, load1 $load >= $max"; exit 0
fi
free=$(${CG_DF_CMD:-df -Pk "$dir"} | awk 'NR==2{printf "%d", $4/1048576}')
min=${CG_MIN_FREE_GB:-10}
if [ "${free:-0}" -lt "$min" ]; then
  echo "codegraph-init: skipped, free disk ${free:-0} GB < $min GB"; exit 0
fi
s=$(date +%s)
(cd "$dir" && nice -n 19 "$bin" init -y --local-only) || { echo "codegraph-init: $bin init failed"; exit 1; }
e=$(date +%s)
echo "codegraph-init: indexed $dir, $(du -sk "$dir/.codegraph" 2>/dev/null | awk '{printf "%d", $1/1024}') MB in $((e - s)) s"
