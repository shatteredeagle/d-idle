---
id: TASK-75021
title: 'liferespawn: life-zero-alive tolerates a respawn'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T05:02:00Z'
updated_date: '2026-12-18T07:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 68996000
card: "liferespawn"
branch: agent/liferespawn
lane: next
verified: U
result: "merged, not verified live: life-zero-alive tolerates life 0 for 20s (lifeZeroRespawnGrace, game clock) after the last dead tick; stuck beyond 20s+Secs and never-died heroes still flagged; tested for sorc and pala"
evidence: "go test ./internal/bot (TestInvariantLifeZeroRespawn) on the worker host"
live_check: "earned row with a death and respawn: success: no 'life-zero-alive' invariant hit within 20 s of the death, still flagged when stuck beyond 20 s"
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-18: the life-zero-alive row (internal/bot/invariants.go:410) ignores life 0 while the death/respawn flow is active, and still flags life 0 beyond a time limit. Motive: Paladin 6144 killed Andariel and went RED only on a harmless respawn. Done when: test with two builds (respawn tolerated, stuck at 0 still flagged).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 respawn window tolerated, stuck life 0 still flagged, tested for Sorceress and Paladin
<!-- AC:END -->
