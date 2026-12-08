#!/bin/bash
# Remote dispatch of Proving Ground lab jobs to the lab on the owner's Windows PC (card venuslab, docs/process/lab-routing-2026-12-05.md).
# The jobs run in a Linux distro (WSL2) of that PC: native x86_64 lab engine, nice 19, 6 of 8 cores, at most 3 slots, a watchdog that
# stops the job when the owner is using the PC. Same shape as tools/labmac.sh; runs on the dev host / any agent box.
#   tools/labwin.sh run [--ttl SECS] [--sc DIR] [--env K=V]... KIND [runner flags]   one detached job; prints the job id
#        KIND run | bossarena | staged   (tools/provingground/{run,bossarena,staged}.sh there, flags as there; -out is set for you)
#   tools/labwin.sh status             capacity line, running lab processes, recent jobs
#   tools/labwin.sh tail JOB [-f]      the job's log (last 60 lines, or follow)
#   tools/labwin.sh cancel JOB         stop the job (agentreap of its process group)
#   tools/labwin.sh fetch JOB [DEST]   copy the result dir (default provingground-out/win-JOB)
#   tools/labwin.sh sync-corpus [SRC]  hero corpus (LABWIN_CORPUS dir) to the lab
#   tools/labwin.sh setup              once: dirs, Go toolchain, lab engine with its libraries, game data links, guard script
# Exit 75 = the PC is busy or the owner is using it (nothing started). Results stay on the PC under ~/venuslab/runs/JOB until fetched.
# Config (never in the repo): ~/.config/d2lab/labwin.env or the environment: LABWIN_SSH (ssh alias of the PC), LABWIN_DISTRO, LABWIN_USER,
# LABWIN_STAGE (a folder on the PC's C: drive in ssh/scp form, e.g. C:/d2lab/venuslab), LABWIN_CORPUS (hero corpus dir here),
# LABWIN_ENGINE_SRC (setup only: ssh_alias:dir holding d2d.lab and BUILD.txt), LABWIN_GAMEDATA (dir of the owner's game MPQs inside the distro).
set -u
repo=$(cd "$(dirname "$0")/.." && pwd); cd "$repo" || exit 2
envf=${LABWIN_ENV:-$HOME/.config/d2lab/labwin.env}
if [ -f "$envf" ]; then
	while IFS='=' read -r k v; do case $k in ''|\#*) continue ;; esac; eval "[ -n \"\${$k:-}\" ] || export $k=\"\$v\""; done < "$envf"
