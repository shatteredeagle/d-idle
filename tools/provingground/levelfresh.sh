#!/bin/bash
# Fresh-to-clvl-18 leveling measurement, schedule off against on (card levelfresh; row level.fresh-clvl18, farmsched TASK-2230).
# The Mac default ttl for a run is 7200 s: the first live run (1900 Sorceress, schedule on) was cut at clvl 17 after 1296 game minutes (rc 124); hence --ttl 28800.
#   tools/provingground/levelfresh.sh HOST ARM CLASS SEED [runner flags]
#     HOST  m4 | m1 (Mac minis through tools/labmac.sh) | win (the Windows lab through tools/labwin.sh); exit 75 = busy, nothing started
#     ARM   off | on     (env D2SCEN_KNOBS=leveler.farmSchedule=0|1)
#   prints the labmac job id; fetch with tools/labmac.sh fetch JOB; read with `levelfresh.sh report DIR...`.
#   tools/provingground/levelfresh.sh report DIR...   one line per fetched bot log: class seed reached|censored min ticks deaths clvl_end (game minutes = minute lines)
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
if [ "${1:-}" = report ]; then
	# from the bot logs (the minute lines are the game minutes; works for runs made before PaceMin existed)
	shift
	find "$@" \( -name 'level.fresh-*.bot.log' -o -name 'level.fresh-*.bot.log.zst' \) 2>/dev/null | LC_ALL=C sort | python3 -I -c '
import json,sys,re,subprocess
T=int(18)
for f in sys.stdin.read().split():
    m=re.search(r"level.fresh-([\w-]+?)_(\w+)_(\d+)",f); n=0; end=0; d=0; hit=None; ticks=0; first={}
    fh = subprocess.run(["zstd","-dc","-q",f],capture_output=True,text=True,errors="replace").stdout.splitlines() if f.endswith(".zst") else open(f,errors="replace")
    for line in fh:
        if "\"msg\":\"pace\"" in line:
            try: ticks=json.loads(line)["ticks"]
            except Exception: pass
        elif "\"msg\":\"minute\"" in line:
            try: r=json.loads(line)
            except Exception: continue
            n+=1; end=max(end,r["clvl"]); d=max(d,r.get("deaths",0)); first.setdefault(r["clvl"],n)
            if r["clvl"]>=T and hit is None: hit=(n,ticks,d)
    st="reached" if hit else "censored"
    print(m.group(1),m.group(2),m.group(3),st,"min=%d"%(hit[0] if hit else n),"ticks=%d"%(hit[1] if hit else ticks),"deaths=%d"%(hit[2] if hit else d),"clvl_end=%d"%end,"first_min_of_clvl=%s"%",".join("%d:%d"%(k,v) for k,v in sorted(first.items()) if k in (10,14,18)),f)
'
	exit 0
fi
host=${1:?host m4|m1}; arm=${2:?arm off|on}; cls=${3:?class}; seed=${4:?seed}; shift 4
case $arm in off) k=0 ;; on) k=1 ;; *) echo "levelfresh: arm must be off or on" >&2; exit 2 ;; esac
case $host in win) lab="tools/labwin.sh run" ;; *) lab="tools/labmac.sh run --host $host" ;; esac
jid=$($lab --ttl "${LEVELFRESH_TTL:-28800}" --env "D2SCEN_KNOBS=leveler.farmSchedule=$k" run -id level.fresh-clvl18 -class "$cls" -seed "$seed" -parallel 1 "$@") || exit $?
echo "$jid" # the job log: job host arm class seed
echo "$jid $host $arm $cls $seed" >> "${LABMAC_STATE:-$HOME/.cache/labmac}/levelfresh.jobs"
