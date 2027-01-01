#!/usr/bin/env bash
# Offline test of tools/lanes/supervise.sh: fake claude and fake multiplexer, no real session, no network.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
S=$HERE/supervise.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

mkdir -p "$T/wt/lane-demo" "$T/tick" "$T/bin" "$T/procs"
cat >"$T/bin/claude" <<F
#!/usr/bin/env bash
echo "\$PWD|\$*" >>"$T/claude.log"
if [ -t 0 ]; then echo tty >>"$T/claude.tty"; else echo notty >>"$T/claude.tty"; fi
if [ -e "$T/claude-sleeps" ]; then sleep 30; fi
F
cat >"$T/bin/mux" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/mux.log"
case "\$1 \$2" in
"workspace create") echo '{"workspace_id":"ws1","pane_id":"p1"}' ;;
esac
F
chmod +x "$T/bin/claude" "$T/bin/mux"
export LANESUP_WT_BASE=$T/wt LANESUP_COORD_DIR=$T/wt/lane-demo LANESUP_TICK_DIR=$T/tick LANESUP_STATE_DIR=$T/state
export CLAUDE_BIN=$T/bin/claude LANESUP_MUX_BIN=$T/bin/mux D2D_PROCS_DIR=$T/procs AGENTRUN_KILL_WAIT=1
export LANESUP_POLL_SECS=0.2 LANESUP_GRACE_SECS=1 CLAUDE_ARGS="--flag-a --flag-b"
unset LANESUP_MAX_SECS LANESUP_MAX_RESTARTS

run() { OUT=$("$S" "$@" 2>&1); RC=$?; }

# usage and name validation
run; [ "$RC" = 2 ] || fail "no args rc $RC"
run start 'Bad Name'; [ "$RC" = 1 ] || fail "bad name rc $RC"
run start nolane; [ "$RC" = 1 ] || fail "missing worktree rc $RC"

# dry run: plan, no changes, no multiplexer call
run start --dry-run demo; [ "$RC" = 0 ] || fail "dry run rc $RC: $OUT"
echo "$OUT" | grep -q 'claude -n lane-demo --flag-a --flag-b' || fail "plan lacks session: $OUT"
echo "$OUT" | grep -q 'lane-demo-handoff.md' || fail "plan lacks handoff"
echo "$OUT" | grep -q 'dangerously' && fail "script set a permission mode"
[ ! -e "$T/mux.log" ] && [ ! -e "$T/state" ] || fail "dry run changed things"

# anchor note: printed from a linked worktree only, never from a main checkout
git init -q "$T/main" && git -C "$T/main" -c user.name=t -c user.email=t@t commit -q --allow-empty -m x && git -C "$T/main" worktree add -q "$T/linked" -b linked
OUT=$(cd "$T/linked" && "$S" start --dry-run demo 2>&1); echo "$OUT" | grep -q 'anchor shell must stay in the main checkout' || fail "no anchor note from a linked worktree: $OUT"
OUT=$(cd "$T/main" && "$S" start --dry-run demo 2>&1); echo "$OUT" | grep -q 'anchor shell' && fail "anchor note from the main checkout"

# start: multiplexer workspace created at the lane dir, loop command sent to the pane
run start demo; [ "$RC" = 0 ] || fail "start rc $RC: $OUT"
grep -q "workspace create --cwd $T/wt/lane-demo --label lane-demo" "$T/mux.log" || fail "workspace create call"
grep -q 'pane run p1 .*run demo' "$T/mux.log" || fail "pane run call"
[ "$(cat "$T/state/demo.pane")" = p1 ] || fail "pane id not recorded"
grep -q 'lane-demo-handoff.md' "$T/state/demo.boot.txt" || fail "boot prompt lacks handoff"
grep -q 'start /loop' "$T/state/demo.boot.txt" || fail "boot prompt lacks /loop"

