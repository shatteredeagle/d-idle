# Lane queue plan: a ui-only class and a per-lane red hold

> status: plan; the red hold chosen 2026-12-27 is class-scoped (option B); this lane-scoped plan is the earlier design (UNVERIFIED which is deployed). Implemented in the private ops repo behind a flag that is OFF (card laneq, TASK-74488; ops branch `agent/laneq-ops`, activation recipe `docs/process/laneq-activation.md` there). The card's entry criteria are NOT met on 2026-12-24 (the ui pilot record says go, the ui job has been green for two weeks, the owner promoted it to a required check): the flag stays off until they are. Lanes: [ADR 0044](../adr/0044-lanes-first-revision.md), manifest `tools/lanes/lanes.tsv`.

## Why
The merge queue is serial and a red main holds every entry. With lanes a red ui job should not hold a bot merge, and a ui-only branch should run the ui gate instead of the whole-repo Go gates. Both changes are in the ops repo (`tools/merge_classify.py`, `tools/mergeq.py`, `tools/merge.sh`); this repo only carries the plan.

## The switch
One environment variable, `MERGEQ_LANEQ=1`, in the worker's env file. Unset or any other value: every classify result, hold and gate is exactly as before (tests: flag off unchanged).

## Classify rule: ui-only
`merge_classify.py` prints `ui-only` (besides `code`, `docs-only`, `other`) when, with the flag on:
1. no file is `code` (no Go/C source, `go.mod`, plan or class data, `testdata/`, a data file a Go test reads; those checks run first, so a ui diff that touches any of them stays `code`);
2. the lane of every file, by the longest prefix in `tools/lanes/lanes.tsv`, is `ui`, `commons` or `board` (the card's own file, generated shared files, docs), with at least one `ui` file;
3. a path no manifest rule matches counts as `core`, so the diff is not ui-only.
A docs-only diff stays `docs-only`; a ui diff that also touches `tools/` (lane ops) or `internal/` is not ui-only.

## Gate command for a ui-only diff
`merge.sh` skips go-whole, go-race and go-build (recorded as `ui-only: go gates skipped`), still runs leakcheck, hygiene and the CI wait, and adds one hard gate, `ui-gates`:

    UI_GATES_MAC=1 bash tools/ci/ui-gates.sh

That runs the static UI steps (`pub get --enforce-lockfile`, `dart format --set-exit-if-changed`, `flutter analyze`, `flutter test`) on the lab Mac through `ui/tools/mac.sh`. A Mac outage fails the gate the same way a gate that cannot run does; nothing about the ui job on GitHub changes. The measured scenario gates (`ui/tools/gates.sh`) stay the ui lane's own pre-report check, not a queue gate.

## Which red verdicts hold which lanes
A red is "lane-scoped" when every red head the queue knows (merged entries recorded `red`, the red tip of main) has a diff confined to lanes R, with `core` and unmatched paths excluded, and no nightly race red stands.

| Red | Holds |
|---|---|
| Lane-scoped, lanes R | Only entries whose own diff lanes (commons and board ignored) meet R. An entry on other lanes goes past it, alone, never batched, never no-wait; the worker skips a held queue head to reach it and logs `laneq:`. |
| Touches `core` or an unmatched path | Every entry (as today). |
| Nightly race red | Every entry (as today; only a green night or `nightly-clear` lifts it). |
| A head the worker cannot diff, or an entry with an unknown diff or a `core` file | Every entry / that entry (fail closed). |
| Two reds on lanes ui and bot | Entries on ui or bot are held; an ops-only entry goes. |

A red clears as today (a later green head contains it); the lane rule changes only who waits meanwhile. Known limit: the CI verdict of main is still one workflow (`ci`), so an entry that passes a ui red lands on a tree whose run is red until the ui fix lands; separating the ui job as its own required workflow is part of the entry criteria.

## How the fix-red lane behaves per lane
`mergeq add BRANCH --fix-red` keeps all its existing checks (a card with `fixes: main-red`, scope, one at a time, TTL, red seen at add). With the flag on it adds one: a lane-scoped red may be fixed only by an entry that touches a lane of the red. A branch on another lane is refused the fix-red slot with `FIXRED held: the red is on lane X, this branch touches Y`; it does not need it, because it is not held (above). Owner `fix-forward` tokens are unchanged and work for any lane.

## Tests (ops repo, offline)
`tools/tests/test_laneq.py`: flag off unchanged (classify and a red ui tip holds ui and bot entries); flag on: ui-only class and its edges, ui red holds ui but not bot, bot red holds bot but not ui, two lanes red at once with a third entry passing, core red and nightly red hold all. Regression: `test_merge_classify.py`, `test_mergeq.py`, `test_ops3.py`, `test_ops4.py`. Not exercised on the live queue.

## Rollback
Remove the flag and restart the worker, or `git revert` the ops merge commit; nothing else depends on it.
