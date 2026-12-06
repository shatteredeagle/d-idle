#!/bin/bash
# Fresh-to-clvl-18 leveling measurement, schedule off against on (card levelfresh; row level.fresh-clvl18, farmsched TASK-2230).
#   tools/provingground/levelfresh.sh HOST ARM CLASS SEED [runner flags]
#     HOST  m4 | m1 (Mac minis through tools/labmac.sh; exit 75 = busy, nothing started)
#     ARM   off | on     (env D2SCEN_KNOBS=leveler.farmSchedule=0|1)
#   prints the labmac job id; fetch with tools/labmac.sh fetch JOB; read with `levelfresh.sh report DIR...`.
#   tools/provingground/levelfresh.sh report DIR...   one line per results*.json under DIR: arm class seed status min ticks deaths
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
if [ "${1:-}" = report ]; then
	shift
	find "$@" -name '*.json' -path '*level.fresh*' 2>/dev/null | LC_ALL=C sort | python3 -I -c '
import json,sys
for f in sys.stdin.read().split():
    try: r=json.load(open(f))
    except Exception: continue
    if not isinstance(r,dict) or "leveling" not in r: continue
    l=r["leveling"]; print(r.get("class"),r.get("seed"),r.get("status"),"reached=%s"%l["reached"],"min=%.1f"%l["min_to_target"],"ticks=%d"%l["ticks_to_target"],"deaths=%d"%l["deaths"],"clvl_end=%d"%l["clvl_end"],f)
'
	exit 0
fi
host=${1:?host m4|m1}; arm=${2:?arm off|on}; cls=${3:?class}; seed=${4:?seed}; shift 4
case $arm in off) k=0 ;; on) k=1 ;; *) echo "levelfresh: arm must be off or on" >&2; exit 2 ;; esac
exec tools/labmac.sh run --host "$host" --env "D2SCEN_KNOBS=leveler.farmSchedule=$k" run -id level.fresh-clvl18 -class "$cls" -seed "$seed" -parallel 1 "$@"
