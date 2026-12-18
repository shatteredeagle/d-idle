#!/bin/bash
# Offline test of stallwatch.sh with fake bot logs and a fake clock (no game).
set -u
here=$(cd "$(dirname "$0")" && pwd); S=$here/stallwatch.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
pace() { printf '{"msg":"pace","virtual":%s000000000}\n' "$1"; }
# normal ledger: virtual advances every sample
pace 100 > "$T/a.log"; out=$($S eval "$T/a.log" "$T/a.st" 600 1000); rc=$?
pace 160 >> "$T/a.log"; out2=$($S eval "$T/a.log" "$T/a.st" 600 1700); rc2=$?
[ $rc = 0 ] && [ $rc2 = 0 ] && [ -z "$out$out2" ] && ok "advancing clock: no stall" || bad "advancing: $rc $rc2 $out $out2"
# frozen clock
pace 42524 > "$T/b.log"; $S eval "$T/b.log" "$T/b.st" 600 1000 >/dev/null
out=$($S eval "$T/b.log" "$T/b.st" 600 1500); rc=$?
[ $rc = 0 ] && ok "frozen 500 s: below the limit" || bad "early: $rc"
out=$($S eval "$T/b.log" "$T/b.st" 600 1600); rc=$?
[ $rc = 75 ] && echo "$out" | grep -q '^STALLED: virtual clock frozen at 42524 s since ' && ok "frozen 600 s: STALLED line, exit 75" || bad "frozen: $rc $out"
# no pace line yet: not judged
echo '{"msg":"other"}' > "$T/c.log"; $S eval "$T/c.log" "$T/c.st" 0 5; [ $? = 0 ] && ok "no pace sample: not judged" || bad "nopace"
# poll: fake run that freezes; the watcher marks RUN.txt and stops our own sleeper
D=$T/row; mkdir -p "$D/out"; echo "row r" > "$D/RUN.txt"; pace 7 > "$D/out/x.bot.log"
sleep 30 & sp=$!
$S poll "$D" "$sp" 2 1; rc=$?
wait "$sp" 2>/dev/null
[ $rc = 75 ] && grep -q '^STALLED' "$D/RUN.txt" && grep -q '^INVALID-STALLED' "$D/RUN.txt" && ! kill -0 "$sp" 2>/dev/null && ok "poll: marks row, exits 75, run stopped" || bad "poll: $rc $(cat "$D/RUN.txt")"
# the STALLED timestamp through the portable date (the path macOS takes), fixed epoch 1000 = 1969-12-31 19:16:40 EST
pace 5 > "$T/d.log"; echo "5000000000 1000" > "$T/d.st"
out=$(PT_FORCE_FALLBACK=1 $S eval "$T/d.log" "$T/d.st" 600 1700); rc=$?
[ $rc = 75 ] && echo "$out" | grep -q 'since 1969-12-31 19:16:40 EST (unchanged for 700 s wall)' && ok "fallback date: STALLED timestamp" || bad "fallback date: $rc $out"
# 2.5 M between pace lines (wider than the old 400 K window), frozen value
fill() { head -c "$1" /dev/zero | tr '\0' 'x' | fold -w 200; echo; }
mk() { pace 9 > "$1"; fill 2500000 >> "$1"; pace 9 >> "$1"; fill 2500000 >> "$1"; }
mk "$T/e.log"; $S eval "$T/e.log" "$T/e.st" 600 1000 >/dev/null
out=$($S eval "$T/e.log" "$T/e.st" 600 1600); rc=$?
[ $rc = 75 ] && ok "2.5 M gap, frozen: exit 75" || bad "wide gap: $rc $out"
# NO-PACE: growing log, no pace line; reported once at the 10th growing poll, never a kill
: > "$T/f.log"; res=""
for i in 1 2 3 4 5 6 7 8 9 10 11 12; do fill 1000 >> "$T/f.log"; o=$($S eval "$T/f.log" "$T/f.st" 600 $((1000+i))); rc=$?; [ $rc = 0 ] || res="rc$rc"; [ -n "$o" ] && res="$res@$i"; done
[ "$res" = "@10" ] && grep -q '^nopace 12 ' "$T/f.st" && ok "NO-PACE after 10 polls, counted in state, no kill" || bad "nopace: $res $(cat "$T/f.st")"
: > "$T/g.log"; fill 1000 >> "$T/g.log"; for i in 1 2 3 4 5 6 7 8 9 10 11; do $S eval "$T/g.log" "$T/g.st" 600 1000 >/dev/null; done
grep -q '^nopace 1 ' "$T/g.st" && ok "NO-PACE: a log that did not grow is not counted" || bad "nogrow: $(cat "$T/g.st")"
# poll writes the NO-PACE line into RUN.txt
D2=$T/row2; mkdir -p "$D2/out"; echo "row r" > "$D2/RUN.txt"; : > "$D2/out/x.bot.log"
( for i in $(seq 1 30); do sleep 0.2; fill 500 >> "$D2/out/x.bot.log"; done ) & wr=$!
sleep 7 & sp=$!; NOPACE_AT=3 $S poll "$D2" "$sp" 600 0.3 >/dev/null; wait "$wr" 2>/dev/null
grep -q '^NO-PACE' "$D2/RUN.txt" && ok "poll: NO-PACE line in RUN.txt" || bad "poll nopace: $(cat "$D2/RUN.txt")"
# ratio: a poll on a sparse 2 G file costs about the same as on a 20 M file with the same tail (seek, not scan)
truncate -s 20M "$T/s.log"; truncate -s 2G "$T/b2.log"
for f in s b2; do pace 3 >> "$T/$f.log"; done
tm() { local t0=$(date +%s%N); $S eval "$1" "$T/tm.st" 600 1 >/dev/null; echo $(( ($(date +%s%N) - t0) / 1000000 + 1 )); }
tm "$T/s.log" >/dev/null; small=$(tm "$T/s.log"); big=$(tm "$T/b2.log")
[ "$big" -le $((small * 5 + 50)) ] && ok "2 G poll ${big} ms vs 20 M ${small} ms (ratio)" || bad "ratio: big $big small $small"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
