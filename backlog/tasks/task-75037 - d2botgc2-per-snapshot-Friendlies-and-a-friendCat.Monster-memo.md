---
id: TASK-75037
title: 'd2botgc2: per-snapshot Friendlies and a friendCat.Monster memo'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T09:03:00Z'
updated_date: '2026-12-18T09:58:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies:
  - TASK-75035
priority: medium
ordinal: 69008000
card: "d2botgc2"
branch: agent/d2botgc2
lane: next
verified: offline
owns:
  - "internal/combat/friendly.go"
  - "internal/combat/friendly_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/observe_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): per-snapshot friendly lookup; equality tests (TestFriendlyInMatchesPerCall, TestFriendCatMemoMatchesFresh) and the benchmark are the proof; same decisions, no play change. Original result: merged, not verified live. Per-snapshot IsFriendlyIn/FriendlyWhyIn added beside the old IsFriendly/FriendlyWhyOf, Friendlies presized, friendCat memo (class -> *data.Monster) in the observer; observeKills builds the friendly set once per snapshot. Bench (53 monsters, the worker host): per-call IsFriendly 196 allocs 60761 B 99.8us vs per-snapshot 4 allocs 1240 B 3.1us; Friendlies fresh catalog 35 allocs 27800 B vs memo 13 allocs 1328 B."
evidence: "on the worker host: go test -p 1 -count=1 ./internal/combat ./internal/bot ok; go test -bench 'Friendly|FriendCat' -benchmem; TestFriendlyInMatchesPerCall, TestFriendCatMemoMatchesFresh (Sorceress and Paladin); cleanup 2026-12-20: tests in internal/combat and internal/bot on origin/main; bench numbers in the card result; merge b7cbf591b2 (agent/d2botgc2)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Items 2 and 3 of d2botgc (TASK-75035), which lane-bot could not do inside that card's owns. Item 2: internal/combat/friendly.go: IsFriendly and FriendlyWhyOf rebuild the Friendlies map per call; let IsFriendly take a per-snapshot Friendlies result (bot.hostiles and cmd/d2bot already do) and presize out with len(snap.Monsters). Item 3: internal/bot/observe.go:655 friendCat.Monster allocates 1.3 KB per call; add a per-Runner memo map class to *data.Monster (Friendlies never mutates it). Decisions unchanged: equality tests for Sorceress and Paladin (TestFriendsOncePerSnapshotMatchesPerUnit style), benchmarks with allocs/op before and after. Not in scope: scanSaves skip (changes behaviour, negligible gain), MemProfileRate (heapguard needs the heap profile).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 IsFriendly/FriendlyWhyOf per-snapshot, bench allocs/op before and after, equality test for two builds
- [x] #2 friendCat.Monster memo, bench and equality test
<!-- AC:END -->
