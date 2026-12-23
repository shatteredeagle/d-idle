# timedstate D4 cheap gate (card tsd4)

> status: card tsd4, 2026-12-22. Offline: no live game, no d2d slot, nothing pushed or posted. Question: covstates2 D4 says d2d floors a monster state's length at 25 frames and game.exe keeps the length as given (0 = no end). Is there a REAL cell below 25 frames, does game.exe end it earlier than d2d, and is a PR worth building? Parent: `covstates2-trace.md` (Q1, Q4, D4), `upstream/pack-inventory-2026-12-17.md` (P08 row).

Tags: V run (game.exe's own code under the emulator), V read (disassembly, address named), D (patched 1.14d tables), S (d2d source, file:line), I inferred, U unverified.

## Verdict

**D4 is a Taunt-only deviation (Howl is not a cell), the rule differs (V run on the game side), but no PR is ready: the harness that would show it in d2d's own code does not exist, and "Taunt never ends in game.exe" rests on one missing timer (V read) with no live drill.** Park it behind the R4 drill (below); expected cost of a real PR about 7 hours. Not a dead end, not a gate-passed claim.

## Q1. Which real cells are below 25 frames?

1. **Taunt (137): length 0 at every level.** Skills.txt row: `auralencalc` blank, `srvdofunc` 71, `auratargetstate` taunt (D, `tsd4_rows.py`, patched MPQ stack). The do reads the `+0x60` calc through `FUN_00646ca0` at 0x5d8627 and stores it as the request length (V read 0x5d8570..0x5d86e8); d2d floors it: `std::max(length, 25)` (S, strike.cpp:2110 in the fork checkout at cde81fd94). So d2d: a Taunt state of 25 frames (1 s); game.exe: length 0.
2. **Howl (130) is NOT a cell. covstates2 Q4 listed it at length 0; that was the wrong function.** Skills.txt: Howl `srvdofunc` 22 (the nova do, `FUN_005c9b50`), `auralencalc` blank, Param5 = 75, Param6 = 25 (D). The blank `+0x60` read belongs to the Energy Shield function that follows 0x5c9b50 (the `call 0x56e970` at 0x5c9ccf is in that later function, not in 0x5c9b50: V read 0x5c9b50..0x5c9bf6 calls `0x56d400`, never `0x56e970`). Howl's Terror put is Howl's run `FUN_005ddd00`, which takes the length as an argument (`[ebp+0x14]` stored into the request at 0x5dddd2, the call at 0x5dddea: V read) and which d2d computes as `max(par5 + (level - 1) par6, 1)` = 75 frames and up, floor 1 not 25 (S, missiles.cpp:1313). So Howl lasts at least 75 frames in d2d; the caller's argument in game.exe is U (the missile that carries it was not run). Howl: no D4.
3. **Every other put**: the shortest curse cell is Dim Vision 43 frames (covstates2 Q4, V run), above the floor.

So the only real D4 cell is Taunt at length 0, any level. The "39,995 of 100,000" of covstates2 is not evidence (its generator draws lengths 0..24 for every skill, trace line 98).

## Q2. The run (V run, game side; d2d side is a transcription)

`tools/emu/tsd4_put.py` replaces cs2_put.py's generator with real lengths (Taunt 0, every other skill 43..2000) and runs its own `put` switch table: game.exe's `FUN_0056e970` under the emulator against the five d2d-vs-game variants (`Model`, the d2d rules as read, with the call-site floor transcribed). Command: `tools/emu/run-py.sh` form, `nice -n 19`, under `tools/agentrun.sh tsd4 --ttl 1800`, worker host load 28..35 at start (under 35).

| run | cases | d2d as read differs from game.exe | all five fixes | all fixes except D4 (no floor) |
|---|---|---|---|---|
| mix: all 17 skills, real lengths, seed 20261102 | 100,000 | 30,892 | 0 | **11,987** (accept flag differs in 0) |
| focus: Taunt only (137), real length 0, seed 1 | 20,000 | 20,000 | 0 | **20,000** (accept flag differs in 0) |

Reading: with the other four fixes applied (slot sharing, multi-state, Attract block, Battle Cry guard) and only D4 withheld, 11,987 of 100,000 real-length sequences still differ from game.exe; every sequence with a Taunt put differs (20,000 of 20,000 in the focus run); the accept flags are identical, only the remaining frames differ (d2d 25, game.exe "never"). With D4 added too, 0. So the rule difference is V run on the game side for Taunt at length 0: game.exe makes a node with no end.

**What this is not.** It is not a run of d2d's own code. The existing d2d-real harness (`cs2_run.sh`, `cs2_d2d_test.cpp`) no longer builds on the fork checkout: `Monster::cry` was removed (the merged covstates2 D1 fixes made the states one vector, states.cpp:78..109), and the build script points at a scratch checkout that no longer exists (`cs2_build.sh`: `~/d2d-lab/pr/sorcrest-d2d`). More important, the floor is not in `put_state`: it is in the do-function in strike.cpp:2110 (`Fight::...` kCurse/kConfuse/kAttract/kTaunt arm), so a put-level d2d harness only ever transcribes it. The "d2d side" of the table above is cs2_put.py's `Model` (floor `max(length, 25)`, transcribed from that line, tag S). I did not run it against `Fight`.

## Q3. Does game.exe really never end Taunt? (V read, partial)

- `FUN_0056e970` (the put) tests the length at 0x56eb00; only a non-zero length does `or ebx, 2` (0x56eb19) and the scheduler call `call 0x5417d0` (0x56eb1c); with length 0 neither runs, and `FUN_006251f0` takes end 0 (V read; the table in covstates2 Q1 gives the same, V run of the put with length 0: the node stays, end "never").
- Taunt's do (0x5d8570..0x5d875b, V read) after its put (`FUN_005c35c0` at 0x5d86e8) calls `FUN_005b0d70` and `FUN_005dd330(monster, null)` (clears the AI leader, +0xc -1, +0x10 1; d2d does the same, states.cpp:73..79 comment), then `FUN_00540e60` and `FUN_005417d0` with `(unit, 2, frame+1)`: **that event (type 2, one frame later) is a short event of the taunted unit, not the end of the state** (I: its handler was not read; U).
- Not read: what a monster think, a target change or the state's stat list does when the state has no end; whether `FUN_005c35c0` (the shared put wrapper) adds a timer of its own for a curse; the end callback default 0x56e900 only runs when something ends the node. Any of these could end Taunt earlier in game.exe than "never". So **"Taunt never ends in game.exe" is V read for the put and U for the whole game.**

Effect in d2d if game.exe is right (I): while the state lasts, `monster_states` (states.cpp:~600) adds Taunt's `damagepercent` (stat 25, Param3/4 = -5..-63 by level, skbarb-trace Q8 table) to `dmg_pct`; d2d drops it after 1 s, game.exe keeps it until death or a replacing curse. Taunt's to-hit stat is not applied by d2d either way (covstates2 line 72). Reach: a Barbarian with Taunt points; our bot has one point in two opt-in SoloLeveling variants (internal/plandata/build-sololeveling_barbarian_*.json) and the Barbarian is frozen (AGENTS.md Freeze); no profile casts it (B1).

## Deviation (one row)

| id | d2d | game.exe | tag | differential |
|---|---|---|---|---|
| D4' (narrowed D4) | Taunt put with length 0 floors to 25 frames (strike.cpp:2110); other states never reach the floor (shortest real curse 43, Howl 75) | length 0 = no end event (0x56eb00..0x56eb1c); Taunt's state stays | V run (put, game side), V read (Taunt do and put), D (cell); end by another path U | put-level: yes, `tsd4_put.py` (game side real, d2d side transcribed). d2d-real: a `Fight` level harness would be needed (cast Taunt at a monster, read the effect after 26 frames; oracle = the emulator put's node); not built |

## What a PR would need (verdict part 3)

1. R4 live drill first (recipe below): if game.exe's Taunt does end on its own, D4' is closed and nothing is built. 0.5 h of an operator's lab time, not run here.
2. Fix commit on a fork branch off upstream main: in strike.cpp:2110 give a Taunt put length 0 an "until forever" (`~0u`, as `Fight::start_state` already does for the player's states, covstates2 Q5) and a refresh with 0 keeps the old end; check that every reader of `curse.until` (states.cpp:90/600, missiles.cpp:1305, tick.cpp:933, pets.cpp:522/957, act5.cpp:44) tolerates it. About 1.5 h.
3. A `Fight`-level before/after harness (the put-level one cannot see the floor): mismatches before above 0, after 0, over the Taunt cell. About 3 h (the old `cs2_d2d_test.cpp` needs a rewrite for the vector `states` and `curse` slot and a loaded skills table).
4. Opus verifier (`d2-reviewer`, own harness), pr_guard, the pack under `docs/upstream/`. About 2 h.
Total about 7 h, plus a lab slot for step 1. Value is small (one Barbarian skill, frozen class): rank it behind the shrines and the other P08 rows.

## Bot findings

- **B1.** No bot code depends on Taunt's length: `internal/combat/mark.go:14` lists Taunt among the states a build may put on enemies as profile data; no profile in `internal/combat/classdata` casts it (grep, I). Nothing to change.

## Drill recipe (docs/forkdbg.md, docs/forkcheats.md; not run)

- **R4 (D4', U):** in the lab binary, Barbarian with Taunt, a stationary monster: `debug cast 137 unit <id>`, then `debug states` at 0 s, 2 s, 10 s, 60 s. d2d: gone by 2 s. game.exe expected: still on at 60 s (the I claim); if gone, read what ended it (monster think? `FUN_005dd330`'s follow-up?) before anything else. Reading `debug states` on game.exe itself needs the lab's game side (memory read of the unit's state list; operator, `docs/forkdbg.md`).
- **R5 (Howl, U):** `debug cast 130` and read Terror's remaining frames at level 1: d2d 75; game.exe expected the same if the caller's argument is `par5 + (lvl-1) par6`.

## Matrix updates (proposed text)

- `covstates2-trace.md` D4 row and Q4 line 70 ("594 below 25 frames, all of them Taunt and Howl (297 each)"): Howl's 297 are the wrong function (nova do); real: Taunt 297 cells at length 0, Howl none. Q1 line 13 ("Howl's length ... not traced") closes: Howl's length is the caller's argument, d2d 75 and up.
- `pack-inventory-2026-12-17.md` row 3 / queue item 5 (`timedstate-recheck`): D4 narrowed to Taunt; the 39,995 figure is inflated, the real-length figure is 11,987 of 100,000 (all-fixes-but-D4, mix) with every Taunt sequence differing; not a PR candidate until R4 and a `Fight`-level harness.

## Files

Read: `covstates2-trace.md`, `upstream/pack-inventory-2026-12-17.md`, `tools/emu/cs2_run.sh`, `cs2_put.py`, `cs2_d2d_test.cpp`, `cs2_build.sh`; fork checkout `components/game/fight/states.cpp`, `strike.cpp` (2100..2150), `missiles.cpp` (1294..1315); game.exe through `disasm.py` 0x5d8570.., 0x5ddd00.., 0x5c9b50.., 0x56eae6... Written: `tools/emu/tsd4_put.py`, `tools/emu/tsd4_rows.py`.

## Glossary

No new term needed.
