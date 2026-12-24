# Lane-lab card DRAFT: gate 4 for the Taunt length-0 candidate (timedstate D4)

> status: draft text only, 2026-12-23 (card d4narrow, TASK-75715). The coordinator creates the card; nothing here was run (the A2 proving-ground run owns the box). Pack: `docs/research/pr-timedstate-d4-evidence-pack.md`; verifier: `docs/upstream/verifier-timedstate-d4-2026-12-23.md`. Commands tagged U were not confirmed in this pass: read them as a plan, confirm on the worker host first.

## Card header (proposed)

- Title: `d4gate4: state hashes and game-data tests for fid/timedstate-d4-r1 (base 4c5eb09ce vs tip f92130072)`
- Lane: lab. Component: d2d. Kind: d2d-measure. Milestone: m-18 (Upstream PRs, decomp).
- `exclusive:` `d2d-lab-binary`, `fork-branch:fid/timedstate-d4-r1`.
- `owns:` `docs/upstream/d4-gate4-result.md` (the result doc; the decomp lane then updates the pack).
- Hours: the lab-patched builds and the six tests are per-package builds (any hour, nice 19); the d2ddet pair runs are lab runs (23:00 to 07:00 window, hidden slot, at most 3 runs).

## Goal

Close gate 4 ("nothing else moved") of `docs/contracts/upstream-pr.md` for the one-line fix `until = length == 0 ? ~0u : now + max(length, 25) * 40` in the curse do of `components/game/fight/strike.cpp`:

1. The six tests that exit 77 without game data pass on the tip (and on the base, for the record).
2. A scripted state-hash run on two lab-patched builds, base and tip, gives equal hashes for every scenario except the Taunt scenario, where it differs only in the taunted monster's curse field.

## Part A. The six tests (exit 77 means "needs game data", skipped)

Tests: `test_curse_resistance`, `test_target_cursed`, `test_iron_maiden`, `test_sk_resist`, `test_taunt_think`, `test_cursed_search_think` (pack section 3, V run for the exit codes).

