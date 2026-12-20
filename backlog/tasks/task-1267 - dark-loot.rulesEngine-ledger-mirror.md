---
id: TASK-1267
title: 'dark-loot.rulesEngine: dark-launch knob loot.rulesEngine (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-loot.rulesEngine"
mirror: darklaunch
knob:
  - "loot.rulesEngine"
owns:
  - "data/darklaunch/loot.rulesEngine.json"
exclusive: []
contracts: []
result: "ledger row default-on (data/darklaunch/loot.rulesEngine.json): stage 1 is the code default; stages 2 and 3 moved to loot.rulesEngineLate (dlapply 2026-12-08, user approval of docs/research/darklaunch-review-2026-12-08.md row 11). Status synced by tools/backlog/darkcards.py sync in backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "commit f23ae29185 (dlapply)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/loot.rulesEngine.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: lootrules (ae9166e99). Why off: Stages 0..3; stage 1 (ground, Starter preset = today's pickit) is the shipped default since 2026-11-28; stages 2 (stash/drop) and 3 (sell) stay behind the knob. Enable criteria: stage 2: tidy stash/drop decisions replay differential then a 2 h flip window Review by: 2026-12-12.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
