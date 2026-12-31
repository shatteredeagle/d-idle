#!/bin/bash
# Experiment launcher (card expmanifest): starts the arms of a manifest (manifest.py documents the schema) with the caps, stops and
# start rules enforced. Dry run by default: validates, prints the exact per-arm command and environment, draws nothing, starts nothing.
#   tools/provingground/exp/launch.sh MANIFEST [--out DIR] [--go]
# --go: manifest.py plan --go draws the pool seeds (spent ledger) and writes MANIFEST.json, MANIFEST.sha256, ARM.txt, SENTINEL and
# seeds.json into DIR BEFORE the first arm; then the arms start one by one through tools/agentrun.sh at nice 19 once the load gate
# (1-minute load average < start.load_max) and the arm cap (start.max_arms running) allow; while arms run, `stopread.sh enforce DIR`
# stops the non-sentinel arms at the minute-600 read (stop.enforce). ANDY_CAP_VMIN is exported per arm from cap_vmin.
# Foreground until every arm has finished (run it itself through tools/agentrun.sh); a bounded wait: EXP_MAX_WAIT_S (default 90000).
# After each arm start the launcher waits up to EXP_START_WAIT s for the arm to be alive: an `andyrecert:` line in start-ROW-SEED.log (the
# arm refused or died) stops the whole night by exact registered name (agentreap.sh, never pkill) and exits 1.
# Out dir default: ~/.cache/andyrecert/exp-EXPERIMENT. Test hooks (env): EXP_AGENTRUN, EXP_ANDYRECERT, EXP_STOPREAD, EXP_LOAD_CMD,
# EXP_AGENTREAP, EXP_START_WAIT (seconds, default 60), EXP_SLEEP (command), EXP_POLL (seconds), EXP_POOL (pool files), EXP_ARMS, EXP_LEDGER, EXP_TREE_CHECK.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../../.." && pwd)
usage() { sed -n 2,3p "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }
[ $# -ge 1 ] || usage
manifest=$1; shift; out=; go=0
while [ $# -gt 0 ]; do
	case $1 in
	--go) go=1; shift ;;
	--out) out=${2:-}; shift 2 || usage ;;
	*) usage ;;
	esac
done
agentrun=${EXP_AGENTRUN:-$repo/tools/agentrun.sh}
andyrecert=${EXP_ANDYRECERT:-tools/provingground/andyrecert.sh}
agentreap=${EXP_AGENTREAP:-$repo/tools/agentreap.sh}
stopread=${EXP_STOPREAD:-$repo/tools/provingground/stopread.sh}
load_cmd=${EXP_LOAD_CMD:-"cut -d' ' -f1 /proc/loadavg"}
sleepcmd=${EXP_SLEEP:-sleep}; poll=${EXP_POLL:-30}
max_wait=${EXP_MAX_WAIT_S:-90000}

exp=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["experiment"])' "$manifest" 2>/dev/null) || { echo "launch: cannot read experiment id of $manifest" >&2; exit 2; }
[ -n "$out" ] || out=$HOME/.cache/andyrecert/exp-$exp
margs=(--out "$out")
[ -z "${EXP_ARMS:-}" ] || margs+=(--arms "$EXP_ARMS")
[ -z "${EXP_LEDGER:-}" ] || margs+=(--ledger "$EXP_LEDGER")
for f in ${EXP_POOL:-}; do margs+=(--pool "$f"); done
[ -z "${EXP_TREE_CHECK:-}" ] || margs+=(--check-tree)
[ "$go" = 0 ] || margs+=(--go)

plan=$(python3 -I "$here/manifest.py" plan "$manifest" "${margs[@]}") || { echo "launch: manifest REFUSED, nothing started" >&2; exit 1; }
hash=; rules=; arms=(); envs=()
while IFS=$'\t' read -r kind a b c d e f g; do
	case $kind in
	HASH) hash=$a ;;
	RULES) load_max=$a max_arms=$b ttl=$c enforce=$d tree=$e ;;
	ENV) envs+=("$a=$b") ;;
	ARM) arms+=("$a	$b	$c	$d	$e	$f	$g") ;;
	esac
done <<< "$plan"

