# Proposal: class-scoped red hold (Fable M6, TASK-76022)

> status: Decided: option B (owner 2026-12-27, see merge-queue-red-class-hold.md). Original status: proposal for an owner decision, 2026-12-27. No implementation. Tags: V = read in the code or data just now, U = unverified. "The ops repo" is the private queue tooling (`tools/mergeq.py`, `tools/merge.sh`, `tools/merge_classify.py`); line numbers are of its master today.

## 1. How a red holds today (V)
- V: `ci_state()` (mergeq.py:908) lists the last 20 `gh run` of main and returns `red` when ANY run of main's exact head sha has conclusion failure, timed_out or startup_failure (:925). It asks for workflow-level fields only (`workflowName`, `conclusion`), so it has no idea which job failed. A cancelled run is not red; it stays pending.
- V: `red_hold()` (:1843) returns every merged item or auto-Done head recorded `ci: red` that no later green head contains, plus the nightly red. A red expires when a later green head (or a green tip) contains it (`_fixed_by`, `_later_green`); the record is rewritten to `red (fixed by <sha>)` and a `cleared` event is logged.
- V: the main loop (:2453-2490) holds the next item when `ci == "red"` or `red_hold()` is non-empty, whatever the item is: it sets `reason: waiting: CI of main is red`, calls `hold_note("red", ...)` (alert after the hold timer) and polls. Only a FIXRED entry that passes its checks, or an owner token (`fixfwd`), goes through a red, once, and its head is recorded as `over_red` until a green head contains it.
- V: `merge.sh` (:836) judges the same way (`any ... failure -> red`). It already knows classes: `merge_classify.py` gives `code | docs-only | lab-data | other`, and `merge.sh:780` skips the Go gates for docs-only but "leakcheck, hygiene and the CI wait still run" (:782).
- V: events: `red` (kind `pushed` for a no-wait head) and `cleared` (`what=stale-red`).

## 2. Numbers (ci-timing-breakdown-2026-12-27.md)
- V: 31 `red` events, 34 `cleared` in 12-21 to 12-27 over 569 queued items (26 of the reds on 12-22, 1 on 12-23, 4 on 12-25).
- V: in the 500-run window the only job that ever failed is `test` (8 failed runs, 7 of them one cause: a new test that needs game tables). `checks`, `crossbuild`, `test-windows`, `changes`, `area-tests` never failed (the two `checks` cancellations were checkout hangs, not red).
- V: a code run takes a median 15.4 min, docs-only 7.9 min; push gap median 5.7 min. So one red holds the queue for at least one fix cycle plus one green CI, tens of minutes.
- U: how many items were actually delayed by a red, and for how long; not computed (the hold line repeats every poll, so lines are not holds). A first measure would be `waiting: CI of main is red` reason changes in the queue log, per item class.

## 3. Proposed classes
Reuse `merge_classify.py` for the item (it already feeds `docs_only(it)`, mergeq.py:1223) and key the red by job name.
- docs-class: every file docs/, backlog/, `*.md|txt|tsv|csv`, OWNERS, CHANGELOG (the existing `docs-only`).
- ui-only: only `ui/` plus its docs. Prefix is `lanes.tsv` lane `ui`; `checkscope.py` is the model for a path test.
- Go/everything else: all other items, including `tools/`, workflows, data, shell.
Red classes by failed job: `test` (Go tests), `crossbuild`, `test-windows` = Go-class reds; `checks` (leakcheck, hygiene, gofmt) and `area-tests` = always-on.

## 4. What stays always-on
- A red in `checks`, leakcheck or hygiene holds every class (a docs file can break leakcheck or the hygiene body: names, OWNERS, links, darklaunch ledger).
- A red whose job could not be identified (API error, run-level `startup_failure`, nightly red) holds all.
- A red caused by the class itself holds that class: a red whose commit touched only docs holds docs; the item class that broke it must not merge on top.
- FIXRED/`fixfwd` stay as they are.

## 5. Failure scenarios
1. A docs merge on a `test` red that is really a docs file: V that `check.sh` runs hygiene inside `test` too (the second hygiene run, timing doc line 57), so a docs-caused hygiene red can show up as a `test` red. Class-by-job would then wrongly let docs through. Needs the failed STEP, not only the job.
2. A ui item on a red from a wirecheck golden: V that `check.sh:215-216` runs `ui/tools/wirecheck.py` against the server shape goldens, in the `test` gate. A ui item that edits the recorded replies would pass the class rule and merge on a red that is its own concern. So ui-only must also exclude any item touching `ui/tools/` goldens or wire files; those go with Go.
3. Mixed item (docs plus one Go file) is Go: no change from today.
4. Auto-Done follow-up heads (docs-class status commits, AUX) go red today and hold everything (mergeq.py:1902); under B they would hold only docs-class.
5. A merge on top of a still-red Go head makes the green verdict ambiguous: `_fixed_by` clears a red when a later green head contains it, so a docs head on a Go red must not count as the clearing green for that red (tracking per class needed, else the Go red is cleared by a docs-only green that skipped `test`).

## 6. Options
- A, as is: simplest, one rule, no way to mis-merge. Cost: every red (all `test`, mostly one cause) stops docs and ui work too.
- B, class-scoped: red carries a class (from the failed job and step); docs and ui items pass a Go-class red, everything passes nothing on an always-on red. Needs job-level data (`gh run view --json jobs`, one more API call per red), a per-class `red_hold`, per-class clearing.
- C, hold only items touching the red job's paths: needs a path-to-job map (go packages vs. job), the most precise and the most code; the `test` job's scope is the whole repo, so for `test` it reduces to B.

## 7. Risks
- Wrong class lets a bad head stack on a red and the later fix must cover more commits (revert surface grows).
- `_fixed_by` and `over_red` bookkeeping becomes per class (scenario 5).
- Only `test` has ever failed (V), 7 of 8 times from one cause, so the gain is bounded to that cause; fixing the cause (skip-without-tables) removes most reds without any queue change.
- Implementation is ops-repo code, a card of its own plus tests; this doc changes nothing.

## 8. Recommendation
B, narrowly: only a `test`-job red whose failed step is `Tests` or a Go vet step is Go-class; docs-class items pass it; ui-only items pass it only when they touch no `ui/tools/` file and no wire golden. `crossbuild`/`test-windows` reds stay all-hold until one occurs (V: none has). Do not start before the table-skip cause is fixed and the reds per week are re-counted: if reds fall below about one a week, A is enough (U).

## 9. Owner decision needed
Choose A, B (as above) or C, and say whether ui-only may pass a Go-class red. If B: approve a card for the ops repo (job-level red record, per-class `red_hold`, per-class clearing, events `red` and `cleared` carrying `class`).
