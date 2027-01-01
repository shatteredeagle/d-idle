#!/usr/bin/env bash
# Tests of tools/coordstatus.sh with stubbed commands on PATH. No network, no queue.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
stub() { printf '#!/bin/sh\n%s\n' "$2" > "$t/bin/$1"; chmod +x "$t/bin/$1"; }
cat > "$t/ops" <<'S'
#!/bin/sh
case "$3" in
list) printf '#10 failed agent/a p1 x boom\n#12 failed agent/b p1 x bang\n#7 queued agent/c p3 x\n#11 failed agent/d p1 x\n#2 failed agent/e p1 x\n' ;;
wait) echo "idle: nothing queued or running" ;;
esac
S
chmod +x "$t/ops"
stub gh 'echo "completed	success	stub	ci	main"'
stub uptime 'echo " 00:00 up 1 day, load average: 1.00, 2.00, 3.00"'
stub git 'case "$3" in fetch) exit 0;; rev-parse) echo abc1234;; *) echo 1700000000;; esac'
out=$(PATH="$t/bin:/usr/bin:/bin" HOME="$t/home" COORDSTATUS_OPS="$t/ops" "$here/coordstatus.sh") || fail "exit"
echo "$out" | grep -q 'head abc1234' || fail "head"
echo "$out" | grep -q "#7 queued" || { echo "$out"; fail queued; }
echo "$out" | grep -q '#12 failed' || fail "fail12"
echo "$out" | grep -q '#2 failed' && fail "fourth failure shown"
echo "$out" | grep -q 'idle: yes' || fail "idle"
echo "$out" | grep -q 'success' || fail "ci"
echo "$out" | grep -q 'load average' || fail "load"
echo "$out" | grep -q 'labalerts not installed' || fail "labalerts"
echo "$out" | grep -q 'not available to a script' || fail "messages"
# soft failure: every source broken, still exit 0 and unavailable lines
stub gh 'exit 1'; stub uptime 'exit 1'; stub git 'exit 1'
cat > "$t/ops" <<'S'
#!/bin/sh
exit 3
S
out=$(PATH="$t/bin:/usr/bin:/bin" HOME="$t/home" COORDSTATUS_OPS="$t/ops" "$here/coordstatus.sh") || fail "aborted on failures"
[ "$(echo "$out" | grep -c unavailable)" -ge 4 ] || fail "unavailable lines: $out"
echo "ok"
