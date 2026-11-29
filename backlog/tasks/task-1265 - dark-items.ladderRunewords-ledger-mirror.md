---
id: TASK-1265
title: 'dark-items.ladderRunewords: dark-launch knob items.ladderRunewords (ledger mirror)'
status: Deferred
assignee:
  - user
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - dark
  - by-design
milestone: m-13
dependencies: []
priority: medium
card: "dark-items.ladderRunewords"
mirror: darklaunch
knob:
  - "items.ladderRunewords"
owns:
  - "data/darklaunch/items.ladderRunewords.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/items.ladderRunewords.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: q4runes (ADR 0024) (f4a51a386). Why off: Set only on ladder; off in offline play. Enable criteria: Owner go (ladder context) Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
