---
id: TASK-75056
title: 'safereplay: offline replay of the night logs, time left at each death line'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:56:00Z'
updated_date: '2026-12-19T04:28:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69014000
card: "safereplay"
branch: agent/safereplay
lane: now
verified: offline
owns:
  - "docs/probes/safereplay-2026-12-18.md"
  - "tools/safereplay/"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): offline log replay analysis; doc and tool are on main, the analysis is the deliverable. Original result: merged, not verified live; analysis: 641 deaths in 14 Sorceress night logs, 6 s portal cast could not finish from the 40% line in 84% (median time left 2.56 s, measured cast-to-zone median 2.60 s)"
evidence: "python3 -I tools/safereplay/safereplay.py scan tools/safereplay/data <14 logs> and summary; docs/probes/safereplay-2026-12-18.md; cleanup 2026-12-20: docs/probes/safereplay-2026-12-18.md and tools/safereplay/ present on origin/main (checked 2026-12-20); merge 244d3d5a1f (agent/safereplay)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbsafety-2026-12-18.md (review C, branch agent/fbsafety). M1/M2: the hero has about 115 life and loses a median 10.8 per second before death; the 40% and 25% lines are 4.3 s and 2.7 s from dead, a portal needs 6 s by the guard's own knobs; of 1415 portal decisions 699 came at 25% or less and 47% of those died (selection-biased). Offline replay of the existing night logs (no run, no game): a table of time left at each safety line for every death, the measured cast-to-zone time, predicted against observed loss per fight. It sizes the rest of the review C cards (leavetime, guardone). Script under tools/safereplay/, stdlib only (python3 -I or Go standard library), grep/awk-style streaming on 200-500 MB logs, never loading a whole file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 table of time left at each safety line per death, measured cast-to-zone time, predicted vs observed loss
<!-- AC:END -->
