---
id: TASK-75125
title: 'dxwirepin4: golden wire text for vault, gold, direct equip, respec and cube make'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75119
priority: medium
ordinal: 69052000
card: "dxwirepin4"
branch: agent/dxwirepin4
lane: next
verified: U
owns:
  - "internal/d2dctl/wire_vault_test.go"
  - "internal/d2dctl/testdata/wire/vault.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 7, NOW, 3 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 request text and reply blocks for families 13, 14, 15 and 18, including the refusals under --lockstep for pay and direct equip (text from existing tests or the fork record, tagged)
- [ ] #2 internal/d2dctl/vault_fake.go answers every block's request with a reply the same parser accepts (test)
- [ ] #3 no production file changes
<!-- AC:END -->
