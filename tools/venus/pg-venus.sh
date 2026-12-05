#!/bin/bash
# Proving Ground entry on the Windows PC lab (card venuslab, docs/process/lab-routing-2026-12-05.md). Runs INSIDE the Linux distro of that
# PC (bash, GNU tools), started by tools/labvenus.sh; can also be run by hand from an unpacked tree.
#   tools/venus/pg-venus.sh [--ttl SECS] [--sc NAME] [--env K=V]... KIND [flags of the runner]
#   KIND run | bossarena | staged   as tools/mac/pg-mac.sh        capacity   one line, exit 75 when busy        setup   dirs, Go, engine check
#        clean   remove old runs and old trees
# The PC is the owner's personal machine: everything runs at nice 19 and idle IO priority on 6 of the 8 cores (taskset), at most 3 slots.
# The owner-activity guard is on the Windows side (capacity-venus.ps1 before a start, watch-venus.ps1 while the job runs, both started by
# tools/labvenus.sh): Windows interop is not available to a process started over ssh, so this script cannot call it.
# Results: ~/venuslab/runs/<job>/ (out/, log, RUN.txt). Env: VENUSLAB_HOME (~/venuslab), VENUSLAB_KEEP_DAYS (7), VENUSLAB_SLOTS (3),
# VENUSLAB_CPUS (0-5), PG_D2D_BIN.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd)
VL=${VENUSLAB_HOME:-$HOME/venuslab}
mkdir -p "$VL/bin" "$VL/engine" "$VL/corpus" "$VL/sc" "$VL/runs" "$VL/procs" "$VL/pg" "$VL/chains" "$VL/home" "$VL/tree"
cap=${VENUSLAB_SLOTS:-3}; cpus=${VENUSLAB_CPUS:-0-5}; role=winpc-linux
export PATH=$VL/sdk/go/bin:/usr/local/bin:/usr/bin:/bin:$PATH
export GOROOT=$VL/sdk/go GOCACHE=$VL/home/.cache/go-build GOPATH=$VL/home/go GOFLAGS=-buildvcs=false GOTOOLCHAIN=local SDL_AUDIODRIVER=dummy TMPDIR=/tmp

running() { ps -eo args= | grep -c '[d]2d\.real.* --lockstep'; }
capacity() { # capacity [N]: exit 75 NO, one verdict line
	local add=${1:-1} run mem load n why=
	run=$(running); mem=$(awk '/^MemAvailable:/{print int($2/1048576)}' /proc/meminfo); load=$(cut -d' ' -f1 /proc/loadavg)
	n=6; [ "$cpus" = 0-5 ] || n=$(nproc)
	[ $((run + add)) -le "$cap" ] || why="$why slots $run + $add > cap $cap;"
	[ "${mem:-0}" -ge $((3 + 2 * add)) ] || why="$why memory available ${mem} GB < $((3 + 2 * add)) GB;"
	[ "$(awk -v l="$load" -v n="$n" 'BEGIN{print (l/n > 2.0) ? 1 : 0}')" = 0 ] || why="$why load1 $load per $n cores > 2.0;"
	if [ -n "$why" ]; then echo "venuslab busy:$why"; return 75; fi
	echo "venuslab ok: slots $run/$cap, memory ${mem} GB, load1 $load"; return 0
}
setup() {
	[ -x "$VL/sdk/go/bin/go" ] || { echo "pg-venus: no Go in $VL/sdk/go (labvenus.sh setup ships it)" >&2; return 1; }
	[ -x "$VL/engine/d2d.lab" ] || { echo "pg-venus: no lab engine in $VL/engine (labvenus.sh setup ships it)" >&2; return 1; }
	[ -e "$VL/data/d2data.mpq" ] || { echo "pg-venus: no game data links in $VL/data (labvenus.sh setup)" >&2; return 1; }
}
clean() { # old runs and old unpacked trees (disk is plentiful, but this is the owner's PC)
	find "$VL/runs" "$VL/pg" "$VL/tree" -mindepth 1 -maxdepth 1 -mtime +"${VENUSLAB_KEEP_DAYS:-7}" -exec rm -rf {} + 2>/dev/null
	return 0
}

ttl= sc=
while [ $# -gt 0 ]; do
	case $1 in
	--ttl) ttl=${2:-}; shift 2 ;;
	--sc) sc=${2:-}; shift 2 ;;
	--env) export "${2:?--env K=V}"; shift 2 ;;
	*) break ;;
	esac
