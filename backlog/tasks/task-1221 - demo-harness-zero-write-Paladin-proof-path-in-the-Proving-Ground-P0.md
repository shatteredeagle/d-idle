---
id: TASK-1221
title: 'demo-harness: zero-write Paladin proof path in the Proving Ground (P0)'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T07:41:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - drill
milestone: m-6
dependencies: []
priority: medium
ordinal: 573000
card: "demo-harness"
lane: next
ship: on
evidence: lab run records in docs/probes/paladin-proof-2026-11-29.md
owns:
  - "internal/scenario/logline.go"
  - "internal/scenario/logline_test.go"
  - "cmd/d2scenario/"
  - "docs/probes/paladin-proof-2026-11-29.md"
  - "docs/probes/paladinproof/"
  - "docs/probes/test-characters.md"
exclusive:
  - "instance:pg-slots"
  - "d2d-lab-binary"
contracts: []
result: "Verified live (worker host lab slots, d2d devp29 3a73eca2): every town-start Proving Ground run writes a cheat ledger at <out>/<run>.cheats.jsonl (setup verbs before the runstart marker); d2cheat --ledger <path> ledger --since-run <run> read writes after start: 0 on town.resupply Paladin 11 (created hero, mechanics only) and on the three fresh EARNED Paladin runs. log_line cap is per pattern now (unit test, two classes)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: proven completely needs a played or clean-created hero with writes after start 0 (design combat-loadout-2026-11-28 amendment). Done when: the three criteria hold and the run records name the count.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A fresh clean-created Paladin runs a Proving Ground row with zero setup verbs and the record carries writes after start: N
- [x] #2 The count is real: a cheat ledger at an explicit path holds the runstart marker and any writes, and d2cheat --ledger <path> ledger --since-run <run> reads it
- [x] #3 log_line keeps lines per pattern, so a frequent pattern cannot starve a later one in a long run
<!-- AC:END -->
