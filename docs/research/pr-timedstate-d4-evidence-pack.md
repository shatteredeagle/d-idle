# PR candidate evidence pack: a state put with length 0 has no end (Taunt) (fid/timedstate-d4-r2-fix)

> status: narrowed 2026-12-23 (card d4narrow, TASK-75715) after the independent verifier (`docs/upstream/verifier-timedstate-d4-2026-12-23.md`, verdict INCOMPLETE, not refuted, GO on the narrowed claim once gate 4 is done). The claim below is the narrowed one; the old wording ("game.exe's Taunt has no end") is withdrawn. Earlier status: current, 2026-12-23 (card tsd4pack, TASK-75555, Sonnet; offline: no game, no d2d slot, no live drill; nothing pushed to GitHub or posted). Parent: `timedstate-d4-gate.md` (verdict: harness missing), `covstates2-trace.md` (D4). The fork branch is private; the commit below is on the private remote.

> status update 2027-01-04 (card d4rufffix, TASK-76402): the branch to post from is now `fid/timedstate-d4-r2-fix` (private remote, tip `930201485`: r2 `2a2c4fd8e` plus ONE commit renaming the unused loop variable at `tools/emu/state_length.py:242`, ruff B007; V `git ls-remote`). The owner squashes r2 + the ruff fix (or cherry-picks both) at post time; his committer step covers that final squashed tip. `presubmit --quick` on it: 0 FAIL, 4 WARN; pr_guard 0/0; tests and differentials re-run: `docs/upstream/timedstate-d4-r2-fix-result.md`. Gate 4 was recomputed on the r2 base (2027-01-02, `docs/upstream/d4-gate4-result-r2.md`, section 8b).

