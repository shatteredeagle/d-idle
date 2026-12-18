---
id: TASK-75007
title: 'skillkey: a skill learned mid-game is usable on d2d without a pseudo key'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T00:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-17
dependencies: []
priority: medium
ordinal: 68989000
card: "skillkey"
branch: agent/skillkey
lane: next
verified: U
owns:
  - "internal/combat"
exclusive: []
contracts: []
result: "merged, not verified live. Attack skills were already cast by id on d2d (palzeal, test-verified); the key gate remained on buffs, summons, curses, nova, static field, traps, corpse explosion; now Fighter.skillUsable (key, right skill, or cast-by-id backend)."
evidence: "go test -p 1 ./internal/combat on the worker host: TestMidGameSkillReachableByID (Sorceress Charged Bolt, Paladin Zeal)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a skill the allocator learns mid-game has no pseudo key on d2d. Done when: key-gated paths accept it on a cast-by-id backend.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Buff, summon, curse, nova and static-field gates accept an unbound skill on a cast-by-id backend (d2d)
- [x] #2 Two-class test: Sorceress Charged Bolt and Paladin Zeal
<!-- AC:END -->
