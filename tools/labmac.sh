#!/bin/bash
# Remote dispatch of Proving Ground lab jobs to the Mac minis (card maclab, docs/process/mac-lab.md). Runs on the dev host / any agent box.
#   tools/labmac.sh run [--host m4|m1] [--ttl SECS] [--sc DIR] [--env K=V]... KIND [runner flags]    one detached job; prints the job id
#        KIND run | bossarena | staged   (tools/provingground/{run,bossarena,staged}.sh on the Mac, flags as there)
#        --sc DIR   a local scenario dir (rows) copied to the Mac and passed as -dir
#   tools/labmac.sh official [--host H] [--ttl SECS] [--dry] (--seeds "S S..." | --seeds-file F) ROW    certifying run (label OFFICIAL): ships a git bundle of
#        the CURRENT commit (clean tree, on origin/main, else refused), clones it on the Mac, reads the engine commit and the data version from the Mac's own records
#        (fails when missing), one attempt per seed (-parallel 1); F = one seed per line, # comments; --dry = everything except the game run; prints the job id
#        the mirror has no .git: run writes MIRROR_FACTS.json first (tools/mirrorfacts.sh: commit, clean, on origin/main, register hash) and sends it
#   tools/labmac.sh status [--host H]    capacity line, running lab processes, recent jobs
#   tools/labmac.sh tail JOB [-f]        the job's log (last 60 lines, or follow)
#   tools/labmac.sh cancel JOB           stop the job (labrun cancel + agentreap of its process group)
#   tools/labmac.sh fetch JOB [DEST] [--prune]   copy the result dir (default provingground-out/mac-JOB); --prune deletes the Mac copy after a clean copy
#   tools/labmac.sh prune [--host H] [--hours N]   remove finished run dirs older than N hours (default 6) on the Mac; never a running job's (labrun jobs + ps)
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
# prune_host HOURS: run the Mac-side prune (tools/mac/capacity-mac.sh --prune-only); ids that labrun lists as running are never touched
prune_host() {
	local keep; keep=$(labrun jobs 2>/dev/null | grep -i 'running' | grep -o '20[0-9]\{6\}-[0-9A-Za-z_-]*' | sort -u | tr '\n' ',' | sed 's/,$//')
	rssh "bash -s -- --prune-only --hours $1 --keep '$keep'" < tools/mac/capacity-mac.sh
}
# maybe_prune: before a capacity check, prune finished runs when the data volume has less than MACLAB_PRUNE_BELOW_GB (25) free
maybe_prune() {
	local fg; fg=$(rssh 'df -Pk "${MACLAB_HOME:-$HOME/maclab}" 2>/dev/null | awk "NR==2{print int(\$4/1048576)}"' 2>/dev/null)
	case $fg in ''|*[!0-9]*) return 0 ;; esac
	[ "$fg" -ge "${MACLAB_PRUNE_BELOW_GB:-25}" ] || { echo "labmac: $host has $fg GB free, pruning runs older than 6h" >&2; prune_host 6 >&2; }
}
# official_ledger DIR: the per-seed ledger of a fetched official job: DIR/ledger.jsonl (the runner's own lines of every seed, in seed order) and DIR/results.tsv
official_ledger() {
	local d=$1
	: > "$d/ledger.jsonl"
	for f in $(ls -d "$d"/seed-[0-9]* 2>/dev/null | grep -v '\.try' | sort -t- -k2 -n); do [ -f "$f/out/ledger.jsonl" ] && cat "$f/out/ledger.jsonl" >> "$d/ledger.jsonl"; done
	python3 -I - "$d" <<'PY'
import glob, json, os, sys
d = sys.argv[1]
rows = [["seed", "status", "label", "verdict", "seed_spent", "writes_after_start", "virtual_min", "code_commit", "engine_commit"]]
for p in sorted(glob.glob(d + "/seed-*/out/results.json"), key=lambda x: int(x.split("/seed-")[1].split("/")[0])):
    for r in json.load(open(p)).get("results", []):
        o = r.get("official") or {}
        w = next((a.get("got", "") for a in r.get("asserts", []) if a.get("kind") == "no_writes"), "")
        rows.append([r.get("seed"), r.get("status"), o.get("label"), o.get("verdict"), o.get("seed_spent"), w.replace("writes after start: ", ""), r.get("virtual_min"), o.get("code_commit"), o.get("engine_commit")])
open(d + "/results.tsv", "w").write("\n".join("\t".join("" if c is None else str(c) for c in r) for r in rows) + "\n")
print("labmac: wrote ledger.jsonl and results.tsv for %d seed(s)" % (len(rows) - 1))
PY
}
cmd=${1:-}; [ $# -gt 0 ] && shift
case $cmd in
official)
	ttl= dry= seeds= sf=
	while [ $# -gt 0 ]; do
		case $1 in
		--host) host=${2:-}; shift 2 ;;
		--ttl) ttl=${2:-}; shift 2 ;;
		--dry) dry=1; shift ;;
		--seeds) seeds=${2:-}; shift 2 ;;
		--seeds-file) sf=${2:-}; shift 2 ;;
		-*) echo "labmac official: unknown flag $1" >&2; exit 2 ;;
		*) break ;;
		esac
	done
	sel; row=${1:-}; [ -n "$row" ] && [ $# = 1 ] || { sed -n 2,8p "$0" >&2; exit 2; }
	if [ -n "$sf" ]; then [ -f "$sf" ] || { echo "labmac: seeds file $sf not found" >&2; exit 2; }; seeds="$seeds $(sed 's/#.*//' "$sf" | tr -s ' \t\n,' ' ')"; fi
	seeds=$(echo "$seeds" | tr -s ' ,' ' ' | sed 's/^ //;s/ $//')
	[ -n "$seeds" ] || { echo "labmac official: no seeds (--seeds or --seeds-file)" >&2; exit 2; }
	for s in $seeds; do case $s in ''|*[!0-9]*) echo "labmac official: seed '$s' is not a number" >&2; exit 2 ;; esac; done
	# guards, before anything leaves this machine (the runner enforces them again on the Mac)
	[ -z "$(git status --porcelain)" ] || { echo "labmac official: refused, the working tree is dirty (untracked files count): commit or remove first" >&2; exit 3; }
	git fetch -q origin || { echo "labmac official: git fetch origin failed" >&2; exit 3; }
	head=$(git rev-parse HEAD); git merge-base --is-ancestor "$head" origin/main || { echo "labmac official: refused, HEAD ${head:0:12} is not on origin/main (merge first, then certify from main)" >&2; exit 3; }
	[ -f "tools/provingground/scenarios/official.json" ] && git cat-file -e "$head:tools/provingground/scenarios/official.json" || { echo "labmac official: no official rows at HEAD" >&2; exit 3; }
	grep -q "\"id\": *\"$row\"" tools/provingground/scenarios/official.json || { echo "labmac official: row $row is not in tools/provingground/scenarios/official.json" >&2; exit 2; }
	maybe_prune
	v=$(rssh 'bash -s' < tools/mac/capacity-mac.sh 2>&1); rc=$?
	[ $rc = 0 ] || { echo "labmac: $host busy, nothing started: $v" >&2; exit 75; }
	echo "labmac: $host $v" >&2
	stamp=official-$(date +%Y%m%d-%H%M%S)-${head:0:8}
	tmp=$(mktemp -d "${TMPDIR:-/tmp}/labmac-official.XXXXXX") || exit 4
	trap 'rm -rf "$tmp"' EXIT INT TERM
	# the Mac keeps a bare mirror of origin/main: ship only what it lacks (a full bundle on the first run)
	base=$(rssh 'git -C maclab/official/mirror.git rev-parse --verify -q refs/heads/main 2>/dev/null' || true)
	range=origin/main; omsha=$(git rev-parse origin/main)
	if [ -n "$base" ] && git cat-file -e "$base^{commit}" 2>/dev/null && git merge-base --is-ancestor "$base" origin/main; then
		if [ "$base" = "$omsha" ]; then range=; else range="$base..origin/main"; fi
	fi
	rssh "mkdir -p maclab/official && { [ -d maclab/official/mirror.git ] || git init -q --bare maclab/official/mirror.git; }" || exit 4
	if [ -n "$range" ]; then
		git bundle create "$tmp/o.bundle" $range >/dev/null 2>&1 || { echo "labmac: git bundle failed" >&2; exit 4; }
		rsync -a "$tmp/o.bundle" "$ssh:maclab/official/$stamp.bundle" || { echo "labmac: shipping the bundle failed" >&2; exit 4; }
		rssh "git -C maclab/official/mirror.git fetch -q ~/maclab/official/$stamp.bundle +refs/remotes/origin/main:refs/heads/main; rm -f maclab/official/$stamp.bundle" || { echo "labmac: the Mac could not read the bundle" >&2; exit 4; }
	fi
	rssh "set -e; cd maclab/official && rm -rf $stamp && mkdir $stamp && git clone -q mirror.git $stamp/repo && cd $stamp/repo && git checkout -q --detach $head && git rev-parse --verify -q refs/remotes/origin/main >/dev/null && [ -z \"\$(git status --porcelain)\" ]" || { echo "labmac: the clone on the Mac is not clean at $head" >&2; exit 4; }
	facts=$(rssh "bash maclab/official/$stamp/repo/tools/mac/official-mac.sh facts") || { echo "labmac official: the Mac cannot name its engine commit or data version (see above); nothing started" >&2; exit 3; }
	echo "labmac: $head on $host; $(echo "$facts" | tr '\n' ' ')" >&2
	if [ -n "$dry" ]; then
		rssh "PATH=\$HOME/.local/go/bin:\$PATH; command -v go >/dev/null && command -v git >/dev/null; rc=\$?; rm -rf ~/maclab/official/$stamp; exit \$rc" || { echo "labmac official: no go on the Mac" >&2; exit 4; }
		echo "labmac: dry run ok (guards, bundle, clone at $head, facts); nothing was run" >&2; exit 0
	fi
	inner="bash \"\$HOME/maclab/official/$stamp/repo/tools/mac/official-mac.sh\" drive $stamp $(printf '%q' "$row") $seeds"
	[ -z "$ttl" ] || inner="OFFICIAL_TTL=$ttl $inner"
	jid=$(labrun "$lh" --detach --no-pull -- "$inner" | tail -1) || exit 4
	case $jid in 20*) ;; *) echo "labmac: labrun did not give a job id: $jid" >&2; exit 4 ;; esac
	echo "$jid $host $ssh $(mirror) $stamp" > "$state/$jid"
	echo "$jid"; echo "labmac: official job $jid on $host (results maclab/runs/$stamp); follow: tools/labmac.sh tail $jid | cancel $jid | fetch $jid (writes ledger.jsonl and results.tsv)" >&2 ;;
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
	maybe_prune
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
	# the mirror has no .git: ship what git says here and now, so the run label basis can be computed there (MIRROR_FACTS.json)
	tools/mirrorfacts.sh || { echo "labmac: could not write MIRROR_FACTS.json; nothing started" >&2; exit 4; }
	jid=$(labrun "$lh" --detach --no-pull --send MIRROR_FACTS.json -- "$inner" | tail -1) || exit 4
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
	j=${1:?job}; read -r _ host ssh m _stamp < "$state/$j" 2>/dev/null || { echo "labmac: unknown job $j" >&2; exit 2; }
	labrun cancel "$j"
	ssh -o BatchMode=yes "$ssh" "cd ~/$m && tools/agentreap.sh maclab-$j; for d in \$(ls ~/maclab/runs | grep \"^${_stamp:-NONE}-s\"); do tools/agentreap.sh maclab-\$d; done; tools/agentreap.sh --list" ;;