done
kind=${1:-}; [ $# -gt 0 ] && shift
case $kind in
capacity) setup >/dev/null 2>&1; capacity "${1:-1}"; exit $? ;;
setup) setup && echo "pg-venus: setup ok ($VL, cap $cap, cpus $cpus, role $role)"; exit $? ;;
clean) clean; echo "pg-venus: cleaned runs older than ${VENUSLAB_KEEP_DAYS:-7} days"; exit 0 ;;
run|bossarena|staged) ;;
*) sed -n 2,5p "$0" >&2; exit 2 ;;
esac
setup || exit 1
clean
v=$(capacity 1) || { echo "pg-venus: $v" >&2; exit 75; }

job=${LABVENUS_JOB:-manual-$(date +%Y%m%d-%H%M%S)}; RUN=$VL/runs/$job; mkdir -p "$RUN"
{ echo "job: $job"; echo "kind: $kind $*"; echo "host_role: $role"; echo "bot_tree: $(cat "$repo/.venus-commit" 2>/dev/null || (cd "$repo" && git rev-parse --short HEAD 2>/dev/null) || echo tree)"
  echo "engine: $(sed -n 1p "$VL/engine/ENGINE.txt")"; echo "engine_sha256: $(sha256sum "$VL/engine/d2d.real" | cut -d' ' -f1)"; echo "go: $(go version)"; } > "$RUN/RUN.txt"

args=(); haspar=; hasdir=; prev=
for a in "$@"; do
	if [ "$prev" = -parallel ] && [ "$a" -gt "$cap" ] 2>/dev/null; then echo "pg-venus: -parallel $a clamped to $cap" >&2; a=$cap; fi
	[ "$a" = -parallel ] && haspar=1; [ "$a" = -dir ] && hasdir=1
	args+=("$a"); prev=$a
done
[ -n "$sc" ] && [ -z "$hasdir" ] && args+=(-dir "$VL/sc/$sc")
if [ "$kind" = run ] && [ -z "$haspar" ]; then args+=(-parallel "$cap"); fi

export D2SCEN_SNAP_ROOT=${D2SCEN_SNAP_ROOT:-$RUN/snaps}
export PG_DIR=$VL/pg/$job PG_D2D_BIN=${PG_D2D_BIN:-$VL/engine/d2d.lab} PG_DATA=$VL/data PG_HERO_CORPUS=${PG_HERO_CORPUS:-$VL/corpus}
export D2D_HOST_ROLE=$role D2D_PROCS_DIR=$VL/procs D2D_SLOTS=$cap D2D_AGENT=venuslab-$job PG_MIN_MB=${PG_MIN_MB:-2500}
export HOME=$VL/home # slot dirs, XDG and the lab ledger of this job stay under the lab folder, never in the owner's other areas
cd "$repo" || exit 2
case $kind in
run) cmd=("$repo/tools/provingground/run.sh" ${args[@]+"${args[@]}"} -out "$RUN/out") ;;
bossarena) mkdir -p "$RUN/out"; cmd=("$repo/tools/provingground/bossarena.sh" ${args[@]+"${args[@]}"} -out "$RUN/out") ;;
staged)
	[ -x "$repo/tools/provingground/staged.sh" ] || { echo "pg-venus: tools/provingground/staged.sh is not in this tree" >&2; exit 2; }
	[ ${#args[@]} -ge 2 ] || { echo "pg-venus: staged needs CLASS SEED" >&2; exit 2; }
	c=$(echo "${args[0]}" | tr A-Z a-z)
	cmd=("$repo/tools/provingground/staged.sh" "${args[0]}" "${args[1]}" "$VL/chains/chain-$c-${args[1]}") ;;
esac
default_ttl=7200; [ "$kind" = run ] || default_ttl=28800; [ "$kind" != staged ] || default_ttl=40000
echo "pg-venus: job $job kind $kind role $role slots<=$cap cpus $cpus ttl ${ttl:-$default_ttl}s run dir $RUN"

"$repo/tools/agentrun.sh" "venuslab-$job" --ttl "${ttl:-$default_ttl}" -- taskset -c "$cpus" nice -n 19 ionice -c3 "${cmd[@]}" 2>&1 | tee "$RUN/log"
rc=${PIPESTATUS[0]}
echo "rc $rc" >> "$RUN/RUN.txt"; echo "pg-venus: rc $rc, results in $RUN"
exit $rc