# the exact environment and command of one arm (printed by the dry run, executed by --go)
arm_env() { # CAP KNOBS
	printf 'ANDY_OUT=%s ANDY_SEEDS=%s ANDY_CAP_VMIN=%s' "$out" "$out/seeds.json" "$1"
	[ "$2" = - ] || printf ' D2SCEN_KNOBS=%s' "$2"
	for kv in "${envs[@]}"; do printf ' %s' "$kv"; done
}
arm_cmd() { # ROW CLASS SEED
	printf 'cd %s && nice -n 19 %s andyrecert-%s-%s --ttl %s -- %s run %s %s %s' "$tree" "$agentrun" "$1" "$3" "$ttl" "$andyrecert" "$1" "$2" "$3"
}

echo "experiment $exp manifest sha256 $hash"
echo "start rules: load < $load_max, max $max_arms arm(s) at once, hidden, nice 19, ttl ${ttl}s; stop at minute 600 enforce=$enforce"
if [ "$go" = 0 ]; then
	echo "DRY RUN (nothing drawn, nothing started; --go starts):"
	for l in "${arms[@]}"; do
		IFS=$'\t' read -r arm row cls seed cap sent knobs <<< "$l"
		echo "arm $arm seed $seed sentinel=$sent"
		echo "  env: $(arm_env "$cap" "$knobs")"
		echo "  cmd: $(arm_cmd "$row" "$cls" "$seed")"
	done
	[ "$enforce" = true ] && echo "stop: $stopread enforce $out --cap-min <max cap> every poll"
	exit 0
fi

[ -s "$out/MANIFEST.sha256" ] && [ "$(cat "$out/MANIFEST.sha256")" = "$hash" ] || { echo "launch: manifest hash is not on disk, nothing started" >&2; exit 1; }
maxcap=0; for l in "${arms[@]}"; do IFS=$'\t' read -r _ _ _ _ cap _ <<< "$l"; [ "$cap" -le "$maxcap" ] || maxcap=$cap; done