fi
: "${LABWIN_SSH:?set LABWIN_SSH (~/.config/d2lab/labwin.env)}" "${LABWIN_DISTRO:?set LABWIN_DISTRO}" "${LABWIN_USER:?set LABWIN_USER}" "${LABWIN_STAGE:?set LABWIN_STAGE}"
state=${LABVENUS_STATE:-$HOME/.cache/labvenus}; mkdir -p "$state"
SSHO=(-o BatchMode=yes -o ConnectTimeout=10)
# every /tmp file this invocation builds is listed here and removed on every exit path (a busy or unreachable lab must not leak ~270 MB tarballs)
TMPF=()
cleanup() { [ ${#TMPF[@]} -eq 0 ] || rm -f -- "${TMPF[@]}"; }
trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM
quiet() { grep -v -E 'post-quantum|store now, decrypt|server may need to be upgraded|^$'; }
# wsl: run a bash script (stdin) in the lab distro as the lab user; extra args are the script's $1...
wsl() { ssh "${SSHO[@]}" "$LABWIN_SSH" "wsl -d $LABWIN_DISTRO -u $LABWIN_USER -e bash -s -- $*" 2> >(quiet >&2); }
# the staging folder on the PC as the distro sees it
stage_wsl=/mnt/$(echo "$LABWIN_STAGE" | sed -E 's#^([A-Za-z]):.*#\L\1#')$(echo "$LABWIN_STAGE" | sed -E 's#^[A-Za-z]:##')
put() { scp -q "${SSHO[@]}" "$@" "$LABWIN_SSH:$LABWIN_STAGE/in/" 2> >(quiet >&2); }
guard_win() { # the owner-activity check, run on the Windows side (exit 75 = the owner is using the PC); prints the verdict
	local enc; enc=$(iconv -f utf-8 -t utf-16le tools/winlab/capacity-winpc.ps1 | base64 -w0)
	ssh "${SSHO[@]}" "$LABWIN_SSH" "powershell -NoProfile -EncodedCommand $enc" 2>/dev/null | grep -E '^winpc ' | tail -1
	return "${PIPESTATUS[0]}"
}
ctl_ship() { # the scripts of the lab side, refreshed on every run
	ssh "${SSHO[@]}" "$LABWIN_SSH" "New-Item -ItemType Directory -Force '$LABWIN_STAGE/in' | Out-Null" 2>&1 | quiet >/dev/null
	put tools/winlab/pg-winlab.sh tools/winlab/capacity-winpc.ps1 tools/winlab/watch-winpc.ps1 || return 1
	scp -q "${SSHO[@]}" tools/winlab/capacity-winpc.ps1 tools/winlab/watch-winpc.ps1 "$LABWIN_SSH:$LABWIN_STAGE/" 2> >(quiet >&2) || return 1
	wsl <<EOS
VL=\$HOME/venuslab; mkdir -p \$VL/ctl/tools/winlab; cp $stage_wsl/in/pg-winlab.sh $stage_wsl/in/capacity-winpc.ps1 \$VL/ctl/tools/winlab/; chmod +x \$VL/ctl/tools/winlab/pg-winlab.sh
EOS
}
cmd=${1:-}; [ $# -gt 0 ] && shift
case $cmd in
run)
	ttl= sc= envs=()
	while [ $# -gt 0 ]; do
		case $1 in
		--ttl) ttl=${2:-}; shift 2 ;;
		--sc) sc=${2:-}; shift 2 ;;
		--env) envs+=(--env "${2:-}"); shift 2 ;;
		*) break ;;
		esac
	done
	[ $# -ge 1 ] || { sed -n 6,8p "$0" >&2; exit 2; }
	ctl_ship || { echo "labvenus: cannot reach the lab" >&2; exit 4; }
	g=$(guard_win); rc=$?
	[ $rc = 0 ] || { echo "labvenus: the PC is in use, nothing started: $g" >&2; exit 75; }
	v=$(wsl <<< 'bash $HOME/venuslab/ctl/tools/winlab/pg-winlab.sh capacity 1' 2>&1); rc=$?
	[ $rc = 0 ] || { echo "labvenus: busy, nothing started: $v" >&2; exit 75; }
	echo "labvenus: $g; $v" >&2
	job=v$(date +%Y%m%d-%H%M%S)-$$
	scname=
	if [ -n "$sc" ]; then
		[ -d "$sc" ] || { echo "labvenus: --sc $sc is not a directory" >&2; exit 2; }
		scname=$(basename "$sc"); TMPF+=("/tmp/labvenus-sc-$job.tgz"); tar czf "/tmp/labvenus-sc-$job.tgz" -C "$sc" . && put "/tmp/labvenus-sc-$job.tgz" && rm -f "/tmp/labvenus-sc-$job.tgz" || exit 4
	fi
	# the tree: tracked and untracked files that are not ignored, the working copy as it is (uncommitted work included)
	TMPF+=("/tmp/labvenus-tree-$job.tgz")
	tools/mirrorfacts.sh || { echo "labvenus: could not write MIRROR_FACTS.json; nothing started" >&2; exit 4; }
	{ git ls-files -z --cached --others --exclude-standard; printf 'MIRROR_FACTS.json\0'; } | tar --null -T - -czf "/tmp/labvenus-tree-$job.tgz" 2>/dev/null || exit 4
	put "/tmp/labvenus-tree-$job.tgz" || exit 4; rm -f "/tmp/labvenus-tree-$job.tgz"
	inner="tools/winlab/pg-winlab.sh"; [ -z "$ttl" ] || inner="$inner --ttl $ttl"; [ -z "$scname" ] || inner="$inner --sc $scname"
	for a in ${envs[@]+"${envs[@]}"} "$@"; do inner="$inner $(printf '%q' "$a")"; done
	commit=$(git rev-parse --short HEAD 2>/dev/null || echo tree); git diff --quiet HEAD 2>/dev/null || commit="$commit+dirty"
	wsl <<EOS
set -e
VL=\$HOME/venuslab; T=\$VL/tree/$job; mkdir -p \$T; tar xzf $stage_wsl/in/labvenus-tree-$job.tgz -C \$T; rm -f $stage_wsl/in/labvenus-tree-$job.tgz; echo $commit > \$T/.lab-commit
if [ -n "$scname" ]; then mkdir -p \$VL/sc/$scname; tar xzf $stage_wsl/in/labvenus-sc-$job.tgz -C \$VL/sc/$scname; rm -f $stage_wsl/in/labvenus-sc-$job.tgz; fi
mkdir -p \$VL/runs
cd \$T
LABVENUS_JOB=$job setsid nohup bash $inner > \$VL/runs/$job.start.log 2>&1 < /dev/null &
pid=\$!; sleep 4 # the session must outlive the start: a job whose launcher exits at once is killed with it
kill -0 \$pid 2>/dev/null && echo started || { echo "job did not start: \$(cat \$VL/runs/$job.start.log)"; exit 1; }
EOS
	[ $? = 0 ] || { echo "labvenus: the job did not start" >&2; exit 4; }
	echo "$job" > "$state/$job"
	# the owner watchdog: a Windows-side process (CIM, so it outlives this ssh session); it stops the job when the owner starts using the PC
	ssh "${SSHO[@]}" "$LABWIN_SSH" "\$r = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{CommandLine = 'powershell -NoProfile -ExecutionPolicy Bypass -File $LABWIN_STAGE/watch-winpc.ps1 -Job $job -Distro $LABWIN_DISTRO -User $LABWIN_USER -Dir $LABWIN_STAGE -MaxSecs ${ttl:-28800}'}; \$r.ReturnValue" 2>/dev/null | tr -d '\r' | grep -qx 0 || echo "labvenus: WARNING the owner watchdog did not start" >&2
	echo "$job"; echo "labvenus: job $job; follow: tools/labwin.sh tail $job | status | cancel $job | fetch $job" >&2 ;;
status)
	ctl_ship || exit 4
	echo "== $(guard_win)"
	wsl <<'EOS'
