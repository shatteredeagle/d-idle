#!/bin/bash
# Proving Ground entry on a Mac mini (card maclab, docs/process/mac-lab.md). Runs ON the Mac (bash 3.2, BSD tools), normally started
# by tools/labmac.sh through labrun from the mirrored tree; can also be run by hand from a checkout on the Mac.
#   tools/mac/pg-mac.sh [--ttl SECS] [--sc NAME] [--env K=V]... KIND [flags of the runner]
#   KIND run        tools/provingground/run.sh (d2scenario run); -dir is set from --sc NAME (rows in ~/maclab/sc/NAME) unless given
#        bossarena  tools/provingground/bossarena.sh (cells one after the other)
#        staged     tools/provingground/staged.sh CLASS SEED (chain dir ~/maclab/chains/chain-<class>-<seed>, resumes)
#        nightly    tools/provingground/nightly.sh --exec (the scheduled night; U on a Mac)
#        capacity   one line, exit 75 when busy       setup   shims, engine, dirs       clean   remove old runs
# Results: ~/maclab/runs/<job>/ (out/, log); the labrun mirror is never the result store (a re-sync would delete it).
# Env: MACLAB_HOME (~/maclab), MACLAB_KEEP_DAYS (7), PG_D2D_BIN, plus the MAC_* knobs of capacity-mac.sh.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd)
ML=${MACLAB_HOME:-$HOME/maclab}
mkdir -p "$ML/bin" "$ML/procs" "$ML/runs" "$ML/sc" "$ML/corpus" "$ML/engine" "$ML/pg" "$ML/chains"
export PATH=$ML/bin:$HOME/.local/go/bin:/usr/bin:/bin:/usr/sbin:/sbin:$PATH
export TMPDIR=/tmp GOFLAGS=-buildvcs=false GOTOOLCHAIN=local SDL_AUDIODRIVER=dummy
memgb=$(( $(sysctl -n hw.memsize 2>/dev/null || echo 0) / 1073741824 ))
if [ "$memgb" -ge 16 ]; then cap=${MAC_SLOT_CAP:-4}; role=mac-m4; else cap=${MAC_SLOT_CAP:-1}; role=mac-m1; fi

setup() {
	for t in flock setsid; do
		if [ ! -x "$ML/bin/$t" ] || [ "$repo/tools/macshims/$t/main.go" -nt "$ML/bin/$t" ]; then
			(cd "$repo" && go build -trimpath -o "$ML/bin/$t" "./tools/macshims/$t") || { echo "pg-mac: building $t failed" >&2; return 1; }
		fi
	done
	printf '#!/bin/sh\nexec shasum -a 256 "$@"\n' > "$ML/bin/sha256sum"; chmod +x "$ML/bin/sha256sum"
	[ -e "$ML/data" ] || ln -s "$HOME/Games/Diablo II" "$ML/data"
	if [ ! -x "$ML/engine/d2d.lab" ]; then
		src=$HOME/lab-trial/build/eng-b/apps/d2d/d2d
		if [ ! -x "$src" ] && [ -x "$HOME/didle-0.1.4/d2d/d2d" ]; then # M1: no native build, the macOS CI engine of the installed bundle (read-only copy, it targets macOS 15)
			cp -R "$HOME/didle-0.1.4/d2d/lib" "$ML/engine/lib" && cp "$HOME/didle-0.1.4/d2d/d2d" "$ML/engine/d2d.lab" || return 1
			{ echo "source: macOS CI engine of the installed didle bundle (fork pin line cbd04ef7b = lab line d7e6d7769 + CI/test commits), copied read-only"
			  echo "sha256: $(shasum -a 256 "$ML/engine/d2d.lab" | cut -d' ' -f1)"; echo "installed: $(date -u +%Y-%m-%dT%H:%M:%SZ)"; } > "$ML/engine/ENGINE.txt"; return 0
		fi
		[ -x "$src" ] || { echo "pg-mac: no lab engine: put d2d.lab and ENGINE.txt in $ML/engine (docs/process/mac-lab.md)" >&2; return 1; }
		cp "$src" "$ML/engine/d2d.lab"
		{ echo "source: native build of the lab line rebase-20261130-d7e6d776 (commit d7e6d7769aeffc95b19458974d806ed6bf8f3f60), D2D_GAME_ONLY, Release, macOS arm64"
		  echo "sha256: $(shasum -a 256 "$ML/engine/d2d.lab" | cut -d' ' -f1)"; echo "installed: $(date -u +%Y-%m-%dT%H:%M:%SZ)"; } > "$ML/engine/ENGINE.txt"
	fi
}
clean() { # old run output and trial output (disk is the M4's tight resource)
	find "$ML/runs" -mindepth 1 -maxdepth 1 -mtime +"${MACLAB_KEEP_DAYS:-7}" -exec rm -rf {} + 2>/dev/null
	find "$ML/pg" "$HOME/lab-trial" -maxdepth 1 \( -name 'out-*' -o -name 'manual-*' -o -name '[0-9]*' \) -mtime +"${MACLAB_KEEP_DAYS:-7}" -exec rm -rf {} + 2>/dev/null
	return 0
}

