---
id: TASK-1234
title: 'tabsscen: vault tabs scenarios on real fields, section 13 set, click flows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T12:40:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 582000
card: "tabsscen"
lane: next
ship: on
evidence: "offline: internal/scenario TestVaultTabsScenarios replays the api scripts against the real watch handlers and vault store; live runs stay pending"
owns:
  - "tools/provingground/scenarios/vaulttabs.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "internal/scenario/"
  - "tools/uishots/"
  - "tools/uishots.sh"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tablisten_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 assertion paths of the five scenarios read real fields of GET /api/vault, the shop and cube replies
- [ ] #2 section 13 scenarios added (affinity chain, gem cap, shop buy, cube gems)
- [ ] #3 offline test replays tabs-move and checks every path against real replies
- [ ] #4 uishots tabs fixture and --vt click flows added
- [ ] #5 live scenarios stay pending with exact pending_reason
<!-- AC:END -->
