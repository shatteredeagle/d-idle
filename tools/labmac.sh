#!/bin/bash
# Remote dispatch of Proving Ground lab jobs to the Mac minis (card maclab, docs/process/mac-lab.md). Runs on the dev host / any agent box.
#   tools/labmac.sh run [--host m4|m1] [--ttl SECS] [--sc DIR] [--env K=V]... KIND [runner flags]    one detached job; prints the job id
#        KIND run | bossarena | staged   (tools/provingground/{run,bossarena,staged}.sh on the Mac, flags as there)
#        --sc DIR   a local scenario dir (rows) copied to the Mac and passed as -dir
#   tools/labmac.sh status [--host H]    capacity line, running lab processes, recent jobs
#   tools/labmac.sh tail JOB [-f]        the job's log (last 60 lines, or follow)
#   tools/labmac.sh cancel JOB           stop the job (labrun cancel + agentreap of its process group)
#   tools/labmac.sh fetch JOB [DEST]     copy the result dir (default provingground-out/mac-JOB)
#   tools/labmac.sh sync-corpus [--host H] [SRC]   hero corpus (PG_HERO_CORPUS dir; default MACLAB_CORPUS) to the Mac
#   tools/labmac.sh setup [--host H]     build shims, install the lab engine record on the Mac
# Hosts: m4 = the M4 mini (10 cores, up to 4 slots), m1 = the M1 mini (8 GB, 1 slot); names in the env file above. Exit 75 = the Mac is busy (nothing started).
# Needs labrun (mirror + detached job); results stay on the Mac under ~/maclab/runs/JOB until fetched (never in the mirror).
set -u
repo=$(cd "$(dirname "$0")/.." && pwd); cd "$repo" || exit 2
# host names come from the environment or ~/.config/d2lab/labmac.env (KEY=value lines; never in the repo): MACLAB_M4_LABRUN / MACLAB_M1_LABRUN
# (the names labrun knows), MACLAB_M4_SSH / MACLAB_M1_SSH (ssh aliases), MACLAB_CORPUS (the hero corpus dir to copy)
if [ -f "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" ]; then
	while IFS='=' read -r k v; do case $k in ''|\#*) continue ;; esac; eval "[ -n \"\${$k:-}\" ] || export $k=\"\$v\""; done < "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}"
fi
state=${LABMAC_STATE:-$HOME/.cache/labmac}; mkdir -p "$state"
host=m4
hostargs() { while [ $# -gt 0 ]; do case $1 in --host) host=${2:-m4}; shift 2 ;; *) shift ;; esac; done; }
sel() { case $host in m4) lh=${MACLAB_M4_LABRUN:?set MACLAB_M4_LABRUN}; ssh=${MACLAB_M4_SSH:?set MACLAB_M4_SSH} ;; m1) lh=${MACLAB_M1_LABRUN:?set MACLAB_M1_LABRUN}; ssh=${MACLAB_M1_SSH:?set MACLAB_M1_SSH} ;; *) echo "labmac: host must be m4 or m1" >&2; exit 2 ;; esac; }
rssh() { ssh -o BatchMode=yes -o ConnectTimeout=8 "$ssh" "$@"; }
mirror() { echo "labrun/$(hostname -s)/${repo#$HOME/}"; }
cmd=${1:-}; [ $# -gt 0 ] && shift
case $cmd in
run)
	ttl= sc= envs=
	while [ $# -gt 0 ]; do
		case $1 in
		--host) host=${2:-}; shift 2 ;;
		--ttl) ttl=${2:-}; shift 2 ;;
		--sc) sc=${2:-}; shift 2 ;;
		--env) envs="$envs --env $(printf '%q' "${2:-}")"; shift 2 ;;
		*) break ;;
		esac
	done
	sel; [ $# -ge 1 ] || { sed -n 2,5p "$0" >&2; exit 2; }
	v=$(rssh 'bash -s' < tools/mac/capacity-mac.sh 2>&1); rc=$?
	[ $rc = 0 ] || { echo "labmac: $host busy, nothing started: $v" >&2; exit 75; }
	echo "labmac: $host $v" >&2
	scname=
	if [ -n "$sc" ]; then
		[ -d "$sc" ] || { echo "labmac: --sc $sc is not a directory" >&2; exit 2; }
		scname=$(basename "$sc")
		rssh "mkdir -p maclab/sc/$scname" && rsync -a --delete "$sc/" "$ssh:maclab/sc/$scname/" || { echo "labmac: copying $sc failed" >&2; exit 4; }
	fi
	inner="tools/mac/pg-mac.sh"; [ -z "$ttl" ] || inner="$inner --ttl $ttl"; [ -z "$scname" ] || inner="$inner --sc $scname"; inner="$inner$envs"
	for a in "$@"; do inner="$inner $(printf '%q' "$a")"; done
	jid=$(labrun "$lh" --detach --no-pull -- "$inner" | tail -1) || exit 4
	case $jid in 20*) ;; *) echo "labmac: labrun did not give a job id: $jid" >&2; exit 4 ;; esac
	echo "$jid $host $ssh $(mirror)" > "$state/$jid"
	echo "$jid"; echo "labmac: job $jid on $host; follow: tools/labmac.sh tail $jid | status | cancel $jid | fetch $jid" >&2 ;;