VL=$HOME/venuslab
echo "== $(bash $VL/ctl/tools/winlab/pg-winlab.sh capacity 1 2>&1)"
ls -t $VL/runs 2>/dev/null | grep -v start.log | head -8 | while read j; do printf '%s  %s\n' "$j" "$(tail -1 $VL/runs/$j/RUN.txt 2>/dev/null)"; done
ps -eo pid=,etime=,args= | grep -E '[d]2d\.real.* --lockstep|[d]2scenario' | cut -c1-120
EOS
	;;
tail)
	j=${1:?job}; shift
	if [ "${1:-}" = -f ]; then wsl <<< "tail -n 60 -f \$HOME/venuslab/runs/$j/log"; else wsl <<< "tail -n 60 \$HOME/venuslab/runs/$j/log 2>/dev/null || tail -n 60 \$HOME/venuslab/runs/$j.start.log"; fi ;;
cancel)
	j=${1:?job}
	wsl <<EOS
VL=\$HOME/venuslab; T=\$VL/tree/$j; [ -d \$T ] || { echo "unknown job $j"; exit 2; }
D2D_PROCS_DIR=\$VL/procs \$T/tools/agentreap.sh venuslab-$j; D2D_PROCS_DIR=\$VL/procs \$T/tools/agentreap.sh --list
EOS
	;;
fetch)
	j=${1:?job}; dest=${2:-provingground-out/win-$j}
	ssh "${SSHO[@]}" "$LABWIN_SSH" "New-Item -ItemType Directory -Force '$LABWIN_STAGE/out' | Out-Null" 2>&1 | quiet >/dev/null
	wsl <<< "tar czf $stage_wsl/out/$j.tgz -C \$HOME/venuslab/runs $j" || exit 4
	TMPF+=("/tmp/labvenus-$j.tgz"); mkdir -p "$dest" && scp -q "${SSHO[@]}" "$LABWIN_SSH:$LABWIN_STAGE/out/$j.tgz" "/tmp/labvenus-$j.tgz" 2> >(quiet >&2) && tar xzf "/tmp/labvenus-$j.tgz" -C "$dest" --strip-components=1 && rm -f "/tmp/labvenus-$j.tgz" \
		&& wsl <<< "rm -f $stage_wsl/out/$j.tgz" && echo "labvenus: fetched to $dest" ;;
sync-corpus)
	src=${1:-${LABWIN_CORPUS:?set LABWIN_CORPUS}}; [ -d "$src" ] || { echo "labvenus: corpus $src not found" >&2; exit 2; }
	ssh "${SSHO[@]}" "$LABWIN_SSH" "New-Item -ItemType Directory -Force '$LABWIN_STAGE/in' | Out-Null" 2>&1 | quiet >/dev/null
	TMPF+=(/tmp/labvenus-corpus.tar); tar cf /tmp/labvenus-corpus.tar -C "$src" . && put /tmp/labvenus-corpus.tar && rm -f /tmp/labvenus-corpus.tar || exit 4
	wsl <<EOS && echo "labvenus: corpus synced from $src"
VL=\$HOME/venuslab; rm -rf \$VL/corpus; mkdir -p \$VL/corpus; tar xf $stage_wsl/in/labvenus-corpus.tar -C \$VL/corpus; rm -f $stage_wsl/in/labvenus-corpus.tar
EOS
	;;