Commands (the build lines are the pack's section 4, V run; the data-directory variable for the tests is U, see below):

```sh
cd <fork checkout> && git switch fid/timedstate-d4-r1          # tip f92130072; base 4c5eb09ce
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON   # apps ON: CMake references the d2d target in add_test (pack dead ends)
ninja -C build test_curse_resistance test_target_cursed test_iron_maiden test_sk_resist test_taunt_think test_cursed_search_think
export D2_MPQ_DIR=<the 1.14d data directory on the worker host>   # U: the oracle scripts use D2_MPQ_DIR; read tests/ in the fork for the variable the tests read, and say which in the result
for t in test_curse_resistance test_target_cursed test_iron_maiden test_sk_resist test_taunt_think test_cursed_search_think; do
  ./build/tests/$t; echo "$t exit $?"; done                    # expect 0 each, never 77
git switch --detach 4c5eb09ce && ninja -C build <the six> && repeat the loop   # base run: same expectation, so a tip failure is not blamed on old data
```

Expected: all six exit 0 on the tip and on the base. A tip failure with a base pass is a finding against the fix; a failure on both is a data or environment problem (report it, do not count it). Still exit 77 after the data variable is set: report which variable the test reads (U) and stop.

## Part B. State hashes at base and tip

Facts read (V read): `tools/d2ddet/pair.sh TAG BOTBIN SEED TICKS [RUNFOR] [N]` runs the full bot against ONE d2d binary (`D2D_BIN`, default the fork's `bin/d2d.lab6`) N times with the same seed, journals every command and compares the journals commands-only; it compares runs of one binary, not two binaries, so a base-versus-tip answer needs one set of runs per binary and a compare of the two sets (`pair.sh --compare A.jnl B.jnl` is the offline compare, V read). `tools/d2ddet/build.sh [SUFFIX]` builds `d2bot` and `d2ddet` into `~/d2d-lab/det`. The fork's `det.py` drives one lockstep binary with `--lockstep --seed 3 --start-screen ingame --start-class 1`, `debug stat ...`, `debug goto 2`, steps in blocks of 500 and an md5 of the `monsters` output (`docs/d2d-fork.md` section 5, V for the method on lab5).

Why a new build is needed (pack section 6a, V run): upstream `4c5eb09ce` has no lockstep clock, `step`, `debug cast` or journal (`--lockstep` is not an option of the built binary), so the two binaries must be upstream base and upstream tip each with the lab patch set on top (`docs/d2d-lab6.md` lists the patches; patch content stays on the worker host and the private remote, never in this repo).

Steps (all U as a sequence; each command is read from the docs above, none run):

1. Build twice in the fork checkout, one build dir each: `lab-base` = `4c5eb09ce` + lab patch set; `lab-tip` = `f92130072` (the fix commit) + the same patch set (cherry-pick the fix on top of `lab-base`, so the only difference between the two binaries is the fix). Expect cherry-pick conflicts in the CMake source list like the lab6 rebase (`docs/d2d-lab6.md`). Name the binaries `d2d.lab6-d4base` and `d2d.lab6-d4tip`; record their sha256 in the result doc; push both branches to the private remote the same day (AGENTS.md, fork rule), and cite only pushed commits.
2. Existing scenarios, base vs tip (expect equal): for each of the existing `det.py` scenarios (passive zombies; walking zombies and quill rats) run once per binary, same seed, and compare the md5 of the concatenated `monsters` output. Expect: identical hash base = tip, because no existing scenario casts Taunt (pack section 6a).
3. Bot journals, base vs tip (expect equal): `D2D_BIN=<d2d.lab6-d4base> tools/d2ddet/pair.sh d4b <BOTBIN> 23 5000 12m 2` and the same with `D2D_BIN=<d2d.lab6-d4tip>` and tag `d4t`, then `tools/d2ddet/pair.sh --compare d4b-A.jnl d4t-A.jnl`. Expect: exit 0 (IDENTICAL), and each pair internally identical. Exit 3 (REFUSED, empty or prefix) is not a pass.
4. The Taunt scenario (new; the one expected difference). Script (a `det.py`-style driver or `d2drill -probe`, `docs/forkdbg.md`), on each of the two binaries, fresh process, `--lockstep --seed 3 --start-screen ingame --start-class <Barbarian id>` (U: the class number), `debug points 137 1` (give Taunt a level), `debug goto 2`, `debug spawn <a monster> 1` next to the player, `debug cast 137 unit <id>` then `step 25`, `step 500` blocks with `debug states` and `monsters` after each, up to 60 s of game time. Expected (derived from the pack, not yet observed): base shows the curse on the monster gone by about 25 frames (1 s); tip shows it still there at 60 s; every other field of the `monsters` output equal. Record the first frame at which the two differ. Also run one non-Taunt curse (for example Amplify Damage 66) on both binaries: expect identical hashes (the floor is unchanged for finite lengths).
5. Optional (L7 of the pack): the same Taunt scenario to 600 s, with the monster unable to reach the player (walled in or far), to see whether any think-driven removal appears in d2d at all. This says nothing about game.exe (that is the R4 drill, pack section 7).

## Expected outputs (the result doc states each, with the commands run)

- Part A: six lines `exit 0` on tip, six on base.
- Part B steps 2 and 3: equal hashes and `IDENTICAL: N commands` base vs tip.
- Part B step 4: hashes differ for Taunt only, the difference confined to the taunted monster's curse state from about frame 25 on; Amplify Damage equal.
- Result doc `docs/upstream/d4-gate4-result.md`: verdict line (gate 4 PASS / FAIL / PARTIAL), binary hashes, branch and commit hashes on the private remote, the data variable used, the first differing frame of step 4, and `writes after start: 0` for any bot run. Label the runs per `docs/process/run-labels.md`.

## Out of scope

No upstream posting, no fork push to GitHub, no change to the fix (a failure goes back to the decomp lane as a finding). No game.exe run (the R4 drill is a separate card if the owner wants L7 closed).
