#!/bin/bash
# G1 recertification drain (card andyrecert, docs/probes/andyrecert-runbook.md): the 20 control runs of the shipped line.
#   andyrecert.sh queue                 the 20 primary runs, one `ROW CLASS SEED` per line (Sorceress first: the long ones)
#   andyrecert.sh run ROW CLASS SEED    one run, foreground, result in $ANDY_OUT/ROW-SEED (never starts if the engine is not the pin)
#   andyrecert.sh drain [--dry]         tonight's share: ANDY_SLOTS slots (default 6), each takes the next undone queue entry that still
#                                       fits before the window end (start-by rule: Sorceress needs ANDY_NEED_SORC=490 min left, Paladin
#                                       ANDY_NEED_PAL=96); exits when nothing fits. Waits for the window start (not with --dry).
#                                       Claims are mkdir files, so a second `drain` (ANDY_SLOTS=2) adds slots to a running one.
#                                       A run still going at the window end is killed (timeout): RUN.txt gets `ttl`, no `rc` line,
#                                       i.e. NOT a try (delete its folder to rerun the same seed, the spare seeds stay unused).
#                                       A row whose virtual clock is frozen for ANDY_STALL_MIN (10) minutes is stopped by
#                                       stallwatch.sh: RUN.txt gets `STALLED: ...` and `INVALID-STALLED`, run_one returns 75
#                                       (not a try, not a pass; seed stays spent, morning.sh prints it).
# ANDY_TAPSKIP=N (unset = default: the harness tapper gives up optional quests after 2 parks; 0 = never) is exported as
#      D2SCEN_TAPSKIP and recorded as a `tapskip` line in RUN.txt, so the evidence shows the arm.
# ANDY_TAPSKIP_SEEDS="6112:0,6110:3": per-seed value, beats ANDY_TAPSKIP for that seed only; a malformed entry refuses to start (exit 2).
# Class filter: ANDY_CLASS=paladin (or sorceress) queues and drains one class only; unset keeps both, Sorceress first.
# Paladin start-by: ANDY_NEED_PAL minutes left needed (default ANDY_HERO_PAL_MIN + 10, ANDY_HERO_PAL_MIN default 86 = the old 96);
#      set ANDY_HERO_PAL_MIN to the measured wall minutes of one finished hero. A slot that cannot start any row prints REFUSED and why.
# Seeds: a queued or run seed missing from data/seeds/heldout.d/andyrecert.json (ANDY_SEEDS overrides the path) prints NO-GO and exits 2.
# Env: PG_D2D_BIN (default: the pin's build under $LABFORK/bin (LABFORK from the environment or local.env); else a lab build whose file name holds the first 8 characters of the commit in release/fork-pins.json),
#      PG_DATA, PG_HERO_CORPUS as run.sh; ANDY_OUT (default ~/.cache/andyrecert/sum).
#      Window (EST, same calendar day, start before end): ANDY_WIN_START (default 00:00), ANDY_WIN_END (default 08:30).
#      ANDY_END_EPOCH overrides the end and skips the wait (tests).
# LONG-RUN (default OFF, docs/process/long-rows-switch-2026-12-11.md): the window end stays 08:30 EST (owner rule 2026-12-10). A later ANDY_WIN_END
#      is refused unless ANDY_LONG_RUN=yes AND ANDY_I_HAVE_OWNER_GO=yes; then a banner is printed and RUN.txt gets `LONG-RUN (owner go required)`.
#      ANDY_END_EPOCH (tests) is not checked. The row's own 600 wall min cap lives in the scenario data, not here.
# CIRCUIT BREAKER (night hardening 2026-12-12): a run that ends rc != 0 (not 124 ttl, not 75 stall) within ANDY_BREAKER_MIN minutes (default 10)
#      of its start AND wrote no results.json (a judged RED run exits 3 and is a result, not a failure) is a fast failure (the bot or the tooling died, not a try): RUN.txt gets `VOID fast-fail rc N after S s (not a try)`
#      instead of `rc N`, so done_p stays false and the SAME seed is reusable (the scenario runner's VOID text: rerun the same seed,
#      same code); earlier VOID lines are kept in $out/voids.log. ANDY_BREAKER_N (default 3) consecutive fast failures (a run in
#      between that is not one resets the count; shared by all slots through $out/.recent) open the breaker: the drain prints
#      `BREAKER OPEN: <reason>`, writes $out/BREAKER and starts no new seed; runs already going finish. Remove $out/BREAKER to go on (opening it also empties $out/.recent, so the next failures count from zero).
#      ANDY_BREAKER_N=0 or ANDY_BREAKER_MIN=0 turns it off (a fast failure is then `rc N`, a try, as before: a reusable VOID without a breaker would loop). ANDY_RUN_CMD (default tools/provingground/run.sh) is the run command (tests).
# COMPRESSION (card andyzst): once the final line is in RUN.txt (rc, VOID, ttl or STALLED), run_one writes $W/MANIFEST (sha256, size, name of each
#      *.jnl and *.bot.log), compresses each with `zstd -3 -T1` at nice 19 and removes the original only when `zstd -t` passes (else the plain file
#      stays and a WARN is printed). No zstd (ANDY_ZSTD overrides the name): files stay plain, one WARN. Readers: rowmetrics.py, levelfresh.sh report.
#   andyrecert.sh compress DIR [--go]   the same for an old night (DIR = a night folder or one run folder); dry by default, --go does it.
#      Only run folders whose RUN.txt already holds a final line are touched, so a run in flight is never compressed.
# SLOT FOLDERS (card slotclean): after compress_run, run_one removes the run's pg-<id> slot folder (slotclean_run: only a final, judged, compressed run that nothing has open).
#   andyrecert.sh slotclean DIR [--go]   the same for an old night; dry by default. ANDY_SLOTS_DIR overrides ~/d2d-lab/slots (tests).
# RERUN (card runsuffix): a run into a non-empty $ANDY_OUT/ROW-SEED moves the old folder to ROW-SEED-r1 (-r2, ...) first and never overwrites it; the first run into an absent dir is unchanged.
# CAP (card capenforce): ANDY_CAP_VMIN=N (whole virtual minutes; unset = no cap, behaviour unchanged) stops a run whose virtual clock (last `pace` line of
#      its bot log) has reached N, below the row budget: RUN.txt gets `CAPPED ...` and the final `rc` line (a deliberate stop, not a try failure; the breaker ignores it).
#      The recipe launcher exports it per arm from the group's cap_virtual_min. `andyrecert.sh capcheck BOTLOG N` is one sample (exit 77 = reached).
#      The minute-600 stop of non-sentinel arms is stopread.sh enforce, not this cap.
# Judge afterwards: tools/provingground/andyrecert.py report. Same rows may be re-run only on a spare seed (data/seeds/heldout.d/andyrecert.json).
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
. "$here/../lib/portable.sh"
out=${ANDY_OUT:-$HOME/.cache/andyrecert/sum}
pin=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' release/fork-pins.json | head -1)
# default engine: the lab build of the pin under $LABFORK/bin (a repo path cannot be hard-coded; set LABFORK in local.env)
[ -n "${PG_D2D_BIN:-}" ] || [ -z "${LABFORK:-}" ] || PG_D2D_BIN=$(ls "$LABFORK"/bin/d2d.*-"$pin"-linuxbuild 2>/dev/null | head -1)
export PG_D2D_BIN
seeds_file=${ANDY_SEEDS:-data/seeds/heldout.d/andyrecert.json}
# ANDY_CLASS=paladin|sorceress keeps one class in the queue (default: both, Sorceress first)
case $(echo "${ANDY_CLASS:-}" | tr 'A-Z' 'a-z') in ""|paladin|sorceress) ;; *) echo "andyrecert: ANDY_CLASS must be paladin or sorceress, got '$ANDY_CLASS'" >&2; exit 2 ;; esac
queue() {
	ANDY_SEEDS_FILE=$seeds_file python3 -I - <<'P'
import json, os
r = json.load(open(os.environ["ANDY_SEEDS_FILE"]))["andyrecert_g1"]["seeds"]
want = os.environ.get("ANDY_CLASS", "").lower()
for key, row, cls in (("sorc-b-recert", "level.fresh-andariel-sorc-b-recert", "Sorceress"), ("paladin-b-recert", "level.fresh-andariel-b-recert", "Paladin")):
    if want and want != cls.lower():
        continue
    for s in r[key]:
        print(row, cls, s)
P
}
# NO-GO lines (exit 1) for every "CLASS SEED" on stdin that the register does not hold: an unregistered seed reads Unverified
unregistered() {
	ANDY_SEEDS_FILE=$seeds_file python3 -I -c '
import json, os, sys
g = json.load(open(os.environ["ANDY_SEEDS_FILE"]))["andyrecert_g1"]
ok = {int(s) for k in ("seeds", "spare_seeds") for v in g.get(k, {}).values() for s in v} if g.get("registered_before_any_run") else set()
bad = [l.split() for l in sys.stdin if l.strip() and int(l.split()[1]) not in ok]
for c, s in bad:
    print("andyrecert: NO-GO: seed %s (%s) is not registered in %s: the run would read Unverified" % (s, c, os.environ["ANDY_SEEDS_FILE"]))
sys.exit(1 if bad else 0)'
}
done_p() { grep -qsE '^(rc |INVALID-STALLED)' "$out/$1-$2/RUN.txt"; }
# sets $tapskip for a seed: an ANDY_TAPSKIP_SEEDS entry ("6112:0,6110:3") beats ANDY_TAPSKIP, which beats the tapper default (2 parks); 0 never skips
tapskip_for() {
	tapskip=${ANDY_TAPSKIP:-}
	for e in $(echo "${ANDY_TAPSKIP_SEEDS:-}" | tr , ' '); do
		case $e in [0-9]*:[0-9]*) case ${e//:/} in *[!0-9]*) e=bad ;; esac; case $e in *:*:*) e=bad ;; esac ;; *) e=bad ;; esac
		[ "$e" != bad ] || { echo "andyrecert: ANDY_TAPSKIP_SEEDS must be comma separated seed:value whole numbers like 6112:0,6110:3, got '$ANDY_TAPSKIP_SEEDS'" >&2; return 2; }
		[ "${e%%:*}" = "$1" ] && tapskip=${e#*:}
	done
	case $tapskip in ""|[0-9]|[0-9][0-9]*) ;; *) echo "andyrecert: ANDY_TAPSKIP must be a whole number >= 0, got '$tapskip'" >&2; return 2 ;; esac
}
# the final line of a finished run (run_one writes exactly one of these last)
final_p() { grep -qsE '^(rc |VOID |ttl |INVALID-STALLED|STALLED)' "$1/RUN.txt"; }
# compress_run DIR [dry]: manifest first, then zstd -3 -T1 at nice 19, original removed only after zstd -t passes
compress_run() {
	d=$1; dry=${2:-0}; zs=${ANDY_ZSTD:-zstd}
	final_p "$d" || { echo "compress: $d has no final RUN.txt line, skipped (run in flight?)" >&2; return 0; }
	files=$(find "$d" -type f \( -name '*.jnl' -o -name '*.bot.log' \) 2>/dev/null | LC_ALL=C sort)
	[ -n "$files" ] || return 0
	if [ "$dry" = 1 ]; then echo "$files" | sed 's/^/would compress /'; return 0; fi
	command -v "$zs" >/dev/null 2>&1 || { [ -n "${zwarned:-}" ] || echo "andyrecert: WARN: $zs not found, journals and bot logs stay plain" >&2; zwarned=1; return 0; }
	echo "$files" | while read -r f; do
		echo "$(sha256sum "$f" | cut -d' ' -f1) $(wc -c < "$f" | tr -d ' ') ${f#$d/}" >> "$d/MANIFEST"
		if nice -n 19 "$zs" -3 -T1 -q -f -o "$f.zst" "$f" && "$zs" -t -q "$f.zst"; then rm -f "$f"
		else rm -f "$f.zst"; echo "andyrecert: WARN: zstd failed for $f, kept plain" >&2; fi
	done
}
# open_in DIR: prints a line when a process has DIR as its cwd or holds a file under it (a /proc scan; never lsof, it walks the wedged network mounts). ANDY_OPEN_CMD replaces it (tests).
open_in() {
	if [ -n "${ANDY_OPEN_CMD:-}" ]; then "$ANDY_OPEN_CMD" "$1"; return 0; fi
	find /proc/[0-9]*/cwd /proc/[0-9]*/fd -maxdepth 1 -lname "$1*" 2>/dev/null | head -1
}
# slotclean_run DIR [dry]: remove the run's slot folder (pg-<12 hex of sha256 "row/class/seed">, made by d2scenario under ~/d2d-lab/slots/N)
# only when the run is final, results.json and MANIFEST exist, no plain journal or bot log is left, and nothing has it open (open_in) and nothing in it changed for 10 min.
# Evidence stays: the run folder under $out keeps RUN.txt, MANIFEST, the .zst files and results.json.
slotclean_run() {
	d=$1; dry=${2:-0}
	final_p "$d" || { echo "slotclean: $d has no final RUN.txt line, skipped (run in flight?)" >&2; return 0; }
	[ -e "$d/MANIFEST" ] && find "$d" -name results.json 2>/dev/null | grep -q . || { echo "slotclean: $d has no MANIFEST or results.json, skipped" >&2; return 0; }
	[ -z "$(find "$d" -type f \( -name '*.jnl' -o -name '*.bot.log' \) 2>/dev/null | head -1)" ] || { echo "slotclean: $d still holds plain journals, skipped" >&2; return 0; }
	srow=$(sed -n 's/^row \(.*\) class .* seed .*/\1/p' "$d/RUN.txt" | head -1); scls=$(sed -n 's/^row .* class \(.*\) seed .*/\1/p' "$d/RUN.txt" | head -1); sseed=$(sed -n 's/^row .* seed \(.*\)/\1/p' "$d/RUN.txt" | head -1)
	[ -n "$srow" ] && [ -n "$scls" ] && [ -n "$sseed" ] || { echo "slotclean: $d RUN.txt has no row line, skipped" >&2; return 0; }
	sid=pg-$(printf '%s' "$srow/$scls/$sseed" | sha256sum | cut -c1-12)
	for w in "${ANDY_SLOTS_DIR:-$HOME/d2d-lab/slots}"/*/"$sid"; do
		[ -d "$w" ] || continue
		if [ -n "$(open_in "$w")" ]; then echo "slotclean: $w is open, skipped" >&2; continue; fi
		if [ -n "$(find "$w" -type f -mmin "-${ANDY_SLOT_IDLE_MIN:-10}" 2>/dev/null | head -1)" ]; then echo "slotclean: $w changed in the last ${ANDY_SLOT_IDLE_MIN:-10} min, skipped" >&2; continue; fi
		if [ "$dry" = 1 ]; then echo "would remove $w"; else rm -rf "$w" && echo "removed $w"; fi
	done
}
# newest pace line's virtual clock (ns) of a bot log, empty if none (same widening tail window as stallwatch.sh)
cap_virtual() {
	for w in 1000000 8000000 64000000; do
		v=$(tail -c "$w" "$1" 2>/dev/null | grep -a '"msg":"pace"' | tail -n 1 | sed -n 's/.*"virtual":\([0-9]*\).*/\1/p')
		[ -n "$v" ] && { echo "$v"; return; }
	done
}
# capcheck BOTLOG N: 0 below the cap or no pace line yet, 77 reached (prints the CAPPED line)
capcheck() {
	v=$(cap_virtual "$1"); [ -n "$v" ] || return 0
	[ "$v" -ge $(( $2 * 60 * 1000000000 )) ] || return 0
	echo "CAPPED at virtual minute $(( v / 60000000000 )) (ANDY_CAP_VMIN $2)"; return 77
}
cappoll() { # RUNDIR PID CAP POLL_S: TERM the run's own pid once the cap is reached
	d=$1; pid=$2
	while kill -0 "$pid" 2>/dev/null; do
		sleep "$4"
		log=$(find "$d/out" -name '*.bot.log' 2>/dev/null | head -1); [ -n "$log" ] || continue
		msg=$(capcheck "$log" "$3"); [ $? -eq 77 ] || continue
		echo "$msg" >> "$d/RUN.txt"; kill -TERM "$pid" 2>/dev/null; return 0
	done
}
# card snapkeep: the milestone snapshots of an arm are kept in a pool outside the repo ($ANDY_SNAP_POOL, default ~/.cache/andyrecert-snaps,
# <pool>/<arm>/snaps) instead of being deleted with the arm. A JUDGED run (rc 0 or 3 with a results.json, not capped, stalled or ttl-killed)
# then promotes up to five of them (one per milestone) into the hero corpus as `<cls3>-earned-<milestone>-<seed>`; the checks of
# `d2splits promote -ledger` stay the authority (a run stopped on purpose is refused there too). ANDY_PROMOTE_CMD is the test seam.
keep_snaps() { # W CLS SEED RC
	W=$1; ks=$W/snaps; [ -d "$ks" ] || return 0
	pool=${ANDY_SNAP_POOL:-$HOME/.cache/andyrecert-snaps}; arm=$(basename "$W")
	if ! mkdir -p "$pool/$arm" 2>/dev/null || ! { rm -rf "$pool/$arm/snaps"; cp -a "$ks" "$pool/$arm/snaps"; }; then
		echo "snapkeep: WARN cannot copy $ks to $pool/$arm, snaps left in place" >> "$W/RUN.txt"; return 0
	fi
	rm -rf "$ks"; echo "snapkeep: snaps kept in $pool/$arm/snaps" >> "$W/RUN.txt"
	lg=$W/out/ledger.jsonl
	if grep -qsE '^(INVALID-STALLED|ttl|VOID)' "$W/RUN.txt"; then nj=1
	elif grep -qs '^CAPPED' "$W/RUN.txt"; then # capped on purpose: the save's provenance is the ledger (no writes, Earned), promote re-checks it
		grep -qsE '"writes_after_start": *0[,}]' "$lg" && grep -qsE '"run_label": *"Earned"' "$lg" && nj=0 || nj=1
	elif { [ "$4" != 0 ] && [ "$4" != 3 ]; } || ! find "$W/out" -name results.json 2>/dev/null | grep -q .; then nj=1
	else nj=0; fi
	if [ "$nj" = 1 ]; then
		echo "snapkeep: run not judged, nothing promoted" >> "$W/RUN.txt"; return 0
	fi
	[ -n "${PG_HERO_CORPUS:-}" ] || { echo "snapkeep: PG_HERO_CORPUS unset, nothing promoted (pool kept)" >> "$W/RUN.txt"; return 0; }
	case $2 in Barbarian) c3=bar;; Sorceress) c3=sor;; Paladin) c3=pal;; Necromancer) c3=nec;; Amazon) c3=ama;; *) c3=$(echo "$2" | tr 'A-Z' 'a-z' | cut -c1-3);; esac
	n=0; seen=" "
	# latest milestone first (card snapkeep3): the cap of five used to cut by directory name, so a run with den, cain, blood_raven,
	# countess and smith lost before_andariel and andariel, the rarest saves; they now come first
	for d in $(for dd in $(ls -1d "$pool/$arm/snaps"/*/ 2>/dev/null); do
		s=$(sed -n 's/.*"split": *"\([^"]*\)".*/\1/p' "$dd/manifest.json" 2>/dev/null | head -1)
		case $s in andariel*) r=0;; before_andariel*) r=1;; smith*) r=2;; countess*) r=3;; blood_raven*) r=4;; cain*) r=5;; den*) r=6;; *) r=7;; esac
		echo "$r $dd"; done | sort -s -n -k1,1 | cut -d' ' -f2-); do
		[ "$n" -lt 5 ] || break
		k=$(basename "$d"); sp=$(sed -n 's/.*"split": *"\([^"]*\)".*/\1/p' "$d/manifest.json" 2>/dev/null | head -1); [ -n "$sp" ] || continue
		ck=$c3-earned-$(echo "$sp" | tr 'A-Z_' 'a-z-')-$3
		case $seen in *" $ck "*) continue;; esac
		seen="$seen$ck "
		if ${ANDY_PROMOTE_CMD:-go run ./cmd/d2splits promote} -root "$pool/$arm/snaps" -ledger "$W/out/ledger.jsonl" "$k" "$ck" >> "$W/promote.log" 2>&1; then
			n=$((n + 1)); echo "snapkeep: promoted $k as $ck" >> "$W/RUN.txt"
		else echo "snapkeep: promote of $k refused (see promote.log)" >> "$W/RUN.txt"; fi
	done
}
run_one() {
	row=$1; cls=$2; seed=$3
	echo "$cls $seed" | unregistered >&2 || return 2
	case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "andyrecert: PG_D2D_BIN must be a build of the shipped engine $pin (release/fork-pins.json), got '${PG_D2D_BIN:-}'" >&2; return 2 ;; esac
	[ -x "$PG_D2D_BIN" ] || { echo "andyrecert: $PG_D2D_BIN is not executable" >&2; return 2; }
	tapskip_for "$seed" || return 2
	case ${ANDY_CAP_VMIN:-} in ""|[1-9]*) case ${ANDY_CAP_VMIN:-} in *[!0-9]*) echo "andyrecert: ANDY_CAP_VMIN must be a whole number of virtual minutes, got '$ANDY_CAP_VMIN'" >&2; return 2 ;; esac ;; *) echo "andyrecert: ANDY_CAP_VMIN must be a whole number of virtual minutes, got '$ANDY_CAP_VMIN'" >&2; return 2 ;; esac
	if [ -n "$tapskip" ]; then export D2SCEN_TAPSKIP=$tapskip; else unset D2SCEN_TAPSKIP; fi
	W=$out/$row-$seed
	# card runsuffix: never write into an earlier run's folder (a RED run's bot log and results are evidence): move it to $W-r1, -r2, ...
	if [ -n "$(ls -A "$W" 2>/dev/null)" ]; then
		n=1; while [ -e "$W-r$n" ]; do n=$((n + 1)); done
		mv "$W" "$W-r$n" || { echo "andyrecert: cannot move $W aside" >&2; return 2; }
		echo "andyrecert: $W was not empty, kept as $W-r$n" >&2
	fi
	mkdir -p "$W/out"
	SIDECAR_BASE=$out tools/provingground/sidecar/wire.sh "$(basename "$W")" || echo "andyrecert: sidecar not started" >> "$W/run.log"
	export PG_DIR=$W/pg D2D_AGENT=andyrecert-eng-$row-$seed D2SCEN_SNAP_ROOT=$W/snaps PG_JOB=andyrecert-$row-$seed
	long_check || return 2
	{ echo "tip $(git rev-parse HEAD)"; echo "engine $pin"; echo "bin $PG_D2D_BIN"; echo "row $row class $cls seed $seed"; echo "tapskip ${tapskip:-default(2)}"; echo "start $(date -u +%FT%TZ)"; [ "$long_run" = 1 ] && echo "LONG-RUN (owner go required)"; } > "$W/RUN.txt"
	t0=$(date +%s)
	lim=; [ -n "${WINDOW_END:-}" ] && lim="pt_timeout -k 30 $(( WINDOW_END - $(date +%s) ))"
	$lim nice -n 19 ${ANDY_RUN_CMD:-tools/provingground/run.sh} -id "$row" -class "$cls" -seed "$seed" -parallel 1 -out "$W/out" > "$W/run.log" 2>&1 &
	rp=$!
	# frozen virtual clock for ANDY_STALL_MIN minutes (default 10) = INVALID-STALLED, exit 75, the slot is released (stallwatch.sh)
	tools/provingground/stallwatch.sh poll "$W" "$rp" $(( ${ANDY_STALL_MIN:-10} * 60 )) "${ANDY_STALL_POLL:-60}" &
	wp=$!
	cp=; [ -z "${ANDY_CAP_VMIN:-}" ] || { cappoll "$W" "$rp" "$ANDY_CAP_VMIN" "${ANDY_CAP_POLL:-60}" & cp=$!; }
	wait "$rp"; rc=$?
	if kill -0 "$wp" 2>/dev/null; then kill "$wp" 2>/dev/null; wait "$wp" 2>/dev/null; fi
	if [ -n "$cp" ]; then if kill -0 "$cp" 2>/dev/null; then kill "$cp" 2>/dev/null; fi; wait "$cp" 2>/dev/null; fi
	if grep -qs '^INVALID-STALLED' "$W/RUN.txt"; then rc=75
	elif grep -qs '^CAPPED' "$W/RUN.txt"; then echo "rc $rc (stopped at the ANDY_CAP_VMIN cap, deliberate)" >> "$W/RUN.txt"; echo "$(date +%s) 0 0 ok" >> "$out/.recent"
	elif [ -n "$lim" ] && [ "$rc" -eq 124 ]; then echo "ttl window end, not a try" >> "$W/RUN.txt"
	elif [ "$rc" -ne 75 ]; then
		secs=$(( $(date +%s) - t0 )); bm=${ANDY_BREAKER_MIN:-10}
		if [ "$rc" -ne 0 ] && [ "$bm" -gt 0 ] && [ "${ANDY_BREAKER_N:-3}" -gt 0 ] && [ "$secs" -lt $(( bm * 60 )) ] && ! find "$W/out" -name results.json 2>/dev/null | grep -q .; then
			echo "VOID fast-fail rc $rc after $secs s (not a try)" >> "$W/RUN.txt"; cat "$W/RUN.txt" >> "$out/voids.log"; echo "$(date +%s) $rc $secs fast" >> "$out/.recent"
		else echo "rc $rc" >> "$W/RUN.txt"; echo "$(date +%s) $rc $secs ok" >> "$out/.recent"
			# card stallv2: a run the runner's stall stop ended carries its class (results.json reason "stalled: CLASS ...")
			stl=$(grep -ohE 'stalled: [A-Z]+' "$W"/out/results.json 2>/dev/null | head -1); [ -z "$stl" ] || echo "RED-stalled ${stl#stalled: }" >> "$W/RUN.txt"
		fi
	fi
	keep_snaps "$W" "$cls" "$seed" "$rc"
	rm -rf "$W/pg"
	compress_run "$W"
	slotclean_run "$W"
	return $rc
}
# 0 while the breaker is open: the last ANDY_BREAKER_N runs of all slots were fast failures (see the header)
breaker_open() {
	n=${ANDY_BREAKER_N:-3}
	[ "$n" -gt 0 ] || return 1
	if [ ! -e "$out/BREAKER" ] && [ -f "$out/.recent" ] && [ "$(tail -n "$n" "$out/.recent" | grep -c ' fast$')" -ge "$n" ]; then
		why="$n consecutive runs ended rc != 0 within ${ANDY_BREAKER_MIN:-10} min of their start (last: $(tail -n 1 "$out/.recent")); the bot or the tooling dies at start; the seeds stay reusable (VOID rows, $out/voids.log)"
		# noclobber: only the first slot writes and prints
		( set -C; echo "$why" > "$out/BREAKER" ) 2>/dev/null && { : > "$out/.recent"; echo "BREAKER OPEN: $why; no new seed is started (remove $out/BREAKER to go on; the fast-failure window is cleared when it opens)"; }
	fi
	[ -e "$out/BREAKER" ]
}
# 08:30 rule: 0 = the window end is within the default, 1 = LONG-RUN allowed (banner printed once), exit 2 = refused
long_run=0
long_check() {
	we=${ANDY_WIN_END:-08:30}
	[ -n "${ANDY_END_EPOCH:-}" ] && return 0
	case $we in [0-2][0-9]:[0-5][0-9]) ;; *) echo "andyrecert: ANDY_WIN_END must be HH:MM, got '$we'" >&2; return 2 ;; esac
	[ "$we" \> "08:30" ] || return 0
	if [ "${ANDY_LONG_RUN:-}" != yes ]; then echo "andyrecert: REFUSED: ANDY_WIN_END=$we is after 08:30 EST (owner window rule); a longer run needs ANDY_LONG_RUN=yes and ANDY_I_HAVE_OWNER_GO=yes" >&2; return 2; fi
	if [ "${ANDY_I_HAVE_OWNER_GO:-}" != yes ]; then echo "andyrecert: REFUSED: ANDY_LONG_RUN=yes without ANDY_I_HAVE_OWNER_GO=yes (the owner's go is required to run past 08:30 EST)" >&2; return 2; fi
	long_run=1
	echo "################################################################" >&2
	echo "# LONG-RUN (owner go required): window end $we EST, past 08:30    #" >&2
	echo "# heavy load on the worker host after the owner's window; stop at the owner's word #" >&2
	echo "################################################################" >&2
}
# "START END" epoch seconds of the window we are in or the next one (owner decision 2026-12-10: unlimited runs 00:00 to 08:30 EST)
window_epochs() {
	ws=${ANDY_WIN_START:-00:00}; we=${ANDY_WIN_END:-08:30}
	s=$(TZ=EST5 pt_date -d "today $ws" +%s); e=$(TZ=EST5 pt_date -d "today $we" +%s)
	if [ "$(date +%s)" -ge "$e" ]; then s=$(TZ=EST5 pt_date -d "tomorrow $ws" +%s); e=$(TZ=EST5 pt_date -d "tomorrow $we" +%s); fi
	echo "$s $e"
}
case ${1:-} in
queue) queue ;;
run) shift; [ $# -eq 3 ] || { echo "usage: andyrecert.sh run ROW CLASS SEED" >&2; exit 2; }; run_one "$@" ;;
capcheck) [ $# -eq 3 ] || { echo "usage: andyrecert.sh capcheck BOTLOG N" >&2; exit 2; }; capcheck "$2" "$3"; exit $? ;;
compress)
	shift; [ -d "${1:-}" ] || { echo "usage: andyrecert.sh compress DIR [--go]" >&2; exit 2; }
	dry=1; [ "${2:-}" = --go ] && dry=0
	if [ -e "$1/RUN.txt" ]; then compress_run "$1" $dry; else for r in "$1"/*/; do [ -e "$r/RUN.txt" ] && compress_run "${r%/}" $dry; done; fi
	[ "$dry" = 0 ] || echo "dry run: nothing changed (add --go to compress)"; exit 0 ;;
slotclean)
	shift; [ -d "${1:-}" ] || { echo "usage: andyrecert.sh slotclean DIR [--go]" >&2; exit 2; }
	dry=1; [ "${2:-}" = --go ] && dry=0
	if [ -e "$1/RUN.txt" ]; then slotclean_run "$1" $dry; else for r in "$1"/*/; do [ -e "$r/RUN.txt" ] && slotclean_run "${r%/}" $dry; done; fi
	[ "$dry" = 0 ] || echo "dry run: nothing changed (add --go to remove)"; exit 0 ;;
