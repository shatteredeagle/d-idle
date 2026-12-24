---
id: TASK-75756
title: 'mercstatsrc: d2dsrc reads per-item stats of merc and worn gear'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T19:11:00Z'
labels:
  - d2d
  - feature
  - lane-core
dependencies: []
priority: medium
ordinal: 69367000
card: "mercstatsrc"
no_milestone: "SoloLeveling alignment follow-up of mercfill (TASK-75752)"
branch: agent/mercstatcards
lane: next
verified: U
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
owns:
  - "internal/d2dsrc/items.go"
  - "internal/d2dsrc/items_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: internal/d2dmerc.FillScore (card mercfill) fills the SoloPlay merc score fields from item stats, but no stat source reaches it. Done when merc gear items carry their stats from the d2d dump, so d2dmerc.FromResult can call FillScore. Fork side is U. Follows mercfill; the hero card mercstatreq (itemreq.Item stat fields) is separate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2dsrc ItemExtra carries Stats []{ID, Param, Value} for merc gear items, read from the dump when the fork emits them; absent key leaves Stats nil (older fork)
- [ ] #2 fork-side dump field named and its presence checked: the fork emitting per-item stats is UNVERIFIED (dumpItemIn today reads only code, quality, flags, size, durability, sockets, name); say in the result what the fork emits
- [ ] #3 fixture test with a stats array and one without
<!-- AC:END -->
