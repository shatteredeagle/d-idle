---
id: TASK-1256
title: 'dark-bot.diffReadyV2: dark-launch knob bot.diffReadyV2 (ledger mirror)'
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
card: "dark-bot.diffReadyV2"
mirror: darklaunch
knob:
  - "bot.diffReadyV2"
owns:
  - "data/darklaunch/bot.diffReadyV2.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.diffReadyV2.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: diffready (TASK-1058). Why off: Built and tested offline only. Nightmare rows are SME advice (S), Hell rows are U placeholders, the Baal quest word position is U, no operator verb grants the owner's go yet, and the resist basis (TASK-216) is unsettled. Enable criteria: Live check docs/diffready.md passes on a throwaway Nightmare-eligible hero (Baal word reads Done after the kill, ready line shows in ops why); an owner-go verb exists; then one sandbox for a week with the owner granting the hop by hand Review by: 2026-12-18.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
