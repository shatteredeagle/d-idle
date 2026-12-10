# decomp59: the stun in a monster's Smite (Duriel's 45 / 60 / 80 frames) against d2d (2026-12-10)

> status: current, 2026-12-10 (card decomp59, Sonnet; docs and `tools/emu/d59_*` only: no game, no Go change, no fork change, nothing pushed or posted). Continues decomp56 / 57 / 58 (branches `agent/decomp56`, `agent/decomp57`, `agent/decomp58`, pending merge, cited by name; the rig `mm_launch.py` is theirs and is copied from the checkout of upstream `tools/emu` on the worker host, not in this tree). Picks item D7 of [act2-monster-fidelity-d-bosses](act2-monster-fidelity-d-bosses-2026-12-05.md) (ranking row 4, the Duriel layer, left open by decomp58 section 7): the stun a hero takes from Duriel. Data: [decomp59-smite-game.txt](data/decomp59-smite-game.txt), [decomp59-smite-d2d.txt](data/decomp59-smite-d2d.txt), [decomp59-smite-compare.txt](data/decomp59-smite-compare.txt).

Tags: **V read** disassembly read; **V run** game.exe's own code run under the emulator (checkout of upstream `tools/emu` at `32caac44`, the shared act1refresh scratch build for the d2d side); **D** tables; **I** inferred; **U** unverified.

## 0. Answer

1. **Duriel's Smite stuns the hero for 45 / 60 / 80 frames on Normal / Nightmare / Hell (V run, game.exe), and d2d gives the same 45 / 60 / 80 (V run, d2d's own rules on the real tables): 51 of 51 cases equal at each monster's own Smite level** (17 MonStats rows carry Smite: Duriel, Uber Duriel, six Blunderbores, six Overseers, three Baal minions; three difficulties each). 45 / 60 / 80 frames are 1.8 / 2.4 / 3.2 seconds at 25 frames a second (I for the frame rate; d2d's own constant is 40 ms a frame, `tick.cpp:1170`).
2. **The El1 stun of the A2 swing (15 / 20 / 30 frames) is NOT added to it.** game.exe puts the skill's calc2 into the damage record's stun field first (`5cebe1`) and the El stun only fills an empty field; run natively at skill level 0 (calc2 = 0) Duriel's record carries 15 / 20 / 30, at level 1 and up it carries calc2 (V run).
3. **One real rule difference, latent**: d2d takes the larger of the two (`ai.cpp:3234`, `std::max(El stun, calc2)`), game.exe takes calc2 when it is above 0 (replace). They differ on 8 of 1,326 swept (monster, difficulty, level) cases, all at Smite levels 1 to 3 on Nightmare / Hell Duriel, a level his rows never have (his Smite is level 7 / 10 / 14). Effect on shipped data: none (V run, the "U" lines).
4. **No PR candidate**: the differential exists and found a rule difference, but "mismatches before > 0" is only reached at levels no row has, so the fix would not change a game. The rule is recorded here (D1) so a future table edit or mod does not meet it unannounced.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What is Duriel's Smite? | MonStats `Skill3 = Smite` with `Sk3lvl` 7, mode `seq_durielsmite`: the SAME Skills.txt row as the Paladin's Smite (id 97, `srvdofunc` 150, `range` h2h, calc1 `ln34`, calc2 `min(250,ln12)`, Param1 15, Param2 5). Seventeen rows carry it | `monstats.txt`, `skills.txt` of `~/mmtab` | D |
| Q2 | Which game.exe code does a monster's Smite run? | `FUN_005ce9f0` (ECX game, EDX the casting unit; stack skill id, level). Unit type 0 (a player) takes the shield branch (`0x5cea6e`, `FUN_0057b420`, decomp33 Smite); every other unit jumps to `0x5cebb6`: `FUN_005a4f50(unit, 5)` (the A2 stat overlay), calc2 at `row+0x13c` by `FUN_00646ca0(unit, off, skill, level)` stored in the record's +0x44 (`ebp-0x44`, `0x5cebe1`), the to-hit `FUN_0057ec10` (no bonus), the row's ResultFlags (`+0x12e`) and HitFlags (`+0x130`) OR-ed on a hit, hit class 0x65, then `FUN_0057dbf0` (record builder: `FUN_0057b7d0`, `FUN_0057c1e0`, apply `FUN_0057ca80`) | `5ce9f0` to `5cec45` | V read |
| Q3 | What stun length does the record carry? | calc2 at the unit's skill level when above 0 (`10 + 5 x level`, `min(250, ..)`: 15 at level 1, 45 at 7, 60 at 10, 80 at 14); with calc2 = 0 the El1 stun (stat 0x42, put there by the A2 overlay) fills it. Duriel's unit levels 7 / 10 / 14 are `FUN_006447b0` run natively (Sk3lvl 7 + 0 / 3 / 7) | `d59_smite_game.py` | V run |
| Q4 | Is the El stun added to Smite's? | No: with calc2 above 0 the record's stun is calc2 alone (e.g. level 7: 45, not 45 + 15), at every level 1 to 24 and for all 17 rows | `d59_smite_game.py` sweep | V run |
| Q5 | What does d2d do? | `monster_blow` (`combat.cpp:1526`) puts the El stun (when mode A2 and chance 100) into `taken.stun_ticks` when empty; then `ai.cpp:3234` raises it to `max(taken, calc2 at skill_level)` on a hit by Smite. Value at the unit's level = calc2 on all 51 rows | `d59_smite_d2d.cpp` | V read, V run (the numbers) |
| Q6 | Does the stun land on the hero the same way? | game.exe `FUN_0057aae0(attacker, length)` with the defender in EDI: length < 1 returns; for a player defender none of the monster tests run (type test at `57aafb`), the length is capped at 250, the end is game frame + length; state 0x15 already on: its list is moved to the new end (replace, not max); none: a list (owner the attacker) and state 0x15 go on (`57abc1..57ac19`). d2d (`tick.cpp:1170`): `stunned = now + min(len,250) * 40 ms`, replaced on each new stun. Equal by reading; not run on a player unit (the rig has no player) | `57aae0`, `tick.cpp:1170` | V read both, U (run) |
| Q7 | Does game.exe also stun a player for hits of Duriel that are not Smite? | The El1 stun on an A2 swing (15 / 20 / 30 frames) reaches the player by the same record field (record stun = El when calc2 is 0: the level-0 run). The record builder is also run for A1 swings, whose El rows have mode A1 or none, so Duriel's A1 does not stun (I from decomp56's table, not run on the A1 path here) | `5ce9f0` (level 0), decomp56 El table | V run (A2 path), I (A1) |

