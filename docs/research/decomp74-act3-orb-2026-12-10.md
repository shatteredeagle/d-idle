# decomp74: the Act 3 orb, the Council's death slot and the Durance stairs, run from game.exe's real code (2026-12-10)

> status: current, 2026-12-10 (card decomp74, Sonnet; docs and tools/emu only: no game, no Go change, no fork change, nothing pushed or posted). Turns the read-only items of [decomp68](decomp68-act3-2026-12-10.md) (Q6, Q7, Q8, D3, B1, B2, B5) into V run, with the method of [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md) (the oracle starts at the real entry, with the calls before it) and the rig of [decomp72](decomp72-act5-verify-2026-12-10.md) / [decomp62](decomp62-mephisto-portal-2026-12-10.md).

Tags: **V run** game.exe 1.14d (sha256 6310...adaaf) code run under the emulator on the worker host and compared with the rule read from the disassembly (`tools/emu/dc22_dis.py`); **V read** disassembly only; **V read d2d** d2d source (fork checkout, rebase 2026-12-08); **D** MPQ table (`tools/emu/am_env.sh table NAME`); **S** upstream proof; **I** inferred; **U** unverified.

## 0. Verdicts

| Claim of decomp68 | Verdict | In one line |
|---|---|---|
| Orb breaks on the second operate with Khalim's Will as the weapon, no Council kill needed | **CONFIRMED (V run, 120 cases, 0 differ)** | Operate is counted only in object mode 0, with the **current** weapon being `qf2` in either arm, and with **nothing on the cursor**. The Council counter and the record's open flag are not read. A refused click is unit event 0x13. |
| The flail drops at the first Council death only | **CONFIRMED and sharpened (V run, 96 cases, 0 differ)** | The first death of a record-bound unit drops `qf1` once per player who needs one; the second drops `box` per player; the order of the three leaders does not matter. Two sharpenings: the orb monster (class 366) shares the slot and is skipped; if **nobody** needs a flail the first death drops nothing and the flail round **stays open** (the Cube never comes). |
| Stairs 386 operable only in mode 2, the mist lands first | **CONFIRMED for the gate and the last step (V run), U for the flight** | Modes 0 and 1: nothing, no message (V run). The mist's hit (`FUN_005abee0`) puts it in mode 1 and queues mode 2 **9 frames** later (V run). The flight of the mist is not run: d2d's number is about 210 frames (I). |
| Bot: click loop, dead class-347 script, stairs | **B1/B2/B3** | The loop is **correct** (2 clicks, no third). The 347 script is **dead and costs about 95 s** per Council run. The bot **never clicks object 386** and never waits for mode 2. |

