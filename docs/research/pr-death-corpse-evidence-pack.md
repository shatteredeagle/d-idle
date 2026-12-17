# PR candidate evidence pack: death penalty, the corpse's experience (fid/death-corpse-exp-r3, re-authored from r2)

> status: current, 2026-12-17 (card mbrun, TASK-74962). Sources: the body [../upstream/bodies/death-corpse-exp-body.md](../upstream/bodies/death-corpse-exp-body.md), [dc36-lane-b.md](dc36-lane-b.md) section 7 (the first runs, base of 2026-11-16), the pack inventory `docs/upstream/pack-inventory-2026-12-17.md` (branch agent/packinv2). Nothing pushed to GitHub, posted or commented. Numbers marked V run were produced by this card in the emulator on the worker host (game.exe 1.14d real code against d2d), no live game. The fork branches are on the private remote only.

PROOF: complete

Verdict 2026-12-17 (card gatepack, sections 10.4 and 11): `PROOF: complete` for the claim as scoped by its Limits. Every item of the pack's own list is closed: the differential (0 of 120,000 on seeds 1 and 7, parent 31,792 and 31,750), the independent verifier (GO WITH FIXES, all applied or listed: r3 re-authored, the pin that catches `> low + 1`, the PvP and pet gap and the generator domain in the Limits, posted alone), `pr_guard` 0 and 0 on the current upstream main, one claim, the whole ctest on this branch (the same 20 tests fail as on clean main, 950 run, `test_death_penalty` passes), and "nothing else moved" by the scenario-runner gate (GO: in the band only the `pl.own` section differs, experience lost 3 against 4; mid-span and Normal identical; 21 same-binary pairs identical). Left as disclosed Limits, not closed: Nightmare and Hell other than the band file, the session tier, other hosts (10.4), the 75 percent step (not in this claim) and the PvP and pet gap (its own candidate, 10.1). Gate 8 of the standard (spacing, one open bundle) is the owner's check at push time: the count command is in section 11.

Update 2026-12-17 (section 10): the independent verifier (Opus, report [pr-death-corpse-verifier-r2.md](pr-death-corpse-verifier-r2.md)) says GO WITH FIXES on r2; the fixes are done on the new branch `fid/death-corpse-exp-r3` (tip `18b52e092`, V run on it: seeds 1 and 7 claim 0 of 120,000, the pins catch the mutant the verifier found they missed). The verifier also found a real deviation outside the claim's line: a death by a player or a player's pet (game.exe takes no experience, d2d does): its own candidate, listed in section 10. Still open for `PROOF: complete`: the determinism hashes (lab card in 10.2) and the items of section 9. The claim is posted alone, not bundled with the 75 percent step.

Earlier text:

Reason: gates 1, 2 and 3 now hold on a current base (V run below), but gate 4 is open (presubmit has only a FAIL that main has too; no whole ctest on this branch: section 8), there is no independent verifier report on r2 (gate 5), and the held-back decision stands: the effect is at most one point of the corpse's experience, and the body itself says to hold it for a PR that also fixes the 75 percent step (section 7).

## 1. The claim (one sentence)

When a death's experience share reaches the level's start, game.exe tells the corpse `experience - start` (and leaves the player at `start + 1`); d2d told it `experience - (start + 1)`, one point less (`FUN_005359f0` `0x535a3b..0x535a95`, called through `FUN_00535ab0` from `FUN_00580ec0`).

## 2. What exists

| | |
|---|---|
| Fork branch | `fid/death-corpse-exp-r2` on the private remote, tip `11d2bdc82`, three commits on upstream main `d4533c915` (2026-12-17): `85ea57c85` the oracle (`tools/emu/death_penalty.py`, `tests/game/test_death_penalty.cpp`, a README row) `9e10b1df6` the claim (one line in `World::death_penalty`, `components/game/world/travel.cpp`, plus one pin in the test), and `11d2bdc82`, made after the first proof, no behaviour change: the test variable `o` renamed `outcome` (a presubmit short-names finding). The proof below ran on `9e10b1df6` and was rerun on `11d2bdc82` with the same numbers |
| Differences from r1 (`fid/death-corpse-exp-r1`, untouched, base 2026-11-16) | the rebase of the README row (merged by hand), and one added line in the oracle commit: `#include <level.hpp>` in `test_death_penalty.cpp`, because the test no longer compiled on current main (the type `Level` is incomplete through the other headers). The claim hunk applied with no conflict. I force-updated the branch once on the private remote after adding that include (it was my own new branch, pushed minutes before) |
| Upstream state | not posted; held on purpose (inventory row 2) |

