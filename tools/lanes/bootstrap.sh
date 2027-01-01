#!/usr/bin/env bash
# Reboot bootstrap for the worker host: drain before a reboot, bring the coordinator and the lanes back after it.
# Runbook (read it first): docs/process/reboot-runbook.md. Card reboot.
#   tools/lanes/bootstrap.sh [plan]            print what pre and post would do (read-only; the default)
#   tools/lanes/bootstrap.sh pre  [--go] [--arms NAME,NAME] [--force]
#   tools/lanes/bootstrap.sh post [--go]
#   tools/lanes/bootstrap.sh check             read-only health: units, timers, lanes, merge queue, load, disk; exit 1 on a problem
# Dry run by default: without --go nothing is started, stopped or written. This script NEVER reboots, never kills by pattern
# (lanes go through supervise.sh stop, lab arms through agentreap with the exact registered name), holds no secrets.
# pre : refuses while a merge runs and while a handoff is older than BOOT_HANDOFF_MAX_AGE (--force overrides both), writes the
#       snapshot $TICK/prereboot-<ts>.txt, stops the lanes (coordinator last), stops only the arms named in --arms.
# post: starts inactive units, waits for the terminal app, starts the merge queue daemon, then the lanes (coordinator last:
#       it messages lanes on boot, so they must exist), then runs check.
# Environment (all optional; fakes in the test): BOOT_LANES, BOOT_SUPERVISE, BOOT_SYSTEMCTL (default "systemctl --user"),
#   BOOT_MERGEQ (default "tools/ops.sh run mergeq.sh"), BOOT_AGENTREAP, BOOT_UNITS, BOOT_APP_BIN (else LANESUP_APP_BIN), BOOT_HANDOFF_MAX_AGE (1800 s), BOOT_WAIT_TRIES (15), BOOT_SLEEP (2), BOOT_MAX_LOAD (64),
#   BOOT_MIN_DISK_GB (10), BOOT_LOCAL_ENV, LANESUP_TICK_DIR, LANESUP_STATE_DIR, D2_COLD_DIR (from tools/env.sh / local.env).
set -uo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
# shellcheck source=/dev/null
. "$ROOT/tools/env.sh"

LANES=${BOOT_LANES:-api bot decomp hero lab ops ui}
SUP=${BOOT_SUPERVISE:-$HERE/supervise.sh}
SYSCTL=${BOOT_SYSTEMCTL:-systemctl --user}
MERGEQ=${BOOT_MERGEQ:-$ROOT/tools/ops.sh run mergeq.sh}
REAP=${BOOT_AGENTREAP:-$ROOT/tools/agentreap.sh}
UNITS=${BOOT_UNITS:-d2-lanewatch.timer d2-coordinator-watchdog.timer d2-mergeq-watchdog.timer d2-autodeploy.timer d2-cpureserve-start.timer d2-cpureserve-end.timer d2-cpureserve-guard.timer d2-pg-nightly.timer d2-nightly-race.timer d2-gate-measure.timer d2-runjanitor.timer d2-tmpjanitor.timer orrery-baseline.timer labctl-watch.service claude-remote-control.service}
APP=${BOOT_APP_BIN:-${LANESUP_APP_BIN:-}}
TICK=${LANESUP_TICK_DIR:-$HOME/.cache/tick}
export LANESUP_TICK_DIR=$TICK
[ -z "$APP" ] || export LANESUP_APP_BIN=$APP
# the coordinator space nests under d.idle only when its claude runs in a linked worktree (sidebar nests by first-terminal cwd)
export LANESUP_COORD_DIR=${LANESUP_COORD_DIR:-${LANESUP_WT_BASE:-$HOME/code/d2lod-wt}/coordinator}
LOCAL_ENV=${BOOT_LOCAL_ENV:-$ROOT/local.env}
MAX_AGE=${BOOT_HANDOFF_MAX_AGE:-1800}
TRIES=${BOOT_WAIT_TRIES:-15}
NAP=${BOOT_SLEEP:-2}
MAX_LOAD=${BOOT_MAX_LOAD:-64}
MIN_DISK=${BOOT_MIN_DISK_GB:-10}
GO=0 FORCE=0 ARMS=""
PROBLEMS=0

say() { echo "$*"; }
warn() { echo "WARN: $*"; PROBLEMS=$((PROBLEMS + 1)); }
die() { echo "bootstrap: $*" >&2; exit 1; }
usage() { sed -n 2,7p "$0" >&2; exit 2; }
act() { # DESCRIPTION CMD...: run it with --go, else only print it
	local d=$1; shift
	if [ "$GO" = 1 ]; then say "do: $d"; "$@"; else say "would: $d"; fi
}
handoff_of() { if [ "$1" = coordinator ]; then echo "$TICK/coordinator-handoff.md"; else echo "$TICK/lane-$1-handoff.md"; fi; }
all_sessions() { echo $LANES coordinator; }
is_running() { "$SUP" status "$1" 2>/dev/null | head -1 | grep -q ': running'; }
launches_of() { "$SUP" status "$1" 2>/dev/null | head -1 | sed -n 's/.*launches in last hour: \([0-9]*\).*/\1/p'; }
merges_running() { $MERGEQ list 2>/dev/null | grep -c '^#[0-9]* *running' || true; }

