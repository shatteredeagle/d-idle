# PR candidate evidence pack: a state put with length 0 has no end (Taunt) (fid/timedstate-d4-r1)

> status: current, 2026-12-23 (card tsd4pack, TASK-75555, Sonnet; offline: no game, no d2d slot, no live drill; nothing pushed to GitHub or posted). Parent: `timedstate-d4-gate.md` (verdict: harness missing), `covstates2-trace.md` (D4). The fork branch is private; the commit below is on the private remote.

PROOF: incomplete

Reason, in order of weight: (1) gate 2: one link of the causal chain is U, "nothing else in game.exe ends a state that has no end" (section 5, C5); it needs the live drill R4 (lab card draft in section 7). (2) gate 5: no independent verifier report exists yet; none was run. (3) gate 4: the scripted state hashes (`tools/d2ddet`, `det.py`) were not run (blocker in section 6a) and six of the 22 related tests exit 77 (need game data), skipped. Everything else in the proof (gate 1, pr_guard, the one-claim scope) is done. Recommendation: no go yet; ask the lab for R4, then the verifier, then re-score.

## 1. The claim (one sentence)

game.exe's timed-state put (`FUN_0056e970`) stores an end (frame + length) only for a length that is not 0 (0x56eb00 `test eax, eax / je`, 0x56eb14..0x56eb1c); Taunt's Skills.txt row has no `auralencalc`, so its length is 0 at every level and its state has no end event; d2d floored every curse-do length at 25 frames (`strike.cpp`, `std::max(length, 25)`), so a taunted monster lost the state after one second.

Fix (one line plus a comment, `components/game/fight/strike.cpp` in the curse do): `until = length == 0 ? ~0u : now + max(length, 25) * 40`, the sentinel `Fight::start_state` already uses for a player state with no length.

## 2. Where it is

