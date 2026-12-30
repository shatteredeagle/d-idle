---
id: TASK-76175
title: 'bossstagekit: no Andariel pull without a town-portal scroll and healing potions: hold in town (floor as data in the encounter row)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T02:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69523000
card: "bossstagekit"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/bossstagekit
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab earned E2 Sorceress rerun (e2retap merged), zero writes after start: either a kill or a hold-in-town line instead of entering with 0 potions"
started: 2026-12-29
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encounter.go"
  - "internal/boss/run.go"
  - "internal/bot/stagehold.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 entered the Andariel fight with 0 healing potions and no portal scroll (log 46386-46667), so the portal escape could not open and she ended in a chicken Save and Exit. Fix: do not start or continue the pull below a kit floor; hold in town and restock. Decision: coordinator accepted 2026-12-29 (TASK-76172 step 2). A play change: Done only after an earned E2 Sorceress run with zero writes. Do NOT touch the chicken.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Boss encounter row carries the kit floor (town-portal scroll count, healing potions) as data; the stage hold and the boss run read it; no class or skill literal in Go
- [ ] #2 Tests with Paladin and Sorceress rows; ships on by default; card result names the build-specific part and where its data lives
- [ ] #3 Live check: lane-lab earned E2 Sorceress rerun (e2retap merged), zero writes after start: either a kill or a hold-in-town line instead of entering with 0 potions (live check)
<!-- AC:END -->