# --- check (read-only) -------------------------------------------------------------------------------------------------
cmd_check() {
	local u s l n load free
	say "== units and timers"
	for u in $UNITS; do
		s=$($SYSCTL is-active "$u" 2>/dev/null || true)
		if [ "$s" = active ]; then say "ok   $u"; else warn "$u is '${s:-unknown}'"; fi
	done
	say "== lane sessions"
	for l in $(all_sessions); do
		if is_running "$l"; then say "ok   $("$SUP" status "$l" 2>/dev/null | head -1)"; else warn "$l is not running"; fi
	done
	say "== merge queue"
	if $MERGEQ daemon status 2>&1 | grep -qi 'worker running'; then say "ok   worker running ($(merges_running) merge(s) running)"; else warn "merge queue worker not running"; fi
	say "== host"
	if [ -r /proc/loadavg ]; then
		load=$(cut -d' ' -f1 /proc/loadavg)
		if [ "${load%.*}" -ge "$MAX_LOAD" ]; then warn "load $load >= $MAX_LOAD"; else say "ok   load $load"; fi
	fi
	free=$(df -Pk "$HOME" | awk 'NR==2 {print int($4/1048576)}')
	if [ "${free:-0}" -lt "$MIN_DISK" ]; then warn "home has ${free:-0} GB free (< $MIN_DISK)"; else say "ok   home has $free GB free"; fi
	[ -f "$LOCAL_ENV" ] && say "ok   local.env present" || warn "local.env missing in $ROOT (tools/ops.sh link)"
	[ -d "${D2_COLD_DIR:-/nonexistent}" ] && say "ok   cold dir present" || warn "cold dir ${D2_COLD_DIR:-unset} missing (mount not back?)"
	n=$("$REAP" --list 2>/dev/null | awk 'NR>1 && $NF=="alive"' | wc -l)
	say "info $n registered process(es) alive (agentreap --list)"
	[ "$PROBLEMS" = 0 ] && say "check: all good" || say "check: $PROBLEMS problem(s)"
	[ "$PROBLEMS" = 0 ]
}

# --- pre: the drain ----------------------------------------------------------------------------------------------------
cmd_pre() {
	local l f age now busy stale="" snap a
	say "== pre-reboot drain ($([ $GO = 1 ] && echo GO || echo dry run))"
	busy=$(merges_running)
	if [ "${busy:-0}" -gt 0 ]; then
		say "a merge is running ($busy): wait for it (tools/mergeq.sh list) before rebooting"
		[ "$FORCE" = 1 ] || { [ "$GO" = 0 ] || die "refusing: merge running (--force to override)"; }
	fi
	now=$(date +%s)
	for l in $(all_sessions); do
		f=$(handoff_of "$l")
		if [ -f "$f" ]; then age=$((now - $(stat -c %Y "$f"))); else age=-1; fi
		if [ "$age" -ge 0 ] && [ "$age" -le "$MAX_AGE" ]; then say "ok   handoff $l is ${age}s old"
		else say "STALE handoff $l ($([ "$age" -lt 0 ] && echo missing || echo "${age}s old")): tell it to write its handoff"; stale="$stale $l"; fi
	done
	if [ -n "$stale" ] && [ "$GO" = 1 ] && [ "$FORCE" = 0 ]; then die "refusing: stale handoffs:$stale (--force to override)"; fi
	snap=$TICK/prereboot-$(date +%Y%m%dT%H%M%S).txt
	if [ "$GO" = 1 ]; then mkdir -p "$TICK"; snapshot >"$snap"; say "do: snapshot written to $snap"
	else say "would: write snapshot to $snap (supervise status, merge queue, registered processes, units)"; fi
	for l in $LANES coordinator; do act "supervise.sh stop $l" "$SUP" stop "$l"; done
	for a in $(echo "$ARMS" | tr ',' ' '); do
		case $a in *[!A-Za-z0-9._-]*|'') die "bad arm name '$a'" ;; esac
		act "agentreap $a (exact registered name)" "$REAP" "$a"
	done
	say "not stopped (name them with --arms NAME,NAME to stop them):"
	"$REAP" --list 2>/dev/null | awk 'NR>1 && $NF=="alive" && $1 !~ /^lanesup-/ {print "  " $1 " pid " $2 " age " $4}'
	say "lost at reboot: crons of the coordinator, lab processes (d2d.*, d2bot, scenarios, door-bench batches, manifest nights, the A2 leg), /tmp, flock and agentrun registries."
	say "this script does not reboot. When the list above is as you want it: reboot yourself."
}
snapshot() {
	echo "prereboot snapshot $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "-- supervise status"; "$SUP" status 2>&1
	echo "-- merge queue"; $MERGEQ list 2>&1 | head -40
	echo "-- registered processes"; "$REAP" --list 2>&1 | awk 'NR==1 || $NF=="alive"'
	echo "-- units"; for u in $UNITS; do echo "$u $($SYSCTL is-active "$u" 2>/dev/null)"; done
}

