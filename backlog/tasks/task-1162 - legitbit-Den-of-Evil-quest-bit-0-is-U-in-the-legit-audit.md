---
id: TASK-1162
title: 'legitbit: Den of Evil quest bit 0 is U in the legit audit'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T21:05:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - bot-fix
milestone: m-11
dependencies: []
priority: medium
ordinal: 551000
card: "legitbit"
lane: next
ship: on
evidence: ops save check --legit output
owns:
  - "data/legit/"
  - "internal/legit/"
  - "docs/legit.md"
exclusive: []
contracts: []
result: "Den of Evil reward_bit U in facts.json and QuestFact.BitU: bit 0 never counts or excludes the point, a non-zero word accepts it paid or unpaid; TestDenOfEvilBitZeroIsUnchecked. Offline, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 facts.json and internal/legit treat Den bit 0 as U
- [x] #2 regression test
<!-- AC:END -->
