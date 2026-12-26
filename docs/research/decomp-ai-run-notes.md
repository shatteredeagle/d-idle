# Monster AI id -> does it run (game.exe 1.14d), data for the bot's threat model

> 2026-12-26, agent aiRun (Sonnet), offline. Files: `ai-run-table.csv` (one row per MonAI.txt row, 148, plus the two curse thinks, 150), `ai-run-rows557.csv` (the 557 MonStats rows), this note, and `ai-run-tools/` (the scripts and the real-row emulator result, reruns below). Nothing in the repo was edited, no game was started.

## Answer in six lines

1. **MonStats `Run` does not make a monster run.** In game.exe the Run column is read at 13 sites; speed is `Velocity x max(25, stat 0x43 + FRW) / 100` in every moving mode, stat 0x43 starts at 75 for a monster (monsterai2-trace Q6, S; V read 0x5deb60 .. 0x621360 not re-derived here). So an unboosted monster, running or walking, moves at **75 percent of `Velocity`**. What a think can do is (a) pick a "run" act (mode RN 0xf, or the walk-mode type-0xd move) and (b) set a **pace** (`FUN_005de190(pct, steps)`, percent added to stat 0x43 for the next move only). Only the pace changes speed; the run act changes the move mode / animation and, in d2d, the speed source (d2d moves RN at Run: walk-speed-trace M1).
2. **Per AI** (150 rows, `ai-run-table.csv`): the call graph of every think (+ init, + other think, shared helpers followed, tail jumps followed) was scanned for the five run primitives (FUN_005ded00, 5ded20, 5ded40, 5defb0, 5df140), every `FUN_005de190` call with its pct operand, and every read of MonStats +0x34 (Run). 105 of the 148 MonAI rows never run and never set a pace (static); 22 more never run but can set a pace; 21 can run (19 conditionally, 2 always while not in melee: Brute and Thorn Hulk); pets, mercenaries, NPCs and traps are among these rows.
3. **Of the 557** (enabled, Run > 0, npc == 0; MonStats from the patched tables, see below): **465 rows have an AI that never calls a run act** (the earlier heuristic said 445; of the 465, 457 are hostile AIs, 6 are Druid/necro pet AIs, 2 are town NPC AIs). **323 of the 465 never boost their speed either** (no run act and no non-zero pace). 134 rows (hostile) never run but can set a pace. **92 rows** have an AI that can pick a run act (72 hostile, 2 NPC barbarian, 18 pet/merc). Row-level, with each row's real aip / Velocity / Run run through its think in game.exe's own code: 74 rows show a run act, 125 more a pace only, 309 neither; 49 rows could not be run (19 `Idle`, 24 pet/merc, 6 other: Npc, Wussie, Baal throne/taunt/stairs) and are V read only.
4. **Run acts that matter for a player retreating** (hostile): Zombie, Brute (always while not in melee), Corrupt Rogue, Corrupt Lancer, Corrupt Archer, Baboon, Panther Woman, Arach, Thorn Hulk, Doom Knight, Zakarum Zealot, Blood Raven (flee only), Terror/Howl think (any feared monster) and the NPC barbarian. **Speed boosts without a run act**: Blood Hawk, Bighead, Fallen (flee), Fetish, Fetish Blowgun, Sand Leaper, Scarab, Greater Mummy, Mosquito, Skeleton Mage (10 / 25 percent), Oblivion Knight, Mephisto, Diablo (rare), Siege Beast, Smith, Vampire and Finger Mage (Run-derived, but the 5 Vampire rows have Run == Velocity so the pace is 0).
5. **Skill-driven exceptions** (not the think): Charge, Serpent Charge, Leap and Leap Attack move at `Run << 8` path velocity (0x5cf808 start function of srvstfunc 31, 0x5d9fdd via 0x5d9f70). 32 of the 557 rows carry one of these skills (Serpent Charge 5, Leap 7, Charge 19, Leap Attack 1): Claw Viper 1..5, Sand Leaper 1..7, Claw Viper Ex 6..10, Siege Beast 1..5, Reanimated Horde 1..6, Flying Scimitar, Duriel and its uber row, one Ancient; their think says "never" but the charge/leap is fast.
6. **Not proven**: the exact condition trees of the branchy thinks (Corrupt Archer, Baboon, Zealot, Blood Raven and the rare-pace ones), the selection rule of the Terror/Howl think, the pets under the emulator. They carry a `branchy` / `U` mark and an oracle cell below.

## Method (how the numbers were made)

