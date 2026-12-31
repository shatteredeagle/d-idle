#!/usr/bin/env bash
# Offline test of tools/lanes/bootstrap.sh: fake supervise.sh, systemctl, mergeq, agentreap, terminal app. Touches nothing real.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
B=$HERE/bootstrap.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
mkdir -p "$T/up" "$T/units" "$T/tick" "$T/bin"
LOG=$T/calls.log; : >"$LOG"

cat >"$T/sup" <<F
#!/usr/bin/env bash
echo "sup \$*" >>"$LOG"
case \$1 in
status) l=\${2:-}; [ -n "\$l" ] || exit 0
	n=0; [ -e "$T/up/\$l.launches" ] && n=\$(cat "$T/up/\$l.launches")
	if [ -e "$T/up/\$l" ]; then echo "\$l: running (loop pid 1, launches in last hour: \$n, workspace w)"; else echo "\$l: not running (launches in last hour: \$n)"; exit 1; fi ;;
start) touch "$T/up/\$2" ;;
stop) rm -f "$T/up/\$2" ;;
reset) rm -f "$T/up/\$2.launches" ;;
esac
F
cat >"$T/sysctl" <<F
#!/usr/bin/env bash
echo "systemctl \$*" >>"$LOG"
case \$1 in
is-active) if [ -e "$T/units/\$2.down" ]; then echo inactive; exit 3; else echo active; fi ;;
start) rm -f "$T/units/\$2.down" ;;
esac
F
cat >"$T/mergeq" <<F
#!/usr/bin/env bash
echo "mergeq \$*" >>"$LOG"
case \$1 in
list) [ -e "$T/merge-busy" ] && echo '#1 running agent/x p3 12-27 11:48 EST'; echo '#2 failed agent/y p1 12-25' ;;
daemon) case \$2 in status) [ -e "$T/daemon-down" ] && echo "worker stopped" || echo "worker running" ;; start) rm -f "$T/daemon-down" ;; esac ;;
esac
F
cat >"$T/reap" <<F
#!/usr/bin/env bash
echo "reap \$*" >>"$LOG"
[ "\${1:-}" = --list ] && { echo "AGENT PID PGID AGE TTL ALIVE"; echo "armx 11 11 100s 600 alive"; echo "lanesup-ops 12 12 100s 600 alive"; echo "old 13 13 100s 600 dead"; }
exit 0
F
cat >"$T/app" <<F
#!/usr/bin/env bash
echo "app \$*" >>"$LOG"; [ -e "$T/app-down" ] && exit 1; exit 0
F
for x in reboot shutdown poweroff pkill killall; do printf '#!/bin/sh\necho "%s \$*" >>"%s"\n' "$x" "$LOG" >"$T/bin/$x"; chmod +x "$T/bin/$x"; done
chmod +x "$T/sup" "$T/sysctl" "$T/mergeq" "$T/reap" "$T/app"
: >"$T/local.env"
export PATH=$T/bin:$PATH
export BOOT_SUPERVISE=$T/sup BOOT_SYSTEMCTL=$T/sysctl BOOT_MERGEQ=$T/mergeq BOOT_AGENTREAP=$T/reap BOOT_APP_BIN=$T/app
export BOOT_LANES="api ops" BOOT_UNITS="a.timer b.service" BOOT_LOCAL_ENV=$T/local.env D2_COLD_DIR=$T
export LANESUP_TICK_DIR=$T/tick BOOT_WAIT_TRIES=2 BOOT_SLEEP=0 BOOT_MIN_DISK_GB=0 BOOT_MAX_LOAD=100000
run() { OUT=$("$B" "$@" 2>&1); RC=$?; }
calls() { cat "$LOG"; }
fresh() { for l in lane-api lane-ops coordinator; do echo "x" >"$T/tick/$l-handoff.md"; done; }

# usage
run bogus; [ "$RC" = 2 ] || fail "bad subcommand rc $RC"
run check --nope; [ "$RC" = 2 ] || fail "bad flag rc $RC"

