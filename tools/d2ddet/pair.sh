#!/bin/bash
# Divergence finder: run the full bot twice on the hidden d2d with the SAME seed and a FRESH character, journal every
# command (D2DCTL_JOURNAL), then compare the two journals (cmd/d2ddet). docs/d2d-determinism.md.
#
#   usage (on the worker, in ~/d2d-lab/det): pair.sh TAG BOTBIN SEED TICKS [RUNFOR] [N]
#     TAG     run name; journals land in TAG-A.jnl, TAG-B.jnl (N > 2: TAG-C ...), bot logs in bot-TAG-X.log
#     BOTBIN  d2bot binary in this dir (built by tools/d2ddet/build.sh)
#     SEED    map seed (--seed)
#     TICKS   virtual ticks per run (25 per game second; 5000 = 200 s, 50000 = 2000 s)
#     RUNFOR  wall cap per run (default 12m)
#     N       runs per set (default 2); every run is compared with the first
#   optional environment (the stretch-5 switches): AUTOLOOT=on|off (default off), PAR=n (runs at once), ADDR_BASE, D2D_BIN,
#     D2D_AGENT, D2DCTL_JOURNAL_EVERY, D2DCTL_JOURNAL_CHAIN=1 (call-site chains), DELAY_RUN=C DELAY_MS=8 (run C sleeps DELAY_MS
#     in each exchange), PIN_RUN=D,E,F PIN_CPU=3 (those runs under taskset on one core). Seed-23 stretch 5:
#     AUTOLOOT=on DELAY_RUN=C DELAY_MS=8 PIN_RUN=D,E,F PIN_CPU=3 D2DCTL_JOURNAL_CHAIN=1 pair.sh s5 BOT 23 60000 40m 6
#   offline, no game:  pair.sh --compare A.jnl B.jnl [C.jnl ...]   (every journal against the first, same output and exit codes)
#
# The verdict is COMMANDS-ONLY: the comparison lists the commands each run sent (tick and text) and ignores reply digests,
# state checkpoints and the read verbs (READ_VERBS, default below). A different read or reply that never changed what the
# bot sent does not count (`labels status` is a read the watch/video feed issues when its poll happens to run, so its tick and
# its place in the sequence race with the bot's own commands: pairrace, TASK-76268; `labels on|off|toggle` stay compared); the full journal compare stays available as `d2ddet compare` (FULL=1 prints it after the verdict).
# The commands issued at the FINAL tick are ignored, where the final tick is the tick of the LAST COMMAND record (file order,
# after the read-verb filter) of each journal, the larger of the two: the run cutoff races with the bot's last exchange (live:
# 'debug states' vs 'cmd use 13' at tick 5001, pairfinaltick). NOT the highest tick of any record: the tick column is not
# monotone (another clock interleaves; live 30000-tick row: max tick 14677 at record 174338 of 193153 while the bot quit at
# tick 2179, pairfinaltick2). Everything before the final tick is compared strictly; a journal left with no command before it is REFUSED (exit 3), never IDENTICAL.
# Exit: 0 all identical, 1 some run differs (first differing command and its index are printed), 3 REFUSED (a journal with
# no command, or one a strict prefix of the other: the shorter run stopped early), 2 usage.
#
# Each run gets its own --addr port (ADDR_BASE, default 8480, plus its index) so PAR runs do not collide, and its bot log ends
# with the runner's real exit code.
# Each run holds /tmp/d2d-lab.lock only while its d2d is up (KILLGAP and the lab probes queue on the same lock).
# The d2d is the fork's lab6 (D2D_BIN, default lab6; PAR=n runs n at a time, slot pool), lockstep, managed by the bot; the character is a new Sorceress "Dety" in a
# run-private data dir (no save survives between runs: the start state is the same for A and B).
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
READ_VERBS=${READ_VERBS:-"state dump monsters ground hash npcs items info ping clock screenshot debug:players debug:portals labels:status"}

# cmdcompare A B: commands-only compare of two journals; prints the verdict, returns 0/1/3 (2 on a read error).
cmdcompare() {
  python3 -I - "$1" "$2" "$READ_VERBS" <<'PY'
import sys

def load(path, reads):
    out = []
    last = 0
    with open(path) as f:
        for line in f:
            line = line.rstrip("\n")
            if not line or line.startswith("#"):
                continue
            p = line.split("\t")
            if p[0] != ">":
                continue  # checkpoint
            if len(p) < 3:
                print("%s: bad record %r" % (path, line)); sys.exit(2)
            w = p[2].split()
            v = w[0] if w else ""
            if (v + ":" + w[1] if len(w) > 1 else v) in reads or v in reads:
                continue
            last = int(p[1])  # tick of the last command record in file order, not the highest tick seen
            out.append((int(p[1]), p[2]))
    return out, last

try:
    reads = set(sys.argv[3].split())
    (a, la), (b, lb) = load(sys.argv[1], reads), load(sys.argv[2], reads)
except OSError as e:
    print(e); sys.exit(2)
# the run cutoff races with the bot's last exchange: commands at the final tick (the tick of the last command of either journal, the larger) are not compared
final = max(la, lb)
na, nb = len(a), len(b)
a = [c for c in a if c[0] != final]  # != : other-clock commands above it stay compared
b = [c for c in b if c[0] != final]
print("compare: COMMANDS ONLY (tick and command text; reply digests, checkpoints and read verbs ignored: %s)" % " ".join(sorted(reads)))
print("compare: final tick %d ignored (%d commands in A, %d in B); compared up to the last full tick" % (final, na - len(a), nb - len(b)))
if not a or not b:
    print("REFUSED: no command in %s (%d) or %s (%d): a run that never journaled proves nothing" % (sys.argv[1], len(a), sys.argv[2], len(b)))
    sys.exit(3)
for i in range(min(len(a), len(b))):
    if a[i] != b[i]:
        print("DIFFERENT at command index %d (identical prefix %d commands)" % (i, i))
        print("  A: tick %d  %s" % a[i])
        print("  B: tick %d  %s" % b[i])
        sys.exit(1)
if len(a) != len(b):
    print("REFUSED: one journal is a strict prefix of the other: equal for %d commands, the longer has %d more (the shorter run stopped early)" % (min(len(a), len(b)), abs(len(a) - len(b))))
    sys.exit(3)
print("IDENTICAL: %d commands, last compared tick %d (final tick %d ignored)" % (len(a), a[-1][0], final))
PY
}

