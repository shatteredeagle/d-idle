---
id: TASK-1265
title: 'dark-items.ladderRunewords: dark-launch knob items.ladderRunewords (ledger mirror)'
status: Done
assignee:
  - user
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
milestone: m-13
dependencies: []
priority: low
card: "dark-items.ladderRunewords"
mirror: darklaunch
knob:
  - "items.ladderRunewords"
owns:
  - "data/darklaunch/items.ladderRunewords.json"
exclusive: []
contracts: []
result: "ledger row default-on (data/darklaunch/items.ladderRunewords.json): owner go 2026-12-16, default 1 (card ladderrw, TASK-74791; docs/decisions.md 2026-12-17 line). Status synced by tools/backlog/darkcards.py sync in backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "commit c6861182b6 (ladderrw)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/items.ladderRunewords.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: q4runes (ADR 0024) (f4a51a386). Why off: Set only on ladder; off in offline play. Enable criteria: Owner go (ladder context) Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
