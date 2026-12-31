#!/bin/bash
# Andariel door bench driver (card doorbench): hero saves taken at the Andariel door x variants x registered seeds, fight only.
#   doorbench.sh plan  [--keys K[=Class],..] [--variants v,..] [--seeds N]   the jobs, one `KEY CLASS VARIANT SEED` per line
#   doorbench.sh run   KEY CLASS VARIANT SEED                                one run, foreground, folder $DB_OUT/KEY-VARIANT-SEED
#   doorbench.sh batch [same flags as plan]                                  every undone job, DB_PAR (default 4, 1 to 6) at a time, lockstep, nice 19
#   doorbench.sh summary [--json]                                            per variant and per key x variant: runs, void, kills, deaths, mean life lost, mean virtual minutes
# Keys default to the two control keys (sorc-earned-before-andariel-2730, pal-earned-before-andariel-2628); a promoted doorbench-* key
# must say its class: --keys doorbench-x=Sorceress. Class and variant rows: tools/provingground/scenarios/doorbench.json (template rows;
# the driver rewrites pre.from_save, variant and the seed per run), variants: data/doorbench/variants.json, seeds: data/seeds/heldout.d/doorbench.json
# (a seed outside the variant's registered block is NO-GO, exit 2). --seeds N takes the first N of the block (default all 10).
# A variant may be VARIANT@BLOCK (baseline@slot2, potions-low@slot3): the variant unchanged, its seeds the registered block (folder name uses _at_).
# Result: one tab-separated line per run in $DB_OUT/results.tsv (key class variant seed end kill death life_lost virtual_min status rc);
# `end` is killed, died, timeout or void (a run with no judged result is void: not a miss, rerun it). Delete a run's folder to redo it.
# Env: DB_OUT (default ~/.cache/doorbench), DB_PAR, PG_D2D_BIN (must be a build of the pin in release/fork-pins.json),
#      PG_DATA and PG_HERO_CORPUS as run.sh (PG_HERO_CORPUS must hold the keys), DB_RUN_CMD (default tools/provingground/run.sh; tests).
# Start it through tools/agentrun.sh <agent> [--ttl SECS] -- tools/provingground/doorbench.sh batch ...; the window rules of the owner
# (docs/process/worker-capacity.md) are the operator's, this driver has no clock.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
py() { python3 -I "$here/doorbench.py" "$@"; }
out=${DB_OUT:-$HOME/.cache/doorbench}
pin=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' release/fork-pins.json | head -1)
[ -n "${PG_D2D_BIN:-}" ] || [ -z "${LABFORK:-}" ] || PG_D2D_BIN=$(ls "$LABFORK"/bin/d2d.*-"$pin"-linuxbuild 2>/dev/null | head -1)
export PG_D2D_BIN

run_one() {
	[ $# -eq 4 ] || { echo "usage: doorbench.sh run KEY CLASS VARIANT SEED" >&2; return 2; }
	key=$1; cls=$2; var=$3; seed=$4
	case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "doorbench: PG_D2D_BIN must be a build of the shipped engine $pin (release/fork-pins.json), got '${PG_D2D_BIN:-}'" >&2; return 2 ;; esac
	[ -x "$PG_D2D_BIN" ] || { echo "doorbench: $PG_D2D_BIN is not executable" >&2; return 2; }
	W=$out/$key-${var//@/_at_}-$seed
	grep -qsE '^rc ' "$W/RUN.txt" && { echo "doorbench: $W already done, skipped"; return 0; }
	rm -rf "$W"; mkdir -p "$W/out"
	rid=$(py row "$key" "$cls" "$var" "$seed" "$W/scen") || { rm -rf "$W"; return 2; }
	{ echo "tip $(git rev-parse HEAD 2>/dev/null || echo none)"; echo "engine $pin"; echo "bin $PG_D2D_BIN"; echo "row $rid class $cls seed $seed key $key variant $var"; echo "start $(date -u +%FT%TZ)"; } > "$W/RUN.txt"
	export PG_DIR=$W/pg D2D_AGENT=doorbench PG_JOB=doorbench-$key-${var//@/_at_}-$seed
	nice -n 19 ${DB_RUN_CMD:-tools/provingground/run.sh} -dir "$W/scen" -id "$rid" -class "$cls" -seed "$seed" -parallel 1 -out "$W/out" > "$W/run.log" 2>&1
	rc=$?
	echo "rc $rc" >> "$W/RUN.txt"
	rm -rf "$W/pg"
	py record "$W" >> "$out/results.tsv"
	return 0 # a red or void run is a result line, not a driver failure
}

case ${1:-} in
plan) shift; py plan "$@" ;;
run) shift; mkdir -p "$out"; run_one "$@" ;;
batch)
	shift
	par=${DB_PAR:-4}
	case $par in [1-6]) ;; *) echo "doorbench: DB_PAR must be 1 to 6, got '$par'" >&2; exit 2 ;; esac
	mkdir -p "$out"
	jobs=$(py plan "$@") || exit 2
	[ -n "$jobs" ] || { echo "doorbench: no jobs" >&2; exit 2; }
	case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "doorbench: PG_D2D_BIN must name a build of $pin" >&2; exit 2 ;; esac
	# xargs -P keeps `par` runs going; a finished folder (rc line) is skipped inside run_one, so a second batch resumes
	echo "$jobs" | DB_OUT=$out xargs -P "$par" -L1 "$0" run
	py summary "$out" ;;
summary) shift; py summary "$@" "$out" ;;
*) sed -n 2,9p "$0"; exit 2 ;;
esac
