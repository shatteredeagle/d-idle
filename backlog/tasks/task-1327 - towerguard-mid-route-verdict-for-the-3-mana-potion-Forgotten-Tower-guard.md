---
id: TASK-1327
title: 'towerguard: mid-route verdict for the 3-mana-potion Forgotten Tower guard'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T22:29:00Z'
labels:
  - bot
  - bot-fix
milestone: m-21
dependencies: []
priority: medium
ordinal: 623000
card: "towerguard"
branch: agent/sorccards
lane: next
ship: on
evidence: go test ./internal/bot -run TowerGuard on Sorceress and Necromancer fixtures
owns:
  - "internal/bot/routeguard.go"
  - "internal/bot/routeguard_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Context: TASK-1325 (sorcstall) gives the road guard's field hops a mid-route verdict (hopGuardWhy, internal/bot/routeguard.go). The tower guard (3 mana potions) still has none, so a low-mana hero closes the Forgotten Tower the same way. Same treatment, build data stays in the plan or class table.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tower guard gets a mid-route verdict: a low-mana hero already in the Forgotten Tower area is not closed out by the guard
- [ ] #2 regression test on two classes (Sorceress, Necromancer) with the mana-potion count as a knob or table field, no class check in Go
- [ ] #3 knob or data field documented in docs/knobs.md if one is added
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
