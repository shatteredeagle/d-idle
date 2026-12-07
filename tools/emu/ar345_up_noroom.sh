#!/bin/bash
# act345refresh: mf5_up.sh WITHOUT the room_spot sed (the upstream Baal oracles as shipped; run with the same arguments as mf5_up.sh)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
TREE=${1:?tree}; B=${2:?build}; OUT=${3:?out}; mkdir -p "$OUT"
export GAME_EXE=$GAMEEXE STORM_SRC=$HOME/d2d-lab/src/build/_deps/stormlib-src/src
export PYTHONPATH="$TREE/tools/emu:$EMU"
cd "$TREE"
INC=$(find components -type d | sed 's/^/-I/' | tr '\n' ' ')
mkdir -p "$OUT/inc/rules"; ln -sfn "$TREE/components/rules/ai/thinks" "$OUT/inc/rules/thinks"   # the oracle scripts' include rules/thinks/... predates the by-subject move (2026-11-23)
ln -sfn "$TREE/components/rules/monsters/monsters.hpp" "$OUT/inc/rules/monsters.hpp"
INC="$INC -I$OUT/inc"
cpp() {   # name script [extra compile flags]
    local n=$1 s=$2; mkdir -p "$OUT/$n"
    nice -n 19 "$PY" "tools/emu/$s.py" --cpp 2> "$OUT/$n/gen.err" > "$OUT/$n/cases.cpp" || { echo "$n: --cpp failed"; return; }
    # the sed: Baal's teleport asks input.room_spot (commit 598158cbd, 2026-11-20); the oracles predate it, so d2d idled where game.exe teleported (act5 doc D2)
    nice -n 19 c++ -std=c++26 -O1 -include cmake/no_near_far.hpp -Wno-error $INC -I"$STORM_SRC" "$OUT/$n/cases.cpp" -Wl,--start-group $(find "$B/components" -name '*.a' | tr '\n' ' ') -Wl,--end-group -o "$OUT/$n/cases" > "$OUT/$n/cc.log" 2>&1 || { echo "$n: compile failed"; return; }
    "$OUT/$n/cases" > "$OUT/$n/cases.txt" 2> "$OUT/$n/run.err"
    nice -n 19 "$PY" "tools/emu/$s.py" --cases "$OUT/$n/cases.txt" --exe "$GAME_EXE" > "$OUT/$n/cmp.txt" 2>&1
    echo "$n: rc=$? $(tail -1 "$OUT/$n/cmp.txt" | cut -c1-160)"
}
for s in ${4:-ai_korlic_no_skill ai_madawc_no_skill ai_baal_clone_count ai_baal_melee_choice ai_baal_blocked_choice ai_baal_clear_choice ai_baal_hand_predicate ai_baal_portal_probe ai_baal_score_probe ai_imp_teleport_point ai_imp_ride_init}; do cpp "$s" "$s"; done
[ -n "${4:-}" ] && exit 0
for s in ai_baal_choice_dispatch; do
    nice -n 19 "$PY" "tools/emu/$s.py" --cases "$OUT/ai_baal_blocked_choice/cases.txt" --exe "$GAME_EXE" > "$OUT/$s.txt" 2>&1; echo "$s: rc=$? $(tail -1 "$OUT/$s.txt" | cut -c1-160)"
done
for s in ai_catapult ai_spawner_lay ai_minion_detach ai_minion_remove ai_minion_retreat; do
    nice -n 19 "$PY" "tools/emu/$s.py" --exe "$GAME_EXE" > "$OUT/$s.txt" 2>&1; echo "$s: rc=$? $(tail -1 "$OUT/$s.txt" | cut -c1-160)"
done
