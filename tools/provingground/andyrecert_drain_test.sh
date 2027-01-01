#!/bin/bash
# Offline test of andyrecert.sh drain/queue: class filter, start-by refusal, unregistered-seed NO-GO. No game, nothing started.
set -u
# the sidecar launcher (wire.sh) registers agentrun loops with a 40000 s ttl: a test never starts one
export SIDECAR=0
nside() { pgrep -fc 'agentrun.sh sidecar|pprof_sidecar2.py'; }; side0=$(nside)
here=$(cd "$(dirname "$0")" && pwd); A=$here/andyrecert.sh
T=$(mktemp -d); export D2D_PROCS_DIR="$T/procs"; mkdir -p "$D2D_PROCS_DIR"; trap 'rm -rf "$T"' EXIT; fails=0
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
# dry claims are held until every slot has listed: 25 dry drains under load always list three distinct seeds
for i in $(seq 1 25); do out=$(ts env); [ "$(echo "$out" | grep 'would run' | awk '{print $7}' | sort -u | wc -l)" = 3 ] || break; done
[ "$i" = 25 ] && [ "$(echo "$out" | grep 'would run' | awk '{print $7}' | sort -u | wc -l)" = 3 ] && ok "dry drain: three slots list three distinct seeds, 25 times" || bad "dry distinct (round $i): $out"
out=$(ts env); [ "$(echo "$out" | grep -c 'tapskip default(2)')" = 3 ] && ok "no map: all three slots default(2)" || bad "default tapskip: $out"
out=$(ts env ANDY_TAPSKIP_SEEDS=6112:0); echo "$out" | grep 'Sorceress 6112' | grep -q 'tapskip 0$' && [ "$(echo "$out" | grep -c 'tapskip default(2)')" = 2 ] && ok "6112:0 applies to 6112 only" || bad "map: $out"
out=$(ts env ANDY_TAPSKIP=1 ANDY_TAPSKIP_SEEDS=6112:0,6110:3); echo "$out" | grep 'Sorceress 6112' | grep -q 'tapskip 0$' && echo "$out" | grep 'Sorceress 6110' | grep -q 'tapskip 3$' && echo "$out" | grep -v '6112\|6110' | grep -q 'tapskip 1$' && ok "entry beats ANDY_TAPSKIP, which beats the default" || bad "precedence: $out"
for v in 6112 6112:x :0 6112:0:1 a:1; do out=$(ts env ANDY_TAPSKIP_SEEDS=$v); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'ANDY_TAPSKIP_SEEDS must be' && ! echo "$out" | grep -q 'would run' && ok "invalid '$v' refused" || bad "invalid $v: $rc $out"; done
d=$T/pipe; mkdir -p "$d"; ANDY_OUT=$d ANDY_SLOTS=3 PG_D2D_BIN=/x/d2d.e882f88b ANDY_END_EPOCH=$(( $(date +%s) + 5000 * 60 )) "$A" drain --dry 2>&1 | head -1 >/dev/null; sleep 1
[ -z "$(ls -A "$d")" ] && ok "drain --dry | head -1 leaves no .claim dirs" || bad "stale claims: $(ls "$d")"
# circuit breaker: a fake run command that dies at once (rc 3). 3 fast failures stop the drain, the seed stays reusable, the 4th seed is never claimed
pin=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' "$here/../../release/fork-pins.json" | head -1)
printf '#!/bin/sh\necho x >> "%s/calls"\nexit ${FAKE_RC:-3}\n' "$T" > "$T/fakerun"; chmod +x "$T/fakerun"; : > "$T/fakebin"; chmod +x "$T/fakebin"; cp "$T/fakebin" "$T/d2d.$pin"
real() { ANDY_SLOTS=${SLOTS:-1} PG_D2D_BIN=$T/d2d.$pin ANDY_CLASS=sorceress ANDY_RUN_CMD=$T/fakerun ANDY_STALL_POLL=1 ANDY_END_EPOCH=$(( $(date +%s) + 600 * 60 )) "$@" "$A" drain 2>&1; }
o=$T/brk; rm -f "$T/calls"; out=$(real env ANDY_OUT=$o); calls=$(wc -l < "$T/calls")
echo "$out" | grep -q 'BREAKER OPEN: 3 consecutive runs ended rc != 0 within 10 min' && [ -s "$o/BREAKER" ] && ok "3 fast failures: BREAKER OPEN line and marker file" || bad "breaker: $out"
[ "$calls" = 3 ] && ok "no new seed after the third failure (3 run commands)" || bad "calls $calls"
ls "$o" | grep -q '6111' && bad "2nd seed touched: $(ls "$o")" || ok "seed 6111 (the next in the queue) never claimed"
ls "$o" | grep -q '\.claim$' && bad "claim left: $(ls "$o")" || ok "no claim left behind"
! grep -q '^rc ' "$o"/level.*-6110/RUN.txt && grep -q '^VOID fast-fail rc 3' "$o"/level.*-6110/RUN.txt && ok "VOID row instead of rc: the seed is not consumed" || bad "RUN.txt: $(cat "$o"/level.*-6110/RUN.txt)"
[ "$(grep -c '^VOID fast-fail' "$o/voids.log")" = 3 ] && ok "voids.log keeps every VOID row" || bad "voids.log"
# removing ONLY the BREAKER file must not re-open it at once: the fast-failure window was cleared when it opened
rm -f "$o/BREAKER" "$T/calls"; out=$(ANDY_OUT=$o FAKE_RC=0 real env); [ ! -e "$o/BREAKER" ] && ! echo "$out" | grep -q 'BREAKER OPEN' && [ "$(wc -l < "$T/calls" 2>/dev/null || echo 0)" -ge 1 ] && ok "BREAKER removed alone: the drain goes on (window cleared)" || bad "reopen: $out"
# a VOID row is reusable: the next drain (breaker marker removed) starts seed 6110 again
rm -f "$o/BREAKER" "$o/.recent" "$T/calls"; out=$(ANDY_OUT=$o ANDY_BREAKER_N=0 FAKE_RC=0 real env); ls "$o"/level.*-6110/RUN.txt >/dev/null && grep -q '^rc 0' "$o"/level.*-6110/RUN.txt && ok "same seed reran after the VOID (rc 0 now recorded)" || bad "rerun: $out"
# slow failure and success never open it; N=0 disables it
o=$T/brk2; out=$(real env ANDY_OUT=$o ANDY_BREAKER_MIN=0); [ ! -e "$o/BREAKER" ] && ! echo "$out" | grep -q 'BREAKER OPEN' && grep -q '^rc 3' "$o"/level.*-6110/RUN.txt && ok "ANDY_BREAKER_MIN=0: failures are tries, no breaker" || bad "min0: $out"
o=$T/brk3; out=$(real env ANDY_OUT=$o ANDY_BREAKER_N=0); [ ! -e "$o/BREAKER" ] && ok "ANDY_BREAKER_N=0: breaker off" || bad "n0"
# a judged RED run (rc 3 plus a results.json) is a result, not a fast failure: no VOID row, no breaker
printf '#!/bin/bash\nwhile [ $# -gt 0 ]; do [ "$1" = -out ] && d=$2; shift; done\nmkdir -p "$d/r"; echo "{}" > "$d/r/results.json"\nexit 3\n' > "$T/fakered"; chmod +x "$T/fakered"
o=$T/brk4; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakered SLOTS=1); [ ! -e "$o/BREAKER" ] && ! echo "$out" | grep -q 'BREAKER OPEN' && grep -q '^rc 3' "$o"/level.*-6110/RUN.txt && ! grep -q '^VOID' "$o"/level.*-6110/RUN.txt && ok "short RED run (rc 3 + results.json): a try, not a fast failure" || bad "red: $out"
# journal compression (card andyzst): manifest, zstd -t before delete, kept on failure, missing zstd, compress verb, in-flight run untouched
if command -v zstd >/dev/null; then
printf '#!/bin/bash\nwhile [ $# -gt 0 ]; do [ "$1" = -out ] && d=$2; shift; done\nmkdir -p "$d"; seq 1 2000 > "$d/a.jnl"; echo log > "$d/a.bot.log"\nexit 0\n' > "$T/fakejnl"; chmod +x "$T/fakejnl"
o=$T/cz1; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakejnl); W=$(echo "$o"/level.*-6110)
[ -f "$W/out/a.jnl.zst" ] && [ -f "$W/out/a.bot.log.zst" ] && [ ! -e "$W/out/a.jnl" ] && [ ! -e "$W/out/a.bot.log" ] && ok "after rc: .jnl and .bot.log are .zst, originals removed" || bad "zst: $(ls "$W/out")"
want=$(seq 1 2000 | sha256sum | cut -d' ' -f1); got=$(zstd -dc -q "$W/out/a.jnl.zst" | sha256sum | cut -d' ' -f1)
grep -q "^$want $(seq 1 2000 | wc -c) out/a.jnl\$" "$W/MANIFEST" && [ "$want" = "$got" ] && [ "$(wc -l < "$W/MANIFEST")" = 2 ] && ok "MANIFEST holds sha256 and size of each file, lossless" || bad "manifest: $(cat "$W/MANIFEST")"
printf '#!/bin/sh\n[ "$1" = -t ] && exit 1\nexec zstd "$@"\n' > "$T/zbad"; chmod +x "$T/zbad"
o=$T/cz2; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakejnl ANDY_ZSTD=$T/zbad); W=$(echo "$o"/level.*-6110)
[ -f "$W/out/a.jnl" ] && [ ! -e "$W/out/a.jnl.zst" ] && [ -f "$W/MANIFEST" ] && echo "$out" | grep -q 'WARN: zstd failed' && ok "zstd -t fails: plain files kept, partial .zst removed, WARN" || bad "keep: $out $(ls "$W/out")"
o=$T/cz3; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakejnl ANDY_ZSTD=/no/such/zstd); W=$(echo "$o"/level.*-6110)
[ "$(echo "$out" | grep -c 'WARN')" = 1 ] && [ -f "$W/out/a.jnl" ] && [ ! -e "$W/MANIFEST" ] && ok "no zstd: files plain, one WARN" || bad "nozstd: $out"
# compress verb on an old night: dry by default, --go compresses, a run without a final line is skipped
n=$T/night; mkdir -p "$n/r1/out" "$n/r2/out"; for r in r1 r2; do seq 1 500 > "$n/$r/out/x.jnl"; done; echo "rc 0" > "$n/r1/RUN.txt"; echo "start" > "$n/r2/RUN.txt"
out=$("$A" compress "$n"); [ -f "$n/r1/out/x.jnl" ] && [ ! -e "$n/r1/MANIFEST" ] && echo "$out" | grep -q 'would compress .*r1/out/x.jnl' && echo "$out" | grep -q 'dry run' && ok "compress DIR is dry by default" || bad "dry: $out"
out=$("$A" compress "$n" --go 2>&1); [ -f "$n/r1/out/x.jnl.zst" ] && [ ! -e "$n/r1/out/x.jnl" ] && [ -f "$n/r2/out/x.jnl" ] && [ ! -e "$n/r2/MANIFEST" ] && ok "compress --go: finished run done, in-flight run untouched" || bad "go: $out"
else echo "skip compression tests: no zstd"; fi
# slotclean verb (no zstd needed): the pg-<id> folder of a final, judged, compressed run goes; in-flight, unjudged, uncompressed and open ones stay
sn=$T/snight; ss=$T/slots; mkdir -p "$ss/0" "$ss/3"
mk() { # NAME SEED FINAL(1/0) RESULTS(1/0) MANIFEST(1/0) SLOT
	mkdir -p "$sn/$1/out" "$ss/$6"; printf 'row R1 class Sorceress seed %s\n' "$2" > "$sn/$1/RUN.txt"; [ "$3" = 1 ] && echo "rc 0" >> "$sn/$1/RUN.txt"
	[ "$4" = 1 ] && echo '{}' > "$sn/$1/out/results.json"; [ "$5" = 1 ] && echo "x" > "$sn/$1/MANIFEST"
	mkdir -p "$ss/$6/pg-$(printf '%s' "R1/Sorceress/$2" | sha256sum | cut -c1-12)/data"; echo x > "$ss/$6/pg-$(printf '%s' "R1/Sorceress/$2" | sha256sum | cut -c1-12)/data/f"; }