# compare_all FIRST OTHER...: every journal against the first; worst exit code wins (1 over 3 over 0).
compare_all() {
  first=$1; shift; worst=0
  for j in "$@"; do
    echo "== $first vs $j"
    rc=0; cmdcompare "$first" "$j" || rc=$?
    echo "commands-only exit $rc (0 identical, 1 different, 2 read error, 3 refused: empty or prefix)"
    if [ -n "${FULL:-}" ] && [ -x "$HERE/d2ddet" ]; then "$HERE/d2ddet" compare "$first" "$j" || true; fi
    case $rc in 1) worst=1 ;; 0) ;; *) [ "$worst" = 1 ] || worst=$rc ;; esac
  done
  return "$worst"
}

if [ "${1:-}" = "--compare" ]; then
  [ $# -ge 3 ] || { echo "usage: pair.sh --compare A.jnl B.jnl [C.jnl ...]" >&2; exit 2; }
  shift
  compare_all "$@"; exit $?
fi
[ $# -ge 4 ] || { sed -n '4,13p' "$0" >&2; exit 2; }
cd "$HERE"
# whole script (lock waits included) runs as one registered process group: tools/agentrun.sh, reap with tools/agentreap.sh
if [ -z "${AGENTRUN_ON:-}" ] && [ -x "$HOME/d2d-lab/bin/agentrun.sh" ]; then
  exec "$HOME/d2d-lab/bin/agentrun.sh" "${D2D_AGENT:-det}" -- env AGENTRUN_ON=1 "$PWD/${0##*/}" "$@"
fi
T=$1; BIN=$2; SEED=$3; TICKS=$4; RUNFOR=${5:-12m}; N=${6:-2}
HOURS=$(python3 -c "print($TICKS/90000)")
export D2BOT_INSTANCE=det D2DSOAK_HOURS=$HOURS D2DCTL_JOURNAL_EVERY=${D2DCTL_JOURNAL_EVERY:-250}
run() {
  X=$1; PORT=$((${ADDR_BASE:-8480} + $2)); rc=0
  rm -rf "data-$T-$X"; mkdir -p "data-$T-$X"
 pin=()
  case ",${PIN_RUN:-}," in *",$X,"*) pin=(taskset -c "${PIN_CPU:-3}") ;; esac
  delay=0; [ "$X" = "${DELAY_RUN:-}" ] && delay=${DELAY_MS:-0}
  D2DCTL_JOURNAL="$PWD/$T-$X.jnl" D2DCTL_DELAY_MS="$delay" \
  $HOME/d2d-lab/d2dslot.sh run -w 3000 -- env D2D_BIN="${D2D_BIN:-$HOME/d2d-lab/fork/bin/d2d.lab6}" D2D_DATA="$HOME/d2d-lab/data" \
    nice -n 10 ${pin[@]+"${pin[@]}"} "./$BIN" --backend d2d --managed --d2d-class 4 --char Dety --seed "$SEED" \
    --toggle autoloot=${AUTOLOOT:-off},autoparty=off --d2d-args "--lockstep" --d2d-linkwait 60s \
    --gamedir "$HOME/d2d-lab/data" --data "$PWD/data-$T-$X" --d2d-sock "$PWD/d2d-$T-$X.sock" \
    --addr "127.0.0.1:$PORT" --goals campaign --run-for "$RUNFOR" > "bot-$T-$X.log" 2>&1 || rc=$?
  echo "exit $rc" >> "bot-$T-$X.log"
}
letters=(A B C D E F G H)
# PAR runs at once (each takes its own slot, at most 3 for the shared box); same seed and binaries, so parallel is as valid as serial.
PAR=${PAR:-1}
for ((i = 0; i < N; i++)); do
  run "${letters[$i]}" "$i" &
  if (( (i + 1) % PAR == 0 )); then wait; fi
done
wait
js=()
for ((i = 1; i < N; i++)); do js+=("$T-${letters[$i]}.jnl"); done
rc=0; compare_all "$T-A.jnl" "${js[@]}" || rc=$?
exit "$rc"
