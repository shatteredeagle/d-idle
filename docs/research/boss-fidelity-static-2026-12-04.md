# Boss fidelity, static items S1 to S5: Andariel in game.exe 1.14d against d2d (card fidstatic, 2026-12-04)

> status: research, current. Executes section 5(a) of [boss-fidelity-2026-12-04.md](boss-fidelity-2026-12-04.md) (owner approved the static items S1 to S5). Docs and `tools/emu/fids_*` only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. The "d2d" side is the fork checkout `didle/line-ci-nosndio` (tip cbd04ef7b, CI commits on top of the fork head of 2026-12-02), read in `components/game/ai.cpp`, `components/game/fight/{tick,setup,strike}.cpp`, `components/rules/monsters/monsters.{hpp,cpp}`, `components/rules/combat/combat.cpp`, `components/game/missile_flight.hpp`; its line numbers differ from the older riskmap, which cites a tree before the fork split `fight.hpp` and `ai.cpp`.

Tags: **V read** = read in the game.exe disassembly (`disasm.py`, address given) or in the fork source (file named); **V run** = game.exe's own code run under the emulator by THIS card; **S** = a proof of another card or of the fork (named, counts as cited there, not re-run here); **D** = 1.14d MPQ table read here (`mpq-table.sh`, `d9_animdata.sh`); **I** inferred; **U** unverified. **No emulator job ran in this card**: the owner's rule allows them on the worker host only 23:00 to 07:00 EST, this run happened in the evening and the host was at load 36 (checked with `uptime`). So this card has NO new V run; every number below is V read, D, or S, and the differentials that would turn V read into V run are written, not run (section 6). Per the variable-control rule nothing here is a claim a PR could rest on.

## 0. Answer

1. **Nothing found that makes d2d's Andariel act at a different cadence, hurt the hero through a different poison rule, or fly her missiles differently from game.exe.** Five items read function by function; zero proven deviations (section 2), three unknowns with a stated effect bound.
2. **Her action cycle (D plus V read, Normal):** melee or bolt = A1: the bolt leaves or the blow lands on tick +9 of the mode, the mode ends +16, the next think +31 ticks (1.24 s); spray = 18 sequence rows, nine missiles on ticks +4 to +12, ends +18, next think +33 (1.32 s); Nightmare +27 / +29, Hell +25 / +27 (aidel 15 / 11 / 9). d2d computes the same numbers from the same tables (V read both sides, section 1 Q1).
3. **Poison on the hero:** one poison at a time, the stronger (or equal) rate replaces, a weaker one is ignored (not added, not extended); potions and poison are summed in stat 0x4a, applied once a frame; the player's life never goes below one point. d2d does the same (V read both). The earlier monster-target deviations D1 to D3 (2,629 of 19,997 sequences, fid-poison-stun) do NOT apply to a player defender: d2d keeps the hero's poison as an integer rate in 256ths a frame, the game's own unit.
4. **Numbers for the retreat plan (D plus V read, zero poison resistance):** bolt 32 to 64 (256ths a frame) x 800 frames = 3.1 to 6.3 life/s for 32 s (100 to 200 in all); spray the same rate x 400 frames = 16 s (50 to 100); her MELEE poison El1 33 x 10 = 330 a frame x 60 frames = 32 life/s for 2.4 s (77 in all). Because the stronger replaces, a melee hit cuts a running bolt poison down to 60 ticks, and a bolt that lands during a melee poison is ignored.
5. **She does not regenerate in either engine.** MonStats DamageRegen of andariel, duriel, mephisto, diablo, baal is 0 (D); game.exe sets stat 0x4a from it at spawn (V read, upstream `pet_regen.py` runs the same function) and its regen event removes itself at a total of 0. So a retreat to town does not heal HER; the hero's town heal is free (V read, D).
6. **Gaps:** G1 closed for the rule (static), not as a V run; G2 closed for the rules, numbers not run; G3 half closed (rules proven by S, spray aim tables equal byte for byte, hit share not measured); G4 closed for regeneration, open for "does she keep thinking while the hero is in town" (small, bounded). Section 5.

## 1. Questions

### S1: Andariel think to mode setters to frames

