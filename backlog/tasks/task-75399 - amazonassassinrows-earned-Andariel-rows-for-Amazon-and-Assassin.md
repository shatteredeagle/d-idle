---
id: TASK-75399
title: 'amazonassassinrows: earned Andariel rows for Amazon and Assassin'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T17:50:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69231000
card: "amazonassassinrows"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/amazonassassin
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "d2scenario validate passes and one earned Amazon and one Assassin run starts"
controls: TODO
owns:
  - "tools/provingground/scenarios/amazonassassin.json"
  - "data/seeds/heldout.d/amazonassassin.json"
  - "internal/scenario/amazonassassin_rows_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Clones of level.fresh-andariel-necro-b for Amazon and Assassin (fresh hero, SoloLeveling Start table, no setup writes, expect Earned). Seeds 6210-6239 per cards 75205/75207 (recert cards own levelfresh.json; these rows live in their own file to avoid that). Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seeds registered in data/seeds/heldout.d/amazonassassin.json before any run, check.py green
- [ ] #2 Rows level.fresh-andariel-amazon-b and -assassin-b load, name the Start tables, validate green
- [ ] #3 Two-class row-shape test green
- [ ] #4 Live check: d2scenario validate passes and one earned Amazon and one Assassin run starts (live check)
<!-- AC:END -->
