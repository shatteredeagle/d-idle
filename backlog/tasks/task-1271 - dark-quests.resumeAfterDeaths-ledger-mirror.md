---
id: TASK-1271
title: 'dark-quests.resumeAfterDeaths: dark-launch knob quests.resumeAfterDeaths (ledger mirror)'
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
card: "dark-quests.resumeAfterDeaths"
mirror: darklaunch
knob:
  - "quests.resumeAfterDeaths"
owns:
  - "data/darklaunch/quests.resumeAfterDeaths.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/quests.resumeAfterDeaths.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: questresume (branch agent/questresume). Why off: A quest chunk parked after two deaths waited for the player's Try again for ever (a sandbox hero did no quest for 42 h). The pause policy lifts such a park after a quiet stretch, once in a row, three times a day; built and tested offline only (fake clock, two classes), never run on a live hero. Enable criteria: Flip on one sandbox whose quests.boardSM is 1 with a 24 h watch: a death park shows reason paused_after_deaths with its clears text in /api/quests, lifts itself after afterMin quiet minutes at the policy life, and a second park on the same chunk stays until Try again; at least one resume seen in the window, no hard breach (docs/process/dark-launch.md). Review by: 2026-12-11.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
