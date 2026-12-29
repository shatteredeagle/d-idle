---
id: TASK-76159
title: 'malusrow: town.plan.malus-errand-gold floor matches the purse-keep ceiling'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T17:57:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: medium
ordinal: 69515000
card: "malusrow"
serves: "evidence"
no_milestone: "scenario data fix from TASK-74864, lab runs it later"
branch: agent/malusrow
lane: next
verified: U
controls: "pending: scenario data fix, no run here; the lab lead fills the ten lines when the row is scheduled"
owns:
  - "tools/provingground/scenarios/townplan.json"
  - "internal/town/purse_ceiling_test.go"
exclusive: []
contracts: []
result: "stash_between floor 5000 -> 1500 (end-of-run assert; first-settle ceiling about 5800 pinned in purse_ceiling_test.go). Not verified live, lab runs the row later."
evidence: "go vet ./internal/town; go test on the worker host -p 1 ./internal/town ok"
updated_date: '2026-12-29 18:19'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-74864. stash_between min 5000 at the end of 30 vmin cannot hold: stage 3 keeps clvl*100 plus planned spend in the purse (internal/town/stash.go goldKeep), ceiling about 5800, and the low-life setup hero drains it. Done when the floor matches.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 townplan.json town.plan.malus-errand-gold asserts a stash floor of about 1500 or the stash right after the first settle
- [x] #2 purse_ceiling_test.go pins the ceiling the floor relies on
<!-- AC:END -->
