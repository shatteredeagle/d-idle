# PR4 setup ops: a game.exe differential to offer after the merge (plan)

> status: current, 2027-01-02 (card pr4diff, TASK-75742). Plan only: nothing run, built, pushed or posted. PR4 (#1309) is merged upstream; this is the differential we could offer afterwards. Follow-up lab card: pr4difflab (TASK-76324), section 7. Scope doc of the PR: [pr4-scope-2026-12-24.md](pr4-scope-2026-12-24.md).

Tags: V read = read this session (the upstream file named, read-only GET of `tests/runner/setup.cpp`, `setup.hpp`, `scenario.hpp` on upstream main); S = shown by an existing doc of ours (named, not re-checked); I = inferred; U = unverified. Every game.exe address below is S (a finished trace of ours) or I; none was re-read or run in this card. Nothing here counts as V run.

## 0. What a "differential" can mean for a setup op

A setup op is a test shortcut: game.exe has no `set_level` or `give` verb. So per op the oracle is not "the same function" but "the state game.exe's own code reaches for the same request" (a level-up, a drop, a monster make, a level enter, a quest write). Two ops (`rng_seed`, `set_stat`) have no game.exe counterpart to call; they get a weaker check, stated as such (I). The PR4 header already says the bodies make the same World calls as the lab's debug verbs and claims nothing about game.exe (V read, `setup.hpp` line 3); a differential is new evidence on top, not a repair of the PR.

## 1. Per op

| Op (d2d body, V read `setup.cpp`) | game.exe function to compare | Tag | Compare | Known deviation or trap |
|---|---|---|---|---|
| `rng_seed`: `world.rng = Rng{seed}` | None. The world stream is a d2d construct (`Rng{0x2545f491}` shared by every roll not a unit's or the game's); game.exe has the game seed, unit seeds `{low, 666}` and room seeds (`FUN_00530930` steps the game seed four times: regions, object seed, sunitproxy, quests) | S seedspawn-trace D-rows | Only that a fixed seed gives the same stream twice (already PR4's own test). No game.exe oracle | Not a differential; say so in the offer |
| `goto` level, x, y: `data.level`, `nearest_free` to cell or middle, `world.arrive` | Level enter: the warp/arrive path we traced (`FUN_00649970` server path plan, `FUN_006498a0` end from tile unit, `FUN_00648120` blocked end walked back). game.exe has no "middle of the level" rule; it places the hero at the entering warp's tile | S warp-walk-game-trace (V run there) | The one checkable part: the landing cell is walkable on d2d's own collision (collision-valid free spot). The "middle" default is a d2d choice with no game.exe side | Compare only what exists; an equality test of position to game.exe would be false by design (I) |
| `spawn` monster, count: `make_monster(data, row, x, y, fight.rng, difficulty, true, players)` | `FUN_00555230` (plain monster make, steps the unit seed) and `FUN_00573cb0` (per unit level stat 0xc, experience stat 0xd, life roll); Radament's `FUN_005a49b0` is the unique variant (tools/emu/d63_spawn.py) | S seedspawn-trace, xp-gold-trace, d63 | Per (row, difficulty, player count): class, level stat 12, experience stat 13, resists, flags, max-life range. NOT the rolled life value or the unit seed | Known D: d2d rolls life on the world stream, game.exe on the unit seed, and d2d leaves the unit seed one step behind (14,605 of 14,605 plain monsters, S seedspawn-trace section 3). A pass rule that compares life or drops would fail on a known deviation; exclude it explicitly |
| `give` code, quality, identified: `Loot::put` at the hero | Item maker `FUN_00557ab0` with quality argument 1 (item gen oracle `tools/emu/igo_probe.py`, S itemgen-oracle); finishing in `FUN_00565ab0` for sockets; `FUN_0055a2a0` for copies | S itemgen-oracle | Per (code, quality 1..8): quality byte, ilvl rule, base stats and required level, no-drop-socket rule. Not affix rolls across seeds unless the seed is given to both sides the same way | d2d item-generator gaps are already listed (S d2d-item-generator-gaps-2026-11-28); a fail there is a known gap, not a PR4 bug. The op also refuses codes without a flippy animation (d2d only) |
| `set_level` L: stat 12 = L, stat 13 = `exp_next[L-1]`, `panel_stats` refresh | Experience table read: `FUN_00611800(class, level)` (experience of a level) and `FUN_00611860(class, exp)` (level of an experience); the level-up handler `FUN_00570880` called from the award path at `0x57e510` (stat 13 += award, cap, then level differs -> level up + event 12) | S xp-award-trace, xp-gold-trace (V run on the award path) | (a) for L in 1..99 per class (MaxLvl, ExpRatio): `FUN_00611800` equals `exp_next[L-1]`, and `FUN_00611860` of that value returns L. (b) the derived stats `panel_stats` gives (life, mana, stamina) equal game.exe's level-up stat code: the player level-up is `FUN_00570880` (I, not read here; the merc level-up `FUN_00572840` is V run in mst_oracle.py and is NOT the player's) | The op sets no stat or skill points and does not refill life; a real level-up grants points and raises life. The compare must say "set_level equals the table and the derived stats", not "equals a level-up" |
| `set_stat` n, v (0..15): `stats.values[n] = v`, refresh | The stat setter `FUN_00627260` / `FUN_006270b0` / `FUN_00626920` (S fid-loadhp-trace: run for real inside the emulator) and getter `FUN_00625480` | S | Only the value round trip and the scaling: life, mana, stamina (stats 6..11) are x256 in game.exe (docs/d2-1.14d-memory.md line 197, R). Check the d2d `stats.values` scaling for 6..11 before any compare (U) | Not a rule: a raw write. Differential = "round trip equals game.exe's stat store on the same index and scale" only |
| `set_points` stat, skill: stats 4 and 5 | Stats 4 (stat points) and 5 (skill points) via the same setter; the only rule is how many a level-up grants (CharStats StatPerLevel, skill +1) | S memory doc (ids), I (grant) | Round trip only; no rule compared | None |
| `quest` word, flags: two bytes at `bits[2q]`, `bits[2q+1]`, then the join of quest q (1 den, 2 burial, 3 tools, 4 cain, 5 tower, 6 andy) and `world.chain(1)` | Quest records built by `FUN_00545d80` in a new game, looked up by `FUN_00543640(game, id)`; per-quest handlers (Radament hook `FUN_00599420` run natively in tools/emu/d63_quest_hook.py); the C->S 0x31 quest message trusts the client (S quest-msg-0x31) | S decomp73, d63, q31check | (a) the byte layout: game.exe's record word for quest id q is at the offset d2d writes (I: word index q over 48 words of 16 bits; U until the record layout is read against `FUN_00543640`). (b) the side effects of a flags value: after the same write, the quest state the game's handler reads equals d2d's join. Not in the existing traces: no game.exe run of a flags write followed by the handler | d2d's join calls are d2d code, game.exe reads the record in its handler; the compare is on the handler's output, not on "joins" |

## 2. The harness and its traps

Base: the lab emulator image (`docs/emu-image.md`), upstream's `tools/emu` modules `drlg`, `monsters` (`new_game`, `act_of`), `drops`, and our own `xp_award.py`, `mst_oracle.py`, `igo_probe.py`, `d63_*.py` as templates (S; they exist). The d2d side is a tiny C++ test that builds a `WorldSession`, applies ONE op, and prints the same key lines (pattern: `mst_d2d_test.cpp` against `mst_oracle.py`, diffed). Two text outputs, one diff (S, mercstats).

Traps, each earned by an earlier failure:

1. **Dropped return (pierce).** The pierce pack read a getter (`0x620bb0`, a unit-room getter) as the `dead` field and the harness threw away the return of `FUN_005adf10`, so 61.7k "diffs" were an artefact and the claim was refuted by the verifier (S pr-pierce-evidence-pack status line, verifier-pierce-2026-12-23). Rule: for every game.exe call record the return value and the address it came from, and print a positive control that the field can change (a case where the answer must differ).
2. **Zeroed record (hire-list).** The hire-list differential depends on the NPC record flag `[rec+0x23]` being non-zero; dumped records have it 0 for three NPCs and `[+0x20],[+0x21]` 0 everywhere, so a harness that builds a blank record compares nothing (S pr-hire-list-evidence-pack, hp_recs.py builds a real new game with `FUN_00536070`). Rule: boot a real game (`monsters.new_game`), never a zeroed unit or record; dump the record first and assert the fields the op depends on are non-zero.
3. **Stubbed hooks hide the rule.** `FUN_00625480` (stat getter) is stubbed in several harnesses (S playerdef-diff-resist-dr). For `set_level`, `set_stat`, `set_points` use the real stat store, or state that the harness compares the stub.
4. **Same seed, different stream.** Give both sides the same item seeds, or compare only non-rolled fields (spawn section 1, give). Do not diff rolled life or affixes across the world stream and the unit seed (known D, S seedspawn-trace).
5. **Origin time 0** reads as unset in some World times (U, `scenario.hpp` comment, V read): keep `origin_ms` at 2400.
6. **Scale.** Stats 6..11 are x256 (R, memory doc); a missing shift is a false fail.
7. **Not a level-up.** `set_level` is not game.exe's level-up (no points, no refill, section 1). The pass rule must not claim it.

## 3. Lab cost (I, from the sizes of earlier runs)

- Emulator work only: no game, no d2d slot, no live instance. Run on the worker host at nice 19 (capacity check first: idle + nice at least 25 percent), one process at a time through `tools/agentrun.sh`.
- Per op a script of 50 to 150 lines and one d2d probe of the same size; the XP grid (119,790 lines) and merc level-up (every row x levels 1..98) ran in minutes each (S). Expected total: about half a day of worker time for the 6 ops that have an oracle, 1 to 3 hours of emulator runtime, plus one d2d build of the PR4 test tree (about 10 to 20 minutes, S pr4-scope section 5).
- Opus verifier pass before any post (two passes were needed for PR3, S).

## 4. Pass rule (per op)

PASS = the two text outputs equal on every line of the declared input grid, AND the positive control differs (a deliberately wrong input changes the output), AND the harness prints the game.exe addresses it called with their return values. FAIL = one unexplained differing line. A line that differs on a listed known deviation (seed stream, item gap, `set_level` is not a level-up) is reported as KNOWN, not counted as PASS or FAIL. `rng_seed` and the `goto` middle rule are "no oracle", not PASS.

Grids (I, sized by the op): `set_level` classes x levels 1..99 (about 700 lines); `spawn` rows x 3 difficulties x 1..8 players; `give` codes x quality 1..8 (no affix compare); `quest` 48 words x flag patterns (0, 1, 0x2001, 0xffff, each bit) x the six joined quests; `set_stat`/`set_points` 16 stats x a few values.

## 5. Proof standing under the contract

Such a differential is a game.exe claim, so the upstream-pr contract's 100,000-case standard applies in letter only where a grid can reach it (`set_level` does not; `spawn` rows x difficulties does not either). Offer it as evidence attached to a question to the maintainer ("do you want a differential for the setup ops"), not as a PR, unless a deviation is proved with a fixed harness. Nothing is posted without the owner's go; the SR program's PRs sit outside the fidelity cap of 5.

## 6. Bot findings

None: the bot does not use these ops (test-only, World tier).

## 7. What lane-lab needs for pr4difflab (TASK-76324)

- Inputs: this doc; a checkout of the PR4 runner at upstream main, built tests-only (`cmake` as in pr4-scope section 5, Release, tests on, apps on); the emulator image with upstream `tools/emu` pinned as in `docs/emu-image.md`; the 1.14d game files and patched MPQ tables the emulator image already uses (read-only data directory).
- Deliverable in `docs/probes/pr4-setup-ops-differential.md`: a table op, command, game.exe address called, lines compared, PASS / FAIL / KNOWN / NO-ORACLE, and the two output files' sha256.
- Order: (1) `set_level` (cheapest: table, existing `FUN_00611800` / `FUN_00611860` plus `xp_award.py` style); (2) `quest` layout read of `FUN_00543640` and the handler (needs a new read, U today); (3) `spawn`; (4) `give`; (5) `set_stat` / `set_points` round trip; `rng_seed` and `goto` only as NO-ORACLE rows with the reason.
- Constraints: emulator only, no game, no d2d slot; nice 19, one process at a time, through `tools/agentrun.sh`; report the three traps of section 2 as checked (return values printed, records from `new_game`, positive control).
- Open question for the card: the player level-up function `FUN_00570880` was named by xp-award-trace but not read for derived stats (U); reading it is the first step of op 1(b).

## 8. Dead ends and U list

- U1: player level-up stat code (`FUN_00570880`) not read here. U2: quest word layout vs `FUN_00543640`. U3: d2d `stats.values` scale for stats 6..11. U4: whether the `spawn` compare should use the unique variant (`FUN_005a49b0`) for any row. U5: the upstream test tree still builds on a hand-listed CMake; a new probe needs his naming (S pr4-scope U8).
- Not done: no run, no read of game.exe in this card; all addresses are S from the traces named.