**No PR candidate** (section 4): two d2d deviations (D1, D2) are proven only against the game.exe side; no d2d-side harness exists.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | How is the orb operated? | The click goes through the object dispatcher `FUN_00584420` (stdcall: unit type 2, unit id, out flag; `ecx` game, `edx` player): the player's inventory cursor is read first (`FUN_0063c1e0` = inventory +0x20): **any item on the cursor ends the call** (returns 0, no message) unless the object class is 0x10b; then the object's `objects.txt` row byte +0x1b3 (OperateFn index) selects the table slot at `0x732d18`; the call is `call eax` at `0x58450e` with a context `{game, object, player, reach, class}`. Row 404: index **53** -> `FUN_005bb980` (read from the booted table, not assumed); row 386: index **50** -> `FUN_00582180`. | `0x584420..0x584516` | V read, V run |
| Q2 | What does `FUN_005bb980` need? | (a) the orb's mode 0 (`[obj+0x10]`; any other mode returns at once, `0x5bb98f`); (b) the player's current weapon: `FUN_0063bef0(inventory)` returns the item whose unit id equals inventory +0x1c ("current weapon id") among body-grid items +0x14 (slot found first) and +0x10, of item type 0x2d (`FUN_00629bb0`); (c) its code `FUN_00628590` is `qf2 ` (0x20326671), else `FUN_00553380(player, 0x13)` and no count. A valid click adds 1 to record 0x13 data +0x38; at 2 the break runs. Nothing else is read: not the Council counter (data +0x34), not the record's open flag, not any hero level. | `0x5bb980..0x5bbb65` | V read, V run |
| Q3 | What does the break do? | Word 0x12 bits 0 and 13 (the operator's difficulty), the Will taken from the pack (`FUN_00544160`, code `qf2 `), word 0x15 bit 0 if bit 4 was set, **the orb monster killed** (`FUN_00552f60` for the id at data +0x2c, then `FUN_005ddfc0`, `FUN_005dfee0`: the mist), the orb to mode 1 with an event **29 frames** later (objects.txt row 404 FrameCnt1 = 29, `FUN_005417d0`), data +0xc = 1, the record's chain slot `FUN_005bb410` and the party walk `FUN_00540510` with `FUN_005bb850`. A third click returns at once (mode 1). | same | V run (modes, counts, bits, take, kill, event delta 29), V read (the party walk is logged, not run) |
| Q4 | Which weapon states count? | Run over: no weapon, `qf2` right arm / left arm current, `qf2` equipped but another weapon current, `qf2` only in the pack, `qf1` (the Flail), an axe, `qf2` on the cursor, any item on the cursor. Only "`qf2` in an arm **and** its id is the inventory's current-weapon id **and** the cursor is empty" counts. A weapon-swap set is a different id: `qf2` in the other set does not count. | `d74_orb.py orb` | V run |
| Q5 | The Council's death slot | Record 0x13 slot +0xc0 = `FUN_005bbc00`, called by the monster-died event `FUN_00543a30` for each record in the dying unit's list (+0x74). Order of tests: (1) the dying unit is class **0x16e (366, the orb monster)**: set flag 0x20000 on it and **return** (no drop, no count); (2) while neither drop is done (data +0xd and +0xe both 0) the players are recounted with `FUN_005537d0` + `FUN_005bb7b0` into data +0x3c (need a flail: the player has no word 0x12 bit 0, no `qf1`, no `qf2`) and +0x40 (need a Cube: no `box`), only for players on an Act 3 level (`FUN_006427f0` = 2); (3) data +0xd == 0: the unit's drop code is set to `qf1 ` **always**, then `FUN_00559a30` runs once per player counted in +0x3c; **if at least one drop landed**, +0xd = 1; (4) else data +0xe == 0: +0xe = 1, code `box `, one drop per +0x40; (5) otherwise nothing; (6) **then**, only if the record is open (+9) and the counter data +0x34 > 0, the counter counts down and at 0 the record ends (state 6, or 7 when the orb is broken, the marks callbacks). | `0x5bbc00..0x5bbe14` | V read, V run |
| Q6 | Does the order of the leaders matter? | No. Four orders of the classes 345, 345, 346 (345/345/346, 346/345/345, 345/346/345, 345/346/345 with the other 345 first) give the same drops: first death `qf1` x players, second `box` x players, third nothing; the slot reads no class but 366. The orb monster dying in any slot of the order changes nothing. Which units carry record 0x13 (the three bound leaders only, or also their company) is S (decomp68 Q5: superuniques 26, 27, 29 bound), not run here (U). | `d74_orb.py council` | V run (the slot), S (the bind) |
| Q7 | The stairs | InitFn 53 = `FUN_005bbb70`: mode 2 when record 0x13 data +0xc is set, else the object keeps mode 0 (V run: broken 0 -> mode 0, broken 1 -> mode 2). OperateFn 50 = `FUN_00582180`: mode 2 only, then `FUN_00581f60` (the warp tile of the room); modes 0 and 1: returns 0, **no message, no event** (V run, `warp_use` 0, 0, 1). objects.txt 386: SizeX 10, SizeY 6, HasCollision0..5 = 1 (solid in every listed mode), Selectable2 only, OperateRange 5, FrameCnt1 9 (D). | `0x5bbb70`, `0x582180`, `0x581f60` | V run, D |
| Q8 | The step from the break to mode 2 | The orb monster's death (`FUN_005dfee0`) sends missile 368 `orbmist` (Vel 2, Range 400, hit function 35 = `FUN_005abee0`) to object 386. The hit (`FUN_005abee0` on the target found by `FUN_0064a730`): if the object is in mode 0 it sets mode 1 and queues event kind 1 at now + FrameCnt1 (9); the event handler `FUN_00581490` sets mode 2 (`[row+0x141]` selectable, true for 386). Run: hit -> mode 1, event at +9 frames, handler -> mode 2. The **flight** of the mist (orb at (136,91), stairs at (154,83): 19.7 subtiles) is not run: with d2d's own rule (velocity `(2 << 8) * 75 / 100` = 384, 384 / 4096 subtile per frame = 0.094) it is about **210 frames (8.4 s)**, so the stairs take **about 219 frames (8.8 s)** from the second click (I; d2d `World::orb_mist`, `objects.cpp:1155`). | `0x5abee0`, `0x581490`; `d74_orb.py mist` | V run (hit, +9, mode 2), I (flight), D (row values) |
| Q9 | Who casts the Hydra "of Mephisto"? | Not Mephisto: MonStats row 242 has Skill1..6 PrimeLightning, PrimeBolt, PrimePoisonNova, MephistoMissile, MephFrostNova, Blizzard (no Hydra, no summon). Rows 345, 346, 347 (`councilmember1/2/3`, AI HighPriest) have Skill1 **Hydra** (skill id 62, mode S1, level 2 / 3 / 4) and Skill2 ZakarumHeal. Durance of Hate 3, difficulty Normal, seed 1, game.exe's room population (rerun here, `d68_mon.sh 102 0 1 1`): class 346 x1 at (88,24), class 347 x4 at (137,73), (134,74), (134,72), (101,125), class 134 vampires, 401 spirits x6 at (53,48) (63,63) (63,78) (83,53) (53,83) (83,83), Mephisto 242 (superunique 22) at (40,65). Travincal (same run): orb monster 366 at (136,91), class 345 x3 at (156,98) (157,101) (153,98) and 345 x1 at (130,117), class 346 x3 at (138,101) (137,104) (140,98); no 347. So the Hydras in Durance 3 are cast by the five Council Members 346 / 347 spread over the level, not at Mephisto's spot. The think function of the HighPriest AI was not run: that it casts Skill1 at a corner five from the target is S (decomp68 Q12). | `monstats` table, `d68_mon.sh` | D, V run (population seed 1 Normal), S (the AI) |

## 2. Evidence

All runs: `tools/emu/d74_run.sh OUTDIR` (section 8; about 40 s on a loaded box). The rig is decomp62's (`d62_mephisto_death.Rig`) with the real tables booted (`skill_tips.boot`), so the object row (`FUN_00640e90`), the item classes and codes (`FUN_006335f0`) and the item-type test (`FUN_00629bb0`) are the game's own; only the rig's single fake object row is restored to the native lookup.

Hooked as infrastructure (not part of any claim): bit test and set `0x65c310 / 0x65c360` (a python set, the claim being which bits), unit to player data `0x6221a0` (a 0x100 byte block so +0x4c reads zero: a first run with the 0x40 byte block read garbage there and refused every click, a rig bug found and fixed), unit lookup `0x552f60`, room and level `0x620bb0 / 0x61a1b0`, mode set `0x624690` (recorded and written to the unit so a later click sees it), event add `0x5417d0` (recorded), drop `0x559a30`, take-item `0x544160`, "player carries code" `0x558110`, kill and mist `0x5ddfc0 / 0x5dfee0`, party walk `0x540510`, party id `0x554630` (solo, 0xffff), unit event `0x553380`, the per-player last-death marks `0x5bae20 / 0x5bb6c0 / 0x5bb710 / 0x5bb770 / 0x5baf70` (logged, not run: they walk rooms), the warp use `0x581f60` and room flag `0x61aed0`.

Native: the dispatcher `0x584420`, the orb operate `0x5bb980`, the stairs init and operate `0x5bbb70 / 0x582180`, the death dispatcher `0x543a30`, the death slot `0x5bbc00`, the per-player walk `0x5537d0` with `0x5bb7b0`, the weapon search `0x63bef0`, the item code `0x628590`, the item type test `0x629bb0`, the record lookup `0x543640`, the chain slot `0x5bb410`, the mist hit `0x5abee0` and the event handler `0x581490`.

Not entered: the wrapper `FUN_00584540` (the caller of the dispatcher for the C->S interact packet) runs a reach test `FUN_00623660` (distance of player to object by the object's OperateRange: 2 for the orb, 5 for the stairs, D) before it; not run (U): what the bot's click needs is the walk-in, which is the adapter's.

### 2.1 Orb (`d74_orb.py orb`, 120 lines)

Case grid: 10 weapon states x 1, 2, 3 operates x Council counter 3 or 0 x record open 1 or 0. For each operate a line: hit counter, orb mode, unit events, takes, kills (+ mist, + broken flag), bits set, event frame deltas. Rule written from the disassembly (Q1, Q2): **0 mismatches**, and the OperateFn index of row 404 is 53 in every case. Representative lines:

```
qf2 right arm, current | operates 3 council_left 3 record_open 1 | fn_idx 53 | [cnt 1 mode 0 cue [] take 0 kill 0+mist0+broken0 bits [] ev []] ; [cnt 2 mode 1 cue [] take 1 kill 1+mist1+broken1 bits [(18, 0), (18, 13)] ev [29]] ; [cnt 2 mode 1 cue [] take 0 kill 0+mist0+broken0 bits [] ev []]
qf2 left arm, current  | same result as the right arm
qf2 right arm, current | council_left 0 record_open 0 | the same line (the Council counter and the open flag are not read)
none / hax / qf1 current, qf2 only in the pack, qf2 equipped but another weapon current | [cnt 0 mode 0 cue [19] ...] each click (unit event 0x13)
any item on the cursor | [cnt 0 mode 0 cue [] ...] silent: the dispatcher returned before the object function
```

### 2.2 Council death (`d74_orb.py council`, 96 lines)

Orders of deaths: the three leaders in four orders, with the orb monster (class 366) dying first, second or third of four, and three class 347 units. Players: one who needs both items; one who has `qf1`; one who has `qf2`; one with word 0x12 bit 0; two players (both need); two where one has `qf1`. Record open 1 or 0. **0 mismatches** against the rule of Q5. Representative lines (copies = drops):

```
C346+A345+B345 | needs        open1 | C346: qf1 x1 flail_done 1 members_left 2 ; A345: box x1 cube_done 1 members_left 1 ; B345: x0 members_left 0 | state [6]
A345+ORB+B345+C346 | needs    open1 | A345: qf1 x1 ; ORB: x0 (no change) ; B345: box x1 ; C346: x0 | state [6]
C346+A345+B345 | has_flail    open1 | all three: code 'qf1', x0, flail_done 0, cube_done 0 (the flail round never closes: no Cube) | state [6]
C346+A345+B345 | two_players  open1 | qf1 x2 ; box x2 ; none
C346+A345+B345 | two_one_has  open1 | qf1 x1 (only the player who needs one) ; box x2 (both lack a Cube) ; none
any order      | needs        open0 | the same drops, members_left stays 3, state never set (the open flag gates the countdown only)
```

### 2.3 Stairs and mist (`d74_orb.py stairs`, `mist`)

```
init: broken 0 -> mode 0 | fn_idx 50          init: broken 1 -> mode 2 | fn_idx 50
operate in mode 0 -> modes_set [] cues [] events [] warp_use 0
operate in mode 1 -> modes_set [] cues [] events [] warp_use 0
operate in mode 2 -> modes_set [] cues [] events [] warp_use 1
objects.txt 386: FrameCnt1 9, row +0x141 1
hit: mode now 1, modes set [1], events (kind, frames after now) [(1, 9)]       event handler: mode now 2
```

## 3. d2d against game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Flail round closes: game.exe sets the flail round done (data +0xd) **only when a drop landed**, so with nobody needing a flail at the first death the round stays open for every later death and the Cube round (data +0xe) never starts. d2d `BlackenedTempleQuest::council_died` (`quests_act3.hpp:711`): `if (!flail_dropped) { flail_dropped = true; flail_round }` at the first counted death regardless of need, so the **second** death opens a Cube round (`wants_cube`: Act 3, no Cube in the pack). Different only when every player in the game already holds `qf1`, `qf2` or word 0x12 bit 0 at the first death and some player lacks a Cube; no hero of the bot's chain is in that state (the flail comes from this very drop) | V run (game), V read d2d | Game side exists (`d74_orb.py council`, case `has_flail` / `has_will` / `word12bit0`). d2d side: a unit test (or a `test_game` option as the belt-pickup harness has) that feeds `council_died` with the same sequence and need counts; oracle: the `(code, copies)` per death of `council.txt`. Not built; no PR rests on it |
| D2 | A click on the orb or any object with an item on the cursor: game.exe's dispatcher returns before the object function (no count, no message, `0x58448e..0x5844a2`). d2d `act3_operate` / `objects.cpp:423..471` checks no cursor (read: no mention of a cursor in `objects.cpp`) | V run (game), V read d2d (absence) | Game side exists (the `qf2 current, any item on the cursor` case). d2d side: operate the orb with an item on the cursor in a unit test; not built |
| D3 | The orb's own FrameCnt1 event (29 frames after the break, `FUN_005bb980`) and the stairs' mode 2 event (9 frames after the mist's hit): d2d queues the mist's end at `sent.dies` and the 9 frame step through `slime_doors_on` (`objects.cpp:816..830`, `to_mode(1)` for the orb at `:447`). Equal by reading; the orb's 29 frame event is not modelled by d2d (the orb mode is set to 1 and stays, the event of row 404 FrameCnt1 has no consumer read here) | V run (game events), V read d2d | The game events are in `orb.txt` and `mist.txt`; the d2d side needs the mode-1 -> mode-2 frame of the orb and of 386 read off the object list; the mist's flight needs the missile harness (`tools/emu` missile differentials) fed `orbmist` from (136,91) to the marker at (154,83) |
| D4 | The mist's flight time: d2d `orb_mist` ends the missile at hypot / speed with `missile_speed` = velocity 384 / 4096 per frame; game.exe's missile movement of Vel 2 was not run | I (both), U | Buildable: create missile row 368 with the game's creator, step `pSrvDoFunc 1` until `pSrvHitFunc 35` fires; compare the frame to d2d's `sent.dies - now` |

D1 and D2 do not change anything the bot does today. **No deviation of these four has a d2d-side differential yet.**

## 4. PR candidate

**No PR candidate.** The rule is "mismatches before > 0, after the fix 0 with the existing harness"; the harness exists on the game side only (this card's `d74_orb.py`), no d2d-side runner was built or exists, and D1 and D2 are unreachable for the bot's chain. If someone builds the d2d-side feed for D1, an independent verifier re-runs `d74_run.sh` from the real entries before any text is drafted.

## 5. Bot findings (described, not changed)

| B | Today | Rule (V run) | Fix and saving | Bot-only? |
|---|---|---|---|---|
| B1 | The orb loop is correct: `internal/bot/task.go:1013` (`SmashOrb`: swap the Will in, one `Interact`, swap back) -> `cmd/d2bot/objects.go:150` (`objOrb` allows 8 tries) and `:195..196`: click, wait up to 2.5 s for the **orb's mode to change from its first reading**. Click 1 is counted but changes nothing (V run: count 1, mode 0), so the wait runs the full **2.5 s**; click 2 changes the mode to 1 and the loop returns. No double click, no third click, and the Council is not needed (the Will is a pack item). `town.UseWeapon` (`internal/town/town.go:560`) equips the right-arm weapon, clears the cursor (`internal/town/hand/equip.go:65,68`) and `EnsureMainSet` makes the weapon set current, which Q4 needs: no finding | click 1 counts silently; click 2 breaks | optional: nothing worth changing (2.5 s per run) | yes |
| B2 | `RunCouncil` (`internal/boss/act3.go:83`) runs the dead class-347 script after the other two. The loop `for _, n := range []string{NameCouncil2, NameCouncil3}` (`:83`), the script (`:42`), the class constant (`:25`) and `CouncilNames` (`:49`) all carry it. Travincal never has class 347 (V run seed 1 again: 345 x4, 346 x3, no 347). The run for a missing boss is: one poll, `Explore` with the default budget `Opts.Explore` = **90 s** (`internal/boss/run.go:67`), then `LocatePolls` 16 x 250 ms = 4 s: **about 95 s**, capped by the 3 min timeout (`:85`) | no class 347 in Travincal (V run, decomp68 for Nightmare and Hell) | Remove the third script: its map entry (`:42`), its name in `CouncilNames` (`:49`) and in the loop (`:83`); the constant at `:25` may stay. Saving: **about 95 s per Council run** (the walk is also a risk: it explores Travincal after the fight). Keep the Durance 3 casters out of this: their class is not a script | yes (no knob, no data file, no plan hash) |
| B3 | After `SmashOrb` returns (`internal/task/act3.go:219..227`, `needIf(done, ...)`) the next node walks to Durance (`StepTravelA2`, nav row 83 -> 100, `internal/nav/transitions/act3.json:32`, kind `tile`, obstacle `breakable`). Nothing clicks object 386 (`quest.ObjDuranceStairs = 386` has no user: `internal/quest/act3.go:46`), nothing waits for mode 2. Rule: the stairs take no click before mode 2, which comes **about 219 frames (8.8 s, I)** after the second orb click; the object is solid in every mode (D: HasCollision0..5), 10 x 6 subtiles around (154,83), and the warp tile at (155,85) lies under or beside it (footprint anchor U). Walking onto the tile cannot work in game terms: the warp is `FUN_00581f60` run by the object's operate, not by walking | Q7, Q8 | After `SmashOrb`: `GoTo` the stairs, poll object 386's mode (adapter `waitMode` already exists) until 2 (budget 20 s, about 9 s expected), then `Interact` (a new `objSpecs` row `"Durance stairs"` of kind `objLeave`, class 386, `cmd/d2bot/objects.go:101` area), wait for area 100. Saving: not time, **a quiet stall removed** (U: whether the nav's tile walk gets through at all: needs the live drill U4) | yes (adapter row + one step; no knob) |
| B4 | `councilNodes` (`internal/task/act3.go:175..187`): the kill step is done only at `StageCleared` (word 0x15 mark set by the **last** death, Q5 step 6), then the Flail pickup (`:179`, ready when `w.Killed[BossCouncil]`). The Flail is on the ground after the **first** death. Skipping the other two would save one fight but leaves the hero at the orb (136,91) in the Council's room: the members at (138,101), (156,98), (130,117) are 10 to 26 subtiles from it, awake after the first fight (I). Not recommended as a blind change; the first-death pickup is a risk decision, not a bug | Q5, Q6 | Only if the 347 fix lands and the fight is still the chain's cost: pick the Flail the moment `qf1` shows on the ground and re-check life before the rest. No saving claimed | yes, but a risk call (U) |
| B5 | `orbSmashed` (`internal/task/act3.go:85`) reads true in Durance 2/3 or Act 4+ (decomp68 B6): harmless (V run: the stairs are in mode 2 at init when the record says broken, a rejoined hero with word 0x12 bit 0 finds them open) | Q7 | none | - |

## 6. Drill recipe (lab, later; nothing was run)

Prereqs as docs/forkdbg.md and docs/forkcheats.md: lab binary, one hidden slot, a throwaway character tagged CHEATED/IMPOSSIBLE (docs/probes/test-characters.md): mechanics only.

| U to confirm | Steps | Expected |
|---|---|---|
| Q4 weapon and cursor | give the hero `qf2` (`debug item`), equip it, `debug goto 83`, click object 404 once with an item on the cursor, once with the cursor empty | cursor: no count, no message; empty: count 1, `debug objects` shows mode 0 |
| Q3 two clicks | second click | mode 1, the Will gone, orb monster 366 dead, `dump quests` word 0x12 bits 0 and 13 |
| Q8 mist flight | `step 1` per frame after the break, read object 386's mode per tick | mode 1 at the mist's landing, mode 2 nine frames later; note the tick count from the second click (my number: about 219 frames) |
| Q7 stairs | click 386 every tick | nothing until mode 2, then Durance 1 |
| Q5/Q6 flail | kill one Council boss (`debug mon set <id> life 1`), `dump items` on the ground | one `qf1`, no `box`; second kill: one `box`; kill the orb monster first: nothing drops |
| B3 collision | walk the hero to (155,85) with `goto` in mode 0 and in mode 2 | blocked by the object; read the collision of the footprint |
| Q9 casters | `debug goto 102`, list monsters | classes 346 x1 and 347 x4 (Normal), Hydra casts from them, none from 242 |

## 7. Matrix cells (proposed text)

- `docs/act3.md` row Khalim's Will: "the orb counts a click only in mode 0, with qf2 as the current weapon in either arm and nothing on the cursor; the second counted click breaks it, no Council kill needed, a refused click is unit event 0x13 (V run, decomp74)". Row High Council: "the Flail drops at the first death of a record-bound unit (one per player who needs one), a Cube at the second; the orb monster shares the slot and is skipped; with nobody needing a Flail the round stays open (V run, decomp74)". Row Mephisto: "the Hydras of Durance 3 are cast by the Council Members 346 x1 and 347 x4 to 6, never by Mephisto (D, V run population)".
- `docs/nav-transitions.md` row 83 -> 100: "the stairs object 386 takes a click only in mode 2, which comes about 219 frames after the second orb click (9 after the mist's hit, V run; the flight is I); the stairs are solid in every mode (D)".
- `docs/research/decomp68-act3-2026-12-10.md` D3: "run in decomp74: equal on the game side to the d2d rule, except D1 and D2 of decomp74".

## 8. Reproduce

```
tools/emu/d74_run.sh OUTDIR     # orb.txt council.txt stairs.txt mist.txt; each prints its mismatch count (0 expected)
# one mode: D62_EMU=$EMU $PY tools/emu/d74_orb.py --exe $GAMEEXE orb|council|stairs|mist
# the population: tools/emu/d68_mon.sh 102 0 1 1 OUT ; tools/emu/d68_mon.sh 83 0 1 1 OUT
# disassembly: . $D2_EMU_DIR/env.sh; $PY tools/emu/dc22_dis.py 0x5bb980 0x1f0
```

## 9. Not done and glossary

- Not run: the mist's flight (D4, I), the HighPriest AI think (Q9: S), the wrapper `FUN_00584540` reach test, which units carry record 0x13 (the bind `FUN_005b1cf0`), the last-death marks callbacks (hooked), the party walk of the break (hooked).
- Glossary: "operate context" (the 5 word block `{game, object, player, reach, class}` the dispatcher passes in `ecx` to an OperateFn), "flail round" / "Cube round" (the two states data +0xd and +0xe of record 0x13). Not added to GLOSSARY.md (guard rule).
