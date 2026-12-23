#!/bin/bash
# usage: SIDECAR_BASE=DIR start.sh ARM...
# One sidecar per arm, registered with agentrun as sidecar-ARM (nice 19, ttl 40000); it exits with the arm.
# SIDECAR_BASE (required) holds the arm dirs; logs go to $SIDECAR_LOGDIR (default $SIDECAR_BASE/.sidecar-logs).
# SIDECAR_PY overrides the script name (default pprof_sidecar2.py beside this file).
set -u
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../../.." && pwd)
[ -n "${SIDECAR_BASE:-}" ] || { echo "start.sh: SIDECAR_BASE is not set" >&2; exit 2; }
[ $# -gt 0 ] || { echo "usage: SIDECAR_BASE=DIR start.sh ARM..." >&2; exit 2; }
logs=${SIDECAR_LOGDIR:-$SIDECAR_BASE/.sidecar-logs}
mkdir -p "$logs" || exit 2
cd "$repo" || exit 1
for a in "$@"; do
	[ -d "$SIDECAR_BASE/$a" ] || { echo "start.sh: no arm dir $SIDECAR_BASE/$a" >&2; exit 2; }
	( SIDECAR_BASE=$SIDECAR_BASE setsid nohup tools/agentrun.sh "sidecar-$a" --ttl 40000 -- nice -n 19 python3 -I "$here/${SIDECAR_PY:-pprof_sidecar2.py}" "$a" > "$logs/$a.log" 2>&1 < /dev/null & )
done
