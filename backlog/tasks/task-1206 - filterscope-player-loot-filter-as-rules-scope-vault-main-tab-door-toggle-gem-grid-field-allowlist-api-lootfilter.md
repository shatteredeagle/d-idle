---
id: TASK-1206
title: >-
  filterscope: player loot filter as rules scope vault (main-tab door), toggle,
  gem grid, field allowlist, /api/lootfilter
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T05:11:00Z'
updated_date: '2026-11-29T05:44:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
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
result: "Scope vault (main-tab door) in internal/lootrules: filter object compiled to vf- rules, whole-filter ON/OFF (off or absent = everything passes), gem type by grade grid, field allowlist (type, group, quality, name, grade; affix, usability and every other field refused), Store.PutFilter and GET/PUT /api/lootfilter locked until a reveal flag is bound. Not wired into funwire or the bot yet (cards tabwire, filterui). Not verified live: unit tests only. Build-specific: row and gem type code tables in internal/lootrules/vaultfilter.go (U against game tables)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scope vault with the filter object compiled to rules, whole-filter ON/OFF, gem type by grade grid
- [x] #2 field allowlist refuses affix, usability and other fields in scope vault
- [x] #3 GET/PUT /api/lootfilter honours a locked state (default locked until the reveal)
- [x] #4 docs/lootrules.md section for scope vault
<!-- AC:END -->
