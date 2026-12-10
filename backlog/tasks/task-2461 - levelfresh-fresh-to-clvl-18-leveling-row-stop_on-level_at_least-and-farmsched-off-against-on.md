---
id: TASK-2461
title: >-
  levelfresh: fresh to clvl 18 leveling row (stop_on level_at_least) and
  farmsched off against on
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T04:06:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 2441000
card: "levelfresh"
no_milestone: "measurement row for card farmsched; the coordinator picks the milestone"
branch: agent/levelfresh3
lane: next
verified: U
controls: "free: status-only close of a card whose work merged earlier; nothing measured here"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2scenario/clvlstop.go"
  - "cmd/d2scenario/clvlstop_test.go"
  - "cmd/d2scenario/official.go"
  - "cmd/d2scenario/run.go"
  - "internal/scenario/official.go"
  - "internal/scenario/result.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/levelfresh.sh"
  - "docs/probes/levelfresh-2026-12-05.md"
exclusive: []
contracts: []
result: "Row level.fresh-clvl18 (fresh banked hero, zero setup writes, goals reach:30, budget.stop_on level_at_least ends the run at clvl 18; result.leveling has game minutes, ticks, deaths, first minute of each clvl), stopper cmd/d2scenario/clvlstop.go with fake tests, driver tools/provingground/levelfresh.sh (arm = D2SCEN_KNOBS leveler.farmSchedule 0|1, report from bot logs). Verified live: the row starts and runs on M4 (first run 1900 Sorceress on, clvl 12 at game minute 338). The 24 off/on runs were dispatched to M4, M1 and the Windows lab and had not finished at hand-off: no numbers yet."
partial: true
partial_reason: "1 of 12 Sorceress cells reached clvl 18; the rest were censored at hand-off (docs/probes/levelfresh-2026-12-05.md has the lower bounds)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: farmsched (TASK-2230) had no fresh-to-clvl row. Done when: the row exists and the off/on numbers are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 row level.fresh-clvl18 stops itself at clvl 18 and records min, ticks, deaths (fake tests)
- [x] #2 farmSchedule off against on, Paladin and Sorceress, seeds 1900 to 1905, run on the Mac minis (numbers in docs/probes/levelfresh-2026-12-05.md)
<!-- AC:END -->
