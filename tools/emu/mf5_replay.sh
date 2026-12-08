#!/bin/bash
# mf5 (card act5fid): replay the fresh game.exe cases (mf5_gen.sh) through the fork tree's rules::mon_think, counting instead of asserting.
#   mf5_replay.sh TREE BUILD GEN WORK [tie]   (tie: the Ancient's target spot is put `dist` east of it, so d2d's apart (from spots) equals the dist game.exe's Ancient thinks read; see the act5 doc, Q-ancient)  (TREE = fork worktree, BUILD = its cmake build dir with components/rules/librules.a, GEN = mf5_gen.sh OUTDIR, WORK = scratch)
# WORK/test.cpp = TREE/tests/monsters/test_monster_ai.cpp with the same five edits as mf1_replay.sh (assert off; an "extra ask" guard;
# effect loops bounded; rally pushed for FallenShaman). The other eleven mon_ais*_cases.inc are empty. Mismatches print on stderr as
# "mon_ais AI: case"; mf5_count.py counts them. Worker host, nice 19; compile about 3 min.
set -e
TREE=${1:?tree}; BUILD=${2:?build}; GEN=${3:?gen}; W=${4:?work}; [ "${5:-}" = tie ] && export TIE=1
mkdir -p "$W"; cp "$TREE/tests/monsters/test_monster_ai.cpp" "$W/test.cpp"
cd "$W"
python3 -I - <<'P'
import re
s = open("test.cpp").read()
s = s.replace("using namespace d2d::rules;\n", "using namespace d2d::rules;\n#undef assert\n#define assert(x) ((void)(x))\n", 1)
g = 'if (asked >= asks.size()) { std::fprintf(stderr, "mon_ais %s: %s\\n  extra ask\\n", std::string(AINAME).c_str(), line.c_str()); GUARD }\n'
s = s.replace("assert(asked < asks.size() && asks[asked].first == reach);",
              "assert(asked < asks.size() && asks[asked].first == reach);\n" + g.replace("AINAME", "ai_of(which)").replace("GUARD", "return false;"), 1)
s = s.replace("assert(asked < asks.size() && asks[asked].first == act.n);",
              "assert(asked < asks.size() && asks[asked].first == act.n);\n" + g.replace("AINAME", "ai_name").replace("GUARD", "break;"), 1)
s = s.replace('if (rally && ai_name == "Fallen")', 'if (rally && (ai_name == "Fallen" || ai_name == "FallenShaman"))', 1)
s = s.replace("for (std::size_t k = 0; k < effects.size(); ++k)", "for (std::size_t k = 0; k < std::min(effects.size(), want_effects.size()); ++k)")
import os
if os.environ.get("TIE"):
    k = "input.picked = read() != 0;"
    s = s.replace(k, k + '\n                        if (ai_of(which) == "Ancient") { input.target_x = input.self_x + input.dist; input.target_y = input.self_y; input.off_x = input.dist; input.off_y = 0; input.self_size = 0; input.target_size = 0; }', 1)
open("test.cpp", "w").write(s)
P
for f in mon_ais3 mon_ais4 mon_ais_act1 mon_ais_baal mon_ais mon_ais_coldworm mon_ais_imp_ride mon_ais_late mon_ais_pace mon_ais_uber mon_ais_unplaced; do : > ${f}_cases.inc; done
cp "$GEN"/mon_ais*_cases.inc "$GEN/mon_ais_names.inc" .    # any corpora in GEN (mf5_gen.sh: mon_ais5; the Act 1 pace and act1 generators: pace, act1)
cd "$TREE"
IN=$(find components -type d | sed 's/^/-I/' | tr '\n' ' ')
nice -n 19 c++ -std=c++26 -O1 -include cmake/no_near_far.hpp -Wno-missing-field-initializers -Wno-error $IN -Itests -Itests/monsters -I"$W" -c "$W/test.cpp" -o "$W/replay.o"
LIBS=$(find "$BUILD/components" -name "*.a" | tr '\n' ' ')
nice -n 19 c++ "$W/replay.o" -Wl,--start-group $LIBS -Wl,--end-group -o "$W/replay"
"$W/replay" > "$W/replay.out" 2> "$W/replay.err" || echo "replay exit $?"
echo done
