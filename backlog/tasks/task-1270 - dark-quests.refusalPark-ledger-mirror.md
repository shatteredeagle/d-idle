---
id: TASK-1270
title: 'dark-quests.refusalPark: dark-launch knob quests.refusalPark (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
milestone: m-13
dependencies: []
priority: medium
card: "dark-quests.refusalPark"
mirror: darklaunch
knob:
  - "quests.refusalPark"
owns:
  - "data/darklaunch/quests.refusalPark.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/quests.refusalPark.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: refusalpark (branch agent/refusalpark). Why off: A guard that refused the same quest chunk three times counted as StepFailed and parked as gave_up (a vague 'the step kept failing'), and a stall of refusals climbed the failsafe up to the game restart, which fixes nothing. The knob parks identical coded refusals as refused_repeatedly with the code and text and skips rung 4 for refusal-only stalls; built and tested offline only (fake clock, two classes). Enable criteria: Fake-clock tests green (go test ./internal/questboard ./internal/bot), then a 2 h flip window on one sandbox whose quests.boardSM is 1: a repeated coded refusal shows reason refused_repeatedly with its code and text in /api/quests and the Return screen's Quests paused section, no game restart for a refusal-only stall; no hard breach (docs/process/dark-launch.md). Review by: 2026-12-11.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
