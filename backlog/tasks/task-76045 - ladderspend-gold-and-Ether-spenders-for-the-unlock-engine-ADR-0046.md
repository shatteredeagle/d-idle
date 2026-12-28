---
id: TASK-76045
title: 'ladderspend: gold and Ether spenders for the unlock engine (ADR 0046)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T02:27:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies:
  - TASK-76005
priority: medium
ordinal: 69463000
card: "ladderspend"
serves: "player:unlock ladder"
branch: agent/ladderspend
lane: next
verified: U
partial: true
partial_reason: "card only: ADR 0046 work not started, filed so lanes can pick it up in order"
result: "card only, nothing built; not verified live"
evidence: "ADR 0046 outcome, docs/grills/0007-unlock-ladder/outcome.md, proposed cards 1 to 3"
owns:
  - "internal/automation"
  - "internal/vault"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 rounds 2, 2c. Depends on the ladderkinds data shape.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 gold spender (per hero) and Ether spender (account) via the ADR 0029 path; buy row bought once, per-hero switch default On
- [ ] #2 ladder tally_spend rows move to gold; test against two classes
<!-- AC:END -->
