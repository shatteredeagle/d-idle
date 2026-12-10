#!/bin/bash
# act4fid: replay the fresh Act 4 cases (a4_gen.sh) through the fork head's rules::mon_think, counting instead of asserting.
#   tools/agentrun.sh act4fid --ttl 2400 -- bash tools/emu/a4_replay.sh WORK   (WORK holds t/ = the head's test_monster_ai.cpp patched
#   as docs/research/act1-monster-fidelity-2026-12-04.md section 14 lists, the other case files empty, mon_ais_cases.inc = the new cases)
# Compiles against build-navtruth's librules (same recipe as monfid1's build.sh); mismatches print on stderr as "mon_ais AI: case".
TREE=${TREE:-$HOME/d2d-lab/fork/wt-navtruth}; B=${BUILD:-$HOME/d2d-lab/fork/build-navtruth/components}
T=${1:?work}/t
cd "$TREE" || exit 1
IN=$(find components -type d | grep -v build | sed 's/^/-I/' | tr '\n' ' ')
nice -n 19 c++ -std=c++26 -O0 -include cmake/no_near_far.hpp -Wno-missing-field-initializers -Wno-error $IN -Itests -Itests/monsters -c $T/test_monster_ai.cpp -o $T/replay.o > $T/build.log 2>&1 || { echo compile failed; exit 1; }
nice -n 19 c++ $T/replay.o $B/rules/librules.a $(ls $B/tbl/libtbl.a $B/log/liblog.a 2>/dev/null) -o $T/replay >> $T/build.log 2>&1 || { echo link failed; exit 1; }
cd "$TREE/tests/monsters" && "$T/replay" > $T/replay.out 2> $T/replay.err; echo "rc=$?" >> $T/replay.out
