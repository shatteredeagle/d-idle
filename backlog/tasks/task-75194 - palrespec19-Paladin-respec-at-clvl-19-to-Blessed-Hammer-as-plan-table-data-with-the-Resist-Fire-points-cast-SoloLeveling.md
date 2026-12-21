---
id: TASK-75194
title: 'palrespec19: Paladin respec at clvl 19 to Blessed Hammer as plan-table data, with the Resist Fire points cast (SoloLeveling)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-1661
priority: high
ordinal: 69108000
card: "palrespec19"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/plandata ./internal/leveler; live: 'respec' line at clvl 19 and main attack Blessed Hammer after it"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/build-sololeveling_paladin_start.json"
  - "internal/plandata/build-sololeveling_paladin_hammerdin.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/paladin-act2-build-gates-2026-12-20.md D1 and card 1 (V: SoloLeveling plays the Start list to 18, then respecs at clvl 19 on the Den reward to Hammerdin and spends Resist Fire points; our aligned Act 2 table plays a build SoloLeveling never runs past 18). Data first: one Act 2 aligned row Start to 18 then Hammerdin rows from 19 using the free Den respec, plus the Resist Fire entries. The respec driver itself is TASK-1661 (respecdriver, In Progress); this card only adds the table rows and must not touch driver code. Class and build specific part lives in the two build files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: table loader returns Start rows to clvl 18 and Hammerdin rows from 19 for the aligned Paladin; points sum to the clvl budget on both sides of the respec
- [ ] #2 Unit: Resist Fire entries present with target levels from the source; two-build test with the Sorceress start table unchanged
- [ ] #3 LIVE (U): earned Paladin logs the respec at 19 and Blessed Hammer as the main attack afterwards
<!-- AC:END -->
