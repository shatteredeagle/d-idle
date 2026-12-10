#!/bin/sh
# decomp58b: the d2d side of the Duriel Holy Freeze level differential, run on the real think (monster_update), before and after the one-line fix.
# Needs the private fork checkout (patches never live in this repo): a worktree of the shipped line with the test file
# tests/game/test_duriel_aura_level.cpp (fork branch didle/duriel-hf-level, commit 97f17f906; its parent is the shipped line didle/line-20261209).
#   d58b_run.sh before|after     (builds only the test; about 5 min cold, seconds warm; run with nice on the worker host)
# Oracle: game.exe's own FUN_005701b0 run under the emulator (tools/emu/d58_hf_run.sh from decomp58): stat 0x15f = 1 / 4 / 8.
set -e
fork=${FORK:-$HOME/d2d-lab/fork/src}; wt=${WT:-$HOME/d2d-lab/fork/wt-durielhf}; emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
case "${1:?before|after}" in
before) git -C "$wt" checkout -q didle/line-20261209 -- components/game/ai.cpp ;;   # the shipped line's ai.cpp, the test file stays
after)  git -C "$wt" checkout -q local/duriel-hf-level -- components/game/ai.cpp ;;
esac
# first build of a fresh checkout: ~/d2d-lab/fork/build-durielhf.sh configures it (offline FetchContent sources) and builds the test
[ -f "$wt/../build-durielhf/build.ninja" ] || { echo "run ~/d2d-lab/fork/build-durielhf.sh once first" >&2; exit 2; }
nice ninja -C "$wt/../build-durielhf" test_duriel_aura_level >/dev/null
out=$(nice "$wt/../build-durielhf/tests/test_duriel_aura_level" 2>&1); rc=$?
echo "$out" | grep -E '^(diff|FAIL|OK)'
exit $rc
