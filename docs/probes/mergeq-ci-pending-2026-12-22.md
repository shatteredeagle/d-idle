# Why "CI of main is pending" holds docs-only branches, 2026-12-22

> status: current, 2026-12-22. Read-only look at the merge queue worker (ops checkout `tools/mergeq.py`, `nowait_decision`), its env file, the worker log and `gh run list`. Tags: V = read or run just now, U = not checked.

## Finding
- necrogate (#3969) is docs-only (V: its diff vs main is `docs/probes/necrogate-2026-12-22.md` and one card). The docs fast path (`MERGEQ_DOCS_NOWAIT`, default on) lets the next item start while main's CI is pending, so long as fewer than `MERGEQ_NOWAIT_MAX` pushed heads are unresolved.
- The env file sets `MERGEQ_NOWAIT_MAX=6` (V). Six distinct heads were pending at 12:30 (V, queue file: d902c725a, 5b1540788, 6e204b728, 461480528, 64b128024, 5a8a026f1; items #3951 #3955 #3958 #3964 #3966 #3967 #3968). At the cap `nowait_decision` sets `pending_ok=False`, so the hold reads "CI of main is pending". This is the cap, not a rule that docs branches wait.
- The cap is reached because merges take about 2 minutes each and main's CI takes 14+ minutes under load (V: runs 51122019366 and 51122603463 in progress), and a pending head is released only when a later head's CI goes green (`resolve_pending`). Earlier hours showed "pushed without waiting" because CI finished before 6 heads piled up.

## Smallest safe change (proposal, not applied)
1. Env only: `MERGEQ_NOWAIT_MAX=10` in `~/.config/d2-mergeq/env`. Needs the owner's daemon restart (`tools/mergeq.sh daemon stop; tools/mergeq.sh daemon start`). Risk: a red CI of one head holds everything anyway ("holding all items, fix main"), so more heads in flight means more merged items behind a red, never an auto-revert. Docs-only heads carry little red risk.
2. Better, code change in the ops repo (needs a card there and the same restart): count only heads that contain a Go or data change against the cap; docs-only heads count 0, as auto-Done follow-up heads already do (`aux`). U: whether a docs-only head can still turn CI red (leakcheck, hygiene); the red hold still applies to it.
3. Not proposed: dropping the red hold, or merging over a red main.

## hygiene-baseline red on every push (30 s)
- V: run 51122603577 fails with exit 1 after printing "WORSE hygiene verify_all_ticked: 104 > baseline 99" and "WORSE hygiene dead_dependency: 33 > baseline 32". The step is labelled warn-only but exits 1, and the queue already treats it as "other workflow red, not holding the queue".
- Cause: the committed hygiene baseline is below today's real counts (cards drift up as work merges). Fix is to re-baseline (`tools/backlog` hygiene baseline refresh, owner or coordinator decision) or to make the step exit 0 while the baseline is a reference only. `.github/workflows/*.yml` changes are applied by the owner (lane rule), so the workflow option is an owner step.

## Which cards raised the hygiene counts since the baseline (V: `hygiene.report` on 8604296b20, the baseline commit of 12-21, against origin/main of 12-22)
- verify_all_ticked 99 -> 104: new TASK-75347 (pvpdeath4), 75350, 75365 (pvpdeath6), 75367 (fablegaps), 75384 (fkhash8). All are merged cards with every box ticked that sit in Verify; none left Verify. The `merged-not-verified` relabel (evfix, TASK-75362, not merged yet) is NOT the cause: the labels do not feed this metric (U: only checked that the five ids above are the difference, not the metric code path for labels).
- dead_dependency 32 -> 33: new TASK-75128 (fkline) and 75132 (dxshipcheck), gone TASK-75127.
- in_progress_idle 10 -> 12: new TASK-75128 and 75303 (amaquiver).
- TASK-75368 (hygexempt, merged d902c725a2) makes verify_all_ticked skip play-change Verify cards that carry a live-checks row (S: card text), so the count should fall as those five get rows in docs/live-checks.md (U: not re-run after hygexempt).
