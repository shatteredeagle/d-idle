---
id: TASK-76418
title: 'gearbreak-fix: repair stops mislabelling a short purse as a refusal'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T16:38:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69611000
card: "gearbreakfix"
serves: "player:worn gear gets repaired"
no_milestone: "follow-up of gearbreak research (TASK-76414), no initiative"
branch: agent/gearbreak-fix
lane: next
verify_by:
  - "unit-only"
result: "merged, not verified live: offline town tests (two classes) only; knob count 0 before and after (repairLatch.paid is state, not a knob)"
evidence: "go test -p 1 ./internal/town: TestGearbreakShortPurseIsNotARefusal, TestGearbreakDueRepairHoldsTheShopBack"
verified: offline
owns:
  - "internal/town/chores.go"
  - "internal/town/basicsfix.go"
  - "internal/town/export_test.go"
  - "internal/town/gearbreakfix_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 17:12'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Changes 1-3 of docs/research/gearbreak.md (agent/gearbreak): mark unrepairable only when the press changed something or took gold; keep the latch to the purse; hold shop spend by the repair estimate via purseFloor/reserveGold; one log line repair: price. No new knob.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a short-purse press changes no unrepairable entry; latch holds until the purse grew; a due repair holds shop spend
<!-- AC:END -->