| # | Question | Answer | Addresses | Tag |
|---|---|---|---|---|
| Q1 | What does the think do and in what order | In melee: Skill1 present and `roll < aip1` -> Skill1 (spray) else A1. Away: `roll < aip2` stand 5; else `roll < aip3`: Skill1 present and `roll < aip4` spray, else Skill2 (bolt); anything left over: pace (0, 0), walk 7. aip1..4 (D, Normal): 30 / 10 / 30 / 50 (NM 35 / 8 / 32 / 55, Hell 35 / 6 / 34 / 60) | `5f5830`: branches `5f5851`, `5f58e0`, roll compares at `5f5898`, `5f591c`, `5f5969`, `5f598a`; skill start `5dead0`, melee `5ddf90`, stand `5de080`, walk `5dec80` | V read; equal to `andariel_think` (monsters.cpp:568) on 3,830 / 3,830 cases (S, monsterai2-trace Q1) |
| Q2 | Which unit modes | Skill1 = AndrialSpray, `Sk1mode seq_andarielspray`, anim SQ: unit mode **SQ (14)**, the sequence's rows play the SC animation (D: MonSeq 18 rows, SC, event 2 on rows 4..12). Skill2 = AndyPoisonBolt, `Sk2mode A1`, unit mode A1. Melee = A1 | `5dead0` -> `5a7c20` -> mode table `0x6e2260 + 16 x mode`: A1/A2/SC/S1..S4 start `5a75c0`, action `5a7670`, end `5a8030`; SQ start `5a7870`, rows `5a8670`, end `5a8030` | V read (table dumped with `fids_rd.py`); D |
| Q3 | When do the action and the end come | `5a7c20` calls the mode's start, then `5a4350/60` (animation) and `553990/5539b0`. FUN_005539b0 walks the animation at the unit rate (+0x4c) from frame 0 and files each flagged frame's event on tick F + frame index, then the end on tick F + frames (rate 256 per tick: 15 loop steps, one added step, end at F + 16 for 16 frames). With a sequence (+0x30 set) it reads the rows through `6634c0` and the sequence's rate (+0x3c) and length (+0x34) | `5539b0`: loop `553a30`..`553ac6`, end `553ad4`..`553ae2` | V read |
| Q4 | Numbers for her five modes (rate 256 = one frame a tick; stat 0x43 base 75 only moves WL) | ANA1HTH 16 frames, action frame 9 -> action +9, end +16; ANSCHTH 18 frames, events 4..12 -> +4..+12, end +18; GH 6 frames, WL 12, NU 16 frames at speed 160. Tool `fids_cycle.py` prints the table | AnimData (D, `fids_anim.py`), MonSeq (D) | D, V read |
| Q5 | What follows the end | `5a8030` sends a non-moving mode to NU through `5a7c20`; `5a73e0` then files the next think at game frame + MonStats aidel (0 -> 15) unless an earlier-filed think is still pending later. No recovery state, no extra delay | `5a8030`, `5a73e0` (aidel oracle: 55,268 cases, 0 differ, S mon-wake-trace) | V read, S |
| Q6 | The cycle | A1 or bolt: 16 + aidel = **31** ticks (Normal), 27 (NM), 25 (Hell). Spray: 18 + aidel = **33 / 29 / 27**. Probabilities away from melee (Normal): stand 10 percent, spray 13, bolt 13, walk 63 (rounded down); in melee 30 spray, 70 A1 | `fids_cycle.py` | D, V read |
| Q7 | Does d2d have the same schedule | Yes by construction: `set_mode` files `mode_until = now + length x 100 / (100 + anim_rate_pct)` (ai.cpp:346-348), the strike on `frame_tick(action, 0, rate)` = 9 (combat.cpp:257, `swing_start.py`, S), `mode_ends()` files the next think at `now + aidel x 40`, kept if an older one is pending (ai.cpp:1978-1985). The spray: SC frames 4..12 fire `andariel_missile` (ai.cpp:2204-2217), `mode_until = now + rows x 40` (ai.cpp:1801-1806) = +18 | ai.cpp, combat.cpp | V read |

Effect bound: an off-by-one tick on a 31-tick cycle is 3.2 percent of her actions per second; a missing aidel (15 of 31) would be 48 percent; neither exists (Q5, Q7). The riskmap's worry "attack frames as ticks / attackrate as IAS" (fight.hpp:787, :515) is about the PLAYER's swing (`0062a710`, section S2), not hers.

