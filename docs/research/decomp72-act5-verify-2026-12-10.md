# decomp72: the four top Act 5 bot risks of decomp70, verified from game.exe's own code (2026-12-10)

> status: current, 2026-12-10 (card decomp72, Sonnet; docs and tools/emu only: no game, no Go change, no fork change, nothing pushed or posted). Verifies the bot risks B1 to B4 of [decomp70](decomp70-act5-2026-12-10.md), which was a reading trace (S/D only). Method of [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md): the oracle starts at the real entry of the function whose behaviour is claimed, with its infrastructure hooked and its decision code native. Companion docs: [decomp62](decomp62-mephisto-portal-2026-12-10.md) style rig (fake player data, game.exe's quest code native).

Tags: **V run** game.exe's own code run under the emulator on the worker host (game.exe 1.14d, sha256 6310...adaaf) and compared with the rule read from the disassembly; **V read** disassembly read (capstone over the PE image, `tools/emu/dc22_dis.py`); **V read d2d** d2d source of the upstream checkout 32caac44; **D** MPQ table (`tools/emu/am_env.sh table NAME`) or the booted tables; **I** inferred; **U** unverified.

## 0. Verdicts

| Risk | Verdict | In one line |
|---|---|---|
| B1 Tyrael's portal 566 | **CONFIRMED** (V run) | Entering Act 5 is a click on object 566 after Tyrael's talk made it; the talk has no travel row. Gate: expansion, bit 0 or 13 of word 0x1a (Terror's End) in the player's difficulty, and the player on an Act 4 level. |
| B2 Summit stairs 547 | **CONFIRMED, sharpened** (V run) | An object, not a tile. Two clicks (mode 0 click, then mode 2 click). Gate on the clicker: word 0x27 bit 0 or 1 (bit 0 comes only from the Ancients credit); and, while the record is open, the Rite must be won in this game and no fight on the stairs. |
| B3 Baal 543 to 559, Chamber portal | **CONFIRMED** (V run for the think, V read for the walk and the portal) | After wave 5 dies and a 250 frame Corpse Explode lull, he becomes class 559 and walks to portal 563; the portal does nothing before the flag at `FUN_0058e600` is set when he is within aip1 (4) of it. |
| B4 wave stall | **CONFIRMED, with the exact rule** (V run) | A wave (and the 559 change) waits while any other living alignment-0 monster is within octagonal distance 63 of Baal; no timeout exists in the think; what unblocks it is only that count reaching 0. |

**No PR candidate** (section 4). d2d agrees with game.exe on the decision logic of all four; two cosmetic deviations (D2, D3) and one geometry caveat (D1) are listed.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Is entering Act 5 a click on object 566, not a talk row? | A click. Object 566 (objects.txt "Harrogath", OperateFn 73) is created once by `FUN_005b45e0` at Tyrael + (5, 0) (`mov edx, 0x236; mov ecx, 2; call FUN_00555230` at `0x5b463e`), from the quest record's speech callback `FUN_005b4670` when line 0x4e20 (20000) is heard in an expansion game (`0x5b46f8..0x5b4720`: sets word 0x1a bit 9, then makes the portal unless flag +0x45 says it was made), and from the unit-near callback `FUN_005b4f90` (class 0x16f). The click runs `FUN_005b5880` (table slot 73, `0x732e3c`). No talk row warps. | `FUN_005b4670`, `FUN_005b45e0`, `FUN_005b5880` | V read |
| Q2 | What does the click need? | `FUN_005b5880` (V read, V run on 480 cases, 0 differ from this rule): game +0x70 (expansion) nonzero; the player's quest flags of the **game's difficulty** (`[pdata + diff*4 + 0x10]`): word 0x1a (Terror's End) **bit 0 or bit 13**, tested with `FUN_0065c310(flags, 0x1a, bit)` at `0x5b58a3` / `0x5b58b3`; the player's level must be in act index 3 = Act 4 (`FUN_0061a1b0` level id, `FUN_006427f0` = act of level, `cmp al, 3` at `0x5b58f4`). Bits 1, 9, 12, 14 do not open it; bits of another difficulty do not count. | `0x5b5880..0x5b59b1` | V read, V run |
| Q3 | What does a good click do? | Word 0x1c (Act 5 intro record) bits 0 and 13 set; **the first time only** (bit 0 of 0x1c clear) the client gets cinematic 5 (`FUN_0053d940`, `dl = 5`); always `FUN_0054b830(game, player, level 0x6d = 109, mode 5)` (warp to Harrogath), then `FUN_005455b0` and `FUN_005b4ff0` (the destination waypoint flag). A refused click sends unit event 0x13 (`FUN_00553380`, edx 0x13) and returns. In the run: first click `warp (0x6d, 5) cin [5] w1c_after [0, 13]`; repeat click warp with no cinematic; refused click `msg [19]`, no warp. | same | V run |
| Q4 | What gates the Summit stairs (object 547, OperateFn 66)? | `FUN_0058d400` (OperateFn table `0x732d18`, slot 66 at `0x732e20`; slot 73 at `0x732e3c`): record 0x23 (`FUN_00543640(game, 0x23)`), its word index `[rec + 0xe0]` (0x27 in the run, I: the credit code of `FUN_0058c9a0` writes word 0x27); the clicker's flags in the game's difficulty must have **bit 0 or bit 1** of that word (`FUN_0065c310` at `0x58d438` and `0x58d44b`), else unit event 0x13 and nothing. Then, **if the record is open (`[rec+9] != 0`) the Rite must be won** (`[sub+0] != 0`, `0x58d468..0x58d474`), and **if a fight is on the stairs (`[sub+0x48] != 0`) the same** (`0x58d476..0x58d47f`). Bit 13 or 14 alone refuse (V run). No clvl and no level test in the stairs. | `FUN_0058d400` | V read, V run (144 cases, 0 differ) |
| Q5 | How does the crossing work? | By the object's mode (`[obj + 0x10]`): **mode 0** click: `FUN_00624690(obj, 1)` makes mode 1, `FUN_0061aed0(room, 0)` (room flag 0x400000 on), a timed event (`FUN_005417d0`, delay = objects.txt FrameCnt1 = 50 frames for 547, D) that makes mode 2 later; **mode 1** click: nothing; **mode 2** click: `FUN_0059d9d0` runs `FUN_005550b0` (the warp use) on every type 5 unit (level warp tile) of the object's room, and `FUN_0061aed0(room, 1)`. objects.txt 547: Selectable0 1, Selectable1 0, Selectable2 1 (mode 1 is not clickable); HasCollision0 1 (the shut stairs block the walk), HasCollision1 and 2 are 0 (D). So: click, wait about 2 s, click again (or walk once mode 2). | same, `FUN_0059d9d0`, `FUN_0061aed0` | V read, V run (modes), D |
| Q6 | Is it the Ancients' credit? | Yes, through bit 0. Bit 1 is also accepted by the stairs but no code read sets it for a hero on the Summit (U). The credit: last Ancient dead (`FUN_0058c9a0`, needs heard, awake, no town portal open, counter `[sub+0x44]` reaching 0, record open): the **killer** with clvl >= 20 x (difficulty + 1) and bit 0 clear gets word 0x27 bits 0 and 13 and the experience (1,400,000 / 20,000,000 / 40,000,000 capped, `FUN_0058c5c0`), **no level test on the killer's position**; then every player walked by `FUN_005537d0`: `FUN_0058c7e0` credits the same way **only when the player's level is 120 (`cmp eax, 0x78` at `0x58c84f`)** and clvl >= 20 x (difficulty + 1); `FUN_0058c780` gives bit 14 to anyone with neither bit 0 nor 13. Party members elsewhere in Act 5 go through a delayed party callback `FUN_0058c6d0` (any level with act index 4, clvl test, same bits; logged, not run). | `FUN_0058c9a0/c7e0/c780/c6d0/c5c0` | V read, V run (146 lines, 0 differ) |
| Q7 | The throne wave rule | `FUN_005ef320` (V run, section 2.4): control +0x14 waves sent, +0x18 flags, +0x1c next frame. Frame < next: stand for the difference. Else `FUN_005dd0b0(kind 3)` counts other units: if nonzero -> Decrepify (Skill1 87, aip1 percent of thinks, 12 of 60 seeds in the run) at the target or stand 10. If zero: flag bit 0 clear -> cast skill 285 (Corpse Explode), flag bit 0 set, next = frame + 250, unit event 0x10; flag bit 0 set and waves < 5 -> `FUN_005ef210` casts skill 286 at Baal's x, y + 13 with superunique 61 + waves, waves + 1, next = frame + 100, flags = (flags | 2) & ~1; flag bit 0 set and waves >= 5 -> `FUN_00574370(0x22f)` (class 559), `FUN_005b0e00`, state 0x8e, stand 5. | `0x5ef320..0x5ef5da`, `0x5ef210` | V read, V run |
| Q8 | Who counts as "another monster near" | `FUN_005dd0b0(game, unit, kind 3, struct)`: the type-0 entry of the dispatch table `0x6e3300 + 8 * kind` runs `FUN_005dce60`, which walks the near rooms (`FUN_00619790`) and every unit of each room list (+0x74, next +0xe8) calling `FUN_005dc870(self, other)`: other is a **monster (type 1)**, not self, **alive** (`FUN_005541b0`: unit flag +0xc6 bit 0 clear and mode not 0 or 12), at **octagonal distance < 64** (`FUN_005dc380`: dx, dy = |difference| less `FUN_00620510(self)` (0 for class 543, D: MonStats row +0xd0 = 0), distance = max + min / 2), and **on his side** (`FUN_00554200` -> `FUN_00650d70` with `FUN_006259b0` alignment: both 0, or both 2, counts; alignment 1 never counts with 0). In the run: alignment 1 and 2 fillers, mode 0 and 12 fillers and a +0xc6 bit 0 filler do **not** block; alignment 0 fillers in modes 1, 6, 8 do. | `FUN_005dd0b0`, `0x5dc870`, `0x5541b0`, `0x554200`, `0x650d70` | V read, V run |
| Q9 | The exact distance boundary | on an axis: 63 blocks, 64 does not; on a diagonal: (42, 42) = 63 blocks, (43, 43) = 64 does not; (60, 8) = 64 does not. The same metric as d2d's `ai_distance` (`monsters.cpp:331`). | section 2.4 | V run |
| Q10 | What does a stuck wave need | Nothing in the think times out; it re-thinks every 10 frames (stand 10). The count must reach 0: kill or lure away every alignment-0 monster within 63 of Baal's own position, including the throne's own population and corpses' neighbours that are not dead yet. The hero's allies (alignment 1: mercenary, summons) and dead bodies never block. | Q7, Q8 | V run |
| Q11 | After wave 5 | waves = 5 and no one near: Corpse Explode (skill 285, +250 frames), then the next think (no one near again) converts him: class 559 `baalcrabstairs` (MonStats: AI BaalToStairs, **killable empty = not killable**, aip1 4, D). `FUN_005ef620` (BaalToStairs): `FUN_005dd0b0` kind 0x19 with callback `FUN_005ef5e0` finds an object of class 0x233 (563) within 25 (inclusive: `FUN_005ef5e0` returns it unless distance > limit); if the distance `FUN_006416d0` < aip1 (4) -> `FUN_0058e600` (sets record 0x24 sub +0x86 = 1, schedules `FUN_0058d770`), removes the unit; else walks to it; no portal in range: stand 0x19. | `FUN_005ef620`, `FUN_005ef5e0`, `FUN_0058e600` | V read (walk), V run (the conversion) |
| Q12 | Chamber portal gate (563, OperateFn 70) | `FUN_0058e6a0`: record 0x24; on level 0x83 (131): only when sub +0x86 == 1 does it warp to 0x84 (132, mode 0xb); otherwise returns with no message and no event; on any other level (the Chamber's object 569) it warps to 0x83. Clicking early is silent. Its creation mode (Selectable0 0, Selectable1 1, Selectable2 1, D) comes from the object's init callback; which mode it is created in is U (the init table index could not be pinned, section 5). | `FUN_0058e6a0` | V read, D, U (mode) |

## 2. Evidence

All runs: `tools/emu/d72_run.sh OUTDIR` (section 7), game.exe sha256 as above, nice 19, one emulator at a time, never a game.

### 2.1 B1: `FUN_005b5880` (`tools/emu/d72_gates.py b1`)

The decomp62 rig (fake player data, bit table hooked, rooms and levels hooked, game.exe's own code native: the object function, `FUN_006427f0` act table). Input: expansion 0 or 1, level in {103, 104, 102, 109, 1}, difficulty 0..2, word 0x1a bits in {none, 0, 13, 9, 1, 0+13, 12, 14}, word 0x1c bits none or 0+13; plus a set of the same bit in another difficulty. 480 cases. Rule written from the disassembly: warp iff expansion, bit 0 or 13 of word 0x1a in this difficulty, level in Act 4: **0 mismatches**. Sample lines: `exp1 lvl103 d0 w1a[0] w1c[] | warp [('0x6d', 5)] cin [5] msg [] w1c_after [0, 13]`, `exp1 lvl103 d0 w1a[9] w1c[] | warp [] cin [] msg [19]`, `exp1 lvl109 d1 w1a[0] | no warp, no message` (a click from Harrogath is silently ignored), `exp0 lvl103 d0 w1a[0] | no warp, no message` (no expansion).

### 2.2 B2: `FUN_0058d400` (`d72_gates.py b2`)

Record 0x23 built by hand (id, game, open flag +9, active +0xa, sub at +0x18 with won +0, heard +0x11, awake +0x10, portals +0xc, alive +0x44, fighting +0x48, word index +0xe0 = 0x27), the object unit with mode 0, 1, 2. 144 cases (word 0x27 bits in {none, 0, 1, 13, 14, 0+13} x record open 0/1 x won 0/1 x fighting 0/1 x mode 0/1/2): rule of Q4 and Q5: **0 mismatches**. Examples: `w27[0] open1 won1 fight0 mode0 | mode_set [1] event 1 roomflag [0]`; `mode2 | tile_use 1 roomflag [1]`; `mode1 | nothing`; `w27[13] ... | msg [19]` (bit 13 alone is refused); `w27[0] open1 won0 ... | msg [19]` (credited but the Rite not won in this game: refused). With the record closed (`open0`) the won and fighting flags do not matter.

### 2.3 Credit: death of an Ancient through `FUN_00543a30` -> record slot `FUN_0058c9a0` (`d72_gates.py credit`)

The death dispatcher is game.exe's (the d62 driver); the record slot, the killer path, `FUN_005537d0` and the callbacks `FUN_0058c7e0` / `FUN_0058c780` are native. Cases per difficulty: killer clvl 20 x (d+1) - 1 and exact, killer already holding bit 0, killer in Harrogath, a second player at the threshold or one below, on the Summit, in Harrogath or in level 118; and the gate states (portal open, two Ancients alive, record shut, not heard, not awake). 146 lines, **0 mismatches**: killer at clvl 19 (Normal): bits [14]; at 20: [0, 13] and one experience grant; a second player: [0, 13] only at 120 and at the threshold, else [14]; any gate state off: no bit changes at all. A party member elsewhere in Act 5 is queued to `FUN_0058c6d0` (one `partycb` per credited killer in a party; the callback itself was logged, not run: U).

### 2.4 B3 and B4: the throne think `FUN_005ef320` (`tools/emu/d72_throne.py`)

Fake monster units (type 1) in one fake room; game.exe's own think, search, callback, distance, alive and side tests, wave cast `FUN_005ef210` native; the cast of skills, stand, class change, superunique and skill table lookups hooked and recorded; MonStats row with the real class 543 aip1 25 and Skill1 87 (Decrepify), values read from the booted tables. A first attempt with a booted Throne level and real units stopped at a null stat-list parent in `FUN_00555230` for Act 5 levels (read at `0x626e51`; ms_spawn.py avoids it with extra stubs): not pursued, the fake rig is enough for a decision whose inputs are positions, modes, alignments and a control block.

| Case | Result |
|---|---|
| alone, waves 0, flags 0 | `skill 285` + event 0x10, flags 1, next +250 |
| alone, waves 0..4, flags 1 | `su 61..65` + `skill 286` at (Baal x, y + 13), waves + 1, flags 2, next +100 |
| alone, waves 5, flags 1 | `convert 559` (`FUN_00574370(0x22f)`), `stand 5`, flags stay 1 |
| alone, waves 5, flags 0 | Corpse Explode first (+250), the conversion comes one think later |
| next frame in the future | stand for (frame - next); next frame 0 acts at once |
| other monster at (63, 0), (0, 63), (42, 42) | blocks (Decrepify or stand 10; flags and waves unchanged) |
| other monster at (64, 0), (0, 64), (43, 43), (60, 8) | does not block (the wave goes) |
| near filler with waves 5, flags 1 | stand 10: **the conversion also waits** |
| fillers: alignment 1, alignment 2, mode 0, mode 12, +0xc6 bit 0 | do not block |
| fillers: alignment 0 in modes 1, 6, 8 | block |
| Decrepify rate with one near filler (60 seeds) | 12 curse, 48 stand (aip1 25 percent) |

Wave table in the run: superuniques 61, 62, 63, 64, 65 for waves 0..4.

## 3. d2d against game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Throne "others near": game.exe: type 1, unit flag +0xc6 bit 0 clear, mode not 0 or 12, octagonal distance (radius 0) < 64, alignment test of `FUN_00650d70`, over Baal's room and its near rooms. d2d `Act5Ai::baal_throne` (`ai/act5.cpp:261`): `pack` members `other.alive()` (`hit_points > 0 && !gone`), `other.align == 0`, `ai_distance < 0x40` (same metric, `monsters.cpp:331`). Equal by reading; `alive()` and the +0xc6 flag are not the same expression (the flag's meaning is U), and `pack` versus "Baal's room and near rooms" is not proved equal | V run (game), V read d2d | The game side now exists (`d72_throne.py`, 60 cases). The d2d side needs a harness around `Act5Ai::baal_throne`: build a `pack` with fillers at the cases above, run the think, read the wave counter and the chosen act; compare line for line. Not built (the box is shared; no PR rests on it) |
| D2 | A refused click on 566 or 547 sends the client unit event 0x13 (`FUN_00553380`, edx 0x13). d2d `act4_operate` / `act5_operate` return silently (`world/quests/act4.cpp:460` `return true;`, `act5.cpp:614` log only) | V run (game), V read d2d | Yes for the game side (done: `msg [19]` in b1 and b2). The effect on the client (a sound or a line) is U; cosmetic either way |
| D3 | 566 click: game.exe also needs the player on an Act 4 level (act index 3); d2d has no act test | V run, V read d2d | None needed: the object exists only in Act 4 |
| D4 | Stairs 547 in d2d: `stairs_pass` = bit 0 or 1 and not (open and not done) and not (fighting and not done) (`quests_act5.cpp:578`); the mode steps use `Door{1, now}` then mode 2. Same boolean as Q4 | V read d2d, V run (game) | The boolean equals the harness rule by inspection; no code-level differential built |
| D5 | Credit: d2d `RiteQuest::reward` requires the Summit for every player including the killer; game.exe's killer path has no level test (the killer is on the Summit anyway). Same results in play | V read d2d, V run (game) | none needed |

**No deviation that a PR could rest on is proven.**

## 4. PR candidate

**No PR candidate.** Every difference is cosmetic or unreachable; the one with a possible effect (D1, the near set) has no d2d-side differential. If D1 is built and shows a mismatch, an independent verifier re-runs `d72_throne.py` from the real entry before anything is drafted.

## 5. Bot findings (described, not changed)

| B | Today | Rule | Minimal fix |
|---|---|---|---|
| B1 | `internal/task/act4.go:154..163`: the node is `StepTalk(... NPCTyrael, "harrogath", done, ready)`; `internal/quest/hops.go:64..71` and `internal/quest/act4.go:102..107` pick a dialog row "Travel to Harrogath" (all tagged U). No code clicks 566 (`quest/act4.go:41` is data only). In game.exe the only warp is the click of Q1 (no code path warps from a talk); whether Tyrael's menu has a row at all is U but unneeded, so the hop cannot complete by the pick | Q1, Q2, Q3 | Make the hop two steps: Tyrael's talk (Terror's End line 20000 makes the portal; no pick), then `StepInteract(..., "Harrogath", done, ready)` as `internal/task/act3.go:258` does for Mephisto's red portal, `KUseObject` with `ObjHarrogath` in `hops.go` (as the A3 row near `hops.go:58`), then wait for area 109. Preconditions the bot can check: expansion flag and Diablo dead (bit 0 or 13); the click works only from an Act 4 level, so from Pandemonium Fortress (103) |
| B2 | `internal/nav/transitions/act5.json:25` says `120 -> 128` is `kind tile, obstacle none` ("the engine's warp in 24 of 24 seeds"); `quest.ObjToWSK1 = 547` (`internal/quest/act5.go:70`) has no user; `RunAncients` (`internal/boss/act5.go:175..236`) returns after the last kill without touching the stairs, and the leg to the Throne (`task/act5.go:247..259`) plans a walk. The tile exists (D, DRLG) but the shut stairs block it (HasCollision0 1) and the warp only works after two clicks | Q4, Q5, Q6 | After `RunAncients` returns Killed (or at the start of the Throne leg): `ops.ObjectMode(ctx, 547, at)`; mode 0: `GoTo(at)`, `UseObject`; wait ~3 s (FrameCnt1 = 50 frames, 2 s, plus margin) until the mode is 2; `UseObject` again; `waitArea(128)` (the helpers are the ones `RunAncients` uses for the altar and `RunBaal` for the portal). Fall back to the walk row only after mode 2. A refusal (no area change after the second click) means the hero had no credit: the hard clvl floors of `ancient()` (20/40/60) already match Q6 |
| B3 | `internal/boss/waves.go:160..190`: the loop ends when no hostile class-543 monster is listed; 559 is not a constant (`internal/boss/act5.go:29..31`). After wave 5 the 543 unit becomes 559, which is `InThrone` and counted as a foe: the bot attacks it (it is not killable, MonStats killable empty) until it vanishes; if `Hostiles()` drops it the loop ends at once, `RunBaal` clicks 563 before the flag exists (silent, Q12) and `waitArea(132, 10 s)` times out (`waves.go:282..335`) | Q7, Q11, Q12 | Add `ClassBaalToStairs = 559` and treat it like 543 in the `baalHere` case; after the loop, click 563 and retry the click every 2 s up to 30 s until the area is 132 instead of one click and a 10 s wait. Timing: conversion about 250 + 10 frames (10 s) after the last wave-5 kill, then the walk of at most 25 subtiles |
| B4 | `waves.go:160..188`: foes are hostile alive monsters inside the rectangle `x 15072..15118, y < 5080` (`waves.go:14..18`); the sweep visits eight nodes every 20 s and there is no per-wave timeout (only the 30 min total and `BaalGoneWait` after wave 5, `waves.go:201`). The game's block set is every alignment-0 living monster within octagonal 63 of Baal at (15090, 5014), which reaches x 15026..15154 and y 4950..5077: wider than the rectangle in x | Q7..Q10 | Compute the block set as the game does (`max(|dx|, |dy|) + min / 2 < 64` from Baal's position, alive, hostile) and attack or sweep anything in it, not only the rectangle; log "wave stalled" and raise after 60 s with Baal in view, no foe and no new wave class (the lull is 350 frames = 14 s plus kills; 60 s is generous). Never clear the hero's own summons (alignment 1, they do not block) |

Other bot lines that follow from the runs: the Ancients credit floors in `ancient()` (20/40/60) are correct; a hero below the floor gets bit 14 and a shut stairs for good (V run), so the bot's "too weak" error is the right behaviour.

## 6. Drill recipe (lab, later; nothing was run)

Prereqs as docs/forkdbg.md and docs/forkcheats.md: lab binary, one hidden slot, a throwaway character (mechanics only; CHEATED/IMPOSSIBLE rule of docs/probes/test-characters.md). Verbs: `debug goto <level>`, `debug quest set|bit|list`, `debug spawn`, `debug mon set`, `monsters`, `step N`, `dump quests`.

| U to confirm | Steps | Expected |
|---|---|---|
| Q1 talk makes 566 | Act 4, quest word 0x1a bit 0 set via `debug quest bit`, talk to Tyrael, `monsters`/object list | object 566 appears once next to Tyrael; no travel row in his menu |
| Q2 gate | click 566 with word 0x1a bit 9 only, then with bit 0, from Fortress 103 | first: nothing (cue 0x13); second: cinematic 5 once, then area 109; second use no cinematic |
| Q4/Q5 stairs | clvl 20 on the Summit, win the Rite, click 547 twice with a 3 s gap; repeat with clvl 19 (bit 14) | first hero: mode change then area 128; second: nothing on either click |
| Q8 block set | `debug goto 131`, spawn a Blood Lord at 62 and 65 subtiles from Baal, `step 25` | wave only after the 62 one is dead; the 65 one does not delay it; own mercenary alive does not delay it |
| Q11/Q12 portal gate | after wave 5, click 563 at once, again after 559 is gone | first click nothing, second area 132 |
| Q12 portal creation mode | read object 563's mode right after level build (`monsters`/object list) | mode is U: record it |

## 7. Reproduce

```
tools/emu/d72_run.sh OUTDIR        # b1.txt b2.txt credit.txt throne.txt; each prints its mismatch count (0 expected)
# disassembly of any address named above: . $D2_EMU_DIR/env.sh; $PY tools/emu/dc22_dis.py 0x5b5880 0x140
# tables: bash tools/emu/am_env.sh table objects | monstats
```

## 8. Matrix cells (proposed text)

- docs/research/decomp70-act5-2026-12-10.md B1..B4: "verified decomp72 (V run)": B1 section 2.1, B2 section 2.2, B3 and B4 section 2.4.
- decomp70 Q7 correction: "the credit test at the last kill needs the player on level 120 only for players other than the killer; the killer needs clvl only (V run)". Q10 correction: the block set is type 1, alive, alignment 0 only, octagonal distance < 64 (V run). Q12: the 563 gate on 131 is silent when shut (V read).
- docs/act5.md section 7 rows: "Hop A4->A5: click 566 after Tyrael's talk (B1)", "Ancients to Keep: stairs 547 two clicks (B2)", "Baal portal: after 559 walks in (B3)", "wave stall: block set rule (B4)".
- docs/nav-transitions.md Act 5 rows 120 -> 128 and 131 -> 132: object crossings with the click sequences above.
- Fidelity matrix F17/F19: the Ancients credit states and the throne think now have a game-side oracle; verdict UNTESTED until the d2d side is built (D1).

## 9. Dead ends and limits

- Level 131 with real units: `FUN_00555230` faults at `0x626e51` for Act 5 levels in the booted harness (null stat-list parent); the fake room rig replaced it. Radius from `FUN_00620510` is 0 for class 543 (row +0xd0, V run on the booted tables); a larger radius would shift the boundary by that amount.
- The init callback that creates 563 in its first mode: the object init table could not be indexed with certainty (the records it reads, 0x23, 0x24, 0x21, 0x17, did not line up with objects.txt InitFn order), so the creation mode of 563 and of 547 is U. The click gates (V run) do not depend on it.
- The party callback `FUN_0058c6d0` and the warp tile code `FUN_005550b0` were read to their call sites only; the BaalToStairs walk (`FUN_005ef620`) is V read, not run.
- Bit 1 of word 0x27 (accepted by the stairs): no setter found for a hero on the Summit (U).
- d2d-side differential for D1: not built.
- Hands-on glossary terms missing (for the report): "throne wave block set" (the alignment-0 monsters within octagonal 63 of Baal), "Rite credit".
