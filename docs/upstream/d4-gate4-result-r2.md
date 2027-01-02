# Gate 4 result on the r2 base: the Taunt length-0 candidate (timedstate D4), base 578d3e3ef vs tip with the r2 fix

> status: current (2027-01-02, recompute order of 2027-01-04 lab lane brief: recompute on the r2 base, no carry-over from r1). Written by lane-lab from runs it made itself on the worker host, all V (read from the stored traces and journals after the runs). Replaces `docs/upstream/d4-gate4-result.md` (r1, base 4c5eb09ce) for the r2 pull request; the r1 doc stays as history. Nothing was posted, pushed to GitHub or commented. Card text: `docs/upstream/d4-gate4-card-draft.md`.

Tags: V = run or read by lane-lab on 2027-01-02 (how stated); S = secondary; U = not shown.

## Verdict

**Gate 4 on r2: same result as on r1.** Everywhere the fix does not act the hashes are identical (existing, taunt-ctl, and the full-bot journals byte-for-byte). In the Taunt scenario the whole state differs from frame 25, because the taunted Zombie's curse end time is never-ending on the tip. With the field split the difference at frames 25 and 26 is exactly one section, `m3.curse` (V). Later frames add the taunted monster's core and more sections, and by frame 1000 the player's `pl.id`, `pl.unit`, `pl.items`, `pl.timers` (V: which sections; U: which field inside them). So the claim must stay worded as before: **Taunt never ends, like game.exe**, with the downstream behaviour change named, not "only the curse field moves".

## Builds (V: built and run here)