## 3. Proof (V run, this card)

Commands, run in `tools/emu` of the branch with the emulator environment loaded (`PYTHONPATH` on the branch's `tools/emu` and the emulator's); the d2d side is `build/tests/test_death_penalty` built from the branch (Release, `ninja test_death_penalty`):

```sh
set -o pipefail
python death_penalty.py gen 120000 SEED > cases.tsv                 # SEED 1 and 7
python death_penalty.py game cases.tsv > game.tsv                   # game.exe's FUN_00535ab0, 120,000 lines
build/tests/test_death_penalty --death-penalty cases.tsv | grep -E '^c[0-9]+( -?[0-9]+){6}$' > d2d.tsv
diff game.tsv d2d.tsv | grep -c '^<'                                # rows that differ
build/tests/test_death_penalty                                      # the pins
```

| Tree | Seed 1: rows differing of 120,000 | Seed 7: rows differing of 120,000 | Pins |
|---|---|---|---|
| claim (r2 tip `11d2bdc82`, same on `9e10b1df6`) | **0** | **0** | `OK: a death takes the purse's toll and the experience share`, rc 0 |
| parent (oracle commit `85ea57c85` alone, built apart) | **31,792** | **31,750** | same line, rc 0 (the parent has no new pin) |

Both game.tsv files have 120,000 lines and both d2d outputs 120,000 rows. The numbers equal the first run on the old base (31,792 and 31,750, dc36 section 7), so neither the case generator nor the rule moved under it. The compared fields are the id, gold, bank, experience, the experience told to the corpse, gold lost and the pile (the body); only the experience told to the corpse differs on the parent.

### 3.1 Mutants of the claim line (V run; the line in `travel.cpp` rebuilt per mutant, same compare)

| Mutant (one change to `actor->exp_lost = ...`) | Rows differing seed 1 / seed 7 | Pins |
|---|---|---|
| d1 the parent rule (`stat - experience`) | 31,792 / 31,750 | abort |
| d2 always the loss (the condition dropped) | 31,838 / 31,776 | abort |
| d3 `> low` becomes `>= low` | 0 / 0 | pass: **equivalent** (at equality both branches give the same number) |
| d4 `stat - low - 1` in the other branch | 31,792 / 31,750 | abort |
| d5 `stat - low + 1` in the other branch | 39,649 / 39,482 | abort |
| control, claim restored and rebuilt | 0 / 0 | rc 0 |

So four of five mutants are caught by both the compare and the pin; d3 is equivalent and not counted. The mutants were my own list of one-line changes, not an independent verifier's (gate 5 stays open).

## 4. Chain links

| # | Link | Tag |
|---|---|---|
| L1 | `FUN_005359f0`: told `experience - low` when the share reaches the level's start, else the loss | V read (body) and V run (game.exe's real `FUN_00535ab0`, 120,000 x 2 cases) |
| L2 | d2d's `World::death_penalty` gives the same after the claim | V run (0 of 120,000, both seeds, on current main) |
| L3 | the effect: at most one point of the experience told to the corpse, only in a 5 or 10 percent band after a level start (Nightmare, Hell); d2d's own return of it (`told x 75 / 100`) moves by at most one. Against game.exe's own return above 1,048,576 points (L4) one told point can move the return by 75: that is L4's deviation, not this claim's | V by algebra (verifier): the old and new values differ by 1 only for `start < experience <= start + loss`; the grid over-samples that band |
| L4 | the second step, `FUN_0057f700` `0x57f81c..0x57f86c`: `(told / 100) x 75` above 1,048,576 points, d2d `told x 75 / 100` | V read only, **U**, not in this change; a different deviation (dc36 D2) |
| L5 | a killing player or a player's pet, and game types other than single player | **corrected 2026-12-17**: d2d does model a killing player for the gold (`by_player`, `pet_owner`, `tick.cpp:714`), but game.exe never runs the experience penalty on such a death (`FUN_00535ab0` skips `FUN_005359f0` at `0x535ac4..0x535adb`: 0 of 2,000 cases moved the experience, V run by the verifier), while d2d takes the experience and sets `exp_lost` first (`travel.cpp` 379..411, V read). Outside this claim; its own candidate (10.1). The stash overflow of other game types is not modelled and not touched (dc36 D5) |

