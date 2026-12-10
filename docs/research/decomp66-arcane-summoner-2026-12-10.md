# decomp66: the Arcane Sanctuary and the Summoner approach, game.exe vs d2d vs bot (2026-12-10)

> status: current, 2026-12-10 (card decomp66, Sonnet; docs and `tools/emu/d66_*` only: no game, no Go change, no fork change, nothing pushed or posted). Method follows [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md): every oracle starts at the function whose behaviour is claimed (the level generator's own entry, the pad's operate function with its caller's search), not at a callee.

Tags: **V run** game.exe's own code run under the emulator (the upstream `tools/emu` checkout in the shared act1refresh scratch, `32caac44`, game.exe 1.14d from the lab MPQ image); **V read** disassembly (`disasm.py`); **D** MPQ tables; **I** inferred or transcribed; **U** unverified. d2d side = the lab fork build `build-heroless` of 2026-12-07 for `drlg-dump` (the act1refresh build tree does not configure on this box; U whether upstream head differs for level 74).

## 0. Answer

1. **The pads are clicked, not walked on, and need no Teleport skill.** A pad is object class 192, 304, 305 or 306 (objects.txt, all `OperateFn` 27, `Selectable0` 1, Act 2). Its operate function `FUN_00581bf0` has no state check: every click on it sends the player to the twin pad, every time (V read). The bot's click-to-hop is the right gesture.
2. **The twin is the other pad of the same class in the same DRLG room** (`FUN_00581bf0`: the room's unit list, type 2, same class, not itself; else the near rooms' lists via `FUN_00619790`, V read). In game.exe's own generated level 74, over 40 map seeds, every (room, pad class) holds exactly two pads, so pairing is by class and room, never ambiguous and never the near-room fallback (V run, 0 of 800 groups not of two).
3. **Four pad classes, the bot knows one.** Each seed has 40 pads: 24 of class 192, 2 of 304, 10 of 305, 4 of 306 (V run, the same split in all 40 seeds). `internal/nav/pads.go` hops only class 192 (`teleportPadClass = 192`), so 16 of 40 pads (40 percent) are invisible to it.
4. **That matters.** The Summoner stands in one of four end rooms (W 8, N 13, S 12, E 7 of 40 seeds). On static collision from game.exe, he is reachable on foot from the portal's arrival in 35 of 40 seeds (523 to 691 subtile steps), and **not in 5 of 40** (seeds 21, 24, 31, 34, 36: rooms S, W, S, W, W). In those 5, a bot that uses only class 192 pads reaches him in **0 of 5**; all four pad classes reach him in **5 of 5** (8 pad hops by island count). Same result with and without squeezing past corners (V run, two variants).
5. **d2d is 1:1 with game.exe on everything compared here** (level 74: layout, units, monsters, NPCs, object groups 24 of 24 seeds; collision 12 of 12 seeds; V run) and **equal on pad logic except the landing cell**: 110 of 400 pad landings differ by one or two subtiles from game.exe's search (D1, small, I on the d2d side).
6. **No PR candidate** (section 5): the one deviation is cosmetic, the d2d side was transcribed and not run, and no differential for the pad landing exists in the repo.
7. **Teleport is not required to reach the Summoner in most seeds** (35 of 40 on foot; Teleport only shortens a route of about 520 to 690 subtile steps). The bot's Sorceress timing gap (Teleport at clvl 20 / 24) therefore bites mostly through the clvl 28 "without Teleport" gate in `internal/task/act2.go:366`, not through reachability (section 4, B4).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | How is the Sanctuary built? | Levels.txt row 74 "Act 2 - Arcane": `DrlgType` 1 (maze), `Teleport` 1 (Teleport allowed), `Quest` 11, `Waypoint` 16, size 200 x 200 tiles. LvlMaze row 74: 61 rooms (all difficulties), 12 x 12 tiles each. LvlPrest rows 510 to 528: 15 Sanct room defs 510 to 524 by exit letters (W, E, EW, S, SW, SE, SEW, N, NW, NE, NEW, NS, NSW, NSE, NSEW) with 1 to 5 alternative DS1 files each (one is picked per room and seed; the files are alternatives, not layers), plus four Summoner rooms (525 to 528: SummW, SummE, SummS, SummN, one file each) | `levels.txt`, `lvlmaze.txt`, `lvlprest.txt` | D |
| Q2 | Where are the platforms and what is the room layout per seed? | The 61 room positions and defs are the same for every seed (centre room `84,84` is def 524 NSEW, the arms run to `84,0`, `0,84`, `168,84`, `84,168`); only the file variant of each room, the pads inside it and the monsters change with the seed. All room positions are in tiles from the level origin; a room is 60 x 60 subtiles | `d66_units.py` over seeds 1..40 | V run |
| Q3 | What is in the arrival room? | The portal object 298 at room-relative (7,6) and the waypoint object 402 at (29,29) in the centre room, 40 of 40 seeds; no pad in it (40 of 40 seeds). Absolute: portal (25427,5426), waypoint (25449,5449) = the live arrival (25428,5428) and waypoint reading of docs/act2.md S1 | `decomp66-units-summary.txt` | V run (positions), V live (docs/act2.md S1, earlier) |
| Q4 | What does the portal in Palace Cellar 3 (area 54) do? | `FUN_005846b0` (OperateFn 34): shut (unit mode 0): opens it (mode 1) and returns, no travel. Open: in level 74 warps to level 54, in level 54 to level 74 (`FUN_0053aec0`, then the quest hook `FUN_0059baf0`). Usable from both sides every time. d2d does the same (`objects.cpp`, first click opens, second travels) | `0x5846b0` | V read |
| Q5 | What does a pad do, and what does it need? | `FUN_00581bf0(ecx = operate record {+4 pad unit, +8 player})`: room of the pad (`FUN_00620bb0`), then the room's unit list (`room+0x74`, next `unit+0xe8`) for a unit of type 2 with the same class id that is not the pad; none: the near rooms' lists (`FUN_00619790`), same test; found: `FUN_00581b50(room, twin, player)`: the twin's position (`FUN_00620870`), a free spot for the player (`FUN_0064e7b0(room, pos, size 3, mask 0x1c09, flag 0)`), the move (`FUN_00554010`, `FUN_00554ea0`), the room bookkeeping (`FUN_0064c040`), a sync message (`FUN_0053bc50`), flag 0x10000 on the player. No mode, no cooldown, no skill or class test. Returns 0. Operated by the client's click on a `Selectable0` object, the same path as any operate object | `0x581bf0`, `0x581b50` | V read |
| Q6 | Which pad leads where? | Pairs are (same class, same room), both ends in the one 60 x 60 subtile room; the ends are 6 to 54 subtiles apart (Chebyshev; 375 of the 800 pairs are under 12 apart, 295 are exactly 11). Where a pair lands is the twin's cell or the first free cell within 2 subtiles of it (Q8) | `d66_pairs.py`, `d66_padspot.py` | V run |
| Q7 | What does the sanctuary hold? | Per seed, from game.exe's room population (`monsters.py`, 3 seeds per difficulty, class counts per difficulty identical): Hell Clan (class 56, `goatman4`) about 246, Specter (40, `wraith3`) about 171, Ghoul Lord (131, `vampire1`) about 116, Arcane spire class 371 (`lightningspire`, AI ArcaneTower) about 7, the Summoner (250) 1. No Horror, Doom Knight or Spirit. Normal, Nightmare and Hell give the same class list (levels.txt `mon`, `nmon`, `umon` are equal); only the MonStats levels differ (Hell Clan, Specter 19 / 48 / 79; Ghoul Lord 19 / 49 / 80; Summoner 18 / 55 / 80) | `levels.txt` row 74, `monsters.py` | D, V run |
| Q8 | Where does a pad put the hero? | The twin's own subtile when it is free (290 of 400 pads), else a cell 2 subtiles away (110 of 400); game.exe never farther than 2 (V run, `FUN_0064e7b0` size 3 on the real collision around each twin). The hero then stands on or next to the twin pad and can click it back | `decomp66-padspot.txt` | V run |
| Q9 | Where is the Summoner and his journal? | In his end room, the Summoner spawns at the journal (object 357, OperateFn 42) plus (9, 9) subtiles, room-relative, in all 40 seeds; journal room-relative (11,26) in W, (11,11) in N, (11,21) in S, (26,11) in E. Summoner superunique (hcIdx 250, class 250). All four end rooms occur (W 8, N 13, S 12, E 7 of 40 seeds; the pick rule was not read, U) | `decomp66-units-summary.txt` | V run |
| Q10 | What does the journal do and does it need the kill? | `FUN_0059b970`: opens the object once (mode 0 to 1), looks up quest record index 11, sends string 396 (`FUN_005456a0`), keeps the journal's room, and if the quest is open and its state is not 5 it credits every player (`FUN_0059b3f0` in the Sanctuary, else `FUN_0059b320`). **No test of the Summoner's state anywhere**: the journal can be read before the kill. The Canyon portal (object 60 to level 46, once) comes from `FUN_0059af50` when 396 is heard in the journal's room | `0x59b970`; d2d `quests.cpp:791..865` | V read (game.exe); d2d V read |
| Q11 | Is the arrival island connected to the Summoner on foot? | 35 of 40 seeds yes (path 523 to 691 subtile steps; medians 574 to 650 by room); 5 of 40 no (seeds 21, 24, 31, 34, 36). 17 walkable islands per seed (the big one holds the centre and the three northern arms, the southern half is a chain of 16 small islands reached by pads). Walkable = collision word without bit 0x1 and 0x8; islands by flood fill, 8-connected and the no-corner-squeeze variant give the same answer | `d66_graph.py` (both variants) | V run (the grids are game.exe's), U (static grids: no doors, monsters or objects) |
| Q12 | Does the pad graph close the gap? | Yes in all 5 seeds when all four pad classes are used (8 pad hops by island BFS, an upper bound on pad uses on the best route); never with class 192 only (0 of 5) | `d66_graph.py` | V run |

## 2. Deviations d2d vs game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Pad landing cell. game.exe: `FUN_0064e7b0(room, twin pos, size 3, mask 0x1c09, flag 0)` writes the spot back. d2d (`components/game/world/objects.cpp`, pad branch): `Level::nearest_free(twin.x, twin.y)`, a ring scan of the plus footprint (mask 0x0c09). Same distance from the twin in 400 of 400 pads, same cell in 290; in 110 the cells differ by one to two subtiles (80 of class 192, 20 of 305, 10 of 304; none of 306) | game V run; d2d side transcribed from `level.hpp:201`, I | Partial, exists on the game side: `d66_padspot.py` runs `FUN_0064e7b0` size 3 on the real level 74 collision around every twin. The d2d side is not built: add a `--pad-spot` mode to `tests/game/test_warp_arrival.cpp` that calls `nearest_free` (30 lines, fork or upstream test only) and diff on `decomp66-padspot.txt` cases. Open U: the second step `FUN_00554ea0` after the search (args differ from the warp's) |
| D2 | Twin choice. game.exe takes the first same-class unit in the room's unit chain, else the first in the near rooms' chains; d2d takes the lowest npc index in the room, else a near room. | V read both | None needed: V run shows exactly two per class per room (Q6), so no choice exists, and the near-room fallback never fires |
| D3 | Level 74 generation: layout, units, monsters (1,366 of 1,366 populated rooms), NPCs, object groups: 24 of 24 seeds equal; collision 12 of 12 seeds equal (`diff_drlg.py 1-24 74 units monsters layout npcs objgroups`, `1-12 74 collision`) | V run | Exists and is clean (not a deviation; recorded so the pad and reach results transfer to d2d) |
| D4 | The pad is a click-operate object in both (d2d `world.hpp` operable list holds `kTeleportPad`, `objects.cpp` operates it) | V read both | Not run: the operate range check of the click path and a joined game's host move (d2d: `fight.remote_monsters` returns early) are not compared (U) |

## 3. Bot findings

| B | Finding | File:line | Tag |
|---|---|---|---|
| B1 | Only pad class 192 is a pad for the bot; classes 304, 305, 306 (also OperateFn 27, 16 of the 40 pads per seed) are ignored by `hopPad` (snapshot objects and level-map presets both filter on `teleportPadClass`). In the 5 of 40 seeds where the Summoner is not walkable from the portal, the bot cannot reach him by pads at all (0 of 5; all classes 5 of 5). The lab record "Summoner anchor (8,443) unreachable, `nav teleport pad: none usable`" (docs/probes/quest-drill-matrix-2026-11-23.md item 45, `internal/nav/nopath.go:14`) is a W-room Summoner (the anchor is the journal at room-relative (11,26) minus (3,3) in the room at tile 0,84: (8,443)), so it is consistent with this; that run's seed is not recorded (I) | `internal/nav/pads.go:16`, `:72`, `:78`, `:109` | V run (data), I (link to the lab stall) |
| B2 | The bot does not know where a pad leads ("U" in `pads.go:13`). It is knowable from the level map: twin = the other pad of the same class in the same 60 x 60 subtile room (Q6), so the hop could pick the pad whose twin lies toward the goal instead of the nearest unused one (the code uses up to `padMaxHops` 12 hops and `padWait` 4 s each) | `internal/nav/pads.go:12..16`, `:54..95` | V run (rule), I (benefit) |
| B3 | Landing assumption holds (twin cell or within 2 subtiles; `padFreeZone = 4`). But `padJump = 12` is compared with the hero's position at the start of `hopPad`, before the walk to the pad (`pads.go:106`, with `o` observed before the walk): 375 of 800 pairs are under 12 apart (295 exactly 11), so a hop that starts from a spot within 12 of the landing, or a hop back, is not seen as a jump and the loop keeps clicking the pad until `padWait` runs out and returns false. Whether this happens in play depends on where the hero stood (not measured) | `pads.go:19..23`, `:106` | V run (distances), I (effect) |
| B4 | The Summoner node gate `a2gate(28, ... without Teleport)` and `Teleport: true` on the boss anchor assume the sanctuary needs Teleport to be quick (`act2.go:356`, `boss/act2.go:90`). On static collision 35 of 40 seeds are a 520 to 690 step walk, so the gate is about the cost of walking through Hell Clan, Specter and Ghoul Lord packs (about 530 monsters per clear in Normal: 46.7 / 33.3 / 20.0 percent by decomp monfid2c), not about reachability. The Sorceress timing gap is a combat-time question; this trace does not change the 28 | `internal/task/act2.go:366`; `internal/boss/act2.go:90` | V run (reach), I (cost) |
| B5 | The journal step waits for the kill (`w.Killed[BossSummoner]`); game.exe lets it be read earlier (Q10). Safe and conservative, no fix needed; recorded because a chunk that reached the journal before the kill (Teleport past the packs) would not take the red portal | `internal/task/act2.go:362` | V read (game.exe), V read (bot) |
| B6 | The boss anchor is the journal minus (3,3) (`boss/act2.go:89`); the Summoner spawns at journal plus (9,9) (Q9), so the stand point lies about 17 subtiles from his spawn, on the far side of the journal. Not wrong (he comes to the hero); the lab anchor (8,443) is that point in a W-room seed | `internal/boss/act2.go:89` | V run (offset), I |

## 4. PR candidate

**No PR candidate.** D1 is a one to two subtile difference in where the hero lands after a pad (the distance from the twin is equal in all 400 cases), the d2d side was transcribed rather than run, and the repo has no pad differential to prove it. If the owner wants it proven: build the `--pad-spot` mode named in D1 and run it on `decomp66-padspot.txt` cases (needs the independent verifier to re-run `d66_padspot.py` and the new d2d mode from `FUN_00581b50`'s real call, including the `FUN_00554ea0` step that follows the search). Nothing else here deviates.

An independent verifier of any later claim must re-run: `tools/emu/d66_run.sh d66_units.py 1 40 OUT` then `python3 tools/emu/d66_pairs.py OUT` (pairs), `d66_graph.py 1 40` with and without `D66_STRICT=1` (reach), `d66_padspot.py 1 10` (landing), and `diff_drlg.py 1-24 74 units monsters layout npcs objgroups` and `1-12 74 collision` with `D2_BUILD` set to a build holding `drlg-dump`.

## 5. Drill recipe (lab, later; nothing was run)

Prereqs: the lab binary of docs/d2d-fork.md, a throwaway Sorceress with waypoints and a clvl the Cellar accepts (docs/forkcheats.md; the CHEATED rule of docs/probes/test-characters.md applies: mechanics only), no Teleport skill allocated. Rig verbs as in docs/act2.md section "act2live" (`obj`, `clickobj`, `map`, `hunt`) and the exit verbs of X4 there.

| U to confirm | Steps | Expected |
|---|---|---|
| U1 pads need no skill | enter 74 via portal 298 (two clicks: open, travel), list objects of classes 192, 304, 305, 306 (`objectlist.py`), walk beside one pad, click it | position jumps to the twin; same on the second click; Teleport never learned |
| U2 pairing | for 10 pads of mixed classes record pad xy and landing xy, compare with `decomp66-units-summary` after a map seed read | landing within 2 subtiles of the same-class same-room pad |
| U3 non-192 pads are needed | pick a seed from the data (21, 24, 31, 34, 36 if the lab can set the map seed) and walk from the arrival toward the Summoner room | the walk reaches a gap that only a 304, 305 or 306 pad crosses; with 192 pads only the bot stops with `nav teleport pad: none usable` |
| U4 walk reach in the other 35 | take a seed with `walk 1`, record `map` (collision) of the route | the grid has a connected route of 520 to 690 steps; compare with `decomp66-reach-8conn.txt` steps |
| U5 journal before the kill | with the Summoner far away (or dead), click the journal | string 396, Canyon portal appears once (needs the player in the journal's room) |

## 6. Matrix cell updates (proposed text)

- `docs/act2.md` (Act 2 S1 / S2 / Y3 / Y4 rows): "Arcane Sanctuary: 61 maze rooms, same room positions every seed; arrival portal 298 and waypoint 402 in the centre room (V run, decomp66); pads are click-operated objects of classes 192, 304, 305, 306, twin = same class in the same room (V read `FUN_00581bf0`, V run 40 seeds); the Summoner is journal + (9, 9) subtiles in one of four end rooms; on foot from the portal in 35 of 40 seeds, pads of all four classes needed in 5 of 40 (V run, static collision)."
- `docs/research/act2-monster-fidelity-c-late-2026-12-05.md` C-row for area 74: "Arcane Sanctuary population from game.exe's own room pass: Hell Clan, Specter, Ghoul Lord and Arcane spires (class 371) plus the Summoner; the class list is the same in all three difficulties (V run, decomp66)."
- Bot pad rows (`docs/nav-transitions.md`, Arcane line): "teleporter pads inside are objects of one level, not a crossing: four classes 192 / 304 / 305 / 306, pairs by class and room (decomp66); the bot's `teleportPadClass` covers class 192 only (B1)."
- fidelity matrix Sanctuary row (if it exists): pad landing cell D1, one to two subtiles, I.

## 7. Dead ends and limits

- The Palace Cellar 3 side of the portal (its arrival spot in 54) was not run (`FUN_0053aec0`'s level-warp arrival is the already-oracled warp path, `sk_tele_spot.py warp`, not re-checked for this object).
- Collision is the static grid after the rooms are up (game.exe's `bring_up` in shuffled order, the order diff_drlg uses); a hero in play also meets monsters, doors and the 0x1000 unit bits the grid does not hold (U).
- The reach result says a path exists; it says nothing about the time a hero takes or the packs on it. Walking speed and pack cost were not modelled.
- The Summoner spawn is a preset room position; he teleports and moves in play (his think: decomp60).
- Class 371 (the Arcane spire) fixed monsters were counted, not decomposed (damage, range, AI): U.
- The d2d build used is a fork build (`build-heroless`), not upstream head: the level 74 differentials passed on it; upstream head not run.

## 8. Reproduce

```
tools/emu/d66_run.sh d66_units.py 1 40 OUT          # game.exe units of level 74 per seed
python3 tools/emu/d66_pairs.py OUT                   # pad pairs: 0 groups not of two
D66_STRICT=1 tools/emu/d66_run.sh d66_graph.py 1 40 OUT2   # reach; unset for 8-connected
tools/emu/d66_run.sh d66_padspot.py 1 10 OUT3        # FUN_0064e7b0 size 3 landing vs nearest_free
# data of these runs: docs/research/data/decomp66-*.txt
```

## 9. Missing glossary terms (for the report)

"Teleport pad" (an Arcane Sanctuary object, OperateFn 27, a click-operated pair), "pad twin", "island" (a connected walkable region of a level's collision grid).