### S2: attack-frame readers

| # | Question | Answer | Tag |
|---|---|---|---|
| Q8 | What is `0062a710` | The class's weapon attack length in frames for a PLAYER (fork comments: item_text.cpp:558, skills.cpp:961 "under 12 -> 4, 15 -> 6 ..."). A monster's A1 / SC length does not come from it: it is the AnimData record's frame count at the unit rate (`5539b0`, Q3) | V read (call chain `5dead0` -> `5a7c20`; no `62a710` call in it) |
| Q9 | The two riskmap comments | They are stale in the fork: the player side is `rules::attack_ticks` / `attack_action_tick` / `frame_tick` (combat.cpp:253-267), V run by upstream's `swing_start.py` (fork docs `verification-swing-start`), IAS and attack rate separated (`player_attack_rate.py`, S). No `monster_attack_frames` exists any more (grep, V); that the riskmap's two lines are these player-side comments is I | S, V read, I |
| Q10 | How does game.exe pick a monster's rate (stat +0x4c) | `623f50`: moving modes at stat 0x43 + FRW from MonStats +0x36 / +0x38; attack modes (A1, A2, and S1..S4 / SQ when the current skill has UseAttackRate) at IAS + stat 68 clamped 15..175; SC at min(100 + FCR, 175); GH at 50 + FHR; any other (SQ without UseAttackRate: the spray, AndrialSpray has none, D) at stat 69 clamped. For her with no mods every one of these is 100 percent = 256 | S (fork `re/combat.md` "Rates", `mode_rates.py`), D (Skills 164, 201 have no UseAttackRate) |
| Q11 | `005de190` pace | Stores a pace only when it is not 0; her think calls it with (0, 0), so she gets no pace: she walks (WL) at MonStats Velocity 8 x base 75 percent = 6, not at Run 8 (`5f59ec`..`5f5a09`; base 75: `573f16`, monsterai2-trace Q6) | V read, S |
| Q12 | The five Andariel modes against the oracle | NOT RUN. `fids_modes_gen.py` writes 567 cases (class 156, modes NU, WL, GH, A1 melee, A1 bolt, SC, SQ; stat 0x43 / 68 / 69 / FHR / IAS sweeps); run them through the fork's `mode_rates.py game` and `test_mode_rates --mode-rates` (section 6, R1) | U until run |

### S3: poison on a player defender

