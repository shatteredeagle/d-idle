#!/bin/bash
# monfid1: replay fresh game.exe Act 1 think cases against a d2d tree (the fork head), counting instead of asserting.
#   mf1_replay.sh TREE WORK   (TREE = fork worktree, WORK = scratch dir; worker host, nice 19; ~3 min compile, <1 s run)
# 1. fresh cases: mon_ais_act1.py all 3000 SEED --dump WORK/act1/mon_ais_act1_cases.inc ; MAI2_CMD=none1 mon_ais_pace.py all 3000 SEED --dump WORK/pace
#    (both from TREE/tools/emu, PYTHONPATH TREE/tools/emu:emulator upstream tools/emu; the pace corpus carries the label normalisation)
# 2. WORK/t = copy of TREE/tests/monsters/test_monster_ai.cpp with: `#undef assert / #define assert(x) ((void)(x))` after
#    `using namespace`; an "extra ask" guard before both `asks[asked++]`; the effect loops bounded by min(effects, want_effects);
#    rally pushed for FallenShaman too; the other ten mon_ais*_cases.inc empty; mon_ais_names.inc = the generated names file.
# 3. compile with the component include dirs, link librules.a (and a freshly compiled components/rules/ai/thinks.cpp first when
#    the tree differs from the built library), run, then tools/emu/mf1_count.py. Mismatches print as "mon_ais AI: case" on stderr.
echo "see header; steps were run by hand 2026-12-04 (docs/research/act1-monster-fidelity-2026-12-04.md section 14)"