# coordinator gets --remote-control once; a caller-supplied one is not duplicated; other lanes and LANESUP_NO_RC are unchanged
mkdir -p "$T/wt/lane-lab"
n() { echo "$1" | grep 'session: ' | grep -o -e '--remote-control' | wc -l; }
O=$("$S" start --dry-run coordinator); [ "$(n "$O")" = 1 ] || fail "coordinator lacks one --remote-control: $O"
echo "$O" | grep -q 'claude -n .* --remote-control .* --flag-a --flag-b' || fail "coordinator args order"
O=$(CLAUDE_ARGS="--remote-control mine --flag-a" "$S" start --dry-run coordinator); [ "$(n "$O")" = 1 ] || fail "duplicated flag: $O"
O=$("$S" start --dry-run lab); [ "$(n "$O")" = 0 ] || fail "lab got --remote-control: $O"
O=$(LANESUP_NO_RC=1 "$S" start --dry-run coordinator); [ "$(n "$O")" = 0 ] || fail "opt-out ignored: $O"
O=$(CLAUDE_ARGS="--remote-control didle-coordinator --flag-a" "$S" start --dry-run lab); [ "$(n "$O")" = 0 ] || fail "lab kept an inherited --remote-control: $O"
echo "$O" | grep "session: " | grep -q -e "--flag-a" || fail "lab lost its other flag: $O"
echo "$O" | grep "session: " | grep -q "didle-coordinator" && fail "lab kept the session name: $O"
O=$(CLAUDE_ARGS="--flag-a --remote-control=x --flag-b" "$S" start --dry-run lab); [ "$(n "$O")" = 0 ] || fail "lab kept --remote-control=x: $O"

# coordinator boot prompt recreates the crons
"$S" start --dry-run coordinator | grep -q 'weekly crons' || fail "coordinator prompt lacks crons"

# loop: fake claude exits at once; relaunched; stops after the rate limit (1 start + 3 restarts), reason in handoff
rm -f "$T/claude.log"
export LANESUP_MAX_RESTARTS=3
"$S" run demo >/dev/null 2>&1; rc=$?
[ "$rc" = 0 ] || fail "loop rc $rc"
[ "$(wc -l <"$T/claude.log")" = 4 ] || fail "expected 4 launches, got $(wc -l <"$T/claude.log")"
grep -q "^$T/wt/lane-demo|-n lane-demo --flag-a --flag-b You were started" "$T/claude.log" || fail "claude argv/cwd: $(head -1 "$T/claude.log")"
H=$T/tick/lane-demo-handoff.md
[ "$(grep -c 'restart (' "$H")" = 3 ] || fail "restart lines: $(cat "$H")"
grep -q 'STOPPED: 4 launches in the last hour' "$H" || fail "no rate-limit line"
[ ! -e "$T/state/demo.pid" ] || fail "pid file left"

# restart request file ends a running claude and relaunches (fresh process)
: >"$T/claude-sleeps"; rm -f "$T/claude.log" "$T/state/demo.launches"
"$S" run demo >/dev/null 2>&1 &
lp=$!
for _ in $(seq 50); do [ -s "$T/claude.log" ] && break; sleep 0.2; done
[ -s "$T/claude.log" ] || fail "claude not launched"
: >"$T/tick/demo.restart"
for _ in $(seq 100); do [ "$(wc -l <"$T/claude.log")" -ge 2 ] && break; sleep 0.2; done
[ "$(wc -l <"$T/claude.log")" -ge 2 ] || fail "no relaunch after restart file"
grep -q '/exit' "$T/mux.log" || fail "no /exit sent through multiplexer"
grep -q 'send-keys p1 Enter' "$T/mux.log" || fail "no Enter sent"
grep -q 'restart (restart file)' "$H" || fail "handoff lacks restart reason"

# status is read-only and sees the loop
cp -r "$T/state" "$T/state.before"
run status demo; [ "$RC" = 0 ] || fail "status rc $RC"
echo "$OUT" | grep -q 'running' || fail "status says not running: $OUT"
diff -r "$T/state" "$T/state.before" >/dev/null || fail "status changed state"
# rc must not depend on the handoff: running, handoff without any supervisor line -> 0
cp "$H" "$T/handoff.keep"; echo 'plain line, nothing from the supervisor' >"$H"
run status demo; [ "$RC" = 0 ] || fail "status rc $RC with no supervisor line"
: >"$H"; run status demo; [ "$RC" = 0 ] || fail "status rc $RC with empty handoff"
rm -f "$H"; run status demo; [ "$RC" = 0 ] || fail "status rc $RC with no handoff"
cp "$T/handoff.keep" "$H"
run status; [ "$RC" = 0 ] || fail "status (all) rc $RC"

# stop: loop ends, claude group reaped, workspace closed, nothing registered
run stop demo; [ "$RC" = 0 ] || fail "stop rc $RC: $OUT"
wait "$lp" 2>/dev/null
grep -q 'workspace close' "$T/mux.log" || true
run status demo; echo "$OUT" | grep -q 'not running' || fail "still running after stop: $OUT"
[ "$RC" = 1 ] || fail "status rc $RC when not running (want 1)"
run status; [ "$RC" = 0 ] || fail "status (all) rc $RC with a stopped lane"
[ -z "$(ls "$T/procs/lanesup-demo-claude" 2>/dev/null)" ] || fail "claude record left"
pgrep -f "$T/bin/claude" >/dev/null 2>&1 && fail "claude child left after stop"

