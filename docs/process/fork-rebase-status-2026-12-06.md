# Fork rebase status 2026-12-06: the three failing regression tests

> status: point-in-time (marked "current" when written; banner 2027-01-02, dated-name triage; not kept up to date, today's rules are in docs/decisions.md). Original: (card forkrebasefix, owner decision 2026-12-06 "Port the hook back and investigate"). Follows the 2026-12-05 rebase round (`didle/rebase-20261205`, routine: docs/process/fork-rebase.md, cadence: docs/process/fork-sync-cadence.md). Tags: V run = reproduced or measured by a run (say how), V read = read in the source or the upstream history, I = inferred.

## Result

Branch `didle/rebase-20261205-fix` on the PRIVATE fork remote, tip `1eacba09a` (five commits on `didle/rebase-20261205` tip `4a766efab`). Not pushed to the public GitHub fork, no tag, no release, nothing posted upstream. Not rolled out: no image, no container, no sandbox switch; `tools/fork/current-line` in the ops repo is unchanged.

Built on the worker host at nice 19 (Release, the same configure line as the earlier integration builds). All three tests green on that build:

| Test | Before (rebase run) | After | Evidence |
|---|---|---|---|
| save_atomic | FAIL (deterministic) | PASS | V run |
| paygold | flaky (failed once, passed on rerun) | PASS 12 of 12 under four-way parallel load; the unchanged test failed 5 of 12 the same way | V run |
| input_verbs2_diff | FAIL 5 of 22 steps | PASS 0 of 22 differ, 3 of 3 runs in parallel | V run |
| test_save_file (unit) | pass | pass, now also covers the hook | V run |

The rest of the regression set on the same build: see "Whole suite" below.

## 1. save_atomic: the fault hook came back (V read, V run)

Cause: the rebase took upstream's `components/d2s/save_file.hpp` (upstream merged its own atomic save), which has no `D2D_SAVE_FAIL_AFTER` fault hook, so the drill could not inject ENOSPC. The `SAVE FAILED` error line in the character store went with it (V read: `git show` of both lines).

Fix: the hook is ported onto upstream's `write_file_atomic` (every save-file write fails with ENOSPC once N bytes are written). It is read only while a switch is on that `main` sets from `--lab-verbs`: default off, so no lab behaviour is on by default; the env variable alone does nothing (unit test checks both). The character store logs `SAVE FAILED` again. Upstream's own rule (only the first `.bak` is kept) is kept, rule 4 of the cadence doc; the drill passes with it.

## 2. paygold: a read-after-write race in the test (V run)

Cause: `debug stat` and `debug paygold` change the World's character; `dump` and `state` read the client's copy, which a View refreshes only after a World tick (40 ms) while the control channel is served every frame. A read in the next frame can still see the old stash gold. The window depends on load, hence the flake (stress: 5 of 12 failures with four copies running at once, on the old test; the probe in the rebase record saw the stale 7200).

Fix (test only): after each write the test waits until the World's own tick, read with the read-only `debug minions`, has moved on; a later read then comes after a tick and its View. Every check is unchanged.

## 3. input_verbs2_diff: not an upstream drop-roll change (V run, V read)

The record of the rebase guessed that upstream changed the drop roll (U there). It did not:

- The `debug give` path and the ground drop roll (`Loot::put`) are the same in both lines apart from the label text (V read: `git diff` of the two lines; upstream history of the loot and item generator files read through the GitHub API, GET only: no commit there changes a normal ground item's roll).
- A temporary read-out of the game seed (not committed) showed both sessions' game seeds equal through every town step and parting during the Cold Plains visit by exactly 2 draws, then staying 2 apart up to the axe roll (V run). Which session got the extra draws changed from run to run.
- Cause: a Fallen Shaman by the Cold Plains waypoint fires `shafire1` at the hero about every 1.3 s, and each server missile takes its seed from the game seed as it is made. How many it fires before each session leaves depends on wall-clock time between the test's commands (V run: missile list over time). The baseline build shows the same missiles (V run), so the race is older than the rebase; the rebase only changed the timing enough to expose it (I).

So it is a test-timing fault, neither an upstream fix to follow nor a regression. No fork patch is proposed. Fix (test only): the pickup block (axe, gold pile, refusal) runs in town before the waypoint and portal visits, while both seeds are still equal, by the camp waypoint (at Charsi the gold from the sales over the purse cap lies on the floor and the click path's walk would take it). Every step and check is unchanged.

## Whole suite

Fork regression set (the cadence doc's list) on the fix build, all PASS (V run): levelmap, levelmonsters, levelobjects, combat_reads, input_items_diff, input_verbs, input_verbs2_diff, lab_verbs, vault_verbs, item_verbs, paygold, creditgold, itemprice, itemdecode, warptriggers, smoke_d2d, cubemake (with the data dir argument), save_atomic. The rebase run had three failures here, so the set is better, not worse.

Unit tests (ctest): the save, store, d2s and new-character tests (14, among them test_save_file and test_save_full_disk with the game data) PASS (V run). The whole ctest suite (about 800 test programs) was not built: at nice 19 on the loaded worker host it would have taken hours; the C++ change is the hook behind a default-off switch and one line in `main`, so the rest is unaffected (I).

## Left for the owner

Nothing to decide. The fix branch is the candidate for the next rollout of the 2026-12-05 round (image, container and sandbox switch need your go, as before).
