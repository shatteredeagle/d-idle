# Death-corpse D2 and shrine row roll: pack assessment, 2026-12-23

> status: current (card corpseshrine, 2026-12-23, Sonnet; docs only: no build, no game, no emulator run, nothing pushed or posted). Verdicts: **death-corpse D2: a pack can exist, the plan is in section 1.5, nothing is proven yet and the value is trivial; shrine row roll D4: NO PACK, the differential already ran and shows 0 deviations.** Both candidates were checked first for the harness class that refuted the pierce pack and the hire-list pack (dropped returns, wrong call order, direct call on a zeroed record instead of the real entry path).
>
> Tags: V read (read in the file or source named, by this card), S (another doc's statement, not re-read in game.exe), U unverified, J judgement. This card ran no emulator and no game, so nothing here is V run by this card; "V run (doc)" means the cited doc ran it.

## Files read

AGENTS.md, lanes/decomp/CLAUDE.md, docs/contracts/upstream-pr.md, docs/upstream/next-pack-pick-2026-12-23.md, docs/upstream/pack-inventory-2026-12-17.md (rows 22..26, 46, 50, section 5, scenario cards 2, 4, 6), docs/emu-image.md ("Harness lesson"), docs/upstream/verifier-pierce-2026-12-23.md, the hire-list assessment (`git show 3c4af308e4:docs/upstream/hirepack-assessment-2026-12-23.md`), docs/research/dc36-lane-b.md, docs/research/pr-death-corpse-evidence-pack.md, docs/upstream/bodies/death-corpse-exp-body.md, docs/research/decomp41-merc-crush-trace.md (lines 150..156), docs/research/dc38-lane-d.md, docs/research/shrine-trace.md (sections 1, 2, 6), tools/emu/dc36_death.py, tools/emu/dc38_shrine.py. Upstream main `4c5eb09c`, read through the public API: `components/game/world/travel.cpp`, `components/game/world.hpp`, `components/game/world/commands.cpp` (corpse lines), `components/rules/world/shrines.cpp`, `components/game/gamedata/gamedata.cpp` (`object_npc`), `components/game/gamedata/npc.hpp`. Not on this box: game.exe and a disassembler, the fork checkout, the emulator image (so no disassembly was re-read: every game.exe statement below is S from the cited docs).

## 1. Death-corpse D2: the 75 percent step (`FUN_0057f700`, `0x57f81c..0x57f86c`)

### 1.1 What the claim is

game.exe's corpse record stores the experience the player lost times 75 percent: `told x 75 / 100` up to `0x100000` (1,048,576) points, `(told / 100) x 75` above (S: dc36-lane-b.md section 2 "Corpse"; tagged V read only there, U for the run). d2d: `Corpse{..., actor->exp_lost * 75 / 100, ...}` in `World::make_corpse`, int64, `travel.cpp:453` on upstream main (V read), no branch on the size. They differ above 1,048,576 when `told % 100 != 0` by up to 74 points (V read of both rules, arithmetic: told 1,048,577 gives 786,375 in game.exe's form and 786,432 in d2d's, 57 apart; told 1,048,599 gives 786,375 and 786,449, 74 apart). d2d gives back more. Whether the told value reaches that range: Hell clvl 60 and up at 10 percent, Nightmare about clvl 68 (S, dc36 D2; U, not recomputed here from the experience table).

State of the neighbours (V read): the one-point fix of the told value (`fid/death-corpse-exp`) is on upstream main (`travel.cpp:399`, PR #1143 merged), so d2d's `exp_lost` now equals game.exe's told value; the 75 percent step is the next, separate claim, kept out of #1143 on the verifier's one-claim point.

### 1.2 Harness check (the first thing asked)

| Check | Result | Tag |
|---|---|---|
| Is there a D2 oracle at all? | No. `dc36_death.py` calls `FUN_00535ab0` and stops there. Inventory card 4 (`deathcorpse-d2`) and decomp41 line 154 both say "no oracle", "large" | V read |
| Does the existing oracle drop a return? | The told value is taken from the ARGUMENT of the hooked `FUN_005391e0` (EDX at the call), not from a return. For the D1 claim that is right (the verifier read `0x535a61..0x535a6f` and reproduced 0 of 120,000). Nothing it prints is a function return that stands for "the end" of something | V read |
| Wrong call order / zeroed record trap | **This is the trap for D2.** `dc36_death.py` hooks `FUN_005531c0` (returns a zeroed 0x40-byte scratch record) and `FUN_005391e0` (swallows the call). So the told value is observed and then thrown away: nothing it builds can carry it to `FUN_0057f700`. A naive extension "call `FUN_0057f700` on a corpse with the inventory hooked" would read the told value from a zeroed record, give 0 on both sides below and above 1,048,576, and report 0 mismatches or the wrong ones (the pierce / hire-list failure shape) | V read (hooks at the head of `Death.__init__`) |
| Is the entry path modelled? | Partly. `FUN_00535ab0` is the real function reached from `FUN_00580ec0` at `0x580f51` (S, dc36). `FUN_0057f700` is reached from the corpse stage `FUN_00581020 -> FUN_0057fca0 -> FUN_0057f700` (S, sme findings and decomp41). The order inside one death (penalty first, then the corpse is made) is not read in this card | S, U for the order |
| d2d side | `World::death_penalty` is the d2d code the D1 test already runs (V read in the pack). `make_corpse` is a different method; whether the test can call it (it is declared in `world.hpp` as a World member; access and the items it moves are U) | U |

Finding: the existing harness is sound for D1 and has no defect of the refuted kind, but it cannot be extended by adding one call. D2 needs the told value to travel through game.exe's real store (`FUN_005391e0` into the corpse record `FUN_005531c0` returns), then `FUN_0057f700` reading it back.

### 1.3 Can a one-claim pack exist

Yes in principle: one claim (the corpse's experience for a told value over 1,048,576), a one-line d2d change, a game side that can be run, and an oracle design that avoids the trap. Reasons it is not a pack today (all U until run): the 0x100000 branch is V read only (S here), no differential exists, the told-value domain (clvl 60 and up) is far outside the bot's horizon and the effect is under 75 points of 1,048,576 or more (under 0.007 percent) on a corpse pick-up, so the value is a fidelity point only, and the maintainer may fairly ask why. J: low rank, but it is the cheapest of the open ideas to settle with an emulator, and a clean result in either direction closes decomp36 D2.

### 1.4 Deviation list

| D | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D2 | corpse experience `(told / 100) x 75` above 1,048,576, `told x 75 / 100` up to it | `told x 75 / 100` always (int64) | game S (V read in dc36, unrun); d2d V read (this card) | to build, section 1.5 |

### 1.5 Differential plan (for a lab or emu card; not run here)

Files: new `tools/emu/dc43_corpse.py` (own prefix; lane lab) next to `dc36_death.py`, reusing its `Death` class, grid generator and `skill_tips.boot()`; on the fork branch a mode of `test_death_penalty` that prints the corpse's experience after the death (its own commit, no change to `World::death_penalty`).

Game side (V run when done): unhook `FUN_005531c0` and `FUN_005391e0`; let the real `FUN_005531c0` run on a fake game whose corpse-record table it can find, or, if that is too deep, keep a hooked `FUN_005531c0` that returns a persistent record and let the REAL `FUN_005391e0` store into it (read `FUN_005391e0` first, its stores decide which; U). Then call `FUN_0057f700` for real on the dead player with only these hooked: the item and inventory functions it walks (`FUN_0057f4f0`, `FUN_0063d470`, `FUN_0063d430`, `FUN_0063bdb0`, `FUN_0063afd0`, `FUN_0063b210`, `FUN_0063b950`, `FUN_00555da0`, `FUN_00558aa0`) as no-ops with their return values recorded, never the arithmetic at `0x57f80d..0x57f86c`. Print per case the return of `FUN_00535ab0`, of `FUN_0057f700` (the corpse unit or a status) and the corpse's experience stat read with the real getter `FUN_00625480` on the corpse unit. Rule: record and print every return of every function called for real (docs/emu-image.md lesson), and take the corpse's experience from that stat, not from a hook argument.

Inputs: the dc36 grid restricted to levels 50..99 on Nightmare and Hell (the told value over 1,048,576 needs clvl 60 and up), at least 100,000 random cases plus the boundaries told = 0, 1, 99, 100, 101, 1,048,575, 1,048,576, 1,048,577, 1,048,599, 1,048,600, and the value where 32-bit `told x 75` would wrap (57,266,231) and the largest told in the experience table. The told value is set by the (class, difficulty, level, experience) case through `FUN_00535ab0`, never injected, so both sides run their own penalty code.

d2d side: `World::death_penalty` then `World::make_corpse` for the same case, print `actor->corpses.back().exp`.

Expected: game.exe equals the S rule (a print of the first differing told value is the first check; if game.exe printed `told x 75 / 100` everywhere the claim is dead and D2 closes with no PR). Parent d2d: differs for every told above 1,048,576 with `told % 100 != 0` (about 99 percent of that range), 0 of 100,000 below. After the one-line change `exp_lost > 0x100000 ? exp_lost / 100 * 75 : exp_lost * 75 / 100`: 0. Pins: one at 1,048,576 and one at 1,048,577. Then pr_guard, the whole ctest, the scenario-runner "nothing else moved" gate (a corpse only), an Opus verifier with its own harness (the pierce lesson: the verifier should read the return values itself). Pack is `PROOF: incomplete` until all of that exists; this card does not rank it above timedstate D4.

### 1.6 Bot findings (described, not changed)

None. The bot reads its own experience after a corpse pick-up; no `internal/` file models the 75 percent step (U: not grepped beyond the pack's own note, `pr-death-corpse-evidence-pack.md` line 76).

### 1.7 Verdict, D2

Pack possible, not proven, trivial value: **conditional plan, no pack today**. The U links are the 0x100000 branch (never run) and the store path from `FUN_005391e0` to `FUN_0057f700` (never read in this lane's docs).

### 1.8 Drill recipe (U until run; lab)

d2d lab binary (`docs/forkdbg.md`, `docs/forkcheats.md`): a Hell character with experience set to just under a clvl 62 span (`debug stat` for the experience stat and level), die once (`debug kill self` or a monster hit), read the corpse's experience at pick-up time (`debug` corpse list verb if present; U which verb exposes `Corpse::exp`; else pick it up and read the experience gain). game.exe side is the lab lane's live drill with the same character, zero writes after the start only if the character is earned, else mechanics only (provenance rule).

## 2. Shrine row roll D4 (`FUN_0054f9d0`, `rules::roll_shrine`)

### 2.1 What the pick doc called "oracle branch only, no deviation shown"

True, and the oracle has run: dc38-lane-d.md section 2 (V run, doc): `FUN_0054f9d0` with `FUN_0054f770` and the class lists `FUN_00546c60` builds against `rules::roll_shrine`, 100,000 cases on each of two seeds (Parm0 0..3, every Levels.txt id 0..136, the object seed), the row AND the seed after the roll: **0 of 100,000 and 0 of 100,000 differ**. The grid reached every row 1..22. Shrine-trace D4 is therefore closed for the function itself; the pick doc's "run the oracle against d2d" is already done.

### 2.2 Harness check

| Check | Result | Tag |
|---|---|---|
| Dropped return | `FUN_0054f9d0`'s return is not printed, but it is not the observable: the case prints the row byte stored at the unit's data `+4` and BOTH words of the seed after. A function that returned early or did not roll would leave the seed unchanged and show in the seed column. The shrine function ends in `FUN_00621bb0` (the apply), hooked as a no-op with return 0: it is after the row store, so the row is final | V read (`dc38_shrine.py` lines 50..66) |
| Zeroed record / direct call | It calls `FUN_0054f9d0` directly on a hand-built five-word init record (game, unit, room, seed pointer, objects row, with the row's `+0x178` Parm0), not through the object creation path (`FUN_00555230` -> the InitFn dispatch). That is the pierce / hire-list class of shortcut, but here the record is built from the documented layout (the seed pointer is the real class block's first eight bytes) and the class lists are built by the real `FUN_00546c60`. What the shortcut leaves out: the draws that creation makes on the same seed before and after the roll | V read |
| Wrong call order | The seed is injected per case (random), so the oracle proves "given this seed, the same row and the same seed after". It does NOT prove which seed value a shrine gets, i.e. how many earlier draws the level's other objects made on the game's one object seed, nor in which order the level's objects are created. d2d's real call is `object_npc` (gamedata.cpp), which rolls the shrine, then a chest's trap and lock, then (FUN_0054f5d0's comment) the PreOperate draw `rgn(14)`, on the shared `rgn` | V read (d2d source), the game order is S |
| d2d side is d2d's real code | `rules::roll_shrine(rows, parm0, level_id, rng)` is the function `object_npc` calls (V read at `gamedata.cpp:1013`). The test passes the case's `level_id`; the real caller passes the area's level id (`into.id`). Same value in the claim (S, I) | V read, I |
| Test cheat | None: the oracle prints game.exe's row and seed and the test prints d2d's `roll_shrine` result and the seed state | V read |

### 2.3 Is there a pack

**NO PACK for D4 as named (row roll).** The contract needs mismatches before the change greater than 0 and zero after, against d2d's real code (`upstream-pr.md`). Measured: 0 before. There is nothing to fix and nothing to claim. The oracle branch (`fid/shrine-roll-oracle-r1`, `29e31f6d`, private remote only) would be a regression test upstream if the maintainer asked for one: a test-only PR is not a claim and the lane does not open one without that request (J).

### 2.4 Residual candidates, honest scope (none is a pack)

| R | Question | Why it could deviate | Tag | Differential, if built |
|---|---|---|---|---|
| R1 | the stream position: how many draws on the game's one object seed come before a shrine's roll in a level | game.exe creates the level's objects in its own order and rolls on one per-game seed (`FUN_00546fa0`); d2d's `object_npc` shares `rgn` too (V read), but the order of creation and which objects draw (chests, goo piles, fissures, PreOperate) is a separate rule per object kind. The 0-of-200,000 result says nothing about it. dc38's own number for the seed stream is "emu-checked upstream for the object seed, not the row" (shrine-trace) | U | one level: run game.exe's real level-objects creation driver (the preset loop that calls `FUN_00555230` for each preset unit; find it first) under the emulator with a seed, print `(object id, unit seed or row, seed after)` per object in creation order; compare with `object_npc` called in d2d's own spawn order for the same level; ids from `tools/emu/preset_shrines.py` style. The harness must start at the level driver, not at `FUN_0054f9d0` |
| R2 | the generation order across levels: the one seed is per game, levels are built when first entered | a player who enters Blood Moor then the Cold Plains gets different rolls from the reverse order in game.exe if the seed is not per level (S: doc says per game, the stream consumed as levels are built); d2d builds lazily too (U) | U | a two-level run in the emulator in both orders, then the same on the d2d lab binary with `debug` level entry |
| R3 | the other five shrine items of shrine-trace D1, D2 (reset timer), D3, D5, D6 | not touched here; D2's timer-5 handler unread (dc38: U); D5 and D6 covered upstream by `objects_mode_calc.py` | U / S | as in shrine-trace section 6 |

R1 is the only one with a plausible deviation, and it needs the level driver traced first, which is a trace card, not a pack. It must not be written as a claim: the contract's U-link gate fails at the first link.

### 2.5 Bot findings (described, not changed)

B1 (shrine-trace, V read): `internal/d2dsrc/items.go:281-316` lists shrines as snapshot objects and never reads `debug objects`, so the snapshot knows the class id and place, not the shrine's row or whether it is spent. The row roll being equal to game.exe (this section) means the bot may keep using the table odds (`shrine-trace.md` section 2.2) as the true distribution for Parm0 3 shrines, J; the stream position question (R1) does not change the odds, only which shrine is which.

### 2.6 Drill recipe (U until run, lab)

On the lab binary (`docs/forkdbg.md`): `debug act 1`, then `debug presets` and `debug objects` to list the shrines of Blood Moor with their rows; reload with the same `--seed` after entering the same levels in a different order (R2) and compare rows. The game.exe side is a live read of the shrine units' data byte `+4` by the lab lane (reading memory is always allowed); the matching seed requires the same game seed, U whether a lab game can be started with a fixed one.

## 3. Verdicts

| Candidate | Verdict | Next step, if any |
|---|---|---|
| Death-corpse D2 (75 percent step) | **Conditional plan, no pack today.** One claim is possible; the game-side rule is V read (S) and never run; the existing oracle cannot be extended (it hooks away the store); trivial value above clvl 60 | a lab card for `dc43_corpse.py` per 1.5; ranks below the timedstate D4 drill |
| Shrine row roll D4 | **NO PACK.** 0 of 200,000 differ (V run, doc dc38); nothing to fix. R1 (stream position) is a trace question, U | a trace card for R1 if the owner wants shrines pursued; drop the row from the pick table |

## 4. Matrix and shared-file text (proposed, not applied)

- `docs/upstream/next-pack-pick-2026-12-23.md`, ranked table: row 3 "Death-corpse D2: conditional plan, `corpseshrine-assessment-2026-12-23.md` section 1.5; oracle must run the real store path"; row 4 "Shrine row roll: NO PACK, 0 of 200,000 differ (dc38); residual R1 is a trace question".
- `docs/research/shrine-trace.md` section 6, D4: "closed, 0 of 200,000 (dc38-lane-d.md); stream position R1 open (corpseshrine assessment)".
- `docs/research/dc36-lane-b.md` D2: "oracle design in `corpseshrine-assessment-2026-12-23.md` 1.5; the dc36 oracle hooks the corpse-record store away, do not extend it by one call".
- Missing glossary term: "object seed" (the game's one per-game seed for object creation, `FUN_00546fa0`).