Upstream 578d3e3ef (fork main at the r2 base) + the lab patch set (lockstep clock, `step`, `debug cast`, journal, the scenario runner and statehash). The lab line was merged into upstream (one merge, 19 conflicted files; took upstream for CI files, docs, Python tests and the moved automap code, kept the lab side for the lockstep clock, scenario app, `debug` verbs, and re-applied `menu choose` and the lockstep `screenshot` deferral on upstream's new code), then five build fixes. All branches are on the private remote.

| | fork branch | tip | binary | md5 prefix |
|---|---|---|---|---|
| base | `lab-d4r2-base` | `1ad9684f3c` | `d2d.lab6-d4r2base` | `1c641405` |
| tip | `lab-d4r2-tip` | `e92e51a3f0` | `d2d.lab6-d4r2tip` | `6b20ab1f` |
| base + 4 debug commits | `lab-d4r2-base-dbg` | `7845460624` | `d2d.lab6-d4r2base-dbg` | `74617a8d` |
| tip + 4 debug commits | `lab-d4r2-tip-dbg` | `8610103d6b` | `d2d.lab6-d4r2tip-dbg` | `b6ddef6b` |

- The tip is the base plus the r2 fix cherry-picked on top: `2b6a0b1d8` (= `2a2c4fd8e7` on `fid/timedstate-d4-r2`: A state put with length 0 has no end, `components/game/fight/strike.cpp` 4 lines plus its test) and `e92e51a3f` (= `930201485b` on `fid/timedstate-d4-r2-fix`, the ruff B007 rename). The diff base to tip is those two commits only (5 files: strike.cpp, the new test and cases file, the emu script and its README line). `fid/timedstate-d4-r2` and `fid/timedstate-d4-r2-fix` were not touched.
- The 4 debug commits (lab only, never upstream) are the r1 ones: `D2D_SR_SPLIT=1` splits each monster hash into `.core .curse .states .more` and prints `sec <name> <fnv>` lines; `debug states` prints the curse until. They applied without conflict on both.
- Build fixes on the base (lab patch maintenance after 2,381 upstream commits, one commit): the scenario runner's event count (17: upstream added `Quake` and `QuestLogs`; their fields are not described, U), `level_builder.hpp` includes, the `merc_stats` and `hireling_row` expansion argument, the lockstep clock's wall origin in the new `run_windowed`, and the statehash size guards. **The guards again follow upstream: new members of World, Player, Fight, Hero, Pet, Monster, Missile, UnitState, Spawning, Npc, Level, d2s::Header are NOT hashed (U what they would show); `merc_heal_acc` no longer exists upstream and is dropped from the hash.** Both sides hash the same members, so the comparison is fair; the limit is that a difference in an unhashed member would not show.
- Not re-applied on the merge: the lab's `framefeed` and `cursor` devctl verbs (not needed for gate 4; the code that used `cursor off` stays, so the verb is gone, not the draw guard).
- Build: one build directory each, Release, `-DD2D_WERROR=OFF`, `nice -n 19`, `ninja -j2`, one flock serialising the four builds.
- Driver: ops repo `tools/d2ddet/d4gate4.py` (branch `agent/d4gate4`, r1 commit `d49bb6b64`, now also on its main) with `--lockstep --seed 3`, a fresh d2d process per run in a private slot; `pair-ft2.sh` for the full bot (bot `d2bot.det-d4`, seed 23, 5000 ticks). Field split: a copy of the driver that prints the full `hash` reply at frames 15, 25, 26, 50, 100, 300, 1000 (kept on the worker host, lab only).

## Part B: state hashes (V)

| step | scenario | base vs tip | evidence |
|---|---|---|---|
| 2 | `existing`: passive Zombie, Blood Moor, 3 x 500 steps | IDENTICAL | 4 samples, 0 differ, final sha256 `57c909ae...` equal; repeated once per binary (same) |
| 2 | `taunt-ctl`: the Taunt scenario with no cast, 1000 frames | IDENTICAL | 201 samples, 0 differ, final sha256 `203f7fb9...` equal; repeated once per binary (same) |
| 3 | `pair-ft2.sh` seed 23, 5000 ticks, the full bot, 10,783 commands | IDENTICAL | journal A of base and journal A of tip are byte-identical (md5 `bb6f82ed...`, 2,120,082 bytes); journal B of base and of tip are byte-identical too (md5 `30f37d2f...`, 2,120,613 bytes); the commands-only compare of A vs B is identical on both sides |
| 4 | `taunt`: Barbarian, `debug cast 137` on a spawned Zombie, 1000 frames | DIFFERENT | 199 of 201 samples differ, the first at frame 25 (the cast is queued at frame 15); 189 of 201 differ in the rounded hash (first at 75); two runs per binary gave the same traces (base vs base repeat, tip vs tip repeat: byte-identical), so the difference is deterministic |

Reading: the control (same scenario, no cast) is identical, so step 4's difference comes from the cast; the cast is the one place the fix acts (`until` of a length-0 Taunt: no end instead of 25 frames). Same numbers as r1 (199 of 201, first at 25, 189 rounded).

Step 3 is stronger than in r1: both runs of each binary completed (r1 compared one complete journal from each side). An A and a B run differ in bytes on the same binary (different sizes: the start-up replies and a read verb race, the same cause r1 named), but the commands the bot sent are identical, and base A equals tip A and base B equals tip B byte-for-byte. One seed, one pair of runs per binary (U for more seeds). A first attempt ran the two pairs at the same time on the same port range; the second run of each failed at start (address in use) and its journals were discarded and rerun with separate ports.

## Field-level diff (V: D2D_SR_SPLIT=1, debug builds, the taunt scenario, each binary run twice with identical results)

| frame | sections that differ, base vs tip |
|---|---|
| 15 (before the cast lands) | none |
| 25 and 26 | only `m3.curse` (the taunted Zombie); `debug states`: base curse 137/1 until 2000 (now + 1000 ms), tip until 4294967295 (never ends) |
| 50, 100, 300 | `m3.curse`, `m3.core`, `m3.more` (base's curse has expired and `debug states` shows none, the tip keeps it) |
| 1000 | the same three plus the player's `pl.id`, `pl.unit`, `pl.items`, `pl.timers` |

`m1` and `m2` (the other Zombies) never differ; no other section differs (59 sections hashed per frame). Which field inside `core`, `more` and the player sections moves is U (not traced; most likely the Zombie behaving differently with and without the curse, as in r1). The debug builds' whole-state hash differs from the plain builds' (the split adds the per-monster sections), so the debug traces are compared only with each other.

## What could not be shown

- Part A (the six exit-77 tests) was not re-run on r2 in this recompute: r1's result stands for that part (S); the brief asked for the hashes. The fork carries `tests/game/test_state_length.cpp` on the tip; it was not built or run here (U).
- Amplify Damage (a non-zero length put) was not run; the Barbarian has no such skill (same limit as r1).
- Other seeds and other scenarios than the three (U).
- The new upstream members are not hashed (see Builds).

## Writes after start

0. Every `debug` verb in the driver is a lab-verb setup write on a throwaway no-save character before the measured sample (ADR 0014); the bot pair runs send no write (`writes after start: 0`, V: a count over journal A of the base run finds no `debug points`, `paygold`, `give`, `set`, `spawn` or `goto` command; other write verbs not enumerated, U). No measured gate run, no play claim.
