#!/bin/bash
# G1 recertification drain (card andyrecert, docs/probes/andyrecert-runbook.md): the 20 control runs of the shipped line.
#   andyrecert.sh queue                 the 20 primary runs, one `ROW CLASS SEED` per line (Sorceress first: the long ones)
#   andyrecert.sh run ROW CLASS SEED    one run, foreground, result in $ANDY_OUT/ROW-SEED (never starts if the engine is not the pin)
#   andyrecert.sh drain [--dry]         tonight's share: up to 3 slots, each takes the next undone queue entry that still fits
#                                       before 07:00 EST (Sorceress needs 490 min left, Paladin 96); exits when nothing fits
# Env: PG_D2D_BIN (REQUIRED, a lab build whose file name holds the first 8 characters of the commit in release/fork-pins.json),
#      PG_DATA, PG_HERO_CORPUS as run.sh; ANDY_OUT (default ~/.cache/andyrecert/sum); ANDY_END_EPOCH (test override of 07:00 EST).
# Judge afterwards: tools/provingground/andyrecert.py report. Same rows may be re-run only on a spare seed (data/seeds/heldout.d/andyrecert.json).
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
out=${ANDY_OUT:-$HOME/.cache/andyrecert/sum}
pin=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' release/fork-pins.json | head -1)
queue() {
	python3 -I - <<'P'
import json
r = json.load(open("data/seeds/heldout.d/andyrecert.json"))["andyrecert_g1"]["seeds"]
for key, row, cls in (("sorc-b-recert", "level.fresh-andariel-sorc-b-recert", "Sorceress"), ("paladin-b-recert", "level.fresh-andariel-b-recert", "Paladin")):
    for s in r[key]:
        print(row, cls, s)
P
}
done_p() { grep -qs '^rc ' "$out/$1-$2/RUN.txt"; }
run_one() {
	row=$1; cls=$2; seed=$3
	case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "andyrecert: PG_D2D_BIN must be a build of the shipped engine $pin (release/fork-pins.json), got '${PG_D2D_BIN:-}'" >&2; return 2 ;; esac
	[ -x "$PG_D2D_BIN" ] || { echo "andyrecert: $PG_D2D_BIN is not executable" >&2; return 2; }
	W=$out/$row-$seed; mkdir -p "$W/out"
	export PG_DIR=$W/pg D2D_AGENT=andyrecert D2SCEN_SNAP_ROOT=$W/snaps PG_JOB=andyrecert-$row-$seed
	{ echo "tip $(git rev-parse HEAD)"; echo "engine $pin"; echo "bin $PG_D2D_BIN"; echo "row $row class $cls seed $seed"; echo "start $(date -u +%FT%TZ)"; } > "$W/RUN.txt"
	nice -n 19 tools/provingground/run.sh -id "$row" -class "$cls" -seed "$seed" -parallel 1 -out "$W/out" > "$W/run.log" 2>&1
	rc=$?
	echo "rc $rc" >> "$W/RUN.txt"; rm -rf "$W/snaps" "$W/pg"
	return $rc
}
end_epoch() { [ -n "${ANDY_END_EPOCH:-}" ] && { echo "$ANDY_END_EPOCH"; return; }; TZ=EST5 date -d "$( [ "$(TZ=EST5 date +%H)" -lt 7 ] && echo today || echo tomorrow) 07:00" +%s; }
case ${1:-} in
queue) queue ;;
run) shift; [ $# -eq 3 ] || { echo "usage: andyrecert.sh run ROW CLASS SEED" >&2; exit 2; }; run_one "$@" ;;
drain)
	dry=0; [ "${2:-}" = --dry ] && dry=1
	end=$(end_epoch); mkdir -p "$out"
	slot() { # one worker: claim by mkdir (atomic), stop when nothing fits the time left
		while :; do
			left=$(( (end - $(date +%s)) / 60 )); got=
			while read -r row cls seed; do
				done_p "$row" "$seed" && continue
				case $cls in Sorceress) need=490 ;; *) need=96 ;; esac
				[ "$left" -ge "$need" ] || continue
				mkdir "$out/$row-$seed.claim" 2>/dev/null || continue
				got="$row $cls $seed"; break
			done < <(queue)
			[ -n "$got" ] || return 0
			if [ "$dry" = 1 ]; then echo "slot $1 would run $got ($left min left)"; sleep 0; else echo "slot $1: $got"; run_one $got; fi
			[ "$dry" = 1 ] && { rmdir "$out/${got%% *}-${got##* }.claim"; return 0; }
			rmdir "$out/${got%% *}-${got##* }.claim"
		done
	}
	if [ "$dry" = 0 ]; then case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "andyrecert: PG_D2D_BIN must name a build of $pin" >&2; exit 2 ;; esac; fi
	for i in 1 2 3; do slot $i & done
	wait ;;
*) sed -n 2,9p "$0"; exit 2 ;;
esac