| # | Question | Game.exe | d2d | Tag |
|---|---|---|---|---|
| Q13 | How a monster blow starts poison | `57c6c0` subtracts the damage (life under one point -> 0), then stun `57aae0`, chill `57af80`, freeze `57b230`, then **poison `57ac50(defender, rate = record+0x28, len = record+0x2c)`** at `57c8c5` | `monster_blow` builds `Taken.poison` (rate a frame in 256ths, resisted) and `poison_ticks`; `tick.cpp:985-989` makes the Regen | V read both |
| Q14 | Rate and length of her melee poison | El1 row to stats by `5a5388`..`5a53b3`: stat 0x39 = min x 10, 0x3a = max x 10, 0x3b = dur x 2 (lea x5, add x2; lea x2); `57b7d0` reads 0x39 / 0x3a / 0x3b into the record (`57bb62`..`57bbd1`). El1 33 / 33 / 30 (D, Normal) = 330 a frame, 60 frames | `combat.cpp:1231` `pair_scaled(roll x 10)`, `dur x 2` | V read both; closes the open "unit conversion" of boss1-trace Q6 and E8 |
| Q15 | Replacement | `57ac50`: rate or length <= 0 returns; no old poison -> state 2, new stat list with stat 0x4a = -rate, state end event 0xc at frame + len; an old one: `neg(old stat 0x4a) > rate` keeps the old (returns), else removes the old list and files the new (equal rate replaces) | `tick.cpp:985-989`: `poison.life <= old->life` (both negative: new rate >= old replaces); one `Regen` flagged poison | V read both: equal rule. The rate is an integer in 256ths on both sides, so the tie and near-rate cases of fid-poison-stun D1 and D2 (which come from the player-to-monster `Blow.poison` whole-point total) cannot occur here |
| Q16 | A monster target also files its type-3 event again here | `57ac50` does that only for unit type 1 (`57ac82`..`57aca8`): a PLAYER has no such step; its regen event runs every frame anyway | n/a (the hero's regen is a standing per-frame accumulator, `setup.cpp:397`) | V read |
| Q17 | The tick | Player: event type 3 = `580810` (table `0x6e1810`, index 3): re-files itself at frame + 1 EVERY frame, then `580610`: life = life + total stat 0x4a (all lists summed, `625480`), over the max -> max, **under `0x100` -> `0x100`** (poison cannot kill a player), then `580500` / `5806f0` (stamina and mana) | `apply_regen` (setup.cpp:397-448): sum of all Regen entries x elapsed, floor 256 only for a negative gain | V read both |
| Q18 | Poison and potions | Both are stat lists of the unit; `625480` returns the sum, so a healing potion's regen and a poison add in one number per frame (potions: `5be3f0` "amount joins the left over", fid-potions 40,000 cases 0 mismatch, S) | `regen` is a vector of rate entries summed in `apply_regen`; poison one flagged entry | V read; S for the potion arithmetic |
| Q19 | First tick | Poison start happens inside the monster's action-frame event on frame F; the player's regen event of frame F has or has not run yet (bucket order not read), so the first tick is on F or F + 1 | `fight.world` (monster blows, pushes the Regen) runs before `apply_regen(now, last)` in `world/tick.cpp:918-940`, so the tick of F already counts one frame of the new poison | I (order) |
| Q20 | A poison runs in town | State 2 and its end event are global; the hero's regen event has no town test (`580610`) | `apply_regen` is called for each player whatever the level (`world/tick.cpp:940`) | V read both |

Effect bound: the only unknown (Q19) is at most one frame of the new rate once per replaced poison: 0.13 to 0.25 life for a bolt, 1.3 for the melee poison. Because a replacing poison continues the tick without a gap, nothing accumulates.

### S4: missile move and collide

| # | Question | Answer | Tag |
|---|---|---|---|
| Q21 | What are her two missiles | `andarielspray` (32) and `andypoisonbolt` (203): srvdofunc 1 (plain), CollideType 3, CollideKill 1, LastCollide 1, Size 1, CanSlow, no Accel, no VelLev (D). Spray Vel 15 Range 40, bolt Vel 20 Range 50 | D |
| Q22 | Speed and reach | `59fa30` (flag `0x20` for the spray, `0x21` for the bolt through `56ecb0`): velocity ((Vel + VelLev x lvl / 8) << 8) x 75 / 100 subtiles per 4096 per frame, lifetime Range + LevRange x lvl. Reach: spray 40 x 15 x 0.0469 = **28 subtiles (5.6 cells)**, bolt 50 x 20 x 0.0469 = **47 subtiles (9.4 cells)**; her target search radius is 35 subtiles (default aidist, S mon-wake-trace), so the spray falls short of a hero standing 29 to 35 subtiles away and the bolt does not (I: whether she casts at that range follows from the think, which has no range test) | `59fa30`, `56ecb0`; covmissiles-trace (13,680 table cases game vs table 0 differ, d2d 6,040 compared 0 differ, S); covmissiles2 Q7 / Q8 (S) |
| Q23 | Move, wall stop, hit-test radius | Upstream's `tools/emu/missiles.py` runs game.exe's own `59fa30` and srvdofunc 1 frame by frame against `missile_fly` and `missiles_update` ("thousands of flights: ... andypoisonbolt ..., walls, rooms and foes of size 1..3", fork `re/missiles.md` head): a wall or blocked path ends it (`FUN_00648eb0`), a unit in an entered subtile is tested by `FUN_00641cb0` with the missile size (1: one subtile) and CollideKill ends it. d2d: `missile_fly` stops on collision bit 0x04 or off its rooms, `missiles_update` tests foes' footprints per entered subtile | S (the flights named include the bolt; the spray is the same do-func and flags, not named in the list) |
| Q24 | The spray's fan | `5cb580` (AndrialSpray's do 88, per sequence event): target = her subtile + ring point of her 8-way facing (`0x6e3188`, 8 bytes) + sweep offset by the row (`0x6e3140`, 8 x 9 bytes, 99 = none); the row index is the sequence frame minus 4, clamped 0..8; launched with flag `0x20` through `59fa30`. **Both tables equal d2d's `kRing` and `kSweep` (monsters.hpp:940-944) byte for byte** (dumped with `fids_rd.py`) and the aim rule is `andariel_spray_aim` (monsters.cpp:579). The riskmap's "aimed off by up to a quarter turn" (older ai.cpp) is gone | V read (tables compared byte for byte) |
| Q25 | The poison bolt | `56ecb0`: record flags `0x21`, start = her subtile + offsets (zero here), target = her target's position through `56d2c0`; d2d `andariel_missile(..., "andypoisonbolt", dx, dy)` on the action frame (ai.cpp:2489) | V read both |
| Q26 | Pierce (her spray has Pierce 1) | In game.exe a missile pierces by the OWNER's pierce stats (`59f940`); a monster owner has none. d2d `seed_pierce` returns for rows without owner stats (missiles.cpp:495-499) | I (d2d V read; game side `59f940` not read here) |
| Q27 | Damage record | Equal after #164 and the covmissiles2 fixes: poison per frame x ELen, physical brackets `(lvl - 1) x MinLevDam` (zero at Normal level 1) (S, covmissiles2 D1, D2) | S |

