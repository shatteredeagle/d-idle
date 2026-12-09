# decomp47: monster missile flight (L6) and monster hit recovery (L10), game.exe 1.14d vs d2d vs our bot (2026-12-09)

> status: current. Docs and `tools/emu/d47_*` only; no game, no Go change, no d2d slot, nothing pushed or posted. Source: `docs/research/act1-monster-fidelity-2026-12-04.md` section 5 ranks 3 and 7 (rows L6, L10). d2d read at the fork head `cbd04ef7b` (`didle/line-ci-nosndio`, read only). game.exe md5 2b3600c1... under upstream's emulator (`tools/emu/ms_run.sh`, `disasm.py`). Tags as AGENTS.md: V read (disassembly or source read), V run (game.exe's own code run under the emulator), D (MPQ tables), S (existing upstream proof / earlier trace), I inferred, U unverified.

## Verdict

1. **L6 premise is stale.** The "aimed off by up to a quarter turn" comment the fidelity doc cites at `ai.cpp:2202` belonged to the Scattered Bolts caster (FUN_005c9300), not to arrows; commit `7d484917c` removed it (V read, `git show`). Act 1 shooters fire through the same code as the player's missiles: aim at the target's subtile, no offset (Q1, Q2).
2. **L6: no deviation found in aim, start point, speed, lifetime or hit test.** game.exe's launch (FUN_005a6d50 -> FUN_0056ecb0 -> FUN_0059fa30) starts at the shooter's whole subtile and aims at the target unit's whole subtile; d2d's `ai.cpp:2268-2273` + `missile_fly` do the same (V read both). The flight itself is upstream's proven rule (S); re-run here: 400 flights, 0 mismatches (V run, Q3).
3. **L10: no deviation in the gate or the length.** The head carries `rules::get_hit` (class divisor, the three bands), `get_hit_ticks` (rate and held ticks), the mGH bit and the stun path, each proven against game.exe by earlier cards (S). Result for the bot (V run life ranges + D + S rule): at skill level 6 and up almost every Normal Act 1 monster that survives a bolt flinches (Q5 table).
4. **One head deviation found (D1, V read both sides, no differential run):** a frozen monster hit by a bolt flinches in d2d, never in game.exe (state 1 test at `0x57cb0b`). Effect on kill time is near 0 (I).
5. **No PR candidate** (D1 has no run against the head). Bot findings B1, B2.

## Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 | **Launch.** `005a7670` (attack handler) -> `005a6d50(unit, which)`: row from `0063e6b0`, level = DifficultyLevels row +0x10 + 1, then `0056ecb0(game, unit, row, ..)`: builds a 0x5c-byte launch record, flags 0x21 (start and target point given), start = unit path word +2 / +6 (the whole subtile; `006488c0`, `00648900` return `movzx word [path+2]` / `[path+6]`) plus the offsets passed (0 for monsters, `0x56ed04..0x56ed3e`), target from `0056d2c0`: the unit's current target (`00553540`) path words +2 / +6, else the skill point (`00648a00`, `00648a10`). Then `0059fa30` makes the missile. | V read |
| Q2 | **d2d side.** `ai.cpp:2268-2273`: start `unit.x, unit.y`, aim `(foe - unit)` (or the stored skill point), velocity `missile_velocity(Vel, VelLev, lvl)` x unit vector, lifetime `Range x 40` ms; `missile_fly` (`missile_flight.hpp:39`) turns it into the proven integer flight: from = floor(cells x 5) subtile, target = floor(aim_at x 5) subtile, `MissileFlight::launch(from, to, velocity, max, accel)` with game.exe's 128-row aim table (`rules::missile_aim`). So both sides aim at the subtile centre of the target at the launch frame, no lead, no spread: a hero walking across a 28 subtile/s arrow's line (about 9 subtiles/s walking) is missed on both sides by the same rule. | V read |
| Q3 | **Flight re-run.** upstream `missiles.py` (a Quill Rat shooter at a random free Blood Moor subtile, FUN_0059fa30, per-frame 16.16 position and end compared with the Python port of `rules/missiles.hpp`; rows arrow, spike1, spike5, shafire1, chargedbolt, firebolt, icebolt, andypoisonbolt, random Vel / MaxVel / Accel; half the cases with a foe of random size on the line): 400 flights, seed 4701, `ok` (ends: range 17-38, unit 3-13, wall 4-22 per row). The Python port is a copy of upstream's rule at the skmiss checkout, the C++ head is S (`tests/monsters/test_monsters.cpp` replays 18 flights), not run here. Row data (speed, range, reach): monster-missile-trace Q4, Q6. | V run (port), S (head) |
| Q4 | **Hit test on the hero.** game.exe: per frame FUN_005ae1f0 tests the subtiles the missile entered with the unit's footprint (FUN_00641cb0); a player's size is 2 (`FUN_00620510`); d2d: `missile_struck` / `missile_touches(.., size, missile size)` with `foe.size`; the hero foe is the player with size 2 (`units.hpp:573`, V read). The to-hit, avoid / evade / block and damage are monster-attack-trace and monster-missile-trace (V run, 100k cases). The one open piece is the frame the missile is made on (event frame of the attack animation): L7 cadence, not this card. | V read, S |
| Q5 | **Hit recovery of a monster (L10).** game.exe `FUN_0057cb00(unit, record, class)`: returns 1 (none) first when state 1 (frozen) is set (`0x57cb0b..0x57cb13`), when the record's total < 256 (1 point) or the hit is all poison (record +0x28 equals the total +0x4c, `0x57cb22..0x57cb2c`); else divisor by class (table `0x57cbf8`; a record with an element becomes class > 12 so 16), none under max / 16, 37.5 percent from max / 16, 75 percent from max / 8, sure from max / 4; the monster then needs MonStats2 mGH (`0x57cbda`). d2d: `rules::get_hit` + `hurt` (`ai.cpp:3498-3524`), the same bands, mGH `can_get_hit`, stun = sure. Length: game.exe `rate = speed x (50 + FHR) / 100`, `held = (frames x 256 - 1) / rate`, mode end at +held+1 ticks (hit_len.py, 110,836 cases, S); d2d `get_hit_ticks` (`combat.cpp:533`) the same. | V read, S |
| Q6 | **How often does a Sorceress bolt flinch a Normal Act 1 monster?** Table below: `tools/emu/d47_life.py` (game.exe `FUN_006538a0`, Normal, the row's own level: V run) for the life, `skills.txt` for the bolts (D, no synergy, no mastery), the rule of Q5 (S), resist from monstats (D). | V run + D + S |

### Q6 data

Life, Normal (V run): Fallen 1-4, Carver 4-9, Devilkin 4-12, Dark One 8-19, Zombie 7-12, Brute 11-19, Quill Rat 1-5 / 4-14, Corrupt Rogue 5-9 / 10-17, Corrupt Archer 13-19, Lancer 7-11, Fallen Shaman 5-9 / 12-20, Skeleton 7-11 / 17-25, Bighead 26-50 / 10-21, Skeleton Mage 15-22, Wraith 19-37, Arach 55-69, Fetish 22-38, Vampire 61-84, Vulture 32-51. Rule below: P(die) / P(flinch given any hit), first bolt, `d47_flinch.py` (4,000 samples a cell, seed 4701); damage in points: Fire Bolt level 1 / 6 / 12 = 3-6 / 10.5-13.5 / 21.5-28.5, Charged Bolt 2-4 / 4.5-6.5 / 7.5-9.5 (one bolt of the volley), Ice Bolt 3-5 / 8-12.5 / 18-25.5.

| family (life) | Fire Bolt 1 | Fire Bolt 6 | Charged 1 | Charged 6 | Ice Bolt 1 | Ice Bolt 6 |
|---|---|---|---|---|---|---|
| Fallen (1-4) | 0.92 / 0.08 | 1.00 / 0 | 0.63 / 0.37 | 1.00 / 0 | 0.87 / 0.13 | 1.00 / 0 |
| Carver (4-9) | 0.17 / 0.83 | 1.00 / 0 | 0 / 0.99 | 0.34 / 0.66 | 0.08 / 0.92 | 0.96 / 0.04 |
| Zombie (7-12) | 0 / 1.00 | 0.89 / 0.11 | 0 / 0.95 | 0 / 1.00 | 0 / 1.00 | 0.63 / 0.37 |
| Quill Rat (1-5) | 0.80 / 0.20 | 1.00 / 0 | 0.51 / 0.49 | 0.95 / 0.05 | 0.70 / 0.30 | 1.00 / 0 |
| Corrupt Rogue (5-9) | 0.07 / 0.93 | 1.00 / 0 | 0 / 0.99 | 0.20 / 0.80 | 0 / 1.00 | 0.95 / 0.05 |
| Brute (11-19) | 0 / 0.93 | 0.17 / 0.83 | 0 / 0.80 | 0 / 1.00 | 0 / 0.91 | 0.05 / 0.95 |
| Fallen Shaman (5-9) | 0 / 1.00 | 0.88 / 0.12 | 0 / 1.00 | 0.20 / 0.80 | 0 / 1.00 | 0.96 / 0.04 |
| Skeleton (7-11) | 0 / 1.00 | 0.97 / 0.03 | 0 / 0.96 | 0 / 1.00 | 0 / 1.00 | 0.74 / 0.26 |
| Bighead (26-50) | 0 / 0.53 | 0 / 0.97 | 0 / 0.00 | 0 / 0.03 | 0 / 0.48 | 0 / 0.91 |

Reading it: below skill level 6 a bolt does not kill and almost always flinches (the band is "sure from max / 4": 1.75-3 points for a 7-12 life Zombie). From level 6 most small monsters die to the bolt, so the flinch only occurs on the tougher ones (Brute, Rogue 2, Archer, Shaman 2, Skeleton 2, Mage, Wraith, Fetish) and reaches 0.9-1.0 there. Charged Bolt's weak single bolt (2-4 at level 1) is the one that leaves low-life targets (Bighead, Vampire, Arach) under the 1/16 band: they do not flinch (0.00-0.03).

GH length at FHR 0 (ticks of 40 ms, `get_hit_ticks` on AnimData `xxGHHTH`; check: Sorceress SOGHHTH (8, 256) = 16, the head's comment): Fallen 14, Fallen Shaman 10, Zombie 17, Brute 12, Quill Rat 12, Skeleton 12 (bow / hand-to-hand) or 8 (one-hand sword, SKGH1HS), Corrupt Rogue / Archer / Lancer 18 (CRGH1HS / 2HT / BOW), Bighead 31, Wraith 16, Arach 15, Fetish 20, Vampire 16, Vulture 14. So a flinch costs a monster 0.3-0.7 s (31 ticks = 1.2 s for Bighead); a Zombie closes at 1 cell per 0.5 s so one flinch is one cell of ground (I).

Effect on the Normal Act 1 kill (I): the rule and length are the same on d2d, so no shift from them; the point is for the bot, which has no flinch term (B1).

## Deviation list (d2d vs game.exe)

| id | game.exe | d2d | tag | differential |
|---|---|---|---|---|
| D1 | `FUN_0057cb00` returns 1 for a unit in state 1 (frozen) before any size test (`0x57cb0b..0x57cb13`; the proof pr-get-hit-rule-proof lists it as not ported) | `freeze()` (`ai.hpp:326`) sets `stun_until` with `frozen_until`; `hurt` (`ai.cpp:3519`) treats a stunned monster as a sure get-hit, so a frozen monster hit again sets mode GH | V read both (not run) | exists in part: `hit_rule.py` (state test hooked from the case) has the game side; the head side needs a `hurt` test with a frozen monster (test source in `tests/`, not built here). Oracle: result mode after a landed hit with state 1 set; expected game.exe 0 flinches. Effect near 0 (I): a freeze outlasts a GH and `next_act` is `frozen_until + aidel` either way |
| D2 | (none) Aim, start, speed, range, hit test | equal | V read + V run (port) | the existing `missiles.py` |
| D3 | (none) Gate, bands, length, mGH | equal | S | existing hit_rule.py, hit_len.py |

Not checked (U): the frame an attack's missile is created on (L7); the monster-mode end of GH on the client; whether a monster record's `+0x64` byte (keeps the class) ever applies (earlier proof: U, writers only in client code); flag bit 9 of the monster data that replaces the missile level by stat 12 (monster-missile-trace: which monsters, U).

## Bot findings (described, not changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/combat/` (grep "flinch", "stagger", "get-hit": only the player's hit recovery, `fighter.go:819-827`, `hard.go:146`) | the combat model has no monster flinch term: how many ticks each monster loses per bolt hit (table above) and that a bolt under skill level 6 almost always flinches are not used for kite or target choice | V read (grep) + D |
| B2 | `internal/combat/dodge.go:14` | "Nothing here is called by the fight loop yet": the missile sidestep is not wired; since arrows are aimed at the subtile of the launch frame with no lead (Q2), a step sideways of one subtile by the time the arrow lands is enough to miss it; the dodge's reaction window is the arrow's flight, 0.14-0.24 s (monster-missile-trace Q6) | V read |

## PR candidates

No PR candidate. D1 is a head deviation proven by reading the disassembly and the source only; the rule for a PR is a differential with mismatches before > 0 and 0 after; none was built (the harness needs the head's `hurt` linked in a test, outside the allowed work: docs and `tools/emu/d47_*`). D2, D3: no deviation.

## Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

- **S1 (D2):** `debug goto 2`, `debug spawn` a Quill Rat and `debug spawn` a Skeleton Archer 8 cells from the hero in the open; hold the hero still, `step` 1 at a time, `missiles`: the arrow's subtile row must be a straight 128-row line to the hero's subtile at the launch frame, 28 subtiles/s (about 1.1 subtiles per 40 ms frame); then walk the hero 1 subtile across and check the arrow passes.
- **S2 (D3):** `debug spawn` a Zombie, set its life to 12, fire a level-1 Fire Bolt from the hero ten times in fresh seeds: count GH starts (about 100 percent), then a level-6 bolt on a Brute (about 83 percent) and compare with the table.
- **S3 (D1):** cast Ice Bolt at a Zombie at skill level 12 so it freezes, then a second bolt while frozen; `monsters` shows its mode: game.exe expects no GH on the second hit (mode stays); d2d (this head) expected to show GH. Confirms D1.

## Matrix cells (proposed text)

- `act1-monster-fidelity-2026-12-04.md` row L6: "match by read and re-run: launch, aim, speed, range, hit test equal (decomp47 Q1-Q4); open: the frame the missile is created on (L7)". The aim comment at `ai.cpp:2202` is gone (7d484917c); the premise of section 7's "Easier on d2d" shooter line is withdrawn (I: factor 1.0 for aim).
- Row L10: "match by proof (S) for gate, bands, length, mGH; one head deviation, a frozen monster flinches (D1), effect near 0 (I); flinch frequency per family in decomp47 Q6".
- Fidelity doc section 5 ranks 3 and 7: closed except D1 differential.

## Files

`tools/emu/d47_life.py` (game.exe life range: `tools/emu/ms_run.sh d47_life.py`, run on the worker host at nice 19, 45 rows printed), `tools/emu/d47_flinch.py` (`python3 -I d47_flinch.py TABDIR [N]`, tables from `mpq-cat`, the animdata parse reproduces SOGHHTH 16 ticks). Missile flight run: upstream `tools/emu/missiles.py 400 4701` from a scratch copy (the checkout lacked a built `mpq-cat`).

## Missing glossary term (report)

"Get-hit band" (none / 37.5 / 75 / sure, by share of max life) is used in several traces; no GLOSSARY entry.
