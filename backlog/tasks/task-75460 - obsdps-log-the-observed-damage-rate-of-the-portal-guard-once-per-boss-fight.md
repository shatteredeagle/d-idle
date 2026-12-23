---
id: TASK-75460
title: 'obsdps: log the observed damage rate of the portal guard once per boss fight'
status: "Verify"
assignee:
  - credit-runner
created_date: '2026-12-22T22:47:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69248000
card: "obsdps"
no_milestone: "instrumentation of merged card threatobs 75267"
branch: "agent/board-1223c"
lane: next
verify: live
verified: "U"
result: "merged, not verified live: noteObsDps in internal/combat/obslog.go writes one 'combat obs dps' line per fight (observed, static, known, boss, life) the first time the portal cast guard tests the damage rate; call added in fighter.go; test obslog_test.go; no behaviour change"
live_check: "an earned run logs 'combat obs dps' lines, one per boss fight with observed, static and known fields"
started: 2026-12-22
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/obslog.go"
  - "internal/combat/obslog_test.go"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/combat (obslog_test.go, caster and melee builds); merge agent/obsdps on main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable tracker 75267 has no observable proof in arm logs (lane-lab lightning group read). Grep internal/ found no existing line. Log only, not CFG. Hero lane card run on coordinator authority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One slog line 'obs dps' (observed dps, static estimate, known, boss) logged once per fight when the cast guard consults ObsDps; no behaviour change
- [ ] #2 Live check: an arm log shows one 'obs dps:' line per boss fight with observed, static and known fields (live check)
<!-- AC:END -->