prune)
	hours=6; while [ $# -gt 0 ]; do case $1 in --host) host=${2:-m4}; shift 2 ;; --hours) hours=${2:-}; shift 2 ;; *) echo "labmac prune: unknown arg $1" >&2; exit 2 ;; esac; done
	case $hours in ''|*[!0-9]*) echo "labmac prune: --hours needs a number" >&2; exit 2 ;; esac
	sel; echo "== $host" >&2; prune_host "$hours" ;;
fetch)
	pr=; a=(); for x in "$@"; do if [ "$x" = --prune ]; then pr=1; else a+=("$x"); fi; done; set -- ${a[@]+"${a[@]}"}
	j=${1:?job}; dest=${2:-provingground-out/mac-$j}; read -r _ host ssh _m _stamp < "$state/$j" 2>/dev/null || { echo "labmac: unknown job $j" >&2; exit 2; }
	[ -n "${_stamp:-}" ] && src=$_stamp || src=$j
	mkdir -p "$dest" && rsync -a "$ssh:maclab/runs/$src/" "$dest/" && echo "labmac: fetched to $dest" || exit 4
	[ -z "${_stamp:-}" ] || official_ledger "$dest" || exit 4
	if [ -n "$pr" ]; then rssh "rm -rf \"\$HOME/maclab/runs/$src\"" && echo "labmac: removed maclab/runs/$src on $host after the fetch" >&2; fi ;;
sync-corpus)
	src=; while [ $# -gt 0 ]; do case $1 in --host) host=${2:-m4}; shift 2 ;; *) src=$1; shift ;; esac; done; sel
	: "${src:=${MACLAB_CORPUS:?set MACLAB_CORPUS}}"; [ -d "$src" ] || { echo "labmac: corpus $src not found" >&2; exit 2; }
	rssh "mkdir -p maclab/corpus" && rsync -a --delete "$src/" "$ssh:maclab/corpus/" && echo "labmac: corpus synced from $src" ;;
setup)
	hostargs "$@"; sel
	labrun "$lh" --no-pull -- "tools/mac/pg-mac.sh setup" ;;
*) sed -n 2,13p "$0" >&2; exit 2 ;;
esac
