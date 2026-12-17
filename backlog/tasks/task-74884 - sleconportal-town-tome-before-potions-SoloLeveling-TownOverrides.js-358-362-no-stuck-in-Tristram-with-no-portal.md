---
id: TASK-74884
title: 'sleconportal: town tome before potions (SoloLeveling TownOverrides.js:358-362), no stuck-in-Tristram with no portal'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68963000
card: "sleconportal"
no_milestone: "owner priority 1 SL economy"
branch: agent/slecportalcode
lane: now
epic: epic-slecon
verified: U
evidence: "the worker host: go test -run TomeFirst ./internal/town (4 tests, Sorceress and Paladin); wider tests per package, see report"
result: "merged, not verified live: new knob town.tomeFirst (default 1, SL order): a hero with no Tome of Town Portal and gold for one buys it before any potion, then a scroll into it, then potions; a hero that cannot pay a tome keeps potionsFirst (no deadlock, deviation from SL). Not class-specific; knob in internal/env/tuning_town.go"
owns:
  - "internal/town/basicsfix.go"
  - "internal/town/shop.go"
  - "internal/env/tuning_town.go"
  - "docs/knobs.md"
  - "internal/town/sleconportal_test.go"
exclusive: []
contracts: []
---

## Description

owns widened, approved by the coordinator 2026-12-17 (the first guess internal/town/acts.go was wrong; the tome and scroll order lives in basicsfix.go and shop.go, the knob in tuning_town.go; docs/knobs.md is regenerated; the new test file is internal/town/sleconportal_test.go).


<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 5; ours knobs.md:182,225 (potions first, tome from 450 gold). Find the real owning file under internal/town and widen owns with the coordinator's OK first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tome of town portal is bought before potions; a hero never stands in town without a portal when it can afford one; two-build test
<!-- AC:END -->
