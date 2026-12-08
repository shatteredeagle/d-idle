#!/bin/sh
# One command for every headless page check (hdrcheck, livecheck, retcheck, vaultcheck, setupcheck, hallcheck, policycheck): starts the frozen
# fixture viewer once per build and runs each tools/uishots/*check.py against it. Run on the worker host (needs python3 with playwright):
#   nice -n 19 tools/uishots/pagechecks.sh [OUT_DIR]   (through labrun)
# Exit 1 when any check fails (all of them still run). UISHOTS_PORT picks another port.
cd "$(dirname "$0")/../.." || exit 2
out=$1; [ -n "$out" ] && mkdir -p "$out"
port=${UISHOTS_PORT:-18977}
bin=$(mktemp -d) || exit 2
go build -o "$bin/uishots" ./tools/uishots || exit 2
rc=0
for class in sorceress paladin; do
	( [ -n "$UISHOTS_DELAY" ] && sleep "$UISHOTS_DELAY"; exec "$bin/uishots" serve -addr 127.0.0.1:$port -class $class ) >"$bin/serve-$class.log" 2>&1 &
	pid=$!
	# readiness, not a fixed sleep: the page and a JSON route must answer 200 (60 s), UISHOTS_DELAY (test only) delays the listener
	i=0; until curl -sf "http://127.0.0.1:$port/watch/policy" >/dev/null 2>&1 && curl -sf "http://127.0.0.1:$port/api/hero" >/dev/null 2>&1; do kill -0 $pid 2>/dev/null || { echo "viewer ($class) exited (port $port busy?)" >&2; cat "$bin/serve-$class.log" >&2; rc=1; continue 2; }; i=$((i+1)); [ $i -gt 120 ] && { echo "viewer ($class) not ready after 60 s: see $bin/serve-$class.log" >&2; cat "$bin/serve-$class.log" >&2; kill $pid; rc=1; continue 2; }; sleep 0.5; done
	for c in tools/uishots/*check.py; do
		echo "== $class $(basename "$c")"
		python3 -I "$c" "http://127.0.0.1:$port" ${out:+"$out"} || rc=1
	done
	kill $pid; wait $pid 2>/dev/null
done
rm -rf "$bin"
exit $rc
