---
id: TASK-75200
title: 'andyrecertclass: tools/provingground/andyrecert.sh and .py accept any class with a registered row (line 53 refuses everything but Paladin and Sorceress)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:03:00Z'
labels:
  - ops
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69114000
card: "andyrecertclass"
branch: agent/board-1220h
lane: next
ship: on
evidence: tools/provingground/test_andyrecert.sh dry queue for barbarian; Paladin and Sorceress golden unchanged
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-barbarian-2026-12-20.md card 2, act1-ready-druid, act1-ready-necromancer and act1-ready-assassin (V: the case at andyrecert.sh:53 exits 2 for any ANDY_CLASS but paladin or sorceress, and the queue and ROWS table list two rows). Make the class list and the row ids come from data/seeds/heldout.d/andyrecert.json keys (one entry per class), keep the Paladin and Sorceress behaviour byte-identical. No new class row here: the class recert cards add them. Tests under tools/provingground (dry queue).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Test: ANDY_CLASS=barbarian with a registered row queues it; an unregistered class exits 2 naming the class
- [ ] #2 Test: the Paladin and Sorceress queue output is unchanged (golden)
- [ ] #3 Dry drain on a scratch seeds file; no live run
<!-- AC:END -->
