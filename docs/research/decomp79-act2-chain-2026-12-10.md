# decomp79: the Act 2 quest chain between the hop and Duriel, game.exe vs d2d vs bot (2026-12-10)

> status: current, 2026-12-10 (card decomp79, Sonnet; docs, `tools/emu/d79_*` and `docs/research/data/decomp79-*` only: no game, no Go change, no fork change, nothing pushed or posted). Extends [decomp63](decomp63-radament-2026-12-10.md) (Radament), [decomp64](decomp64-duriel-gate-2026-12-10.md) (the lair), [decomp65](decomp65-act2-staff-chain-2026-12-10.md) (Tainted Sun, parts), [decomp66](decomp66-arcane-summoner-2026-12-10.md) (the Sanctuary) and [decomp75](decomp75-hop-words-2026-12-10.md) (hop words), in the style of [decomp77](decomp77-act3-chain-2026-12-10.md). The rule of [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md) applies: each oracle starts at the real entry of the function whose behaviour is claimed, here the object dispatcher `FUN_00584420`, so the generic open prelude `FUN_00545850` runs before the chest function.

Tags: **V run** game.exe's own code under the emulator (upstream `tools/emu` checkout in the shared act1refresh scratch, game.exe 1.14d from the lab MPQ image; d2d side = fork build `build-heroless` for `drlg-dump`); **V read** disassembly (`disasm.py`); **S** an existing upstream trace (`docs/research/re/quests-act2.md`, `drlg.md` of that checkout); **D** tables read out of the MPQs (`mpq-cat`); **I** inferred; **U** unverified. Coordinates are level-relative subtiles; step counts are 8-connected cell steps on static collision (no objects, doors, monsters), as decomp77.

Two corrections to the brief, both D/V: the Cube chest is in Halls of the Dead **3** (level 60), not 2 (2 holds the waypoint); the Radament chain also has a **Horadric Scroll chest** in Sewers 3 (object 355) that the Staff does not need.

## 0. Answer

