---
id: TASK-1281
title: >-
  gradwave: evidence and verdict for the 19 enabled ledger rows; bot.farmReset
  row to default-on
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:53:00Z'
updated_date: '2026-11-29T19:06:00Z'
labels:
  - docs
  - readonly
milestone: m-9
dependencies: []
priority: medium
ordinal: 591000
card: "gradwave"
branch: agent/gradwave
lane: now
ship: on
evidence: ledger-state read 2026-11-29 17:50 UTC, lab nights 28/28b/28c, Fable 13, unit test inventory
result: "Doc docs/probes/gradwave-2026-11-29.md: 19 rows, READY 6 (bot.farmReset row fix, bot.portalGuard, combat.threatDodge, quests.boardSM, quests.refusalPark, quests.resumeAfterDeaths), HOLD 13 with the reason and what closes each. bot.farmReset row set default-on (knob was already retired). Not verified live; no sandbox read."
owns:
  - "docs/probes/gradwave-2026-11-29.md"
  - "data/darklaunch/bot.farmReset.json"
  - "backlog/tasks/task-1257 - dark-bot.farmReset-ledger-mirror.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Coordinator correction 2026-11-29: 19 rows still enabled in git. Done when the doc gives each row its evidence and verdict and the stale farmReset row is fixed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every enabled row has evidence and a READY/HOLD verdict
- [x] #2 bot.farmReset row status default-on (knob already retired)
<!-- AC:END -->
