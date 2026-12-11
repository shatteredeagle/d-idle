#!/bin/bash
# Offline test of andyrecert.sh drain/queue: class filter, start-by refusal, unregistered-seed NO-GO. No game, nothing started.
set -u
here=$(cd "$(dirname "$0")" && pwd); A=$here/andyrecert.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
run() { ANDY_OUT=$T/out$RANDOM ANDY_SLOTS=1 PG_D2D_BIN=/x/d2d.e882f88b ANDY_END_EPOCH=$(( $(date +%s) + $1 * 60 )) "$A" drain --dry 2>&1; }
out=$("$A" queue); [ "$(echo "$out" | head -1 | awk '{print $2}')" = Sorceress ] && [ "$(echo "$out" | wc -l)" = 20 ] && ok "default queue: Sorceress first, 20 rows" || bad "default queue"
out=$(ANDY_CLASS=Paladin "$A" queue); [ "$(echo "$out" | wc -l)" = 10 ] && ! echo "$out" | grep -q Sorceress && echo "$out" | head -1 | grep -q 'Paladin 6100' && ok "ANDY_CLASS=Paladin: ten Paladin rows" || bad "paladin queue: $out"
out=$(ANDY_CLASS=rogue "$A" queue 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'must be paladin or sorceress' && ok "unknown class refused" || bad "rogue: $rc $out"
out=$(run 500); echo "$out" | grep -q 'would run .*Sorceress 6110 (500 min left)' && ok "default drain takes Sorceress first" || bad "default drain: $out"
out=$(ANDY_CLASS=paladin run 500); echo "$out" | grep -q 'would run .*Paladin 6100' && ! echo "$out" | grep -q Sorceress && ok "paladin drain takes Paladin only" || bad "paladin drain: $out"
out=$(ANDY_CLASS=paladin run 95); echo "$out" | grep -q "REFUSED to start level.fresh-andariel-b-recert seed 6100 needs 96 min, 9[45] min left" && ! echo "$out" | grep -q "would run" && ok "default Paladin start-by 96: refused at 95 min" || bad "95 min: $out"
out=$(ANDY_CLASS=paladin ANDY_HERO_PAL_MIN=400 run 405); echo "$out" | grep -q "REFUSED .*needs 410 min, 40[45] min left" && ok "measured hero 400 min: needs 410, refused at 405 min left" || bad "hero 400: $out"
out=$(ANDY_CLASS=paladin ANDY_HERO_PAL_MIN=400 run 505); echo "$out" | grep -q 'would run .*Paladin 6100' && ok "measured hero 400 min: starts at 505 min left" || bad "hero 400 ok: $out"
out=$(ANDY_CLASS=paladin ANDY_NEED_PAL=510 run 505); echo "$out" | grep -q 'needs 510 min' && ok "ANDY_NEED_PAL=510 still wins" || bad "need 510: $out"
sed 's/"registered_before_any_run": true/"registered_before_any_run": false/' "$here/../../data/seeds/heldout.d/andyrecert.json" > "$T/unreg.json"
out=$(ANDY_SEEDS=$T/unreg.json run 500); rc=$?; echo "$out" | grep -q 'NO-GO: seed 6110 (Sorceress) is not registered' && ! echo "$out" | grep -q 'would run' && ok "unregistered register: NO-GO, nothing queued" || bad "unreg: $rc $out"
out=$("$A" run level.fresh-andariel-b-recert Paladin 7777 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'NO-GO: seed 7777 (Paladin)' && ok "run with an unregistered seed: NO-GO, exit 2" || bad "run 7777: $rc $out"
# 08:30 rule (long-rows switch): default and override-without-confirm refuse, override with the confirm starts (dry)
lr() { ANDY_OUT=$T/out$RANDOM ANDY_SLOTS=1 PG_D2D_BIN=/x/d2d.e882f88b ANDY_CLASS=paladin "$@" "$A" drain --dry 2>&1; }
out=$(lr env ANDY_WIN_END=20:00); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'REFUSED: ANDY_WIN_END=20:00 is after 08:30' && ! echo "$out" | grep -q 'would run' && ok "ANDY_WIN_END=20:00 alone: refused" || bad "long default: $rc $out"
out=$(lr env ANDY_WIN_END=20:00 ANDY_LONG_RUN=yes); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'without ANDY_I_HAVE_OWNER_GO=yes' && ok "long run without the owner confirm: refused" || bad "no confirm: $rc $out"
out=$(lr env ANDY_WIN_END=23:59 ANDY_LONG_RUN=yes ANDY_I_HAVE_OWNER_GO=yes); rc=$?; echo "$out" | grep -q 'LONG-RUN (owner go required)' && echo "$out" | grep -qE 'would run .*Paladin 6100|REFUSED to start level.fresh-andariel-b-recert seed 6100' && ok "long run with the confirm: banner, passes the 08:30 check (dry; late evening may still refuse on time left)" || bad "confirm: $rc $out"
out=$(lr env ANDY_WIN_END=08:30); echo "$out" | grep -q 'LONG-RUN' && bad "08:30 must not be long: $out" || ok "ANDY_WIN_END=08:30 is the default, no banner"
# per-seed tapskip map: default unchanged, entry applies to its seed only, entry beats ANDY_TAPSKIP, invalid refused, dry drain survives SIGPIPE
ts() { ANDY_OUT=$T/out$RANDOM ANDY_SLOTS=3 PG_D2D_BIN=/x/d2d.e882f88b ANDY_CLASS=sorceress ANDY_END_EPOCH=$(( $(date +%s) + 5000 * 60 )) "$@" "$A" drain --dry 2>&1; }
out=$(ts env); [ "$(echo "$out" | grep -c 'tapskip default(2)')" = 3 ] && ok "no map: all three slots default(2)" || bad "default tapskip: $out"
out=$(ts env ANDY_TAPSKIP_SEEDS=6112:0); echo "$out" | grep 'Sorceress 6112' | grep -q 'tapskip 0$' && [ "$(echo "$out" | grep -c 'tapskip default(2)')" = 2 ] && ok "6112:0 applies to 6112 only" || bad "map: $out"
out=$(ts env ANDY_TAPSKIP=1 ANDY_TAPSKIP_SEEDS=6112:0,6110:3); echo "$out" | grep 'Sorceress 6112' | grep -q 'tapskip 0$' && echo "$out" | grep 'Sorceress 6110' | grep -q 'tapskip 3$' && echo "$out" | grep -v '6112\|6110' | grep -q 'tapskip 1$' && ok "entry beats ANDY_TAPSKIP, which beats the default" || bad "precedence: $out"
for v in 6112 6112:x :0 6112:0:1 a:1; do out=$(ts env ANDY_TAPSKIP_SEEDS=$v); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'ANDY_TAPSKIP_SEEDS must be' && ! echo "$out" | grep -q 'would run' && ok "invalid '$v' refused" || bad "invalid $v: $rc $out"; done
d=$T/pipe; mkdir -p "$d"; ANDY_OUT=$d ANDY_SLOTS=3 PG_D2D_BIN=/x/d2d.e882f88b ANDY_END_EPOCH=$(( $(date +%s) + 5000 * 60 )) "$A" drain --dry 2>&1 | head -1 >/dev/null; sleep 1
[ -z "$(ls -A "$d")" ] && ok "drain --dry | head -1 leaves no .claim dirs" || bad "stale claims: $(ls "$d")"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
