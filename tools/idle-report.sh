#!/bin/bash
# Minutes with zero running agents per lane, from the merge queue log (card queuefeeder, TASK-75395).
#   tools/idle-report.sh [--queue F] [--lanes F] [--hours N] [--now EPOCH]
# Reads the queue store (default ~/.cache/d2-mergeq/queue.jsonl, one JSON item per line). Format as found 2026-12-22 (V, read from the file):
# keys id, branch, status, added, started, finished (epoch seconds, null while open), priority. It holds NO per-agent or per-lane
# data (U: no agent start/stop events exist in it), so the proxy is: an agent is "running" in a lane from the item's `added` (the branch
# reached the queue) to its `finished` (or now while open). Real agent runtime before queueing is not in the log (U).
# Lane of an item: --lanes FILE (lines "branch<TAB>lane", # comments) else the item's own "lane" key else "all" (U: no lane in the store).
# Window: the last N hours (default 24), printed per lane as: lane  busy_min  idle_min  idle_pct.
set -u
q=${QF_QUEUE:-$HOME/.cache/d2-mergeq/queue.jsonl} lanes= hours=24 now=$(date +%s)
usage() { sed -n 2,3p "$0" >&2; exit 2; }
while [ $# -gt 0 ]; do
	case $1 in
	--queue) q=${2:-}; shift 2 || usage ;;
	--lanes) lanes=${2:-}; shift 2 || usage ;;
	--hours) hours=${2:-}; shift 2 || usage ;;
	--now) now=${2:-}; shift 2 || usage ;;
	*) usage ;;
	esac
done
[ -f "$q" ] || { echo "idle-report: $q not found" >&2; exit 2; }
exec python3 -I - "$q" "$lanes" "$hours" "$now" <<'PY'
import json, sys
q, lanes, hours, now = sys.argv[1], sys.argv[2], float(sys.argv[3]), int(sys.argv[4])
lm = {}
if lanes:
    for l in open(lanes):
        l = l.split("#")[0].strip()
        if l:
            b, _, ln = l.partition("\t")
            lm[b.strip()] = ln.strip() or "all"
lo = now - int(hours * 3600)
iv = {}
for l in open(q):
    try:
        it = json.loads(l)
    except ValueError:
        continue
    a = it.get("added")
    if not isinstance(a, (int, float)):
        continue
    f = it.get("finished")
    e = f if isinstance(f, (int, float)) else now
    s, e = max(a, lo), min(e, now)
    if e > s:
        iv.setdefault(lm.get(it.get("branch", ""), it.get("lane") or "all"), []).append((s, e))
total = (now - lo) / 60.0
print("window %.0f h; busy = at least one item in the queue (U proxy for running agents)" % hours)
print("%-10s %9s %9s %7s" % ("lane", "busy_min", "idle_min", "idle%"))
for ln in sorted(iv) or ["all"]:
    busy, cur = 0, None
    for s, e in sorted(iv.get(ln, [])):
        if cur and s <= cur[1]:
            cur[1] = max(cur[1], e)
        else:
            if cur: busy += cur[1] - cur[0]
            cur = [s, e]
    if cur: busy += cur[1] - cur[0]
    b = busy / 60.0
    print("%-10s %9.0f %9.0f %6.0f%%" % (ln, b, total - b, 100 * (total - b) / total))
PY