drain)
	dry=0; [ "${2:-}" = --dry ] && dry=1; [ "$dry" = 1 ] && trap "" PIPE
	long_check || exit 2
	if [ -n "${ANDY_END_EPOCH:-}" ]; then end=$ANDY_END_EPOCH; else
		read -r wstart end < <(window_epochs)
		[ "$dry" = 1 ] || while [ "$(date +%s)" -lt "$wstart" ]; do sleep 30; done
	fi
	export WINDOW_END=$end; mkdir -p "$out"
	slot() { # one worker: claim by mkdir (atomic), stop when nothing fits the time left
		while :; do
			if [ "$dry" = 0 ] && breaker_open; then echo "slot $1: BREAKER OPEN, not starting a new seed ($out/BREAKER)"; return 0; fi
			left=$(( (end - $(date +%s)) / 60 )); got=; refused=
			while read -r row cls seed; do
				done_p "$row" "$seed" && continue
				case $cls in Sorceress) need=${ANDY_NEED_SORC:-490} ;; *) need=${ANDY_NEED_PAL:-$(( ${ANDY_HERO_PAL_MIN:-86} + 10 ))} ;; esac
				[ "$left" -ge "$need" ] || { [ -n "$refused" ] || refused="$row seed $seed needs $need min, $left min left before the window end"; continue; }
				mkdir "$out/$row-$seed.claim" 2>/dev/null || continue
				got="$row $cls $seed"; break
			done < <(queue)
			[ -n "$got" ] || { [ -z "${refused:-}" ] || echo "slot $1: REFUSED to start $refused (it would be cut by the window)"; return 0; }
			tapskip_for "${got##* }" || return 2
			if [ "$dry" = 1 ]; then echo "slot $1 would run $got ($left min left) tapskip ${tapskip:-default(2)}"; sleep 0; else echo "slot $1: $got"; run_one $got; fi
			[ "$dry" = 1 ] && return 0 # the claim stays until every slot has listed (card drainflake): a late slot must not re-claim this seed
			rmdir "$out/${got%% *}-${got##* }.claim"
		done
	}
	tapskip_for "" || exit 2
	if ! queue | awk '{print $2, $3}' | unregistered; then exit 2; fi
	[ "$dry" = 0 ] || echo "engine: ${PG_D2D_BIN:-NONE (set PG_D2D_BIN)} (pin $pin)"
	if [ "$dry" = 0 ]; then case ${PG_D2D_BIN:-} in *"$pin"*) ;; *) echo "andyrecert: PG_D2D_BIN must name a build of $pin" >&2; exit 2 ;; esac; fi
	for i in $(seq 1 "${ANDY_SLOTS:-6}"); do slot $i & done
	wait
	[ "$dry" = 0 ] || rmdir "$out"/*.claim 2>/dev/null
	exit 0 ;;
*) sed -n 2,9p "$0"; exit 2 ;;
esac