id() { echo "$ss/$1/pg-$(printf '%s' "R1/Sorceress/$2" | sha256sum | cut -c1-12)"; }
printf '#!/bin/sh\nexit 0\n' > "$T/lsofnone"; chmod +x "$T/lsofnone"
mk done 1 1 1 1 0; mk fly 2 0 1 1 3; mk nores 3 1 0 1 0; mk nomani 4 1 1 0 3
printf '#!/bin/sh\necho open\n' > "$T/lsofopen"; chmod +x "$T/lsofopen"; mk busy 5 1 1 1 0
out=$(ANDY_SLOT_IDLE_MIN=0 ANDY_OPEN_CMD=$T/lsofnone ANDY_SLOTS_DIR=$ss "$A" slotclean "$sn" 2>&1); [ -d "$(id 0 1)" ] && echo "$out" | grep -q "would remove $(id 0 1)" && echo "$out" | grep -q 'dry run' && ok "slotclean DIR is dry by default" || bad "slotclean dry: $out"
out=$(ANDY_SLOT_IDLE_MIN=0 ANDY_SLOTS_DIR=$ss ANDY_OPEN_CMD=$T/lsofopen "$A" slotclean "$sn/busy" --go 2>&1); [ -d "$(id 0 5)" ] && echo "$out" | grep -q 'is open, skipped' && ok "slotclean: a folder something has open stays" || bad "slotclean open: $out"
out=$(ANDY_SLOTS_DIR=$ss ANDY_OPEN_CMD=$T/lsofnone "$A" slotclean "$sn/done" --go 2>&1); [ -d "$(id 0 1)" ] && echo "$out" | grep -q 'changed in the last 10 min' && ok "slotclean: a folder changed in the last 10 min stays" || bad "slotclean mtime: $out"
out=$(ANDY_SLOTS_DIR=$ss ANDY_SLOT_IDLE_MIN=0 ANDY_OPEN_CMD=$T/lsofnone "$A" slotclean "$sn" --go 2>&1); [ ! -e "$(id 0 1)" ] && [ -d "$(id 3 2)" ] && [ -d "$(id 0 3)" ] && [ -d "$(id 3 4)" ] && [ -f "$sn/done/MANIFEST" ] && ok "slotclean --go: finished run removed; in-flight, unjudged, no-manifest kept; evidence stays" || bad "slotclean go: $out"
# card snapkeep: snaps survive the arm end (pool outside the run folder); a judged run promotes, a stopped/unjudged one does not
sk=$T/pool; printf '#!/bin/sh\necho x >> "%s/pcalls"\necho "$@" >> "%s/pargs"\nexit ${FAKE_PRC:-0}\n' "$T" "$T" > "$T/fakepromote"; chmod +x "$T/fakepromote"
snapfake() { # NAME WITH_RESULTS RC: a fake run that drops three snaps and, if asked, a results.json
	cat > "$T/$1" <<FEOF
#!/bin/bash
while [ \$# -gt 0 ]; do [ "\$1" = -out ] && d=\$2; shift; done
mkdir -p "\$d"
for i in 1 2 3; do mkdir -p "\$D2SCEN_SNAP_ROOT/k\$i"; echo "{\"split\": \"before_andariel_\$i\"}" > "\$D2SCEN_SNAP_ROOT/k\$i/manifest.json"; done
[ $2 = 1 ] && echo "{}" > "\$d/results.json"
exit $3
FEOF
	chmod +x "$T/$1"; }
snapfake fakesnapj 1 0; rm -f "$T/pcalls" "$T/pargs"
o=$T/sk1; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakesnapj ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110); arm=$(basename "$W")
[ -f "$sk/$arm/snaps/k1/manifest.json" ] && [ ! -e "$W/snaps" ] && grep -q 'snapkeep: snaps kept' "$W/RUN.txt" && ok "snaps kept in the pool after the arm ends, not in the run folder" || bad "keep: $(cat "$W/RUN.txt")"
[ "$(wc -l < "$T/pcalls")" -ge 3 ] && grep -q -- "-root $sk/$arm/snaps -ledger $W/out/ledger.jsonl k3 sor-earned-before-andariel-3-6110" "$T/pargs" && ok "judged run: promote called per milestone with -root, -ledger and the corpus key pattern" || bad "promote: $(cat "$T/pargs" 2>&1)"
snapfake fakestop 0 0; rm -rf "$sk"; rm -f "$T/pcalls" "$T/pargs"
o=$T/sk2; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakestop ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110); arm=$(basename "$W")
[ -f "$sk/$arm/snaps/k1/manifest.json" ] && [ ! -e "$T/pcalls" ] && grep -q 'run not judged' "$W/RUN.txt" && ok "run without results.json: snaps kept, nothing promoted" || bad "unjudged: $(cat "$W/RUN.txt")"
snapfake fakekill 1 5; rm -rf "$sk" "$T/pcalls"
o=$T/sk3; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakekill ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
[ ! -e "$T/pcalls" ] && grep -q "run not judged" "$W/RUN.txt" && ok "run killed (rc 5, results.json present): not judged, nothing promoted" || bad "killed: $(cat "$W/RUN.txt")"
snapfake fakesnapj 1 0
printf '#!/bin/sh\nexit 1\n' > "$T/failpromote"; chmod +x "$T/failpromote"; rm -rf "$sk" "$T/pcalls"
o=$T/sk4; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakesnapj ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/failpromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
grep -q 'promote of .* refused' "$W/RUN.txt" && grep -q '^rc 0' "$W/RUN.txt" && ok "a refused promote is logged, the run result stays rc 0" || bad "refuse: $(cat "$W/RUN.txt")"
# card snapkeep3: seven milestones in the pool, cap five: the latest (andariel, before_andariel) are promoted, not cut by name order
cat > "$T/fakeseven" <<'FEOF'
#!/bin/bash
while [ $# -gt 0 ]; do [ "$1" = -out ] && d=$2; shift; done
mkdir -p "$d"
for s in den cain blood_raven countess smith before_andariel andariel; do mkdir -p "$D2SCEN_SNAP_ROOT/x__$s"; echo "{\"split\": \"$s\"}" > "$D2SCEN_SNAP_ROOT/x__$s/manifest.json"; done
echo "{}" > "$d/results.json"; exit 0
FEOF
chmod +x "$T/fakeseven"; rm -rf "$sk" "$T/pcalls" "$T/pargs"
o=$T/sk8; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/fakeseven ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
[ "$(grep -c -- 'sor-earned-.*-6110$' "$T/pargs")" = 5 ] && grep -q 'sor-earned-andariel-6110' "$T/pargs" && grep -q 'sor-earned-before-andariel-6110' "$T/pargs" && ! grep -q 'sor-earned-den-6110' "$T/pargs" && ok "seven milestones, cap five: andariel and before_andariel are promoted, den is cut" || bad "seven: $(cat "$W/RUN.txt")"
# capped (deliberate stop) run: promotes only when its ledger says writes_after_start 0 and run_label Earned
capfake() { # NAME LEDGER-LINE or empty: the fake logs CAPPED itself, like cappoll does, and exits 143
	cat > "$T/$1" <<FEOF
#!/bin/bash
while [ \$# -gt 0 ]; do [ "\$1" = -out ] && d=\$2; shift; done
mkdir -p "\$d" "\$D2SCEN_SNAP_ROOT/k1"; echo '{"split": "before_andariel"}' > "\$D2SCEN_SNAP_ROOT/k1/manifest.json"
[ -n '$2' ] && echo '$2' > "\$d/ledger.jsonl"
echo "CAPPED fake" >> "\$d/../RUN.txt"
exit 143
FEOF
	chmod +x "$T/$1"; }
capfake capok '{"writes_after_start":0,"run_label":"Earned"}'; rm -rf "$sk" "$T/pcalls"
o=$T/sk5; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/capok ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
[ -e "$T/pcalls" ] && grep -q 'promoted k1' "$W/RUN.txt" && ok "capped run, ledger writes 0 and Earned: promoted" || bad "capped ok: $(cat "$W/RUN.txt")"
capfake capbad '{"writes_after_start":2,"run_label":"Earned"}'; rm -rf "$sk" "$T/pcalls"
o=$T/sk6; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/capbad ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
[ ! -e "$T/pcalls" ] && grep -q 'run not judged' "$W/RUN.txt" && ok "capped run, ledger writes 2: not promoted" || bad "capped writes: $(cat "$W/RUN.txt")"
capfake capnol ''; rm -rf "$sk" "$T/pcalls"
o=$T/sk7; out=$(real env ANDY_OUT=$o ANDY_RUN_CMD=$T/capnol ANDY_SNAP_POOL=$sk PG_HERO_CORPUS=$T/corpus ANDY_PROMOTE_CMD=$T/fakepromote ANDY_BREAKER_N=0); W=$(echo "$o"/level.*-6110)
[ ! -e "$T/pcalls" ] && grep -q 'run not judged' "$W/RUN.txt" && ok "capped run, no ledger: not promoted" || bad "capped noledger: $(cat "$W/RUN.txt")"
# card innername: the engine's inner agentrun record is named per row and seed (andyrecert-eng-ROW-SEED), never the shared 'andyrecert' and never the outer andyrecert-ROW-SEED
printf '#!/bin/sh\necho "$D2D_AGENT" >> "%s/agents"\nexit 0\n' "$T" > "$T/fakeagent"; chmod +x "$T/fakeagent"; rm -f "$T/agents"
rowx=level.fresh-andariel-b-recert
for sd in 6110 6111; do ANDY_OUT=$T/nm PG_D2D_BIN=$T/d2d.$pin ANDY_RUN_CMD=$T/fakeagent ANDY_BREAKER_N=0 ANDY_END_EPOCH=$(( $(date +%s) + 600 * 60 )) "$A" run $rowx Sorceress $sd >/dev/null 2>&1; done
[ "$(sort -u "$T/agents" | wc -l)" = 2 ] && grep -qx "andyrecert-eng-$rowx-6110" "$T/agents" && grep -qx "andyrecert-eng-$rowx-6111" "$T/agents" && ! grep -qx andyrecert "$T/agents" && ! grep -qx "andyrecert-$rowx-6110" "$T/agents" && ok "engine D2D_AGENT carries row and seed: two seeds, two distinct names, not the outer name" || bad "agent names: $(cat "$T/agents" 2>&1)"
[ "$(nside)" -le "$side0" ] && ok "no sidecar process left behind ($side0 before, $(nside) after)" || bad "sidecar processes grew: $side0 -> $(nside)"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
