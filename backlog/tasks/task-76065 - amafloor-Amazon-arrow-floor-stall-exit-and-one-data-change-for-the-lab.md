---
id: TASK-76065
title: 'amafloor: Amazon arrow floor, stall exit and one data change for the lab'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T13:39:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69473000
card: "amafloor"
serves: "bot-pilot"
branch: agent/amafloor
lane: next
verified: U
result: "town.ammoFirst already orders arrows before potions and TPs and enables the stall sell rule; the stash is empty in every stall minute so a bank reserve is not the lever; no non-ammo fallback exists (PovertyAdvice names it a gap). One proposed data change for the hero lane: Amazon ammoFirstQty 60 to 140 in supplypolicy.json, with an arm spec. Research only, not verified live, no play code or data changed."
evidence: "minute-line counts of the four Amazon arms, source reads of ammofirst.go, poverty.go, gearcheck.go, ammo_test.go; tools/preflight-local.sh"
owns:
  - "docs/research/amazon-arrow-floor-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 13:39'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request after lane-lab's Amazon gold-flow read. Read-only; the data edit is proposed text because internal/town is lane-hero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Note says what town.ammoFirst already orders, the stall evidence and whether a non-ammo fallback exists
- [x] #2 ONE proposed data change (supplypolicy.json, hero-lane path) with an arm spec; no play code changed
<!-- AC:END -->
