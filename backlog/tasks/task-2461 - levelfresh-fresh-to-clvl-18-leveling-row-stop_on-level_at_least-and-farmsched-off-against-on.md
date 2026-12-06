---
id: TASK-2461
title: 'levelfresh: fresh to clvl 18 leveling row (stop_on level_at_least) and farmsched off against on'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-06T04:06:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 2441000
card: "levelfresh"
no_milestone: "measurement row for card farmsched; the coordinator picks the milestone"
branch: agent/levelfresh
lane: next
verified: U
controls: TODO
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: farmsched (TASK-2230) had no fresh-to-clvl row. Done when: the row exists and the off/on numbers are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 row level.fresh-clvl18 stops itself at clvl 18 and records min, ticks, deaths (fake tests)
- [ ] #2 farmSchedule off against on, Paladin and Sorceress, seeds 1900 to 1905, run on the Mac minis (numbers in docs/probes/levelfresh-2026-12-05.md)
<!-- AC:END -->