setup)
	# idempotent. Go: the local toolchain is shipped when the lab has none. Engine: the lab engine of LABWIN_ENGINE_SRC plus the libraries it was
	# linked against (the distro's glibc is older, so the engine runs through the bundled loader). Game data: links to the MPQs of the
	# owner's own install in the distro (LABWIN_GAMEDATA); nothing of Blizzard's is copied into this repo or the forge.
	ctl_ship || exit 4
	TMPF+=(/tmp/labvenus-go.tgz /tmp/labvenus-d2d.lab /tmp/labvenus-BUILD.txt /tmp/labvenus-vlib.tgz)
	have=$(wsl <<< '[ -x $HOME/venuslab/sdk/go/bin/go ] && echo go; [ -x $HOME/venuslab/engine/d2d.lab ] && echo engine') 
	case $have in *go*) ;; *) goroot=$(go env GOROOT) && tar czf /tmp/labvenus-go.tgz -C "$(dirname "$goroot")" "$(basename "$goroot")" && put /tmp/labvenus-go.tgz && rm -f /tmp/labvenus-go.tgz || exit 4
		wsl <<EOS
VL=\$HOME/venuslab; mkdir -p \$VL/sdk; tar xzf $stage_wsl/in/labvenus-go.tgz -C \$VL/sdk; [ -d \$VL/sdk/go ] || mv \$VL/sdk/\$(ls \$VL/sdk | head -1) \$VL/sdk/go; rm -f $stage_wsl/in/labvenus-go.tgz
EOS
	;; esac
	case $have in *engine*) ;; *) src=${LABWIN_ENGINE_SRC:?set LABWIN_ENGINE_SRC (ssh_alias:dir with d2d.lab and BUILD.txt)}; sh=${src%%:*}; sd=${src#*:}
		ssh "${SSHO[@]}" "$sh" "cat $sd/d2d.lab" > /tmp/labvenus-d2d.lab 2>/dev/null && ssh "${SSHO[@]}" "$sh" "cat $sd/BUILD.txt" > /tmp/labvenus-BUILD.txt 2>/dev/null || { echo "labvenus: cannot read the engine from $src" >&2; exit 4; }
		ssh "${SSHO[@]}" "$sh" "rm -rf /tmp/vlib && mkdir /tmp/vlib && ldd $sd/d2d.lab | while read a b c d; do case \"\$a\" in linux-vdso*) ;; /lib64/*) cp -L /usr/lib64/ld-linux-x86-64.so.2 /tmp/vlib/ ;; *) [ -n \"\$c\" ] && cp -L \"\$c\" /tmp/vlib/\$a ;; esac; done; tar czf - -C /tmp vlib" > /tmp/labvenus-vlib.tgz 2>/dev/null || exit 4
		put /tmp/labvenus-d2d.lab /tmp/labvenus-BUILD.txt /tmp/labvenus-vlib.tgz || exit 4; rm -f /tmp/labvenus-d2d.lab /tmp/labvenus-BUILD.txt /tmp/labvenus-vlib.tgz
		wsl <<EOS
VL=\$HOME/venuslab; E=\$VL/engine; mkdir -p \$E/lib; I=$stage_wsl/in
cp \$I/labvenus-d2d.lab \$E/d2d.real; chmod +x \$E/d2d.real; cp \$I/labvenus-BUILD.txt \$E/ENGINE.txt; tar xzf \$I/labvenus-vlib.tgz -C \$E/lib --strip-components=1; rm -f \$I/labvenus-d2d.lab \$I/labvenus-BUILD.txt \$I/labvenus-vlib.tgz
printf '#!/bin/sh\nd=\$(dirname "\$(readlink -f "\$0")")\nexec "\$d/lib/ld-linux-x86-64.so.2" --library-path "\$d/lib" "\$d/d2d.real" "\$@"\n' > \$E/d2d.lab; chmod +x \$E/d2d.lab
EOS
	;; esac
	wsl <<EOS
VL=\$HOME/venuslab; mkdir -p \$VL/{data,corpus,sc,runs,procs,pg,chains,tree,home}
for f in \$(ls ${LABWIN_GAMEDATA:-\$HOME/gamedata} | grep -i '\.mpq\$'); do ln -sf ${LABWIN_GAMEDATA:-\$HOME/gamedata}/\$f \$VL/data/\$f; done
bash \$VL/ctl/tools/winlab/pg-winlab.sh setup
EOS
	;;
*) sed -n 2,16p "$0" >&2; exit 2 ;;
esac
