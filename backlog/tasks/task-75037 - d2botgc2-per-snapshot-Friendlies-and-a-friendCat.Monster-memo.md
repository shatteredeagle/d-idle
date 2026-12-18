---
id: TASK-75037
title: 'd2botgc2: per-snapshot Friendlies and a friendCat.Monster memo'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T09:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies:
  - TASK-75035
priority: medium
ordinal: 69008000
card: "d2botgc2"
branch: agent/d2botgc2
lane: next
verified: U
owns:
  - "internal/combat/friendly.go"
  - "internal/combat/friendly_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/observe_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Items 2 and 3 of d2botgc (TASK-75035), which lane-bot could not do inside that card's owns. Item 2: internal/combat/friendly.go: IsFriendly and FriendlyWhyOf rebuild the Friendlies map per call; let IsFriendly take a per-snapshot Friendlies result (bot.hostiles and cmd/d2bot already do) and presize out with len(snap.Monsters). Item 3: internal/bot/observe.go:655 friendCat.Monster allocates 1.3 KB per call; add a per-Runner memo map class to *data.Monster (Friendlies never mutates it). Decisions unchanged: equality tests for Sorceress and Paladin (TestFriendsOncePerSnapshotMatchesPerUnit style), benchmarks with allocs/op before and after. Not in scope: scanSaves skip (changes behaviour, negligible gain), MemProfileRate (heapguard needs the heap profile).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 IsFriendly/FriendlyWhyOf per-snapshot, bench allocs/op before and after, equality test for two builds
- [ ] #2 friendCat.Monster memo, bench and equality test
<!-- AC:END -->