1. **Every chest, altar and tomb is fixed by data, and each is reachable on foot in 8 of 8 seeds** (V run, `decomp79-objects.txt`, `decomp79-reach.txt`). Object 355 (Horadric Scroll chest) only in Sewers 3 (49), 6 spots over 8 seeds, 96 to 400 steps from the one arrival tile; object 354 (Cube chest) only in Halls of the Dead 3 (60), 7 spots, 87 to 290 steps from its only tile; object 356 (Staff of Kings chest) only in Maggot Lair 3 (64), 5 spots, 113 to 427 steps from its only tile; object 149 (Tainted Sun altar) only in Claw Viper Temple 2 (61), the same spot (43,50) in every seed, 65 steps from the tile. Exactly one of each per seed; none in any other level compared. Radament and Fangskin are not preset units (no class 229 or 75 in any room unit list): they come from the population step (decomp63 V run for Radament).
2. **The true tomb is act +0x94, rolled once per game by `FUN_00642da0`, and it is the tomb that holds the orifice: 40 of 40 seeds** (V run: game.exe's own act builder printed `tombs A B`, and the orifice, object 152, is in level A and in no other tomb, every seed; the second value B, the "staff tomb", never held it). The 40 seeds spread 66:7, 67:5, 68:8, 69:8, 70:6, 71:4, 72:2. d2d's `roll_act2_tombs` gives the same pair in all 40 seeds (`diff_drlg.py` layout, 40 of 40) (V run both sides). From the tomb's only tile the orifice is 226 to 417 steps away (8 of 8, `decomp79-reach-tombs.txt`).
3. **The Staff chain needs no talk and no quest word, but it needs the Cube chest.** Staff = `msf` (Staff of Kings, Maggot Lair 3 chest) + `vip` (Viper Amulet, altar in Claw Viper 2) in the Cube (cubemain row `msf + vip -> hst`, 2 inputs, D). The orifice click needs only `hst` carried (S, `FUN_0059dc70`); placing removes the Staff and its parts and sets quest 10 bits 0 and 13 (S, `FUN_0059dd80`). No Cain, Radament, Summoner or Jerhyn word is read by the three chests (V run, section 2 Q4) or by the orifice (S).
4. **The part chests are once-only and ignore the open flag.** From the real dispatcher, 27 cases, **0 mismatches** (`decomp79-chest.txt`): a chest drops one part per player who (scroll 355) lacks word 10 bit 0 and bit 3, (shaft 356) lacks bit 0 and carries neither `msf` nor `hst`, (Cube 354) does not carry `box`; gold piles 5..9 (40 seed words: 5, 6, 7, 8, 9); a second click does nothing. A shut record (+9 = 0) changes nothing; with no record 9 in the game's list: gold only. The shaft is made identified (item flag 0x10 set, once per drop, V run). So a part left on the floor is never made again in that game.
5. **The Canyon of the Magi has no way in except the Summoner's journal portal** (and its waypoint once any visit activated it). Levels.txt Vis of 46 lists only the seven tombs (D, the dump below); no Act 2 neighbour lists 46; the journal read makes an object-60 portal to level 46 (S, `FUN_0059af50` string 396, `FUN_0056d130`). The bot has no step that walks through that portal (section 3, B1).
6. **d2d equals game.exe on every level of the chain compared here: 78 of 78** (13 levels x 6 kinds, 8 seeds: units, monsters, populated rooms, collision, object groups, layout) **and level 46 layout plus units 40 of 40** (`decomp79-diff.txt`). The chest rule and the quest records are equal by reading (S), not run on the d2d side. No d2d deviation proven, **no PR candidate**.
7. **Mandatory for the Act 3 gate:** the Cube chest, the shaft chest, the amulet altar (or its item), the Cube transmute, a visit to the Canyon (journal portal first), the orifice click with the Staff, the Duriel kill (decomp64), Tyrael's talk in the lair (bits 13 and 3: Act 3 open), then Jerhyn's line (bit 4) and Meshif's "Sail East" (decomp75). **Not mandatory:** Radament, Atma, the Book of Skill, the scroll chest, Cain, the Fangskin kill (altar needs no kill, decomp65), Drognan and the Arcane talks as such. The Summoner kill and the journal ARE mandatory the first time, because they open the Canyon (item 5).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Where are Radament's Lair, the scroll chest and the Book? | Sewers 3 = level 49 (levels.txt: 47 and 48 before it, waypoint in 48). Chest 355 (OperateFn 40, `FUN_00599c10`) drops `tr1`. The Book `ass ` drops at Radament's death (decomp63); Atma gives nothing | `decomp79-objects.txt`, upstream `quests-act2.md` | V run (chest, level), D, S |
| Q2 | Where is the Cube? | Chest 354 in Halls of the Dead 3 (60), reached from the waypoint in 57: one tile down to 60 (144 to 444 steps from the waypoint to that tile) | `decomp79-objects.txt`, levels.txt | V run, D |
| Q3 | Where are the parts of the Staff? | Shaft chest 356 in Maggot Lair 3 (64) (chain 62, 63, 64: 99 to 405 and 149 to 452 steps tile to tile); amulet altar 149 in Claw Viper 2 (61) (58 then 61: 219 to 364 steps in 58) | reach files | V run |
| Q4 | What do the three chests do? | Q2 of decomp77 applies: prelude `FUN_00545850` (mode 0 only), drop code set (`tr1 ` `msf ` `box `, unit +0xb8), record 9 lookup (`FUN_00543640`), the per-player count by `FUN_005537d0` with callbacks `599700` (scroll: word 10 bits 0 and 3 via `FUN_0065c310`), `599750` (shaft: bit 0, `msf`, `hst` via `FUN_00558110`), `5997c0` (Cube: `box`), drops one part per counted player (`FUN_00559a30`), shaft identify (`FUN_006280d0`, flag 0x10), Cube record counter +0x20 and byte +0x29, shaft counter +0x18 and byte +0x28, then the act chest's treasure (`FUN_00585b90`, edx 4) and gold: `5 + (quest seed word mod 5)` piles. The scroll chest counts but marks nothing | `599c10`, `599cf0`, `599df0`, `599700`, `599750`, `5997c0` | V run (27 cases, 0 mismatches), V read |
| Q5 | Which tomb is the true one and which function picks it? | `FUN_00642da0` (act 2 only, before the layout): two `rand(7)` rolls on the act seed, redrawn until they differ; the first + 66 is act +0x94 (the tomb with the orifice, the "boss tomb", rooms x3), the second + 66 is act +0x484 (rooms x2, what it holds is not read: U). `FUN_00642230` returns +0x94. The game sends it to the client as QuestSpecial 0xd so the client can mark it (S) | `decomp79-tombs.txt` + `decomp79-objects.txt`, upstream `drlg.md` ("Act 2's layout") | V run (40 seeds, orifice tomb = +0x94), S (the send) |
| Q6 | What does the click on the orifice need and make? | `hst` carried; then mode 1, panel, drag, the Staff and parts removed, quest 10 bits 0 and 13, a quest timer of 18 ticks of 20 frames (about 15 s) makes object 100 (portal to level 73) 13 subtiles left and 3 down of the orifice in mode 1, then 16 frames to mode 2 | upstream `quests-act2.md` (The Seven Tombs) | S (not run here) |
| Q7 | How does the hero get from the Sanctuary to the Canyon? | The Summoner's journal (object 357, OperateFn 42) is read: string 396 makes the object-60 portal to level 46 once; the journal's spot differs per seed ((11,446) and (866,431) in seeds 1 and 2; the Summoner's room is one of four, decomp66) | upstream `quests-act2.md`, `decomp79-waypoints.txt` | S, V run (object spots) |
| Q8 | Which waypoint objects exist in Act 2? | **Not one class**: Lut Gholein (40), Dry Hills (42), Far Oasis (43), Lost City (44) and Halls of the Dead 2 (57) hold class 156; Sewers 2 class **323**; Palace Cellar 1 class **288**; Canyon of the Magi and the Arcane Sanctuary class **402** (V run, 3 seeds, one per level, fixed spot per level: 17,147 / 104,103 / 178,178 / 449,449) | `decomp79-waypoints.txt` | V run |
| Q9 | Which NPC line writes which word, and which are mandatory? | Section 4 | upstream `quests-act2.md`, decomp63, decomp64, decomp75 | S, V run (decomp63/64/75) |
| Q10 | Is the Tainted Sun altar a quest gate? | Needs no kill and no talk: it gives `vip` once per player without it (S, decomp65 Q8); the altar spot is fixed, 65 steps from the level's only tile (V run) | `decomp79-reach.txt` | V run (spot), S (rule) |

## 2. Method and results

- **Levels, objects, reach** (`d79_units.py`, `d79_reach.py`, run by `d79_run.sh` in the upstream emu checkout): game.exe's DRLG builds each level per map seed 1..8 (units file: every room's units with room and subtile; reach file: the static collision after every room is up, 8-connected BFS from each tile and waypoint unit to each target). Levels 40..46, 47..49, 55..58, 60..64, 66..73. Object classes from `Objects.txt`: 149 altar, 152 orifice, 354 / 355 / 356 chests, 100 lair portal, 156 / 288 / 323 / 402 waypoints, 357 journal, 298 Sanctuary portal. Tombs: seeds 9..40 for levels 66..72 (a second units run), 1..8 above.
- **The tomb roll** (`d79_tombs.py`, `drlg.layout_dump`, seeds 1..40): game.exe's act builder (`FUN_006194a0`, which runs `FUN_00642da0`) and the act's +0x94 and +0x484 read back.
- **Chests** (`d79_chest.py`, `d79_chest_run.sh`, about 1 minute): decomp74 rig, dispatcher `FUN_00584420` with the real objects.txt rows 354 / 355 / 356 (OperateFn indices 39 / 40 / 41), real record lookup, real per-player walk, real callbacks; python tables stand in for `FUN_00558110` (carries) and `FUN_0065c310` (word bits), `FUN_00559a30` (drop, recorded with the unit's drop code), `FUN_006280d0` (identify, recorded), `FUN_00585970` (gold) and `FUN_00585b90` (treasure class). Cases per chest: alone, carries the part, carries another part, word 10 bit 0, word 10 bit 3, two players, two players one with the part or the bit, no record, shut record, then a second operate on the same object. Rule check inside the script; last line `# mismatches 0` (the first run had 3: my own check expected no gold with no record, the game makes gold anyway; fixed in the check, the game side unchanged).
- **d2d vs game.exe** (`d79_diff.sh`, `diff_drlg.py` of the upstream checkout): levels 49 57 60 61 64 66..72 73, seeds 1..8, kinds units, monsters, collision, objgroups, layout (78 of 78); level 46 seeds 1..40 kinds layout and units (the layout kind carries the `tombs A B` line on both sides).
- Not run: any quest function beyond the chest functions (orifice, altar, journal, Tyrael), the monsters, any d2d binary beyond `drlg-dump`, any live game.

## 3. Bot findings (described, not changed), ranked

| B | Finding | File:line | Tag |
|---|---|---|---|
| **B1** | **The Canyon is never opened.** The Canyon of the Magi has no walk-in neighbour (D) and no waypoint use before a first visit. `summonerNodes` kills the Summoner, touches the journal (the step is `Optional`), goes home and talks to Atma; no node enters the portal the journal makes. `durielNodes` and `staffNodes` then call `StepWaypoint(Canyon)` and `StepTravelA2(Canyon)`; the navtable row 40 to 46 is a waypoint, 74 to 46 has no row (`act2.json`). The lab drills used the waypoints cheat (`docs/act2.md` Y5, W2: "the Canyon was only reachable by waypoint"), so the gap never showed in a drill. In an earned run the first Canyon visit would fail at `wp-canyon`/`to-canyon` and the stall recovery (teleport toward, clear around) cannot cross a level with no link. A Group 1 fix is one node after the journal: take the object-60 portal to level 46 (the adapter already has `objLeave` and class 60: `"Tristram portal"` in `objSpecs`), which also activates the waypoint | `internal/task/act2.go:356..373` (summonerNodes, `journal.Optional` at `:363`), `:396..406` (durielNodes), `:319..321` (staffNodes), `internal/nav/transitions/act2.json` (rows 40 to 46, 54 to 74, 74 to 54 only), `internal/nav/act2hints.go:7..14`, `cmd/d2bot/objects.go:94..109` | V read, D (Vis), S (portal rule), I (the consequence), U (no run) |
| **B2** | **The tomb scan restarts at 66 and pays up to 4 minutes per wrong tomb.** `findTrueTomb` loops `66..72` on every attempt, forgets the tombs it rejected, and in each wrong tomb runs `explore` (up to 4 minutes, `ErrExplored` ends it earlier) because `hasOrifice` is false until the chamber's room is built (the preset list holds built rooms only on the d2d backend, `objects.go` comment at `find`). The orifice tomb is index 0..6 with 7/5/8/8/6/4/2 of 40 seeds (V run): in 20 of 40 seeds it is 69..72, i.e. 3 to 6 wrong tombs, 12 to 24 minutes of exploring against a step budget of 10 minutes (`place.Budget`). A retry starts again at tomb 66. The true tomb is knowable at once: act +0x94, which game.exe's own roll sets equal to the orifice tomb in 40 of 40 seeds (V run), and the repo already has a memory reader for it (`d2.StaffTombLevel`, game.exe backend, V live 69 on 2026-10-29, `docs/act2.md` H1; whether the d2d backend offers it is U) but `toTrueTomb` never calls it | `cmd/d2bot/tombscan.go:15..48`, `cmd/d2bot/objects.go:712..775`, `internal/task/act2.go:316`, `:399`, `internal/d2/tomb.go:7..12` | V read, V run (the roll), I (minutes), U (live timing) |
| **B3** | **`openAndTake` clicks first.** After a click that opened a chest whose PickUp then failed (monster interrupt, item not yet streamed), the retry clicks again: the chest is in mode 1, the click does nothing (V run, second operate inert in all 27 cases) and the part lies on the floor unpicked. Applies to the scroll, Cube and shaft chests and the altar. `StepStandPickUp` already does the right order | `internal/task/act2.go:241..252`, `internal/task/steps.go:72..90` | V run (rule), V read |
| **B4** | **Duriel's door appears 15 seconds after the placement.** The adapter sleeps 1.2 s after placing and returns; the next step `duriel-door` calls `find` for class 100, which is no preset (the quest clock makes it, S) and is not there yet: `findNear` makes 3 looks, then `exploreForObject` walks off up to 100 s per slice, 12 minutes in all. The portal stands 13 subtiles left and 3 down of the orifice (S), so a short wait beside the orifice would do | `cmd/d2bot/objects.go:208`, `:300..330`, `internal/task/act2.go:386`, `:402..410` | S (timer), I (the walk), U |
| **B5** | **The Horadric Staff is locked on Radament by data; the game has no such rule.** `horadric_staff` requires `radament` (`act2.json`); the knob `quests.staffNeedsRadament` (default 1) is the only switch. The three chests read no record 8 (V run) and the orifice reads `hst` only (S). The decision that removes it is already in the gates synthesis (A38, ADOPT-PRIOR-ART): a Group 1 candidate is the knob default 0 | `data/questboard/act2.json` (horadric_staff `requires`), `internal/bot/questauto.go:69..74`, `docs/knobs.md:631` | V run (chests), S, decided elsewhere |
| **B6** | **Duriel needs a tap.** `seven_tombs` is `autoStart never` (hazard) and `requires summoner`; an earned run that must pass Duriel unattended stops at a Needs-you row. A design gate, not a defect; listed because tonight's earned-run plan must expect it | `data/questboard/act2.json` (seven_tombs), `docs/questboard.md:33` | V read |
| **B7** | **The Arcane waypoint constant is wrong.** `ObjWaypointArcane = 323 // U`: 323 is the Sewers 2 waypoint; Sanctuary and Canyon are 402 (Q8). Used only by the legacy quest layer, so no effect on the task layer | `internal/quest/act2.go:65`, `:169` | V run |
| **B8** | **The `staffPlaced` word reading may pass early.** The comment says the Staff quest word is done at the Cain hand-in; the game sets bit 0 only at the orifice (S, `FUN_0059dd80`) and Cain's 339 sets "shown" bits. `staffPlaced` counts `Stage >= Done`, which the test above feeds as Done with the Staff still in the pack (`onward` guards the canyon steps). If the reader's Done were bit 0 of word 10 the comment is wrong; if it is another bit, the mapping is. Not decoded here | `internal/task/act2.go:386..392`, `internal/task/act2_test.go:381..399`, `internal/saves/progress.go:51` | V read, U |
| B9 | Already known and still true: Radament's level floors (decomp63 B1), Fangskin "kill" as a handler step (decomp65 B4), the board's "no Teleport 28" Summoner gate and the pad class gap (decomp66 B1, B4) | | decomp63, 65, 66 |

Held branches: `agent/durfix` and `agent/radfix` are on main (merge commits `e37954beb`, `555b8fc84`); both are comment-only fixes (their cards say no behaviour change), so none of B1..B8 is in them.

### Ranked bot risks for the earned Act 2 run (bot-only fixes; Group 1 candidates)

1. **B1 (Canyon never opened).** Stops the chain at the Staff placement for every hero that did not cheat waypoints; one node. Mandatory by the game's own rule (item 5 of the answer).
2. **B2 (tomb scan).** Half the seeds need 3 to 6 wrong tombs; the budget is 10 minutes and each retry restarts at 66. Fix: read the act's tomb (`d2.StaffTombLevel`) or remember rejected tombs per game.
3. **B3 (click before look).** A rare but unrecoverable loss of a part in that game; reorder pick-then-click as `StepStandPickUp` does.
4. **B4 (door timing).** Wasted minutes at worst; a short wait for object 100 beside the orifice.
5. **B5 (Radament lock).** Policy; flip the knob default (decision A38).
6. **B6 (Duriel is `never`).** Expected stop; plan for it.
7. **B8, B7.** Reading checks and a wrong constant in a legacy layer.

### What tonight's earned runs cannot reach yet

Seeds 2800, 3800 and 3801 on the M4 are Act 1 only so far: **none of B1..B8 can occur** until a run hops to Act 2 (the hop words are decomp75's). B1 and B2 sit behind the Summoner (clvl 28 without Teleport, `internal/task/act2.go:366`) and the Staff, so they are the last Act 2 findings a run would meet; B3 and B5 come first (Radament, Cube, shaft). The first thing an Act 2 arrival meets is not in this doc (the hop, decomp67/75).

## 4. Who gives what, and what is mandatory (NPCs and words)

| NPC / object | Gives or writes | Mandatory for the Act 3 gate? | Tag |
|---|---|---|---|
| Atma 304 / 334 | word 9: 304 starts (state 2, bit 2); 334 with bit 1 closes (bit 0 set, bit 1 cleared); no item, no XP; the Book of Skill drops at Radament's death (word 9 bits 13, 1, 5), +1 skill point when read (stat 5) | no (the skill point is the reward) | V run decomp63, S |
| Radament's think | state 3 and bits 3 or 4 at his first think in level 49 | no | V run decomp63 |
| Cain 335..339 | "shown" bits of word 10 (3, 4, 5, 6, 10), reward flag; takes the scroll, Cube, shaft, Staff to log them; never places the Staff | no | S |
| chests 354 / 355 / 356, altar 149 | items only; no bit written by any of them (chests V run) | the Cube chest, the shaft chest and the amulet (altar or item): yes | V run, S |
| Cube transmute `msf + vip -> hst` | bit 11 of word 10 ("staff made", `FUN_0059e5c0`), also opens the palace guard | yes | D, S |
| Drognan 373 / Jerhyn 377 | Arcane Sanctuary record (word 12): the guard of the palace stands aside after 373, or after word 11 done or word 10 done | no (the altar's thanks line or the Staff opens it too) | S |
| Summoner kill, journal 357 | word 13 bits 13, 1 at the kill; the journal reads 396, bits 13, 1, 0 of word 12 and the portal to level 46 | **yes the first time** (item 5) | S, D |
| orifice 152 | word 10 bits 0 and 13; portal object 100 about 15 s later | yes | S |
| Duriel kill | word 14 state 3, bit 5 for players in level 73 | yes | V run decomp64 (spawn), V read (death) |
| Tyrael 302 | word 14 bits 13 and 3 (Act 3 open) and a town portal | yes | V read decomp64 |
| Jerhyn 430 / 442, Meshif 450 | bit 4 (Jerhyn's reward line), bit 0 (Meshif "Sail East") | Meshif's boat is the hop; Jerhyn's line must come first or the boat row is not offered (decomp75 Q1..Q4) | S, decomp75 |
| Fara, Lysander, Greiz, Elzix, Geglash, Warriv | thanks lines and shops; Greiz hires the mercenary (the bot's `QMercAct2`) | no | S |

## 5. Deviations d2d vs game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Level data of 49 57 60 61 64 66..72 73 (8 seeds) and 46 (40 seeds): units, monsters, collision, object groups, layout, the tomb roll. Not a deviation; recorded so the spots, counts and reach results transfer to d2d | V run both sides | Exists and clean: `tools/emu/d79_diff.sh 1 8 OUT 49 57 60 61 64 66 67 68 69 70 71 72 73` and `D68_KINDS="layout units" tools/emu/d79_diff.sh 1 40 OUT 46` (needs a build dir with `drlg-dump` and `mpq-cat`) |
| D2 | The three part chests. game.exe: Q4. d2d (upstream `a2q2.cpp` as read in `quests-act2.md`): same rule by reading (a part per player who wants it; shaft identified; Cube only when none carried; gold from the quest seed) | V run game side, S d2d side (not run) | Buildable: a d2d test opening the three chest classes with one and two players and the part, the Staff or the bits in the pack; oracle `decomp79-chest.txt`. Open: whether d2d's carried-item walk counts the cursor and stash as `FUN_00558110` does |
| D3 | The orifice, the 18-tick portal timer, the Tainted Sun altar, the journal and its portal: read upstream, d2d ports them (S, "checked live 2026-10-11"); neither side run here | V read, S | Buildable on the decomp74 rig: dispatcher on class 152 with `hst` carried, then `FUN_005852e0` action 3, `FUN_0059dd80`, and the quest timer `FUN_0059d870` stepped by the 20-frame counter; oracle: the made object's class and mode and the position offset (13 left, 3 down). Not built |
| D4 | What the second tomb roll (+0x484, rooms x2) is for. game.exe makes it; d2d names it `staff_tomb`; neither side's consumer is known to me | U | read the callers of `FUN_00642230`-like getters for +0x484; not done |

No D is a proven deviation, so there is no fix and no before / after count: **no PR candidate**.

## 6. Drill recipe for the fork verbs (nothing was run)

Lab binary and verbs: `docs/forkdbg.md`, `docs/d2d-fork.md`, `docs/forkcheats.md`; one hidden slot, a throwaway character, no `waypoints all` (that cheat hid B1); the CHEATED rule of `docs/probes/test-characters.md` applies (mechanics only).

| U to confirm | Steps | Expected |
|---|---|---|
| U1 chests | `debug goto 49`, `60`, `64` in turn; `debug objects` for class 355 / 354 / 356; click each once, `dump items` on the ground; click again | one part and 5 to 9 gold piles; second click nothing; the shaft identified |
| U2 B3 | click a chest, interrupt the pick-up (a monster in the way), click again | nothing drops the second time |
| U3 B1 | earned character past the Summoner, no waypoint cheat: read the journal, `debug objects` for class 60 in level 74, walk through, open the waypoint panel | portal to 46; Canyon waypoint now active; without the walk `TakeWaypoint(46)` fails |
| U4 tomb | in the Canyon read `StaffTombLevel`; `debug goto` each tomb 66..72 and list class 152 | the hint level is the one with the orifice (V run says 40 of 40) |
| U5 B4 | place the Staff, time until class 100 appears beside the orifice | about 15 s (361 to 380 frames), mode 1 then 2 |
| U6 waypoints | `debug goto 48`, `46`, `52`, `74`: `debug objects` for the waypoint class | 323, 402, 288, 402 |
| U7 NPC words | after the kill read word 9, 12, 13, 14 (quest verb) before and after each talk of section 4 | as the table |

## 7. Matrix cell updates (proposed text for `docs/act2.md` and `docs/research/act2-validation-plan-2026-12-09.md`)

- Radament's Lair / Horadric Staff: "scroll chest 355 in Sewers 3 (49), Cube chest 354 in Halls of the Dead 3 (60), shaft chest 356 in Maggot Lair 3 (64), altar 149 in Claw Viper 2 (61): one each in every seed, reachable on foot 8 of 8 (V run decomp79); a chest drops one part per qualifying player and is inert afterwards (27 cases, 0 mismatches)."
- Tal Rasha's tombs: "the orifice is in act +0x94 (`FUN_00642da0`, first of two `rand(7)` rolls, redrawn until different): 40 of 40 seeds, d2d's roll equal 40 of 40 (V run both sides); 226 to 417 steps from the tomb's tile."
- Canyon of the Magi: "reachable only by the Summoner's journal portal until a visit activates its waypoint (class 402); Vis lists only the tombs (D)."
- Waypoint classes: "Act 2 waypoints are classes 156 (town, 43, 44, 57), 323 (48), 288 (52), 402 (46, 74) (V run decomp79)."

## 8. Dead ends and limits

- Reach is static collision for 8 seeds (tomb reach: in seeds 1..8 the orifice sat in levels 66..70, so the distance in tombs 71 and 72 is not measured); levels 40..46 outdoor reach only gives tile-to-tile steps, not the exits between levels. Doors, monsters, the Sewers lever-like blockers: none read.
- The Sanctuary (74) unit counts are decomp66's; here only the journal, portal and waypoint object spots of 3 seeds.
- The orifice, altar, journal, Tyrael and Jerhyn functions were read upstream (S) and not run; the first oracle try of the chests failed my own rule check (no record, gold), not the game.
- The d2d side of the quest functions was not run (no d2d binary but `drlg-dump`).
- Time estimates in B2 and B4 (minutes) are inferences from the explore budget, not measured.

## 9. Reproduction

- `tools/emu/d79_chest_run.sh OUT` (about 1 minute): 27 chest cases and the gold sweep; last line `# mismatches 0`.
- `tools/emu/d79_run.sh d79_units.py 1 8 OUT 47 48 49 56 57 58 60 61 62 63 64 66 67 68 69 70 71 72 73`; `tools/emu/d79_run.sh d79_reach.py 1 8 OUT <same levels>`; `tools/emu/d79_run.sh d79_tombs.py 1 40 OUT`; tomb levels 9..40 with `d79_units.py 9 40 OUT 66 67 68 69 70 71 72`.
- `D2_BUILD=<dir with tools/drlg-dump and tools/mpq-cat> tools/emu/d79_diff.sh 1 8 OUT 49 57 60 61 64 66 67 68 69 70 71 72 73`.
- Data copies: `docs/research/data/decomp79-chest.txt`, `-objects.txt`, `-waypoints.txt`, `-tombs.txt`, `-reach.txt`, `-reach-tombs.txt`, `-reach-outdoor.txt`, `-diff.txt`.
- Not run: any live game, any d2d binary beyond `drlg-dump`, any Go test.

## 10. Report lines

Glossary: "quest seed" (`FUN_005438b0`) and "boss tomb / staff tomb" (act +0x94 / +0x484) have no GLOSSARY entry (proposal only).