ttl=
sc=
while [ $# -gt 0 ]; do
	case $1 in
	--ttl) ttl=${2:-}; shift 2 ;;
	--sc) sc=${2:-}; shift 2 ;;
	--env) export "${2:?--env K=V}"; shift 2 ;; # e.g. D2SCEN_STOP_AFTER_SPLIT=andariel (the run then ends and writes results.json)
	*) break ;;
	esac
done
kind=${1:-}; [ $# -gt 0 ] && shift
case $kind in
capacity) exec "$here/capacity-mac.sh" --add "${1:-1}" ;;
setup) setup && echo "pg-mac: setup ok ($ML, cap $cap, role $role)"; exit $? ;;
clean) clean; echo "pg-mac: cleaned runs older than ${MACLAB_KEEP_DAYS:-7} days"; exit 0 ;;
run|bossarena|staged|nightly) ;;
*) sed -n 2,9p "$0" >&2; exit 2 ;;
esac
setup || exit 1
clean
"$here/capacity-mac.sh" --add 1 || exit 75 # same exit code as the Linux runner: busy

job=${LABRUN_JOB:-manual-$(date +%Y%m%d-%H%M%S)}; RUN=$ML/runs/$job; mkdir -p "$RUN"
{ echo "job: $job"; echo "kind: $kind $*"; echo "host_role: $role"; echo "bot_tree: $(cd "$repo" && git rev-parse --short HEAD 2>/dev/null || echo mirror)"
  cat "$ML/engine/ENGINE.txt"; } > "$RUN/RUN.txt"

# clamp -parallel to the slot cap (docs: the M4 runs at most 4 slots, the 8 GB M1 one)
args=(); haspar=; hasdir=; prev=
for a in "$@"; do
	if [ "$prev" = -parallel ] && [ "$a" -gt "$cap" ] 2>/dev/null; then echo "pg-mac: -parallel $a clamped to $cap" >&2; a=$cap; fi
	[ "$a" = -parallel ] && haspar=1; [ "$a" = -dir ] && hasdir=1
	args+=("$a"); prev=$a
done
[ -n "$sc" ] && [ -z "$hasdir" ] && args+=(-dir "$ML/sc/$sc")
if [ "$kind" = run ] && [ -z "$haspar" ]; then args+=(-parallel "$cap"); fi

export D2SCEN_SNAP_ROOT=${D2SCEN_SNAP_ROOT:-$RUN/snaps} # split snapshots per job (a shared root says "exists already" and stops the next run at once)
export PG_DIR=$ML/pg/$job PG_D2D_BIN=${PG_D2D_BIN:-$ML/engine/d2d.lab} PG_DATA=$ML/data PG_HERO_CORPUS=${PG_HERO_CORPUS:-$ML/corpus}
export D2D_HOST_ROLE=$role D2D_PROCS_DIR=$ML/procs D2D_SLOTS=$cap D2D_AGENT=maclab-$job PG_MIN_MB=${PG_MIN_MB:-0}
[ "$memgb" -lt 16 ] || :
cd "$repo" || exit 2
case $kind in
run) cmd=("$repo/tools/provingground/run.sh" ${args[@]+"${args[@]}"} -out "$RUN/out") ;;
bossarena) mkdir -p "$RUN/out"; cmd=("$repo/tools/provingground/bossarena.sh" ${args[@]+"${args[@]}"} -out "$RUN/out") ;;
nightly) cmd=("$repo/tools/provingground/nightly.sh" "$@") ;; # U: not run on a Mac yet (docs/process/mac-lab.md)
staged)
	[ -x "$repo/tools/provingground/staged.sh" ] || { echo "pg-mac: tools/provingground/staged.sh is not in this tree (card stagedtier not merged)" >&2; exit 2; }
	[ ${#args[@]} -ge 2 ] || { echo "pg-mac: staged needs CLASS SEED" >&2; exit 2; }
	c=$(echo "${args[0]}" | tr A-Z a-z)
	cmd=("$repo/tools/provingground/staged.sh" "${args[0]}" "${args[1]}" "$ML/chains/chain-$c-${args[1]}") ;;
esac
default_ttl=7200; [ "$kind" = run ] || default_ttl=28800; [ "$kind" != staged ] || default_ttl=40000
echo "pg-mac: job $job kind $kind role $role slots<=$cap ttl ${ttl:-$default_ttl}s run dir $RUN"
"$repo/tools/macshims/agentrun-mac.sh" "maclab-$job" --ttl "${ttl:-$default_ttl}" -- nice -n 19 "${cmd[@]}" 2>&1 | tee "$RUN/log"
rc=${PIPESTATUS[0]}
echo "rc $rc" >> "$RUN/RUN.txt"; echo "pg-mac: rc $rc, results in $RUN"
exit $rc