## 2. Method

`tools/emu/d59_smite_run.sh OUTDIR` on the worker host (13 s of emulation, then the build of the d2d side; run it with `nice`): `d59_smite_game.py` boots a game per difficulty (`mm_launch.py` rig), spawns each Smite carrier (`FUN_00555230`) and a Zombie as its target, and calls `FUN_005ce9f0(game, monster; 97, level)` for the unit's own skill level (`FUN_006447b0`) and for levels 0 to 24. Hooked (not the claim): `FUN_00553540` (target lookup), `FUN_00622c40` (reach), `FUN_0057ec10` (to-hit: always a hit), `FUN_0057c1e0` and `FUN_0057d4f0` (life and after-hit side effects). Native: the overlay, calc2, `FUN_0057dbf0` and `FUN_0057b7d0`. The record is read in a hook on `FUN_0057ca80` (the apply step), so what is compared is the record game.exe would apply. `d59_smite_d2d.cpp` (built by `d59_smite_build.sh` against the scratch build's libraries) prints d2d's El A2 stun, `monster_skill_level` and `rules::eval_calc` of Smite's calc2 for the same levels; `d59_smite_cmp.py` computes d2d's stun as `max(El, calc2)` and compares. Output: `1326 cases, 8 differ` (51 unit-level cases, 0 differ; 1,275 sweep cases, 8 differ).

## 3. Deviations D1.. (d2d against game.exe)

| D | Rule on each side | Tag | Differential |
|---|---|---|---|
| D1 | Smite's stun when the El stun is also set: game.exe `calc2` (replace; the El fills only an empty field), d2d `max(El, calc2)`. Differs only when `0 < calc2 < El`, i.e. Smite level 1 to 3 against an El of 20 / 30 (8 sweep cases, Nightmare / Hell Duriel and Uber Duriel); no shipped row reaches it (unit levels 7 / 10 / 14, every other carrier has no El stun) | V run (game), V read (d2d), V run (numbers) | YES, built here: `d59_smite_run.sh`; the sweep lines are the failing ones |
| D2 | (open from decomp57) first poison tick order; Andariel's thinks while the hero is in town | I / U | no, see decomp57 |

