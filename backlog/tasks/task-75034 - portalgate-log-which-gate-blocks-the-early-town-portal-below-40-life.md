---
id: TASK-75034
title: 'portalgate: log which gate blocks the early town portal below 40% life'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T07:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69004000
card: "portalgate"
branch: agent/portalgate
lane: now
verified: U
owns:
  - "internal/combat/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of 374 Sorceress deaths (GK, GL, GS, GT): combat.portalEarlyPct (40, rule at internal/combat/safety.go:258) chose the town portal first in only 3 of 374 deaths at life 26-39%; at that band the log says 'no rule asks for a drink' in 178, 'chose crowd-retreat' 28, 'no healing potion' 39. 171 died walking, 189 fighting; 133 were bursts of 60% life in 5 s. The rule needs in.InFight, !in.Staged, in.HasPortal (false for 30 s after a failed portal cast, fighter.go:342-344) and castBlocked() false; which gate fails is NOT in the logs (UNVERIFIED). Add one rate-limited log line per fight naming the gate that blocked the early portal at life below 40%, plus a test for Sorceress and Paladin that the rule fires in a nav-yield fight with a scroll in the belt. Then an earned run on the new pin reads the gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 one rate-limited log line names the blocking gate
- [ ] #2 test for two builds: rule fires in a nav yield fight with a scroll
<!-- AC:END -->
