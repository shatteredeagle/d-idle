#!/usr/bin/env bash
# One-screen morning status for the 0.1.7 cut (checklist: docs/process/morning-0.1.7-checklist-2026-12-11.md).
#   tools/morning.sh
# READ-ONLY: prints; never writes, kills or starts anything (the gate check and the ledger scan only read files).
# Every external command is an env override so tools/morning_test.sh can run it with fakes:
#   MORNING_DATE MORNING_LOADAVG MORNING_NPROC MORNING_AGENTS (agentreap --list) MORNING_ANDY_OUT MORNING_SOAK_LOG
#   MORNING_MAC_CMD (prints N=, LAST=, STOP=, VERDICT= lines) MORNING_MERGEQ (mergeq list) MORNING_CUT (release worktree)
#   MORNING_GATE (gate check command, run inside MORNING_CUT) MORNING_SYSTEMCTL MORNING_G3_DIR MORNING_SOAK_TOTAL
# MAC_LABRUN_HOST names the Mac worker (no default); unset skips the Mac line and says how to enable it.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/.." && pwd)
: "${MORNING_DATE:=date}" "${MORNING_LOADAVG:=/proc/loadavg}" "${MORNING_NPROC:=nproc}"
: "${MORNING_AGENTS:=$repo/tools/agentreap.sh --list}" "${MORNING_ANDY_OUT:=$HOME/.cache/andyrecert/sum}"
: "${MORNING_SOAK_LOG:=$HOME/.cache/linuxsoak5/run-E/out/samples.log}" "${MORNING_SOAK_TOTAL:=48}"
: "${MORNING_MERGEQ:=$HOME/code/d2lod-ops/tools/mergeq.sh list}" "${MORNING_CUT:=$HOME/code/d2lod-wt/cut017}"
: "${MORNING_GATE:=tools/didle-gate-check.sh didle-v0.1.7}" "${MORNING_SYSTEMCTL:=systemctl --user is-active}"
: "${MORNING_G3_DIR:=$HOME/.cache/g3prep/final}"
: "${MORNING_MAC_CMD:=labrun ${MAC_LABRUN_HOST:-NOHOST} -- sh -c 'f=\$HOME/macsoak-0.1.6/run-G/out; echo N=\$(grep -c \" sample [0-9]* of [0-9]*\$\" \$f/samples.log); echo LAST=\$(tail -n 1 \$f/samples.log | cut -c1-160); echo STOP=\$(grep -m1 \"stop exit\" \$f/samples.log | cut -c1-160); echo VERDICT=\$(tail -n 2 \$f/verdict.txt 2>/dev/null | tr \"\\n\" \" \" | cut -c1-300)'}"
est() { TZ=America/New_York $MORNING_DATE "$@"; }
hm=$(est +%H%M); now=$((10#${hm:0:2} * 60 + 10#${hm:2:2}))

echo "== morning 0.1.7 ==  $(est '+%F %H:%M') EST   load $(cut -d' ' -f1-3 "$MORNING_LOADAVG") on $($MORNING_NPROC) cores"

echo "-- Andariel drain (recert, $MORNING_ANDY_OUT)"
agents=$($MORNING_AGENTS 2>&1 || true)
alive=$(printf '%s\n' "$agents" | awk '$1=="andyrecert" && $NF=="alive"' | wc -l)
echo "slots alive: $alive"
drain_done=0; ndirs=0
for d in "$MORNING_ANDY_OUT"/level.*-[0-9]*; do
	[ -d "$d" ] && [ -f "$d/RUN.txt" ] || continue
	ndirs=$((ndirs + 1)); id=$(basename "$d"); seed=${id##*-}; cls=$(sed -n 's/.* class \([A-Za-z]*\) seed.*/\1/p' "$d/RUN.txt" | head -1)
	if grep -q '^rc ' "$d/RUN.txt"; then st="finished $(grep '^rc ' "$d/RUN.txt" | tail -1)"; drain_done=$((drain_done + 1))
	elif grep -q '^ttl' "$d/RUN.txt"; then st="killed at window end (not a try)"
	else st="running"; fi
	kill="kill result: not yet"
	r=$(find "$d/out" -name results.json 2>/dev/null | head -1)
	if [ -n "$r" ]; then
		kill="boss_killed: $(jq -r '[.. | objects | select(.kind? == "boss_killed")] | first | (if . == null then "no assert" elif .ok then "KILL" else "MISS (" + ((.got // "?") | tostring) + ")" end)' "$r" 2>/dev/null || echo "unreadable")"
		l=$(find "$d" -name ledger.jsonl 2>/dev/null | head -1); [ -z "$l" ] || kill="$kill, ledger $(jq -rs '[.[] | .run_label // empty] | last // "no label"' "$l" 2>/dev/null)"
	fi
	printf '  %-9s %s  %s; %s\n' "${cls:-?}" "$seed" "$st" "$kill"
done
[ "$ndirs" -gt 0 ] || echo "  no run folders yet"
[ "$alive" -eq 0 ] || echo "  drain still running (window ends 08:30 EST)"

echo "-- Linux soak E ($MORNING_SOAK_LOG)"
soak_done=0
if [ -f "$MORNING_SOAK_LOG" ]; then
	n=$(grep -c ' sample [0-9]* of [0-9]*$' "$MORNING_SOAK_LOG")
	if grep -q 'stop exit' "$MORNING_SOAK_LOG"; then soak_done=1; echo "finished: $n/$MORNING_SOAK_TOTAL samples; $(grep -m1 'stop exit' "$MORNING_SOAK_LOG" | cut -c1-120)"
	else echo "running: $n/$MORNING_SOAK_TOTAL samples; last: $(tail -n 1 "$MORNING_SOAK_LOG" | cut -c1-140)"; fi
	grep -q ' TRIPWIRE: ' "$MORNING_SOAK_LOG" && echo "  TRIPWIRE line present: $(grep -m1 ' TRIPWIRE: ' "$MORNING_SOAK_LOG" | cut -c1-140)"
else echo "no samples.log (soak not started)"; fi

echo "-- Mac soak G"
g_done=0
if [ -z "${MAC_LABRUN_HOST:-}" ] && [ "$MORNING_MAC_CMD" != "${MORNING_MAC_CMD#labrun NOHOST}" ]; then
	echo "skipped: set MAC_LABRUN_HOST to the Mac worker's labrun name (ends 06:09:37 EST)"
else
	m=$(eval "$MORNING_MAC_CMD" 2>/dev/null | grep -E '^(N|LAST|STOP|VERDICT)=' || true)
	g() { printf '%s\n' "$m" | sed -n "s/^$1=//p" | head -1; }
	if [ -z "$m" ]; then echo "unreachable (labrun gave nothing)"
	else
		echo "samples $(g N)/48 (planned 48 x 600 s)"; echo "last: $(g LAST)"
		if [ -n "$(g STOP)" ]; then g_done=1; echo "finished: $(g STOP)"; echo "verdict: $(g VERDICT)"; fi
	fi
fi

echo "-- mergeq failed"
mq=$($MORNING_MERGEQ 2>&1 || true)
f=$(printf '%s\n' "$mq" | grep -E '^#[0-9]+ +failed ' | tail -5)
[ -n "$f" ] && printf '%s\n' "$f" || echo "  none"
echo "  running: $(printf '%s\n' "$mq" | grep -cE '^#[0-9]+ +running ')"

echo "-- nightly timers"
for t in d2-pg-nightly.timer d2-nightly-race.timer; do printf '  %s: %s\n' "$t" "$($MORNING_SYSTEMCTL $t 2>&1 | head -1)"; done

echo "-- gates (didle-gate-check.sh didle-v0.1.7, in $MORNING_CUT)"
if [ -d "$MORNING_CUT" ] && [ -x "$MORNING_CUT/tools/didle-gate-check.sh" ]; then
	(cd "$MORNING_CUT" && $MORNING_GATE 2>&1) | sed 's/^/  /'
else echo "  cannot run: no release worktree at $MORNING_CUT (git worktree add ~/code/d2lod-wt/cut017 release/0.1.7-prep); evidence is read from the tag tree"; fi

echo "-- next"
if [ "$g_done" != 1 ]; then next="wait for Mac run G (ends 06:09:37 EST), then: MAC_LABRUN_HOST=<mac> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch"
elif [ ! -s "$MORNING_G3_DIR/run-G/samples.log" ]; then next="MAC_LABRUN_HOST=<mac> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch"
elif [ "$soak_done" != 1 ]; then next="wait for soak E (about 08:15), then tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E"
elif ! ls "$MORNING_CUT"/docs/probes/linux-soak-0.1.6-standin-*.md >/dev/null 2>&1; then next="tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E > docs/probes/linux-soak-0.1.6-standin-2026-12-11.md (in the release worktree)"
elif [ "$alive" -gt 0 ]; then next="wait: the drain ends at 08:30 EST"
elif [ "$($MORNING_SYSTEMCTL d2-pg-nightly.timer 2>&1 | head -1)" != active ]; then next="systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer"
else next="python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-11.md, then the checklist"; fi
echo "  $next"
echo "  (steps in order: docs/process/morning-0.1.7-checklist-2026-12-11.md)"
