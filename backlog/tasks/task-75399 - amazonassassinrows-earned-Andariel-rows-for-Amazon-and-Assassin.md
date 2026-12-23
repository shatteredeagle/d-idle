---
id: TASK-75399
title: 'amazonassassinrows: earned Andariel rows for Amazon and Assassin'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T17:50:00Z'
updated_date: '2026-12-22T23:15:00Z'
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
verified: offline
result: "merged, not verified live: rows level.fresh-andariel-amazon-b and -assassin-b (Earned, no setup writes, stop_on boss_killed) in amazonassassin.json; seeds 6210-6239 registered"
live_check: "d2scenario validate passes and one earned Amazon and one Assassin run starts"
controls: "same pin, no knobs, fresh hero, registered seeds"
owns:
  - "tools/provingground/scenarios/amazonassassin.json"
  - "data/seeds/heldout.d/amazonassassin.json"
  - "internal/scenario/amazonassassin_rows_test.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
evidence: python3 -I data/seeds/check.py; go run ./cmd/d2scenario validate (423 scenarios ok); go test -p 1 -run AmazonAssassin ./internal/scenario
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Clones of level.fresh-andariel-necro-b for Amazon and Assassin (fresh hero, SoloLeveling Start table, no setup writes, expect Earned). Seeds 6210-6239 per cards 75205/75207 (recert cards own levelfresh.json; these rows live in their own file to avoid that). Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds registered in data/seeds/heldout.d/amazonassassin.json before any run, check.py green
- [x] #2 Rows level.fresh-andariel-amazon-b and -assassin-b load, name the Start tables, validate green
- [x] #3 Two-class row-shape test green
- [ ] #4 Live check: d2scenario validate passes and one earned Amazon and one Assassin run starts (live check)
<!-- AC:END -->
