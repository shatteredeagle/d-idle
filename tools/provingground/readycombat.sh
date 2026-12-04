#!/bin/bash
# Card readycombat (TASK-1603): one arm of an A/B over seeds, N at a time, through the Proving Ground runner.
#   tools/provingground/readycombat.sh OUTDIR EXP ARM KNOBS SCENARIO CLASS SEED...
# KNOBS is the D2SCEN_KNOBS text ("knob=value,knob=value", numbers only; "" for none). Run it on the worker host from the
# checkout, after run.sh built d2scenario and d2bot into $PG_DIR/bin (run.sh -dry-run does not build; run one cheap
# scenario once). Every run takes a hidden lab slot (tools/d2dslot.sh), lockstep clock, nice 19. A run that ends BLOCKED
# (no slot within the wait) is repeated up to 3 times. Output: OUTDIR/EXP/ARM-CLASS-sSEED/ per run, then
#   python3 tools/provingground/readycombat_stats.py --summary LABEL='OUTDIR/EXP/ARM-*' ...
# Env: PG_DIR (default $HOME/d2d-lab/readycombat/w), PG_D2D_BIN (lab d2d), PG_DATA (MPQ dir), BATCH_P (parallel, default 3).
out=$1 exp=$2 arm=$3 knobs=$4 scen=$5 cls=$6; shift 6
here=$(cd "$(dirname "$0")" && pwd); R=$(cd "$here/../.." && pwd)
W=${PG_DIR:-$HOME/d2d-lab/readycombat/w}
export D2D_BIN=${PG_D2D_BIN:?set PG_D2D_BIN} D2D_DATA=${PG_DATA:?set PG_DATA} D2BOT_BIN=$W/bin/d2bot D2D_HOST_ROLE=builder
export D2LOD_BOT_COMMIT=$(git -C "$R" rev-parse --short HEAD) D2SCEN_KNOBS=$knobs
cd "$R" || exit 2
one() {
	s=$1; o=$out/$exp/$arm-$cls-s$s
	for try in 1 2 3; do
		rm -rf "$o"
		nice -n 19 "$W/bin/d2scenario" run -slot "$R/tools/d2dslot.sh" -out "$o" -id "$scen" -class "$cls" -seed "$s" -parallel 1 >"$o.log" 2>&1
		grep -q '"status": "BLOCKED"' "$o/results.json" 2>/dev/null || break
		echo "blocked, retry $try" >>"$o.retries"
	done
}
mkdir -p "$out/$exp"
for s in "$@"; do
	one "$s" &
	while [ "$(jobs -r | wc -l)" -ge "${BATCH_P:-3}" ]; do sleep 3; done
done
wait
