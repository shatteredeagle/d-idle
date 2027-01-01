#!/bin/bash
# Offline test of tools/gate-slot.sh: serialization of two callers, load wait (fake loadavg file), bounded waits, cache retry.
set -u
here=$(cd "$(dirname "$0")" && pwd); G=$here/gate-slot.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
export GATE_SLOT_LOCK=$T/lock GATE_SLOT_POLL=1 GATE_SLOT_LOADAVG=$T/load
echo "1.00 1.00 1.00 1/100 1" >"$T/load"

# two concurrent callers must not overlap: each logs start/end around a sleep
body='echo "s $1" >>"$0"; sleep 2; echo "e $1" >>"$0"'
"$G" --name a -- bash -c "$body" "$T/log" A 2>/dev/null & p1=$!
sleep 0.3
"$G" --name b -- bash -c "$body" "$T/log" B 2>/dev/null & p2=$!
wait "$p1" "$p2"
want=$(printf 's A\ne A\ns B\ne B')
[ "$(cat "$T/log")" = "$want" ] && ok "two concurrent callers serialize" || bad "overlap: $(tr '\n' ' ' <"$T/log")"

# exit code passes through
"$G" -- sh -c 'exit 7' 2>/dev/null; [ $? = 7 ] && ok "exit code passes through" || bad "exit code"

# lock wait is bounded
"$G" --name holder -- sleep 4 2>/dev/null & hp=$!
sleep 0.5; "$G" --wait-lock 1 -- true 2>"$T/err"; rc=$?
[ $rc = 75 ] && grep -q 'gave up' "$T/err" && ok "lock wait is bounded (exit 75, message)" || bad "lock timeout rc $rc: $(cat "$T/err")"
wait "$hp"

# load wait: starts only after the load drops; bounded when it does not
echo "60.00 50.00 40.00 1/100 1" >"$T/load"
"$G" --wait-load 2 -- true 2>"$T/err"; rc=$?
[ $rc = 75 ] && grep -q 'load 60 still >= 45' "$T/err" && ok "high load: waits, then exit 75 with a message" || bad "load timeout rc $rc: $(cat "$T/err")"
( sleep 2; echo "5.00 5.00 5.00 1/100 1" >"$T/load" ) & lp=$!
"$G" --wait-load 20 -- echo started 2>"$T/err" | grep -q started && grep -q 'waiting' "$T/err" && ok "starts once the load drops below the cap" || bad "load drop: $(cat "$T/err")"
wait "$lp"
echo "1.00 1.00 1.00 1/100 1" >"$T/load"

# cache-damage retry: first run fails with the signature, the second succeeds; an unrelated failure is not retried
cmd='n=$(cat "$0" 2>/dev/null || echo 0); echo $((n+1)) >"$0"; if [ "$n" = 0 ]; then echo "x: go-build/ab/cd-d: no such file or directory"; exit 1; fi; exit 0'
"$G" --retry-cache -- bash -c "$cmd" "$T/n" >/dev/null 2>&1; rc=$?
[ $rc = 0 ] && [ "$(cat "$T/n")" = 2 ] && ok "cache signature: retried once, then green" || bad "retry rc $rc runs $(cat "$T/n")"
rm -f "$T/n"; "$G" --retry-cache -- bash -c 'echo 1 >>"$0"; echo FAIL TestX; exit 1' "$T/n" >/dev/null 2>&1; rc=$?
[ $rc = 1 ] && [ "$(wc -l <"$T/n")" = 1 ] && ok "a real failure is not retried" || bad "no-retry rc $rc"
echo "could not import foo" | "$G" --match-cache-damage && ok "--match-cache-damage matches" || bad "match"
echo "FAIL TestX" | "$G" --match-cache-damage && bad "false match" || ok "--match-cache-damage ignores a plain failure"

# usage error
"$G" --bogus 2>/dev/null; [ $? = 2 ] && ok "usage error exits 2" || bad "usage"

if command -v shellcheck >/dev/null 2>&1; then
	shellcheck -x -S warning "$here/gate-slot.sh" "$here/gate-slot_test.sh" && ok "shellcheck clean" || bad "shellcheck"
else echo "skip shellcheck (not on PATH)"; fi
[ "$fails" = 0 ] && echo "gate-slot_test: all ok" || { echo "gate-slot_test: $fails failed"; exit 1; }
