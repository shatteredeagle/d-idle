---
id: TASK-75400
title: >-
  hygsweep: in_progress_idle and dead_dependency sweep of the backlog cards over
  baseline
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:06:00Z'
updated_date: "2026-12-24T18:00:00Z"
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69232000
card: "hygsweep"
no_milestone: "coordinator ready list 2026-12-22 (hygiene sweeps)"
branch: agent/hygsweep
lane: next
verify: live
verified: "offline"
result: "Offline, merged cards only; no card with a live branch was touched (git branch -a and the merge queue show none of the 12). in_progress_idle 12 to 0, dead_dependency 33 to 30 (baseline 10 and 32). To Do with a remaining line (merged slice, no branch, open boxes are real later work): 1661 respecdriver (AC3 sequence tables), 2044 bandhealth (lab A/B, fighter wiring outside owns), 2093 elreference (human review), 74640 apiwordsshort (bot-lane text), 74697 uiarthero2 (layout follow-up), 74987 pvpdeath (pack-inventory row, shared file), 75023 d2botcpu (needs a lab slot), 75060 readlean (allocs target, code outside owns), 75116 srr3levels (AC2 not done on purpose), 75128 fkline (fork work: test_mpq read-only data dir, dxwirelive 17 blocks). Verify: 75303 amaquiver (merged ebc7b965ab, live_check open). Done: 51800 mercplayer (work is on main via TASK-52400 w-mercplayer2, all boxes ticked, live check carried by 52400). Dependencies: TASK-75127 (dxwirelive, Done) removed from 75128 and 75132; 75132 keeps 75166 and 75167 (both Proposed, live)."
evidence: "python3 -I tools/backlog/hygiene.py --check --vs origin/main (ok); tools/backlog/check.py 0 findings; reap_stale.py --days 3 dry run (6 cards kept as merged); live check met: hygiene.py --json 2026-12-24: in_progress_idle 2 (<=10), dead_dependency 2 (<=32); merge 7a7d8811b2 on origin/main (groomapply1224, TASK-75744)"
live_check: "tools/backlog/hygiene.py --check-baseline shows in_progress_idle <= 10 and dead_dependency <= 32 on main after merge"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 in_progress_idle cards (75128 fkline, 75303 amaquiver, mercplayer, readlean, apiwordsshort, uiarthero2 and any others the report lists) are moved by tools/backlog/reap_stale.py rules to To Do/Deferred, or get a real branch; each change justified in result
- [x] #2 dead_dependency cards 75128 fkline and 75132 dxshipcheck have a correct dependencies line
- [x] #3 Live check: tools/backlog/hygiene.py --check-baseline shows in_progress_idle <= 10 and dead_dependency <= 32 on main after merge (live check)
<!-- AC:END -->
