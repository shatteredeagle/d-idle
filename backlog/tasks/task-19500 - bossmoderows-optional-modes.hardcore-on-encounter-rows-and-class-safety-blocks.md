---
id: TASK-19500
title: >-
  bossmoderows: optional modes.hardcore on encounter rows and class safety
  blocks
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:11:00Z'
updated_date: '2026-12-08T13:59:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 15005100
card: "bossmoderows"
no_milestone: "ADR 0035 follow-up, data field only, no values"
branch: agent/bossmoderows
lane: next
evidence: docs/design/mode-keyed-variables-2026-12-07.md section 7
verified: U
result: "Optional modes.hardcore override object on boss encounter rows (internal/boss/encmodes.go, Encounter.ForMode) and class safety blocks (SafetyRule.ForMode): strict JSON, source tag required, merged row validated by the existing rules, unknown mode or field is an error naming it. No hardcore values filled; shipped rows unchanged (zero-diff tests over all rows, two classes). Not wired into cmd/d2bot (card modewire). Verified offline only."
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encmodes.go"
  - "internal/boss/encmodes_test.go"
  - "internal/combat/safetyrule.go"
  - "internal/combat/safetyrule_test.go"
  - "docs/modevars.md"
  - "backlog/tasks/task-18101 - modevars-mode-overlay-file-loader-and-validation.md"
  - "data/modevars/hardcore.json"
  - "internal/bot/config.go"
  - "internal/bot/mode.go"
  - "internal/bot/mode_test.go"
  - "internal/modevars/modevars.go"
  - "internal/modevars/modevars_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0035 per-mode values as data. Done when the field loads and merges with validation and no shipped row changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 modes.hardcore on encounter rows and class safety blocks, strict, validated
- [x] #2 rows without modes unchanged (zero-diff tests), two classes
- [x] #3 no hardcore values filled
<!-- AC:END -->
