---
id: TASK-76043
title: 'ladderplaycap: play-time cap steps from account feats (ADR 0046)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T02:25:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies:
  - TASK-76005
priority: medium
ordinal: 69463000
card: "ladderplaycap"
serves: "player:unlock ladder"
branch: agent/ladderplaycap
lane: next
verified: U
partial: true
partial_reason: "card only: ADR 0046 work not started, filed so lanes can pick it up in order"
result: "card only, nothing built; not verified live"
evidence: "ADR 0046 outcome, docs/grills/0007-unlock-ladder/outcome.md, proposed cards 1 to 3"
owns:
  - "data/playcap/playcap.json"
  - "internal/playcap"
  - "docs/playcap.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 round 3. Extends the playcapunlock design (TASK-76005). Data first. Step amounts and feat ids from the ADR; anything the ADR leaves open is a marked placeholder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 data/playcap/playcap.json: base 30 plus the feat step table (+30 per Normal act boss to 180, 6 h at Baal Nightmare, 8 h ceiling at Baal Hell); values are data
- [ ] #2 internal/playcap reads the account ledger and returns the cap for the account; test against two classes
- [ ] #3 docs/playcap.md says where the steps live; effcfg hash impact checked
<!-- AC:END -->
