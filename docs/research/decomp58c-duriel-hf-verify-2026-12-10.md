# decomp58c: independent verification of the Duriel Holy Freeze level PR candidate (2026-12-10)

> status: current, 2026-12-10 (card decomp58c, Opus verifier, read-mostly: no game, no Go change, no fork change, nothing posted). Verifies decomp58 (branch `agent/decomp58`) and decomp58b (branch `agent/decomp58b`, draft `docs/upstream/drafts/duriel-hf-level.md`, fork `didle/duriel-hf-level` 97f17f906), both pending merge, cited by name.

Tags: **V run** game.exe's own code run under the emulator, or d2d's test run; **V read** disassembly or source read; **I** inferred.

## 0. Verdict: NOT VERIFIED. The proposed fix is wrong; d2d is already 1:1 here.

game.exe 1.14d gives Duriel's Holy Freeze level **aip1 = 5 / 5 / 6** (Normal / Nightmare / Hell), the same values d2d uses today (`ai.cpp` `monster.aura_lvl = std::max(input.aip[0], 1)`). The fork commit would move d2d to 1 / 4 / 8 and so **away from** game.exe. Do not post; drop or revert `didle/duriel-hf-level`; mark decomp58 D1 and decomp58b's "PR candidate" as refuted.

Root cause of the error: decomp58's oracle (`tools/emu/d58_hf_game.py`) calls `FUN_005701b0` (the skill start) on a freshly spawned Duriel by itself. Duriel's think `FUN_005f67b0` does not: right before that call it calls `FUN_0056deb0(unit, skill, aip1[difficulty], 1)`, which sets the skill's level to aip1 through `FUN_00647280`. The start then tags the aura with the level it finds, which is aip1, not Sk4lvl plus the difficulty bonus.

## 1. Evidence

| # | Check | Result | Tag |
|---|---|---|---|
| E1 | Disassembly of Duriel's think `FUN_005f67b0` (capstone over the emulator's loaded image) | `5f67bf: cmp word [edi+0x176],0` (aura skill present) then `call 6201d0` (aura on?); if off: `5f67e3: movzx eax, byte [ebx+0x6d]` (game difficulty), `movsx ecx, word [edi+eax*2+0x56]` (aip1 of that difficulty), `push 1; push ecx; mov ecx, esi; call 0x56deb0` with `edx = [edi+0x176]`; only then `5f6809: call 0x5701b0` | V read |
| E2 | `FUN_0056deb0` | calls `FUN_00647280(unit, skill, level=arg1, 1, file, line)`, then `FUN_00646f20(unit)` and the unit update `FUN_00575900` (a skill assign with a level) | V read |
| E3 | The think's record fields, read from the loaded MonStats table (`[[0x744304]+0xa78] + hcIdx*0x1a8`) | duriel (hcIdx 211): `+0x56` = (5, 5, 6) = MonStats aip1 / aip1(N) / aip1(H); `+0x176` = 114 (Holy Freeze, the txt Skill4). uberduriel (708): the same. andariel, izual, baalminion1: `+0x176` = -1 (the think branch never runs for them) | V run |
| E4 | game.exe's own sequence on a spawned Duriel per difficulty: `FUN_006447b0` (unit skill level) before; `FUN_0056deb0(unit, 114, aip1, 1)`; `FUN_006447b0` after; `FUN_005701b0(unit, 114, -1)`; stat 0x15f / 0x15e via `FUN_00625480` | duriel: before 1 / 4 / 8, after 5 / 5 / 6, **tag 0x15f 5 / 5 / 6**, 0x15e 114. uberduriel: identical | V run |
| E5 | d2d shipped line (`didle/line-20261209`), decomp58b's test run by hand | `level 5 / 5 / 6`, "FAIL: 3 of 3" against the test's expected 1 / 4 / 8; with the fork commit `level 1 / 4 / 8`, OK | V run |
| E6 | Other users of the path | the only `ThinkEffect::aura` emitter is `components/rules/ai/thinks/act2.hpp:19` (Duriel's think); MonStats rows with AI `Duriel`: duriel and uberduriel, both Skill4 Holy Freeze, Sk4lvl 1, aip1 5 / 5 / 6. Andariel, Izual and the Baal minions do not take this path (their auras/skills come from other code; Aura Enchanted uniques use `boss_aura`, `ai.cpp:3799`) | V read, V run (E3) |
| E7 | Rebase and upstream | upstream/main `c4a656da` still has `max(input.aip[0], 1)` (`ai.cpp:1813`), introduced by `dd5b9c597`; `git merge-tree` of 97f17f906 onto upstream/main is clean. Moot: upstream's line is the game.exe one | V run |

E3 + E4 settle it: game.exe's result is 5 / 5 / 6 and depends on aip1 (Hell gives 6, below the unit's own 8, so it is a set, not a max or an add).

