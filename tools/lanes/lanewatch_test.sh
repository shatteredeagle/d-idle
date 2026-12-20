#!/usr/bin/env bash
# Offline test of lanewatch.sh with a fake supervise.sh status and fake handoff files; never touches real lanes.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
mkdir -p "$T/tick" "$T/state"
cat >"$T/sup" <<F
#!/bin/sh
cat "$T/status"
F
cat >"$T/notify" <<F
#!/bin/sh
echo "\$1" >>"$T/notified"
F
chmod +x "$T/sup" "$T/notify"
export LANESUP_TICK_DIR=$T/tick LANESUP_STATE_DIR=$T/state LANEWATCH_SUPERVISE=$T/sup LANEWATCH_NOTIFY=$T/notify
W=$HERE/lanewatch.sh
n() { [ -e "$T/notified" ] && wc -l <"$T/notified" | tr -d ' ' || echo 0; }

printf 'ops: not running (launches in last hour: 3)\ndemo: running (loop pid 1)\n' >"$T/status"
echo '2026-12-19T15:38:00Z supervisor(ops): STOPPED: 3 launches in the last hour; look at why' >"$T/tick/lane-ops-handoff.md"
"$W" || fail rc; [ "$(n)" = 1 ] || fail "first run should alert once, got $(n)"
grep -q 'lane ops down since 2026-12-19T15:38:00Z: 3 launches' "$T/notified" || fail "line: $(cat "$T/notified")"
"$W"; "$W"; [ "$(n)" = 1 ] || fail "repeated alert, got $(n)"

# running again clears the state, a new stop alerts again
printf 'ops: running (loop pid 2)\ndemo: running (loop pid 1)\n' >"$T/status"
"$W"; [ ! -e "$T/state/watch/ops.alert" ] || fail "state not cleared"
printf 'ops: not running (launches in last hour: 3)\n' >"$T/status"
"$W"; [ "$(n)" = 2 ] || fail "second outage should alert, got $(n)"

# no pid file for the lane (absent from status) but a STOPPED handoff line still alerts
printf 'demo: running (loop pid 1)\n' >"$T/status"
echo '2026-12-18T14:14:00Z supervisor(decomp): STOPPED: worktree missing' >"$T/tick/lane-decomp-handoff.md"
"$W"; [ "$(n)" = 3 ] || fail "handoff-only STOPPED should alert, got $(n)"
tail -n 1 "$T/notified" | grep -q 'worktree missing' || fail "reason missing"

# stopped on request is quiet; dry run prints and changes nothing
printf 'quiet: not running (launches in last hour: 0)\n' >"$T/status"
echo '2026-12-19T01:00:00Z supervisor(quiet): stopped on request' >"$T/tick/lane-quiet-handoff.md"
"$W"; [ "$(n)" = 3 ] || fail "stopped on request alerted"
rm -f "$T/state/watch/ops.alert"; out=$("$W" --dry-run); echo "$out" | grep -q 'alert: lane ops' || fail "dry run: $out"; [ "$(n)" = 3 ] || fail "dry run notified"

# default channel: needs-you.sh add/done on a temp file
unset LANEWATCH_NOTIFY; rm -rf "$T/state/watch"
printf '# x\n\n## Open\n\n## Done\n' >"$T/ny.md"
export NEEDS_YOU_FILE=$T/ny.md LANEWATCH_NEEDS_YOU=$HERE/../needs-you.sh
printf 'ops: not running (x)\n' >"$T/status"; rm -f "$T/tick/lane-decomp-handoff.md" "$T/tick/lane-quiet-handoff.md"
"$W"; grep -q '^- \[ \] lane-ops-down | now | lane ops down' "$T/ny.md" || fail "needs-you add: $(cat "$T/ny.md")"
"$W"; [ "$(grep -c 'lane-ops-down' "$T/ny.md")" = 1 ] || fail "needs-you duplicate"
printf 'ops: running (y)\n' >"$T/status"; "$W"
grep -q '^- \[x\] lane-ops-down' "$T/ny.md" || fail "needs-you not cleared"
echo "lanewatch_test: ok"