> status update 2027-01-04 (card d4packfix, TASK-76400): rebased to r2 (`fid/timedstate-d4-r2`, tip `2a2c4fd8e`, upstream base `578d3e3ef`) and edited per the round-2 verifier (INCOMPLETE, not refuted; the report is in the coordinator's cache, its wording is used verbatim in 8a). The r2 test re-run is in `docs/upstream/timedstate-d4-r2-tests.md`. Where a section below still names r1 (`f92130072`, `4c5eb09ce`) it says so: that is the history of the measured gate-4 run.

PROOF: complete except gate 7 (author and committer set by the owner at post time; section 9). The owner's standing go does not apply until that step is done and the owner says go per post.

Reason (round 2, 2027-01-04): the claim is the narrowed one with the owner's wording "Taunt never ends, like game.exe" plus its downstream effect (8a). Gate 2 passes (section 5); gate 5 has two verifier rounds (round 2: INCOMPLETE, not refuted, GO once the edits and the r2 test re-run are in; both are in: `docs/upstream/timedstate-d4-r2-tests.md`). REMAINING before PROOF can read complete: (1) gate 7: the committer of the r2 commit must be the owner, set by the owner at post time (section 9; never forged here); (2) the verifier's last look at the gate-4 row only. Gate 4 (recomputed on the r2 base, 2027-01-02, lane-lab, V, read from stored traces; `docs/upstream/d4-gate4-result-r2.md`): lab builds `lab-d4r2-base` 1ad9684f3c (upstream 578d3e3ef + the lab patch set) and `lab-d4r2-tip` e92e51a3f0 (= base + the two r2-fix commits 2a2c4fd8e7 and 930201485b); existing scenario 3x500 steps IDENTICAL (sha256 57c909ae), taunt-ctl 1000 frames/201 samples IDENTICAL (203f7fb9), full-bot pair seed 23, 5000 ticks, 10,783 commands IDENTICAL (journals byte-equal per side; one seed only), taunt scenario (debug cast 137 on a Zombie) DIFFERENT in 199 of 201 samples, first at frame 25, deterministic across 2 runs per binary; field split: nothing at frame 15, only m3.curse at frames 25/26 (until 2000 base vs 4294967295 tip), m3.core and m3.more join from frame 50, player sections by frame 1000 (which field inside core/more/player moves is not traced, U); m1 and m2 never differ. Same numbers as r1. Limits of the gate-4 recompute, stated plainly: (a) Part A, the six exit-77 tests, was NOT re-run on r2 in the recompute, r1's result stands for it (S); the 15 data-free tests, test_state_length and the 5 game-data tests were re-run separately on r2 (tests doc); (b) the full-bot pair is ONE seed (23), one pair of runs per binary (U for more seeds); (c) Amplify Damage (non-zero length) not run in the scenario (no Barbarian skill); (d) the lab line was merged into upstream 578d3e3ef for this run (one merge, 19 conflicted files; lab framefeed and cursor devctl verbs dropped, not needed for gate 4; upstream's new World/Player/Fight/Hero/Pet/Monster/Missile members are not hashed by the lab statehash guards; the lab's merc_heal_acc is gone), so the lab hash is the lab build's, not upstream's d2d.statehash. The owner's author+committer step (section 9) remains; PROOF stays 'incomplete' until the verifier's last look at the gate-4 row and that step. Every post needs the owner's go; the SR/upstream cap applies.

## 1. The claim (one sentence, narrowed)

In game.exe a state put with length 0 gets no end, and the end sweep never ends it (the put, `FUN_0056e970`, stores an end and sets flag bit 2 only for a length that is not 0: 0x56eb00 `test eax, eax / je`, 0x56eb14..0x56eb1c; the only timed end, `FUN_00627460`, frees nodes only with bit 2 and end <= frame). Taunt's Skills.txt row has no `auralencalc`, so its length is 0 at every level, and its put is such a put. d2d floored every curse-do length at 25 frames (`strike.cpp`, `std::max(length, 25)`), so a taunted monster lost the state after one second. NOT claimed: that nothing else in game.exe ever removes Taunt's state while the monster lives (Limits L7).

Fix (one line plus a comment, `components/game/fight/strike.cpp` in the curse do): `until = length == 0 ? ~0u : now + max(length, 25) * 40`, the sentinel `Fight::start_state` already uses for a player state with no length.

## 2. Where it is

| Item | Value |
|---|---|
| Fork branch (private remote only) | post from `fid/timedstate-d4-r2-fix`, tip `930201485` (V `git ls-remote`): `fid/timedstate-d4-r2` (`2a2c4fd8e`, one commit on upstream `578d3e3ef`) plus one ruff commit; the owner squashes both. r2 itself is unchanged (V). The r1 branch (`fid/timedstate-d4-r1`, tip `f92130072`, base `4c5eb09ce`) is the history of the gate-4 run only |
| Files | `components/game/fight/strike.cpp` (+3 -1, V `git diff --stat 578d3e3ef fid/timedstate-d4-r2`: 5 files, 739 insertions, 1 deletion), `tests/game/test_state_length.cpp`, `tests/state_length_cases.inc` (300 frozen game.exe answers), `tools/emu/state_length.py` (the oracle), `tools/emu/README.md` (one row) |
| Our copy of the oracle | `tools/emu/tsd4_fight.py` (this repo, same file; the fork's `state_length.py`) |
| Commit author and committer | author: the owner's noreply identity, no Claude trailer, body 3 lines, `Agent: Claude Code`. COMMITTER of `2a2c4fd8e` is `Claude <noreply@anthropic.com>` (V read, `git log --format='%an|%cn'`; the r1 commit had the owner as committer, the cherry-pick onto r2 changed it). Gate 7 needs authored AND committed as the owner: **committer set by the owner at post time** (step in section 9; this pack and its agents never rewrite the commit or forge an identity) |
| pr_guard | `python3 -I tools/pr_guard.py upstream/main HEAD`: `0 FAIL, 0 WARN` (V run on r1 and on r2-fix `930201485`, exit 0) |
| `tools/presubmit.py --quick` | r1: printed nothing (V run). r2: 1 FAIL (ruff B007, `tools/emu/state_length.py:242`), 4 WARN (V run 2027-01-04; `docs/upstream/timedstate-d4-r2-tests.md`). r2-fix `930201485`: 0 FAIL, 4 WARN (same four, V run; `docs/upstream/timedstate-d4-r2-fix-result.md`) |

The harness this pack rests on is new: the old `cs2_run.sh` d2d-real binary no longer builds (`Monster::cry` was removed). `test_state_length` casts each put through `Fight::spot`, the real curse do (`kCurse` / `kTaunt` arm of `strike.cpp`), on a Monster in range, with typed-in Skills rows (`d2d::test::TestData`: made-up rows, no game data) and `auralen` set to the case's length; it reads `monster.curse` after every put.

## 3. Proof (V run: game side is `FUN_0056e970` under the emulator, d2d side is d2d's own compiled code)

Re-run on r2 (2027-01-04, card d4packfix, V run; details, commands and exit codes in `docs/upstream/timedstate-d4-r2-tests.md`): the oracle answers are byte-identical to the r1 ones; d2d on r2 differs in 0 of 100,000 / 100,000 / 109,230; the parent rule (`strike.cpp` of `578d3e3ef`, same harness) differs in 16,950 / 81,379 / 18,930; mutants M2 / M5 / M9 killed with the same counts as below. The counts in the table below are the r1-base run; they are equal.

Input domain: the 11 curse-bit skills that reach one curse node through the curse do (the ten curses of do 30: 66 Amplify Damage, 71 Dim Vision, 72 Weaken, 76 Iron Maiden, 77 Terror, 82 Life Tap, 87 Decrepify, 91 Lower Resist, 309 Defense Curse, 310 Blood Mana; and Taunt 137), skill levels 1 to 30, the length each skill has at that level from game.exe's own calc machine (`FUN_00646ca0`, V run: Taunt 0, the others 100 to 2,375 frames, none below 100), 1 to 4 puts in a row on one monster at the same frame (same skill again: refresh, lower level, higher level). Oracle output after each put: the node the unit holds, `state:skill:level:frames` or `perm` (end 0).

| run | cases | puts | d2d differs from game.exe BEFORE (parent rule, upstream `578d3e3ef`; the same counts were measured on the r1 base `4c5eb09ce`) | AFTER (branch tip) |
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

Related tests on r2 and its parent `578d3e3ef` (V run today, table in the tests doc): all 15 data-free tests and `test_state_length` exit 0 on r2, the same 15 exit 0 on the parent; the 5 game-data tests exit 0 with data on both (77 without); `test_sk_resist --resist` d2d output is byte-identical r2 vs parent (67,628 cases); `tools/presubmit.py --quick`: 1 FAIL (ruff B007 at `tools/emu/state_length.py:242`, a harness loop variable) and 4 WARN on r2; fixed on `fid/timedstate-d4-r2-fix` (0 FAIL). The r1 run follows (V run on r1): `test_curse_gates`, `test_curse_put`, `test_monster_curse_area`, `test_shrine_curse_slot`, `test_taunt_leader`, `test_taunt_pick`, `test_taunt_after`, `test_life_tap`, `test_overseer_whip`, `test_area_walk`, `test_monster_foe_res`, `test_cloak_of_shadows`, `test_death_states_containers`, `test_minion_search`, `test_deaths_boss_hooks` and the new `test_state_length`: exit 0. `test_curse_resistance`, `test_target_cursed`, `test_iron_maiden`, `test_sk_resist`, `test_taunt_think`, `test_cursed_search_think` exit 77 (they need game data; not run). The new test fails on the parent (assertion on the first Taunt put) and passes on the tip.

## 4. Commands (worker host with the game data; paste in this order)

```sh
cd <fork checkout> && git switch fid/timedstate-d4-r2-fix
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
git checkout 578d3e3ef -- ../../components/game/fight/strike.cpp   # the parent's rule (r2 base): differing counts in the tests doc
```

In this repo (same oracle, same inputs): `tools/emu/run-py.sh tsd4_fight.py gen|focus|pairs ...` and `game`, `cmp` (worker host, `tools/agentrun.sh`).

## 5. Chain links

| # | Link | Tag | Note |
|---|---|---|---|
| C1 | Taunt's Skills row has `auralencalc` blank, level-independent length 0 | D (patched 1.14d table) and V run (calc machine gives 0 for levels 1..30) | `timedstate-d4-gate.md` Q1 |
| C2 | Taunt's do (`FUN_005d8570`) passes the calc as the put's length, unchanged | V read 0x5d8570..0x5d86e8 (no clamp), V run for the put it calls | not emulated end to end this pass (the do's put wrapper `FUN_005c35c0` is read, not run) |
| C3 | `FUN_0056e970` stores an end only when length is not 0 | V read 0x56eb00..0x56eb1c, V run (node end 0 for length 0 in 100k+ sequences) | hooked in the oracle: the node list, the scheduler call, the state flags; the rule itself is the real code |
| C4 | a refresh with length 0 leaves the old end (Taunt never has a finite old end) | V run | d2d overwrites the end on a same-level refresh; for Taunt the value is the same (`~0u`) |
| C5 | no timed end and no generic sweep ends the node (the claim as narrowed) | **V read + D**: no remover that can name state 27 for a hostile monster: V read for the 40 node removers (state sources classified in `timedstate-d4-c5-trace.md` Q3), D for the tables (name scan, States flag columns), I for the closure; the one table-driven end for a curse node is `FUN_005cec90` (Cleansing stat 110), which an enemy is never a target of (S: palaura filter 0x12003). `FUN_005cedc0`'s record +0x48 (U2) is closed for the aura do `FUN_005cf010` (V read, round 2: record +0x48 = skill row +0x94 passivestate, 0x5cf0a3..0x5cf0b2; D: no Skills.txt row names taunt there); the other five callers' +0x48 sources are not read (I, table argument) | residual U1 (the AI function's indirect calls), U3 (the 15 register-state end setters), U4 (convert-then-Cleansing), U6 (numeric state ids): `timedstate-d4-c5-trace.md`. The folded call graph is not evidence |
| C6 | d2d's floor is exactly this line | V read (`strike.cpp`), V run (the before count) | |

What is proven (gate 2, narrowed): "d2d ends Taunt at 25 frames; game.exe's put gives a length-0 state no end and its end sweep never ends it", which is the rule difference the fix removes. If a live drill (R4) ever showed the state ending some other way (a think, a target loss), the fix would still be right for the 25-frame drop; only the wording "has no end" would be wrong, and it is not used.

## 6. Callers, limits, measured effect

Callers of the changed `until` (all in the one arm, `strike.cpp` r2; V read of the r2 tree): `put_state` for the curses and Taunt (`strike.cpp:2537`, length 0 now `~0u`), Confuse and Attract `set()` (`strike.cpp:2512-2514`, `set_until`, only if a divided length reaches 0: no real cell does), the special AI toggle (`ai_toggle`, `strike.cpp:2538`, no end read). Readers of `monster.curse.until` on r2 (V read of the grep; all comparisons with `now_ms` except two, no arithmetic): `states.cpp:95`, `pets.cpp:703,1186,1469`, `ai/act5.cpp:61`, `missiles.cpp:1548,1698`, `tick.cpp:1123,1127` (1127 hands `curse.until` on to `put_state`), `ai.cpp:3138`, `setup.cpp:579` (the pet cure: a friendly pet only, a hostile Taunted monster is not reached), `replication.hpp:183,196` (wire u32, `~0u` is a valid value), `state_hash.cpp:311` (hashes `curse.until` via `out.t`, the sentinel maps to its own value), and `inactive.cpp:44-50` `end_states` (new on the r2 base, absent on r1: `std::min(until, now_ms)` ends a `~0u` curse correctly). `end_states` is the room-freed caller: a freed room's live monsters lose their states (game.exe: `FUN_0052d240 -> 005433f0 -> 005431f0 -> 005421a0`, comment at `inactive.cpp:96`, V read in round 2), so a Taunted monster also loses Taunt when its room is freed, in both. `debug_fight.cpp` prints skill ids, not the end. What a taunted monster now does: its Taunt `damagepercent` (stat 25) and special AI 12 stay until it dies, its room is freed, or a curse replaces it.

Limits:
- L1 Skills not in the input: Attract (86) and Confuse (81) (they change alignment and need the evil gate; their put is the same function but the gates are not modelled), Howl (130, length is the missile's argument), the non-curse states (Inner Sight, Slow Missiles, Battle Cry). The AiCurseDivisor cut of Dim Vision and Terror per difficulty is not exercised (the test data has no divisor); lengths are the undivided ones. Whether a divided length can reach 0: see section 6b (no).
- L2 Lengths 1 to 24 and negative lengths: no skill has them; d2d keeps its floor of 25 there, game.exe keeps the length as given (a negative one ends at once). Not claimed, not changed.
- L3 The game side runs `FUN_0056e970` only; the do around it (`FUN_005d8570`, `FUN_005c35c0`) is read. The unit's state node list is a Python model (hooked), taken from `cs2_put.py`.
- L4 Skills rows on the d2d side are typed-in (made-up `auratarget` names except `taunt`, `dimvision`, `terror`), not the data tables; the lengths come from the case, not from d2d's calc evaluation of `auralencalc`.
- L5 All puts in a case are at the same frame; no time passes (the "after one second" part is the length rule, not a timer run).
- L7 (U, `timedstate-d4-c5-trace.md` section 11): U1 the AI function (indirect calls: AI think tables, state callbacks), U2 record +0x48 (closed for `FUN_005cf010`, the other five callers I only), U3 the 15 register-state end setters; the rest of the old list of removers is classified. The folded call graph is not evidence: the earlier "depth 4 / depth 6 to 8" reading is withdrawn. Taunt still ends at death, when another curse replaces it, and when its room is freed (section 6), in both programs. Not read: curable cures reaching a hostile monster (J: they act on the player side). Closing it: the R4 drill (section 7).
- L6 No `tools/d2ddet` scripted-hash run, no clang-tidy, no whole-suite ctest (offline pass).

Measured effect: none (no statistic is used). Reach: one Barbarian skill; our bot never casts it and the Barbarian is frozen (`timedstate-d4-gate.md` B1).

## 6a. State hashes (follow-up 2026-12-23, V run for what ran, blocker for the rest)

- clang-tidy `misc-include-cleaner`: the two unused includes (`<outdoor.hpp>`, `<array>`) of `test_state_length.cpp` are removed (amended into the one commit, tip `f92130072`, private remote only). After the rebuild the 15 related data-free tests plus `test_state_length` exit 0; pr_guard 0 FAIL, 0 WARN.
- Built `d2d` from base `4c5eb09ce` and from the tip (both V run, binaries differ). The scripted determinism scenarios cannot run on them: `tools/d2ddet/pair.sh` (and the fork's `det.py`) drive the lab binary, which needs the lab patch set (a lockstep clock, `step`, `debug cast`, the journal); upstream `4c5eb09ce` has none of them (`--lockstep` is not an option of the built binary, V run `--help`; real-time frames). Also `pair.sh` compares two runs of one binary, so the base-versus-tip hash comes from running it once per binary, each built with the lab patches on top. Not done: it needs the patch set re-applied to both trees (conflicts expected) and a Barbarian scenario with Taunt, since the existing scenarios never cast Taunt and would be equal by construction. Recorded as gate-4 residual, not a pass. Offered check instead: the 300 frozen game.exe cases and 16 related tests above.
- Process note: I killed my own test d2d with a pattern `pkill` once; no other process was touched.

## 6b. AiCurseDivisor cell check (card d4narrow, read-only, no run this pass)

Question (verifier A7): does any AiCurseDivisor cell divide a curse length down to 0, which would make the fix `length == 0 ? ~0u` fire for a skill other than Taunt?

- The divisor applies to four states only: `FUN_005c3400` returns 1 for state 0x17 (dimvision) and 0x38 (terror), and the divide `FUN_005c37a0` (signed `idiv` by the DifficultyLevels dword at +0x1c) is called at 0x5c384e / 0x5c388b in the curse do and at 0x5c3c85 (Attract do) and 0x5c3fd0 (Confuse do) (V read, `covstates2-trace.md` Q4, `skcurseval-trace.md` Q5; the field names +0x1c = AiCurseDivisor and +0x6d = difficulty are I). AiCurseDivisor is 1 / 2 / 4 for Normal / Nightmare / Hell (D, DifficultyLevels.txt, `docs/probes/pactnative.md`): never 0, so there is no division fault and no zero divisor.
- Taunt (state 27) is not one of the four states: no divide on its length, and its undivided length is 0 at every level (D: blank `auralencalc`; V run `FUN_00646ca0`, 5,049-cell table in `covstates2-trace.md` Q4). 0 stays 0 whatever the difficulty. So no AiCurseDivisor cell turns a non-zero Taunt length into 0, and none is needed to make Taunt's 0.
- The four divided skills (Dim Vision 71, Terror 77, Confuse 81, Attract 86), minimum after the divisor over skill levels 1..99, Hell (divisor 4), skill level 1 (`ln34` = Param3 at level 1, Param3 100..500, so this is the skill-level-1 floor, not a character-level one), no synergy: Dim Vision 175/4 = 43, Terror 200/4 = 50, Confuse 250/4 = 62, Attract 300/4 = 75 frames (V run, `tools/emu/cs2_len.py`, from `covstates2-trace.md` Q4; re-derived from Skills.txt in round 2, D + V read). Of the 5,049 cells (17 skills x 99 levels x 3 difficulties), the 594 below 25 frames are all Taunt and Howl (297 each); Howl is the other zero, but it is do 22 `kNova` (`components/rules/combat/skills.hpp:149`, V read of r2), not this arm, so the fix cannot touch it (its length comes from the missile, not traced: U, outside this claim). Only Taunt has a blank `auralencalc` among the rows that reach the arm (do 6, 30, 59, 61, 71; D, round 2).
- Answer: **no AiCurseDivisor cell divides a length to 0 for Taunt (V read + D: Taunt is not divided), and none does for the other three curses either at skill level 1 (V run floor 43)**. Caveats: a higher skill level only raises lengths (`ln34` rises with level, D); Attract and Confuse's own divide at 0x5c3c85 / 0x5c3fd0 is read at the call sites only (`skcurseval-trace.md` D3, U for their internal rule); the d2d side with a divisor is still not exercised by `test_state_length` (L1).

## 7. Lab card DRAFT for lane-lab (R4; not created, not run)

> status: no longer required for gate 2 (narrowed claim, section 5). Kept as the drill for L7 if the owner wants the full "nothing else removes it". The gate-4 card text is in `docs/upstream/d4-gate4-card-draft.md`.

Question: in stock game.exe 1.14d, does a monster that Taunt has been cast on still carry the taunt state (States.txt state 27) 60 seconds after the cast, with the caster standing still and the monster unable to reach it?

Setup (lab, throwaway Barbarian with Taunt at level 1 and at 10, one stationary or walled-in monster): cast Taunt at the monster; read the monster's state list at 0 s, 2 s, 10 s, 60 s (the unit's state stat list; or the `damagepercent` of Taunt, stat 25, on the monster's merged stat list, `docs/d2-1.14d-memory.md` stat list rows). Same on the d2d lab binary: `debug cast 137 unit <id>`, `debug states` at the same times (`docs/forkdbg.md`).

Line to look for: game.exe still shows state 27 (or stat 25 at its Taunt value) at 60 s. d2d before the fix shows `curse=137` gone by 2 s; on `fid/timedstate-d4-r2-fix` it stays. If game.exe drops it earlier, record the time and which event (monster think, target change) and send it back: C5 is then not "never".

## 8. Verifier

Attached: `docs/upstream/verifier-timedstate-d4-2026-12-23.md` (Opus, own audit of the harness, TASK-75714). Verdict INCOMPLETE, not refuted: no counterexample, no pierce-class harness defect, no test cheat; gate 2 passes for the narrowed claim; gate 4 open. Its A7 (a divided length reaching 0) is answered in section 6b. A fresh verifier note is needed only if the claim or the fix changes.

## 8a. PR body DRAFT (narrowed; owner wording 2027-01-04; not posted, every post needs the owner's go)

Title: `fight: a curse put with length 0 has no end (Taunt)`

Body:
> In the 1.14d binary the timed-state put stores an end only for a length that is not 0, and the end sweep only frees nodes that carry an end. Taunt's Skills.txt row has no `auralencalc`, so its length is 0 at every level and a taunted monster keeps the state with no end. The curse do here floored every length at 25 frames (`std::max(length, 25)`), so a taunted monster lost it after one second.
>
> The fix is one line: `until = length == 0 ? ~0u : now + max(length, 25) * 40`, the same sentinel `Fight::start_state` uses for a player state with no length. New test `test_state_length` casts every curse-bit skill at levels 1..30 through the real `Fight::spot` and compares with 300 answers recorded from the original code. Scope: only a length that is exactly 0; no real length is below 100 for any other skill, and after the AiCurseDivisor the lowest is 43 frames (Dim Vision at Hell, skill level 1).
>
> Taunt never ends, like game.exe: its state has no timed end. It still ends, in both, when the monster dies, when its room is freed, or when another curse replaces it. Because the taunted monster keeps special AI 12, its later behaviour changes: in a scripted run the taunted monster's state differs from frame 50 and the player's state by frame 1000; no other unit differs.
>
> Limits: the oracle runs `FUN_0056e970` only (the do and wrapper are read, not run); the unit's node list is a model; d2d's rows are typed in; all puts in a case are at one frame; Attract, Confuse and the do-6 states are not in the generated domain; we did not prove that nothing else in game.exe removes the state while the monster lives (indirect calls from the AI think and 15 register-state setters are unread). The "no other monster differs" evidence comes from OUR lab build's state hash (the lab patch set merged onto upstream 578d3e3ef; new upstream members are not hashed by it), with one scenario and one seed for the full-bot pair; it is not upstream's `d2d.statehash` and cannot be reproduced with upstream's tools. What was measured: the taunted Zombie's curse differs from frame 25 (until never ends instead of now + 1000 ms), its core/more sections follow from frame 50 and the player's sections by frame 1000 (which field is not traced); the other Zombies never differ.
>
> presubmit (`tools/presubmit.py --quick`, 0 FAIL, 4 WARN, each expected): data-gating `tests/game/test_state_length.cpp:4`: the test uses typed-in rows and no game data, the warning comes from the wording of the comment naming Skills.txt; doc-claims `tools/emu/README.md:118`: the README row describes the new oracle, its "all/every" wording is about the generated case domain, not a claim about the game; build skipped: `--quick` skips builds, the test was built and run separately (see the tests doc); gcc: no `compile_commands.json` in the tree, the tests were built with the project's Ninja build.
>
> Reproduce (worker with the game data; the oracle needs `D2_MPQ_DIR`):
> ```
> git switch fid/timedstate-d4-r2-fix
> cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release && ninja -C build test_state_length
> cd tools/emu && uv sync && export D2_MPQ_DIR=/path/to/data
> uv run python state_length.py gen 100000 20261223 > cases.tsv
> uv run python state_length.py game cases.tsv > game.tsv
> ../../build/tests/test_state_length --state-length < cases.tsv > d2d.tsv
> uv run python state_length.py cmp game.tsv d2d.tsv     # cases 100000, differing 0
> ../../build/tests/test_state_length                     # OK
> git checkout 578d3e3ef -- ../../components/game/fight/strike.cpp   # rebuild and rerun: the parent's rule differs
> ```
> (`focus 100000 7` and `pairs 0 0` are the other two sets.)
>
> Agent: Claude Code

Notes for the poster (not part of the body): the phrase "no other unit differs" rests on the gate-4 run on the r2 base (`docs/upstream/d4-gate4-result-r2.md`, V read; same numbers as the r1 run `d4-gate4-result.md`). The player-section difference at frame 1000 is a behaviour consequence (a taunted monster that keeps chasing and hitting), not traced field by field (U).

## 8b. PROOF score (rounds 2 to 4, 2027-01-04 and 2027-01-02, after cards d4packfix and d4rufffix)

| gate | state |
|---|---|
| 1 Differential | numbers in section 3 (r2 re-run in `docs/upstream/timedstate-d4-r2-tests.md`); reproduce commands in 8a |
| 2 Addresses | narrowed claim, section 5 (V read, round 2 re-derived the chain); pr_guard 0/0 (S) |
| 3 Statistics | none |
| 4 Scope | related tests and `presubmit.py --quick` re-run on r2 and its parent: the tests doc. **Gate-4 state hashes recomputed on the r2 base 2027-01-02 (`docs/upstream/d4-gate4-result-r2.md`): identical except the Taunt scenario, where only the taunted Zombie's curse differs at frames 25/26, then core/more from 50 and player sections by 1000 (U which field).** Limits of the gate-4 recompute, stated plainly: (a) Part A, the six exit-77 tests, was NOT re-run on r2 in the recompute, r1's result stands for it (S); the 15 data-free tests, test_state_length and the 5 game-data tests were re-run separately on r2 (tests doc); (b) the full-bot pair is ONE seed (23), one pair of runs per binary (U for more seeds); (c) Amplify Damage (non-zero length) not run in the scenario (no Barbarian skill); (d) the lab line was merged into upstream 578d3e3ef for this run (one merge, 19 conflicted files; lab framefeed and cursor devctl verbs dropped, not needed for gate 4; upstream's new World/Player/Fight/Hero/Pet/Monster/Missile members are not hashed by the lab statehash guards; the lab's merc_heal_acc is gone), so the lab hash is the lab build's, not upstream's d2d.statehash. The owner's author+committer step (section 9) remains; PROOF stays 'incomplete' until the verifier's last look at the gate-4 row and that step. |
| 5 Verifier | rounds 1 to 4, same independent reviewer (reports: `docs/upstream/verifier-timedstate-d4-2026-12-23.md`, `verifier-timedstate-d4-round2.md`; rounds 3 and 4 in the coordinator's cache). Round 2 INCOMPLETE not refuted; round 3 INCOMPLETE not refuted, four of five findings PASS, text edits left (done); round 4 (2027-01-02): gate-4 recompute content check PASS (lab base-to-tip diff matches 578d3e3ef to 930201485 hunk for hunk; only the strike.cpp blob index and a +7 line offset from lab journal notes differ, none in the curse arm), pack limits (a)-(d) PASS; one text edit left (the Limits sentence above, done). Verdict: GO pending the owner's author+committer step (section 9) and the owner's go per post. |
| 6 Limits | the Limits block in 8a |
| 7 Their rules | author is the owner's noreply identity; **committer must be the owner too: set by the owner at post time** (section 9); `Agent: Claude Code` in the PR body; commit body 3 lines |
| 8 Spacing | not checked (U) |

## 9. Commands not run (the owner's standing go applies only to a `PROOF: complete` pack)

Gate-7 step, owner only, at post time (the committer step covers the final squashed tip of r2 + the ruff fix, `fid/timedstate-d4-r2-fix`): the r2 commit's committer is `Claude <noreply@anthropic.com>`; the owner sets himself as committer (his own identity, his own command, e.g. `git commit --amend --no-edit --reset-author` run by him with his own git config, then the private push and the new tip recorded here). No agent rewrites `2a2c4fd8e` or forges the identity; the verifier's step 1 is this step. The owner's step sets AUTHOR and COMMITTER on the squashed commit (the ruff commit's author is Claude too, not only its committer) and keeps r2's 3-line message (subject, one body line, `Agent: Claude Code`).

```sh
git push origin fid/timedstate-d4-r2-fix                      # GitHub fork; NOT run
gh pr create --repo psi29a/d2decomped --head <fork>:fid/timedstate-d4-r2-fix   # NOT run
```

## 10. Matrix and ledger updates (proposed text)

- Narrowed (card d4narrow): the `covstates2-trace.md` D4 row ends "C5 narrowed: V for the timed end and the generic sweeps (verifier), the rest L7 U; AiCurseDivisor cannot give 0 (section 6b); gate 4 open". Replace its "C5 U until R4" below accordingly.

- `covstates2-trace.md` D4 row: "Taunt only; BEFORE (d2d's own code, `Fight::spot`): 16,950 of 100,000 mix, 81,379 of 100,000 Taunt focus, 18,930 of 109,230 exhaustive pairs differ, all Taunt, 25 frames vs no end; fix on private branch `fid/timedstate-d4-r2` (tip `2a2c4fd8e`, base `578d3e3ef`; r1 tip `f92130072`), after 0; C5: V read + D, residual U1..U3 in `timedstate-d4-c5-trace.md`."
- `timedstate-d4-gate.md` verdict: "the d2d-real harness now exists (`tsd4_fight.py` / fork `state_length.py`, `test_state_length`); the cost estimate of step 3 is spent; R4 and a verifier remain."
- `pack-inventory-2026-12-17.md` row 3 (P08): "D4' has a pack: `pr-timedstate-d4-evidence-pack.md`, PROOF incomplete (R4, verifier)".

## 11. Dead ends

- Putting the floor in `put_state` is wrong: the floor is in the do (`strike.cpp`), so only a `Fight`-level harness sees it (gate doc). A put-level d2d binary would only transcribe the line.
- The old `cs2_d2d_test.cpp` could not be revived (`Monster::cry` removed); `test_state_length` replaces it for the curse slot only.
- The build needs `D2D_BUILD_APPS=ON` even for one test (CMake references the `d2d` target in `add_test`).