## 2. Reproduce (worker host, emulator checkout of upstream `tools/emu`, as decomp58)

```
cd ~/.cache/act1refresh/up/tools/emu      # D2_MPQ_DIR and D2_PATCH_INSTALLER as in d58_hf_run.sh
# d58c_seq.py (scratch, inline here): per difficulty
#   u = G(diff).unit(hcIdx['duriel'], 0)
#   e.call(0x6447B0, ecx=u, edx=114)                 -> 1 / 4 / 8
#   e.call(0x56DEB0, aip1[diff], 1, ecx=u, edx=114)  # what FUN_005f67b0 does first
#   e.call(0x6447B0, ecx=u, edx=114)                 -> 5 / 5 / 6
#   e.call(0x5701B0, 114, 0xFFFFFFFF, ecx=u, edx=0)
#   e.call(0x625480, u, 0x15F, 0)                    -> 5 / 5 / 6
# disassembly: capstone over Emu().mu at 0x5f67b0 (220 bytes) and 0x56deb0 (80 bytes)
```

## 3. Other findings

| Sev | Finding | Recommendation |
|---|---|---|
| blocker | decomp58 Q3 / D1 and decomp58b sections 0-1 claim 1 / 4 / 8; the oracle skipped the think's preceding `FUN_0056deb0` call (E1, E4) | add a `> status: refuted by decomp58c` banner to both docs and the draft; delete or retire fork branch `didle/duriel-hf-level` (owner's call, private remote) |
| high | Process: the "game side" was a sub-call run in isolation, not the function the claim is about (the think). An oracle for "what level does the think give" must run the think's own sequence from its entry, or at least every call before the one read | add to the PR proof standard: the oracle starts at the function whose behaviour the PR changes, not at a callee |
| medium | `tools/emu/d58b_run.sh` uses `set -e` before `out=$(...); rc=$?`: a failing test exits the script with no output, so "before" prints nothing and still returns 1 (V run) | `out=$(...) || rc=$?` with `rc=0` first; only if the tool is kept |
| medium | `d58b_run.sh before` checks out another `ai.cpp` into the fork worktree's index and working tree; an interrupted run leaves the fork worktree dirty | restore with a trap; left clean after this run (V run) |
| low | decomp58's numbers from the calc evaluator (75 of 75 equal) stand; they show d2d's slow and reach for level 5 / 5 / 6 (-42 / -42 / -44 percent, 10 / 10 / 11) are game.exe's values too | update the bot note B1 of decomp58 with these, not the 1 / 4 / 8 ones |
| low | `std::max(aip1, 1)`: game.exe passes aip1 unclamped; differs only if aip1 were 0, which no row with this AI has (E6) | none |

## 4. What a maintainer would reject (had it been posted)

The change contradicts game.exe's own think (E1): any reviewer reading `FUN_005f67b0` sees aip1 passed as the level one instruction before the start. The test hard-codes 1 / 4 / 8 with no link to game.exe in the repo. It would also have touched uberduriel (same AI) without saying so.

## 5. Matrix cell (proposed text)

act2-monster-fidelity-d-bosses D6, fidelity-matrix Duriel row: "Holy Freeze level aip1 5 / 5 / 6 in game.exe (think `FUN_005f67b0` sets it via `FUN_0056deb0` before `FUN_005701b0`; V run decomp58c); d2d equal; decomp58 D1 refuted."