Fix shape if ever wanted (not a PR candidate): at `ai.cpp:3234` set the stun to calc2 when it is above 0, else keep the El value (`foe.stun_ticks = calc2 > 0 ? calc2 : taken stun`). Heads: upstream main `32caac44` only; the lab pin and the shipped line were not checked (U).

## 4. Bot findings B1.. (described, not changed)

- B1. `internal/boss/act2.go:99-125` (the Duriel script) has no stun handling: its hazards are `NoPotionLowLife(35)`, `ColdAura(7, 12, 55)` and `RaisedAdds`. A Smite lands in melee (Smite 33 percent of his swings in reach, I from his aips) and freezes the hero for 45 / 60 / 80 frames (V run); the script cannot react during it (state 0x15 is a lock, I), so a potion or an exit is impossible for 1.8 to 3.2 seconds. The `NoPotionLowLife` floor of 35 percent should be read against Duriel's 140 to 190 damage swing (A1 / A2 rows, D) landing inside that window on Hell: U, a drill, not a change here.
- B2. The bot's comment on Duriel (`act2.go:98-100`) names cold damage and slow only; the stun is not in the notes (the boss notes in `docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md` row R11 do carry it as U). Update the wording once U1 below is drilled.

## 5. Drill recipe for the fork verbs (NOT run)

Lab binary `d2d.lab-debug-skills` (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); one hidden slot, a throwaway Sorceress and a throwaway Paladin (cheated setup is allowed for a mechanic probe, never as evidence about balance).
- U1 (Q6, the stun on a hero): `debug goto` Duriel's chamber, `debug spawn duriel 1 near`, `debug hit` or let him swing until a Smite lands (his mode SQ seq_durielsmite), then read the hero's mode and `dump stats` for the stunned state (21) each frame; expect 45 frames on Normal (60 / 80 on the other difficulties) and no action accepted meanwhile on game.exe.
- U2 (D1 on the running build): none needed for shipped data; to see it, edit a copy of the tables so Duriel's Smite level is 2 (Sk3lvl 2) and compare 20 frames (game.exe) against 20 / 30 (El larger).
- U3 (the stun against a hero with a belt of potions): count potion presses accepted during the stun (expect none).

## 6. Matrix cell updates (proposed text, not applied)

- act2-monster-fidelity-d-bosses D7: "V run (decomp59): a monster's Smite record carries calc2 (45 / 60 / 80 for Duriel), El stun only fills an empty field; d2d equal on 51 of 51 unit-level cases; one latent rule difference (max against replace, D1 of decomp59) at levels no row has. The stun on a player unit is V read, not run."
- fidelity-matrix MA22: replace "stun ... read on both sides, none compared by value" with "stun: Smite stun length V run equal (decomp59); Holy Freeze level D1 of decomp58 stands; sequence frames D4 open".
- ranking row 4 (Duriel layer): D7 done (no deviation on data); D6 pulse's cold part and D4 sequence frames remain.

## 7. Dead ends and open

- Not run: `FUN_0057aae0` on a player unit (the rig makes monsters only; the player path is short and read at `57aafb`: type != 1 jumps to the cap and the list). A fake player struct as in `life_apply.py` would run it.
- Not run: what a stunned hero can do (inputs, potions, the get-hit): the player's mode change on state 0x15 is U.
- Duriel's non-Smite attacks: A1 (no El stun) and Jab are not in this card; Charge's hit has its own record (flags 9, calc1 percent more) and no stun field (I).
- The to-hit and knockback of Smite are hooked / untouched (the result flags 0xb on Normal, 0x9 on the others are an artifact of the hit stub's low bit and the HitFlags OR, not compared).

## Shared-file lines for the merger

BACKLOG: decomp59: Duriel's Smite stun (45 / 60 / 80 frames) V run equal game.exe vs d2d on 51 of 51; latent max-vs-replace rule difference; no PR candidate
INDEX: docs/research/decomp59-duriel-smite-stun-2026-12-10.md
CHANGELOG: decomp59 trace: a monster's Smite stun length, game.exe against d2d (Duriel 45 / 60 / 80 frames); docs and tools/emu/d59_* only.

Missing glossary term: none new.
