# decomp51: the d2d side of the Fallen Shaman raise reach, run on d2d's real think (card decomp51, 2026-12-09)

> status: research, current. Closes the open half of D1 of `decomp49-fallen-pack-raise-trace.md` (game.exe side V run there; the d2d side was V read of an inline lambda). Docs and `tools/emu/dp51_*` only: the fork checkout (`~/d2d-lab/fork/src`, branch `didle/line-ci-nosndio`, head `cbd04ef7b`) was only READ; the harness and the draft patch live in a scratch copy of its source under `~/d2d-lab/scratch-dp51` (private lab, not this repo: GPL, docs/decisions.md). Nothing pushed, nothing posted, no game, no d2d slot.

Tags: **V run** game.exe's own code under the emulator, or d2d's own code compiled and run; **V read**; **D** MPQ table; **I** inferred; **U** unverified.

## 0. Answer in six lines

1. **The d2d side is now V run, with d2d's real think.** A small test in a scratch copy of the fork (`tests/game/test_dp51_shaman_raise.cpp`, section 2) calls the REAL `monster_update` on real 1.14d MonStats (`fallenshaman1` with its Normal `aip4` 24 and the corpse of its own `fallen1` minion at a controlled offset); the shaman's think picks the corpse when `skill_unit` is set to it (Resurrect, skill 181).
2. **Grid result (the 3,844 cases of decomp49 E4 plus the 4 far corpses, aip4 in 10/24/26/40, dx and dy -60..60 step 4): game.exe equals the linear rule everywhere (decomp49 V run); d2d at the head differs from game.exe in 3,256 of 3,844 grid cases and 4 of 4 far corpses (3,260 of 3,848).** d2d's answers equal its own expression `dx^2 + dy^2 <= aip4^2` in 3,848 of 3,848, so the harness runs the code the lambda is (V run).
3. **d2d's reach is a 24 subtile disc (aip4 24, farthest raised corpse on the dy 0 line: dx 24); game.exe's is the whole level in practice (the limit is 576 against a LINEAR distance, 500 subtiles away is still found).** With aip4 24 the d2d disc holds 113 of the 961 grid offsets game.exe raises; at aip4 10 it holds 21.
4. **A 1-line draft patch (text, section 6) makes d2d equal game.exe: after 0 of 3,848 differ (V run, patched scratch build); before 3,260.** The fork's own `test_monster_ai`, `test_monster_thinks`, `test_ai_group2` and `test_ai_after_death` still pass on the patched scratch build (exit 0).
5. **Size in real packs (I, section 4):** every shaman pack of Cold Plains and Stony Field is shaman-led (game.exe's room fill, V run: 24.5 shamans per Cold Plains and 3.5 per Stony Field per seed, 2 to 6 Fallen each, D); a corpse is out of d2d's reach whenever the hero kills the pack more than about 5 cells from the shaman, which is every ranged fight. Blood Moor has no shaman at all in Normal (V run, 8 seeds).
6. **PR candidate: yes (local, text only), pending the independent verifier (d2-reviewer).** Mismatches before 3,260, after 0, with d2d's code running on both sides; the patch is not applied to the fork and not committed there.

## 1. Method (and why not the other two ways)

| Way | Verdict |
|---|---|
| A small C++ harness of the rules lib (the `mon_shaman_corpse_harness.cpp` method) | no: the rule is an inline lambda in `Act1Ai::fallen_shaman` (`components/game/ai/act1.cpp:44-62`), not a `rules::` function; a harness cannot call it. Extracting it is the patch itself. |
| The control channel verbs (`docs/control_channel.md` in the fork, docs/forkdbg.md) | no verb exposes the raise decision; a live drill is slow (a spawn, a kill, steps) and needs a d2d slot: recipe in section 5, not run. |
| **A test of the fork's own kind: `tests/game/test_*.cpp` linking `game`, calling the real `monster_update`** (`test_ai_after_death_rise.cpp`, `test_usable_corpse.cpp` are the models) | **used.** Real think, real `Act1Ai::fallen_shaman`, real `corpse_place`; real MonStats from the emulator's MPQ dir. |

Scene per case (`test_dp51_shaman_raise.cpp`, about 70 lines, in `~/d2d-lab/scratch-dp51/tests/game/`): an open 140 x 140 tile map (700 subtiles), shaman at subtile (100, 300), its minion `fallen1` at (100 + dx, 300 + dy) with `leader = 0`, `hit_points = 0`, mode DD (a usable corpse: `usable_corpse()`), one living foe 25 subtiles away so the think runs (a foe beyond about 8 cells keeps the shaman in its wake search and it never thinks the Fallen Shaman think: found the hard way, section 7), `aip[3]` of the type set per case, `Rng` seeds fixed (so the shaman's rolls are the same in every case and only the corpse differs). Up to 120 frames of `monster_update` (40 ms); the answer is 1 when `skill_unit` is the corpse (the cast of Resurrect starts, `ai.cpp:1855`), else 0. The first think raises in the picked cases (mode A2, skill 181, `skill_unit` 1) and does something else (walks, mode WL) in the others.

Build (scratch copy, never the fork checkout): `tar --exclude=./build --exclude=./.git` of `fork/src` into `~/d2d-lab/scratch-dp51`, `cmake -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=ON -DD2D_WERROR=OFF -DD2D_FFMPEG_PREFIX=<an existing ffmpeg prefix>` in `~/d2d-lab/scratch-dp51-build`, `nice -n 19 ninja -j6 test_dp51_shaman_raise` (341 steps, about 4 minutes, load 22 to 25 on the worker host). The binary reads `aip4 dx dy` lines, needs `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` (`~/d2d-lab/emu/env.sh`), runs the 3,848 cases in 1 second.

Oracle: `tools/emu/dp51_game_oracle.py` is `dp49_raise.py` with one addition, a dump of the game's answer for every E4 case (`docs/research/data/decomp51-game-grid.txt`: `aip4 dx dy game_found`, 3,844 + 4 lines; run: `D2_LABRUN_HOST=<worker> D2D_JOB=dp51 tools/emu/run-on-worker.sh --ttl 1500 dp51_game_oracle.py 0`). The comparison is `tools/emu/dp51_d2d_raise.py GRID BEFORE_BIN AFTER_BIN` (output kept in `docs/research/data/decomp51-d2d-run.txt`).

## 2. Results (V run, both sides)

| | game.exe vs d2d, grid 3,844 | far corpses (dx 100, 200, 400, 500; aip4 24) | d2d vs its own expression `dx^2 + dy^2 <= aip4^2` |
|---|---|---|---|
| d2d at the head (before) | **3,256 differ** | 4 of 4 differ (game finds all, d2d none) | 0 of 3,848 differ |
| with the draft patch (after) | **0 differ** | 0 differ (found at dx 500) | 3,260 differ (it is the linear rule now) |

Per aip4 (found out of 961 grid offsets): game.exe 961, 961, 961, 961 (the linear limit `aip4^2` is at least 100 and the grid's farthest offset is 87); d2d before 21 (aip4 10), 113 (24), 137 (26), 317 (40); d2d after 961 each.

Why every grid offset is found by game.exe: the limit is `aip4` SQUARED (100 to 1600) and the metric is the LINEAR `near_distance` (about the larger axis less the shaman's size 2), so only a corpse about `aip4^2` subtiles away is out of reach: 576 at aip4 24, that is a whole map (Cold Plains and Stony Field are a few hundred subtiles across, D: DS1 sizes not read here, I).

## 3. Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 | Does d2d's raise decision use the expression `other.leader == self && dx^2 + dy^2 <= aip4^2` (`ai/act1.cpp:55-56`) as read? | yes: d2d's real think equals it in 3,848 of 3,848 cases | V run |
| Q2 | Is d2d's reach 24 subtiles with `aip4` 24? | yes: farthest raised dx at dy 0 is 24; 113 of the 961 grid offsets | V run |
| Q3 | Does the metric or the limit matter beyond the grid? | the fix changes only the metric: with `near_distance(dx, dy, size) <= aip4^2` d2d finds the corpse at dx 500 and equals game.exe at all 3,848 cases | V run |
| Q4 | Does the shaman's size (2, MonStats2 via `type_info.size`) equal game.exe's `FUN_00620510` (2)? | yes, 2 for `fallenshaman1` in both | V run (d2d: probe print; game: decomp49 E4) |
| Q5 | Does a raise at any distance have a second gate in d2d (range, a line test) after the pick? | no in the code read: `corpse_place` tests only the corpse's spot (mask 0x3c01, crowd), the do (`ai.cpp:2478-2486`) takes `skill_unit` with no distance test; game.exe's do has none either (decomp49 Q5). The effect of the cast on a corpse 400 subtiles away (the unit being raised in d2d) was not stepped to the end: the cast started (mode A2, skill 181), nothing more | V run (cast start), V read (do) |

## 4. Deviation D1 and its size in packs

**D1 (d2d vs game.exe)**: a non-unique Fallen/Shaman raises own-minion corpses within `near_distance <= aip4^2` (game.exe, V run) vs `dx^2 + dy^2 <= aip4^2` (d2d, V run). Differential: built, `dp51_game_oracle.py` plus the scratch test. D4 to D7 of decomp49 unchanged.

Real packs (D, V run population, I for the fight geometry):

- game.exe's room fill (`ms_spawn.py` through `ms_run.sh`, seeds 1 to 8, Normal, units per seed, `docs/research/data/decomp51-act1-pop.txt`): Blood Moor 99.1 units, **0 shamans**, 55.3 Fallen; Cold Plains 204.2 units, **24.5 shamans** (all `fallenshaman1`, 187 of 196 plain, the rest unique/champion flags), 107.6 Fallen; Stony Field 151.5 units, **3.5 shamans**, 15.4 `fallen1` and 31.1 `fallen2`. MonStats: `fallenshaman1` to `5` have `minion1` = their Fallen row and PartyMin 2 to PartyMax 6 (D): the packs are shaman-led, so the own-leader rule of both sides holds for them.
- So the deviation can matter on Cold Plains (about 24 shaman packs per game, each about 4 Fallen) and on Stony Field (about 3.5), not in Blood Moor in Normal.
- A raise is out of d2d's reach when the corpse is more than 24 subtiles (4.8 cells) from the shaman. The Fallen notice at about 8 cells and charge the hero; the shaman's think (`rules/ai/thinks/act1.hpp:194-202`) only raises, fires, or circles 3: it does not follow. A hero who fights at 5 or more cells from the shaman (every ranged fight, a Sorceress at range 8 or more) therefore leaves nearly every corpse outside d2d's disc but inside game.exe's reach (I: the geometry of a live pack was NOT measured: no game, no fight run; a live drill of section 5 gives the number).
- Direction and size: game.exe re-raises the pack from anywhere (HARDER), d2d only near the shaman (EASIER); with one shaman per pack and `aip1` 45 percent raise per think (aip `45,60,100,24,15` for `fallenshaman1`, V run print) the effect is the number of extra raises, U until the drill.

## 5. Drill recipe (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md; written, not run)

On the lab binary (`debug spawn`, `debug kill`, `step`, `dump monsters`): `debug goto 3` (Cold Plains), `debug spawn fallenshaman1 1 near` with `debug spawn fallen1 3 near`; confirm the shaman is the leader in `dump monsters`; move the hero 40 or more subtiles away (cheat teleport), `debug kill` a Fallen; `step 25` at a time up to 400 steps and watch the corpse's mode. Expected: head: the corpse stays DD while the shaman is more than 24 subtiles from it; patched: the shaman casts (mode A2) and the corpse rises (S1/NU) from any distance. The same on game.exe is decomp49's V run. To count raises per pack: `debug kill` all Fallen of the pack at the hero and count raises over 600 steps, head vs patched binary.

## 6. Draft patch (text only: NOT applied to the fork, not committed, not posted; the user decides)

One line in `components/game/ai/act1.cpp`, `Act1Ai::fallen_shaman` (head `cbd04ef7b`), applied only in the scratch copy:

```diff
@@ -52,7 +52,7 @@
             const int off_x = subtile(other.unit.x) - x, off_y = subtile(other.unit.y) - y;
             const int base = game_data.monsters.types[std::size_t(other.type)].base;
             return unique(monster) ? d2d::rules::shaman_corpse_reach(base, other.boss == Boss::champion, unique(other), off_x, off_y, input.aip[3])
-                                   : other.leader == int(self) && off_x * off_x + off_y * off_y <= input.aip[3] * input.aip[3];
+                                   : other.leader == int(self) && d2d::rules::near_distance(off_x, off_y, type_info.size) <= input.aip[3] * input.aip[3];
         };
```

Plus the comment above it: the non-unique group search is `FUN_005dcda0`: `FUN_005dc380` (the linear `near_distance`, minus the searcher's size) against `aip4` squared; decomp49 Q6, decomp51. That is well under 20 lines (1 changed line). A PR would add (a) the rule moved to `rules::shaman_group_reach(off_x, off_y, size, aip4)` (so the harness method `mon_shaman_corpse_harness.cpp` can call it) and (b) an oracle line set from `decomp51-game-grid.txt` in the fork's `tools/emu/` run by ctest as `mon_shaman_corpse` is. The in-code test used here (real `monster_update`) is the stronger of the two and can go in as `tests/game/test_shaman_group_raise.cpp` with the grid file as input.

Effect to weigh before any PR (I): the patch makes the d2d Fallen Shaman raise packs the way game.exe does, which makes Act 1 shaman packs harder for every hero, the lab bot and d.idle included (the bot finding B1 below). The user decides whether d2d (a faithful reimplementation) should follow.

## 7. Dead ends and limits

- First scene had a foe 40 or more subtiles away (or none): the shaman never reached its think (the generic wake search idled at 1,000 ms steps, `next_act` +1,000) and the pick was 0 for every offset including dx 4. A foe 25 subtiles away makes it think at once. The decision measured is the think's, with the first-think rolls fixed by the seed: a different seed changes which think raises, not whether the corpse is in the set (not varied: U for the rate).
- The cast of Resurrect at 400 subtiles was started, not run to its do: the raise do is the code at `ai.cpp:2478` (V read).
- Spawn geometry (how far apart the shaman and its Fallen stand when the pack wakes) is not in `ms_spawn` output (no positions): I.
- The 4 far corpses are only at aip4 24 (dx 100/200/400/500, dy 0): the grid proves the rule, the far rows prove the reach.

## 8. Bot findings (described, NOT changed)

- B1 `internal/combat/target.go:76, 219, 330-336` (kill-first `shaman`, `meleeKillFastReach = 8`): unchanged from decomp49 B1. With the d2d fix a living shaman re-raises the pack's corpses from anywhere (what game.exe does); the bot's melee kill-first drop beyond 8 subtiles then leaves raisers alive. Today (d2d head) it does not matter beyond 24 subtiles.

## 9. Matrix-cell updates (proposed text; no matrix file is edited here)

- MA24 (pack integration): "UPDATE 2026-12-09 (decomp51, decomp51-shaman-raise-d2d-harness.md): the d2d side of the shaman raise reach is V run: real `monster_update` on real MonStats equals `dx^2 + dy^2 <= aip4^2` in 3,848 of 3,848, game.exe's linear rule differs in 3,260 (3,256 of 3,844 grid + 4 far); the one-line `near_distance` patch makes the two equal (0 of 3,848). Local PR candidate, text only."
- F2 row (`act1-monster-fidelity-2026-12-04.md`): "d2d side V run (decomp51); size in packs: Cold Plains 24.5 and Stony Field 3.5 shaman packs per seed, none in Blood Moor Normal (V run)."

## 10. Reproduce

```sh
. ~/d2d-lab/emu/env.sh
D2_LABRUN_HOST=<worker> D2D_JOB=dp51 tools/emu/run-on-worker.sh --ttl 1500 dp51_game_oracle.py 0    # writes /tmp/d2agent-dp51/dp51_oracle_grid.txt
python3 -I tools/emu/dp51_d2d_raise.py docs/research/data/decomp51-game-grid.txt <before test binary> <after test binary>
D2_LABRUN_HOST=<worker> D2D_JOB=dp51pop tools/emu/run-on-worker.sh --ttl 1500 ms_run.sh ms_spawn.py 1-8 2,3,4 0   # the population
```

## 11. Report items for the coordinator

- No glossary term missing.
- Independent verification (d2-reviewer, own harness) is due before the patch text becomes a PR: the harness and the patched scratch tree stay in `~/d2d-lab/scratch-dp51` (private lab, a copy of fork head `cbd04ef7b` plus the one line).