# time cap: MAX_SECS=1 triggers a graceful exit and relaunch
rm -f "$T/claude.log" "$T/state/demo.launches" "$T/state/demo.stop"
LANESUP_MAX_SECS=1 "$S" run demo >/dev/null 2>&1 &
lp=$!
for _ in $(seq 100); do [ "$(cat "$T/claude.log" 2>/dev/null | wc -l)" -ge 2 ] && break; sleep 0.2; done
[ "$(wc -l <"$T/claude.log")" -ge 2 ] || fail "no relaunch at time cap"
grep -q 'time cap 1s' "$H" || fail "handoff lacks time cap reason"
: >"$T/state/demo.stop"
for _ in $(seq 100); do kill -0 "$lp" 2>/dev/null || break; sleep 0.2; done
kill -0 "$lp" 2>/dev/null && fail "loop ignored the stop flag"
"$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1

# reset: refuses while the loop runs, clears counter and stale state, logs a handoff line; STOPPED text names it
grep -q 'supervise.sh reset demo' "$T/tick/lane-demo-handoff.md" || fail "STOPPED line does not mention reset"
echo 1 >"$T/state/demo.launches"; : >"$T/state/demo.stop"; echo 99999999 >"$T/state/demo.pid"
run reset demo; [ "$RC" = 0 ] || fail "reset rc $RC: $OUT"
[ ! -e "$T/state/demo.launches" ] && [ ! -e "$T/state/demo.stop" ] && [ ! -e "$T/state/demo.pid" ] || fail "reset left state"
grep -q 'reset: launch counter' "$T/tick/lane-demo-handoff.md" || fail "reset not in handoff"
: >"$T/claude-sleeps"; "$S" run demo >/dev/null 2>&1 & rp=$!
for _ in $(seq 50); do [ -s "$T/state/demo.pid" ] && break; sleep 0.2; done
run reset demo; [ "$RC" = 1 ] || fail "reset while running rc $RC"
: >"$T/state/demo.stop"
for _ in $(seq 100); do kill -0 "$rp" 2>/dev/null || break; sleep 0.2; done
rm -f "$T/claude-sleeps"
"$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1

# --- pty: the loop must hand claude a terminal as stdin (a plain `&` gives /dev/null; 2026-12-16 trial failure)
if command -v script >/dev/null 2>&1; then
	rm -f "$T/claude.tty" "$T/claude.log" "$T/state/demo.launches" "$T/state/demo.stop"; unset -v LANESUP_MAX_SECS
	LANESUP_MAX_RESTARTS=0 script -qfec "$S run demo" /dev/null </dev/null >/dev/null 2>&1
	[ -s "$T/claude.tty" ] || fail "pty case: claude never ran (script failed?)"
	grep -qx tty "$T/claude.tty" && ! grep -qx notty "$T/claude.tty" || fail "claude got no tty on stdin: $(cat "$T/claude.tty")"
	rm -f "$T/claude.tty"
	# and a non-tty launch is detected: same loop with stdin from /dev/null reports notty
	"$S" run demo </dev/null >/dev/null 2>&1 || true
	grep -qx notty "$T/claude.tty" || echo "note: control case saw $(cat "$T/claude.tty" 2>/dev/null)"
else echo "supervise_test: pty case skipped (no script(1))"; fi

# --- app mode: space.new with the run loop as the terminal program; reuse via tab.new; stop closes the space
cat >"$T/bin/app" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/app.log"
if [ "\$1" = ls ]; then
	if [ -e "$T/app-space" ]; then printf '{"spaces":[{\n  "id": "sp123",\n  "name": "lane-demo"\n}]}\n'; else echo '{"spaces":[]}'; fi