# check: all good, then one lane and one unit down
for l in api ops coordinator; do touch "$T/up/$l"; done
run check; [ "$RC" = 0 ] || fail "check should pass: $OUT"
rm "$T/up/ops"; touch "$T/units/b.service.down"
run check; [ "$RC" = 1 ] || fail "check should fail rc $RC"
echo "$OUT" | grep -q 'ops is not running' || fail "check lacks lane problem: $OUT"
echo "$OUT" | grep -q "b.service is 'inactive'" || fail "check lacks unit problem: $OUT"
rm "$T/units/b.service.down"; touch "$T/up/ops"

# plan and dry runs change nothing
: >"$LOG"; fresh
run plan; [ "$RC" = 0 ] || fail "plan rc $RC: $OUT"
echo "$OUT" | grep -q 'would: supervise.sh stop coordinator' || fail "plan lacks stop: $OUT"
run pre; run post
calls | grep -Eq '^(sup (start|stop|reset)|reap (armx|lanesup)|systemctl start|mergeq daemon start)' && fail "dry run acted: $(calls)"
run plan --go; [ "$RC" = 1 ] || fail "plan --go must refuse rc $RC"

# pre --go: refuses on a running merge, on stale handoffs; otherwise stops lanes (coordinator last) and writes the snapshot
touch "$T/merge-busy"; run pre --go; [ "$RC" = 1 ] || fail "pre --go with a running merge rc $RC"
rm "$T/merge-busy"
touch -d '3 hours ago' "$T/tick/lane-api-handoff.md"
run pre --go; [ "$RC" = 1 ] || fail "pre --go with stale handoff rc $RC"
echo "$OUT" | grep -q 'STALE handoff api' || fail "stale not named: $OUT"
calls | grep -q '^sup stop' && fail "stopped despite stale handoff"
fresh; : >"$LOG"
run pre --go --arms armx; [ "$RC" = 0 ] || fail "pre --go rc $RC: $OUT"
calls | grep '^sup stop' | tr '\n' ' ' | grep -q '^sup stop api sup stop ops sup stop coordinator $' || fail "stop order: $(calls)"
calls | grep -q '^reap armx$' || fail "arm not reaped by exact name"
calls | grep -q '^reap lanesup' && fail "reaped a lane process"
ls "$T"/tick/prereboot-*.txt >/dev/null 2>&1 || fail "no snapshot"
grep -q 'armx' "$T"/tick/prereboot-*.txt || fail "snapshot lacks the live arm"
run pre --go --arms 'bad name'; [ "$RC" = 1 ] || fail "bad arm name accepted"

# post --go: all down, daemon down, one unit down, one lane with a STOPPED line and a high launch counter
for l in api ops coordinator; do rm -f "$T/up/$l"; done
touch "$T/daemon-down" "$T/units/a.timer.down"; echo 3 >"$T/up/api.launches"
echo '2026-12-27T00:00:00Z supervisor(api): STOPPED: too many restarts' >>"$T/tick/lane-api-handoff.md"
: >"$LOG"
run post --go; [ "$RC" = 0 ] || fail "post --go rc $RC: $OUT"
calls | grep -q '^systemctl start a.timer' || fail "unit not started"
calls | grep -q '^mergeq daemon start' || fail "daemon not started"
calls | grep -q '^sup reset api' || fail "api not reset"
calls | grep '^sup start' | tr '\n' ' ' | grep -q '^sup start api sup start ops sup start coordinator $' || fail "start order: $(calls)"
echo "$OUT" | grep -q 'check: all good' || fail "post did not verify: $OUT"
# idempotent: a second post starts nothing
: >"$LOG"; run post --go
calls | grep -q '^sup start' && fail "second post started a running lane"
# the terminal app down: post refuses to start lanes
for l in api ops coordinator; do rm -f "$T/up/$l"; done; touch "$T/app-down"; : >"$LOG"
run post --go; [ "$RC" = 1 ] || fail "post without the app rc $RC"
calls | grep -q '^sup start' && fail "lane started without the app"

# never reboots or pattern-kills
calls | grep -Eq '^(reboot|shutdown|poweroff|pkill|killall)' && fail "forbidden command called"
grep -Eq '(^|[^a-z_])(reboot|pkill|killall|shutdown)[ ]' <(grep -v '^#' "$B" | grep -v 'say \|die \|echo ') && fail "script mentions a forbidden command"
echo "bootstrap_test: ok"