### S5: regeneration and the room rule

| # | Question | Answer | Tag |
|---|---|---|---|
| Q28 | Does she regenerate | Stat 0x4a is set at spawn by `573cb0` from DamageRegen (`monster_regen`, monsters.cpp:246; `pet_regen.py` runs the function, S). DamageRegen of andariel = 0 (D, `monstats` column 147), also duriel, mephisto, diablo, baalcrab. The regen event for monsters is `5a6920` (monster table `0x6e2490`, index 3): total 0 -> the event removes itself (`5a6985`); `57c6c0` files it after a hurt only when stat 0x4a is nonzero (`57c8fd`..`57c92f`). d2d: `stats.regen` 0, `monster_dots` skips (strike.cpp:1030-1034) | V read (`5a6920`, `57c6c0`, d2d), S (`573cb0`, monster-stats-trace Q9 and `pet_regen.py`), D |
| Q29 | Does a negative regen (poison on a monster) stop in a town or without a room | `5a6920`: a negative rate on a life under `0x100` does nothing when the unit has no room (`620bb0`) or its room is a town's (`61ab00`) (`5a69b0`..`5a69c6`); ported as `regen_event` (monsters.cpp:268, `pet_poison_town.py`, S). Not Andariel's case | V read, S |
| Q30 | Does anything gate the event dispatcher on a room being active | The monster event dispatcher `5a7f80` tests only the frozen state (state 1) for types 0 to 2, 6, 7, 9 to 11, 13 and 14 and then calls the table entry (`5a7fa8`..`5a7fd6`); types 3, 4, 5, 8 and 12 (regen, state end ...) call it directly (jump table `0x5a7fe0`, byte map `0x5a7fe8`, dumped). The bucket runner `541ac0` / `542b40` walks the game's event list by frame with no room test. The room refcount lives in the room record (+0x2c, `61b190`..`61b1c0` builds the near list `66c370` when it goes from 0 up); no caller of the event-remove functions sits in the room code (`61xxxx`..`66xxxx`) | V read, partial (the callers of `540e60` were listed, not each one read) |
| Q31 | So in game.exe, while the hero is in town | Her events keep firing (think: no target found -> stand 25, or one 5-subtile wander when her last mode was GH, `5de890`; regen nothing). In d2d the level's monsters are kept as they were: `Fight::enter` returns for a town and `world()` runs only pets while `!in_moor` (tick.cpp:770-781, :1244-1252), so she does nothing at all | V read d2d; game.exe I (dispatcher read, the unit-list side of "rooms in play" not) |
| Q32 | Why it matters | Her LIFE is unaffected either way (Q28). Her POSITION on the hero's return could differ by at most one wander of 5 subtiles; her think timer could differ by up to one aidel. Nothing of that moves her damage rate | I |

## 2. Deviations d2d against game.exe