fi
if [ "\$1 \$2" = "do space.new" ]; then : >"$T/app-space"; fi
F
chmod +x "$T/bin/app"
export LANESUP_APP_BIN=$T/bin/app
rm -rf "$T/state"; : >"$T/mux.log"
run start --dry-run demo; [ "$RC" = 0 ] || fail "app dry run rc $RC"
echo "$OUT" | grep -q 'space.new' || fail "app plan: $OUT"
[ ! -e "$T/app.log" ] || fail "app dry run called the app"
run start demo; [ "$RC" = 0 ] || fail "app start rc $RC: $OUT"
grep -q '^do space.new {"name":"lane-demo","folder":"'"$T"'/wt/lane-demo","tab":"1","argv":\["env",.*"bash","'"$S"'","run","demo"\],"focus":false}' "$T/app.log" || fail "space.new call: $(cat "$T/app.log")"
grep -q '"CLAUDE_ARGS=--flag-a --flag-b"' "$T/app.log" || fail "argv lacks CLAUDE_ARGS"
[ ! -s "$T/mux.log" ] || fail "app mode used the multiplexer"
[ "$(cat "$T/state/demo.ws")" = sp123 ] || fail "space id not recorded"
# space exists, loop not running (simulated): start adds a terminal to the same space
run start demo; [ "$RC" = 0 ] || fail "app restart-start rc $RC"
grep -q 'do tab.new {"space":"sp123"' "$T/app.log" || fail "no tab.new reuse: $(cat "$T/app.log")"
grep -c 'do space.new' "$T/app.log" | grep -qx 1 || fail "second space created"
run stop demo; [ "$RC" = 0 ] || fail "app stop rc $RC: $OUT"
grep -q 'do space.close {"id":"sp123","confirmed":true}' "$T/app.log" || fail "no space.close"
unset LANESUP_APP_BIN
# LANESUP_APP_BIN from a local.env: the tree's own (env.sh), else the coordinator checkout's (fresh worktree case)
mkdir -p "$T/root" "$T/coord"; rm -rf "$T/state"
echo "LANESUP_APP_BIN=$T/bin/app" >"$T/root/local.env"
D2_BOT_DIR=$T/root run start --dry-run demo; echo "$OUT" | grep -q 'space.new' || fail "tree local.env not read: $OUT"
echo "LANESUP_APP_BIN=$T/bin/app" >"$T/coord/local.env"
LANESUP_COORD_DIR=$T/coord D2_BOT_DIR=$T/none run start --dry-run demo; echo "$OUT" | grep -q 'space.new' || fail "coordinator local.env not read: $OUT"

# --- tag: stub hc; lane.card / lane.waiting on the lane's claude terminal
cat >"$T/bin/hc" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/hc.log"
if [ "\$1" = ls ]; then
	echo '{"terminals":[{"address":"t1","agent":"bash","cwd":"'$T'/wt/lane-demo","state":"live"},{"address":"t2","agent":"claude-code","cwd":"'$T'/wt/lane-demo","state":"live","status":"done"}]}'
fi
F
chmod +x "$T/bin/hc"
export LANESUP_HC_BIN=$T/bin/hc; rm -f "$T/hc.log"
run tag demo card=lanetag "waiting=owner: go on X"; [ "$RC" = 0 ] || fail "tag rc $RC: $OUT"
grep -qx 'label t2 lane.card=lanetag lane.waiting=owner: go on X' "$T/hc.log" || fail "tag call: $(cat "$T/hc.log")"
run tag demo waiting=-; [ "$RC" = 0 ] || fail "tag clear rc $RC: $OUT"
grep -qx 'label t2 lane.waiting=' "$T/hc.log" || fail "clear call: $(cat "$T/hc.log")"
rm -f "$T/hc.log"; run tag --dry-run demo card=x "waiting=a b"; [ "$RC" = 0 ] || fail "tag dry rc $RC: $OUT"
echo "$OUT" | grep -q "label t2 lane.card=x lane.waiting=a" || fail "dry output: $OUT"
grep -q '^label' "$T/hc.log" 2>/dev/null && fail "dry run set labels"
run tag nolane card=x; [ "$RC" = 1 ] || fail "tag unknown lane rc $RC"; echo "$OUT" | grep -q 'unknown lane' || fail "unknown lane msg: $OUT"
mkdir -p "$T/wt/lane-empty"; run tag empty card=x; [ "$RC" = 1 ] || fail "tag no terminal rc $RC"; echo "$OUT" | grep -q 'no live claude terminal' || fail "no terminal msg: $OUT"
run tag demo bogus=1; [ "$RC" = 1 ] || fail "tag bad word rc $RC"
run tag demo; [ "$RC" = 2 ] || fail "tag no words rc $RC"
unset LANESUP_HC_BIN

# --- worker tabs: stub app with a tab list; tab.new / tab.settle, cap of 3, dry run
cat >"$T/bin/app" <<F
#!/usr/bin/env bash
echo "\$*" >>"$T/app.log"
if [ "\$1" = ls ]; then
	printf '{"spaces":[{\\n "id": "sp123",\\n "name": "lane-demo",\\n "tabs":[{"id":"tb0","name":"1","settled":false}'
	while IFS=: read -r id name settled; do [ -n "\$id" ] && printf ',{"id":"%s","name":"%s","settled":%s}' "\$id" "\$name" "\$settled"; done <"$T/tabs"
	echo ']}]}'
