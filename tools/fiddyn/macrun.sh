#!/bin/bash
# Dispatch the d2d half to the Mac lab through labrun, the way tools/labmac.sh run does (same capacity check, same state file,
# so `tools/labmac.sh tail|status|cancel|fetch JOB` work on it).   tools/fiddyn/macrun.sh [--host m4|m1] [d2d-half.sh flags]
# Exit 75 = the Mac is busy, nothing started. Results stay on the Mac under ~/maclab/runs/JOB/fiddyn until fetched.
set -u
repo=$(cd "$(dirname "$0")/../.." && pwd); cd "$repo" || exit 2
if [ -f "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" ]; then
	while IFS='=' read -r k v; do case $k in ''|\#*) continue ;; esac; eval "[ -n \"\${$k:-}\" ] || export $k=\"\$v\""; done < "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}"
fi
state=${LABMAC_STATE:-$HOME/.cache/labmac}; mkdir -p "$state"
host=m4; [ "${1:-}" = --host ] && { host=${2:-m4}; shift 2; }
case $host in m4) lh=${MACLAB_M4_LABRUN:?}; ssh=${MACLAB_M4_SSH:?} ;; m1) lh=${MACLAB_M1_LABRUN:?}; ssh=${MACLAB_M1_SSH:?} ;; *) echo "host m4|m1" >&2; exit 2 ;; esac
v=$(ssh -o BatchMode=yes -o ConnectTimeout=8 "$ssh" 'bash -s' < tools/mac/capacity-mac.sh 2>&1) || { echo "macrun: $host busy: $v" >&2; exit 75; }
inner="tools/fiddyn/d2d-half.sh"; for a in "$@"; do inner="$inner $(printf '%q' "$a")"; done
jid=$(labrun "$lh" --detach --no-pull -- "$inner" | tail -1) || exit 4
case $jid in 20*) ;; *) echo "macrun: no job id: $jid" >&2; exit 4 ;; esac
echo "$jid $host $ssh labrun/$(hostname -s)/${repo#$HOME/}" > "$state/$jid"
echo "$jid"; echo "macrun: job $jid on $host; tools/labmac.sh tail|status|cancel|fetch $jid (result: ~/maclab/runs/$jid/fiddyn)" >&2
