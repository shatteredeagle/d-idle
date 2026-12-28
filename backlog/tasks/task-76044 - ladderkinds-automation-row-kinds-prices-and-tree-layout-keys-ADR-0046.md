---
id: TASK-76044
title: 'ladderkinds: automation row kinds, prices and tree-layout keys (ADR 0046)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T02:26:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69463000
card: "ladderkinds"
serves: "player:unlock ladder"
branch: agent/ladderkinds
lane: next
verified: U
partial: true
partial_reason: "card only: ADR 0046 work not started, filed so lanes can pick it up in order"
result: "card only, nothing built; not verified live"
evidence: "ADR 0046 outcome, docs/grills/0007-unlock-ladder/outcome.md, proposed cards 1 to 3"
owns:
  - "data/unlocks/automations.json"
  - "internal/automation"
  - "docs/automation-unlocks.md"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 rounds 2c, 4, 7, 8. CFG card: moves the app hash. Prices are owner decisions (parked in the ADR).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 automations.json: per row kind (grant|buy), price fields, branch (automation|cap|view), layout pos {col,row} and prereq [ids]; schema documented for lane-api and lane-ui
- [ ] #2 the four rows: quest auto-start grant at Andariel Normal, merc care grant at Andariel Normal, auto-equip grant at Baal Nightmare, vault tidy buy opened by Andariel; deferred buy rows per ADR 0046 round 8
- [ ] #3 every buy price is a marked placeholder, listed in the card result for the owner
- [ ] #4 config_hash re-pinned in release/gates.json in the same branch; lane-lab impact verdict before merge (CFG alone)
<!-- AC:END -->
