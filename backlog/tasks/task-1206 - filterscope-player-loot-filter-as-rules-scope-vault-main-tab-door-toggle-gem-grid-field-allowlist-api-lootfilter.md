---
id: TASK-1206
title: 'filterscope: player loot filter as rules scope vault (main-tab door), toggle, gem grid, field allowlist, /api/lootfilter'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T05:11:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 569000
card: "filterscope"
lane: next
ship: on
evidence: go test ./internal/lootrules ./internal/watch -run Vault|LootFilter; unused at runtime until cards filterui and tabwire, so no canary log line yet
owns:
  - "internal/lootrules/"
  - "internal/watch/lootfilterapi.go"
  - "internal/watch/lootfilterapi_test.go"
  - "docs/lootrules.md"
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
- [ ] #1 scope vault with the filter object compiled to rules, whole-filter ON/OFF, gem type by grade grid
- [ ] #2 field allowlist refuses affix, usability and other fields in scope vault
- [ ] #3 GET/PUT /api/lootfilter honours a locked state (default locked until the reveal)
- [ ] #4 docs/lootrules.md section for scope vault
<!-- AC:END -->