## 5. Gates (docs/process/upstream-pr-standard.md section 7) and what is missing

1 differential: pass on a current base (3). 2 addresses: the two addresses are read and the function is run; L4 is outside the claim: pass for the claim. 3 statistics: none used: pass. 4 their tests: pr_guard 0/0, the one ctest target passes, `presubmit --quick` has one FAIL that is the same on main (section 8); the whole ctest was run once on the monster-block branch only (its result is in that pack, 13.4): **open**. 5 independent verifier on r2: **none**. 6 limits: in the body. 7 their rules: r3 commits authored and committed as the owner noreply identity, bodies at most 3 lines ending `Agent: Claude Code`, no `Co-Authored-By` (V run, section 10). 8 spacing: one slot.

## 6. Bot finding

None for the bot: the experience told to the corpse is a one-point effect inside `World::death_penalty`; the bot reads its own experience and the corpse's 75 percent return only through the game. No `internal/` file models it (U: not grepped for this pack beyond the bot's death handling named in dc36 section 6).

## 7. Recommendation

**Post alone, when the proof is complete** (decision of 2026-12-17, taking the verifier's point: the standing go allows one claim per PR, and the 75 percent step has only a V read). The claim is true on current main and one line. L4 (`FUN_0057f700`) becomes its own PR once its differential exists (clvl 60 and up, experience above 1,048,576, `FUN_0057f700` called under the emulator against `told x 75 / 100`); the PvP and pet gap (10.1) is a third, separate candidate.

## 8. Checks of the branch (V run; first run on r2, final table in 10.3)

Run by card mbrun, 2026-12-17, on the worker host through the process wrapper at nice 19, one job at a time; base `upstream/main` = `d4533c915`. First run on `9e10b1df6`: `presubmit: 3 FAIL` (variable `o` too short, reported twice by two checks, and the gcc error below); the commit `11d2bdc82` renamed it; the table is the run on the tip `11d2bdc82`.

| Check | Command | Result |
|---|---|---|
| pr_guard | `python3 tools/pr_guard.py upstream/main fid/death-corpse-exp-r2` | `pr_guard: 0 FAIL, 0 WARN against upstream/main` |
| presubmit --quick | `python3 tools/presubmit.py --quick --base upstream/main -C <checkout>` | `presubmit: 1 FAIL, 2 WARN`: the FAIL is the gcc error in `tests/test_d2s.cpp:425` |
| ctest, one target | `ctest -R '^test_death_penalty$' --output-on-failure` | `100% tests passed out of 1` |
| whole ctest | not run on this branch | U (run once on the monster-block branch, same base: 950 tests, 20 not passing, none of this claim; see its pack, 13.4) |

The gcc FAIL is **the same FAIL on main** (V run): `test_d2s.cpp:425:28 error: memset offset [0, 3] is out of the bounds [0, 0] [-Werror=array-bounds=]` compiles the same way on a clean checkout of upstream `d4533c915` with the presubmit's GCC flags; this branch does not touch the file; not fixed. The WARNs: the test reads game data (data-gating: 1.14d only; the oracle is for the 1.14d tables, as the body says) and the `--quick` build skip.

## 9. What is still missing for `PROOF: complete`

`PROOF: complete` (see the head of this pack). What was left, each item with its state:

1. ~~Det state hashes~~: done by the scenario-runner gate, 10.4 (the lab card of 10.2 is not needed).
2. A second independent look at r3 only for the re-authoring: `git rev-parse` of the trees (r2 and r3 differ by the pin alone, 10) and the identity check `git log --format='%an <%ae> | %cn <%ce>'` on r3 (V run by me, not by a second agent).
3. ~~The whole ctest of this branch~~: done, 10.3 (`ninja -j6 -k 0 && ctest -j4`: 950 tests, the same 20 as on clean main failing, none ours); on the monster-block branch's tree the same 20 tests fail as on clean main, and this branch differs from main by one small test and one line (U for this branch).
4. Not part of this claim: L4 (the 75 percent step) and the PvP / pet gap (10.1) each need their own differential and pack.

## 10. Independent verification of r2 and the fixes (card dcfix, 2026-12-17)

Verifier: an Opus agent, its own scratch build, read-only on the fork, no game, every job at nice 19 through the process wrapper. Report, verbatim: [pr-death-corpse-verifier-r2.md](pr-death-corpse-verifier-r2.md). Verdict **GO WITH FIXES**: reproduced 0 of 120,000 per seed (parents 31,792 and 31,750), d3 and its twin `> low - 1` equivalent, `FUN_005359f0` read at `0x535a61..0x535a6f` and the d2d line matches it, the oracle starts at the changed function on the d2d side (`World::death_penalty` itself) and at `FUN_00535ab0` on the game side with no hook hiding the arithmetic. One real break found outside the line (finding 2).

| # | Sev | Finding | Fix | Status |
|---|---|---|---|---|
| 1 | blocker | all commits authored and committed as the Claude identity, no `Agent: Claude Code` line | new branch `fid/death-corpse-exp-r3`: two commits (the rename folded into the oracle commit) authored and committed as the owner's noreply identity of the older owner commits, each body at most 3 lines and ending `Agent: Claude Code`, no `Co-Authored-By`; r2 untouched | done, tip `18b52e092` (commits `9018d625d`, `18b52e092`) |
| 2 | medium | the PvP / pet-death path: game.exe takes no experience on it, d2d does | listed under Limits (body) and as L5 corrected; its own candidate | open as its own candidate (10.1), not in this claim |
| 3 | medium | bundling with the 75 percent step breaks one claim per PR | post alone; L4 its own PR after its differential | decided, section 7 |
| 4 | low | the generator draws experience from the level's span (never below the start) and kills with no killer | named in the body Limits | done |
| 5 | low | the pins do not catch the mutant `> low + 1` (only the compare did) | a pin at `experience = start + share + 1` added to the claim commit (`edge`): with the mutant the pins abort (V run below) | done |
| 6 | low | "at most one point" holds for d2d's return, not against game.exe's above 1,048,576 | sentence in the body and L3 | done |

r3 against r2: the trees differ only by the new pin (V run: `git diff` of the two tips shows one file, 4 inserted lines). Tree hashes: r2 `58e038a962b9a8256e6a0328cb8398d1f327a7e6`, r3 `1276d4be5c06420e1e92b7be1d1fde55b437905e`.

### 10.1 The PvP and pet-death gap: a separate candidate (not in this claim; not run by me)

game.exe: `FUN_00535ab0` skips `FUN_005359f0` (the experience) when the killer is a player or a player-owned monster (`0x535ac4..0x535adb`); the gold half still runs. d2d: `World::death_penalty` runs the experience block before its own `by_player` check, so it takes experience and sets `exp_lost` (fed to the corpse at `travel.cpp:441`) after a PvP or pet kill. Evidence so far is the verifier's run of 2,000 cases of seed 1 through the oracle with a player killer and with a player-owned monster killer: the corpse told more than 0 in 0 cases and the experience changed in 0 (against 1,028 and 1,020 of 2,000 for a monster with no owner), V run, not repeated here. The claim's generator excludes it (domain, below). To make it a PR: extend `death_penalty.py` with the killer type as a case column (the verifier's `killer 1` option), compare the whole grid, then change `World::death_penalty` to run the experience block only when `!by_player`; one claim, own pack.

### 10.2 "Nothing else moved": lab card draft for the live-bot determinism hashes (not run; replaced by the scenario-runner gate, 10.4)

The harness `tools/d2ddet/pair.sh` runs a full bot on a live d2d instance (see the monster-block pack, 14.1); not allowed for an agent. Draft for the lab lane:

- Title: `detdc: determinism hashes of upstream main d4533c915 versus fid/death-corpse-exp-r3, with one death`.
- Scenario: build the lab binary from the same patch set on `d4533c915` and on r3 (tip `18b52e092`); run `pair.sh` of each against the other with the same seed, a fresh Sorceress, at least 50,000 ticks, and a **drill in which the hero dies exactly once to a monster with no owner on Nightmare or Hell within the penalty band after a level start** (the only place the claim shows; a hero at the start of its level killed by the first Nightmare pack; the lab's death drill, or a setup write placing the experience just over the level's start, declared as such). A death elsewhere also exercises the code path (the penalty runs) but shows no difference.
- Expected: within one binary the pair is equal; between the two binaries all checkpoint hashes are equal up to the first death; at the death only the experience told to the corpse (and what depends on it: the corpse's returned experience, the experience statistic after the corpse is taken) may differ, and only inside the one-point band; no other field.
- Evidence line: the two binaries' commits, the seed, the ticks, the death's tick, the journals' names, the `cmd/d2ddet` verdict lines, the first differing tick and field.

### 10.3 Checks of r3 (V run)

Run on the worker host through the process wrapper at nice 19, one job at a time; base `upstream/main` = `d4533c915`; r3 tip `18b52e092`.

| Check | Command | Result |
|---|---|---|
| claim, seed 1 and seed 7 | `death_penalty.py gen 120000 SEED`, `game`, `test_death_penalty --death-penalty`, `diff` (as section 3) | 0 of 120,000 rows differ on each seed |
| pins | `build/tests/test_death_penalty` | `OK: a death takes the purse's toll and the experience share`, rc 0 |
| the verifier's mutant `> low + 1` | the claim line rebuilt with it, pins | pins abort (rc 134): the new pin catches it; the tree was restored (empty diff) |
| pr_guard | `python3 tools/pr_guard.py upstream/main fid/death-corpse-exp-r3` | `pr_guard: 0 FAIL, 0 WARN against upstream/main` |
| presubmit --quick | `python3 tools/presubmit.py --quick --base upstream/main -C <checkout>` | `presubmit: 1 FAIL, 2 WARN`: the one FAIL is the gcc error in `tests/test_d2s.cpp:425` (same on clean main); the WARNs: the test reads game data (1.14d only) and the `--quick` build skip |
| ctest, the target | `ctest -R '^test_death_penalty$'` | `100% tests passed out of 1` |

The gcc `test_d2s.cpp:425` array-bounds error is the same FAIL on clean main (monster-block pack, 13.4 and 14.2), where the whole ctest also fails the same 20 tests on main and on the claim's tree; this branch does not touch the file. The domain of the compare, for the record: experience is drawn from the level's span (never below the level's start), the killer is always none (a monster with no owner), single player, classes 0 to 6, levels 1 to 99, three difficulties.

### 10.4 "Nothing else moved": the scenario-runner gate (V run by the lab, card srgate; replaces 10.2)

The lab ran the scenario runner (world tier, `scenario-run`, per-section state digests) on a base binary (lab base `c53141a5e`: the scenario loader gained `hero.difficulty`, `--sections`, `--units`) and on the base plus the two r3 claim commits (`gate-dc-r3`, tip `178f4efed`, 4 files, 213 insertions, 1 deletion: the same four files as r3). Full record: `docs/probes/sr-gate-monster-block-death-corpse.md` (branch `agent/sr-gate`). Every same-binary pair (21 run pairs) was byte-identical.

| Scenario file (Sorceress level 5, 12 zombies, no commands, 600 ticks, one death at about tick 259) | Result against the base (V run) |
|---|---|
| `dc-band`: Nightmare, experience start + 4 | one section differs, `pl.own`, and it is the only section that differs at any tick: the experience lost and the corpse record, 3 (base) against 4 (arm); the player's own experience, stats, items, position and every monster are in sections that did not differ; both end with the experience `start + 1`, as the claim says |
| `dc-mid`: Nightmare, experience start + 3000 (the clamp does not bind) | identical in all three binaries (`died: 315`) |
| `dc-normal`: Normal | identical in all three binaries (no penalty) |

The corpse's experience is part of the hash (`pl.own`, V read of the digest code, and the digest moved in `dc-band`), so the gate would see a stray change. The monster-block arm on these files is identical to the base (one claim per arm). Gate verdict of the lab: **GO**.

**Not covered by the gate (so not claimed):** the Nightmare and Hell deaths other than this one file, the death by a player or a player's pet (10.1), the session tier of the scenario runner (`d2d --scenario` refuses `hero.difficulty`), other hosts and builds (one host, one build per branch). These go into the body's Limits.

### 10.5 Whole ctest on this branch (V run, card gatepack)

`ninja -j6 -k 0` then `ctest -j4` in the build directory of the r3 tree (nice 19, one job): `98% tests passed, 20 tests failed out of 950`; the list of the 20 is **identical** to the one on clean main `d4533c915` (949 tests) and on the monster-block branch: `test_d2s` (not built, the baseline gcc error), `test_mpq` (a stale temporary file of another user) and 18 application tests Not Run; `test_death_penalty` passes (`Passed 0.98 sec`). Nothing in the whole ctest is ours.

## 11. Re-check against current upstream main, hygiene, and the prepared commands (card gatepack, 2026-12-17)

**Main moved.** `git fetch` of the upstream remote (read-only): upstream `a1d3292c4`, 5 commits since `d4533c915` (missile-hit ports). The only file changed on both sides is `tools/emu/README.md` (another table row). `git merge-tree --write-tree upstream/main fid/death-corpse-exp-r3` succeeds with no conflict (V run), so no rebase branch is needed. `python3 tools/pr_guard.py upstream/main fid/death-corpse-exp-r3`: `pr_guard: 0 FAIL, 0 WARN against upstream/main` (V run). The merged tree was not rebuilt (U: the five commits are missile ports; the claim line and the oracle did not change).

**Commit hygiene (V run, `git log` over `upstream/main..`).** Two commits `9018d625d` and `18b52e092`: author and committer the owner's noreply identity, no `Co-Authored-By`, each body one paragraph ending `Agent: Claude Code`. The diff against `upstream/main...r3` is 4 files, 213 insertions, 1 deletion (`world/travel.cpp`, `test_death_penalty.cpp`, `tools/emu/README.md`, `death_penalty.py`): no game data and no decompiled listings.

**Commands to open (NOT RUN; the owner runs or approves each).**

```sh
gh pr list --repo psi29a/d2decomped --author @me --state open        # the count: gate 8 needs it to allow one more
cd ~/d2d-lab/fork/src                                                 # the fork checkout on the worker host
git log upstream/main..fid/death-corpse-exp-r3 --format='%h %an <%ae> | %cn <%ce>'   # both: the owner's noreply identity
git push ghfork fid/death-corpse-exp-r3                               # the owner's public fork remote
gh pr create --repo psi29a/d2decomped --base main --head shatteredeagle:fid/death-corpse-exp-r3 \
  --title "A death tells the corpse experience - start when the share reaches the level's start (FUN_005359f0)" \
  --body-file docs/upstream/bodies/death-corpse-exp-body.md           # copy the file to the worker host first; the body ends with "Agent: Claude Code"
gh pr checks <n> --watch
```

posted: 2026-12-17 PR #1143 opened https://github.com/psi29a/d2decomped/pull/1143 (head shatteredeagle:fid/death-corpse-exp-r3, 18b52e092) go: standing go (owner decision 2026-12-17) and the owner's popup answer 'Yes, open it' in the lead session

## CodeRabbit round 1 on #1143 (2026-12-17, V run)

Two inline comments (tests/game/test_death_penalty.cpp:75 case values unchecked before they index an array; tools/emu/README.md:401 row says monster killer but the command passes none), both valid and fixed in one commit `0fa600e28` on `fid/death-corpse-exp-r3` (on top of `18b52e092`): each case field is read through `case_input.hpp` with bounds (class 0..6, difficulty 0..2, level 1..99, stats as unsigned words; a bad line fails rc 1); the README row names the no-killer default, and a run with killer 1 (a monster without owner) on the same 120,000 cases gives identical rows (V run). After the fix: pins ok, seeds 1 and 7 claim 0 of 120,000 each, `pr_guard` 0 FAIL 0 WARN, `presubmit --quick` 1 FAIL (the baseline gcc `test_d2s` error), 2 WARN.

posted: 2026-12-17 pushed `0fa600e28` to `fid/death-corpse-exp-r3` on the owner's fork (18b52e092..0fa600e28) go: standing go (owner decision 2026-12-17, AGENTS.md: fix and answer CodeRabbit on our open PRs)
posted: 2026-12-17 replied on https://github.com/psi29a/d2decomped/pull/1143#discussion_r4970803430 and https://github.com/psi29a/d2decomped/pull/1143#discussion_r4970803657 (both CodeRabbit threads) go: standing go
