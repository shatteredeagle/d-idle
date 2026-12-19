#!/usr/bin/env bash
# lanewatch: tell the owner once when a lane session is down, clear the line when it runs again.
# usage: tools/lanes/lanewatch.sh [--dry-run]     (meant for a 5 minute user timer; read-only toward the lanes)
# A lane is down when `supervise.sh status` says "not running", or when its handoff file ($TICK/lane-<lane>-handoff.md,
# last lines) carries a STOPPED line and status does not say running. A lane stopped on request is not alarming.
# Channel: $LANEWATCH_NOTIFY "<line>" if set, else tools/needs-you.sh add lane-<lane>-down now ... (docs/needs-you.md).
# One alert per lane and reason: the state file $STATE/watch/<lane>.alert holds the reason; same reason, no repeat.
# Environment: LANESUP_TICK_DIR, LANESUP_STATE_DIR (as supervise.sh), LANEWATCH_SUPERVISE, LANEWATCH_NEEDS_YOU, LANEWATCH_NOTIFY.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
TICK=${LANESUP_TICK_DIR:-$HOME/.cache/tick}
STATE=${LANESUP_STATE_DIR:-$TICK/lanesup}
SUP=${LANEWATCH_SUPERVISE:-$ROOT/tools/lanes/supervise.sh}
NEEDS=${LANEWATCH_NEEDS_YOU:-$ROOT/tools/needs-you.sh}
DRY=0; [ "${1:-}" = --dry-run ] && DRY=1
W=$STATE/watch; mkdir -p "$W"

status=$("$SUP" status 2>/dev/null || true)
lanes=$(
	{ printf '%s\n' "$status" | sed -n 's/^\([a-z0-9-]*\): \(running\|not running\).*/\1/p'
	  for f in "$TICK"/lane-*-handoff.md; do [ -e "$f" ] || continue; b=${f##*/}; b=${b#lane-}; echo "${b%-handoff.md}"; done
	  for f in "$W"/*.alert; do [ -e "$f" ] || continue; b=${f##*/}; echo "${b%.alert}"; done
	} | sort -u
)

notify() { # LANE LINE
	if [ -n "${LANEWATCH_NOTIFY:-}" ]; then "$LANEWATCH_NOTIFY" "$2" || true
	else "$NEEDS" add "lane-$1-down" now "$2" "look at the handoff, fix the cause, then: tools/lanes/supervise.sh reset $1 and start it" || true; fi
}
clear_line() { # LANE
	[ -n "${LANEWATCH_NOTIFY:-}" ] || "$NEEDS" done "lane-$1-down" "lane is running again (lanewatch)" 2>/dev/null || true
}

for lane in $lanes; do
	h=$TICK/lane-$lane-handoff.md; [ "$lane" = coordinator ] && h=$TICK/coordinator-handoff.md
	af=$W/$lane.alert
	st=$(printf '%s\n' "$status" | sed -n "s/^$lane: \(running\|not running\).*/\1/p" | head -1)
	last=""; [ -f "$h" ] && last=$(tail -n 5 "$h" | grep STOPPED | tail -n 1)
	lastline=""; [ -f "$h" ] && lastline=$(grep ' supervisor(' "$h" | tail -n 1)
	reason=""; since=unknown
	if [ "$st" = running ]; then reason=""
	elif [ -n "$last" ]; then
		reason=$(printf '%s' "$last" | sed 's/^[^ ]* supervisor([^)]*): //; s/^STOPPED: *//'); since=${last%% *}
	elif [ "$st" = "not running" ]; then
		case $lastline in *"stopped on request"*) continue ;; esac
		reason="not running${lastline:+ ($(printf '%s' "$lastline" | sed 's/^[^ ]* supervisor([^)]*): //'))}"; since=${lastline%% *}; [ -n "$since" ] || since=unknown
	fi
	if [ -z "$reason" ]; then
		if [ -e "$af" ]; then [ "$DRY" = 1 ] && echo "clear $lane" || { clear_line "$lane"; rm -f "$af"; }; fi
		continue
	fi
	line="lane $lane down since $since: $reason"
	if [ -e "$af" ] && [ "$(cat "$af")" = "$reason" ]; then continue; fi
	if [ "$DRY" = 1 ]; then echo "alert: $line"; continue; fi
	[ ! -e "$af" ] || clear_line "$lane"   # reason changed: replace the old line
	notify "$lane" "$line"
	printf '%s' "$reason" >"$af"
done