| id | rule on both sides | tag | differential |
|---|---|---|---|
| D1 | The spray's unit mode: game SQ (14) with the sequence rows playing SC (`5a7870`, `5a8670`); d2d plays mode "SC" with the sequence's first row's mode (ai.cpp:1795-1806, `anim_rate_pct(.., "SQ")` for the rate). Equal in schedule (Q7). Open: whether a rule keys on the mode name: get-hit gate (`57cee0` / `57cb00`, mGH, CanInterrupt), the `uninterruptable` test, the displayed pose | U | possible: fork `unitmode_caninterrupt.py` style, run `57cee0` on a monster record in mode 14 vs 7; or `debug hit` on her mid-spray in the lab (R3) |
| D2 | First tick of a new poison on the hero: game on frame F or F + 1 (event order), d2d on F (Q19) | I | possible: needs the bucket order of `541ac0` (read it, then a one-event harness); effect at most one frame of the rate |
| D3 | Her thinks while the hero is in town: game.exe I (events global), d2d none (Q31) | I | game side only on the Wine path (a frame-counter log of her mode); effect bounded in Q32 |
| D4 | Pierce on monster-owned rows (Q26) | I | `59f940` run on a monster owner: emulator, a few cases |
| D5 | Poison replacement on a MONSTER defender (D1 to D3 of fid-poison-stun: 2,629 of 19,997) | V run (S, not this card) | yes, `vcs_run.sh`; **not Andariel's case** (hero is the defender) |

No row is "differs" with a measured effect on Andariel. D1 to D4 are "unknown" with bounds.

## 3. Bot findings (described, not changed)

- B1. `internal/boss/encounters.json:48` (Sorceress row note) says "she runs at 8, faster than the walk". Her think sets no pace (Q11); she walks at Velocity 8 x 0.75 = 6 (V read). Whether 6 is above the hero's walk is not decided here (U); the claim "she runs" is not what game.exe does. The note's own tag is EXP / U.
- B2. `internal/boss/act1.go:174` `PreAntidoteBelow: 75`, `MinPotions: 3` and the hazard list (`PoisonStatus()`): they rest on no poison number (boss1-trace B7, boss-fidelity B2). Now available (Normal, zero resist; Q14, section 0 item 4): bolt 3.1 to 6.3 life/s for 32 s, spray the same rate for 16 s, melee poison 32 life/s for 2.4 s. Replacement, not stacking: a potion plan for "N bolts" over-counts; the worst running poison is the melee one.
- B3. `internal/boss/encounters.json:9, 30, 50` (`retreat: portal`, 45 / 45 / 40): the plan assumes the boss neither heals nor changes while the hero heals in town. Q28 supports it (no regeneration in either engine); the town-time behaviour of her thinks is I (Q31).
- B4. `internal/boss/encounter.go:53` (SliceMs rationale "one Andariel hit is 17 to 28 percent"): unchanged by this card; the per-hit physical is in boss1-trace.
- B5. A gate cell derived from an Andariel fight in d2d, for example the Paladin 15 / 14 rows, can quote the cycle of section 0 item 2 as "equal to game.exe by rule (V read), not by run".

## 4. PR candidate

**No PR candidate.** No d2d deviation is proven; the existing differential (`vcs_run.sh`) is for a monster defender and was not run. No fork branch was made.

## 5. Gaps G1 to G4 (boss-fidelity-2026-12-04 section 3)

| gap | verdict | what remains |
|---|---|---|
| G1 cast and attack cadence | **CLOSED as a static rule**: think, mode, action, end and next think read in game.exe (`5f5830`, `5dead0`, `5a7c20`, `5539b0`, `5a8030`, `5a73e0`) and equal to the fork; stale riskmap comments identified. NOT closed as a V run on Andariel's five modes | R1 (cases written), then dynamic part 1 for the whole cycle on a loaded Wine instance |
| G2 poison on the hero | **CLOSED for the rules** (replacement, sum with potions, floor, first-tick bound, conversion x10 / x2 resolved); numbers D | no numeric differential with a player unit was run (R2 design), D2 first-tick order |
| G3 missile flight and obstacles | **HALF CLOSED**: speed, reach, range, size 1, wall stop proven upstream (S); spray aim tables equal (V read) | hit share on a hero at a door is dynamic (part 4); Pierce D4; the spray in the upstream flight list is by "same do-func" only |
| G4 retreat and return | **CLOSED for regeneration** (she has none, V read plus D); **OPEN for her activity while the hero is in town** (I, bounded Q32) | R4 on game.exe needs the Wine instance (a log of her mode over 60 s with the hero in town); d2d side by the lab verbs (R3) |

