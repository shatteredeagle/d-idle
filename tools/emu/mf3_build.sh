#!/bin/bash
cd ${TREE:-~/d2d-lab/fork/wt-navtruth}
IN=$(find components -type d | grep -v build | sed 's/^/-I/' | tr '\n' ' ')
B=~/d2d-lab/fork/build-navtruth/components
T=${OUT:-~/.cache/act3fid/run/t}
nice -n 19 c++ -std=c++26 -O0 -include cmake/no_near_far.hpp -Wno-missing-field-initializers -Wno-error $IN -Itests -Itests/monsters -c $T/test_monster_ai.cpp -o $T/replay.o > $T/build.log 2>&1 || { echo compile failed >> $T/build.log; exit 1; }
nice -n 19 c++ $T/replay.o $B/rules/librules.a $(ls $B/tbl/libtbl.a $B/log/liblog.a 2>/dev/null) -o $T/replay >> $T/build.log 2>&1 && echo built >> $T/build.log