# --- post: the ordered start ------------------------------------------------------------------------------------------
wait_for() { # DESCRIPTION CMD...: poll up to TRIES times
	local d=$1 i=0; shift
	while [ "$i" -lt "$TRIES" ]; do "$@" >/dev/null 2>&1 && { say "ok   $d"; return 0; }; sleep "$NAP"; i=$((i + 1)); done
	warn "$d: not ready after $((TRIES * NAP))s"; return 1
}
cmd_post() {
	local u s l n last
	say "== post-reboot start ($([ $GO = 1 ] && echo GO || echo dry run))"
	say "-- 1 units and timers (they normally return by themselves; linger is on)"
	for u in $UNITS; do
		s=$($SYSCTL is-active "$u" 2>/dev/null || true)
		[ "$s" = active ] && say "ok   $u" || act "systemctl --user start $u (was '${s:-unknown}')" $SYSCTL start "$u"
	done
	say "-- 2 host values and mounts"
	[ -f "$LOCAL_ENV" ] && say "ok   local.env" || warn "local.env missing (tools/ops.sh link)"
	[ -d "${D2_COLD_DIR:-/nonexistent}" ] && say "ok   cold dir" || warn "cold dir ${D2_COLD_DIR:-unset} missing: mount it first"
	say "-- 3 terminal app (lanes live in its spaces; this script cannot start a GUI app: open it yourself)"
	if [ -n "$APP" ]; then
		if [ "$GO" = 1 ]; then wait_for "terminal app answers ($APP ls)" "$APP" ls || die "start the terminal app, then rerun post --go"
		else say "would: wait for '$APP ls' to answer"; fi
	else warn "LANESUP_APP_BIN is not set: lanes would start without the terminal app (multiplexer mode or refusal). Put LANESUP_APP_BIN=<app binary> in local.env"; fi
	say "-- 4 merge queue worker"
	if $MERGEQ daemon status 2>&1 | grep -qi 'worker running'; then say "ok   worker running"
	else act "mergeq daemon start" $MERGEQ daemon start; fi
	say "-- 5 lanes (coordinator last)"
	for l in $(all_sessions); do
		if is_running "$l"; then say "ok   $l already running"; continue; fi
		n=$(launches_of "$l"); n=${n:-0}
		last=$(tail -n 5 "$(handoff_of "$l")" 2>/dev/null | grep -c STOPPED || true)
		if [ "$n" -ge "${LANESUP_MAX_RESTARTS:-3}" ] || [ "${last:-0}" -gt 0 ]; then act "supervise.sh reset $l (rate limit or STOPPED line)" "$SUP" reset "$l"; fi
		act "supervise.sh start $l" "$SUP" start "$l"
		[ "$GO" = 0 ] || wait_for "$l running" is_running "$l" || true
	done
	say "-- 6 verify"
	if [ "$GO" = 1 ]; then PROBLEMS=0; cmd_check; else say "would: run check"; fi
	say "next: tools/lanes/lanewatch.sh --dry-run (alerts a lane that died). The coordinator recreates its crons from its handoff; lab arms and the A2 leg are restarted by hand (runbook)."
}

cmd=plan
if [ $# -gt 0 ]; then case $1 in plan|pre|post|check) cmd=$1; shift ;; -*) usage ;; *) usage ;; esac; fi
while [ $# -gt 0 ]; do
	case $1 in
	--go) GO=1 ;;
	--force) FORCE=1 ;;
	--arms) shift; [ $# -gt 0 ] || usage; ARMS=$1 ;;
	--arms=*) ARMS=${1#--arms=} ;;
	*) usage ;;
	esac
	shift
done
case $ARMS in *[!A-Za-z0-9._,-]*) die "bad --arms value '$ARMS' (comma separated exact names)" ;; esac
case $cmd in
plan) [ "$GO" = 0 ] || die "plan never acts; use pre --go or post --go"; cmd_pre; echo; cmd_post ;;
pre) cmd_pre ;;
post) cmd_post ;;
check) cmd_check ;;
esac