- **Dispatch (V read)**: the MonAI table at 0x73ca18 (16 bytes a row: search type, init think +4, think +8, other think +12; read from the game.exe image, row i = MonAI.txt data row i, 148 rows, the order of `monstats.AI`). Special curse thinks: table 0x73d358 (row 10 Dim Vision / Cloak 0x5e8020, row 11 Terror / Howl 0x5e8140; S, upstream mon_ais.py). Row 0/1 `None`/`Idle` are 0x5b0cc0 / 0x5b0cd0.
- **Static scan (V read)**: recursive-descent disassembly (capstone) of each think, its init and other think, following direct calls and tail jumps into 0x5b0000..0x600000 (every caller of the run primitives and of the pace function lies inside this range: checked over the whole .text, 103 callers of 0x5de190, none outside). Jump tables handled. Indirect calls would be missed: one AI has them (NpcOutOfTown, 3, marked U). Run primitives: FUN_005ded00 / 5ded20 / 5defb0 are `FUN_005deb60(unit, mode 0xf)` wrappers, 5df140 is the same mode 0xf toward a point offset by a distance ("run away"), 5ded40 is `FUN_005a6260(type 0xd)` then a mode-2 move. FUN_005deb60 turns mode 0xf into 2 when the unit has state 0x3c (decrepify: a decrepit monster cannot run). The back-off (5defe0) and circle (5df7d0) helpers call the pace function with pct 0 (steps only): not a pace.
- **Run column readers**: 20 `movsx r, word [r+0x34]` sites in 0x5b0000..0x600000 plus the two skills: the pace formula `clamp(Run x 100 / Velocity - 100, 0, 120)` (e.g. 0x5f6e20, inline copies in Baboon 0x5f0d15, Vampire 0x5f4bcb, Zealot 0x5f6e9a, Finger Mage 0x5fa3c3, pets 0x5e48e0 / 0x5eccec / 0x5ed07a / 0x5ed461 / 0x5ed7e3, the Terror think 0x5e81e3).
- **Emulator (V run)**: game.exe's real think code under unicorn, with upstream's `mon_ais.py` scene and hooks plus our `mai_ais / mai2_ais / mai3_ais` hooks (one driver, `ai-run-tools/airun_emu.py`): primitives are hooked at entry (their call site recorded as the return address minus 5), so a "run" means the think chose the run primitive, not that a unit moved. Pass 1: 114 AIs x 2000 random scenes with random aips (plus 17 more AIs tried in a second pass: Corrupt Archer, Skeleton Mage, Blade Creeper, Shadow Master and Hireable ran; the pets and the Baal/Wussie rows fail on unmodelled unit structs: U). Pass 2: each of the 557 rows (507 covered) x 3 difficulties x 200 scenes with the row's REAL aip1..8 per difficulty, Velocity and Run (`airun_rows.py`). Scenes vary melee, hit, distance, life, state words, skills and the roll seed at random; the harness does not model game state outside the think (no map, no pathing).
- Tags: V read (disassembly, address given); V run (observed in the emulator running game.exe's code: an existence/rate result, not an oracle compare against d2d); S (an earlier document of ours); U (not shown). A row's tag is in its `tag` column.

## What "run decision" and "pace" mean in the CSV

`run_decision`: **never** = no run primitive reachable from the AI's thinks (static) and none seen in the emulator when it could be run; **always when moving** = every think that moves the monster toward its target while not in melee uses the run primitive (Brute, Thorn Hulk: emulator 100 percent of not-in-melee scenes, 0 in melee); **conditional** = some paths. `pace_decision`: **none** / **conditional (values)**. Call sites are the address of the `call` instruction in game.exe. `condition` is the reading in prose (aip1..aip5 are the AI's MonStats aips, labelled by MonAI.txt; "roll" is a percent roll; "hit" = FUN_005dd2b0, got hit by its target; "melee" = the think's params[6]; "dist" = params[5]).

## Conditions in prose (read from the thinks; V read, rates V run)

Always when moving (not in melee): **Brute** (0x5efb80): pace `100 - clamp(life%, 40, 100)` (0..60) at 0x5efccd, run via 0x5ded40 at 0x5efcdc; in melee A1/A2, circle 4, stand 15. **Thorn Hulk** (0x5f4850): run via 0x5ded40 at 0x5f4a53 whenever not in melee.
Conditional run acts: **Zombie** (0x5efe20): not in melee and (hit by its target, or dist < aip2 and roll < aip1, or level id 0x11) -> pace 100 (0x5eff21) + RN (0x5eff2e), else wander; **Corrupt Rogue** (0x5f0b00): RN when dist > 20 - 3 x difficulty (0x5f0b6b) or not in melee with roll < aip1 and roll < aip5 'run?' (0x5f0c7f), pace aip4; **Corrupt Lancer** (0x5f5d50): RN when dist > aip5 (0x5f5dc0, also in melee range) or dist <= aip5, not in melee, roll < aip1 and roll < aip4 (0x5f602b), pace 100; **Panther Woman** (0x5f22b0): not in melee and roll < aip1 -> pace 75 + run (0x5f2387); **Arach** (0x5f4510): run (no pace) at 0x5f4840 / 0x5f45ae / 0x5f47ee, never in melee in practice; **Doom Knight** (0x5faa90): not in melee and roll < aip3 -> run (0x5fab53); **NPC barbarian** (0x5edc50): pace 100 + RN at 0x5edd29, not hostile in most uses.
Branchy (conditions not reduced, existence and rate V run): **Corrupt Archer** (0x5f5a20: flee-run at 0x5f5b53 and run-in at 0x5f5bf5, pace 100 / 10), **Baboon** (0x5f0cd0: run via 0x5ded40 at 0x5f0db6 with a Run-derived pace; not in melee only), **Zakarum Zealot** (0x5f6e60: run-away at 0x5f6f5f / 0x5f6fcb, RN at 0x5f720d, Run-derived pace), **Blood Raven** (0x5e6320: run-away at 0x5e67d0, pace 100 / 50 on her walks, S monsterai2-trace).
Pace without a run act, with the one-line condition: Bighead 50 on a back-off of 5 (life% < aip1, dist < 3); Fallen 50 on a back-off of 12 when a dying kin is within 15 (S monsterai2 D1); Blood Hawk aip5 'charge vel' (100 in Normal) on its charging walk (not in melee, roll < aip1) and -50 on a slow wander; Fetish and Fetish Blowgun 50 (follow a leader order, back off 14, chase walk); Sand Leaper 75 on its walk when not in melee; Skeleton Mage 10 on the approach and 25 on a back-off; Smith `(100 - life%) / 2` when not in melee; Mephisto 50 in several switch states; Diablo 20 / 50 rarely; Scarab 100, Greater Mummy 50, Mosquito 100 / 50, Oblivion Knight 50, Siege Beast a small stat: branchy, rates in the CSV.

## Exceptions that depend on state

1. **Terror / Howl** (special AI 11, 0x5e8140): a feared monster flees with a run-away (mode 0xf, 0x5e825e / 0x5e8307) and a Run-derived pace; this is the one place where the Run column of an otherwise slow AI (e.g. a Skeleton) is used. When the engine swaps this think in is not traced here (U).
2. **Decrepify** (state 0x3c): `FUN_005deb60` downgrades RN to a walk move (0x5deb76..0x5deb8b). Speed is unaffected by the mode, but the animation is.
3. **Charge / Serpent Charge / Leap / Leap Attack** skills: `Run << 8` path velocity, independent of the AI. Rows: SerpentCharge 5 (clawviper1..5), Leap 7 (sandleaper1..7), Charge 19 (duriel and its uber row, flyingscimitar, reanimatedhorde1..6, siegebeast1..5, clawviper6..10), Leap Attack 1 (ancientbarb3); their think's `run_decision` is the think's, the exception is in the row `notes`.
4. **Run-derived pace** (Baboon, Vampire, Finger Mage, Zealot, pets, Terror): `clamp(Run x 100 / Velocity - 100, 0, 120)`; rows with Run == Velocity get 0 (all 9+ Vampire rows).
5. **Level 0x11** (Burial Grounds) makes the Zombie run whenever it moves. **Leader command words** (kind 1, 0xe) make the Fetishes and Scarab follow with a pace.
6. A pace lasts one move; stat 0x43 stays 75 afterwards; chill, haste and slows add to the same stat (monsterai2 Q6, S).

## The 557 rows: which AI ids, how many rows

Rows: `Id` + `NameStr` + `hcIdx` from the patched `data\global\excel\monstats.txt` (priority Patch_D2, d2exp, d2data through `cmd/mpqcat`; the same reader the bot uses; 735 data rows). Filter: `enabled == 1`, `Run > 0`, `npc != 1` -> 557 rows (703 enabled, 612 with Run > 0 before the npc filter). Velocity and Run are single columns (no difficulty variants); the aips have three columns per difficulty (the emulator used the right one).

| AI (rows of the 557) | run act | pace | rows |
|---|---|---|---|
| SkeletonMage | never | conditional | 27 |
| Idle | never | none | 19 |
| Fetish | never | conditional | 16 |
| Minion | never | none | 11 |
| SkeletonBow | never | none | 11 |
| Bighead | never | conditional | 10 |
| Goatman | never | none | 10 |
| GreaterMummy | never | conditional | 10 |
| SandRaider | never | none | 10 |
| VileDog | never | none | 10 |
| Brute | always when moving | conditional | 9 |
| CorruptLancer | conditional | conditional | 9 |
| NecroPet | conditional | conditional | 9 |
| PantherJavelin | never | none | 9 |
| Skeleton | never | none | 9 |
| SuccubusWitch | never | none | 9 |
| Vampire | never | conditional | 9 |
| Wraith | never | none | 9 |
| Baboon | conditional | conditional | 8 |
| BloodHawk | never | conditional | 8 |
| CorruptArcher | conditional | conditional | 8 |
| Fallen | never | conditional | 8 |
| FallenShaman | never | none | 8 |
| FetishBlowgun | never | conditional | 8 |
| FetishShaman | never | none | 8 |
| Imp | never | none | 8 |
| QuillRat | never | none | 8 |
| Scarab | never | conditional | 8 |
| Succubus | never | none | 8 |
| SuicideMinion | never | none | 8 |
| WillOWisp | never | none | 8 |
| Arach | conditional | none | 7 |
| BatDemon | never | none | 7 |
| BloodLord | never | none | 7 |
| Megademon | never | none | 7 |
| SandLeaper | never | conditional | 7 |
| SandMaggot | never | none | 7 |
| CorruptRogue | conditional | conditional | 6 |
| DeathMauler | never | none | 6 |
| MaggotEgg | never | none | 6 |
| MaggotLarva | never | none | 6 |
| Mummy | never | none | 6 |
| Overseer | never | none | 6 |
| PantherWoman | conditional | conditional | 6 |
| PinHead | never | none | 6 |
| ReanimatedHorde | never | none | 6 |
| ZakarumPriest | never | none | 6 |
| ClawViper | never | none | 5 |
| ClawViperEx | never | none | 5 |
| FingerMage | never | conditional | 5 |
| FrozenHorror | never | none | 5 |
| Hireable | conditional | conditional | 5 |
| PutridDefiler | never | none | 5 |
| QuillMother | never | none | 5 |
| SandMaggotQueen | never | none | 5 |
| SiegeBeast | never | conditional | 5 |
| Swarm | never | none | 5 |
| ThornHulk | always when moving | none | 5 |
| VileMother | never | none | 5 |
| Vulture | never | none | 5 |
| ZakarumZealot | conditional | conditional | 5 |
| Zombie | conditional | conditional | 5 |
| HighPriest | never | none | 4 |
| Mosquito | never | conditional | 4 |
| OblivionKnight | never | conditional | 4 |
| Regurgitator | never | none | 4 |
| Ancient | never | none | 3 |
| BaalMinion | never | none | 3 |
| DoomKnight | conditional | none | 3 |
| FrogDemon | never | none | 3 |
| Totem | never | conditional | 3 |
| Andariel | never | none | 2 |
| CycleOfLife | never | conditional | 2 |
| Diablo | never | conditional | 2 |
| DruidWolf | conditional | conditional | 2 |
| Duriel | never | none | 2 |
| Npc | never | conditional | 2 |
| NpcBarb | conditional | conditional | 2 |
| Smith | never | conditional | 2 |
| AbyssKnight | never | none | 1 |
| BaalCrab | never | none | 1 |
| BaalCrabClone | never | none | 1 |
| BaalTaunt | never | none | 1 |
| BaalThrone | never | none | 1 |
| BaalToStairs | never | none | 1 |
| BladeCreeper | never | none | 1 |
| BloodRaven | conditional | conditional | 1 |
| DarkWanderer | never | none | 1 |
| DruidBear | conditional | conditional | 1 |
| FlyingScimitar | never | none | 1 |
| Griswold | never | none | 1 |
| Izual | never | none | 1 |
| Mephisto | never | conditional | 1 |
| Nihlathak | never | none | 1 |
| Raven | conditional | conditional | 1 |
| Summoner | never | none | 1 |
| UberBaal | never | none | 1 |
| UberDiablo | never | none | 1 |
| UberIzual | never | none | 1 |
| UberMephisto | never | none | 1 |
| Vines | never | conditional | 1 |
| Wussie | never | none | 1 |

(Decision columns are the AI-level values from `ai-run-table.csv`; the row-level truth is in `ai-run-rows557.csv`, `emu_*` columns.)

## Compared with the earlier heuristic

decomp-verify-q2 (I, one-level helper sweep): "about 445 never run". Now V read with helpers followed: 465 rows (457 hostile; the extra rows are mostly AIs whose run call sat one helper down or whose Run read is in dead code). Its run-AI list is confirmed for Zombie, Brute, the three Corrupt AIs, Panther Woman, Arach, Baboon, Zealot, Thorn Hulk, Doom Knight and the NPC barbarian. Listed there but not a hostile run act here: Buffy and Griswold (nothing reachable), Smith (pace only), Flying Scimitar (its Run read is the unreferenced helper 0x5f6e20; its Charge skill is the Run user), Vampire and Finger Mage (Run-derived pace, no run act), Raven, Druid wolf/bear and Shadow warrior/master (pet AIs). New: Blood Raven's run-away (0x5e67d0), the Terror think and the skill-driven charges.

## Bot findings (described, not changed)

- **B1** `internal/combat/threat.go:216` `Runs(m) = m.Run > 0 || m.Flying`: true for all 557 rows. The data here says: a run act exists for 92 rows (72 hostile), a speed boost (pace) for another 134, 323 neither. A better predicate is a data file keyed on the MonStats AI string (`ai-run-table.csv`, columns `run_decision` and `pace_decision`) plus the skill exceptions (Charge, Serpent Charge, Leap, Leap Attack read Run). Speed is `Velocity x (75 + pace) / 100` (floor 25 percent of Velocity; pace is added for one move), i.e. `Velocity x 0.75` when unboosted; for the 557 rows (hostile AIs only) the pace values are in the `emu_pace_values` column. `Flying` is not a run act either (Blood Hawk gets its pace from aip5; Bat Demon and Mosquito rows have no run act).
- **B2** Retreat logic that assumes `Run > 0` means "cannot be out-walked" is wrong for 323 rows and over-cautious for 134; it is right (or understated) for the run-act rows with pace 100 (Zombie in Burial Grounds, Corrupt Lancer, Corrupt Rogue/Archer when charging, Baboon, Scarab 100, Mosquito 100) and for the Charge/Leap rows (Run << 8, not 75 percent of anything).

## Oracle cells proposed (lane-lab) where reading is branchy

1. **airun-grid**: run `ai-run-tools/airun_emu.py` over a deterministic grid (melee 0/1, hit 0/1, dist 0..60 in steps of 2, life 0..100 in steps of 10, state words 0..3, rolls forced to 0 / 50 / 99 through the unit seed) for Corrupt Archer, Baboon, Zakarum Zealot, Blood Raven, Scarab, Greater Mummy, Mosquito, Oblivion Knight, Sand Leaper, Vampire, Finger Mage, Mephisto, Diablo; fit the decision tree; compare with the prose above. Offline, nice 19, about 5 minutes. Closes the `branchy` marks to V run.
2. **airun-live**: on a hidden instance, read the monster's velocity stat from the move packet (S net-packets: 125/130 for runs, 70/75 for walks in Act 1 Normal) for one monster per run-act AI (Zombie, Brute, Corrupt Rogue, Panther Woman, Arach) and compare with the table's `pace` values; this checks the speed formula, which this note takes from monsterai2 (S).
3. **terror-select**: find where the engine picks special AI 11 (callers of the table at 0x73d358) and run it against a feared Skeleton in the emulator: closes the Terror/Howl exception's selection rule (U).

## Caveats

- Static: indirect calls and unreachable-but-called code are not followed (one AI, NpcOutOfTown, has indirect calls). A think can only run a primitive that exists in the code; "never" is a V read of the code, not of a game session. The harness shows existence and rates under random scenes, not game frequencies.
- Emulator: pets, mercenaries, NPCs and `Idle` are not modelled (their scenes need unit structures the harness does not build): 49 rows are static only. Row-level runs use 200 random scenes per difficulty; a branch that needs a rare state could be missed (the static scan is the guard against that: no AI has a "never" in the CSV with a static run site).
- Pace operand: the pct of `FUN_005de190` is the last pushed argument; sites with a register operand (pct = eax/ecx/edx) are derived values (life, aip, Run formula); the emulator shows the values.
- Glossary terms missing for the report: "pace" (the one-move percent added to stat 0x43 by a think) and "run act" (the think's use of a run primitive).

## Rerun

All under `ai-run-tools/` (copied from the work area): `ev2.py` (static scan, needs capstone + pefile and the game.exe the emu tree uses), `guard.py` (path conditions), `skel2.py` / `win.py` (readable listings), `airun_emu.py` (per-AI emulator pass: `runall.sh`), `airun_rows.py` (per-row pass: `run3.sh`), `gen.py` + `notes_data.py` (the hand readings, writes the two CSVs). Start long runs through `tools/agentrun.sh <name> --ttl N -- cmd` at nice 19.
