# Live-checks policy for all-ticked merged cards

> status: current policy as of 2026-12-27 (card TASK-75325, livepolicy). Owner decision 2026-12-21, re-confirmed 2026-12-27.

## Rule

- A merged card that changes how the bot plays stays in Verify with a row in `docs/live-checks.md`, even when every box is ticked.
- "Plays" means the card's `owns:` has a path under `internal/bot`, `internal/combat`, `internal/nav`, `internal/town`, `internal/pickit`, `internal/plan` or `internal/game`.
- A drill on a generated setup may close a play-mechanism card as mechanics proof ("mechanics proof, regression test"); outcome claims still need a live arm (owner 2027-01-01, docs/decisions.md section 2027-01-01, Verify protocol; the `verify_by` protocol and tag are in docs/process/verify-methods.md).
- Every other all-ticked card closes Done.
- A card with an open box keeps the old behaviour: the open live box becomes a row, and the card stays Verify or closes as before.

## Implementation (ops repo, `tools/auto_done.py`)

- `PLAY_PREFIXES` (auto_done.py:191) lists the play prefixes. `play_change(t)` (:194) tests the card's `owns:` against them.
- `target(t)` (:206) decides the closing status. Its play branch (:215) returns Verify when all boxes are ticked, the card is a play change and `AUTO_DONE_PLAY_VERIFY` is not `0`. `AUTO_DONE_PLAY_VERIFY=1` is the default.
- `MERGEQ_AUTODONE_ALLTICKED_VERIFY=1` (read at :214) restores the old rule: Verify whenever a card is all-ticked, for every card.
- `live_rows(path, t)` (:301) writes one row for an all-ticked play change (box `-`, "earned run on the shipping engine, writes after start: 0") when that card has no row yet, and one row per open box otherwise. Idempotent per card and box.
- V: these lines were read in the ops checkout on 2026-12-27. Other tools in the queue are not checked here.

## Why

- Card description (TASK-75325, S): about 278 cards in 7 days carried `merged, not verified live`. 63 of them were play changes, and 0 of those 63 had a live-checks row. `live_rows()` used to write rows only for open boxes, so an all-ticked card left no trace.
- The rule keeps play changes visible, as AGENTS.md EARNED EVIDENCE requires, and stops the Verify column from filling with cards that have nothing left to check (hygiene `verify_all_ticked`).
- The 278, 63 and 0 figures come from the card and from REVIEW-procq-2. I did not re-measure them (U).

## Worker env switch

- `MERGE_FOLD_DONE=1` is set in the worker env (the merge queue worker's env file, not in this repo). V: the line is present.
- The card says it was switched on 2026-12-27 (S). `tools/merge.sh` (line about 360) says the default has been 1 since 2026-12-21. Both dates are from the sources; I did not check the env file's history (U).
- `MERGE_FOLD_DONE=1` makes the merge set the branch's task to Done in the tree before the shared-file generation runs.

## Metric and review

- Measure: share of all-ticked play-change merges that have a `docs/live-checks.md` row. Baseline 0 of 63 (S).
- Window: the 7 days after the rule.
- Review: 2027-01-04 (14 days after 2026-12-21).
- Good result: every all-ticked play-change merge leaves a row or stays Verify. Any play-change merge that closes Done with no row is a finding for the ops lane.

## Open

- The live check in TASK-75325 stays open. The next 5 queue merges of all-ticked play-change cards must each leave a row or stay Verify (U until it runs).
- The ops patch spec (AC #2) is not part of this doc.
