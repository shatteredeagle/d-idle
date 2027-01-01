#!/bin/bash
# One whole-repo gate at a time, host-wide (card gatecap, TASK-76317). Incident 2027-01-02: about 21 concurrent go test / go build
# runs took the worker host to load 130 and the shared Go build cache returned missing files.
# Usage: tools/gate-slot.sh [--name N] [--max-load 45] [--wait-load SECS] [--wait-lock SECS] [--retry-cache] -- CMD...
#        tools/gate-slot.sh --match-cache-damage < output     (exit 0 when the text shows the damaged-cache signature)
# It takes an exclusive lock (flock; a mkdir lock where flock is missing, e.g. macOS), then waits until the 1-minute load average is
# below --max-load, then runs CMD with the lock held. A bounded wait on either step ends with exit 75 and a message, never a hang.
# --retry-cache re-runs CMD once when its output matches the build-cache damage signature (the same one tools/preflight-local.sh uses).
# Run it ON the worker host (`labrun HOST -- tools/gate-slot.sh ... -- cmd`): the lock is per machine, so it must be the machine whose
# cores and Go cache the gate uses. Env: GATE_SLOT_LOCK (lock path), GATE_SLOT_LOADAVG (file instead of /proc/loadavg, tests),
# GATE_SLOT_POLL (seconds between polls, default 5), GATE_SLOT_MAX_LOAD, GATE_SLOT_WAIT_LOAD (default 1800), GATE_SLOT_WAIT_LOCK (default 7200).
set -u
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=lib/portable.sh
. "$here/lib/portable.sh"

# The one place the signature lives: could not import / invalid cache / a go-build cache file that no longer exists.
CACHE_SIG='could not import|invalid cache|go-build/[^ ]*: (no such file or directory|not found)|build cache.*(missing|corrupt)'
if [ "${1:-}" = --match-cache-damage ]; then grep -qE "$CACHE_SIG"; exit $?; fi

name=gate max=${GATE_SLOT_MAX_LOAD:-45} wl=${GATE_SLOT_WAIT_LOAD:-1800} wk=${GATE_SLOT_WAIT_LOCK:-7200} retry=0
poll=${GATE_SLOT_POLL:-5} lock=${GATE_SLOT_LOCK:-${TMPDIR:-/tmp}/d2lod-gate-slot.lock}
usage() { echo "usage: tools/gate-slot.sh [--name N] [--max-load L] [--wait-load S] [--wait-lock S] [--retry-cache] -- CMD..." >&2; exit 2; }
while [ $# -gt 0 ]; do
	case $1 in
	--name) name=${2:-}; shift ;;
	--max-load) max=${2:-}; shift ;;
	--wait-load) wl=${2:-}; shift ;;
	--wait-lock) wk=${2:-}; shift ;;
	--retry-cache) retry=1 ;;
	--) shift; break ;;
	*) usage ;;
	esac
	shift
done
[ $# -gt 0 ] || usage
say() { echo "gate-slot[$name]: $*" >&2; }

cleanup=
trap 'eval "$cleanup"' EXIT
trap 'exit 143' TERM INT HUP
if command -v flock >/dev/null 2>&1; then
	exec 9>"$lock" || { say "cannot open lock $lock"; exit 2; }
	if ! flock -n 9; then
		say "another whole-repo gate holds $lock; waiting up to ${wk}s"
		flock -w "$wk" 9 || { say "gave up after ${wk}s waiting for the gate slot (lock $lock)"; exit 75; }
	fi
else
	# No flock (macOS): a mkdir lock with the owner pid; a dead owner's lock is taken over.
	say "flock not found: using a mkdir lock at $lock.d"
	t0=$(date +%s)
	until mkdir "$lock.d" 2>/dev/null; do
		op=$(cat "$lock.d/pid" 2>/dev/null)
		if [ -n "$op" ] && ! kill -0 "$op" 2>/dev/null; then rm -rf "$lock.d"; continue; fi
		[ $(($(date +%s) - t0)) -ge "$wk" ] && { say "gave up after ${wk}s waiting for the gate slot (lock $lock.d, owner ${op:-?})"; exit 75; }
		sleep "$poll"
	done
	echo $$ >"$lock.d/pid"; cleanup="rm -rf '$lock.d'"
fi
say "slot taken (lock $lock)"

load1() { pt_loadavg "${GATE_SLOT_LOADAVG:-}" | cut -d' ' -f1; }
t0=$(date +%s)
while :; do
	l=$(load1); l=${l%%.*}
	case $l in ''|*[!0-9]*) say "cannot read the load average; starting anyway"; break ;; esac
	[ "$l" -lt "$max" ] && break
	[ $(($(date +%s) - t0)) -ge "$wl" ] && { say "load $l still >= $max after ${wl}s; not starting (exit 75)"; exit 75; }
	say "load $l >= $max; waiting (polls every ${poll}s, gives up after ${wl}s)"
	sleep "$poll"
done

[ "$retry" = 1 ] || { "$@"; exit $?; }
out=$(mktemp) || exit 2
cleanup="${cleanup:+$cleanup; }rm -f '$out'"
"$@" 2>&1 | tee "$out"; rc=${PIPESTATUS[0]}
if [ "$rc" != 0 ] && "$0" --match-cache-damage <"$out"; then
	say "go build cache damage suspected in the output; retrying once (heal: docs/process/gate-load-cap.md)"
	"$@"; rc=$?
fi
exit "$rc"
