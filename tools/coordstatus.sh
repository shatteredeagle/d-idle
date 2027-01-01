#!/usr/bin/env bash
# One block of coordinator tick facts (read-only). Each source fails soft with
# "unavailable: <reason>". Usage: tools/coordstatus.sh
# Env: COORDSTATUS_TIMEOUT (seconds per source, default 60).
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
tmo=${COORDSTATUS_TIMEOUT:-60}

# run LABEL CMD...: print the command's output, or one unavailable line
run() {
	local out rc
	out=$(timeout "$tmo" "$@" 2>&1) && rc=0 || rc=$?
	if [ "$rc" -ne 0 ] && [ -z "$out" ]; then
		echo "unavailable: $1 exited $rc"
		return 1
	fi
	printf '%s\n' "$out"
	return "$rc"
}
sect() { printf '\n== %s ==\n' "$1"; }

echo "coordstatus $(date '+%F %T %Z')"

sect "origin/main"
if timeout "$tmo" git -C "$root" fetch origin -q 2>/dev/null; then
	sha=$(git -C "$root" rev-parse --short origin/main 2>/dev/null) || sha=
	ts=$(git -C "$root" log -1 --format=%ct origin/main 2>/dev/null) || ts=
	if [ -n "$sha" ] && [ -n "$ts" ]; then
		age=$(( $(date +%s) - ts ))
		echo "head $sha, age $((age / 60)) min ($(git -C "$root" log -1 --format=%s origin/main 2>/dev/null))"
	else
		echo "unavailable: cannot resolve origin/main"
	fi
else
	echo "unavailable: git fetch origin failed"
fi

sect "merge queue"
ops=${COORDSTATUS_OPS:-$here/ops.sh}
if lst=$(timeout "$tmo" "$ops" run mergeq.sh list 2>&1); then
	active=$(printf '%s\n' "$lst" | grep -E '^#[0-9]+ +(queued|running)' || true)
	if [ -n "$active" ]; then echo "$active" | cut -c1-140; else echo "queued/running: none"; fi
	echo "last 3 failures (highest ids):"
	fails=$(printf '%s\n' "$lst" | grep -E '^#[0-9]+ +failed' | sort -t'#' -k2,2nr | head -3 || true)
	if [ -n "$fails" ]; then
		# print each failure line plus its first reason line
		while IFS= read -r l; do
			echo "  $(printf '%s' "$l" | cut -c1-140)"
		done <<<"$fails"
	else
		echo "  none"
	fi
else
	echo "unavailable: mergeq list failed (${lst%%$'\n'*})"
fi
if idle=$(timeout "$tmo" "$ops" run mergeq.sh wait --idle --timeout 1 2>&1); then
	echo "idle: yes (${idle%%$'\n'*})"
else
	echo "idle: no (${idle%%$'\n'*})"
fi

sect "main CI"
if command -v gh >/dev/null 2>&1; then
	ci=$(cd "$root" && timeout "$tmo" gh run list -L 1 --branch main --workflow ci 2>&1) && [ -n "$ci" ] \
		&& echo "$ci" | cut -c1-160 || echo "unavailable: gh run list failed (${ci%%$'\n'*})"
else
	echo "unavailable: gh not installed"
fi

sect "host load"
if u=$(uptime 2>&1); then echo "$u"; else echo "unavailable: uptime failed"; fi

sect "alerts"
la=$(command -v labalerts 2>/dev/null || true)
[ -z "$la" ] && [ -x "$HOME/.local/bin/labalerts" ] && la=$HOME/.local/bin/labalerts
if [ -n "$la" ]; then
	a=$(timeout "$tmo" "$la" 2>&1) && echo "${a:-no firing alerts}" || echo "unavailable: labalerts failed (${a%%$'\n'*})"
else
	echo "labalerts not installed"
fi

sect "lane messages"
echo "unread lane message count: not available to a script (check the session inbox)"

sect "plan"
if pl=$(cd "$root" && timeout "$tmo" python3 -I tools/backlog/plan.py 2>&1); then
	printf '%s\n' "$pl" | grep -E '^(PLAN|NOW|NEXT|WAITING|BLOCKED|STALE)' | head -8
else
	echo "unavailable: plan.py failed (${pl%%$'\n'*})"
fi
exit 0
