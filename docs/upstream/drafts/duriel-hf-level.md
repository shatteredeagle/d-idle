# DRAFT (not posted; needs the owner's go): Duriel's own aura takes his skill level, not aip1

> status: REFUTED 2026-12-10 by decomp58c, see docs/research/decomp58c-duriel-hf-verify-2026-12-10.md: game.exe sets Duriel's Holy Freeze level to aip1 (5 / 5 / 6) in his think before the skill start, so d2d's `max(aip1, 1)` is correct. The 1 / 4 / 8 claim, the -30 / -40 / -46 slow and the reach 6 / 9 / 13 below are WRONG (kept for history). Do NOT post this draft. The private fork branch `didle/duriel-hf-level` (commit 97f17f906) must NOT be proposed upstream; the branch is left in place, owner's call to delete.

Status: local draft. Fork branch `didle/duriel-hf-level` (one commit on the shipped line `didle/line-20261209`); rebase onto upstream main before any post and rerun the proof there (the line number differs between heads).

## Title
ai: Duriel's Holy Freeze is tagged with his skill level (1 / 4 / 8), not aip1 (5 / 5 / 6)

## Body
Duriel's think starts his aura (Skill4, Holy Freeze, skill 114) through the `ThinkEffect::aura` path of `ai.cpp`, which sets `monster.aura_lvl = std::max(input.aip[0], 1)`. For Duriel `aip1` is 5 / 5 / 6 on Normal / Nightmare / Hell, a column his think never uses for the aura.

In game.exe 1.14d the skill start `FUN_005701b0` (reached from the think through `FUN_006201d0`) tags the aura's list with the unit's own skill level: `FUN_0056ff10` at `0x56ff83` calls `6442a0(unit, node, 1)` (the node's level) and stores it as stat 0x15f. Run natively on a spawned Duriel it reads 1 / 4 / 8, which is MonStats Sk4lvl 1 plus the difficulty bonus (+0 / +3 / +7), the same `monster_skill_level` rule `ai.cpp` already uses for his other skills.

Effect with the calc evaluator already equal to game.exe on 75 of 75 cases (levels 0 to 24): slow on the hero -30 / -40 / -46 percent, not -42 / -42 / -44; aura reach 6 / 9 / 13 subtiles, not 10 / 10 / 11 (reach unit inferred).

The change: use `monster_skill_level(type_info.sk_lvl[effect.id], monster.difficulty)` for the aura level.

## Proof
`tests/game/test_duriel_aura_level.cpp` spawns Duriel with `make_monster` on each difficulty, runs `monster_update` until the aura starts and checks skill 114 at level 1 / 4 / 8 (the values game.exe's own code gives under the emulator).
- Before: 3 of 3 difficulties fail (levels 5 / 5 / 6).
- After: 0 of 3. The neighbouring aura and think tests (`test_aura_pulse_radius`, `test_aura_states`, `test_aura_overlay`, `test_merc_aura`, `test_duriel_way_down`, `test_think_step3`, `test_think_schedule`, `test_think_looks`) still pass.
