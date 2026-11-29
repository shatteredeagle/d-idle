---
id: TASK-1269
title: 'dark-quests.boardSM: dark-launch knob quests.boardSM (ledger mirror)'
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
card: "dark-quests.boardSM"
mirror: darklaunch
knob:
  - "quests.boardSM"
owns:
  - "data/darklaunch/quests.boardSM.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/quests.boardSM.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: fableboard / ADR 0025 (70585056e). Why off: Stored quest runs built (bsm1 to bsm9) and not enabled; legacy path still gets patches. Card bsmdef owns the flip and needs the invariant counts (invmon). Enable criteria: Restart drill green with boardSM 1 (a park survives); scenario/drill green, then flip on the sandboxes with a 24 h invariant-monitor watch and automatic revert on a hard breach; cleanup card one release later Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