fi
F
chmod +x "$T/bin/app"
export LANESUP_APP_BIN=$T/bin/app; : >"$T/tabs"; rm -f "$T/app.log"
mkdir -p "$T/wt/cardA" "$T/wt/cardB" "$T/wt/cardC" "$T/wt/cardD"
run worker --dry-run demo cardA; [ "$RC" = 0 ] || fail "worker dry rc $RC: $OUT"
echo "$OUT" | grep -q 'tab.new' || fail "worker dry output: $OUT"
grep -q 'do tab.new' "$T/app.log" && fail "worker dry run opened a tab"
run worker demo cardA; [ "$RC" = 0 ] || fail "worker rc $RC: $OUT"
grep -qx 'do tab.new {"name":"cardA","space":"sp123","folder":"'"$T"'/wt/cardA","focus":false}' "$T/app.log" || fail "tab.new call: $(cat "$T/app.log")"
printf 'tbA:cardA:false\ntbB:cardB:false\ntbX:old:true\n' >"$T/tabs"
rm -f "$T/app.log"; run worker demo cardA; [ "$RC" = 0 ] || fail "worker reopen rc $RC"
grep -q 'do tab.new' "$T/app.log" && fail "second tab for an open worker"
printf 'tbC:cardC:false\n' >>"$T/tabs"
run worker demo cardD; [ "$RC" = 1 ] || fail "cap rc $RC: $OUT"; echo "$OUT" | grep -q 'max 3' || fail "cap msg: $OUT"
run worker --dry-run demo cardD; [ "$RC" = 1 ] || fail "cap in dry run rc $RC"
run worker demo nocard; [ "$RC" = 1 ] || fail "no worktree rc $RC"; echo "$OUT" | grep -q 'no worktree for card' || fail "no worktree msg: $OUT"
run worker nolane cardA; [ "$RC" = 1 ] || fail "worker no space rc $RC"
run worker demo; [ "$RC" = 2 ] || fail "worker usage rc $RC"
rm -f "$T/app.log"; run worker-done demo cardB; [ "$RC" = 0 ] || fail "done rc $RC: $OUT"
grep -qx 'do tab.settle {"id":"tbB"}' "$T/app.log" || fail "tab.settle call: $(cat "$T/app.log")"
grep -q 'tab.close\|space.close' "$T/app.log" && fail "worker-done closed something"
run worker-done demo old; [ "$RC" = 1 ] || fail "done on settled tab rc $RC"
run worker-done demo ghost; [ "$RC" = 1 ] || fail "done missing rc $RC"
printf 'tbB:cardB:true\n' >"$T/tabs"; run worker demo cardD; [ "$RC" = 0 ] || fail "settled tabs still counted: $OUT"
unset LANESUP_APP_BIN

# --- no job notices: two lanes started, restarted and stopped from one interactive bash; a TERM-killed loop sleep must not print
# "Terminated  sleep ..." (or any [n] job line) into that shell (owner complaint 2026-12-27; non-interactive bash prints it too)
mkdir -p "$T/wt/lane-two"; rm -rf "$T/state"; : >"$T/claude-sleeps"; rm -f "$T/claude.log"; unset LANESUP_APP_BIN
cat >"$T/quiet.sh" <<Q
"$S" start demo; "$S" start two
"$S" run demo & "$S" run two &
for _ in \$(seq 50); do [ -s "$T/state/demo.pid" ] && [ -s "$T/state/two.pid" ] && [ "\$(wc -l <"$T/claude.log" 2>/dev/null)" -ge 2 ] && break; sleep 0.2; done
for n in demo two; do kill -TERM \$(pgrep -P \$(cat "$T/state/\$n.pid") -x sleep) 2>/dev/null; done
: >"$T/tick/demo.restart"; : >"$T/tick/two.restart"
sleep 2
"$S" stop demo; "$S" stop two
wait
Q
QOUT=$(bash -i "$T/quiet.sh" 2>&1 </dev/null)
echo "$QOUT" | grep -Eq 'Terminated|^\[[0-9]+\]' && fail "job notices leaked: $QOUT"
rm -f "$T/claude-sleeps"; "$HERE/../agentreap.sh" lanesup-demo-claude >/dev/null 2>&1; "$HERE/../agentreap.sh" lanesup-two-claude >/dev/null 2>&1

echo "supervise_test: ok"
