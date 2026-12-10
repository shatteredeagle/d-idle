# decomp64: Duriel's remaining behaviours for the Act 2 gate (Sorceress and Paladin), game.exe against d2d and the bot (2026-12-10)

> status: current, 2026-12-10 (card decomp64, Sonnet; docs and `tools/emu/d64_*` only: no game, no Go change, no fork change, nothing pushed or posted). Continues decomp58 / 58c (Holy Freeze level: decomp58 refuted by 58c, Duriel `FUN_005f67b0` sets aip1 5 / 5 / 6 before the aura start) and decomp59 (Smite stun 45 / 60 / 80 frames equal), all pending merge, cited by name. Rule from decomp58c applied here: every oracle starts at the real entry of the function whose behaviour is claimed, with the calls the real caller makes before it. Data: [decomp64-lair-game.txt](data/decomp64-lair-game.txt), [decomp64-lair-d2d.txt](data/decomp64-lair-d2d.txt), [decomp64-swing-game.txt](data/decomp64-swing-game.txt), [decomp64-think-game.txt](data/decomp64-think-game.txt), [decomp64-lair-units.txt](data/decomp64-lair-units.txt), [decomp64-lair-classic.txt](data/decomp64-lair-classic.txt), [decomp64-compare.txt](data/decomp64-compare.txt).

Tags: **V run** game.exe's own code run under the emulator (checkout of upstream `tools/emu` at `32caac44`, the act1refresh scratch build for d2d); **V read** disassembly or source read; **D** tables (`~/mmtab`); **S** upstream proof cited; **I** inferred; **U** unverified.

## 0. Answer

