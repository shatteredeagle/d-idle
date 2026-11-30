---
id: TASK-1218
title: >-
  tabs-pg: vault tabs Proving Ground scenarios (offline part, pending until a
  lab run)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T06:52:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - watch
  - chore
milestone: m-5
dependencies:
  - TASK-1211
priority: medium
parent_task_id: TASK-1333
ordinal: 573000
card: "tabs-pg"
lane: next
ship: on
evidence: go run ./cmd/d2scenario smoke passes with the five pending scenarios
owns:
  - "tools/provingground/scenarios/vaulttabs.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
result: "Five pending scenarios (copy-and-sell, filter-reveal and its Andariel variant, tabs-place, tabs-move) as data, tiers and setup golden updated, smoke green. Not run: no game, pending until cards 7 and 8 land and a lab run is scheduled; the nowhere, affinity, gem-cap, shop-buy and cube scenarios of design section 13 and the click scripts are not written yet."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario data written: loot.copy-and-sell, loot.filter-reveal (+andariel), vault.tabs-place, vault.tabs-move
- [x] #2 setup golden regenerated, smoke passes
<!-- AC:END -->