procs=${D2D_PROCS_DIR:-$HOME/d2d-lab/procs}
running() { # count arms of this experiment whose registered pid is alive
	n=0
	for l in "${arms[@]}"; do
		IFS=$'\t' read -r _ row _ seed _ <<< "$l"
		for r in "$procs/andyrecert-$row-$seed"/*; do
			[ -f "$r" ] || continue
			read -r pid _ < "$r"
			[ -n "$pid" ] && kill -0 "$pid" 2>/dev/null && n=$((n + 1))
		done
	done
	echo $n
}
rowmetrics=${EXP_ROWMETRICS_CMD:-"python3 -I $repo/tools/provingground/rowmetrics.py"}
# stopread reads ARMDIR/SIGNALS.min600.json and nothing else in this path writes it: for each live arm whose newest pace line (cheap tail
# read, same as andyrecert.sh cap_virtual) is past game minute 600 and that has no signals file yet, run rowmetrics --panel --write-signals.
# At most 3 tries per arm (marker .signals-try-N in the arm folder); the writer needs a minute line with age > 600, hence the retry.
write_signals() {
	local l row seed d lg v n
	for l in "${arms[@]}"; do
		IFS=$'\t' read -r _ row _ seed _ <<< "$l"
		arm_alive "$row" "$seed" || continue
		d=$(compgen -G "$out/*-$seed/RUN.txt" | head -1); [ -n "$d" ] || continue; d=$(dirname "$d")
		[ ! -f "$d/SIGNALS.min600.json" ] || continue
		n=$(ls "$d"/.signals-try-* 2>/dev/null | wc -l); [ "$n" -lt 3 ] || continue
		lg=$(find "$d/out" -name '*.bot.log' 2>/dev/null | head -1); [ -n "$lg" ] || continue
		v=
		for w in 1000000 8000000 64000000; do
			v=$(tail -c "$w" "$lg" 2>/dev/null | grep -a '"msg":"pace"' | tail -n 1 | sed -n 's/.*"virtual":\([0-9]*\).*/\1/p')
			[ -n "$v" ] && break
		done
		[ -n "$v" ] && [ "$v" -ge 36000000000000 ] || continue # 600 game minutes in ns
		: > "$d/.signals-try-$((n + 1))"
		$rowmetrics --panel --write-signals "$d" > /dev/null 2>&1 || echo "launch: signals writer failed for $d" >&2
	done
}
enforce_stops() { [ "$enforce" != true ] || write_signals; [ "$enforce" != true ] || "$stopread" enforce "$out" --cap-min "$maxcap" 2>&1 | grep -v '^WAIT' | sed 's/^/stopread: /'; }
arm_alive() { # ROW SEED: a registered pid of this arm is alive
	for r in "$procs/andyrecert-$1-$2"/*; do
		[ -f "$r" ] || continue
		read -r pid _ < "$r"
		[ -n "$pid" ] && kill -0 "$pid" 2>/dev/null && return 0
	done
	return 1
}
stop_night() { # exact registered names of every arm, no pattern kill
	for l in "${arms[@]}"; do IFS=$'\t' read -r _ r _ sd _ <<< "$l"; "$agentreap" "andyrecert-$r-$sd" > /dev/null 2>&1; done
}
# 0 = arm is up (or finished cleanly), 1 = its start log holds an andyrecert: error line (printed), after at most EXP_START_WAIT s
arm_started() { # ROW SEED
	lg=$out/start-$1-$2.log
	n=$(awk -v w="${EXP_START_WAIT:-60}" -v p="$poll" 'BEGIN{n=int(w/p); print (n<1?1:n)}')
	for _ in $(seq "$n"); do
		if grep -q '^andyrecert:' "$lg" 2>/dev/null; then echo "launch: arm $1 seed $2 failed to start: $(grep -m1 '^andyrecert:' "$lg")" >&2; return 1; fi
		compgen -G "$out/*-$2/RUN.txt" > /dev/null && return 0
		arm_alive "$1" "$2" || { [ -n "$(ls "$procs/andyrecert-$1-$2" 2>/dev/null)" ] && return 0; }
		$sleepcmd "$poll"
	done
	grep -q '^andyrecert:' "$lg" 2>/dev/null && { echo "launch: arm $1 seed $2 failed to start: $(grep -m1 '^andyrecert:' "$lg")" >&2; return 1; }
	return 0
}
waited=0
tick() { $sleepcmd "$poll"; waited=$((waited + ${poll%.*} + 0)); [ "$waited" -le "$max_wait" ] || { echo "launch: waited past EXP_MAX_WAIT_S ($max_wait s); arms left running, nothing killed" >&2; exit 3; }; }

for l in "${arms[@]}"; do
	IFS=$'\t' read -r arm row cls seed cap sent knobs <<< "$l"
	while :; do
		load=$(eval "$load_cmd")
		if ! awk -v l="${load:-999}" -v m="$load_max" 'BEGIN{exit !(l+0 < m+0)}'; then echo "gate: load $load >= $load_max, waiting before $arm seed $seed"
		elif [ "$(running)" -ge "$max_arms" ]; then :
		else break; fi
		enforce_stops; tick
	done
	(
		export ANDY_OUT=$out ANDY_SEEDS=$out/seeds.json ANDY_CAP_VMIN=$cap
		if [ "$knobs" != - ]; then export D2SCEN_KNOBS=$knobs; else unset D2SCEN_KNOBS; fi
		for kv in "${envs[@]}"; do export "${kv?}"; done
		cd "$tree" && setsid nice -n 19 "$agentrun" "andyrecert-$row-$seed" --ttl "$ttl" -- "$andyrecert" run "$row" "$cls" "$seed" > "$out/start-$row-$seed.log" 2>&1 < /dev/null &
	)
	for _ in $(seq 40); do [ -n "$(ls "$procs/andyrecert-$row-$seed" 2>/dev/null)" ] && break; $sleepcmd "$poll"; done # registered, so the arm cap sees it
	arm_started "$row" "$seed" || { echo "launch: stopping the night (arms stopped by registered name)" >&2; stop_night; exit 1; }
	echo "started $arm seed $seed (cap $cap vmin, manifest $hash)"
	$sleepcmd "$poll"
done
while [ "$(running)" -gt 0 ]; do enforce_stops; tick; done
enforce_stops
echo "launch: all arms of $exp finished"
