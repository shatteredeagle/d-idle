#!/bin/bash
# One whole-repo gate at a time, host-wide (card gatecap, TASK-76317). Incident 2027-01-02: about 21 concurrent go test / go build
# runs took the worker host to load 130 and the shared Go build cache returned missing files.
# Usage: tools/gate-slot.sh [--name N] [--max-load 45] [--max-wait SECS] [--retry-cache] -- CMD...
#        tools/gate-slot.sh --match-cache-damage < output     (exit 0 when the text shows the damaged-cache signature)
# It takes an exclusive lock (flock; a mkdir lock where flock is missing, e.g. macOS), then waits until the 1-minute load average is
# below --max-load, then runs CMD with the lock held. --max-wait (default 7200 s) bounds lock plus load wait together: exit 75 and a message, never a hang.
# Stdout is CMD's alone (every wrapper message goes to stderr); CMD's exit code is passed through; CMD runs in its own process group, SIGTERM/INT
# is forwarded to that group, the lock fd is closed for CMD (only the wrapper holds it) and released when the wrapper exits.
# --retry-cache re-runs CMD once when its output matches the build-cache damage signature (the same one tools/preflight-local.sh uses).
# Run it ON the worker host (`labrun HOST -- tools/gate-slot.sh ... -- cmd`): the lock is per machine, so it must be the machine whose
# cores and Go cache the gate uses. Env: GATE_SLOT_LOCK (lock path), GATE_SLOT_LOADAVG (file instead of /proc/loadavg, tests),
# GATE_SLOT_POLL (seconds between polls, default 5), GATE_SLOT_MAX_LOAD (default 45), GATE_SLOT_MAX_WAIT (default 7200).
set -u
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=lib/portable.sh
. "$here/lib/portable.sh"

# The one place the signature lives: could not import / invalid cache / a go-build cache file that no longer exists.
CACHE_SIG='could not import|invalid cache|go-build/[^ ]*: (no such file or directory|not found)|build cache.*(missing|corrupt)'
if [ "${1:-}" = --match-cache-damage ]; then grep -qE "$CACHE_SIG"; exit $?; fi

name=gate max=${GATE_SLOT_MAX_LOAD:-45} mw=${GATE_SLOT_MAX_WAIT:-7200} retry=0
poll=${GATE_SLOT_POLL:-5} lock=${GATE_SLOT_LOCK:-/tmp/d2lod-gate-slot.lock}
usage() { echo "usage: tools/gate-slot.sh [--name N] [--max-load L] [--max-wait S] [--retry-cache] -- CMD..." >&2; exit 2; }
while [ $# -gt 0 ]; do
	case $1 in
	--name) name=${2:-}; shift ;;
	--max-load) max=${2:-}; shift ;;
	--max-wait) mw=${2:-}; shift ;;
	--retry-cache) retry=1 ;;
	--) shift; break ;;
	*) usage ;;
	esac
	shift
done
[ $# -gt 0 ] || usage
say() { echo "gate-slot[$name]: $*" >&2; }
T0=$(date +%s)
left() { echo $((mw - ($(date +%s) - T0))); }

cleanup=
cpid=
trap 'eval "$cleanup"' EXIT
fwd() { [ -n "$cpid" ] && kill -TERM -- "-$cpid" 2>/dev/null; [ -n "$cpid" ] || exit 143; }
trap fwd TERM INT HUP
if command -v flock >/dev/null 2>&1; then
	# the lock file is shared by every user of the host: create it world-writable once
	[ -e "$lock" ] || { : >"$lock" && chmod 666 "$lock"; } 2>/dev/null
	exec 9>>"$lock" || { say "cannot open lock $lock"; exit 2; }
	if ! flock -n 9; then
		say "another whole-repo gate holds $lock; waiting up to $(left)s"
		w=$(left); [ "$w" -gt 0 ] || w=1
		flock -w "$w" 9 || { say "gave up after ${mw}s waiting for the gate slot (lock $lock)"; exit 75; }
	fi
else
	# No flock (macOS): a mkdir lock with the owner pid; a dead owner's lock is taken over.
	say "flock not found: using a mkdir lock at $lock.d"
	until mkdir "$lock.d" 2>/dev/null; do
		op=$(cat "$lock.d/pid" 2>/dev/null)
		if [ -n "$op" ] && ! kill -0 "$op" 2>/dev/null; then rm -rf "$lock.d"; continue; fi
		[ "$(left)" -le 0 ] && { say "gave up after ${mw}s waiting for the gate slot (lock $lock.d, owner ${op:-?})"; exit 75; }
		sleep "$poll"
	done
	echo $$ >"$lock.d/pid"; cleanup="rm -rf '$lock.d'"
fi
say "slot taken (lock $lock)"

load1() { pt_loadavg "${GATE_SLOT_LOADAVG:-}" | cut -d' ' -f1; }
while :; do
	l=$(load1); l=${l%%.*}
	case $l in ''|*[!0-9]*) say "cannot read the load average; starting anyway"; break ;; esac
	[ "$l" -lt "$max" ] && break
	[ "$(left)" -le 0 ] && { say "load $l still >= $max after ${mw}s; not starting (exit 75)"; exit 75; }
	say "load $l >= $max; waiting (polls every ${poll}s, gives up after ${mw}s in total)"
	sleep "$poll"
done

# CMD in its own process group (job control), lock fd closed for it; a forwarded TERM reaches the whole group.
set -m
runcmd() { # runcmd [OUTFILE]: rc of CMD; with OUTFILE its output is also copied there
	if [ -n "${1:-}" ]; then { "${CMD[@]}" 2>&1 9>&- | tee "$1"; exit "${PIPESTATUS[0]}"; } 9>&- & else "${CMD[@]}" 9>&- & fi
	cpid=$!
	wait "$cpid"; rc=$?
	while kill -0 "$cpid" 2>/dev/null; do wait "$cpid"; rc=$?; done # a trapped signal interrupts the first wait
	cpid=
	return "$rc"
}
CMD=("$@")
if [ "$retry" != 1 ]; then runcmd; exit $?; fi
out=$(mktemp) || exit 2
cleanup="${cleanup:+$cleanup; }rm -f '$out'"
runcmd "$out"; rc=$?
if [ "$rc" != 0 ] && "$0" --match-cache-damage <"$out"; then
	say "go build cache damage suspected in the output; retrying once (heal: docs/process/gate-load-cap.md)"
	runcmd; rc=$?
fi
exit "$rc"
