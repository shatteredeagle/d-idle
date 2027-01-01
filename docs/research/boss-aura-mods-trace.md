# Boss aura mods trace (bossaura, TASK-76253)

> status: current, 2026-12-31. Docs only: no game, no d2d slot, no Go change, nothing pushed or posted. Verdict: still U on the pick and the apply path, table V run (earlier trace), no PR candidate.

Tags: V read, V run (game.exe's own code run in the emulator, or memory read of the loaded image), D data, S shown by an existing upstream proof, I inferred, U unverified.

## Question
How does game.exe 1.14d set up auras on uniques, champions and bosses (Aura Enchanted, MonUMod 30), and does d2d match: aura skill, level, which monsters, when applied. Origin: the `:282 boss auras` row of the umoddeath trace, U (not re-read).

## Where it is now (d2d upstream main, read only, GET)
The block is `components/rules/monsters/uniques.hpp:277-286` (`BossAura`, `BossAuraRow kRows[7]`, `boss_aura`) and `uniques.cpp:365-373` (the body). The caller is `components/game/ai.cpp` near line 4188: `if mods contains umod::aura && kind != Boss::minion` then `boss_aura(level, name_seed, super)` sets `monster.aura` and `monster.aura_lvl`. (V read, d2d source.) The `:282` pointer is still right for the table; the apply site moved into ai.cpp.

## Q1..Q5
| Q | Question | Answer | Tag |
|---|---|---|---|
| Q1 | Which aura skills, with what level formula? | game.exe table `0x73bf68`, rows {min monster level, add, mul, div, skill}: Might 98 /6, Holy Fire 102 /6, Blessed Aim 108 /5, Holy Freeze 114 /7, Conviction 123 /8, Fanaticism 122 /8, Holy Shock 118 /8 (only from monster level 20). Level = (add + mlvl) x mul / div, min 1. d2d `kRows` has exactly these 7 rows and `clamp(.., 1, 99)` | V run (memory read of the image, decomp50 trace line 60) for the table; d2d side V read. Match on table. The upper clamp 99 is not tested in game.exe: U |
| Q2 | Which monsters get it? | Mod 30 init is `FUN_005a1650`; it skips a minion (flag 0). d2d: `kind != Boss::minion` | S (monster-mods trace names the init and its flag) for game.exe; d2d V read. The skip was not re-run here: U for the flag read |
| Q3 | How is the aura picked? | rand(rows the monster level reaches) on the name seed with the 666 high word, via `FUN_00650e30` / `FUN_0045c390`; superunique 37 takes Fanaticism (row 5). d2d: `Rng{name_seed}`, `rng(count)`, `super == 37 -> pick 5` | S (uniques.hpp comment). The emulator oracle hooked `FUN_005a1650` out (umod_stats.py: aura "structural"), so the pick was never run: U. Row count 6 below mlvl 20, 7 from 20: V read in d2d |
| Q4 | Skill level source: aura level vs unit skill level? | For Aura Enchanted: from the table formula above, not from the unit's skill level. Duriel's own Holy Freeze is a different path (think `FUN_005f67b0`, aip1 5/5/6); the refuted decomp58 claim does not apply to boss_aura | V run (decomp58c) for Duriel; Q6 of decomp58 says Aura Enchanted is a separate path, V read |
| Q5 | When is the aura state applied? | d2d: at unit creation (`monster.aura` set once, pulse in `Fight::monster_auras`); game.exe pulse logic aligned by merged upstream PRs 901, 914, 906, 1076, 1374 (boss pulse cadence, stacking, LOS) | S (merged PRs). Creation-time application in game.exe: I |

## Deviations
| D | Rule game.exe / d2d | Tag | Differential |
|---|---|---|---|
| D1 (suspected, not shown) | Pick RNG: game.exe seeds from name seed + 666 high word; d2d `Rng{name_seed}` (is the high word 666 inside `Rng`?) | U | Buildable: run `FUN_005a1650` unhooked on spawned uniques (as `tools/emu/umod_stats.py` with the hook at line 73 removed) over many name seeds x monster levels 1..110 x superunique ids; oracle = d2d `boss_aura(level, seed, super)` compiled in a scratch build; compare (skill, level) per case. Needs >=100k cases for a PR |
| D2 | Level clamp 1..99: game.exe upper bound untested | U | same harness, levels up to 110 (div 5 gives 22 at most, so the clamp cannot bind: I) |

No deviation is proven. Existing evidence (table V run, 7 rows match d2d, level formula matches) says clean on the data; only the pick and the apply gate lack a run.

## Bot findings (described, not changed)
- B1 `internal/combat/affix.go:98-100`: any aura-affixed monster is TargetDanger Elite, every difficulty. Rule: at Normal Act 1 (boss level 4 to 17) the level is 1 to 3 (Might 98 /6: level 0 to 2 clamped to 1, Blessed Aim /5: 0 to 3), and Holy Shock / Conviction are not in the pool below level 20 (V run table, D arithmetic). Overrates Normal; decomp50 already said "bot overrates in Normal" (I).
- B2 `affix.go` TargetDanger has no aura identity: Fire Enchanted, Cold, Lightning and Might share nothing here; Act 1 bosses carry Might/Holy Fire/Holy Freeze via mod 30 only when the unique rolled it. Holy Freeze at level 1 to 3 slows weakly (numbers in decomp58: level-dependent reach and slow; not recomputed here: U).
- B3 `internal/combat/target.go:66-67,219-221`: `killFirstAffixes` includes Aura for minions; minions never carry the mod (Q2), so the rule applies only to the aura bearer's own pack via the boss. Harmless. I.

## PR candidate
No PR candidate: no d2d deviation is shown, and the one open point (pick RNG, D1) has no differential run. Upstream already merged many aura PRs (901, 906, 914, 916, 1076, 1168, 1374); none touches `boss_aura` itself (search "aura", state all, read only).

## Drill recipe (lab, fork verbs, none run)
In the lab binary (docs/forkdbg.md, docs/forkcheats.md): spawn Fallen Shaman uniques and Act 1 bosses with the Aura mod forced, read `monster.aura` / `aura_lvl` per name seed over many spawns, compare with the emulator table values. Confirm a minion of an aura boss shows no aura.

## Matrix updates (proposed text)
- sorc/unique-mods matrix row `:282 boss auras`: "table V run (decomp50), d2d rows match; pick RNG and minion skip U; no PR candidate (bossaura)".

## Files read
docs/research: monster-mods-trace.md, decomp50-act1-unique-mods-trace.md, decomp58c-duriel-hf-verify-2026-12-10.md, decomp58-duriel-holy-freeze-level-2026-12-10.md, seeddist-trace.md (lines), d2d-fidelity-riskmap.md; branch agent/umoddeath trace; upstream uniques.hpp, uniques.cpp, ai.cpp; internal/combat/affix.go; tools/emu/umod_stats.py (grep).
