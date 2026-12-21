---
id: TASK-1448
title: 'dark-route.manaKitFit: dark-launch knob route.manaKitFit (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T07:52:17Z'
labels:
  - bot
  - feature
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-route.manaKitFit"
mirror: darklaunch
knob:
  - "route.manaKitFit"
owns:
  - "data/darklaunch/route.manaKitFit.json"
exclusive: []
contracts: []
result: "ledger row default-on (data/darklaunch/route.manaKitFit.json): graduated 2026-12-04, knob deleted (card dlgrad2). Status synced by tools/backlog/darkcards.py sync in backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "commit 1f74fd6aca (dlgrad2)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/route.manaKitFit.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: sorcmana (TASK sorcmana). Why off: Loosens a kit gate (fast-lane item 5): the road and tower mana floor scales to the hero's max mana (classtraits manaKitBarPct) instead of the flat 2 potions. Enable criteria: go test ./internal/task ./internal/bot green; sandbox Sorceress run: no `route guard: blocked monastery (N mana potions` lines at 65 max mana, no new hard invariant breach and no death on a guarded transit in the 2 h window Review by: 2026-12-04.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