status)
	hostargs "$@"; sel
	echo "== $host: $(rssh 'bash -s' < tools/mac/capacity-mac.sh 2>&1)"
	rssh 'ls -t ~/maclab/runs 2>/dev/null | head -8 | while read j; do printf "%s  %s\n" "$j" "$(tail -1 ~/maclab/runs/$j/RUN.txt 2>/dev/null)"; done; ps -axo pid=,etime=,command= | grep -E "[d]2d.* --lockstep|[d]2scenario" | cut -c1-110'
	labrun jobs 2>/dev/null | grep -E "${MACLAB_M4_LABRUN:-m4}|${MACLAB_M1_LABRUN:-m1}" | tail -5 ;;
tail)
	j=${1:?job}; shift; read -r _ host ssh _m < "$state/$j" 2>/dev/null || { echo "labmac: unknown job $j" >&2; exit 2; }
	if [ "${1:-}" = -f ]; then ssh -o BatchMode=yes "$ssh" "tail -n 60 -f maclab/runs/$j/log"; else
		ssh -o BatchMode=yes "$ssh" "tail -n 60 maclab/runs/$j/log 2>/dev/null || tail -n 60 labrun/.jobs/$j/log"; fi ;;
cancel)
	j=${1:?job}; read -r _ host ssh m < "$state/$j" 2>/dev/null || { echo "labmac: unknown job $j" >&2; exit 2; }
	labrun cancel "$j"
	ssh -o BatchMode=yes "$ssh" "cd ~/$m && tools/agentreap.sh maclab-$j; tools/agentreap.sh --list" ;;
fetch)
	j=${1:?job}; dest=${2:-provingground-out/mac-$j}; read -r _ host ssh _m < "$state/$j" 2>/dev/null || { echo "labmac: unknown job $j" >&2; exit 2; }
	mkdir -p "$dest" && rsync -a "$ssh:maclab/runs/$j/" "$dest/" && echo "labmac: fetched to $dest" ;;
sync-corpus)
	src=; while [ $# -gt 0 ]; do case $1 in --host) host=${2:-m4}; shift 2 ;; *) src=$1; shift ;; esac; done; sel
	: "${src:=${MACLAB_CORPUS:?set MACLAB_CORPUS}}"; [ -d "$src" ] || { echo "labmac: corpus $src not found" >&2; exit 2; }
	rssh "mkdir -p maclab/corpus" && rsync -a --delete "$src/" "$ssh:maclab/corpus/" && echo "labmac: corpus synced from $src" ;;
setup)
	hostargs "$@"; sel
	labrun "$lh" --no-pull -- "tools/mac/pg-mac.sh setup" ;;
*) sed -n 2,13p "$0" >&2; exit 2 ;;
esac
