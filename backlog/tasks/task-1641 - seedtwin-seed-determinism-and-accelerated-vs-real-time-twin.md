---
id: TASK-1641
title: 'seedtwin: seed determinism and accelerated vs real-time twin'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:45:00Z'
updated_date: '2026-12-04T22:32:00Z'
labels:
  - docs
  - d2d-measure
dependencies: []
priority: medium
ordinal: 737000
card: "seedtwin"
no_milestone: "testing-method evaluation 2026-12-04"
branch: agent/seedtwin
lane: next
verified: live
controls: "1 claim: exploratory measurement of same-seed repeatability and of the real-time twin, no gate claim (label SETUP-EQUIPPED). 2 event: the Andariel split (row A) or the age-15 minute line (row B); a run without it is reported, not dropped. 3 hero: clone pal-canary-clvl20 / sorc-earned-clvl20, tier T18, as the pallheld row. 4 gear: tier kit written before runstart. 5 seeds: 600, 601, 610 to 612 (exploratory, none held-out), replays counted as replays. 6 code: bot 92a4445e1 trimpath build per host, engine d7e6d7769 (x86_64 and native arm64). 7 clock: lockstep and real time compared on purpose; load recorded per run. 8 judge: tools/seedtwin_summ.py over the journals and bot logs. 9 can fail: the pairs diverge, the real-time twin diverges. 10 rule: none written before the run (exploratory measurement)."
owns:
  - "docs/research/seed-determinism-and-twin-2026-12-04.md"
  - "tools/seedtwin_summ.py"
exclusive: []
contracts: []
result: "A seed fixes the world, not the run: 0 of 36 worker-host pairs and 2 of 55 M4 pairs (Paladin, seed 600) are identical through the Andariel split, first command divergence after 53 virtual seconds (loaded worker host) or 13 minutes (quiet M4); the outcome class repeats on seeds 600 and 612 but flips within one seed on 610 and 611 (3 of 4, 2 of 4); the Sorceress 15 minute window gives identical totals in 22 of 22 runs on both hosts. Real time differs: Paladin reaches Andariel in 2 of 3 runs with 25 to 30 percent fewer actions per game minute, Sorceress stuck in the Act 2 town in 3 of 4 runs (0 of 11 accelerated). Verified live (lab engine, writes after start 0). No code change; tools/seedtwin_summ.py added."
evidence: "docs/research/seed-determinism-and-twin-2026-12-04.md section 8"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Is a seed a control; does acceleration change decisions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 10 runs per host per class of one row, repeat rates recorded
- [x] #2 real-time twin runs compared with accelerated
- [x] #3 wall-clock uses classified; verdict with numbers
<!-- AC:END -->