1. **Spawn stats: d2d equals game.exe on every field (66 of 66, V run).** Duriel as the lair's room population makes him (`FUN_0052d0f0` -> preset unit -> `FUN_005b2a00` -> `FUN_00555230` + `FUN_005b1cf0`) in a Lord of Destruction game: level 22 / 55 / 88, life **3,995 / 55,799 / 84,524**, defence 112 / 907 / 2,044, to-hit 444 / 1,188 / 3,874, experience 6,007 / 147,990 / 914,751. Resists (physical, magic, fire, lightning, cold, poison): Normal 0 / 0 / 20 / 20 / **50** / 20, Nightmare 0 / 0 / 50 / 50 / 75 / 50, Hell **50 / 33** / 75 / 75 / **95** / 75. The MonStats column `4757` is a percent of the MonLvl row (4,757 x 84 / 100 = 3,995), not hit points; Hell's column is 1295.
2. **Attack choice: Smite about a third, Jab a third, A1 a third; never A2, never Charge, out of melee only a walk** (V run, game.exe's think `FUN_005f67b0` on Duriel's real aips and skill ids, 3,000 scenes per cell; d2d's `Act2Thinks::duriel` read line by line; decomp covmonai2 ran the same think 3,000 / 0 differ against d2d, S). The aura is started in the same think when it is off.
3. **Nothing in the lair script wakes him at once.** He is made in mode 1 (NU, no sleep state set at creation) with MonUMods 11 and 22 (no init, no hook: nothing runs) and wakes by the ordinary aggro search: 35 subtiles, and in an inside level (the lair is `IsInside = 1`) only with a line of sight (S, `mon-wake-trace`, V run 141,088 / 0 differ). He stands at subtile (135, 218) of a 160 x 235 level (V run). Where the hero arrives is U.
4. **The way in is object 100 "Portal to Duriel's Lair"**, made 13 subtiles left and 3 down of the orifice by the quest clock after the Staff is placed (18 ticks of 20 frames, about 15 s, then a 16-frame opening) (V read upstream, S). d2d has it (S).
5. **After the kill**: `FUN_0059d050` puts the Seven Tombs record in state 3 and sets quest-14 bit 5 on every player in area 73 (id 0x49) who has none of bits 0, 3, 4, 5; Tyrael (a unit of the Lair, class 251, V run) talks: bits 13 and 3 (Act 3 open) and a town portal. V read game; d2d has the same lines and was checked headless (S). No value comparison was run (section 9).
6. **No d2d deviation proven. No PR candidate.** One latent rule difference (classic columns, D1) and two bot findings that matter for the gate (B1, B2).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which skills does Duriel carry and which does his think pick? | MonStats: Skill1 Charge (id 107, lvl 5), Skill2 Jab (10, lvl 15), Skill3 Smite (97, lvl 7), Skill4 Holy Freeze (114, lvl 1); aip1 5 / 5 / 6 (aura level), aip2 33, aip3 50, aip4..8 empty; AI `Duriel`, `isMelee` 1, Velocity 10, Run 15, `Drain` 100. No Enrage or other rate mode exists in the row (four skills, no rate columns beyond the El stun) | `monstats.txt` | D |
| Q2 | What does the think do? | `FUN_005f67b0`: aura (Skill4) off -> the aura effect (level aip1, decomp58c); out of melee: Charge only when `roll < aip5` (empty = 0, so never), else walk in; in melee: `roll < aip2` Smite, else `roll < aip3` Jab, else `roll < aip4` A2 (0, never), else A1. Per swing in melee: Smite 33 percent, Jab 0.67 x 50 = 33.5 percent, A1 33.5 percent | `5f67b0`; d2d `components/rules/ai/thinks/act2.hpp:19-29` | V run, V read |
| Q3 | The measured split | per 3,000 melee scenes (A1 / Jab / Smite): Normal 958 / 1,042 / 1,000, Nightmare 1,015 / 1,005 / 980, Hell 1,008 / 979 / 1,013 (31.9 to 34.7 percent each); out of melee 3,000 of 3,000 walk on all three difficulties; the aura effect fires only in the runs with the aura off | [data](data/decomp64-think-game.txt), `d64_think_game.py` | V run |
| Q4 | Damage and stun per swing (the unit's stats after the mode overlay `FUN_005a4f50`) | A1 min-max / A2 min-max (stun length from El1) / S1: Normal 19-25 / 19-22 (15) / 0-0; Nightmare 63-85 / 51-74 (20) / 18-22; Hell 140-190 / 115-165 (30) / 40-50. To-hit A1 444 / 1,188 / 3,874, A2 556 / 1,620 / 5,283. Smite uses the A2 overlay and its own calc2 stun 45 / 60 / 80 (decomp59) | [data](data/decomp64-swing-game.txt) | V run (game), V run (d2d equal, 9 of 9 modes) |
| Q5 | Is the hero's first contact scripted? | No quest or area hook touches Duriel on entry. Entering area 73 only moves the Seven Tombs record: state <= 1 -> 2 and log 2 (`FUN_0059d1c0`, d2d `SevenTombsQuest::enter`). Duriel stays in NU until `FUN_005dd7f0` finds a player under 35 subtiles with line of sight (inside level) | `59d1c0`; `mon-wake-trace` | V read, S |
| Q6 | How is he made, and do life, resists and defence come from the table? | Through the real population, in a game with byte +0x6a = 1: `FUN_00573cb0` rolls life from MonLvl L-HP at the MonStats level (22 / 55 / 88; a `boss` row keeps its own level, area levels 17 / 49 / 80 do not apply) x the row's percent; resists are the row's 6 x 3 columns, unchanged by his two mods | [data](data/decomp64-lair-game.txt) | V run |
| Q7 | Where does he stand? Who else is in the lair? | Level 73 is 32 x 47 tiles; Duriel at level subtile (135, 218), the far south-east room; a class-251 unit (Tyrael, mode 1) at (78, 88); nothing else is a monster (the table's `mon1` wraith4 does not appear on seed 1 of the preset) | [data](data/decomp64-lair-units.txt), seeds 1 to 3 give the same unit and stats | V run |
| Q8 | What happens at his death and the hand-in? | Section 3. | `59d050`, `59cfb0`, `59cf20`, `59cee0`, `59cb20` | V read |

## 2. Method

`tools/emu/d64_run_all.sh OUTDIR` (about 60 s, nice 19, no game). All scripts are copied into a checkout of upstream `tools/emu` by `d64_run.sh` and run there.

- `d64_lair_game.py`: `monsters.dump` (upstream's room-population oracle: `FUN_0052d0f0` per room of level 73, quest stubs as `objgroups.quest_stubbed`) with a hook on `FUN_005b2edf` to collect Duriel's unit, then `FUN_00625480` reads stats 12, 6, 7, 31, 36, 37, 39, 41, 43, 45, 19, 21, 22, 13 and the unit's mode, flags and mod bytes. Game byte +0x6a is set to 1 (a LoD game): see D1 for why it matters. Seeds 1 to 3 per difficulty, all three identical.
- `d64_swing_game.py`: `FUN_00555230` (mm_launch rig) then `FUN_005a4f50(unit, mode)` for A1, A2, S1, stats 0x13, 0x15, 0x16, 0x42 read back.
- `d64_think_game.py`: upstream's `mon_ais.py` (`install`, `setup`, `run_game`, `outcome`) with each scene overridden to Duriel's real numbers (aips per difficulty, the real Skills.txt ids, velocity, run, aidel 15, a target present), `melee` and `aura` fixed per cell, 3,000 scenes a cell. The think is game.exe's; its helpers are hooked at entry as in `mon_ais.py` (S, run 3,000 / 0 differ against d2d in covmonai2).
- `d64_lair_d2d.cpp` (built by `d64_build.sh` against the scratch build): d2d's REAL `spawn_monsters` (`ai.cpp:305`) on the same tables for difficulty 0..2, level id 73; prints stats, resists (row + `boss_res` + `gear_res`), swing stats and elements. `d64_cmp.py` compares: `66 of 66 fields equal`.
- Oracle entry check (the Duriel lesson): the stats are read off a unit the room pass made, not off a bare spawn; the think is the think proper with the aura state both ways; the swing stats come through the engine's overlay. Not done from the real entry: the quest code (section 3) and the arrival.

## 3. The kill and the hand-in (V read; the game side was not run)

| Step | game.exe | d2d | Tag |
|---|---|---|---|
| Duriel dies | `FUN_0059d050` (ECX the Seven Tombs record, EDX the death event): record open (+9) -> state 3 (`FUN_00544350`), a timer of 8 ticks (`FUN_00543f10`, callback `FUN_0059cee0`: log 3 unless state is 3, 4 or 5); the killer (event +0xc): none of quest-14 bits 0, 3, 4, 5 set -> bit 5 on, then a delayed callback `FUN_0059cf20` through `FUN_00540510`; then a walk over every player with `FUN_0059cfb0` | `SevenTombsQuest::duriel_died` (`quests.cpp:1055`), `World::act2_kill` marks each player in the Lair | V read both |
| Players in the lair | `FUN_0059cfb0`: the player's room level (`FUN_0061a1b0`) must be 0x49 = 73 and bits 0, 3, 4, 5 all clear, then bit 5 | same, d2d `in_lair` | V read |
| Tyrael talks | `FUN_0059cb20` (Tyrael's class 0xfb = 251, string 0x12e): `data+0x3c = 1`, a town portal by the player (`FUN_0056d130`, object 59 to level 40), state 4, then `FUN_0059c810` sets quest-14 bits 13 and 3 and the difficulty-keyed progress (Act 3 open) | `SevenTombsQuest::said` (`quests.cpp:1001`); headless 2026-10-11: Tyrael -> 4 / 4, bits 3 and 13, his portal | V read game; sequence of `FUN_0059c810` S (`tools/emu/quest_tomb_transition.py`); d2d S |
| Jerhyn after | state 5 / 6, bit 4; Meshif: done (bits 0, 2, 5, 13) | same, headless 2026-10-11 | S |
| Door | `FUN_0059dd80` (staff placed) -> quest timer 18 ticks -> `FUN_0059d870` makes object 100 in mode 1 (16-frame opening), then mode 2 | `World::durielportal_open`, 20 ticks | V read upstream, S |

The killer is the player in `[event + 0xc]`; a hero that is dead or in town when the corpse falls is not marked by the walk (only players whose room level is 73 are): U, same on both sides by reading.

## 4. Deviations D1.. (d2d against game.exe)

| D | Rule on each side | Tag | Differential |
|---|---|---|---|
| D1 | MonLvl columns: game.exe `FUN_00573cb0` passes "expansion" to `FUN_006538a0` when game byte +0x6a or dword +0x74 is set (monster-stats-trace Q2) and then reads L-HP / L-AC; with both 0 it reads the classic HP / AC. d2d always loads L- (`gamedata_load.cpp:294`). On Normal they are equal; on Nightmare / Hell Duriel's defence (771 against 907) and Hell life (63,390 against 84,524) differ | V run (game, both columns: [classic](data/decomp64-lair-classic.txt) 63,390 / def 771 / 1,737, LoD 84,524 / 907 / 2,044), V read (d2d) | YES: `d64_lair_game.py OUT 3 classic`. **Latent**: every character the bot plays is a LoD one, so the LoD columns are the shipped values; the line matters only for a classic game, which d.idle does not run |
| D2 | MonUMods 11 and 22 on Duriel: game unit carries `[11, 22]` (family 11, boss 22); d2d `rules::family_mods(0xd3)` is the same pair (`uniques.cpp:280`); neither mod has an init or a hook (`re/monsters.md`), so nothing is lost | V run (game), V read (d2d) | not needed |
| D3 | The time to the first think and the "which monsters think" scope (30 cells of a hero) in d2d against the near-room list in game.exe | U (mon-wake-trace section 4) | yes, needs a room-list oracle; not built here |

A harness trap recorded here (not a deviation): the stock emulator game (`monsters.new_game`, +0x70 = 1, +0x6a = 0) gives the CLASSIC Nightmare / Hell columns; the first run of this card showed life 63,390 and defence 771 until byte +0x6a was set, exactly as monster-stats-trace Q2 warns. `d64_lair_game.py` sets it by default.

## 5. Bot findings B1.. (described, not changed)

- B1. `internal/boss/act2.go:101` "Normal stats V: 4757 life, cold resist 50, level 22": 4,757 is the MonStats percent column. The unit's life is **3,995 / 55,799 / 84,524** (V run). Anything that sizes a fight, a timeout or a kill-time model from 4,757 is high by 19 percent on Normal and low by far on Nightmare and Hell. Already flagged for Normal in the act2 fidelity doc (B1 there); the Nightmare and Hell numbers are new here.
- B2. Resists are not carried anywhere in the Duriel script or row: cold 50 / 75 / **95**, fire 20 / 50 / 75, lightning 20 / 50 / 75, poison 20 / 50 / 75, physical 0 / 0 / **50**, magic 0 / 0 / 33 (V run). For the gate: a cold Sorceress does half damage on Normal and **5 percent** on Hell (his cold resist is 95, not immune), fire and lightning 80 / 50 / 25 percent; a physical Paladin build loses half on Hell (Smite, Zeal), a Holy Fire / elemental one hits the 20 / 50 / 75 lines. The plan's damage figures for the Act 2 boss should read these.
- B3. `internal/boss/act2.go:112` `ColdAura(7, 12, 55)` steps away only inside 7 of the boss; the aura reach is 10 / 10 / 11 subtiles (decomp58c, unit I). If the script's distance unit is the subtile the hazard fires 3 to 4 short of the real edge; if it is cells it is far too long: the unit of `c.V.Pos.Dist` is U (check `internal/boss`).
- B4. `internal/quest/act2.go:54` "TyraelTomb 251: appears in Tal Rasha's Chamber after Duriel (S)": game.exe makes the class-251 unit in the lair's own room population (V run, `lair_units`, subtile (78, 88), mode 1) and the hand-in is by area 73 (`FUN_0059cfb0` tests level 0x49). The task node `KGoNPC TyraelTomb` / `KTalk` after the kill should run in area 73, not in the tomb chamber. Tag V run for the unit, V read for the area test; Tyrael is hidden until the kill (his `alert` is "open and Duriel dead", I from d2d).
- B5. `encounters.json` rows on `agent/durielrow` (read, not changed): stage "the tomb chamber with the orifice", `portalBeforePull`, aura 10 / 10 / 11 and 42 / 42 / 44 are all consistent with decomp58c; **the rows carry no Duriel life or resist**, and Hell's cold 95 makes a cold Sorceress row (`kite none`, retreat 40) a mismatch of build and boss (Q4 of the Sorceress matrix): the Sorceress gate row should say which element she uses.
- B6. The Smite stun (decomp59, 45 / 60 / 80 frames) with A1 19-25 / 63-85 / 140-190 and Smite hitting for A2 19-22 / 51-74 / 115-165 on a third of his swings: the bot's `NoPotionLowLife(35)` floor is a life percent; a Hell Smite plus a follow-up A1 in the 80-frame lock is 255 to 355 damage before the hero can act (I, plain sum of two maxima; the hero's defence and block are not in it). That can exceed a gate character's life at Hell. U: a drill (U3 with the life floor read from `dump stats`).

## 6. PR candidate

None. The differential exists (`d64_run_all.sh`) and the spawn stats, swing stats and think rule found no d2d deviation in the LoD game (66 of 66 fields, every think cell within noise of the rule). D1 is a mismatch only in a classic game. Nothing to verify independently; if D1 were ever taken, an independent verifier must re-run `d64_lair_game.py OUT 3 classic` and `d64_lair_d2d` against a classic-flagged `Monster` and not our table.

## 7. Drill recipe for the fork verbs (NOT run)

Lab binary `d2d.lab-debug-skills` (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); one hidden slot, a throwaway Sorceress and a throwaway Paladin (cheated setup allowed for a mechanic probe, never as evidence about balance).
- U1 (arrival and first wake, Q5 / Q7): `debug goto 73` (or the quest chain, `debug quest` words 8..13 done, Staff placed), record the hero position at arrival and Duriel's from the `monsters` listing; `step` frame by frame and note the first frame his mode leaves NU (expect: when a player is under 35 subtiles with line of sight, a think due). Also confirm his position (135, 218) and Tyrael's (78, 88) in level coordinates.
- U2 (stats on the running build, Q6): `dump stats` on Duriel for the three difficulties (game difficulty via the lab verb): expect the V run numbers above (life 3,995 / 55,799 / 84,524, defence 112 / 907 / 2,044, cold 50 / 75 / 95).
- U3 (choice, Q2): in melee for 300 swings count A1, Jab, Smite starts (expect a third each, no A2); stand out of melee at 8 subtiles and confirm only walking (no Charge).
- U4 (quest bits, section 3): kill with `debug mon set life 1`; `dump quests` word 14: bit 5 for every player in the lair; talk to Tyrael: bits 13 and 3 and the portal; then check a second hero in town at the kill gets no bit 5.
- U5 (door timing): place the Staff (`debug quest` or the orifice verb), count frames to object 100 mode 2 (expect 361 to 380 plus the 16-frame opening).

## 8. Matrix cell updates (proposed text, not applied)

- act2-monster-fidelity-d-bosses R11 (Duriel): "life 3,995 / 55,799 / 84,524, defence 112 / 907 / 2,044, resists cold 50 / 75 / 95, fire and lightning 20 / 50 / 75, physical 0 / 0 / 50: V run through the room population, d2d equal (decomp64, 66 of 66); think: Smite 33 / Jab 33.5 / A1 33.5 percent in melee, never A2 or Charge, V run; his quest bits after the kill V read only."
- fidelity-matrix MA13: add "Duriel spawn and swing stats equal (decomp64); classic MonLvl columns not in d2d (latent)."
- sorc-skill-matrix, Duriel row: add the resist line above; cold 95 percent in Hell makes cold skills 5 percent of listed damage; lightning 25 percent, fire 25 percent.
- PR04 (Act 2 quests): unchanged NONE; "kill and hand-in read both sides (decomp64 section 3), no value comparison".

## 9. Dead ends and open

- The quest handlers (`FUN_0059d050`, `FUN_0059cb20`) were not run: it needs a game with its quest records, a player-data stub for `FUN_006221a0` and a bit set behind `FUN_0065c310 / 65c360`; the pattern is `quest_tomb_transition.py` (`_dungeon_rig`, callees hooked). A differential would compare state, log and the bits after Duriel's death and Tyrael's talk with `SevenTombsQuest`. Not built.
- Arrival position in the lair: the hero's start spot is not in the preset units; it comes from the level's entry (`warp_arrival`), not read here (U).
- The think's `in_melee` flag is the driver's, not the think's: its exact reach (`FUN_005dc530` against Duriel's size) is S through covmonai2 and not re-derived.
- Tyrael's own think (`FUN_005e73a0`, leaves after the talk) not read.

## Shared-file lines for the merger

Generated from the card.

Missing glossary term: none new.