| Item | Value |
|---|---|
| Fork branch (private remote only) | `fid/timedstate-d4-r1`, one commit on upstream `4c5eb09ce` (upstream main of 2026-12-23, fetched), tip `f92130072` |
| Files | `components/game/fight/strike.cpp` (+3 -1), `tests/game/test_state_length.cpp`, `tests/state_length_cases.inc` (300 frozen game.exe answers), `tools/emu/state_length.py` (the oracle), `tools/emu/README.md` (one row) |
| Our copy of the oracle | `tools/emu/tsd4_fight.py` (this repo, same file; the fork's `state_length.py`) |
| Commit author | the owner's noreply identity, no Claude trailer, body 3 lines, `Agent: Claude Code` (contract rule, V read of `git log`) |
| pr_guard | `python3 tools/pr_guard.py upstream/main`: `0 FAIL, 0 WARN` (V run) |
| `tools/presubmit.py --quick` | printed nothing (V run) |

The harness this pack rests on is new: the old `cs2_run.sh` d2d-real binary no longer builds (`Monster::cry` was removed). `test_state_length` casts each put through `Fight::spot`, the real curse do (`kCurse` / `kTaunt` arm of `strike.cpp`), on a Monster in range, with typed-in Skills rows (`d2d::test::TestData`: made-up rows, no game data) and `auralen` set to the case's length; it reads `monster.curse` after every put.

## 3. Proof (V run: game side is `FUN_0056e970` under the emulator, d2d side is d2d's own compiled code)

Input domain: the 11 curse-bit skills that reach one curse node through the curse do (the ten curses of do 30: 66 Amplify Damage, 71 Dim Vision, 72 Weaken, 76 Iron Maiden, 77 Terror, 82 Life Tap, 87 Decrepify, 91 Lower Resist, 309 Defense Curse, 310 Blood Mana; and Taunt 137), skill levels 1 to 30, the length each skill has at that level from game.exe's own calc machine (`FUN_00646ca0`, V run: Taunt 0, the others 100 to 2,375 frames, none below 100), 1 to 4 puts in a row on one monster at the same frame (same skill again: refresh, lower level, higher level). Oracle output after each put: the node the unit holds, `state:skill:level:frames` or `perm` (end 0).

| run | cases | puts | d2d differs from game.exe BEFORE (parent `4c5eb09ce`) | AFTER (branch tip) |
|---|---|---|---|---|
| mix, all 11 skills, seed 20261223 | 100,000 | 249,955 (22,773 Taunt) | **16,950** | **0** |
| focus, Taunt in 60% of the picks, seed 7 | 100,000 | 250,335 (159,012 Taunt) | **81,379** | **0** |
| exhaustive: every single put (330) and every ordered pair (330 x 330) | 109,230 | | **18,930** | **0** |

Every one of the 16,950 / 81,379 / 18,930 differing cases is a Taunt node where game.exe shows `perm` and d2d `25` frames; the other node fields and every non-Taunt node are identical (a script over the three outputs: "Taunt perm-vs-25 only" equals the differing count, other 0). The number of differing cases equals the number of cases that hold a Taunt node.

Mutants of the fixed line (focus / mix, differing cases; the mutant is killed when above 0):

| mutant | focus | mix | |
|---|---|---|---|
| M2 `until = ~0u` (every curse never ends) | 56,189 | 96,651 | killed |
| M5 length 0 means forever only above level 1 | 2,856 | 556 | killed |
| M9 `length < 0` instead of `== 0` (the parent's behaviour) | 81,379 | 16,950 | killed |
| M11 `length <= 25` forever, no floor above | 0 | 0 | survives: equivalent, no real length is in 1..25 |
| M12 `length == 0` forever, floor removed | 0 | 0 | survives: equivalent, no real length is below 100 |

M11 and M12 only differ from the fix for lengths 1 to 24 (or below 25), which no skill has (limits, L2).

Related tests, run on the fixed branch (V run): `test_curse_gates`, `test_curse_put`, `test_monster_curse_area`, `test_shrine_curse_slot`, `test_taunt_leader`, `test_taunt_pick`, `test_taunt_after`, `test_life_tap`, `test_overseer_whip`, `test_area_walk`, `test_monster_foe_res`, `test_cloak_of_shadows`, `test_death_states_containers`, `test_minion_search`, `test_deaths_boss_hooks` and the new `test_state_length`: exit 0. `test_curse_resistance`, `test_target_cursed`, `test_iron_maiden`, `test_sk_resist`, `test_taunt_think`, `test_cursed_search_think` exit 77 (they need game data; not run). The new test fails on the parent (assertion on the first Taunt put) and passes on the tip.

## 4. Commands (worker host with the game data; paste in this order)

```sh
cd <fork checkout> && git switch fid/timedstate-d4-r1
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release && ninja -C build test_state_length
cd tools/emu && uv sync && export D2_MPQ_DIR=/path/to/data
set -o pipefail
uv run python state_length.py gen 100000 20261223 > cases.tsv
uv run python state_length.py game cases.tsv > game.tsv
../../build/tests/test_state_length --state-length < cases.tsv > d2d.tsv
uv run python state_length.py cmp game.tsv d2d.tsv          # tip: cases 100000, differing 0
uv run python state_length.py focus 100000 7 > f.tsv        # then the same three steps
uv run python state_length.py pairs 0 0 > p.tsv             # then the same three steps: 109230 cases
../../build/tests/test_state_length                          # OK: a state put with length 0 has no end
git checkout 4c5eb09ce -- ../../components/game/fight/strike.cpp   # the parent's rule: 16950 / 81379 / 18930 differ
```

In this repo (same oracle, same inputs): `tools/emu/run-py.sh tsd4_fight.py gen|focus|pairs ...` and `game`, `cmp` (worker host, `tools/agentrun.sh`).

## 5. Chain links

| # | Link | Tag | Note |
|---|---|---|---|
| C1 | Taunt's Skills row has `auralencalc` blank, level-independent length 0 | D (patched 1.14d table) and V run (calc machine gives 0 for levels 1..30) | `timedstate-d4-gate.md` Q1 |
| C2 | Taunt's do (`FUN_005d8570`) passes the calc as the put's length, unchanged | V read 0x5d8570..0x5d86e8 (no clamp), V run for the put it calls | not emulated end to end this pass (the do's put wrapper `FUN_005c35c0` is read, not run) |
| C3 | `FUN_0056e970` stores an end only when length is not 0 | V read 0x56eb00..0x56eb1c, V run (node end 0 for length 0 in 100k+ sequences) | hooked in the oracle: the node list, the scheduler call, the state flags; the rule itself is the real code |
| C4 | a refresh with length 0 leaves the old end (Taunt never has a finite old end) | V run | d2d overwrites the end on a same-level refresh; for Taunt the value is the same (`~0u`) |
| C5 | nothing else in game.exe removes the state | **U** (V read only for the put; the type 2 event at frame + 1 filed by Taunt's do is a think event of the taunted unit, its handler not read; no monster-think, target-change or stat-list path read) | live drill R4 (section 7) or a full read of the paths that call `FUN_006277e0` for state 27 |
| C6 | d2d's floor is exactly this line | V read (`strike.cpp`), V run (the before count) | |

Until C5 is settled, the claim as worded ("game.exe's Taunt has no end") is not proven; what is proven is "d2d ends Taunt at 25 frames, game.exe's put gives it no end", which is the rule difference. If the drill shows the state ends some other way (a think, a target loss), the claim narrows to "the state is not dropped at 25 frames" and the fix changes.

## 6. Callers, limits, measured effect

Callers of the changed `until` (all in the one arm, `strike.cpp`): `put_state` for the curses and Taunt (length 0 now `~0u`), Confuse and Attract `set()` (`set_until`, only if a divided length reaches 0: no real cell does), the special AI toggle (`ai_toggle`, no end read). Readers of `monster.curse.until` (all comparisons with `now_ms`, no arithmetic, V read of the grep): `states.cpp:92`, `pets.cpp:637,1107,1353`, `act5.cpp:58`, `missiles.cpp:1523,1673`, `tick.cpp:1120,1124`, `ai.cpp:3048`, `replication.hpp:174,187` (wire u32, `~0u` is a valid value), `debug_fight.cpp` (prints skill ids, not the end). What a taunted monster now does: its Taunt `damagepercent` (stat 25) and special AI 12 stay until it dies or a curse replaces it.

Limits:
- L1 Skills not in the input: Attract (86) and Confuse (81) (they change alignment and need the evil gate; their put is the same function but the gates are not modelled), Howl (130, length is the missile's argument), the non-curse states (Inner Sight, Slow Missiles, Battle Cry). The AiCurseDivisor cut of Dim Vision and Terror per difficulty is not exercised (the test data has no divisor); lengths are the undivided ones.
- L2 Lengths 1 to 24 and negative lengths: no skill has them; d2d keeps its floor of 25 there, game.exe keeps the length as given (a negative one ends at once). Not claimed, not changed.
- L3 The game side runs `FUN_0056e970` only; the do around it (`FUN_005d8570`, `FUN_005c35c0`) is read. The unit's state node list is a Python model (hooked), taken from `cs2_put.py`.
- L4 Skills rows on the d2d side are typed-in (made-up `auratarget` names except `taunt`, `dimvision`, `terror`), not the data tables; the lengths come from the case, not from d2d's calc evaluation of `auralencalc`.
- L5 All puts in a case are at the same frame; no time passes (the "after one second" part is the length rule, not a timer run).
- L6 No `tools/d2ddet` scripted-hash run, no clang-tidy, no whole-suite ctest (offline pass).

Measured effect: none (no statistic is used). Reach: one Barbarian skill; our bot never casts it and the Barbarian is frozen (`timedstate-d4-gate.md` B1).

## 6a. State hashes (follow-up 2026-12-23, V run for what ran, blocker for the rest)

- clang-tidy `misc-include-cleaner`: the two unused includes (`<outdoor.hpp>`, `<array>`) of `test_state_length.cpp` are removed (amended into the one commit, tip `f92130072`, private remote only). After the rebuild the 15 related data-free tests plus `test_state_length` exit 0; pr_guard 0 FAIL, 0 WARN.
- Built `d2d` from base `4c5eb09ce` and from the tip (both V run, binaries differ). The scripted determinism scenarios cannot run on them: `tools/d2ddet/pair.sh` (and the fork's `det.py`) drive the lab binary, which needs the lab patch set (a lockstep clock, `step`, `debug cast`, the journal); upstream `4c5eb09ce` has none of them (`--lockstep` is not an option of the built binary, V run `--help`; real-time frames). Also `pair.sh` compares two runs of one binary, so the base-versus-tip hash comes from running it once per binary, each built with the lab patches on top. Not done: it needs the patch set re-applied to both trees (conflicts expected) and a Barbarian scenario with Taunt, since the existing scenarios never cast Taunt and would be equal by construction. Recorded as gate-4 residual, not a pass. Offered check instead: the 300 frozen game.exe cases and 16 related tests above.
- Process note: I killed my own test d2d with a pattern `pkill` once; no other process was touched.

## 7. Lab card DRAFT for lane-lab (R4; not created, not run)

Question: in stock game.exe 1.14d, does a monster that Taunt has been cast on still carry the taunt state (States.txt state 27) 60 seconds after the cast, with the caster standing still and the monster unable to reach it?

Setup (lab, throwaway Barbarian with Taunt at level 1 and at 10, one stationary or walled-in monster): cast Taunt at the monster; read the monster's state list at 0 s, 2 s, 10 s, 60 s (the unit's state stat list; or the `damagepercent` of Taunt, stat 25, on the monster's merged stat list, `docs/d2-1.14d-memory.md` stat list rows). Same on the d2d lab binary: `debug cast 137 unit <id>`, `debug states` at the same times (`docs/forkdbg.md`).

Line to look for: game.exe still shows state 27 (or stat 25 at its Taunt value) at 60 s. d2d before the fix shows `curse=137` gone by 2 s; on `fid/timedstate-d4-r1` it stays. If game.exe drops it earlier, record the time and which event (monster think, target change) and send it back: C5 is then not "never".

## 8. Verifier

None attached. Required before any post: an independent `d2-reviewer` run with its own harness (try to break: a Taunt length that is not 0, a refresh with a finite old end, Confuse and Attract with a divisor that gives 0, Dim Vision on a swapped AI).

## 9. Commands not run (the owner's standing go applies only to a `PROOF: complete` pack)

```sh
git push origin fid/timedstate-d4-r1                       # GitHub fork; NOT run
gh pr create --repo psi29a/d2decomped --head <fork>:fid/timedstate-d4-r1   # NOT run
```

## 10. Matrix and ledger updates (proposed text)

- `covstates2-trace.md` D4 row: "Taunt only; BEFORE (d2d's own code, `Fight::spot`): 16,950 of 100,000 mix, 81,379 of 100,000 Taunt focus, 18,930 of 109,230 exhaustive pairs differ, all Taunt, 25 frames vs no end; fix on private branch `fid/timedstate-d4-r1` (tip `f92130072`), after 0; C5 U until R4."
- `timedstate-d4-gate.md` verdict: "the d2d-real harness now exists (`tsd4_fight.py` / fork `state_length.py`, `test_state_length`); the cost estimate of step 3 is spent; R4 and a verifier remain."
- `pack-inventory-2026-12-17.md` row 3 (P08): "D4' has a pack: `pr-timedstate-d4-evidence-pack.md`, PROOF incomplete (R4, verifier)".

## 11. Dead ends

- Putting the floor in `put_state` is wrong: the floor is in the do (`strike.cpp`), so only a `Fight`-level harness sees it (gate doc). A put-level d2d binary would only transcribe the line.
- The old `cs2_d2d_test.cpp` could not be revived (`Monster::cry` removed); `test_state_length` replaces it for the curse slot only.
- The build needs `D2D_BUILD_APPS=ON` even for one test (CMake references the `d2d` target in `add_test`).