## 6. Recipes (written, not run)

R1, frame oracle (emulator, 23:00 to 07:00 EST only, worker host, `nice 19`): `python3 tools/emu/fids_modes_gen.py > andy.cases`; in the fork checkout `cd tools/emu && uv run python mode_rates.py game < andy.cases > andy.game`; `build/tests/test_mode_rates --mode-rates < andy.cases | grep ' | ' > andy.d2d` (needs the fork's `tests` build); `uv run python mode_rates.py compare andy.game andy.d2d`. Expected: 567 cases, 0 differ. A difference names a mode and a stat.

R2, player-defender poison differential (design for the emulator slot of S3): game side = `580810` -> `580610` natively with hooks for `625480` (stat 0x4a total, stat 6), `625d10` (max life), `627260` (store), `5417d0` (record the refile), plus `57ac50` with `6256b0`, `554010`, `6270b0`, `625ce0`, `6252d0`, `626e10`, `5417d0` recorded; inputs: life, max life, a list of (frame, rate, len) poison starts and potion rates over 200 frames; oracle: life after each frame. d2d side = `Fight::apply_regen` with `Fight::Regen` entries and `Taken` blows through `monster_blow` (a probe in the style of `vcs_d2d_test.cpp`, `World` with a hero). Compare per frame; expect equal except the D2 one-frame offset. Not built here: no emulator time.

R3, lab (docs/forkdbg.md; lab binary `bin/d2d.lab-debug-skills`, one hidden slot, a throwaway Sorceress): `debug goto` her level, `debug spawn andariel`, give the hero a huge life pool, `debug missiles` and `monsters` per `step 1`; read: ticks between her mode changes (expect +16 / +18 then +15 idle), bolt row born on tick +9 of A1, nine spray rows on +4..+12; `debug hit` on her mid-spray (D1: does she flinch). Poison: `dump stats` life per frame after one bolt (expect 32 to 64 / 256 a frame), then a melee blow (expect the replacement to 330 a frame for 60 frames). Town: `debug goto` town, `step 1500`, back: `monsters` life and mode (expect unchanged in d2d).

R4, game.exe: only the Wine instance (the owner's dynamic plan part 6); nothing here can run it.

## 7. Matrix cells (proposed text for `fidelity-matrix.md`, not applied)

- MA13: "PARTIAL: stats, think, wake, velocity, melee, missile record, hero defence and (boss-fidelity-static, V read) her action cycle (+9 / +16 / +18 ticks, aidel 15 / 11 / 9), poison replacement rule on the hero, spray aim tables, no regeneration; numeric player-poison differential and Andariel mode-rate oracle written, not run; her activity while the hero is in town I."
- PR04: "engine-conditional until boss-fidelity (b); static decomposition found no deviation (boss-fidelity-static-2026-12-04)".
- G1 (cadence): CLOSED static; G2: CLOSED rules; G3: HALF; G4: CLOSED regen, OPEN activity.
- SK08 / MA11 note: "fid-poison-stun D1 to D3 are monster-defender only; a player defender takes an integer rate a frame (tick.cpp:985-989)".

## 8. Dead ends and open questions

- The emulator was not used (window and load). Everything marked V read can be turned into V run by R1 and R2.
- The bucket order of `541ac0` inside one frame (D2) was not read to the end.
- `5a5294` scales a monster's element damage by a percent in one branch; whether it applies to a Normal boss was not read (I: not for Andariel at Normal, the doc's row shows plain 33).
- The room-activity rule of game.exe (Q30) is not decomposed: the event list is global, but whether units of a room with no player near are skipped before their event runs (inside `541ac0`'s callee `541990`) was not read.
- A glossary term to consider: "event list / event type" (the game's per-frame timed events, `5417d0`), used in several traces without an entry. Proposed only; no GLOSSARY edit here.
- Tools of this card: `tools/emu/fids_rd.py` (static byte reader), `fids_anim.py` (AnimData rows), `fids_cycle.py` (cycle table), `fids_modes_gen.py` (R1 cases). The cycle and AnimData scripts were run on the tables read here; none uses the emulator.
